package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"elokhub/backend/internal/models"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/gofiber/fiber/v2"
)

type pushSubRow struct {
	ID            int64
	Endpoint      string
	P256dh        string
	Auth          string
	ParticipantID int64
}

// ensureVAPIDKeys returns (publicKey, privateKey), generating and persisting
// an ECDSA P-256 VAPID keypair in event_settings on first call.
func (h *Handler) ensureVAPIDKeys() (string, string, error) {
	var pub, priv string
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'vapid_public_key'`).Scan(&pub)
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'vapid_private_key'`).Scan(&priv)
	if strings.TrimSpace(pub) != "" && strings.TrimSpace(priv) != "" {
		return pub, priv, nil
	}

	privKey, pubKey, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return "", "", fmt.Errorf("generate vapid keys: %w", err)
	}
	_, _ = h.DB.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES ('vapid_public_key', ?)`, pubKey)
	_, _ = h.DB.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES ('vapid_private_key', ?)`, privKey)

	// Re-read in case of concurrent first request
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'vapid_public_key'`).Scan(&pub)
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'vapid_private_key'`).Scan(&priv)
	if pub == "" || priv == "" {
		return pubKey, privKey, nil
	}
	return pub, priv, nil
}

// GetVAPIDPublicKey returns the server's public VAPID key so browsers can call pushManager.subscribe().
func (h *Handler) GetVAPIDPublicKey(c *fiber.Ctx) error {
	pub, _, err := h.ensureVAPIDKeys()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Message: "Gagal menyiapkan kunci Web Push",
		})
	}
	return c.JSON(models.APIResponse{
		Success: true,
		Data: fiber.Map{
			"public_key": pub,
		},
	})
}

