package handlers

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"elokhub/backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func saveValidatedPhotoUpload(fh *multipart.FileHeader, uploadDir string) (string, error) {
	if fh.Size > 12*1024*1024 {
		return "", fmt.Errorf("ukuran file %s melebihi batas 12 MB", fh.Filename)
	}
	src, err := fh.Open()
	if err != nil {
		return "", fmt.Errorf("gagal membuka file %s", fh.Filename)
	}
	defer src.Close()

	sniff := make([]byte, 512)
	n, _ := io.ReadFull(src, sniff)
	mimeType := http.DetectContentType(sniff[:n])
	var ext string
	switch mimeType {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	default:
		return "", fmt.Errorf("format %s tidak didukung (hanya JPG, PNG, WebP)", fh.Filename)
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("gagal membaca ulang %s", fh.Filename)
	}

	_ = os.MkdirAll(uploadDir, 0755)
	newName := uuid.NewString() + ext
	dstPath := filepath.Join(uploadDir, newName)
	dst, err := os.Create(dstPath)
	if err != nil {
		return "", fmt.Errorf("gagal menyimpan file foto")
	}
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		_ = os.Remove(dstPath)
		return "", fmt.Errorf("gagal menulis data foto")
	}
	_ = dst.Close()
	return newName, nil
}

func sanitizeArchiveName(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "Lainnya"
	}
	r := strings.NewReplacer("/", "-", "\\", "-", ":", "-", "*", "", "?", "", "\"", "", "<", "", ">", "", "|", "")
	return r.Replace(s)
}

