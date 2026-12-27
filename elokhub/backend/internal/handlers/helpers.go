package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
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

func defaultHubTheme() models.HubThemeConfig {
	return models.HubThemeConfig{
		Preset:      "xpansion_purple",
		Primary:     "#661190",
		Secondary:   "#911CCB",
		Accent:      "#AF6CDA",
		Deep:        "#2B0942",
		Gold:        "#F5CB5C",
		SurfaceBg:   "#F4F2FA",
		DefaultMode: "dark",
		LockMode:    false,
	}
}

func sanitizeHubTheme(raw string) (models.HubThemeConfig, error) {
	def := defaultHubTheme()
	var parsed models.HubThemeConfig
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return def, err
	}
	preset := sanitizeText(parsed.Preset, 40)
	if preset == "" {
		preset = "custom"
	}
	mode := strings.ToLower(strings.TrimSpace(parsed.DefaultMode))
	if mode != "light" && mode != "dark" {
		mode = def.DefaultMode
	}
	return models.HubThemeConfig{
		Preset:      preset,
		Primary:     sanitizeHexColor(parsed.Primary, def.Primary),
		Secondary:   sanitizeHexColor(parsed.Secondary, def.Secondary),
		Accent:      sanitizeHexColor(parsed.Accent, def.Accent),
		Deep:        sanitizeHexColor(parsed.Deep, def.Deep),
		Gold:        sanitizeHexColor(parsed.Gold, def.Gold),
		SurfaceBg:   sanitizeHexColor(parsed.SurfaceBg, def.SurfaceBg),
		DefaultMode: mode,
		LockMode:    parsed.LockMode,
	}, nil
}

func (h *Handler) getHubTheme() models.HubThemeConfig {
	var raw string
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'hub_theme_json'`).Scan(&raw)
	if strings.TrimSpace(raw) == "" {
		return defaultHubTheme()
	}
	cfg, err := sanitizeHubTheme(raw)
	if err != nil {
		return defaultHubTheme()
	}
	return cfg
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

const MaxProjectorScreens = 4

func normalizeScreenID(id int) int {
	if id < 1 || id > MaxProjectorScreens {
		return 1
	}
	return id
}

func defaultScreenMeta(screenID int) (label string, mode string) {
	switch screenID {
	case 2:
		return "Timer & Sesi", "TIMER_FOCUS"
	case 3:
		return "Photo Wall", "PHOTO_WALL"
	case 4:
		return "Rundown", "RUNDOWN_DAY1"
	default:
		return "Utama · Slide", "WELCOME"
	}
}

func normalizeStageStateDefaults(st models.StageState, screenID int) models.StageState {
	defLabel, defMode := defaultScreenMeta(screenID)
	st.ScreenID = screenID
	if strings.TrimSpace(st.ScreenLabel) == "" {
		st.ScreenLabel = defLabel
	}
	if st.Mode == "" {
		st.Mode = defMode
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
	return st
}

func (h *Handler) getStageScreens() map[string]models.StageState {
	var legacyRaw string
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'stage_state_json'`).Scan(&legacyRaw)
	var legacy models.StageState
	_ = json.Unmarshal([]byte(legacyRaw), &legacy)

	var screensRaw string
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'stage_screens_json'`).Scan(&screensRaw)
	stored := make(map[string]models.StageState)
	if strings.TrimSpace(screensRaw) != "" {
		_ = json.Unmarshal([]byte(screensRaw), &stored)
	}

	result := make(map[string]models.StageState, MaxProjectorScreens)
	healed := false
	for i := 1; i <= MaxProjectorScreens; i++ {
		key := fmt.Sprintf("%d", i)
		st, ok := stored[key]
		if !ok && i == 1 && legacy.Mode != "" {
			st = legacy
		}
		// Keep screen 1 aligned with legacy stage_state_json if legacy is newer
		if i == 1 && legacy.UpdatedAtMs > st.UpdatedAtMs && legacy.Mode != "" {
			st = legacy
		}
		st = normalizeStageStateDefaults(st, i)
		if st.PPTDeckID > 0 {
			var exists int64
			if err := h.DB.QueryRow(`SELECT id FROM ppt_decks WHERE id = ?`, st.PPTDeckID).Scan(&exists); err != nil {
				st.PPTDeckID = 0
				st.PPTSlideNumber = 1
				if st.Mode == "PPT_SLIDE" {
					st.Mode = "WELCOME"
				}
				healed = true
			}
		}
		result[key] = st
	}
	if healed {
		_ = h.saveStageScreens(result)
	}
	return result
}

func (h *Handler) saveStageScreens(screens map[string]models.StageState) error {
	nowMs := time.Now().UnixMilli()
	cleaned := make(map[string]models.StageState, MaxProjectorScreens)
	for i := 1; i <= MaxProjectorScreens; i++ {
		key := fmt.Sprintf("%d", i)
		st := normalizeStageStateDefaults(screens[key], i)
		if st.UpdatedAtMs == 0 {
			st.UpdatedAtMs = nowMs
		}
		cleaned[key] = st
	}
	b, err := json.Marshal(cleaned)
	if err != nil {
		return err
	}
	if err := h.setSetting("stage_screens_json", string(b)); err != nil {
		return err
	}
	// Mirror Screen 1 to legacy stage_state_json for backward compatibility
	s1 := cleaned["1"]
	b1, err := json.Marshal(s1)
	if err != nil {
		return err
	}
	return h.setSetting("stage_state_json", string(b1))
}

func (h *Handler) getStageStateForScreen(screenID int) models.StageState {
	id := normalizeScreenID(screenID)
	screens := h.getStageScreens()
	return screens[fmt.Sprintf("%d", id)]
}

func (h *Handler) getStageState() models.StageState {
	return h.getStageStateForScreen(1)
}

func (h *Handler) saveStageStateForScreen(screenID int, st models.StageState) (models.StageState, map[string]models.StageState, error) {
	id := normalizeScreenID(screenID)
	screens := h.getStageScreens()
	st.UpdatedAtMs = time.Now().UnixMilli()
	st = normalizeStageStateDefaults(st, id)
	screens[fmt.Sprintf("%d", id)] = st
	if err := h.saveStageScreens(screens); err != nil {
		return st, screens, err
	}
	return st, screens, nil
}

func (h *Handler) saveStageState(st models.StageState) error {
	_, _, err := h.saveStageStateForScreen(1, st)
	return err
}
