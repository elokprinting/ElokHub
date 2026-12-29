package handlers

import (
	"database/sql"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"elokhub/backend/internal/config"
	"elokhub/backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func ResolvePhotoboothDir(cfg *config.Config) string {
	base := filepath.Dir(cfg.UploadDir)
	if base == "" || base == "." {
		return filepath.Join("storage", "uploads", "photobooth")
	}
	return filepath.Join(base, "photobooth")
}

func sanitizeHexColor(raw, fallback string) string {
	s := strings.TrimSpace(raw)
	if hexColorRe.MatchString(s) {
		return strings.ToUpper(s)
	}
	return fallback
}

func sanitizeBoothKind(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "BUILTIN_XPANSION":
		return "BUILTIN_XPANSION"
	case "CUSTOM_BG":
		return "CUSTOM_BG"
	default:
		return "CUSTOM_OVERLAY"
	}
}

func sanitizeBoothLayoutScope(raw string) string {
	switch strings.TrimSpace(raw) {
	case "strip3", "strip4", "grid2x2", "story1":
		return strings.TrimSpace(raw)
	default:
		return "ALL"
	}
}

func (h *Handler) ensureBuiltinBoothTemplate() {
	var cnt int
	if err := h.DB.QueryRow(`SELECT COUNT(*) FROM photobooth_templates`).Scan(&cnt); err == nil && cnt == 0 {
		_, _ = h.DB.Exec(`
			INSERT OR IGNORE INTO photobooth_templates (slug, name, subtitle, kind, layout_scope, image_url, border_start, border_end, is_active, is_default, sort_order)
			VALUES
				('xpansion_strip3', 'Xpansion 2027 — Strip 3', 'Bingkai Resmi ASTON Jambi (3 Foto)', 'CUSTOM_OVERLAY', 'strip3', '/photobooth/xpansion-strip3.png', '#B51ED8', '#38BDF8', 1, 1, 1),
				('xpansion_strip4', 'Xpansion 2027 — Strip 4', 'Bingkai Resmi ASTON Jambi (4 Foto)', 'CUSTOM_OVERLAY', 'strip4', '/photobooth/xpansion-strip4.png', '#B51ED8', '#38BDF8', 1, 0, 2),
				('xpansion_grid2x2', 'Xpansion 2027 — Grid 2×2', 'Bingkai Resmi ASTON Jambi (Grid 4 Foto)', 'CUSTOM_OVERLAY', 'grid2x2', '/photobooth/xpansion-grid2x2.png', '#B51ED8', '#38BDF8', 1, 0, 3),
				('xpansion_ig_story', 'Xpansion 2027 — IG Story', 'Bingkai Resmi IG Story 9:16 (1 Foto)', 'CUSTOM_OVERLAY', 'story1', '/photobooth/xpansion-ig-story.png', '#B51ED8', '#38BDF8', 1, 0, 4)`)
	}
}

func (h *Handler) queryPhotoboothTemplates(onlyActive bool) ([]models.PhotoboothTemplate, error) {
	h.ensureBuiltinBoothTemplate()
	q := `
		SELECT id, slug, name, subtitle, kind, layout_scope, image_url, border_start, border_end, is_active, is_default, sort_order, created_at, updated_at
		FROM photobooth_templates`
	if onlyActive {
		q += ` WHERE is_active = 1`
	}
	q += ` ORDER BY is_default DESC, sort_order ASC, id ASC`

	rows, err := h.DB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.PhotoboothTemplate, 0)
	for rows.Next() {
		var t models.PhotoboothTemplate
		var activeInt, defInt int
		if err := rows.Scan(
			&t.ID, &t.Slug, &t.Name, &t.Subtitle, &t.Kind, &t.LayoutScope,
			&t.ImageURL, &t.BorderStart, &t.BorderEnd, &activeInt, &defInt, &t.SortOrder,
			&t.CreatedAt, &t.UpdatedAt,
		); err == nil {
			t.IsActive = activeInt == 1
			t.IsDefault = defInt == 1
			out = append(out, t)
		}
	}
	return out, nil
}

