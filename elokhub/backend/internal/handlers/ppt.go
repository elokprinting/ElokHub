package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"elokhub/backend/internal/models"
	"elokhub/backend/internal/pptx"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func detectStageImageExt(data []byte) (string, bool) {
	switch http.DetectContentType(data) {
	case "image/png":
		return ".png", true
	case "image/jpeg":
		return ".jpg", true
	case "image/webp":
		return ".webp", true
	case "image/gif":
		return ".gif", true
	default:
		return "", false
	}
}

func (h *Handler) resolvedPPTDir() string {
	if strings.TrimSpace(h.Cfg.PPTDir) != "" {
		return h.Cfg.PPTDir
	}
	return filepath.Join(filepath.Dir(h.Cfg.MaterialsDir), "ppt")
}

func (h *Handler) AdminListPPTDecks(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`
		SELECT id, title, original_name, slide_count, folder_name, theme_bg_url, theme_accent, uploaded_by, created_at
		FROM ppt_decks
		ORDER BY id DESC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat daftar deck PPT")
	}
	defer rows.Close()

	decks := make([]models.PPTDeck, 0)
	for rows.Next() {
		var d models.PPTDeck
		if err := rows.Scan(&d.ID, &d.Title, &d.OriginalName, &d.SlideCount, &d.FolderName, &d.ThemeBgURL, &d.ThemeAccent, &d.UploadedBy, &d.CreatedAt); err == nil {
			decks = append(decks, d)
		}
	}
	return okJSON(c, "OK", decks)
}

func (h *Handler) AdminGetPPTDeck(c *fiber.Ctx) error {
	id := c.Params("id")
	var d models.PPTDeck
	if err := h.DB.QueryRow(`
		SELECT id, title, original_name, slide_count, folder_name, theme_bg_url, theme_accent, uploaded_by, created_at
		FROM ppt_decks WHERE id = ?`, id).Scan(&d.ID, &d.Title, &d.OriginalName, &d.SlideCount, &d.FolderName, &d.ThemeBgURL, &d.ThemeAccent, &d.UploadedBy, &d.CreatedAt); err != nil {
		return errJSON(c, fiber.StatusNotFound, "deck PPT tidak ditemukan")
	}

	slides, err := h.queryDeckSlides(d.ID, true)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat isi slide PPT")
	}
	return okJSON(c, "OK", fiber.Map{
		"deck":   d,
		"slides": slides,
	})
}

func (h *Handler) AdminImportPPT(c *fiber.Ctx) error {
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		return errJSON(c, fiber.StatusBadRequest, "pilih file PowerPoint (.pptx) terlebih dahulu")
	}

	origName := filepath.Base(fh.Filename)
	if strings.ToLower(filepath.Ext(origName)) != ".pptx" {
		return errJSON(c, fiber.StatusBadRequest, "format wajib berupa file PowerPoint modern (.pptx)")
	}
	if fh.Size > 100*1024*1024 {
		return errJSON(c, fiber.StatusRequestEntityTooLarge, "ukuran file PPTX melebihi 100 MB")
	}

	src, err := fh.Open()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membaca file PPTX")
	}
	defer src.Close()

	rawBytes, err := io.ReadAll(io.LimitReader(src, 100*1024*1024+1))
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat data PPTX")
	}
	if len(rawBytes) > 100*1024*1024 {
		return errJSON(c, fiber.StatusRequestEntityTooLarge, "ukuran file PPTX melebihi batas")
	}

	folderName := uuid.NewString()
	mediaOutDir := filepath.Join(h.resolvedPPTDir(), folderName)
	parsedSlides, deckTheme, err := pptx.ParsePPTXWithTheme(bytes.NewReader(rawBytes), int64(len(rawBytes)), mediaOutDir, "/uploads/ppt/"+folderName)
	if err != nil {
		_ = os.RemoveAll(mediaOutDir)
		return errJSON(c, fiber.StatusBadRequest, err.Error())
	}

	renderedFullHD := false
	if strings.ToLower(strings.TrimSpace(c.FormValue("render_mode"))) != "text_only" {
		if renderedCount, rErr := pptx.RenderPPTXSlidesToPNG(rawBytes, mediaOutDir); rErr == nil && renderedCount == len(parsedSlides) && renderedCount > 0 {
			renderedFullHD = true
			for idx := range parsedSlides {
				parsedSlides[idx].ImageURL = fmt.Sprintf("/uploads/ppt/%s/render_%03d.png", folderName, parsedSlides[idx].SlideNumber)
				parsedSlides[idx].LayoutHint = "FULL_IMAGE"
			}
		}
	}

	title := sanitizeText(c.FormValue("title"), 120)
	if title == "" {
		title = strings.TrimSuffix(origName, filepath.Ext(origName))
		title = strings.ReplaceAll(title, "_", " ")
	}
	uploadedBy := sanitizeText(c.FormValue("uploaded_by"), 60)
	if uploadedBy == "" {
		uploadedBy = "Operator"
	}

	tx, err := h.DB.Begin()
	if err != nil {
		_ = os.RemoveAll(mediaOutDir)
		return errJSON(c, fiber.StatusInternalServerError, "gagal memulai transaksi database")
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
		INSERT INTO ppt_decks (title, original_name, slide_count, folder_name, theme_bg_url, theme_accent, uploaded_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		title, origName, len(parsedSlides), folderName, deckTheme.ThemeBgURL, deckTheme.ThemeAccent, uploadedBy, nowWIBString(),
	)
	if err != nil {
		_ = os.RemoveAll(mediaOutDir)
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan deck PPT")
	}
	deckID, _ := res.LastInsertId()

	slides := make([]models.PPTSlide, 0, len(parsedSlides))
	for _, ps := range parsedSlides {
		bulletsBytes, _ := json.Marshal(ps.Bullets)
		sRes, err := tx.Exec(`
			INSERT INTO ppt_slides (deck_id, slide_number, badge, title, subtitle, bullets_json, notes, image_url, layout_hint)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			deckID, ps.SlideNumber, ps.Badge, ps.Title, ps.Subtitle, string(bulletsBytes), ps.Notes, ps.ImageURL, ps.LayoutHint,
		)
		if err != nil {
			_ = os.RemoveAll(mediaOutDir)
			return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan slide PPT")
		}
		sid, _ := sRes.LastInsertId()
		slides = append(slides, models.PPTSlide{
			ID:          sid,
			DeckID:      deckID,
			SlideNumber: ps.SlideNumber,
			Badge:       ps.Badge,
			Title:       ps.Title,
			Subtitle:    ps.Subtitle,
			Bullets:     ps.Bullets,
			Notes:       ps.Notes,
			ImageURL:    ps.ImageURL,
			LayoutHint:  ps.LayoutHint,
		})
	}

	if err := tx.Commit(); err != nil {
		_ = os.RemoveAll(mediaOutDir)
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyelesaikan penyimpanan PPT")
	}

	if strings.EqualFold(strings.TrimSpace(c.FormValue("apply_theme")), "true") && deckTheme.ThemeBgURL != "" {
		st := h.getStageState()
		st.BgPreset = "CUSTOM_IMAGE"
		st.BgImageURL = deckTheme.ThemeBgURL
		st.BgOverlayAlpha = 25
		if err := h.saveStageState(st); err == nil {
			h.Hub.Broadcast("stage_updated", st)
		}
	}

	deck := models.PPTDeck{
		ID:           deckID,
		Title:        title,
		OriginalName: origName,
		SlideCount:   len(slides),
		FolderName:   folderName,
		ThemeBgURL:   deckTheme.ThemeBgURL,
		ThemeAccent:  deckTheme.ThemeAccent,
		UploadedBy:   uploadedBy,
		CreatedAt:    nowWIBString(),
	}
	h.Hub.Broadcast("ppt_updated", fiber.Map{"deck_id": deckID})
	msg := "PPT berhasil diimpor sesuai jumlah slide"
	if renderedFullHD {
		msg = "PPT berhasil dirender Full HD (100% persis desain asli)"
	}
	return okJSON(c, msg, fiber.Map{
		"deck":          deck,
		"slides":        slides,
		"rendered_full": renderedFullHD,
	})
}