func (h *Handler) AdminListAllPhotos(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`
		SELECT id, file_name, source_type, participant_id, uploader_name, uploader_division, caption, category, is_featured, is_approved, created_at
		FROM photos
		WHERE deleted_at = ''
		ORDER BY is_featured DESC, id DESC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat semua foto dokumentasi")
	}
	defer rows.Close()

	photos := make([]models.Photo, 0)
	for rows.Next() {
		var ph models.Photo
		var isFeat, isApp int
		if err := rows.Scan(&ph.ID, &ph.FileName, &ph.SourceType, &ph.ParticipantID, &ph.UploaderName, &ph.UploaderDivision,
			&ph.Caption, &ph.Category, &isFeat, &isApp, &ph.CreatedAt); err == nil {
			ph.URL = "/uploads/photos/" + ph.FileName
			ph.IsFeatured = isFeat == 1
			ph.IsApproved = isApp == 1
			ph.Reactions = map[string]int{"FIRE": 0, "HEART": 0, "CLAP": 0, "SPARKLE": 0}
			photos = append(photos, ph)
		}
	}
	_ = rows.Close()

	for i := range photos {
		rRows, err := h.DB.Query(`SELECT emoji, COUNT(*) FROM photo_reactions WHERE photo_id = ? GROUP BY emoji`, photos[i].ID)
		if err == nil {
			for rRows.Next() {
				var em string
				var cnt int
				if err := rRows.Scan(&em, &cnt); err == nil {
					photos[i].Reactions[em] = cnt
				}
			}
			_ = rRows.Close()
		}
	}

	return okJSON(c, "OK", photos)
}

func (h *Handler) AdminBatchUploadPhotos(c *fiber.Ctx) error {
	form, err := c.MultipartForm()
	if err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format unggahan foto tidak valid")
	}

	files := form.File["photos"]
	if len(files) == 0 {
		files = form.File["photo"]
	}
	if len(files) == 0 {
		return errJSON(c, fiber.StatusBadRequest, "pilih minimal 1 file foto terlebih dahulu")
	}

	caption := clampText(c.FormValue("caption"), 160)
	category := clampText(c.FormValue("category"), 50)
	if category == "" {
		category = "Dokumentasi Panitia"
	}
	uploader := clampText(c.FormValue("uploader_name"), 50)
	if uploader == "" {
		uploader = "FG Andra"
	}
	featInt := 0
	if strings.ToLower(strings.TrimSpace(c.FormValue("is_featured"))) == "true" {
		featInt = 1
	}

	created := make([]fiber.Map, 0, len(files))
	skipped := make([]string, 0)
	for _, fh := range files {
		fileName, saveErr := saveValidatedPhotoUpload(fh, h.Cfg.UploadDir)
		if saveErr != nil {
			skipped = append(skipped, saveErr.Error())
			continue
		}
		res, dbErr := h.DB.Exec(`
			INSERT INTO photos (file_name, source_type, uploader_name, uploader_division, caption, category, is_featured, is_approved, created_at)
			VALUES (?, 'OFFICIAL_FG', ?, 'Dokumentasi', ?, ?, ?, 1, ?)`,
			fileName, uploader, caption, category, featInt, nowWIBString(),
		)
		if dbErr != nil {
			_ = os.Remove(filepath.Join(h.Cfg.UploadDir, fileName))
			skipped = append(skipped, fh.Filename)
			continue
		}
		id, _ := res.LastInsertId()
		created = append(created, fiber.Map{"id": id, "url": "/uploads/photos/" + fileName})
	}

	if len(created) == 0 {
		msg := "tidak ada foto yang berhasil diunggah"
		if len(skipped) > 0 {
			msg = skipped[0]
		}
		return errJSON(c, fiber.StatusBadRequest, msg)
	}

	h.Hub.Broadcast("photo_added", fiber.Map{"batch_count": len(created)})
	return okJSON(c, fmt.Sprintf("%d foto resmi berhasil diunggah!", len(created)), fiber.Map{
		"uploaded": len(created),
		"skipped":  len(skipped),
		"photos":   created,
	})
}

func (h *Handler) AdminUpdatePhotoMeta(c *fiber.Ctx) error {
	id := c.Params("id")
	var body struct {
		Caption      *string `json:"caption"`
		Category     *string `json:"category"`
		UploaderName *string `json:"uploader_name"`
		IsApproved   *bool   `json:"is_approved"`
		IsFeatured   *bool   `json:"is_featured"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format pembaruan foto tidak valid")
	}

	var curCap, curCat, curUp string
	var curApp, curFeat int
	if err := h.DB.QueryRow(`SELECT caption, category, uploader_name, is_approved, is_featured FROM photos WHERE id = ? AND deleted_at = ''`, id).
		Scan(&curCap, &curCat, &curUp, &curApp, &curFeat); err != nil {
		return errJSON(c, fiber.StatusNotFound, "foto tidak ditemukan")
	}

	if body.Caption != nil {
		curCap = clampText(*body.Caption, 160)
	}
	if body.Category != nil && strings.TrimSpace(*body.Category) != "" {
		curCat = clampText(*body.Category, 50)
	}
	if body.UploaderName != nil && strings.TrimSpace(*body.UploaderName) != "" {
		curUp = clampText(*body.UploaderName, 50)
	}
	if body.IsApproved != nil {
		if *body.IsApproved {
			curApp = 1
		} else {
			curApp = 0
		}
	}
	if body.IsFeatured != nil {
		if *body.IsFeatured {
			curFeat = 1
		} else {
			curFeat = 0
		}
	}

	if _, err := h.DB.Exec(`
		UPDATE photos SET caption = ?, category = ?, uploader_name = ?, is_approved = ?, is_featured = ? WHERE id = ?`,
		curCap, curCat, curUp, curApp, curFeat, id,
	); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui metadata foto")
	}
	h.Hub.Broadcast("photo_moderated", fiber.Map{"id": id})
	return okJSON(c, "Metadata foto diperbarui", nil)
}

func (h *Handler) AdminExportPhotosZip(c *fiber.Ctx) error {
	category := strings.TrimSpace(c.Query("category"))
	onlyApproved := strings.ToLower(strings.TrimSpace(c.Query("only_approved"))) == "true"

	rows, err := h.DB.Query(`
		SELECT id, file_name, category, uploader_name
		FROM photos
		WHERE deleted_at = ''
		  AND (? = '' OR ? = 'Semua' OR category = ?)
		  AND (? = 0 OR is_approved = 1)
		ORDER BY category ASC, id ASC`,
		category, category, category, onlyApproved,
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat arsip foto")
	}
	defer rows.Close()

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	added := 0
	for rows.Next() {
		var id int64
		var fn, cat, upName string
		if err := rows.Scan(&id, &fn, &cat, &upName); err != nil {
			continue
		}
		srcPath := filepath.Join(h.Cfg.UploadDir, fn)
		data, readErr := os.ReadFile(srcPath)
		if readErr != nil {
			continue
		}
		ext := filepath.Ext(fn)
		entryName := fmt.Sprintf("%s/%03d_%s%s", sanitizeArchiveName(cat), id, sanitizeArchiveName(upName), ext)
		w, zipErr := zw.Create(entryName)
		if zipErr != nil {
			continue
		}
		_, _ = w.Write(data)
		added++
	}
	_ = zw.Close()

	if added == 0 {
		return errJSON(c, fiber.StatusNotFound, "belum ada file foto fisik yang siap diunduh")
	}

	c.Set("Content-Type", "application/zip")
	c.Set("Content-Disposition", `attachment; filename="dokumentasi_elok2027_xpansion.zip"`)
	return c.Send(buf.Bytes())
}