func (h *Handler) removePhotoboothImageIfLocal(imageURL string) {
	if !strings.HasPrefix(imageURL, "/uploads/photobooth/") {
		return
	}
	name := filepath.Base(imageURL)
	if name == "" || name == "." || name == "/" {
		return
	}
	_ = os.Remove(filepath.Join(ResolvePhotoboothDir(h.Cfg), name))
}

func (h *Handler) GetPublicPhotoboothTemplates(c *fiber.Ctx) error {
	list, err := h.queryPhotoboothTemplates(true)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat template photobooth")
	}
	return okJSON(c, "OK", list)
}

func (h *Handler) AdminListPhotoboothTemplates(c *fiber.Ctx) error {
	list, err := h.queryPhotoboothTemplates(false)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat daftar template photobooth")
	}
	return okJSON(c, "OK", list)
}

func (h *Handler) AdminCreatePhotoboothTemplate(c *fiber.Ctx) error {
	name := clampText(c.FormValue("name"), 60)
	if name == "" {
		return errJSON(c, fiber.StatusBadRequest, "nama template photobooth wajib diisi")
	}
	subtitle := clampText(c.FormValue("subtitle"), 80)
	kind := sanitizeBoothKind(c.FormValue("kind"))
	if kind == "BUILTIN_XPANSION" {
		kind = "CUSTOM_OVERLAY"
	}
	layoutScope := sanitizeBoothLayoutScope(c.FormValue("layout_scope"))
	borderStart := sanitizeHexColor(c.FormValue("border_start"), "#B51ED8")
	borderEnd := sanitizeHexColor(c.FormValue("border_end"), "#38BDF8")
	makeDefault := strings.EqualFold(strings.TrimSpace(c.FormValue("is_default")), "true")

	fh, err := c.FormFile("image")
	if err != nil || fh == nil {
		return errJSON(c, fiber.StatusBadRequest, "pilih file gambar template (PNG/JPG/WebP) terlebih dahulu")
	}
	boothDir := ResolvePhotoboothDir(h.Cfg)
	savedName, saveErr := saveValidatedPhotoUpload(fh, boothDir)
	if saveErr != nil {
		return errJSON(c, fiber.StatusBadRequest, saveErr.Error())
	}
	imageURL := "/uploads/photobooth/" + savedName

	var maxSort int
	_ = h.DB.QueryRow(`SELECT COALESCE(MAX(sort_order), 0) FROM photobooth_templates`).Scan(&maxSort)

	if makeDefault {
		_, _ = h.DB.Exec(`UPDATE photobooth_templates SET is_default = 0`)
	}
	defInt := 0
	if makeDefault {
		defInt = 1
	}

	slug := "custom_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	nowStr := nowWIBString()
	res, dbErr := h.DB.Exec(`
		INSERT INTO photobooth_templates (slug, name, subtitle, kind, layout_scope, image_url, border_start, border_end, is_active, is_default, sort_order, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?)`,
		slug, name, subtitle, kind, layoutScope, imageURL, borderStart, borderEnd, defInt, maxSort+1, nowStr, nowStr,
	)
	if dbErr != nil {
		h.removePhotoboothImageIfLocal(imageURL)
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan template photobooth")
	}
	id, _ := res.LastInsertId()

	h.Hub.Broadcast("settings_updated", fiber.Map{"photobooth_updated": true})
	return okJSON(c, "Template photobooth ditambahkan!", models.PhotoboothTemplate{
		ID:          id,
		Slug:        slug,
		Name:        name,
		Subtitle:    subtitle,
		Kind:        kind,
		LayoutScope: layoutScope,
		ImageURL:    imageURL,
		BorderStart: borderStart,
		BorderEnd:   borderEnd,
		IsActive:    true,
		IsDefault:   makeDefault,
		SortOrder:   maxSort + 1,
		CreatedAt:   nowStr,
		UpdatedAt:   nowStr,
	})
}

