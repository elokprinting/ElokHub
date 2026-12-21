package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"elokhub/backend/internal/config"
	"elokhub/backend/internal/models"

	"github.com/gofiber/fiber/v2"
)

const (
	maxVenuePhotoBytes = 10 * 1024 * 1024
	maxVenueModelBytes = 25 * 1024 * 1024
)

func ResolveVenue3DDir(cfg *config.Config) string {
	if strings.TrimSpace(cfg.Venue3DDir) != "" {
		return cfg.Venue3DDir
	}
	if strings.TrimSpace(cfg.MaterialsDir) != "" {
		return filepath.Join(filepath.Dir(cfg.MaterialsDir), "venue3d")
	}
	return "./storage/uploads/venue3d"
}

func randomAssetHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func normalizeSourceType(s string) string {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "GLB":
		return "GLB"
	case "PHOTO":
		return "PHOTO"
	default:
		return "TEMPLATE"
	}
}

func normalizeLayoutType(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "round":
		return "round"
	case "class":
		return "class"
	default:
		return "ushape"
	}
}

func sanitizePins(in []models.VenuePin) []models.VenuePin {
	out := make([]models.VenuePin, 0, len(in))
	for idx, p := range in {
		if idx >= 60 {
			break
		}
		id := sanitizeText(p.ID, 40)
		if id == "" {
			id = fmt.Sprintf("PIN_%d", idx+1)
		}
		code := sanitizeText(p.Code, 8)
		if code == "" {
			code = fmt.Sprintf("M%d", idx+1)
		}
		title := sanitizeText(p.Title, 80)
		if title == "" {
			title = code
		}
		y := p.Y
		if y <= 0 {
			y = 1.9
		}
		out = append(out, models.VenuePin{
			ID:         id,
			Code:       code,
			Title:      title,
			Sub:        sanitizeText(p.Sub, 100),
			Zone:       sanitizeText(p.Zone, 40),
			TableLabel: sanitizeText(p.TableLabel, 60),
			X:          clampFloat(p.X, -20, 20),
			Y:          clampFloat(y, 0.2, 10),
			Z:          clampFloat(p.Z, -20, 20),
		})
	}
	return out
}

func sanitizeKitItems(in []models.VenueKitItem) []models.VenueKitItem {
	allowedParts := map[string]bool{
		"shirt":   true,
		"pants":   true,
		"lanyard": true,
		"shoes":   true,
		"bag":     true,
	}
	out := make([]models.VenueKitItem, 0, len(in))
	for idx, it := range in {
		if idx >= 20 {
			break
		}
		lbl := sanitizeText(it.Label, 100)
		if lbl == "" {
			continue
		}
		id := sanitizeText(it.ID, 40)
		if id == "" {
			id = fmt.Sprintf("kit_%d", idx+1)
		}
		part := strings.ToLower(strings.TrimSpace(it.Part))
		if !allowedParts[part] {
			part = "shirt"
		}
		out = append(out, models.VenueKitItem{
			ID:    id,
			Label: lbl,
			Part:  part,
		})
	}
	return out
}

func clampFloat(v, minV, maxV float64) float64 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func parseVenueSpaceRow(
	id int64,
	name, sourceType, layoutType string,
	seatCap int,
	floorLabel, modelURL, photoURL, pinsJSON, kitJSON string,
	isAct int,
	createdAt, updatedAt string,
) models.VenueSpace {
	pins := make([]models.VenuePin, 0)
	_ = json.Unmarshal([]byte(pinsJSON), &pins)
	if pins == nil {
		pins = make([]models.VenuePin, 0)
	}
	kit := make([]models.VenueKitItem, 0)
	_ = json.Unmarshal([]byte(kitJSON), &kit)
	if kit == nil {
		kit = make([]models.VenueKitItem, 0)
	}
	return models.VenueSpace{
		ID:           id,
		Name:         name,
		SourceType:   sourceType,
		LayoutType:   layoutType,
		SeatCapacity: seatCap,
		FloorLabel:   floorLabel,
		ModelURL:     modelURL,
		PhotoURL:     photoURL,
		Pins:         pins,
		KitItems:     kit,
		IsActive:     isAct == 1,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
	}
}