func (h *Handler) AdminImportPPTImages(c *fiber.Ctx) error {
	form, err := c.MultipartForm()
	if err != nil || form == nil || len(form.File["files"]) == 0 {
		return errJSON(c, fiber.StatusBadRequest, "pilih minimal 1 gambar slide (PNG/JPG/WebP)")
	}
	files := form.File["files"]
	if len(files) > 100 {
		return errJSON(c, fiber.StatusBadRequest, "maksimal 100 gambar slide per deck")
	}

	title := sanitizeText(c.FormValue("title"), 120)
	if title == "" {
		firstBase := strings.TrimSuffix(filepath.Base(files[0].Filename), filepath.Ext(files[0].Filename))
		title = sanitizeText(strings.ReplaceAll(firstBase, "_", " "), 120)
		if title == "" {
			title = "Deck Slide Gambar"
		}
	}
	uploadedBy := sanitizeText(c.FormValue("uploaded_by"), 60)
	if uploadedBy == "" {
		uploadedBy = "Operator"
	}

	folderName := uuid.NewString()
	mediaOutDir := filepath.Join(h.resolvedPPTDir(), folderName)
	if err := os.MkdirAll(mediaOutDir, 0755); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyiapkan folder slide gambar")
	}

	parsed := make([]pptx.ParsedSlide, 0, len(files))
	for i, fh := range files {
		if fh.Size > 20*1024*1024 {
			_ = os.RemoveAll(mediaOutDir)
			return errJSON(c, fiber.StatusRequestEntityTooLarge, "ukuran satu slide gambar melebihi 20 MB")
		}
		rc, err := fh.Open()
		if err != nil {
			_ = os.RemoveAll(mediaOutDir)
			return errJSON(c, fiber.StatusInternalServerError, "gagal membuka gambar slide")
		}
		data, err := io.ReadAll(io.LimitReader(rc, 20*1024*1024+1))
		_ = rc.Close()
		if err != nil || len(data) > 20*1024*1024 {
			_ = os.RemoveAll(mediaOutDir)
			return errJSON(c, fiber.StatusBadRequest, "gambar slide melebihi batas atau rusak")
		}
		ext, ok := detectStageImageExt(data)
		if !ok {
			_ = os.RemoveAll(mediaOutDir)
			return errJSON(c, fiber.StatusBadRequest, "semua slide gambar harus format PNG, JPG, WebP, atau GIF")
		}
		fn := fmt.Sprintf("slide_%03d%s", i+1, ext)
		if err := os.WriteFile(filepath.Join(mediaOutDir, fn), data, 0644); err != nil {
			_ = os.RemoveAll(mediaOutDir)
			return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan gambar slide")
		}
		slideName := strings.TrimSuffix(filepath.Base(fh.Filename), filepath.Ext(fh.Filename))
		slideName = strings.TrimSpace(strings.ReplaceAll(slideName, "_", " "))
		if slideName == "" {
			slideName = fmt.Sprintf("Slide %d", i+1)
		}
		parsed = append(parsed, pptx.ParsedSlide{
			SlideNumber: i + 1,
			Badge:       title,
			Title:       slideName,
			Bullets:     []string{},
			ImageURL:    "/uploads/ppt/" + folderName + "/" + fn,
			LayoutHint:  "FULL_IMAGE",
		})
	}

	tx, err := h.DB.Begin()
	if err != nil {
		_ = os.RemoveAll(mediaOutDir)
		return errJSON(c, fiber.StatusInternalServerError, "gagal memulai transaksi database")
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
		INSERT INTO ppt_decks (title, original_name, slide_count, folder_name, uploaded_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		title, "IMAGE_DECK", len(parsed), folderName, uploadedBy, nowWIBString(),
	)
	if err != nil {
		_ = os.RemoveAll(mediaOutDir)
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan deck gambar")
	}
	deckID, _ := res.LastInsertId()

	slides := make([]models.PPTSlide, 0, len(parsed))
	for _, ps := range parsed {
		sRes, err := tx.Exec(`
			INSERT INTO ppt_slides (deck_id, slide_number, badge, title, subtitle, bullets_json, notes, image_url, layout_hint)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			deckID, ps.SlideNumber, ps.Badge, ps.Title, "", "[]", "", ps.ImageURL, ps.LayoutHint,
		)
		if err != nil {
			_ = os.RemoveAll(mediaOutDir)
			return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan slide gambar")
		}
		sid, _ := sRes.LastInsertId()
		slides = append(slides, models.PPTSlide{
			ID:          sid,
			DeckID:      deckID,
			SlideNumber: ps.SlideNumber,
			Badge:       ps.Badge,
			Title:       ps.Title,
			Bullets:     []string{},
			ImageURL:    ps.ImageURL,
			LayoutHint:  ps.LayoutHint,
		})
	}

	if err := tx.Commit(); err != nil {
		_ = os.RemoveAll(mediaOutDir)
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyelesaikan penyimpanan deck gambar")
	}

	deck := models.PPTDeck{
		ID:           deckID,
		Title:        title,
		OriginalName: "IMAGE_DECK",
		SlideCount:   len(slides),
		FolderName:   folderName,
		UploadedBy:   uploadedBy,
		CreatedAt:    nowWIBString(),
	}
	h.Hub.Broadcast("ppt_updated", fiber.Map{"deck_id": deckID})
	return okJSON(c, "Slide gambar full berhasil diimpor", fiber.Map{
		"deck":   deck,
		"slides": slides,
	})
}

func (h *Handler) AdminUpdatePPTSlide(c *fiber.Ctx) error {
	slideID := c.Params("id")
	var body struct {
		Badge      string   `json:"badge"`
		Title      string   `json:"title"`
		Subtitle   string   `json:"subtitle"`
		Bullets    []string `json:"bullets"`
		Notes      string   `json:"notes"`
		LayoutHint string   `json:"layout_hint"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format pembaruan slide tidak valid")
	}

	bullets := make([]string, 0, len(body.Bullets))
	for _, b := range body.Bullets {
		trimmed := strings.TrimSpace(b)
		if trimmed != "" {
			bullets = append(bullets, trimmed)
		}
	}
	bulletsBytes, _ := json.Marshal(bullets)

	hint := strings.ToUpper(strings.TrimSpace(body.LayoutHint))
	if hint != "HERO" && hint != "CONTENT" && hint != "SPLIT_IMAGE" && hint != "FULL_IMAGE" {
		hint = "CONTENT"
	}

	res, err := h.DB.Exec(`
		UPDATE ppt_slides
		SET badge = ?, title = ?, subtitle = ?, bullets_json = ?, notes = ?, layout_hint = ?
		WHERE id = ?`,
		strings.TrimSpace(body.Badge), strings.TrimSpace(body.Title), strings.TrimSpace(body.Subtitle),
		string(bulletsBytes), strings.TrimSpace(body.Notes), hint, slideID,
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui slide PPT")
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return errJSON(c, fiber.StatusNotFound, "slide tidak ditemukan")
	}

	h.Hub.Broadcast("ppt_updated", fiber.Map{"slide_id": slideID})
	return okJSON(c, "Slide PPT diperbarui", nil)
}

func (h *Handler) AdminDeletePPTDeck(c *fiber.Ctx) error {
	id := c.Params("id")
	deletedID, _ := strconv.ParseInt(id, 10, 64)
	var folderName, themeBgURL string
	_ = h.DB.QueryRow(`SELECT folder_name, theme_bg_url FROM ppt_decks WHERE id = ?`, id).Scan(&folderName, &themeBgURL)
	if _, err := h.DB.Exec(`DELETE FROM ppt_decks WHERE id = ?`, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus deck PPT")
	}
	if folderName != "" {
		_ = os.RemoveAll(filepath.Join(h.resolvedPPTDir(), folderName))
	}
	// Self-heal stage_state if the deleted deck was active
	st := h.getStageState()
	stageChanged := st.PPTDeckID == deletedID || (deletedID > 0 && st.PPTDeckID == 0)
	// The deck's theme image was just removed from disk: drop it from the
	// projector background instead of leaving a broken image on stage.
	bgFromDeck := st.BgImageURL != "" && ((themeBgURL != "" && st.BgImageURL == themeBgURL) ||
		(folderName != "" && strings.Contains(st.BgImageURL, "/"+folderName+"/")))
	if bgFromDeck {
		st.BgImageURL = ""
		if st.BgPreset == "CUSTOM_IMAGE" {
			st.BgPreset = "ROYAL_PURPLE"
		}
		if err := h.saveStageState(st); err == nil {
			stageChanged = true
		}
	}
	if stageChanged {
		h.Hub.Broadcast("stage_updated", st)
	}
	h.Hub.Broadcast("ppt_updated", fiber.Map{"deleted_deck_id": id})
	return okJSON(c, "Deck PPT dihapus", nil)
}

func (h *Handler) AdminApplyPPTDeckTheme(c *fiber.Ctx) error {
	id := c.Params("id")
	var themeBgURL, title string
	if err := h.DB.QueryRow(`SELECT title, theme_bg_url FROM ppt_decks WHERE id = ?`, id).Scan(&title, &themeBgURL); err != nil {
		return errJSON(c, fiber.StatusNotFound, "deck PPT tidak ditemukan")
	}
	if strings.TrimSpace(themeBgURL) == "" {
		return errJSON(c, fiber.StatusBadRequest, "file PPT ini tidak memiliki gambar background tema khusus")
	}
	st := h.getStageState()
	st.BgPreset = "CUSTOM_IMAGE"
	st.BgImageURL = themeBgURL
	if st.BgOverlayAlpha > 60 {
		st.BgOverlayAlpha = 25
	}
	if err := h.saveStageState(st); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menerapkan tema dari deck PPT")
	}
	h.Hub.Broadcast("stage_updated", st)
	return okJSON(c, "Tema background diterapkan dari "+title, st)
}

