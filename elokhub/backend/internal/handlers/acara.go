package handlers

import (
	"database/sql"
	"fmt"
	"io"
	"strconv"
	"strings"

	"elokhub/backend/internal/database"
	"elokhub/backend/internal/models"
	"elokhub/backend/internal/spreadsheet"

	"github.com/gofiber/fiber/v2"
)

func clampText(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if maxLen > 0 && len(runes) > maxLen {
		return string(runes[:maxLen])
	}
	return s
}

func readSpreadsheetUpload(c *fiber.Ctx) ([][]string, string, error) {
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		return nil, "", fmt.Errorf("pilih file Excel (.xlsx) atau .csv terlebih dahulu")
	}
	if fh.Size > 15*1024*1024 {
		return nil, "", fmt.Errorf("ukuran file maksimal 15 MB")
	}
	src, err := fh.Open()
	if err != nil {
		return nil, "", fmt.Errorf("gagal membuka file unggahan")
	}
	defer src.Close()

	rawBytes, err := io.ReadAll(io.LimitReader(src, 15*1024*1024+1))
	if err != nil || len(rawBytes) > 15*1024*1024 {
		return nil, "", fmt.Errorf("gagal membaca isi file unggahan")
	}
	rows, err := spreadsheet.ParseTableFile(fh.Filename, rawBytes)
	if err != nil {
		return nil, "", fmt.Errorf("gagal memproses Excel/CSV: %w", err)
	}
	return rows, fh.Filename, nil
}