// SubscribePush stores or updates a browser PushSubscription tied optionally to a participant qr_token.
func (h *Handler) SubscribePush(c *fiber.Ctx) error {
	var req struct {
		Endpoint string `json:"endpoint"`
		Keys     struct {
			P256dh string `json:"p256dh"`
			Auth   string `json:"auth"`
		} `json:"keys"`
		QRToken string `json:"qr_token"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Message: "Payload langganan notifikasi tidak valid",
		})
	}
	req.Endpoint = strings.TrimSpace(req.Endpoint)
	req.Keys.P256dh = strings.TrimSpace(req.Keys.P256dh)
	req.Keys.Auth = strings.TrimSpace(req.Keys.Auth)
	req.QRToken = strings.TrimSpace(req.QRToken)

	if req.Endpoint == "" || req.Keys.P256dh == "" || req.Keys.Auth == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Message: "Endpoint dan kunci Web Push wajib diisi",
		})
	}

	var participantID int64
	if req.QRToken != "" {
		_ = h.DB.QueryRow(`SELECT id FROM participants WHERE qr_token = ?`, req.QRToken).Scan(&participantID)
	}
	ua := strings.TrimSpace(c.Get("User-Agent"))
	if len(ua) > 220 {
		ua = ua[:220]
	}

	_, err := h.DB.Exec(`
		INSERT INTO push_subscriptions (endpoint, p256dh, auth, participant_id, qr_token, user_agent, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(endpoint) DO UPDATE SET
			p256dh = excluded.p256dh,
			auth = excluded.auth,
			participant_id = CASE WHEN excluded.participant_id > 0 THEN excluded.participant_id ELSE push_subscriptions.participant_id END,
			qr_token = CASE WHEN excluded.qr_token != '' THEN excluded.qr_token ELSE push_subscriptions.qr_token END,
			user_agent = excluded.user_agent,
			updated_at = CURRENT_TIMESTAMP
	`, req.Endpoint, req.Keys.P256dh, req.Keys.Auth, participantID, req.QRToken, ua)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Message: "Gagal menyimpan langganan notifikasi",
		})
	}

	return c.JSON(models.APIResponse{
		Success: true,
		Message: "Notifikasi push aktif di perangkat ini",
		Data: fiber.Map{
			"participant_id": participantID,
		},
	})
}

// UnsubscribePush removes a browser push subscription endpoint.
func (h *Handler) UnsubscribePush(c *fiber.Ctx) error {
	var req struct {
		Endpoint string `json:"endpoint"`
	}
	if err := c.BodyParser(&req); err != nil || strings.TrimSpace(req.Endpoint) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Message: "Endpoint wajib diisi",
		})
	}
	_, _ = h.DB.Exec(`DELETE FROM push_subscriptions WHERE endpoint = ?`, strings.TrimSpace(req.Endpoint))
	return c.JSON(models.APIResponse{
		Success: true,
		Message: "Notifikasi push dimatikan",
	})
}

// AdminGetPushStatus reports how many devices/participants have push enabled and recent dispatch logs.
func (h *Handler) AdminGetPushStatus(c *fiber.Ctx) error {
	var totalSubs, uniqueParticipants int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM push_subscriptions`).Scan(&totalSubs)
	_ = h.DB.QueryRow(`SELECT COUNT(DISTINCT participant_id) FROM push_subscriptions WHERE participant_id > 0`).Scan(&uniqueParticipants)

	subParticipantIDs := make([]int64, 0)
	if rows, err := h.DB.Query(`SELECT DISTINCT participant_id FROM push_subscriptions WHERE participant_id > 0`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var pid int64
			if err := rows.Scan(&pid); err == nil {
				subParticipantIDs = append(subParticipantIDs, pid)
			}
		}
	}

	logs := make([]models.PushLog, 0)
	if rows, err := h.DB.Query(`
		SELECT id, title, body, target_type, target_value, target_label, sent_by, push_total, push_delivered, push_failed, created_at
		FROM push_logs
		ORDER BY id DESC
		LIMIT 20
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var l models.PushLog
			if err := rows.Scan(&l.ID, &l.Title, &l.Body, &l.TargetType, &l.TargetValue, &l.TargetLabel, &l.SentBy, &l.PushTotal, &l.PushDelivered, &l.PushFailed, &l.CreatedAt); err == nil {
				logs = append(logs, l)
			}
		}
	}

	return c.JSON(models.APIResponse{
		Success: true,
		Data: fiber.Map{
			"total_subscriptions":        totalSubs,
			"unique_participants":        uniqueParticipants,
			"subscribed_participant_ids": subParticipantIDs,
			"sse_clients":                h.Hub.ClientCount(),
			"recent_logs":                logs,
		},
	})
}

// AdminSendPush sends an immediate SSE alert + Web Push notification to ALL, UNCHECKED, DIVISION, or specific PARTICIPANT(s).
func (h *Handler) AdminSendPush(c *fiber.Ctx) error {
	var req struct {
		Title          string  `json:"title"`
		Body           string  `json:"body"`
		TargetType     string  `json:"target_type"`  // ALL | UNCHECKED | DIVISION | PARTICIPANT
		TargetValue    string  `json:"target_value"` // division name or single participant id
		ParticipantIDs []int64 `json:"participant_ids"`
		URL            string  `json:"url"`
		Urgent         bool    `json:"urgent"`
		SentBy         string  `json:"sent_by"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Message: "Payload notifikasi tidak valid",
		})
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Body = strings.TrimSpace(req.Body)
	if req.Title == "" {
		req.Title = "Panggilan Elok 2027"
	}
	if req.Body == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Message: "Isi pesan notifikasi wajib diisi",
		})
	}

	targetType := strings.ToUpper(strings.TrimSpace(req.TargetType))
	if targetType == "" {
		targetType = "ALL"
	}
	targetVal := strings.TrimSpace(req.TargetValue)
	if req.URL == "" {
		req.URL = "/"
	}
	sentBy := strings.TrimSpace(req.SentBy)
	if sentBy == "" {
		sentBy = "Panitia"
	}

	// Resolve target participant IDs and human-readable target label
	targetIDs := make([]int64, 0)
	targetLabel := "Semua Peserta"

	switch targetType {
	case "ALL":
		targetLabel = "Semua Peserta"

	case "UNCHECKED":
		var activeSess string
		_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'active_checkin_session'`).Scan(&activeSess)
		sessCol := "morning_checked_in"
		targetLabel = "Belum Absen Pagi"
		if strings.ToUpper(activeSess) == "NIGHT" {
			sessCol = "night_checked_in"
			targetLabel = "Belum Absen Malam"
		}
		if rows, err := h.DB.Query(fmt.Sprintf(`SELECT id FROM participants WHERE UPPER(participant_type) != 'PENDAMPING' AND %s = 0`, sessCol)); err == nil {
			defer rows.Close()
			for rows.Next() {
				var pid int64
				if err := rows.Scan(&pid); err == nil {
					targetIDs = append(targetIDs, pid)
				}
			}
		}

	case "DIVISION":
		if targetVal == "" {
			return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
				Success: false,
				Message: "Pilih divisi tujuan terlebih dahulu",
			})
		}
		targetLabel = "Divisi " + targetVal
		if rows, err := h.DB.Query(`SELECT id FROM participants WHERE LOWER(division) = LOWER(?)`, targetVal); err == nil {
			defer rows.Close()
			for rows.Next() {
				var pid int64
				if err := rows.Scan(&pid); err == nil {
					targetIDs = append(targetIDs, pid)
				}
			}
		}

	case "PARTICIPANT":
		idSet := map[int64]bool{}
		for _, pid := range req.ParticipantIDs {
			if pid > 0 && !idSet[pid] {
				idSet[pid] = true
				targetIDs = append(targetIDs, pid)
			}
		}
		if targetVal != "" {
			if pid, err := strconv.ParseInt(targetVal, 10, 64); err == nil && pid > 0 && !idSet[pid] {
				idSet[pid] = true
				targetIDs = append(targetIDs, pid)
			}
		}
		if len(targetIDs) == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
				Success: false,
				Message: "Pilih minimal 1 peserta tujuan",
			})
		}
		names := make([]string, 0, len(targetIDs))
		for _, pid := range targetIDs {
			var nm string
			if err := h.DB.QueryRow(`SELECT full_name FROM participants WHERE id = ?`, pid).Scan(&nm); err == nil && nm != "" {
				names = append(names, nm)
			}
		}
		if len(names) == 1 {
			targetLabel = names[0]
		} else if len(names) > 1 {
			targetLabel = fmt.Sprintf("%s +%d lainnya", names[0], len(names)-1)
		} else {
			targetLabel = fmt.Sprintf("%d Peserta", len(targetIDs))
		}
	default:
		targetType = "ALL"
		targetLabel = "Semua Peserta"
	}

	// 1. Immediately dispatch realtime SSE alert to connected browsers
	alertID := time.Now().UnixMilli()
	ssePayload := fiber.Map{
		"id":                     alertID,
		"title":                  req.Title,
		"body":                   req.Body,
		"target_type":            targetType,
		"target_value":           targetVal,
		"target_label":           targetLabel,
		"target_participant_ids": targetIDs,
		"url":                    req.URL,
		"urgent":                 req.Urgent,
		"sent_by":                sentBy,
		"sent_at_ms":             alertID,
	}
	h.setLatestPushAlert(ssePayload)
	h.Hub.Broadcast("push_alert", ssePayload)

	// 2. Query matching Web Push subscriptions
	subs := h.queryTargetPushSubscriptions(targetType, targetIDs)

	delivered := 0
	failed := 0
	lastPushErr := ""
	pubKey, privKey, vapidErr := h.ensureVAPIDKeys()

	if vapidErr == nil && len(subs) > 0 {
		pushJSON, _ := json.Marshal(fiber.Map{
			"id":     alertID,
			"title":  req.Title,
			"body":   req.Body,
			"url":    req.URL,
			"urgent": req.Urgent,
			"tag":    fmt.Sprintf("elokhub-%d", alertID),
		})

		var mu sync.Mutex
		var wg sync.WaitGroup
		sem := make(chan struct{}, 10)
		staleEndpoints := make([]string, 0)
		client := &http.Client{Timeout: 12 * time.Second}

		for _, s := range subs {
			wg.Add(1)
			sem <- struct{}{}
			go func(sub pushSubRow) {
				defer wg.Done()
				defer func() { <-sem }()

				wpSub := &webpush.Subscription{
					Endpoint: sub.Endpoint,
					Keys: webpush.Keys{
						P256dh: sub.P256dh,
						Auth:   sub.Auth,
					},
				}
				// NOTE: webpush-go automatically prepends "mailto:" to non-https Subscriber values.
				// Passing a bare email ensures valid VAPID claim "sub": "mailto:panitia@elokprinting.com".
				resp, err := webpush.SendNotification(pushJSON, wpSub, &webpush.Options{
					Subscriber:      "panitia@elokprinting.com",
					VAPIDPublicKey:  pubKey,
					VAPIDPrivateKey: privKey,
					TTL:             86400,
					Urgency:         webpush.UrgencyHigh,
					HTTPClient:      client,
				})
				if err != nil {
					mu.Lock()
					failed++
					if lastPushErr == "" {
						lastPushErr = err.Error()
					}
					mu.Unlock()
					return
				}
				defer func() {
					_ = resp.Body.Close()
				}()

				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					_, _ = io.Copy(io.Discard, resp.Body)
					mu.Lock()
					delivered++
					mu.Unlock()
				} else {
					errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 240))
					mu.Lock()
					failed++
					if lastPushErr == "" {
						snippet := strings.TrimSpace(string(errBody))
						if snippet != "" {
							lastPushErr = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, snippet)
						} else {
							lastPushErr = fmt.Sprintf("HTTP %d", resp.StatusCode)
						}
					}
					if resp.StatusCode == http.StatusGone || resp.StatusCode == http.StatusNotFound {
						staleEndpoints = append(staleEndpoints, sub.Endpoint)
					}
					mu.Unlock()
				}
			}(s)
		}
		wg.Wait()

		for _, ep := range staleEndpoints {
			_, _ = h.DB.Exec(`DELETE FROM push_subscriptions WHERE endpoint = ?`, ep)
		}
		if lastPushErr != "" {
			fmt.Printf("[push] delivery error (%d ok, %d failed): %s\n", delivered, failed, lastPushErr)
		}
	}

	// 3. Persist dispatch log
	res, _ := h.DB.Exec(`
		INSERT INTO push_logs (title, body, target_type, target_value, target_label, sent_by, push_total, push_delivered, push_failed)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, req.Title, req.Body, targetType, targetVal, targetLabel, sentBy, len(subs), delivered, failed)
	var logID int64
	if res != nil {
		logID, _ = res.LastInsertId()
	}

	msg := fmt.Sprintf("Notifikasi dikirim ke %s (%d/%d HP push terkirim)", targetLabel, delivered, len(subs))
	if len(subs) == 0 {
		msg = fmt.Sprintf("Notifikasi realtime dikirim ke %s (0 HP terdaftar push latar)", targetLabel)
	} else if failed > 0 && delivered == 0 && lastPushErr != "" {
		msg = fmt.Sprintf("Notif realtime aktif, namun push latar gagal (%s)", lastPushErr)
	}

	return c.JSON(models.APIResponse{
		Success: true,
		Message: msg,
		Data: fiber.Map{
			"log_id":        logID,
			"target_label":  targetLabel,
			"push_total":    len(subs),
			"delivered":     delivered,
			"failed":        failed,
			"last_error":    lastPushErr,
			"sse_broadcast": true,
		},
	})
}

func (h *Handler) queryTargetPushSubscriptions(targetType string, targetIDs []int64) []pushSubRow {
	subs := make([]pushSubRow, 0)
	var rows *sql.Rows
	var err error

	if targetType == "ALL" {
		rows, err = h.DB.Query(`SELECT id, endpoint, p256dh, auth, participant_id FROM push_subscriptions`)
	} else {
		if len(targetIDs) == 0 {
			return subs
		}
		placeholders := make([]string, len(targetIDs))
		args := make([]interface{}, len(targetIDs))
		for i, id := range targetIDs {
			placeholders[i] = "?"
			args[i] = id
		}
		query := fmt.Sprintf(
			`SELECT id, endpoint, p256dh, auth, participant_id FROM push_subscriptions WHERE participant_id IN (%s)`,
			strings.Join(placeholders, ","),
		)
		rows, err = h.DB.Query(query, args...)
	}

	if err != nil || rows == nil {
		return subs
	}
	defer rows.Close()
	for rows.Next() {
		var s pushSubRow
		if err := rows.Scan(&s.ID, &s.Endpoint, &s.P256dh, &s.Auth, &s.ParticipantID); err == nil {
			subs = append(subs, s)
		}
	}
	return subs
}
