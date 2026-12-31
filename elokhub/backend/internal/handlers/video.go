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

const maxStageVideoUploadBytes = 148 * 1024 * 1024 // 148 MB (within 150 MB Fiber BodyLimit)

func ResolveVideoDir(cfg *config.Config) string {
	if strings.TrimSpace(cfg.VideoDir) != "" {
		return cfg.VideoDir
	}
	if strings.TrimSpace(cfg.MaterialsDir) != "" {
		return filepath.Join(filepath.Dir(cfg.MaterialsDir), "videos")
	}
	return "./storage/uploads/videos"
}

func detectVideoFormat(header []byte, origExt string) (ext string, mime string, ok bool) {
	lowerExt := strings.ToLower(strings.TrimSpace(origExt))
	// MP4 / M4V / QuickTime MOV (ISO Base Media File Format: bytes 4..8 == "ftyp")
	if len(header) >= 12 && bytes.Equal(header[4:8], []byte("ftyp")) {
		brand := string(header[8:12])
		if brand == "qt  " || lowerExt == ".mov" {
			return ".mov", "video/quicktime", true
		}
		return ".mp4", "video/mp4", true
	}
	// WebM / Matroska (EBML header)
	if len(header) >= 4 && bytes.Equal(header[:4], []byte{0x1A, 0x45, 0xDF, 0xA3}) {
		return ".webm", "video/webm", true
	}
	// Ogg Video
	if len(header) >= 4 && bytes.HasPrefix(header, []byte("OggS")) {
		return ".ogv", "video/ogg", true
	}
	return "", "", false
}

func (h *Handler) queryAllStageVideos() ([]models.StageVideo, error) {
	rows, err := h.DB.Query(`
		SELECT id, title, file_url, original_name, mime_type, file_size, duration_sec, created_at
		FROM stage_videos
		ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.StageVideo, 0)
	for rows.Next() {
		var v models.StageVideo
		if err := rows.Scan(
			&v.ID, &v.Title, &v.FileURL, &v.OriginalName,
			&v.MimeType, &v.FileSize, &v.DurationSec, &v.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, nil
}

func (h *Handler) AdminListStageVideos(c *fiber.Ctx) error {
	list, err := h.queryAllStageVideos()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat daftar video panggung")
	}
	return okJSON(c, "daftar video panggung", list)
}

func (h *Handler) AdminUploadStageVideo(c *fiber.Ctx) error {
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		return errJSON(c, fiber.StatusBadRequest, "file video wajib diunggah")
	}
	if fh.Size <= 0 || fh.Size > maxStageVideoUploadBytes {
		return errJSON(c, fiber.StatusBadRequest, "ukuran file video maksimal 148 MB")
	}

	src, err := fh.Open()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membuka file video")
	}
	defer src.Close()

	headBuf := make([]byte, 32)
	nHead, readErr := io.ReadFull(src, headBuf)
	if readErr != nil && readErr != io.ErrUnexpectedEOF && readErr != io.EOF {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membaca header file video")
	}
	headBuf = headBuf[:nHead]

	ext, mimeType, ok := detectVideoFormat(headBuf, filepath.Ext(fh.Filename))
	if !ok {
		return errJSON(c, fiber.StatusBadRequest, "format file harus video valid (MP4, WebM, MOV, atau OGV)")
	}

	videoDir := ResolveVideoDir(h.Cfg)
	if err := os.MkdirAll(videoDir, 0755); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyiapkan direktori video")
	}

	hexName, err := randomAssetHex(12)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membuat nama file video")
	}
	diskName := fmt.Sprintf("vid_%s%s", hexName, ext)
	diskPath := filepath.Join(videoDir, diskName)

	dst, err := os.OpenFile(diskPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan file video")
	}

	written, copyErr := io.Copy(dst, io.LimitReader(io.MultiReader(bytes.NewReader(headBuf), src), maxStageVideoUploadBytes+1))
	closeErr := dst.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(diskPath)
		return errJSON(c, fiber.StatusInternalServerError, "gagal menulis file video")
	}
	if written > maxStageVideoUploadBytes {
		_ = os.Remove(diskPath)
		return errJSON(c, fiber.StatusBadRequest, "ukuran file video melebihi batas 148 MB")
	}

	baseTitle := strings.TrimSuffix(filepath.Base(fh.Filename), filepath.Ext(fh.Filename))
	title := sanitizeText(c.FormValue("title"), 100)
	if title == "" {
		title = sanitizeText(baseTitle, 100)
	}
	if title == "" {
		title = "Video Panggung"
	}

	durationSec, _ := strconv.ParseFloat(strings.TrimSpace(c.FormValue("duration_sec")), 64)
	if durationSec < 0 {
		durationSec = 0
	}

	fileURL := "/uploads/videos/" + diskName
	origName := sanitizeText(fh.Filename, 140)
	res, err := h.DB.Exec(`
		INSERT INTO stage_videos (title, file_url, original_name, mime_type, file_size, duration_sec)
		VALUES (?, ?, ?, ?, ?, ?)`,
		title, fileURL, origName, mimeType, written, durationSec,
	)
	if err != nil {
		_ = os.Remove(diskPath)
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan metadata video")
	}
	newID, _ := res.LastInsertId()

	h.Hub.Broadcast("video_updated", fiber.Map{"id": newID})
	return okJSON(c, "video panggung diunggah", models.StageVideo{
		ID:           newID,
		Title:        title,
		FileURL:      fileURL,
		OriginalName: origName,
		MimeType:     mimeType,
		FileSize:     written,
		DurationSec:  durationSec,
	})
}

func (h *Handler) AdminDeleteStageVideo(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "id video tidak valid")
	}

	var fileURL string
	err = h.DB.QueryRow(`SELECT file_url FROM stage_videos WHERE id = ?`, id).Scan(&fileURL)
	if err == sql.ErrNoRows {
		return errJSON(c, fiber.StatusNotFound, "video tidak ditemukan")
	}
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memeriksa video")
	}

	if _, err := h.DB.Exec(`DELETE FROM stage_videos WHERE id = ?`, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus video")
	}

	if strings.HasPrefix(fileURL, "/uploads/videos/") {
		base := filepath.Base(strings.TrimPrefix(fileURL, "/uploads/videos/"))
		if base != "" && base != "." && base != ".." {
			_ = os.Remove(filepath.Join(ResolveVideoDir(h.Cfg), base))
		}
	}

	h.Hub.Broadcast("video_updated", fiber.Map{"deleted_id": id})
	return okJSON(c, "video dihapus", fiber.Map{"id": id})
}