func (h *Handler) AdminListResolutions(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`
		SELECT n.id, n.participant_id, p.full_name, p.division, n.content, n.show_on_wall, n.updated_at
		FROM participant_notes n
		JOIN participants p ON p.id = n.participant_id
		WHERE n.note_type = 'RESOLUTION_2027'
		ORDER BY n.updated_at DESC, n.id DESC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat resolusi peserta")
	}
	defer rows.Close()

	list := make([]fiber.Map, 0)
	for rows.Next() {
		var id, pid int64
		var name, div, content, upd string
		var show int
		if err := rows.Scan(&id, &pid, &name, &div, &content, &show, &upd); err == nil {
			list = append(list, fiber.Map{
				"id":               id,
				"participant_id":   pid,
				"participant_name": name,
				"division":         div,
				"content":          content,
				"show_on_wall":     show == 1,
				"updated_at":       upd,
			})
		}
	}
	return okJSON(c, "OK", list)
}

func (h *Handler) AdminToggleResolutionWall(c *fiber.Ctx) error {
	id := c.Params("id")
	var cur int
	if err := h.DB.QueryRow(`SELECT show_on_wall FROM participant_notes WHERE id = ?`, id).Scan(&cur); err != nil {
		return errJSON(c, fiber.StatusNotFound, "resolusi tidak ditemukan")
	}
	next := 1
	if cur == 1 {
		next = 0
	}
	if _, err := h.DB.Exec(`UPDATE participant_notes SET show_on_wall = ? WHERE id = ?`, next, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui status resolusi")
	}
	h.Hub.Broadcast("wall_updated", fiber.Map{"resolution_id": id, "show_on_wall": next == 1})
	return okJSON(c, "Visibilitas resolusi diperbarui", fiber.Map{"show_on_wall": next == 1})
}

func (h *Handler) AdminDeleteResolution(c *fiber.Ctx) error {
	id := c.Params("id")
	if _, err := h.DB.Exec(`DELETE FROM participant_notes WHERE id = ?`, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus resolusi")
	}
	h.Hub.Broadcast("wall_updated", fiber.Map{"deleted_resolution": id})
	return okJSON(c, "Resolusi dihapus", nil)
}

func (h *Handler) AdminSpotlightPhoto(c *fiber.Ctx) error {
	idStr := c.Params("id")
	photoID, parseErr := strconv.ParseInt(idStr, 10, 64)
	if parseErr != nil || photoID <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "ID foto tidak valid")
	}
	var fn, upName, upDiv, capTxt, cat, catAt string
	err := h.DB.QueryRow(`
		SELECT file_name, uploader_name, uploader_division, caption, category, created_at
		FROM photos WHERE id = ? AND deleted_at = ''`, photoID).
		Scan(&fn, &upName, &upDiv, &capTxt, &cat, &catAt)
	if err != nil {
		return errJSON(c, fiber.StatusNotFound, "foto tidak ditemukan")
	}

	payload := fiber.Map{
		"photo": fiber.Map{
			"id":                photoID,
			"url":               "/uploads/photos/" + fn,
			"uploader_name":     upName,
			"uploader_division": upDiv,
			"caption":           capTxt,
			"category":          cat,
			"created_at":        catAt,
		},
		"triggered_by":    "Tim Dokumentasi",
		"triggered_at_ms": nowWIB().UnixMilli(),
	}
	h.Hub.Broadcast("wall_spotlight", payload)
	return okJSON(c, "Foto ditampilkan sebagai Spotlight di /wall!", payload)
}
