package handlers

import (
	"bytes"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"elokhub/backend/internal/config"
	"elokhub/backend/internal/models"

	"github.com/gofiber/fiber/v2"
)

const maxAudioUploadBytes = 35 * 1024 * 1024 // 35 MB

func ResolveAudioDir(cfg *config.Config) string {
	if strings.TrimSpace(cfg.AudioDir) != "" {
		return cfg.AudioDir
	}
	if strings.TrimSpace(cfg.MaterialsDir) != "" {
		return filepath.Join(filepath.Dir(cfg.MaterialsDir), "audio")
	}
	return "./storage/uploads/audio"
}

func detectAudioFormat(header []byte, origExt string) (ext string, mime string, ok bool) {
	if len(header) >= 12 && bytes.HasPrefix(header, []byte("RIFF")) && bytes.Equal(header[8:12], []byte("WAVE")) {
		return ".wav", "audio/wav", true
	}
	if len(header) >= 4 && bytes.HasPrefix(header, []byte("OggS")) {
		return ".ogg", "audio/ogg", true
	}
	if len(header) >= 4 && bytes.HasPrefix(header, []byte("fLaC")) {
		return ".flac", "audio/flac", true
	}
	if len(header) >= 3 && bytes.HasPrefix(header, []byte("ID3")) {
		return ".mp3", "audio/mpeg", true
	}
	// Raw MPEG frame sync (MP3 / ADTS AAC)
	if len(header) >= 2 && header[0] == 0xFF && (header[1]&0xE0) == 0xE0 {
		if strings.ToLower(origExt) == ".aac" {
			return ".aac", "audio/aac", true
		}
		return ".mp3", "audio/mpeg", true
	}
	// MP4 / M4A container (ISO Base Media File Format: bytes 4..8 == "ftyp")
	if len(header) >= 8 && bytes.Equal(header[4:8], []byte("ftyp")) {
		return ".m4a", "audio/mp4", true
	}
	// WebM / Matroska audio
	if len(header) >= 4 && bytes.Equal(header[:4], []byte{0x1A, 0x45, 0xDF, 0xA3}) {
		return ".webm", "audio/webm", true
	}
	return "", "", false
}

func normalizeAudioChannel(ch string) string {
	if strings.EqualFold(strings.TrimSpace(ch), "SFX") {
		return "SFX"
	}
	return "BGM"
}

func sanitizeHotkey(s string) string {
	v := strings.TrimSpace(s)
	if len(v) == 1 && v[0] >= '1' && v[0] <= '9' {
		return v
	}
	return ""
}