func (h *Handler) AdminUpdateRundownStatus(c *fiber.Ctx) error {
	id := c.Params("id")
	var body struct {
		ExecStatus    string  `json:"exec_status"`
		ActualStart   *string `json:"actual_start"`
		ActualEnd     *string `json:"actual_end"`
		CommitteeNote *string `json:"committee_note"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format pembaruan status rundown tidak valid")
	}

	var curStart, curActStart, curActEnd, curNote string
	err := h.DB.QueryRow(`SELECT start_time, actual_start, actual_end, committee_note FROM rundown_items WHERE id = ?`, id).
		Scan(&curStart, &curActStart, &curActEnd, &curNote)
	if err != nil {
		if err == sql.ErrNoRows {
			return errJSON(c, fiber.StatusNotFound, "sesi rundown tidak ditemukan")
		}
		return errJSON(c, fiber.StatusInternalServerError, "gagal memeriksa sesi rundown")
	}

	status := strings.ToUpper(strings.TrimSpace(body.ExecStatus))
	switch status {
	case "PENDING", "RUNNING", "DONE", "SKIPPED":
	default:
		status = "PENDING"
	}

	actStart := curActStart
	actEnd := curActEnd
	note := curNote
	if body.ActualStart != nil {
		actStart = clampText(*body.ActualStart, 20)
	}
	if body.ActualEnd != nil {
		actEnd = clampText(*body.ActualEnd, 20)
	}
	if body.CommitteeNote != nil {
		note = clampText(*body.CommitteeNote, 400)
	}

	nowHM := nowWIB().Format("15.04")
	switch status {
	case "RUNNING":
		if body.ActualStart == nil && actStart == "" {
			actStart = nowHM
		}
		if body.ActualEnd == nil {
			actEnd = ""
		}
		_, _ = h.DB.Exec(`UPDATE rundown_items SET is_active = 0`)
		_, _ = h.DB.Exec(`UPDATE rundown_items SET is_active = 1 WHERE id = ?`, id)
	case "DONE":
		if body.ActualStart == nil && actStart == "" {
			actStart = curStart
		}
		if body.ActualEnd == nil && actEnd == "" {
			actEnd = nowHM
		}
	case "PENDING":
		if body.ActualStart == nil {
			actStart = ""
		}
		if body.ActualEnd == nil {
			actEnd = ""
		}
	}

	if _, err := h.DB.Exec(`
		UPDATE rundown_items
		SET exec_status = ?, actual_start = ?, actual_end = ?, committee_note = ?
		WHERE id = ?`,
		status, actStart, actEnd, note, id,
	); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan status pelaksanaan rundown")
	}

	h.Hub.Broadcast("settings_updated", fiber.Map{
		"rundown_status_id": id,
		"exec_status":       status,
	})
	return okJSON(c, "Status pelaksanaan rundown diperbarui", fiber.Map{
		"id":             id,
		"exec_status":    status,
		"actual_start":   actStart,
		"actual_end":     actEnd,
		"committee_note": note,
	})
}

func (h *Handler) AdminImportParticipantsFile(c *fiber.Ctx) error {
	rows, _, err := readSpreadsheetUpload(c)
	if err != nil {
		return errJSON(c, fiber.StatusBadRequest, err.Error())
	}

	type parsedPerson struct {
		FullName     string
		Type         string
		Arrival      string
		Division     string
		RoleTitle    string
		TableLabel   string
		RoomNum      string
		PhysicalRoom string
		BedType      string
		Children     int
		Notes        string
	}

	// Flexible column mapping
	col := map[string]int{
		"name": 0, "type": 1, "arrival": 2, "div": 3, "role": 4,
		"table": 5, "room": 6, "phys": 7, "bed": 8, "kids": 9, "notes": 10,
	}
	startIdx := 0
	if len(rows) > 0 {
		hLine := strings.ToLower(strings.Join(rows[0], " "))
		if strings.Contains(hLine, "nama") || strings.Contains(hLine, "divisi") || strings.Contains(hLine, "meja") || strings.Contains(hLine, "kamar") {
			startIdx = 1
			col = map[string]int{}
			for i, rawH := range rows[0] {
				k := strings.ToLower(strings.TrimSpace(rawH))
				switch {
				case strings.Contains(k, "nama") || k == "name":
					col["name"] = i
				case strings.Contains(k, "kategori") || strings.Contains(k, "tipe") && !strings.Contains(k, "bed"):
					col["type"] = i
				case strings.Contains(k, "datang") || strings.Contains(k, "kedatangan") || strings.Contains(k, "slot"):
					col["arrival"] = i
				case strings.Contains(k, "divisi") || strings.Contains(k, "division"):
					col["div"] = i
				case strings.Contains(k, "jabatan") || strings.Contains(k, "peran") || strings.Contains(k, "role"):
					col["role"] = i
				case strings.Contains(k, "meja") || strings.Contains(k, "table"):
					col["table"] = i
				case strings.Contains(k, "fisik") || strings.Contains(k, "physical"):
					col["phys"] = i
				case strings.Contains(k, "kamar") || strings.Contains(k, "room"):
					if _, exists := col["room"]; !exists {
						col["room"] = i
					}
				case strings.Contains(k, "bed") || strings.Contains(k, "kasur"):
					col["bed"] = i
				case strings.Contains(k, "anak") || strings.Contains(k, "child"):
					col["kids"] = i
				case strings.Contains(k, "catatan") || strings.Contains(k, "note"):
					col["notes"] = i
				}
			}
		}
	}

	cell := func(row []string, key string) string {
		idx, ok := col[key]
		if !ok || idx < 0 || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}

	parsed := make([]parsedPerson, 0, len(rows))
	for _, r := range rows[startIdx:] {
		name := clampText(cell(r, "name"), 120)
		if name == "" {
			continue
		}
		pType := strings.ToUpper(cell(r, "type"))
		if strings.Contains(pType, "PENDAMPING") || strings.Contains(pType, "KELUARGA") || strings.Contains(pType, "TAMU") {
			pType = "PENDAMPING"
		} else {
			pType = "TIM_ELOK"
		}
		arr := strings.ToUpper(cell(r, "arrival"))
		if arr != "SIANG" && arr != "SORE" {
			arr = "PAGI"
		}
		div := clampText(cell(r, "div"), 80)
		if div == "" {
			if pType == "PENDAMPING" {
				div = "Pendamping / Keluarga"
			} else {
				div = "Operational"
			}
		}
		rm := clampText(cell(r, "room"), 20)
		if n, err := strconv.Atoi(rm); err == nil && n >= 1 && n <= 9 {
			rm = fmt.Sprintf("%02d", n)
		}
		kids, _ := strconv.Atoi(cell(r, "kids"))
		if kids < 0 {
			kids = 0
		}
		parsed = append(parsed, parsedPerson{
			FullName:     name,
			Type:         pType,
			Arrival:      arr,
			Division:     div,
			RoleTitle:    clampText(cell(r, "role"), 120),
			TableLabel:   clampText(cell(r, "table"), 80),
			RoomNum:      rm,
			PhysicalRoom: clampText(cell(r, "phys"), 40),
			BedType:      clampText(cell(r, "bed"), 40),
			Children:     kids,
			Notes:        clampText(cell(r, "notes"), 240),
		})
	}
	if len(parsed) == 0 {
		return errJSON(c, fiber.StatusBadRequest, "tidak ada baris peserta valid dalam file")
	}

	mode := strings.ToLower(strings.TrimSpace(c.FormValue("mode")))
	tx, err := h.DB.Begin()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memulai transaksi import peserta")
	}
	defer func() { _ = tx.Rollback() }()

	if mode == "replace" {
		if _, err := tx.Exec(`DELETE FROM attendances`); err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal mereset presensi sebelum replace")
		}
		if _, err := tx.Exec(`DELETE FROM participants`); err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal mereset daftar peserta sebelum replace")
		}
	}

	inserted, updated := 0, 0
	touchedRooms := map[string]bool{}
	for _, p := range parsed {
		var existingID int64
		err := tx.QueryRow(`SELECT id FROM participants WHERE LOWER(TRIM(full_name)) = LOWER(?) LIMIT 1`, p.FullName).Scan(&existingID)
		if err == nil && existingID > 0 {
			_, err = tx.Exec(`
				UPDATE participants
				SET participant_type = ?, arrival_slot = ?, division = ?, role_title = ?, table_label = ?, room_number = ?,
				    committee_notes = CASE WHEN ? != '' THEN ? ELSE committee_notes END,
				    children_count = ?, updated_at = ?
				WHERE id = ?`,
				p.Type, p.Arrival, p.Division, p.RoleTitle, p.TableLabel, p.RoomNum,
				p.Notes, p.Notes, p.Children, nowWIBString(), existingID,
			)
			if err != nil {
				return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui peserta saat import")
			}
			updated++
		} else {
			tok, tErr := database.GenerateSecureToken(20)
			if tErr != nil {
				continue
			}
			_, err = tx.Exec(`
				INSERT INTO participants (qr_token, full_name, participant_type, arrival_slot, division, role_title, committee_notes, table_label, room_number, children_count, is_staying)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1)`,
				tok, p.FullName, p.Type, p.Arrival, p.Division, p.RoleTitle, p.Notes, p.TableLabel, p.RoomNum, p.Children,
			)
			if err != nil {
				return errJSON(c, fiber.StatusInternalServerError, "gagal menambah peserta saat import")
			}
			inserted++
		}

		if p.RoomNum != "" {
			touchedRooms[p.RoomNum] = true
			bed := p.BedType
			if bed == "" {
				bed = "Twin Bed"
			}
			_, _ = tx.Exec(`INSERT OR IGNORE INTO room_handovers (room_number, bed_type, status) VALUES (?, ?, 'WAITING')`, p.RoomNum, bed)
			if p.PhysicalRoom != "" || p.BedType != "" {
				_, _ = tx.Exec(`
					UPDATE room_handovers
					SET physical_room_number = CASE WHEN ? != '' THEN ? ELSE physical_room_number END,
					    bed_type = CASE WHEN ? != '' THEN ? ELSE bed_type END
					WHERE room_number = ?`,
					p.PhysicalRoom, p.PhysicalRoom, p.BedType, p.BedType, p.RoomNum,
				)
			}
		}
	}

	for rm := range touchedRooms {
		_, _ = tx.Exec(`
			UPDATE room_handovers
			SET children_count = COALESCE((SELECT SUM(children_count) FROM participants WHERE room_number = ?), 0)
			WHERE room_number = ?`,
			rm, rm,
		)
	}

	if err := tx.Commit(); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyelesaikan transaksi import peserta")
	}

	h.Hub.Broadcast("attendance_updated", fiber.Map{"imported": inserted + updated})
	h.Hub.Broadcast("settings_updated", fiber.Map{"participants_imported": true})
	return okJSON(c, fmt.Sprintf("Import peserta selesai (%d baru, %d diperbarui)", inserted, updated), fiber.Map{
		"inserted": inserted,
		"updated":  updated,
		"total":    len(parsed),
	})
}

func (h *Handler) AdminListAcaraChecklists(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`
		SELECT id, category, title, pic_name, due_date, is_done, notes, sort_order, updated_at
		FROM acara_checklists
		ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat checklist acara")
	}
	defer rows.Close()

	list := make([]models.AcaraChecklistItem, 0)
	for rows.Next() {
		var it models.AcaraChecklistItem
		var doneInt int
		if err := rows.Scan(&it.ID, &it.Category, &it.Title, &it.PICName, &it.DueDate, &doneInt, &it.Notes, &it.SortOrder, &it.UpdatedAt); err == nil {
			it.IsDone = doneInt == 1
			list = append(list, it)
		}
	}
	return okJSON(c, "OK", list)
}