func (h *Handler) AdminUpdatePhotoboothTemplate(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "ID template tidak valid")
	}

	var cur models.PhotoboothTemplate
	var curActive, curDefault int
	if err := h.DB.QueryRow(`
		SELECT id, slug, name, subtitle, kind, layout_scope, image_url, border_start, border_end, is_active, is_default, sort_order
		FROM photobooth_templates WHERE id = ?`, id).Scan(
		&cur.ID, &cur.Slug, &cur.Name, &cur.Subtitle, &cur.Kind, &cur.LayoutScope,
		&cur.ImageURL, &cur.BorderStart, &cur.BorderEnd, &curActive, &curDefault, &cur.SortOrder,
	); err != nil {
		if err == sql.ErrNoRows {
			return errJSON(c, fiber.StatusNotFound, "template photobooth tidak ditemukan")
		}
		return errJSON(c, fiber.StatusInternalServerError, "gagal membaca template photobooth")
	}
	cur.IsActive = curActive == 1
	cur.IsDefault = curDefault == 1

	ct := strings.ToLower(c.Get("Content-Type"))
	if strings.HasPrefix(ct, "multipart/form-data") {
		if v := clampText(c.FormValue("name"), 60); v != "" {
			cur.Name = v
		}
		if c.FormValue("subtitle_set") == "1" || c.FormValue("subtitle") != "" {
			cur.Subtitle = clampText(c.FormValue("subtitle"), 80)
		}
		if cur.Kind != "BUILTIN_XPANSION" && strings.TrimSpace(c.FormValue("kind")) != "" {
			k := sanitizeBoothKind(c.FormValue("kind"))
			if k != "BUILTIN_XPANSION" {
				cur.Kind = k
			}
		}
		if strings.TrimSpace(c.FormValue("layout_scope")) != "" {
			cur.LayoutScope = sanitizeBoothLayoutScope(c.FormValue("layout_scope"))
		}
		if strings.TrimSpace(c.FormValue("border_start")) != "" {
			cur.BorderStart = sanitizeHexColor(c.FormValue("border_start"), cur.BorderStart)
		}
		if strings.TrimSpace(c.FormValue("border_end")) != "" {
			cur.BorderEnd = sanitizeHexColor(c.FormValue("border_end"), cur.BorderEnd)
		}
		if v := strings.TrimSpace(c.FormValue("is_active")); v != "" {
			cur.IsActive = strings.EqualFold(v, "true")
		}
		if v := strings.TrimSpace(c.FormValue("is_default")); v != "" {
			cur.IsDefault = strings.EqualFold(v, "true")
		}
		if cur.Kind != "BUILTIN_XPANSION" {
			if fh, ferr := c.FormFile("image"); ferr == nil && fh != nil {
				savedName, saveErr := saveValidatedPhotoUpload(fh, ResolvePhotoboothDir(h.Cfg))
				if saveErr != nil {
					return errJSON(c, fiber.StatusBadRequest, saveErr.Error())
				}
				oldURL := cur.ImageURL
				cur.ImageURL = "/uploads/photobooth/" + savedName
				h.removePhotoboothImageIfLocal(oldURL)
			}
		}
	} else {
		var body struct {
			Name        *string `json:"name"`
			Subtitle    *string `json:"subtitle"`
			Kind        *string `json:"kind"`
			LayoutScope *string `json:"layout_scope"`
			BorderStart *string `json:"border_start"`
			BorderEnd   *string `json:"border_end"`
			IsActive    *bool   `json:"is_active"`
			IsDefault   *bool   `json:"is_default"`
		}
		if err := c.BodyParser(&body); err != nil {
			return errJSON(c, fiber.StatusBadRequest, "format pembaruan template tidak valid")
		}
		if body.Name != nil && strings.TrimSpace(*body.Name) != "" {
			cur.Name = clampText(*body.Name, 60)
		}
		if body.Subtitle != nil {
			cur.Subtitle = clampText(*body.Subtitle, 80)
		}
		if body.Kind != nil && cur.Kind != "BUILTIN_XPANSION" {
			k := sanitizeBoothKind(*body.Kind)
			if k != "BUILTIN_XPANSION" {
				cur.Kind = k
			}
		}
		if body.LayoutScope != nil {
			cur.LayoutScope = sanitizeBoothLayoutScope(*body.LayoutScope)
		}
		if body.BorderStart != nil {
			cur.BorderStart = sanitizeHexColor(*body.BorderStart, cur.BorderStart)
		}
		if body.BorderEnd != nil {
			cur.BorderEnd = sanitizeHexColor(*body.BorderEnd, cur.BorderEnd)
		}
		if body.IsActive != nil {
			cur.IsActive = *body.IsActive
		}
		if body.IsDefault != nil {
			cur.IsDefault = *body.IsDefault
		}
	}

	// Ensure at least 1 template remains active
	if !cur.IsActive {
		var otherActive int
		_ = h.DB.QueryRow(`SELECT COUNT(*) FROM photobooth_templates WHERE is_active = 1 AND id != ?`, cur.ID).Scan(&otherActive)
		if otherActive == 0 {
			return errJSON(c, fiber.StatusBadRequest, "minimal harus ada 1 template photobooth yang aktif")
		}
		cur.IsDefault = false
	}

	if cur.IsDefault {
		cur.IsActive = true
		_, _ = h.DB.Exec(`UPDATE photobooth_templates SET is_default = 0 WHERE id != ?`, cur.ID)
	}

	actInt := 0
	if cur.IsActive {
		actInt = 1
	}
	defInt := 0
	if cur.IsDefault {
		defInt = 1
	}

	nowStr := nowWIBString()
	if _, err := h.DB.Exec(`
		UPDATE photobooth_templates
		SET name = ?, subtitle = ?, kind = ?, layout_scope = ?, image_url = ?, border_start = ?, border_end = ?, is_active = ?, is_default = ?, updated_at = ?
		WHERE id = ?`,
		cur.Name, cur.Subtitle, cur.Kind, cur.LayoutScope, cur.ImageURL, cur.BorderStart, cur.BorderEnd, actInt, defInt, nowStr, cur.ID,
	); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui template photobooth")
	}

	// Make sure one active template is always marked default
	var defCount int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM photobooth_templates WHERE is_default = 1 AND is_active = 1`).Scan(&defCount)
	if defCount == 0 {
		_, _ = h.DB.Exec(`
			UPDATE photobooth_templates
			SET is_default = 1
			WHERE id = (SELECT id FROM photobooth_templates WHERE is_active = 1 ORDER BY sort_order ASC, id ASC LIMIT 1)`)
	}

	cur.UpdatedAt = nowStr
	h.Hub.Broadcast("settings_updated", fiber.Map{"photobooth_updated": true})
	return okJSON(c, "Template photobooth diperbarui", cur)
}

func (h *Handler) AdminDeletePhotoboothTemplate(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "ID template tidak valid")
	}

	var imgURL string
	if err := h.DB.QueryRow(`SELECT image_url FROM photobooth_templates WHERE id = ?`, id).Scan(&imgURL); err != nil {
		return errJSON(c, fiber.StatusNotFound, "template photobooth tidak ditemukan")
	}
	var totalCount int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM photobooth_templates`).Scan(&totalCount)
	if totalCount <= 1 {
		return errJSON(c, fiber.StatusBadRequest, "minimal harus tersisa 1 template photobooth")
	}

	if _, err := h.DB.Exec(`DELETE FROM photobooth_templates WHERE id = ?`, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus template photobooth")
	}
	h.removePhotoboothImageIfLocal(imgURL)

	// Re-assign default if deleted template was default
	var defCount int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM photobooth_templates WHERE is_default = 1 AND is_active = 1`).Scan(&defCount)
	if defCount == 0 {
		_, _ = h.DB.Exec(`
			UPDATE photobooth_templates
			SET is_default = 1
			WHERE id = (SELECT id FROM photobooth_templates WHERE is_active = 1 ORDER BY sort_order ASC, id ASC LIMIT 1)`)
	}

	h.Hub.Broadcast("settings_updated", fiber.Map{"photobooth_updated": true})
	return okJSON(c, "Template photobooth dihapus", nil)
}