func (h *Handler) queryAllAudioTracks() ([]models.AudioTrack, error) {
	rows, err := h.DB.Query(`
		SELECT id, title, channel, category, file_url, original_name, mime_type, file_size,
		       duration_sec, trim_start_sec, trim_end_sec, default_vol, fade_in_sec, fade_out_sec,
		       loop_enabled, playback_rate, hotkey, created_at, updated_at
		FROM audio_tracks
		ORDER BY channel ASC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.AudioTrack, 0)
	for rows.Next() {
		var t models.AudioTrack
		var loopInt int
		if err := rows.Scan(
			&t.ID, &t.Title, &t.Channel, &t.Category, &t.FileURL, &t.OriginalName,
			&t.MimeType, &t.FileSize, &t.DurationSec, &t.TrimStartSec, &t.TrimEndSec,
			&t.DefaultVol, &t.FadeInSec, &t.FadeOutSec, &loopInt, &t.PlaybackRate,
			&t.Hotkey, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		t.LoopEnabled = loopInt == 1
		list = append(list, t)
	}
	return list, nil
}

func (h *Handler) AdminListAudioTracks(c *fiber.Ctx) error {
	tracks, err := h.queryAllAudioTracks()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat daftar audio")
	}
	return okJSON(c, "daftar audio", tracks)
}

func (h *Handler) AdminUploadAudioTrack(c *fiber.Ctx) error {
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		return errJSON(c, fiber.StatusBadRequest, "file audio wajib diunggah")
	}
	if fh.Size <= 0 || fh.Size > maxAudioUploadBytes {
		return errJSON(c, fiber.StatusBadRequest, "ukuran file audio maksimal 35 MB")
	}

	src, err := fh.Open()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membuka file audio")
	}
	defer src.Close()

	limited := io.LimitReader(src, maxAudioUploadBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membaca file audio")
	}
	if int64(len(raw)) > maxAudioUploadBytes {
		return errJSON(c, fiber.StatusBadRequest, "ukuran file audio melebihi batas 35 MB")
	}

	origExt := filepath.Ext(fh.Filename)
	ext, mimeType, ok := detectAudioFormat(raw, origExt)
	if !ok {
		return errJSON(c, fiber.StatusBadRequest, "format file harus audio valid (MP3, WAV, OGG, M4A, FLAC, atau WebM)")
	}

	audioDir := ResolveAudioDir(h.Cfg)
	if err := os.MkdirAll(audioDir, 0755); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyiapkan direktori audio")
	}

	hexName, err := randomAssetHex(12)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membuat nama file")
	}
	diskName := fmt.Sprintf("aud_%s%s", hexName, ext)
	diskPath := filepath.Join(audioDir, diskName)
	if err := os.WriteFile(diskPath, raw, 0644); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan file audio")
	}

	baseTitle := strings.TrimSuffix(filepath.Base(fh.Filename), filepath.Ext(fh.Filename))
	title := sanitizeText(c.FormValue("title"), 90)
	if title == "" {
		title = sanitizeText(baseTitle, 90)
	}
	if title == "" {
		title = "Audio Baru"
	}

	channel := normalizeAudioChannel(c.FormValue("channel"))
	category := sanitizeText(c.FormValue("category"), 40)
	if category == "" {
		if channel == "SFX" {
			category = "Efek"
		} else {
			category = "Latar"
		}
	}

	durationSec, _ := strconv.ParseFloat(strings.TrimSpace(c.FormValue("duration_sec")), 64)
	if durationSec < 0 {
		durationSec = 0
	}

	defaultVol := 0.85
	fadeIn := 1.5
	fadeOut := 2.0
	loopInt := 1
	if channel == "SFX" {
		defaultVol = 1.0
		fadeIn = 0
		fadeOut = 0.2
		loopInt = 0
	}
	hotkey := sanitizeHotkey(c.FormValue("hotkey"))
	fileURL := "/uploads/audio/" + diskName

	res, err := h.DB.Exec(`
		INSERT INTO audio_tracks (
			title, channel, category, file_url, original_name, mime_type, file_size,
			duration_sec, trim_start_sec, trim_end_sec, default_vol, fade_in_sec, fade_out_sec,
			loop_enabled, playback_rate, hotkey
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, 1.0, ?)`,
		title, channel, category, fileURL, sanitizeText(fh.Filename, 140), mimeType, int64(len(raw)),
		durationSec, durationSec, defaultVol, fadeIn, fadeOut, loopInt, hotkey,
	)
	if err != nil {
		_ = os.Remove(diskPath)
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan metadata audio")
	}
	newID, _ := res.LastInsertId()

	h.Hub.Broadcast("audio_updated", fiber.Map{"id": newID})
	return okJSON(c, "audio diunggah", models.AudioTrack{
		ID:           newID,
		Title:        title,
		Channel:      channel,
		Category:     category,
		FileURL:      fileURL,
		OriginalName: sanitizeText(fh.Filename, 140),
		MimeType:     mimeType,
		FileSize:     int64(len(raw)),
		DurationSec:  durationSec,
		TrimStartSec: 0,
		TrimEndSec:   durationSec,
		DefaultVol:   defaultVol,
		FadeInSec:    fadeIn,
		FadeOutSec:   fadeOut,
		LoopEnabled:  loopInt == 1,
		PlaybackRate: 1.0,
		Hotkey:       hotkey,
	})
}

func (h *Handler) AdminUpdateAudioTrack(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "id audio tidak valid")
	}

	var req struct {
		Title        string  `json:"title"`
		Channel      string  `json:"channel"`
		Category     string  `json:"category"`
		DurationSec  float64 `json:"duration_sec"`
		TrimStartSec float64 `json:"trim_start_sec"`
		TrimEndSec   float64 `json:"trim_end_sec"`
		DefaultVol   float64 `json:"default_vol"`
		FadeInSec    float64 `json:"fade_in_sec"`
		FadeOutSec   float64 `json:"fade_out_sec"`
		LoopEnabled  bool    `json:"loop_enabled"`
		PlaybackRate float64 `json:"playback_rate"`
		Hotkey       string  `json:"hotkey"`
	}
	if err := c.BodyParser(&req); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format pengaturan audio tidak valid")
	}

	title := sanitizeText(req.Title, 90)
	if title == "" {
		return errJSON(c, fiber.StatusBadRequest, "judul audio wajib diisi")
	}
	channel := normalizeAudioChannel(req.Channel)
	category := sanitizeText(req.Category, 40)
	if category == "" {
		category = "Umum"
	}

	dur := clampFloat(req.DurationSec, 0, 7200)
	trimStart := clampFloat(req.TrimStartSec, 0, 7200)
	trimEnd := clampFloat(req.TrimEndSec, 0, 7200)
	if trimEnd > 0 && trimEnd <= trimStart {
		trimEnd = 0
	}
	vol := clampFloat(req.DefaultVol, 0, 1.5)
	fadeIn := clampFloat(req.FadeInSec, 0, 12)
	fadeOut := clampFloat(req.FadeOutSec, 0, 12)
	rate := clampFloat(req.PlaybackRate, 0.5, 1.5)
	if rate == 0 {
		rate = 1.0
	}
	loopInt := 0
	if req.LoopEnabled {
		loopInt = 1
	}
	hotkey := sanitizeHotkey(req.Hotkey)

	res, err := h.DB.Exec(`
		UPDATE audio_tracks
		SET title = ?, channel = ?, category = ?, duration_sec = ?, trim_start_sec = ?, trim_end_sec = ?,
		    default_vol = ?, fade_in_sec = ?, fade_out_sec = ?, loop_enabled = ?, playback_rate = ?, hotkey = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		title, channel, category, dur, trimStart, trimEnd, vol, fadeIn, fadeOut, loopInt, rate, hotkey, id,
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui audio")
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return errJSON(c, fiber.StatusNotFound, "audio tidak ditemukan")
	}

	h.Hub.Broadcast("audio_updated", fiber.Map{"id": id})
	return okJSON(c, "pengaturan audio disimpan", fiber.Map{"id": id})
}

