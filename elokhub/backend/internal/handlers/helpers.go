package handlers

import (
	"database/sql"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"elokhub/backend/internal/config"
	"elokhub/backend/internal/models"
	"elokhub/backend/internal/realtime"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	DB  *sql.DB
	Cfg *config.Config
	Hub *realtime.Hub

	syncMu          sync.RWMutex
	latestPushAlert fiber.Map
	latestPushAt    time.Time
}

func New(db *sql.DB, cfg *config.Config, hub *realtime.Hub) *Handler {
	return &Handler{DB: db, Cfg: cfg, Hub: hub}
}

func (h *Handler) setLatestPushAlert(alert fiber.Map) {
	h.syncMu.Lock()
	h.latestPushAlert = alert
	h.latestPushAt = time.Now()
	h.syncMu.Unlock()
}

func (h *Handler) getRecentPushAlert() fiber.Map {
	h.syncMu.RLock()
	defer h.syncMu.RUnlock()
	if h.latestPushAlert == nil || time.Since(h.latestPushAt) > 3*time.Minute {
		return nil
	}
	return h.latestPushAlert
}

func nowWIB() time.Time {
	return time.Now().In(time.FixedZone("WIB", 7*3600))
}

func nowWIBString() string {
	return nowWIB().Format("2006-01-02 15:04:05")
}

func okJSON(c *fiber.Ctx, msg string, data interface{}) error {
	return c.JSON(models.APIResponse{
		Success: true,
		Message: msg,
		Data:    data,
	})
}

func errJSON(c *fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(models.APIResponse{
		Success: false,
		Message: msg,
	})
}

func sanitizeText(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if maxLen > 0 && len(runes) > maxLen {
		return string(runes[:maxLen])
	}
	return s
}

func (h *Handler) getSettingsMap() (map[string]string, error) {
	rows, err := h.DB.Query(`SELECT key, value FROM event_settings WHERE key NOT IN ('system_jwt_secret', 'system_checkin_qr_secret')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		res[k] = v
	}
	return res, nil
}

func (h *Handler) setSetting(key, val string) error {
	_, err := h.DB.Exec(`INSERT INTO event_settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, val)
	return err
}

func (h *Handler) getTimerState() models.TimerState {
	var raw string
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'timer_state_json'`).Scan(&raw)
	var st models.TimerState
	_ = json.Unmarshal([]byte(raw), &st)
	if st.Status == "RUNNING" && st.EndsAtUnixMs > 0 {
		rem := int((st.EndsAtUnixMs - time.Now().UnixMilli() + 999) / 1000)
		if rem < 0 {
			rem = 0
		}
		st.RemainingSec = rem
	}
	return st
}

func (h *Handler) saveTimerState(st models.TimerState) error {
	st.UpdatedAtMs = time.Now().UnixMilli()
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return h.setSetting("timer_state_json", string(b))
}

func (h *Handler) getQuizState() models.QuizLiveState {
	var raw string
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'quiz_state_json'`).Scan(&raw)
	var st models.QuizLiveState
	_ = json.Unmarshal([]byte(raw), &st)
	if st.Status == "" {
		st.Status = "IDLE"
	}
	return st
}

func (h *Handler) saveQuizState(st models.QuizLiveState) error {
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return h.setSetting("quiz_state_json", string(b))
}

func (h *Handler) getStageState() models.StageState {
	var raw string
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'stage_state_json'`).Scan(&raw)
	var st models.StageState
	_ = json.Unmarshal([]byte(raw), &st)
	if st.Mode == "" {
		st.Mode = "WELCOME"
	}
	if st.BgPreset == "" {
		st.BgPreset = "ROYAL_PURPLE"
	}
	if st.LaunchKicker == "" {
		st.LaunchKicker = "GRAND LAUNCHING"
	}
	if st.LaunchPreTitle == "" {
		st.LaunchPreTitle = "DENGAN BANGGA MELUNCURKAN"
	}
	if st.LaunchTitle == "" {
		st.LaunchTitle = "ELOK 2027 XPANSION"
	}
	if st.LaunchSubtitle == "" {
		st.LaunchSubtitle = "Grand Launching · Company Vision · Strategic Direction"
	}
	if st.LaunchCountdownFrom <= 0 {
		st.LaunchCountdownFrom = 3
	}
	if st.PPTDeckID > 0 {
		var exists int64
		if err := h.DB.QueryRow(`SELECT id FROM ppt_decks WHERE id = ?`, st.PPTDeckID).Scan(&exists); err != nil {
			st.PPTDeckID = 0
			st.PPTSlideNumber = 1
			if st.Mode == "PPT_SLIDE" {
				st.Mode = "WELCOME"
			}
			_ = h.saveStageState(st)
		}
	}
	return st
}

func (h *Handler) saveStageState(st models.StageState) error {
	st.UpdatedAtMs = time.Now().UnixMilli()
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return h.setSetting("stage_state_json", string(b))
}