func (h *Handler) queryDeckSlides(deckID int64, includeNotes bool) ([]models.PPTSlide, error) {
	rows, err := h.DB.Query(`
		SELECT id, deck_id, slide_number, badge, title, subtitle, bullets_json, notes, image_url, layout_hint
		FROM ppt_slides
		WHERE deck_id = ?
		ORDER BY slide_number ASC`, deckID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	slides := make([]models.PPTSlide, 0)
	for rows.Next() {
		var s models.PPTSlide
		var bJSON string
		if err := rows.Scan(&s.ID, &s.DeckID, &s.SlideNumber, &s.Badge, &s.Title, &s.Subtitle, &bJSON, &s.Notes, &s.ImageURL, &s.LayoutHint); err == nil {
			s.Bullets = make([]string, 0)
			_ = json.Unmarshal([]byte(bJSON), &s.Bullets)
			if !includeNotes {
				s.Notes = ""
			}
			slides = append(slides, s)
		}
	}
	return slides, nil
}

func (h *Handler) getActivePPTSlidePayload(deckID int64, slideNum int) (*models.PPTDeck, *models.PPTSlide) {
	if deckID <= 0 {
		return nil, nil
	}
	var d models.PPTDeck
	if err := h.DB.QueryRow(`
		SELECT id, title, original_name, slide_count, theme_bg_url, theme_accent, uploaded_by, created_at
		FROM ppt_decks WHERE id = ?`, deckID).Scan(&d.ID, &d.Title, &d.OriginalName, &d.SlideCount, &d.ThemeBgURL, &d.ThemeAccent, &d.UploadedBy, &d.CreatedAt); err != nil {
		return nil, nil
	}
	if slideNum <= 0 {
		slideNum = 1
	}
	var s models.PPTSlide
	var bJSON, rawNotes string
	if err := h.DB.QueryRow(`
		SELECT id, deck_id, slide_number, badge, title, subtitle, bullets_json, notes, image_url, layout_hint
		FROM ppt_slides WHERE deck_id = ? AND slide_number = ?`, deckID, slideNum).Scan(
		&s.ID, &s.DeckID, &s.SlideNumber, &s.Badge, &s.Title, &s.Subtitle, &bJSON, &rawNotes, &s.ImageURL, &s.LayoutHint,
	); err != nil {
		return &d, nil
	}
	s.Bullets = make([]string, 0)
	_ = json.Unmarshal([]byte(bJSON), &s.Bullets)
	return &d, &s
}