func (h *Handler) AdminDeleteAudioTrack(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "id audio tidak valid")
	}

	var fileURL string
	if err := h.DB.QueryRow(`SELECT file_url FROM audio_tracks WHERE id = ?`, id).Scan(&fileURL); err != nil {
		if err == sql.ErrNoRows {
			return errJSON(c, fiber.StatusNotFound, "audio tidak ditemukan")
		}
		return errJSON(c, fiber.StatusInternalServerError, "gagal memeriksa audio")
	}

	if _, err := h.DB.Exec(`DELETE FROM audio_tracks WHERE id = ?`, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus audio")
	}

	if strings.HasPrefix(fileURL, "/uploads/audio/") {
		base := filepath.Base(fileURL)
		if base != "" && base != "." && base != ".." {
			_ = os.Remove(filepath.Join(ResolveAudioDir(h.Cfg), base))
		}
	}

	h.Hub.Broadcast("audio_updated", fiber.Map{"deleted_id": id})
	return okJSON(c, "audio dihapus", fiber.Map{"id": id})
}

// AdminDispatchAudioCue relays live Sound Desk commands via SSE to /stage when
// Operator chooses Panggung (/stage) or Keduanya as audio output.
func (h *Handler) AdminDispatchAudioCue(c *fiber.Ctx) error {
	var payload map[string]interface{}
	if err := c.BodyParser(&payload); err != nil || payload == nil {
		return errJSON(c, fiber.StatusBadRequest, "format cue audio tidak valid")
	}
	action, _ := payload["action"].(string)
	action = strings.TrimSpace(action)
	if action == "" {
		return errJSON(c, fiber.StatusBadRequest, "aksi cue audio wajib diisi")
	}
	h.Hub.Broadcast("audio_cue", payload)
	return okJSON(c, "cue audio dikirim", fiber.Map{"action": action})
}
