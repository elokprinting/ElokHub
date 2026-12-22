package handlers

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/hex"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Dynamic attendance QR ("QR Absen Dinamis").
//
// The QR shown on the committee screen points to /checkin?k=<code>. The code is
// HMAC(secret, window index), where a window lasts checkin_qr_rotate_minutes
// (default 15) counted from checkin_qr_anchor_ms. Nothing per-code is stored:
// the server recomputes the code to validate it. "Ganti QR Sekarang" replaces
// the secret, so every code issued before it stops working at once.

const (
	settingCheckinQRSecret  = "system_checkin_qr_secret"
	settingCheckinQRAnchor  = "checkin_qr_anchor_ms"
	settingCheckinQRMinutes = "checkin_qr_rotate_minutes"

	defaultCheckinQRMinutes = 15
	minCheckinQRMinutes     = 5
	maxCheckinQRMinutes     = 60

	// A code that just expired is still accepted for this long, so a participant
	// who scanned right before the QR changed can finish picking their name.
	checkinQRGrace = 2 * time.Minute

	checkinCodeLength = 10
)

type checkinQRConfig struct {
	secret   []byte
	anchorMs int64
	duration time.Duration
}

type checkinQRWindow struct {
	Code      string
	StartsAt  time.Time
	ExpiresAt time.Time
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func parseCheckinQRMinutes(raw string) int {
	m, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || m < minCheckinQRMinutes || m > maxCheckinQRMinutes {
		return defaultCheckinQRMinutes
	}
	return m
}

// loadCheckinQRConfig reads (and on first use creates) the QR secret and anchor.
func (h *Handler) loadCheckinQRConfig() (checkinQRConfig, error) {
	var cfg checkinQRConfig

	var secretHex string
	err := h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = ?`, settingCheckinQRSecret).Scan(&secretHex)
	if err != nil || secretHex == "" {
		fresh, genErr := randomHex(32)
		if genErr != nil {
			return cfg, genErr
		}
		// INSERT OR IGNORE keeps the first secret if two requests race here.
		if _, err := h.DB.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES (?, ?)`, settingCheckinQRSecret, fresh); err != nil {
			return cfg, err
		}
		_, _ = h.DB.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES (?, ?)`,
			settingCheckinQRAnchor, strconv.FormatInt(time.Now().UnixMilli(), 10))
		if err := h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = ?`, settingCheckinQRSecret).Scan(&secretHex); err != nil {
			return cfg, err
		}
	}
	secret, err := hex.DecodeString(secretHex)
	if err != nil || len(secret) == 0 {
		return cfg, err
	}
	cfg.secret = secret

	var anchorRaw, minutesRaw string
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = ?`, settingCheckinQRAnchor).Scan(&anchorRaw)
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = ?`, settingCheckinQRMinutes).Scan(&minutesRaw)
	cfg.anchorMs, _ = strconv.ParseInt(strings.TrimSpace(anchorRaw), 10, 64)
	cfg.duration = time.Duration(parseCheckinQRMinutes(minutesRaw)) * time.Minute
	return cfg, nil
}

func (cfg checkinQRConfig) codeFor(window int64) string {
	mac := hmac.New(sha256.New, cfg.secret)
	mac.Write([]byte("elokhub-checkin:" + strconv.FormatInt(window, 10)))
	enc := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(mac.Sum(nil))
	return enc[:checkinCodeLength]
}

func (cfg checkinQRConfig) windowIndex(now time.Time) int64 {
	elapsed := now.UnixMilli() - cfg.anchorMs
	if elapsed < 0 {
		return 0
	}
	return elapsed / cfg.duration.Milliseconds()
}

func (cfg checkinQRConfig) window(idx int64) checkinQRWindow {
	start := time.UnixMilli(cfg.anchorMs + idx*cfg.duration.Milliseconds())
	return checkinQRWindow{
		Code:      cfg.codeFor(idx),
		StartsAt:  start,
		ExpiresAt: start.Add(cfg.duration),
	}
}

func (cfg checkinQRConfig) current(now time.Time) checkinQRWindow {
	return cfg.window(cfg.windowIndex(now))
}

// validate reports whether code is the current code, or the previous one still
// inside its grace period, and returns when the accepted code stops working.
func (cfg checkinQRConfig) validate(code string, now time.Time) (bool, time.Time) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != checkinCodeLength {
		return false, time.Time{}
	}
	idx := cfg.windowIndex(now)
	cur := cfg.window(idx)
	if subtle.ConstantTimeCompare([]byte(code), []byte(cur.Code)) == 1 {
		return true, cur.ExpiresAt
	}
	if idx > 0 {
		prev := cfg.window(idx - 1)
		graceEnd := prev.ExpiresAt.Add(checkinQRGrace)
		if now.Before(graceEnd) && subtle.ConstantTimeCompare([]byte(code), []byte(prev.Code)) == 1 {
			return true, graceEnd
		}
	}
	return false, time.Time{}
}

func (h *Handler) validateCheckinCode(code string) (bool, time.Time) {
	cfg, err := h.loadCheckinQRConfig()
	if err != nil {
		return false, time.Time{}
	}
	return cfg.validate(code, time.Now())
}

func (h *Handler) checkinQRPayload(cfg checkinQRConfig) fiber.Map {
	now := time.Now()
	w := cfg.current(now)
	return fiber.Map{
		"code":           w.Code,
		"checkin_path":   "/checkin?k=" + w.Code,
		"starts_at_ms":   w.StartsAt.UnixMilli(),
		"expires_at_ms":  w.ExpiresAt.UnixMilli(),
		"server_now_ms":  now.UnixMilli(),
		"rotate_minutes": int(cfg.duration / time.Minute),
		"grace_seconds":  int(checkinQRGrace / time.Second),
	}
}

// AdminGetCheckinQR returns the code to show on the committee QR screen.
func (h *Handler) AdminGetCheckinQR(c *fiber.Ctx) error {
	cfg, err := h.loadCheckinQRConfig()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat QR absen")
	}
	return okJSON(c, "OK", h.checkinQRPayload(cfg))
}

// AdminRotateCheckinQR invalidates every code issued so far ("Ganti QR Sekarang").
func (h *Handler) AdminRotateCheckinQR(c *fiber.Ctx) error {
	fresh, err := randomHex(32)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membuat QR baru")
	}
	if err := h.setSetting(settingCheckinQRSecret, fresh); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan QR baru")
	}
	if err := h.setSetting(settingCheckinQRAnchor, strconv.FormatInt(time.Now().UnixMilli(), 10)); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan QR baru")
	}
	cfg, err := h.loadCheckinQRConfig()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat QR absen")
	}
	payload := h.checkinQRPayload(cfg)
	h.Hub.Broadcast("checkin_qr_rotated", fiber.Map{"expires_at_ms": payload["expires_at_ms"]})
	return okJSON(c, "QR absen diganti. QR lama tidak berlaku lagi.", payload)
}

// GetCheckinCodeStatus lets /checkin tell the participant up front whether the
// QR they scanned is still valid, before they pick their name.
func (h *Handler) GetCheckinCodeStatus(c *fiber.Ctx) error {
	ok, until := h.validateCheckinCode(c.Query("k"))
	if !ok {
		return okJSON(c, "OK", fiber.Map{"valid": false})
	}
	return okJSON(c, "OK", fiber.Map{
		"valid":          true,
		"valid_until_ms": until.UnixMilli(),
		"server_now_ms":  time.Now().UnixMilli(),
	})
}