func (h *Handler) queryAllVenueSpaces() ([]models.VenueSpace, error) {
	rows, err := h.DB.Query(`
		SELECT id, name, source_type, layout_type, seat_capacity, floor_label,
		       model_url, photo_url, pins_json, kit_items_json, is_active, created_at, updated_at
		FROM venue_spaces
		ORDER BY is_active DESC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	spaces := make([]models.VenueSpace, 0)
	for rows.Next() {
		var (
			id, seatCap, isAct                                                        int64
			name, src, layout, floorLbl, modelURL, photoURL, pinsJ, kitJ, cAt, uAt string
		)
		if err := rows.Scan(&id, &name, &src, &layout, &seatCap, &floorLbl, &modelURL, &photoURL, &pinsJ, &kitJ, &isAct, &cAt, &uAt); err != nil {
			return nil, err
		}
		spaces = append(spaces, parseVenueSpaceRow(id, name, src, layout, int(seatCap), floorLbl, modelURL, photoURL, pinsJ, kitJ, int(isAct), cAt, uAt))
	}
	return spaces, nil
}

func roomFloorNumber(seq string) int {
	n, err := strconv.Atoi(strings.TrimSpace(seq))
	if err != nil || n <= 8 {
		return 5
	}
	if n <= 16 {
		return 4
	}
	return 3
}

func (h *Handler) GetPublicVenue3D(c *fiber.Ctx) error {
	settings, err := h.getSettingsMap()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat pengaturan")
	}

	spaces, err := h.queryAllVenueSpaces()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat ruang 3D")
	}

	var activeSpace *models.VenueSpace
	for i := range spaces {
		if spaces[i].IsActive {
			activeSpace = &spaces[i]
			break
		}
	}
	if activeSpace == nil && len(spaces) > 0 {
		activeSpace = &spaces[0]
	}

	venueName := settings["venue_masked_name"]
	if venueName == "" {
		venueName = "Hotel Bintang 4 Jambi"
	}
	if settings["reveal_venue_name"] == "true" && settings["venue_name"] != "" {
		venueName = settings["venue_name"]
	}
	roomRevealed := settings["room_reveal_enabled"] == "true"

	// Group public seating tables without leaking qr_token, room_number, or committee_notes
	pRows, err := h.DB.Query(`SELECT id, full_name, division, table_label, room_number FROM participants ORDER BY id ASC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat denah duduk")
	}
	defer pRows.Close()

	type pRow struct {
		id         int64
		fullName   string
		division   string
		tableLabel string
		roomNumber string
	}
	allPeople := make([]pRow, 0)
	tableOrder := make([]string, 0)
	tableMembers := make(map[string][]string)
	tableDivs := make(map[string]map[string]bool)

	for pRows.Next() {
		var r pRow
		if err := pRows.Scan(&r.id, &r.fullName, &r.division, &r.tableLabel, &r.roomNumber); err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal membaca peserta")
		}
		allPeople = append(allPeople, r)
		lbl := strings.TrimSpace(r.tableLabel)
		if lbl == "" {
			continue
		}
		if _, exists := tableMembers[lbl]; !exists {
			tableOrder = append(tableOrder, lbl)
			tableMembers[lbl] = make([]string, 0)
			tableDivs[lbl] = make(map[string]bool)
		}
		tableMembers[lbl] = append(tableMembers[lbl], r.fullName)
		if r.division != "" {
			tableDivs[lbl][r.division] = true
		}
	}

	seatingTables := make([]fiber.Map, 0, len(tableOrder))
	for _, lbl := range tableOrder {
		divs := make([]string, 0, len(tableDivs[lbl]))
		for d := range tableDivs[lbl] {
			divs = append(divs, d)
		}
		seatingTables = append(seatingTables, fiber.Map{
			"table_label": lbl,
			"divisions":   divs,
			"members":     tableMembers[lbl],
		})
	}

	// Optional viewer resolution by qr_token
	qrToken := strings.TrimSpace(c.Query("qr_token"))
	var viewerID int64
	var viewerRoomNum string
	var myProfile fiber.Map
	if qrToken != "" {
		var vName, vDiv, vTable, vRoom string
		if err := h.DB.QueryRow(`SELECT id, full_name, division, table_label, room_number FROM participants WHERE qr_token = ?`, qrToken).
			Scan(&viewerID, &vName, &vDiv, &vTable, &vRoom); err == nil {
			viewerRoomNum = vRoom
			var exposedRoom interface{} = nil
			if roomRevealed && vRoom != "" {
				exposedRoom = vRoom
			}
			myProfile = fiber.Map{
				"full_name":   vName,
				"division":    vDiv,
				"table_label": vTable,
				"room_number": exposedRoom,
			}
		}
	}

	// Hotel rooms payload — strictly enforces Server-Side Room Reveal Lock!
	rmRows, err := h.DB.Query(`
		SELECT room_number, physical_room_number, bed_type, children_count, status, picked_up_by_name
		FROM room_handovers
		ORDER BY room_number ASC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat data kamar")
	}
	defer rmRows.Close()

	hotelRooms := make([]fiber.Map, 0)
	var totalRooms int
	for rmRows.Next() {
		totalRooms++
		var rNum, physNum, bedType, st, pickedBy string
		var kids int
		if err := rmRows.Scan(&rNum, &physNum, &bedType, &kids, &st, &pickedBy); err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal membaca kamar")
		}
		floorNum := roomFloorNumber(rNum)

		if !roomRevealed {
			// STRICT PRIVACY LOCK: expose ONLY sequence number and floor shell
			hotelRooms = append(hotelRooms, fiber.Map{
				"room_number": rNum,
				"floor_num":   floorNum,
				"locked":      true,
			})
			continue
		}

		occupants := make([]string, 0)
		divisions := make([]string, 0)
		seenDiv := map[string]bool{}
		for _, p := range allPeople {
			if p.roomNumber == rNum {
				occupants = append(occupants, p.fullName)
				if p.division != "" && !seenDiv[p.division] {
					seenDiv[p.division] = true
					divisions = append(divisions, p.division)
				}
			}
		}
		hotelRooms = append(hotelRooms, fiber.Map{
			"room_number":          rNum,
			"physical_room_number": physNum,
			"bed_type":             bedType,
			"children_count":       kids,
			"status":               st,
			"picked_up_by_name":    pickedBy,
			"floor_num":            floorNum,
			"locked":               false,
			"is_mine":              viewerRoomNum != "" && viewerRoomNum == rNum,
			"occupants":            occupants,
			"divisions":            divisions,
		})
	}

	return okJSON(c, "OK", fiber.Map{
		"venue_name":         venueName,
		"room_revealed":      roomRevealed,
		"total_participants": len(allPeople),
		"total_rooms":        totalRooms,
		"active_space":       activeSpace,
		"seating_tables":     seatingTables,
		"hotel_rooms":        hotelRooms,
		"my_profile":         myProfile,
	})
}

func (h *Handler) AdminListVenueSpaces(c *fiber.Ctx) error {
	spaces, err := h.queryAllVenueSpaces()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat daftar ruang 3D")
	}
	return okJSON(c, "OK", spaces)
}

type venueSpacePayload struct {
	Name         string                `json:"name"`
	SourceType   string                `json:"source_type"`
	LayoutType   string                `json:"layout_type"`
	SeatCapacity int                   `json:"seat_capacity"`
	FloorLabel   string                `json:"floor_label"`
	ModelURL     string                `json:"model_url"`
	PhotoURL     string                `json:"photo_url"`
	Pins         []models.VenuePin     `json:"pins"`
	KitItems     []models.VenueKitItem `json:"kit_items"`
	IsActive     *bool                 `json:"is_active"`
}

func sanitizeLocalAssetURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "/uploads/venue3d/") || s == "/ballroom_aston.jpg" || strings.HasPrefix(s, "/uploads/photos/") {
		if strings.Contains(s, "..") {
			return ""
		}
		return s
	}
	return ""
}

func (h *Handler) AdminCreateVenueSpace(c *fiber.Ctx) error {
	var body venueSpacePayload
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format data ruang 3D tidak valid")
	}
	name := sanitizeText(body.Name, 80)
	if name == "" {
		return errJSON(c, fiber.StatusBadRequest, "nama ruang wajib diisi")
	}
	src := normalizeSourceType(body.SourceType)
	layout := normalizeLayoutType(body.LayoutType)
	seats := body.SeatCapacity
	if seats < 1 {
		seats = 37
	}
	if seats > 500 {
		seats = 500
	}
	floorLbl := sanitizeText(body.FloorLabel, 40)
	if floorLbl == "" {
		floorLbl = "Lantai 2"
	}

	pins := sanitizePins(body.Pins)
	kit := sanitizeKitItems(body.KitItems)
	if len(kit) == 0 {
		kit = []models.VenueKitItem{
			{ID: "shirt", Label: "Kemeja Elok Corp & Baseball Jersey", Part: "shirt"},
			{ID: "pants", Label: "Bawahan Krem (Non-Jeans)", Part: "pants"},
			{ID: "lanyard", Label: "ID Card & Lanyard", Part: "lanyard"},
			{ID: "shoes", Label: "Sepatu Nyaman", Part: "shoes"},
			{ID: "bag", Label: "Perlengkapan Ibadah & Charger HP", Part: "bag"},
		}
	}

	pinsJSON, _ := json.Marshal(pins)
	kitJSON, _ := json.Marshal(kit)
	modelURL := sanitizeLocalAssetURL(body.ModelURL)
	photoURL := sanitizeLocalAssetURL(body.PhotoURL)

	var existingCount int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM venue_spaces`).Scan(&existingCount)
	makeActive := existingCount == 0 || (body.IsActive != nil && *body.IsActive)
	if makeActive {
		_, _ = h.DB.Exec(`UPDATE venue_spaces SET is_active = 0`)
	}
	actInt := 0
	if makeActive {
		actInt = 1
	}

	nowStr := nowWIBString()
	res, err := h.DB.Exec(`
		INSERT INTO venue_spaces (name, source_type, layout_type, seat_capacity, floor_label, model_url, photo_url, pins_json, kit_items_json, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		name, src, layout, seats, floorLbl, modelURL, photoURL, string(pinsJSON), string(kitJSON), actInt, nowStr, nowStr,
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan ruang 3D")
	}
	newID, _ := res.LastInsertId()

	space := models.VenueSpace{
		ID:           newID,
		Name:         name,
		SourceType:   src,
		LayoutType:   layout,
		SeatCapacity: seats,
		FloorLabel:   floorLbl,
		ModelURL:     modelURL,
		PhotoURL:     photoURL,
		Pins:         pins,
		KitItems:     kit,
		IsActive:     makeActive,
		CreatedAt:    nowStr,
		UpdatedAt:    nowStr,
	}
	h.Hub.Broadcast("venue_updated", fiber.Map{"space_id": newID})
	return okJSON(c, "Ruang 3D ditambahkan", space)
}

func (h *Handler) AdminUpdateVenueSpace(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "ID ruang tidak valid")
	}

	var curIsAct int
	var curCreated string
	if err := h.DB.QueryRow(`SELECT is_active, created_at FROM venue_spaces WHERE id = ?`, id).Scan(&curIsAct, &curCreated); err != nil {
		if err == sql.ErrNoRows {
			return errJSON(c, fiber.StatusNotFound, "ruang 3D tidak ditemukan")
		}
		return errJSON(c, fiber.StatusInternalServerError, "gagal memeriksa ruang 3D")
	}

	var body venueSpacePayload
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format data ruang 3D tidak valid")
	}
	name := sanitizeText(body.Name, 80)
	if name == "" {
		return errJSON(c, fiber.StatusBadRequest, "nama ruang wajib diisi")
	}
	src := normalizeSourceType(body.SourceType)
	layout := normalizeLayoutType(body.LayoutType)
	seats := body.SeatCapacity
	if seats < 1 {
		seats = 37
	}
	if seats > 500 {
		seats = 500
	}
	floorLbl := sanitizeText(body.FloorLabel, 40)
	if floorLbl == "" {
		floorLbl = "Lantai 2"
	}

	pins := sanitizePins(body.Pins)
	kit := sanitizeKitItems(body.KitItems)
	pinsJSON, _ := json.Marshal(pins)
	kitJSON, _ := json.Marshal(kit)
	modelURL := sanitizeLocalAssetURL(body.ModelURL)
	photoURL := sanitizeLocalAssetURL(body.PhotoURL)

	makeActive := curIsAct == 1
	if body.IsActive != nil && *body.IsActive {
		makeActive = true
		_, _ = h.DB.Exec(`UPDATE venue_spaces SET is_active = 0 WHERE id != ?`, id)
	}
	actInt := 0
	if makeActive {
		actInt = 1
	}

	nowStr := nowWIBString()
	_, err = h.DB.Exec(`
		UPDATE venue_spaces
		SET name = ?, source_type = ?, layout_type = ?, seat_capacity = ?, floor_label = ?,
		    model_url = ?, photo_url = ?, pins_json = ?, kit_items_json = ?, is_active = ?, updated_at = ?
		WHERE id = ?`,
		name, src, layout, seats, floorLbl, modelURL, photoURL, string(pinsJSON), string(kitJSON), actInt, nowStr, id,
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui ruang 3D")
	}

	space := models.VenueSpace{
		ID:           id,
		Name:         name,
		SourceType:   src,
		LayoutType:   layout,
		SeatCapacity: seats,
		FloorLabel:   floorLbl,
		ModelURL:     modelURL,
		PhotoURL:     photoURL,
		Pins:         pins,
		KitItems:     kit,
		IsActive:     makeActive,
		CreatedAt:    curCreated,
		UpdatedAt:    nowStr,
	}
	h.Hub.Broadcast("venue_updated", fiber.Map{"space_id": id})
	return okJSON(c, "Ruang 3D diperbarui", space)
}

func (h *Handler) AdminActivateVenueSpace(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "ID ruang tidak valid")
	}
	var exists int64
	if err := h.DB.QueryRow(`SELECT id FROM venue_spaces WHERE id = ?`, id).Scan(&exists); err != nil {
		return errJSON(c, fiber.StatusNotFound, "ruang 3D tidak ditemukan")
	}

	if _, err := h.DB.Exec(`UPDATE venue_spaces SET is_active = CASE WHEN id = ? THEN 1 ELSE 0 END, updated_at = ?`, id, nowWIBString()); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal mengaktifkan ruang 3D")
	}
	h.Hub.Broadcast("venue_updated", fiber.Map{"space_id": id})
	return okJSON(c, "Ruang 3D diaktifkan", fiber.Map{"active_id": id})
}

func (h *Handler) AdminDeleteVenueSpace(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "ID ruang tidak valid")
	}

	var modelURL, photoURL string
	var wasActive int
	if err := h.DB.QueryRow(`SELECT model_url, photo_url, is_active FROM venue_spaces WHERE id = ?`, id).Scan(&modelURL, &photoURL, &wasActive); err != nil {
		if err == sql.ErrNoRows {
			return errJSON(c, fiber.StatusNotFound, "ruang 3D tidak ditemukan")
		}
		return errJSON(c, fiber.StatusInternalServerError, "gagal memeriksa ruang 3D")
	}

	if _, err := h.DB.Exec(`DELETE FROM venue_spaces WHERE id = ?`, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus ruang 3D")
	}

	// Remove orphan uploaded assets inside Venue3DDir if not referenced by another space
	vDir := ResolveVenue3DDir(h.Cfg)
	for _, u := range []string{modelURL, photoURL} {
		if strings.HasPrefix(u, "/uploads/venue3d/") {
			var refs int
			_ = h.DB.QueryRow(`SELECT COUNT(*) FROM venue_spaces WHERE model_url = ? OR photo_url = ?`, u, u).Scan(&refs)
			if refs == 0 {
				base := filepath.Base(u)
				if base != "." && base != "/" {
					_ = os.Remove(filepath.Join(vDir, base))
				}
			}
		}
	}

	if wasActive == 1 {
		var nextID int64
		if err := h.DB.QueryRow(`SELECT id FROM venue_spaces ORDER BY id DESC LIMIT 1`).Scan(&nextID); err == nil && nextID > 0 {
			_, _ = h.DB.Exec(`UPDATE venue_spaces SET is_active = 1 WHERE id = ?`, nextID)
		}
	}

	h.Hub.Broadcast("venue_updated", fiber.Map{"deleted_id": id})
	return okJSON(c, "Ruang 3D dihapus", fiber.Map{"deleted_id": id})
}

func (h *Handler) AdminUploadVenue3DAsset(c *fiber.Ctx) error {
	kind := strings.ToLower(strings.TrimSpace(c.FormValue("kind")))
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		return errJSON(c, fiber.StatusBadRequest, "file wajib dipilih")
	}

	src, err := fh.Open()
	if err != nil {
		return errJSON(c, fiber.StatusBadRequest, "gagal membuka file")
	}
	defer src.Close()

	head := make([]byte, 512)
	n, err := io.ReadFull(src, head)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return errJSON(c, fiber.StatusBadRequest, "gagal membaca header file")
	}
	head = head[:n]

	isGLB := len(head) >= 12 &&
		head[0] == 'g' && head[1] == 'l' && head[2] == 'T' && head[3] == 'F' &&
		binary.LittleEndian.Uint32(head[4:8]) == 2

	var ext string
	var detectedKind string

	if kind == "model" || (kind == "" && isGLB) {
		if !isGLB {
			return errJSON(c, fiber.StatusBadRequest, "file 3D harus berformat .glb (Binary glTF 2.0) yang valid")
		}
		if fh.Size > maxVenueModelBytes {
			return errJSON(c, fiber.StatusRequestEntityTooLarge, "ukuran file .glb maksimal 25 MB")
		}
		ext = ".glb"
		detectedKind = "model"
	} else {
		if fh.Size > maxVenuePhotoBytes {
			return errJSON(c, fiber.StatusRequestEntityTooLarge, "ukuran foto ruangan maksimal 10 MB")
		}
		mime := http.DetectContentType(head)
		switch mime {
		case "image/jpeg":
			ext = ".jpg"
		case "image/png":
			ext = ".png"
		case "image/webp":
			ext = ".webp"
		default:
			return errJSON(c, fiber.StatusBadRequest, "format foto ruangan harus JPG, PNG, atau WebP")
		}
		detectedKind = "photo"
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memproses file")
	}

	vDir := ResolveVenue3DDir(h.Cfg)
	if err := os.MkdirAll(vDir, 0755); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyiapkan direktori ruang 3D")
	}

	rnd, err := randomAssetHex(16)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membuat nama file")
	}
	fileName := rnd + ext
	dstPath := filepath.Join(vDir, fileName)

	dst, err := os.Create(dstPath)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan file ruang 3D")
	}
	written, copyErr := io.Copy(dst, src)
	closeErr := dst.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(dstPath)
		return errJSON(c, fiber.StatusInternalServerError, "gagal menulis file ruang 3D")
	}

	return okJSON(c, "Aset ruang 3D diunggah", fiber.Map{
		"url":       "/uploads/venue3d/" + fileName,
		"file_name": fileName,
		"kind":      detectedKind,
		"size":      written,
	})
}