func (h *Handler) AdminSaveAcaraChecklist(c *fiber.Ctx) error {
	var body models.AcaraChecklistItem
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format checklist tidak valid")
	}
	title := clampText(body.Title, 200)
	if title == "" {
		return errJSON(c, fiber.StatusBadRequest, "judul item checklist wajib diisi")
	}
	cat := clampText(body.Category, 80)
	if cat == "" {
		cat = "Perlengkapan Acara"
	}
	pic := clampText(body.PICName, 80)
	if pic == "" {
		pic = "Panitia"
	}
	due := clampText(body.DueDate, 40)
	notes := clampText(body.Notes, 300)
	doneInt := 0
	if body.IsDone {
		doneInt = 1
	}

	if body.ID > 0 {
		_, err := h.DB.Exec(`
			UPDATE acara_checklists
			SET category = ?, title = ?, pic_name = ?, due_date = ?, is_done = ?, notes = ?, updated_at = ?
			WHERE id = ?`,
			cat, title, pic, due, doneInt, notes, nowWIBString(), body.ID,
		)
		if err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui checklist")
		}
	} else {
		var maxSort int
		_ = h.DB.QueryRow(`SELECT COALESCE(MAX(sort_order), 0) FROM acara_checklists`).Scan(&maxSort)
		res, err := h.DB.Exec(`
			INSERT INTO acara_checklists (category, title, pic_name, due_date, is_done, notes, sort_order, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			cat, title, pic, due, doneInt, notes, maxSort+1, nowWIBString(),
		)
		if err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal menambah checklist")
		}
		body.ID, _ = res.LastInsertId()
	}

	h.Hub.Broadcast("acara_checklist_updated", fiber.Map{"id": body.ID})
	return okJSON(c, "Checklist acara disimpan", body)
}

func (h *Handler) AdminToggleAcaraChecklist(c *fiber.Ctx) error {
	id := c.Params("id")
	var cur int
	if err := h.DB.QueryRow(`SELECT is_done FROM acara_checklists WHERE id = ?`, id).Scan(&cur); err != nil {
		return errJSON(c, fiber.StatusNotFound, "item checklist tidak ditemukan")
	}
	var body struct {
		IsDone *bool `json:"is_done"`
	}
	_ = c.BodyParser(&body)
	next := 1
	if body.IsDone != nil {
		if !*body.IsDone {
			next = 0
		}
	} else if cur == 1 {
		next = 0
	}

	if _, err := h.DB.Exec(`UPDATE acara_checklists SET is_done = ?, updated_at = ? WHERE id = ?`, next, nowWIBString(), id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal mengubah status checklist")
	}
	h.Hub.Broadcast("acara_checklist_updated", fiber.Map{"id": id, "is_done": next == 1})
	return okJSON(c, "Status checklist diperbarui", fiber.Map{"is_done": next == 1})
}

func (h *Handler) AdminDeleteAcaraChecklist(c *fiber.Ctx) error {
	id := c.Params("id")
	if _, err := h.DB.Exec(`DELETE FROM acara_checklists WHERE id = ?`, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus item checklist")
	}
	h.Hub.Broadcast("acara_checklist_updated", fiber.Map{"deleted": id})
	return okJSON(c, "Item checklist dihapus", nil)
}

func (h *Handler) AdminImportAcaraChecklists(c *fiber.Ctx) error {
	rows, _, err := readSpreadsheetUpload(c)
	if err != nil {
		return errJSON(c, fiber.StatusBadRequest, err.Error())
	}

	col := map[string]int{"cat": 0, "title": 1, "pic": 2, "due": 3, "notes": 4}
	startIdx := 0
	if len(rows) > 0 {
		hLine := strings.ToLower(strings.Join(rows[0], " "))
		if strings.Contains(hLine, "kategori") || strings.Contains(hLine, "item") || strings.Contains(hLine, "checklist") || strings.Contains(hLine, "pic") {
			startIdx = 1
			col = map[string]int{}
			for i, rawH := range rows[0] {
				k := strings.ToLower(strings.TrimSpace(rawH))
				switch {
				case strings.Contains(k, "kategori") || strings.Contains(k, "category"):
					col["cat"] = i
				case strings.Contains(k, "item") || strings.Contains(k, "judul") || strings.Contains(k, "checklist") || strings.Contains(k, "tugas"):
					col["title"] = i
				case strings.Contains(k, "pic") || strings.Contains(k, "pj"):
					col["pic"] = i
				case strings.Contains(k, "target") || strings.Contains(k, "tanggal") || strings.Contains(k, "due") || strings.Contains(k, "deadline"):
					col["due"] = i
				case strings.Contains(k, "catatan") || strings.Contains(k, "note"):
					col["notes"] = i
				}
			}
		}
	}
	cell := func(r []string, key string) string {
		idx, ok := col[key]
		if !ok || idx < 0 || idx >= len(r) {
			return ""
		}
		return strings.TrimSpace(r[idx])
	}

	type parsedItem struct{ cat, title, pic, due, notes string }
	parsed := make([]parsedItem, 0, len(rows))
	for _, r := range rows[startIdx:] {
		title := clampText(cell(r, "title"), 200)
		if title == "" {
			continue
		}
		cat := clampText(cell(r, "cat"), 80)
		if cat == "" {
			cat = "Perlengkapan Acara"
		}
		pic := clampText(cell(r, "pic"), 80)
		if pic == "" {
			pic = "Panitia"
		}
		parsed = append(parsed, parsedItem{
			cat: cat, title: title, pic: pic,
			due: clampText(cell(r, "due"), 40), notes: clampText(cell(r, "notes"), 300),
		})
	}
	if len(parsed) == 0 {
		return errJSON(c, fiber.StatusBadRequest, "tidak ada baris checklist valid di dalam file")
	}

	mode := strings.ToLower(strings.TrimSpace(c.FormValue("mode")))
	if mode == "replace" {
		_, _ = h.DB.Exec(`DELETE FROM acara_checklists`)
	}
	var maxSort int
	_ = h.DB.QueryRow(`SELECT COALESCE(MAX(sort_order), 0) FROM acara_checklists`).Scan(&maxSort)
	for i, it := range parsed {
		_, _ = h.DB.Exec(`
			INSERT INTO acara_checklists (category, title, pic_name, due_date, is_done, notes, sort_order, updated_at)
			VALUES (?, ?, ?, ?, 0, ?, ?, ?)`,
			it.cat, it.title, it.pic, it.due, it.notes, maxSort+i+1, nowWIBString(),
		)
	}
	h.Hub.Broadcast("acara_checklist_updated", fiber.Map{"imported": len(parsed)})
	return okJSON(c, fmt.Sprintf("%d item checklist berhasil diimpor", len(parsed)), fiber.Map{"inserted": len(parsed)})
}
