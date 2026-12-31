package handlers

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"elokhub/backend/internal/database"
	"elokhub/backend/internal/middleware"
	"elokhub/backend/internal/models"
	"elokhub/backend/internal/spreadsheet"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func (h *Handler) AdminLogin(c *fiber.Ctx) error {
	var body struct {
		Passcode string `json:"passcode"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format login tidak valid")
	}

	if !middleware.VerifyPasscode(strings.TrimSpace(body.Passcode), h.Cfg.CommitteePasscode) {
		return errJSON(c, fiber.StatusUnauthorized, "kode akses panitia salah")
	}

	tok, err := middleware.IssueAdminJWT(h.Cfg.JWTSecret, 48*time.Hour)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menerbitkan sesi panitia")
	}

	c.Cookie(&fiber.Cookie{
		Name:     "elokhub_admin_jwt",
		Value:    tok,
		HTTPOnly: true,
		SameSite: "Lax",
		MaxAge:   48 * 3600,
		Path:     "/",
	})

	return okJSON(c, "Mode Panitia aktif", fiber.Map{
		"token": tok,
	})
}

func (h *Handler) AdminLogout(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     "elokhub_admin_jwt",
		Value:    "",
		HTTPOnly: true,
		SameSite: "Lax",
		MaxAge:   -1,
		Path:     "/",
	})
	return okJSON(c, "Keluar dari Mode Panitia", nil)
}

func (h *Handler) GetAdminDashboard(c *fiber.Ctx) error {
	var totalParticipants, timElokCount, pendampingCount int
	var morningCount, nightCount, atkCount, photosCount, resolutionsCount, materialsCount int

	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM participants`).Scan(&totalParticipants)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM participants WHERE participant_type = 'TIM_ELOK'`).Scan(&timElokCount)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM participants WHERE participant_type = 'PENDAMPING'`).Scan(&pendampingCount)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM attendances WHERE session_code = 'MORNING'`).Scan(&morningCount)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM attendances WHERE session_code = 'NIGHT'`).Scan(&nightCount)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM attendances WHERE session_code = 'ATK'`).Scan(&atkCount)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM photos WHERE is_approved = 1 AND deleted_at = ''`).Scan(&photosCount)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM participant_notes WHERE note_type = 'RESOLUTION_2027'`).Scan(&resolutionsCount)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM materials`).Scan(&materialsCount)

	var totalRooms, handedRooms, returnedRooms int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM room_handovers`).Scan(&totalRooms)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM room_handovers WHERE status = 'HANDED_OVER'`).Scan(&handedRooms)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM room_handovers WHERE status = 'RETURNED'`).Scan(&returnedRooms)

	divRows, err := h.DB.Query(`
		SELECT p.division, COUNT(p.id) AS total,
		       SUM(CASE WHEN EXISTS(SELECT 1 FROM attendances a WHERE a.participant_id=p.id AND a.session_code='MORNING') THEN 1 ELSE 0 END) AS morning_in,
		       SUM(CASE WHEN EXISTS(SELECT 1 FROM attendances a WHERE a.participant_id=p.id AND a.session_code='NIGHT') THEN 1 ELSE 0 END) AS night_in,
		       SUM(CASE WHEN EXISTS(SELECT 1 FROM attendances a WHERE a.participant_id=p.id AND a.session_code='ATK') THEN 1 ELSE 0 END) AS atk_in
		FROM participants p
		GROUP BY p.division
		ORDER BY total DESC`)
	divStats := make([]fiber.Map, 0)
	if err == nil {
		defer divRows.Close()
		for divRows.Next() {
			var div string
			var tot, mIn, nIn, aIn int
			if err := divRows.Scan(&div, &tot, &mIn, &nIn, &aIn); err == nil {
				divStats = append(divStats, fiber.Map{
					"division":   div,
					"total":      tot,
					"morning_in": mIn,
					"night_in":   nIn,
					"atk_in":     aIn,
				})
			}
		}
	}

	settings, _ := h.getSettingsMap()
	delete(settings, "system_jwt_secret")
	delete(settings, "vapid_private_key")
	delete(settings, "timer_state_json")
	delete(settings, "quiz_state_json")
	delete(settings, "stage_state_json")
	delete(settings, "stage_screens_json")

	return okJSON(c, "OK", fiber.Map{
		"total_participants": totalParticipants,
		"tim_elok_count":     timElokCount,
		"pendamping_count":   pendampingCount,
		"morning_count":      morningCount,
		"night_count":        nightCount,
		"atk_count":          atkCount,
		"total_rooms":        totalRooms,
		"handed_rooms":       handedRooms,
		"returned_rooms":     returnedRooms,
		"photos_count":       photosCount,
		"resolutions_count":  resolutionsCount,
		"materials_count":    materialsCount,
		"division_stats":     divStats,
		"settings":           settings,
		"timer":              h.getTimerState(),
		"quiz":               h.getQuizState(),
		"stage_screens":      h.getStageScreens(),
	})
}

func (h *Handler) AdminListParticipants(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`
		SELECT p.id, p.qr_token, p.full_name, COALESCE(p.gender, 'L'), p.participant_type, p.arrival_slot, p.division, p.role_title,
		       p.committee_notes, p.table_label, p.hall_name, p.hall_floor, p.room_number, p.room_floor,
		       p.room_notes, p.children_count, p.is_staying, p.device_bound_at,
		       COALESCE((SELECT checked_in_at FROM attendances a WHERE a.participant_id=p.id AND a.session_code='MORNING'), '') AS m_at,
		       COALESCE((SELECT checked_in_at FROM attendances a WHERE a.participant_id=p.id AND a.session_code='NIGHT'), '') AS n_at,
		       COALESCE((SELECT checked_in_at FROM attendances a WHERE a.participant_id=p.id AND a.session_code='ATK'), '') AS a_at
		FROM participants p
		ORDER BY p.room_number ASC, p.full_name ASC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat daftar peserta")
	}
	defer rows.Close()

	list := make([]fiber.Map, 0)
	for rows.Next() {
		var p models.Participant
		var isStay int
		var boundAt, mAt, nAt, aAt string
		if err := rows.Scan(&p.ID, &p.QRToken, &p.FullName, &p.Gender, &p.ParticipantType, &p.ArrivalSlot, &p.Division, &p.RoleTitle,
			&p.CommitteeNotes, &p.TableLabel, &p.HallName, &p.HallFloor, &p.RoomNumber, &p.RoomFloor,
			&p.RoomNotes, &p.ChildrenCount, &isStay, &boundAt, &mAt, &nAt, &aAt); err == nil {
			if p.Gender != "P" {
				p.Gender = "L"
			}
			list = append(list, fiber.Map{
				"id":                 p.ID,
				"qr_token":           p.QRToken,
				"full_name":          p.FullName,
				"gender":             p.Gender,
				"participant_type":   p.ParticipantType,
				"arrival_slot":       p.ArrivalSlot,
				"division":           p.Division,
				"role_title":         p.RoleTitle,
				"committee_notes":    p.CommitteeNotes,
				"table_label":        p.TableLabel,
				"hall_name":          p.HallName,
				"hall_floor":         p.HallFloor,
				"room_number":        p.RoomNumber,
				"room_floor":         p.RoomFloor,
				"room_notes":         p.RoomNotes,
				"children_count":     p.ChildrenCount,
				"is_staying":         isStay == 1,
				"device_bound":       boundAt != "",
				"device_bound_at":    boundAt,
				"morning_checked_in": mAt != "",
				"morning_at":         mAt,
				"night_checked_in":   nAt != "",
				"night_at":           nAt,
				"atk_received":       aAt != "",
				"atk_at":             aAt,
			})
		}
	}
	return okJSON(c, "OK", list)
}

func (h *Handler) AdminCreateParticipant(c *fiber.Ctx) error {
	var body models.Participant
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format data peserta tidak valid")
	}
	body.FullName = strings.TrimSpace(body.FullName)
	if body.FullName == "" {
		return errJSON(c, fiber.StatusBadRequest, "nama lengkap wajib diisi")
	}
	if body.Gender != "P" {
		body.Gender = "L"
	}
	if body.ParticipantType == "" {
		body.ParticipantType = "TIM_ELOK"
	}
	if body.ArrivalSlot == "" {
		body.ArrivalSlot = "PAGI"
	}
	if body.Division == "" {
		body.Division = "Operational"
	}

	tok, err := database.GenerateSecureToken(20)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membuat token peserta")
	}
	stayInt := 0
	if body.IsStaying {
		stayInt = 1
	}

	res, err := h.DB.Exec(`
		INSERT INTO participants (qr_token, full_name, gender, participant_type, arrival_slot, division, role_title, committee_notes, table_label, hall_name, hall_floor, room_number, room_floor, room_notes, children_count, is_staying)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		tok, body.FullName, body.Gender, body.ParticipantType, body.ArrivalSlot, body.Division, body.RoleTitle,
		body.CommitteeNotes, body.TableLabel, body.HallName, body.HallFloor, body.RoomNumber, body.RoomFloor, body.RoomNotes, body.ChildrenCount, stayInt,
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menambah peserta")
	}
	if body.RoomNumber != "" {
		_, _ = h.DB.Exec(`INSERT OR IGNORE INTO room_handovers (room_number, status) VALUES (?, 'WAITING')`, body.RoomNumber)
		h.resyncRoomChildren(body.RoomNumber)
	}
	id, _ := res.LastInsertId()
	h.Hub.Broadcast("attendance_updated", fiber.Map{"participant_created": id})
	return okJSON(c, "Peserta ditambahkan", fiber.Map{"id": id, "qr_token": tok})
}

func (h *Handler) AdminUpdateParticipant(c *fiber.Ctx) error {
	id := c.Params("id")
	var prevRoom string
	_ = h.DB.QueryRow(`SELECT room_number FROM participants WHERE id = ?`, id).Scan(&prevRoom)

	var body models.Participant
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format data tidak valid")
	}
	if body.Gender != "P" {
		body.Gender = "L"
	}
	stayInt := 0
	if body.IsStaying {
		stayInt = 1
	}

	_, err := h.DB.Exec(`
		UPDATE participants
		SET full_name = ?, gender = ?, participant_type = ?, arrival_slot = ?, division = ?, role_title = ?, committee_notes = ?,
		    table_label = ?, hall_name = ?, hall_floor = ?, room_number = ?, room_floor = ?, room_notes = ?,
		    children_count = ?, is_staying = ?, updated_at = ?
		WHERE id = ?`,
		strings.TrimSpace(body.FullName), body.Gender, body.ParticipantType, body.ArrivalSlot, body.Division, body.RoleTitle, body.CommitteeNotes,
		body.TableLabel, body.HallName, body.HallFloor, body.RoomNumber, body.RoomFloor, body.RoomNotes,
		body.ChildrenCount, stayInt, nowWIBString(), id,
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui peserta")
	}
	if prevRoom != "" && prevRoom != body.RoomNumber {
		h.resyncRoomChildren(prevRoom)
	}
	if body.RoomNumber != "" {
		_, _ = h.DB.Exec(`INSERT OR IGNORE INTO room_handovers (room_number, status) VALUES (?, 'WAITING')`, body.RoomNumber)
		h.resyncRoomChildren(body.RoomNumber)
	}
	h.Hub.Broadcast("attendance_updated", fiber.Map{"participant_updated": id})
	return okJSON(c, "Data peserta diperbarui", nil)
}

// resyncRoomChildren recomputes a room's children_count from its participants.
func (h *Handler) resyncRoomChildren(room string) {
	if strings.TrimSpace(room) == "" {
		return
	}
	_, _ = h.DB.Exec(`UPDATE room_handovers SET children_count = COALESCE((SELECT SUM(children_count) FROM participants WHERE room_number = ?), 0) WHERE room_number = ?`, room, room)
}

func (h *Handler) AdminDeleteParticipant(c *fiber.Ctx) error {
	id := c.Params("id")
	var room string
	if err := h.DB.QueryRow(`SELECT room_number FROM participants WHERE id = ?`, id).Scan(&room); err != nil {
		if err == sql.ErrNoRows {
			return errJSON(c, fiber.StatusNotFound, "peserta tidak ditemukan")
		}
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat peserta")
	}
	if _, err := h.DB.Exec(`DELETE FROM participants WHERE id = ?`, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus peserta")
	}
	h.resyncRoomChildren(room)
	h.Hub.Broadcast("attendance_updated", fiber.Map{"participant_deleted": id})
	return okJSON(c, "Peserta dihapus", nil)
}

// AdminResetParticipantDevice moves a participant to a new phone ("Pindah
// Perangkat"). It issues a new qr_token, so the old phone's session stops
// working, and returns the personal pass link for the LO to show as a QR.
func (h *Handler) AdminResetParticipantDevice(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "ID peserta tidak valid")
	}
	var name string
	if err := h.DB.QueryRow(`SELECT full_name FROM participants WHERE id = ?`, id).Scan(&name); err != nil {
		return errJSON(c, fiber.StatusNotFound, "peserta tidak ditemukan")
	}
	newToken, err := database.GenerateSecureToken(20)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membuat token baru")
	}
	// The name stays locked: the new token goes only to the phone that scans
	// the LO's personal QR.
	if _, err := h.DB.Exec(`UPDATE participants SET qr_token = ?, device_bound_at = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		newToken, nowWIBString(), id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memindahkan perangkat")
	}
	// Stop targeted push notifications to the old phone; the new one re-subscribes.
	_, _ = h.DB.Exec(`DELETE FROM push_subscriptions WHERE participant_id = ?`, id)

	return okJSON(c, "Perangkat lama "+name+" tidak berlaku lagi. Minta peserta scan QR pribadi ini.", fiber.Map{
		"id":        id,
		"full_name": name,
		"qr_token":  newToken,
		"pass_path": "/p/" + newToken,
	})
}

func (h *Handler) AdminImportParticipants(c *fiber.Ctx) error {
	var body struct {
		Rows []models.Participant `json:"rows"`
	}
	if err := c.BodyParser(&body); err != nil || len(body.Rows) == 0 {
		return errJSON(c, fiber.StatusBadRequest, "daftar peserta untuk import kosong atau tidak valid")
	}

	inserted := 0
	for _, r := range body.Rows {
		name := strings.TrimSpace(r.FullName)
		if name == "" {
			continue
		}
		tok, err := database.GenerateSecureToken(20)
		if err != nil {
			continue
		}
		pType := r.ParticipantType
		if pType == "" {
			pType = "TIM_ELOK"
		}
		arr := r.ArrivalSlot
		if arr == "" {
			arr = "PAGI"
		}
		div := r.Division
		if div == "" {
			div = "Operational"
		}
		_, err = h.DB.Exec(`
			INSERT INTO participants (qr_token, full_name, participant_type, arrival_slot, division, role_title, table_label, room_number, is_staying)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1)`,
			tok, name, pType, arr, div, r.RoleTitle, r.TableLabel, r.RoomNumber,
		)
		if err == nil {
			inserted++
			if r.RoomNumber != "" {
				_, _ = h.DB.Exec(`INSERT OR IGNORE INTO room_handovers (room_number, status) VALUES (?, 'WAITING')`, r.RoomNumber)
			}
		}
	}
	return okJSON(c, fmt.Sprintf("%d peserta berhasil diimport", inserted), fiber.Map{"inserted": inserted})
}

func (h *Handler) AdminToggleAttendance(c *fiber.Ctx) error {
	var body struct {
		ParticipantID int64  `json:"participant_id"`
		SessionCode   string `json:"session_code"` // MORNING | NIGHT
		Present       bool   `json:"present"`
		CheckedBy     string `json:"checked_by"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format tidak valid")
	}
	sess := strings.ToUpper(strings.TrimSpace(body.SessionCode))
	if sess != "MORNING" && sess != "NIGHT" && sess != "ATK" {
		return errJSON(c, fiber.StatusBadRequest, "session_code harus MORNING, NIGHT, atau ATK")
	}

	if body.Present {
		by := strings.TrimSpace(body.CheckedBy)
		if by == "" {
			by = "Panitia / LO"
		}
		_, err := h.DB.Exec(`
			INSERT OR IGNORE INTO attendances (participant_id, session_code, checked_in_at, method, checked_by)
			VALUES (?, ?, ?, 'MANUAL_LO', ?)`,
			body.ParticipantID, sess, nowWIBString(), by,
		)
		if err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal mencatat kehadiran")
		}
	} else {
		_, err := h.DB.Exec(`DELETE FROM attendances WHERE participant_id = ? AND session_code = ?`, body.ParticipantID, sess)
		if err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal membatalkan kehadiran")
		}
	}

	h.Hub.Broadcast("attendance_updated", fiber.Map{
		"participant_id": body.ParticipantID,
		"session_code":   sess,
		"present":        body.Present,
	})
	return okJSON(c, "Status kehadiran diperbarui", nil)
}

func (h *Handler) AdminExportAttendanceCSV(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`
		SELECT p.full_name, p.participant_type, p.division, p.table_label, p.room_number,
		       COALESCE((SELECT checked_in_at FROM attendances a WHERE a.participant_id=p.id AND a.session_code='MORNING'), ''),
		       COALESCE((SELECT checked_in_at FROM attendances a WHERE a.participant_id=p.id AND a.session_code='NIGHT'), ''),
		       COALESCE((SELECT checked_in_at FROM attendances a WHERE a.participant_id=p.id AND a.session_code='ATK'), '')
		FROM participants p
		ORDER BY p.division ASC, p.full_name ASC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal mengekspor data")
	}
	defer rows.Close()

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Nama", "Kategori", "Divisi", "Meja", "Urut Kamar", "Hadir Pagi (WIB)", "Hadir Malam (WIB)", "Terima ATK (WIB)"})
	for rows.Next() {
		var name, pType, div, tbl, rm, mAt, nAt, aAt string
		if err := rows.Scan(&name, &pType, &div, &tbl, &rm, &mAt, &nAt, &aAt); err == nil {
			_ = w.Write([]string{name, pType, div, tbl, rm, mAt, nAt, aAt})
		}
	}
	w.Flush()

	c.Set("Content-Type", "text/csv; charset=utf-8")
	c.Set("Content-Disposition", `attachment; filename="rekap_kehadiran_elok2027.csv"`)
	return c.Send(buf.Bytes())
}

func (h *Handler) AdminListRooms(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`
		SELECT room_number, physical_room_number, bed_type, children_count, status,
		       picked_up_by_name, COALESCE(picked_up_at, ''), returned_by_name, COALESCE(returned_at, ''), notes
		FROM room_handovers
		ORDER BY room_number ASC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat data 17 kamar")
	}

	var handovers []models.RoomHandover
	for rows.Next() {
		var ho models.RoomHandover
		if err := rows.Scan(&ho.RoomNumber, &ho.PhysicalRoomNumber, &ho.BedType, &ho.ChildrenCount, &ho.Status,
			&ho.PickedUpByName, &ho.PickedUpAt, &ho.ReturnedByName, &ho.ReturnedAt, &ho.Notes); err == nil {
			handovers = append(handovers, ho)
		}
	}
	_ = rows.Close()

	rooms := make([]fiber.Map, 0, len(handovers))
	for _, ho := range handovers {
		occRows, oErr := h.DB.Query(`SELECT id, full_name, participant_type, arrival_slot, division FROM participants WHERE room_number = ? ORDER BY id ASC`, ho.RoomNumber)
		occupants := make([]fiber.Map, 0)
		if oErr == nil {
			for occRows.Next() {
				var oid int64
				var oname, otype, oarr, odiv string
				if err := occRows.Scan(&oid, &oname, &otype, &oarr, &odiv); err == nil {
					occupants = append(occupants, fiber.Map{
						"id":               oid,
						"full_name":        oname,
						"participant_type": otype,
						"arrival_slot":     oarr,
						"division":         odiv,
					})
				}
			}
			_ = occRows.Close()
		}

		rooms = append(rooms, fiber.Map{
			"room_number":          ho.RoomNumber,
			"physical_room_number": ho.PhysicalRoomNumber,
			"bed_type":             ho.BedType,
			"children_count":       ho.ChildrenCount,
			"status":               ho.Status,
			"picked_up_by_name":    ho.PickedUpByName,
			"picked_up_at":         ho.PickedUpAt,
			"returned_by_name":     ho.ReturnedByName,
			"returned_at":          ho.ReturnedAt,
			"notes":                ho.Notes,
			"occupants":            occupants,
		})
	}
	return okJSON(c, "OK", rooms)
}

func (h *Handler) AdminUpdateRoomHandover(c *fiber.Ctx) error {
	roomNum := strings.TrimSpace(c.Params("room_number"))
	var body struct {
		PhysicalRoomNumber string `json:"physical_room_number"`
		BedType            string `json:"bed_type"`
		Status             string `json:"status"` // WAITING | HANDED_OVER | RETURNED
		PickedUpByName     string `json:"picked_up_by_name"`
		ReturnedByName     string `json:"returned_by_name"`
		Notes              string `json:"notes"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format tidak valid")
	}

	st := strings.ToUpper(strings.TrimSpace(body.Status))
	if st != "WAITING" && st != "HANDED_OVER" && st != "RETURNED" {
		st = "WAITING"
	}

	var err error
	if st == "WAITING" {
		_, err = h.DB.Exec(`
			UPDATE room_handovers
			SET physical_room_number = ?,
			    bed_type = COALESCE(NULLIF(?, ''), bed_type),
			    status = 'WAITING',
			    picked_up_by_name = '',
			    picked_up_at = NULL,
			    returned_by_name = '',
			    returned_at = NULL,
			    notes = ?
			WHERE room_number = ?`,
			strings.TrimSpace(body.PhysicalRoomNumber), strings.TrimSpace(body.BedType),
			sanitizeText(body.Notes, 200), roomNum,
		)
	} else if st == "HANDED_OVER" {
		_, err = h.DB.Exec(`
			UPDATE room_handovers
			SET physical_room_number = ?,
			    bed_type = COALESCE(NULLIF(?, ''), bed_type),
			    status = 'HANDED_OVER',
			    picked_up_by_name = ?,
			    picked_up_at = COALESCE(NULLIF(picked_up_at, ''), ?),
			    returned_by_name = '',
			    returned_at = NULL,
			    notes = ?
			WHERE room_number = ?`,
			strings.TrimSpace(body.PhysicalRoomNumber), strings.TrimSpace(body.BedType),
			strings.TrimSpace(body.PickedUpByName), nowWIBString(),
			sanitizeText(body.Notes, 200), roomNum,
		)
	} else {
		_, err = h.DB.Exec(`
			UPDATE room_handovers
			SET physical_room_number = ?,
			    bed_type = COALESCE(NULLIF(?, ''), bed_type),
			    status = 'RETURNED',
			    picked_up_by_name = ?,
			    picked_up_at = COALESCE(NULLIF(picked_up_at, ''), ?),
			    returned_by_name = ?,
			    returned_at = ?,
			    notes = ?
			WHERE room_number = ?`,
			strings.TrimSpace(body.PhysicalRoomNumber), strings.TrimSpace(body.BedType),
			strings.TrimSpace(body.PickedUpByName), nowWIBString(),
			strings.TrimSpace(body.ReturnedByName), nowWIBString(),
			sanitizeText(body.Notes, 200), roomNum,
		)
	}
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui status kunci kamar")
	}

	h.Hub.Broadcast("settings_updated", fiber.Map{"room_number": roomNum, "status": st})
	return okJSON(c, "Status kamar diperbarui", nil)
}

func (h *Handler) AdminListRundown(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`
		SELECT id, day_label, block_name, start_time, end_time, duration_mins, title, public_title, pic_label, dress_code, is_public, sort_order, is_active,
		       exec_status, actual_start, actual_end, committee_note
		FROM rundown_items ORDER BY sort_order ASC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat rundown lengkap")
	}
	defer rows.Close()

	list := make([]models.RundownItem, 0)
	for rows.Next() {
		var it models.RundownItem
		var isPub, isAct int
		if err := rows.Scan(&it.ID, &it.DayLabel, &it.BlockName, &it.StartTime, &it.EndTime, &it.DurationMins,
			&it.Title, &it.PublicTitle, &it.PICLabel, &it.DressCode, &isPub, &it.SortOrder, &isAct,
			&it.ExecStatus, &it.ActualStart, &it.ActualEnd, &it.CommitteeNote); err == nil {
			it.IsPublic = isPub == 1
			it.IsActive = isAct == 1
			if it.ExecStatus == "" {
				it.ExecStatus = "PENDING"
			}
			list = append(list, it)
		}
	}
	return okJSON(c, "OK", list)
}

func (h *Handler) AdminUpdateRundownItem(c *fiber.Ctx) error {
	id := c.Params("id")
	var body models.RundownItem
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format rundown tidak valid")
	}
	pubInt := 0
	if body.IsPublic {
		pubInt = 1
	}
	_, err := h.DB.Exec(`
		UPDATE rundown_items
		SET start_time = ?, end_time = ?, duration_mins = ?, title = ?, public_title = ?, pic_label = ?, dress_code = ?, is_public = ?
		WHERE id = ?`,
		body.StartTime, body.EndTime, body.DurationMins, body.Title, body.PublicTitle, body.PICLabel, body.DressCode, pubInt, id,
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui item rundown")
	}
	h.Hub.Broadcast("settings_updated", fiber.Map{"rundown_updated": id})
	return okJSON(c, "Item rundown diperbarui", nil)
}

func (h *Handler) AdminActivateRundownItem(c *fiber.Ctx) error {
	id := c.Params("id")
	_, _ = h.DB.Exec(`UPDATE rundown_items SET is_active = 0`)
	_, err := h.DB.Exec(`UPDATE rundown_items SET is_active = 1 WHERE id = ?`, id)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal mengaktifkan sesi rundown")
	}
	h.Hub.Broadcast("settings_updated", fiber.Map{"active_rundown_id": id})
	return okJSON(c, "Sesi aktif rundown diperbarui", nil)
}

func (h *Handler) AdminCreateRundownItem(c *fiber.Ctx) error {
	var body struct {
		DayLabel     string `json:"day_label"`
		BlockName    string `json:"block_name"`
		StartTime    string `json:"start_time"`
		EndTime      string `json:"end_time"`
		DurationMins int    `json:"duration_mins"`
		Title        string `json:"title"`
		PublicTitle  string `json:"public_title"`
		PICLabel     string `json:"pic_label"`
		DressCode    string `json:"dress_code"`
		IsPublic     *bool  `json:"is_public"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format sesi rundown tidak valid")
	}
	if strings.TrimSpace(body.Title) == "" {
		return errJSON(c, fiber.StatusBadRequest, "judul kegiatan wajib diisi")
	}
	if body.DayLabel == "" {
		body.DayLabel = "Hari 1"
	}
	if body.BlockName == "" {
		body.BlockName = "Agenda"
	}
	if body.StartTime == "" {
		body.StartTime = "08.00"
	}
	if body.EndTime == "" {
		body.EndTime = "08.30"
	}
	if body.DurationMins <= 0 {
		body.DurationMins = 15
	}
	var maxSort int
	_ = h.DB.QueryRow(`SELECT COALESCE(MAX(sort_order), 0) FROM rundown_items`).Scan(&maxSort)
	isPub := true
	pubInt := 1
	if body.IsPublic != nil && !*body.IsPublic {
		isPub = false
		pubInt = 0
	}
	res, err := h.DB.Exec(`
		INSERT INTO rundown_items (day_label, block_name, start_time, end_time, duration_mins, title, public_title, pic_label, dress_code, is_public, sort_order, is_active)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`,
		sanitizeText(body.DayLabel, 60), sanitizeText(body.BlockName, 60),
		sanitizeText(body.StartTime, 20), sanitizeText(body.EndTime, 20),
		body.DurationMins, sanitizeText(body.Title, 140), sanitizeText(body.PublicTitle, 140),
		sanitizeText(body.PICLabel, 100), sanitizeText(body.DressCode, 100), pubInt, maxSort+1,
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menambah sesi rundown")
	}
	newID, _ := res.LastInsertId()
	created := models.RundownItem{
		ID:           newID,
		DayLabel:     sanitizeText(body.DayLabel, 60),
		BlockName:    sanitizeText(body.BlockName, 60),
		StartTime:    sanitizeText(body.StartTime, 20),
		EndTime:      sanitizeText(body.EndTime, 20),
		DurationMins: body.DurationMins,
		Title:        sanitizeText(body.Title, 140),
		PublicTitle:  sanitizeText(body.PublicTitle, 140),
		PICLabel:     sanitizeText(body.PICLabel, 100),
		DressCode:    sanitizeText(body.DressCode, 100),
		IsPublic:     isPub,
		SortOrder:    maxSort + 1,
		IsActive:     false,
	}
	h.Hub.Broadcast("settings_updated", fiber.Map{"rundown_created": created.ID})
	return okJSON(c, "Sesi rundown ditambahkan", created)
}

func (h *Handler) AdminDeleteRundownItem(c *fiber.Ctx) error {
	id := c.Params("id")
	if _, err := h.DB.Exec(`DELETE FROM rundown_items WHERE id = ?`, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus sesi rundown")
	}
	h.Hub.Broadcast("settings_updated", fiber.Map{"rundown_deleted": id})
	return okJSON(c, "Sesi rundown dihapus", nil)
}

func normalizeExcelTimeCell(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil && f >= 0 && f < 1 {
		totalMins := int(f*24*60 + 0.5)
		return fmt.Sprintf("%02d.%02d", (totalMins/60)%24, totalMins%60)
	}
	return strings.ReplaceAll(s, ":", ".")
}

func (h *Handler) AdminImportRundown(c *fiber.Ctx) error {
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		return errJSON(c, fiber.StatusBadRequest, "pilih file Excel (.xlsx) atau .csv terlebih dahulu")
	}
	if fh.Size > 15*1024*1024 {
		return errJSON(c, fiber.StatusRequestEntityTooLarge, "ukuran file maksimal 15 MB")
	}
	src, err := fh.Open()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membaca file rundown")
	}
	defer src.Close()
	rawBytes, err := io.ReadAll(io.LimitReader(src, 15*1024*1024+1))
	if err != nil || len(rawBytes) > 15*1024*1024 {
		return errJSON(c, fiber.StatusBadRequest, "gagal memuat data file rundown")
	}

	rows, err := spreadsheet.ParseTableFile(fh.Filename, rawBytes)
	if err != nil {
		return errJSON(c, fiber.StatusBadRequest, err.Error())
	}
	if len(rows) == 0 {
		return errJSON(c, fiber.StatusBadRequest, "file kosong atau tidak terbaca")
	}

	colIdx := map[string]int{
		"day": -1, "block": -1, "start": -1, "end": -1, "dur": -1,
		"title": -1, "public": -1, "pic": -1, "dress": -1,
	}
	startRow := 0
	for cIdx, cell := range rows[0] {
		if key := rundownHeaderKey(cell); key != "" && colIdx[key] < 0 {
			colIdx[key] = cIdx
		}
	}
	if colIdx["title"] >= 0 || colIdx["start"] >= 0 {
		startRow = 1
	} else {
		// Positional fallback
		if len(rows[0]) <= 4 {
			colIdx["start"], colIdx["end"], colIdx["dur"], colIdx["title"] = 0, 1, 2, 3
		} else {
			colIdx["day"], colIdx["start"], colIdx["end"], colIdx["dur"], colIdx["title"], colIdx["public"] = 0, 1, 2, 3, 4, 5
		}
	}

	readCell := func(r []string, key string) string {
		idx := colIdx[key]
		if idx < 0 || idx >= len(r) {
			return ""
		}
		return strings.TrimSpace(r[idx])
	}

	items := make([]models.RundownItem, 0, len(rows))
	for _, r := range rows[startRow:] {
		title := sanitizeText(readCell(r, "title"), 140)
		if title == "" {
			continue
		}
		day := sanitizeText(readCell(r, "day"), 60)
		if day == "" {
			day = "Sabtu, 2 Januari 2027"
		}
		block := sanitizeText(readCell(r, "block"), 60)
		if block == "" {
			block = "Agenda Acara"
		}
		startTime := normalizeExcelTimeCell(readCell(r, "start"))
		if startTime == "" {
			startTime = "08.00"
		}
		endTime := normalizeExcelTimeCell(readCell(r, "end"))
		durMins := 15
		if dRaw := readCell(r, "dur"); dRaw != "" {
			if f, err := strconv.ParseFloat(dRaw, 64); err == nil && f > 0 {
				durMins = int(f + 0.5)
			}
		}
		pubTitle := sanitizeText(readCell(r, "public"), 140)
		if pubTitle == "" {
			pubTitle = title
		}
		items = append(items, models.RundownItem{
			DayLabel:     day,
			BlockName:    block,
			StartTime:    startTime,
			EndTime:      endTime,
			DurationMins: durMins,
			Title:        title,
			PublicTitle:  pubTitle,
			PICLabel:     sanitizeText(readCell(r, "pic"), 100),
			DressCode:    sanitizeText(readCell(r, "dress"), 100),
			IsPublic:     true,
		})
	}
	if len(items) == 0 {
		return errJSON(c, fiber.StatusBadRequest, "tidak ada baris kegiatan yang valid di dalam file")
	}

	replaceMode := strings.ToLower(strings.TrimSpace(c.FormValue("mode"))) != "append"
	tx, err := h.DB.Begin()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memulai transaksi import rundown")
	}
	defer func() { _ = tx.Rollback() }()

	baseOrder := 0
	if replaceMode {
		_, _ = tx.Exec(`DELETE FROM rundown_items`)
	} else {
		_ = tx.QueryRow(`SELECT COALESCE(MAX(sort_order), 0) FROM rundown_items`).Scan(&baseOrder)
	}

	for i, it := range items {
		isAct := 0
		if replaceMode && i == 0 {
			isAct = 1
		}
		if _, err := tx.Exec(`
			INSERT INTO rundown_items (day_label, block_name, start_time, end_time, duration_mins, title, public_title, pic_label, dress_code, is_public, sort_order, is_active)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)`,
			it.DayLabel, it.BlockName, it.StartTime, it.EndTime, it.DurationMins, it.Title, it.PublicTitle, it.PICLabel, it.DressCode, baseOrder+i+1, isAct,
		); err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan baris rundown")
		}
	}
	if err := tx.Commit(); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyelesaikan import rundown")
	}

	if replaceMode && len(items) > 0 {
		tSt := h.getTimerState()
		tSt.SessionTitle = items[0].PublicTitle
		tSt.PICLabel = items[0].PICLabel
		tSt.DurationSec = items[0].DurationMins * 60
		tSt.RemainingSec = tSt.DurationSec
		tSt.Status = "STOPPED"
		tSt.EndsAtUnixMs = 0
		_ = h.saveTimerState(tSt)
		h.Hub.Broadcast("timer_updated", tSt)
	}
	h.Hub.Broadcast("settings_updated", fiber.Map{"rundown_imported": len(items)})
	return okJSON(c, fmt.Sprintf("%d sesi rundown berhasil diimpor", len(items)), fiber.Map{"inserted": len(items)})
}

func (h *Handler) AdminUpdateSettings(c *fiber.Ctx) error {
	var body map[string]string
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format pengaturan tidak valid")
	}

	allowed := map[string]bool{
		"event_title":                    true,
		"venue_name":                     true,
		"venue_masked_name":              true,
		"reveal_venue_name":              true,
		"default_hall_name":              true,
		"default_hall_floor":             true,
		"prayer_location":                true,
		"dining_location":                true,
		"luggage_location":               true,
		"checkout_info":                  true,
		"dresscode_day":                  true,
		"dresscode_night":                true,
		"dresscode_sunday":               true,
		"dresscode_default_outfit":       true,
		"yel_yel_lyrics":                 true,
		"checkin_enabled":                true,
		"active_checkin_session":         true,
		"checkin_qr_rotate_minutes":      true,
		"room_reveal_enabled":            true,
		"allow_participant_photo_upload": true,
		"allow_audience_wall_spotlight":  true,
		"wall_source_mode":               true,
		"wall_animation_style":           true,
		"wall_interval_sec":              true,
		"wall_grid_limit":                true,
		"live_announcement":              true,
		"gdrive_documentation_url":       true,
		"event_dates":                    true,
		"contacts_json":                  true,
		"hub_theme_json":                 true,
	}

	for k, v := range body {
		if allowed[k] {
			val := strings.TrimSpace(v)
			if k == "checkin_qr_rotate_minutes" {
				m, convErr := strconv.Atoi(val)
				if convErr != nil || m < minCheckinQRMinutes || m > maxCheckinQRMinutes {
					return errJSON(c, fiber.StatusBadRequest, fmt.Sprintf("durasi QR absen harus %d-%d menit", minCheckinQRMinutes, maxCheckinQRMinutes))
				}
				val = strconv.Itoa(m)
			}
			if k == "contacts_json" {
				var parsed []map[string]string
				if err := json.Unmarshal([]byte(val), &parsed); err != nil {
					return errJSON(c, fiber.StatusBadRequest, "format daftar kontak LO harus berupa JSON array yang valid")
				}
			}
			if k == "hub_theme_json" {
				cleanTheme, parseErr := sanitizeHubTheme(val)
				if parseErr != nil {
					return errJSON(c, fiber.StatusBadRequest, "format tema ElokHub tidak valid")
				}
				b, _ := json.Marshal(cleanTheme)
				val = string(b)
			}
			if err := h.setSetting(k, val); err != nil {
				return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan pengaturan "+k)
			}
		}
	}

	h.Hub.Broadcast("settings_updated", body)
	return okJSON(c, "Pengaturan acara diperbarui", nil)
}

func (h *Handler) AdminTimekeeperControl(c *fiber.Ctx) error {
	var body struct {
		Action       string `json:"action"` // start | pause | reset | adjust_sec | set_session | flash_cue
		SessionTitle string `json:"session_title"`
		PICLabel     string `json:"pic_label"`
		DurationSec  int    `json:"duration_sec"`
		DeltaSec     int    `json:"delta_sec"`
		FlashCueText string `json:"flash_cue_text"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format perintah timer tidak valid")
	}

	st := h.getTimerState()
	nowMs := time.Now().UnixMilli()

	switch strings.ToLower(strings.TrimSpace(body.Action)) {
	case "set_session":
		if body.SessionTitle != "" {
			st.SessionTitle = body.SessionTitle
		}
		if body.PICLabel != "" {
			st.PICLabel = body.PICLabel
		}
		if body.DurationSec > 0 {
			st.DurationSec = body.DurationSec
			st.RemainingSec = body.DurationSec
		}
		st.Status = "STOPPED"
		st.EndsAtUnixMs = 0
		st.FlashCueText = ""
	case "start":
		if st.RemainingSec <= 0 {
			st.RemainingSec = st.DurationSec
		}
		st.Status = "RUNNING"
		st.EndsAtUnixMs = nowMs + int64(st.RemainingSec)*1000
	case "pause":
		if st.Status == "RUNNING" && st.EndsAtUnixMs > 0 {
			rem := int((st.EndsAtUnixMs - nowMs + 999) / 1000)
			if rem < 0 {
				rem = 0
			}
			st.RemainingSec = rem
		}
		st.Status = "PAUSED"
		st.EndsAtUnixMs = 0
	case "reset":
		st.Status = "STOPPED"
		st.RemainingSec = st.DurationSec
		st.EndsAtUnixMs = 0
		st.FlashCueText = ""
	case "adjust_sec":
		st.RemainingSec += body.DeltaSec
		if st.RemainingSec < 0 {
			st.RemainingSec = 0
		}
		if st.Status == "RUNNING" {
			st.EndsAtUnixMs = nowMs + int64(st.RemainingSec)*1000
		}
	case "set_duration":
		if body.DurationSec <= 0 {
			return errJSON(c, fiber.StatusBadRequest, "durasi minimal 1 detik")
		}
		if body.DurationSec > 86400 {
			return errJSON(c, fiber.StatusBadRequest, "durasi maksimal 24 jam")
		}
		if strings.TrimSpace(body.SessionTitle) != "" {
			st.SessionTitle = sanitizeText(body.SessionTitle, 140)
		}
		if strings.TrimSpace(body.PICLabel) != "" {
			st.PICLabel = sanitizeText(body.PICLabel, 100)
		}
		st.DurationSec = body.DurationSec
		st.RemainingSec = body.DurationSec
		st.Status = "STOPPED"
		st.EndsAtUnixMs = 0
		st.FlashCueText = ""
	case "flash_cue":
		st.FlashCueText = sanitizeText(body.FlashCueText, 120)
	default:
		return errJSON(c, fiber.StatusBadRequest, "aksi timekeeper tidak dikenali")
	}

	if err := h.saveTimerState(st); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan status timer")
	}
	h.Hub.Broadcast("timer_updated", st)
	return okJSON(c, "Timer diperbarui", st)
}

func (h *Handler) AdminStageControl(c *fiber.Ctx) error {
	var body struct {
		ScreenID            int     `json:"screen_id"`
		ApplyAll            bool    `json:"apply_all"`
		ScreenLabel         *string `json:"screen_label"`
		Blackout            *bool   `json:"blackout"`
		Mode                string  `json:"mode"`
		LaunchStep          *int    `json:"launch_step"`
		LaunchKicker        *string `json:"launch_kicker"`
		LaunchPreTitle      *string `json:"launch_pre_title"`
		LaunchTitle         *string `json:"launch_title"`
		LaunchSubtitle      *string `json:"launch_subtitle"`
		LaunchLogoURL       *string `json:"launch_logo_url"`
		LaunchCountdownFrom *int    `json:"launch_countdown_from"`
		CustomBadge         *string `json:"custom_badge"`
		CustomTitle         *string `json:"custom_title"`
		CustomSubtitle      *string `json:"custom_subtitle"`
		PPTDeckID           *int64   `json:"ppt_deck_id"`
		PPTSlideNumber      *int     `json:"ppt_slide_number"`
		VideoID             *int64   `json:"video_id"`
		VideoURL            *string  `json:"video_url"`
		VideoTitle          *string  `json:"video_title"`
		VideoStatus         *string  `json:"video_status"`
		VideoPositionSec    *float64 `json:"video_position_sec"`
		VideoStartedAtMs    *int64   `json:"video_started_at_ms"`
		VideoLoop           *bool    `json:"video_loop"`
		VideoMuted          *bool    `json:"video_muted"`
		VideoEndAction      *string  `json:"video_end_action"`
		VideoBumpSeq        bool     `json:"video_bump_seq"`
		BgPreset            string   `json:"bg_preset"`
		BgImageURL          *string `json:"bg_image_url"`
		BgOverlayAlpha      *int    `json:"bg_overlay_alpha"`
		HideStageTimer      *bool   `json:"hide_stage_timer"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format kontrol panggung tidak valid")
	}

	allowedModes := map[string]bool{
		"WELCOME":      true,
		"RUNDOWN_DAY1": true,
		"RUNDOWN_DAY2": true,
		"LIVE_AGENDA":  true,
		"LAUNCHING":    true,
		"TIMER_FOCUS":  true,
		"PHOTO_WALL":   true,
		"QUIZ_LIVE":    true,
		"CUSTOM_SLIDE": true,
		"PPT_SLIDE":    true,
		"VIDEO":        true,
	}
	mode := strings.ToUpper(strings.TrimSpace(body.Mode))
	if mode != "" && !allowedModes[mode] {
		return errJSON(c, fiber.StatusBadRequest, "mode panggung tidak dikenali")
	}

	allowedBg := map[string]bool{
		"ROYAL_PURPLE":  true,
		"IMPERIAL_GOLD": true,
		"GALA_NIGHT":    true,
		"EMERALD_TECH":  true,
		"CUSTOM_IMAGE":  true,
	}
	bg := strings.ToUpper(strings.TrimSpace(body.BgPreset))
	if bg != "" && !allowedBg[bg] {
		return errJSON(c, fiber.StatusBadRequest, "tema background panggung tidak dikenali")
	}

	applyPatch := func(st models.StageState, includeLabel bool) models.StageState {
		if includeLabel && body.ScreenLabel != nil {
			lbl := sanitizeText(*body.ScreenLabel, 32)
			if lbl != "" {
				st.ScreenLabel = lbl
			}
		}
		if body.Blackout != nil {
			st.Blackout = *body.Blackout
		}
		if mode != "" {
			st.Mode = mode
		}
		if body.LaunchStep != nil {
			st.LaunchStep = *body.LaunchStep
		}
		if body.LaunchKicker != nil {
			st.LaunchKicker = sanitizeText(*body.LaunchKicker, 100)
		}
		if body.LaunchPreTitle != nil {
			st.LaunchPreTitle = sanitizeText(*body.LaunchPreTitle, 140)
		}
		if body.LaunchTitle != nil {
			st.LaunchTitle = sanitizeText(*body.LaunchTitle, 140)
		}
		if body.LaunchSubtitle != nil {
			st.LaunchSubtitle = sanitizeText(*body.LaunchSubtitle, 200)
		}
		if body.LaunchLogoURL != nil {
			st.LaunchLogoURL = sanitizeText(*body.LaunchLogoURL, 300)
		}
		if body.LaunchCountdownFrom != nil {
			n := *body.LaunchCountdownFrom
			if n < 3 {
				n = 3
			} else if n > 10 {
				n = 10
			}
			st.LaunchCountdownFrom = n
		}
		if body.CustomBadge != nil {
			st.CustomBadge = sanitizeText(*body.CustomBadge, 80)
		}
		if body.CustomTitle != nil {
			st.CustomTitle = sanitizeText(*body.CustomTitle, 140)
		}
		if body.CustomSubtitle != nil {
			st.CustomSubtitle = sanitizeText(*body.CustomSubtitle, 240)
		}
		if body.PPTDeckID != nil {
			st.PPTDeckID = *body.PPTDeckID
		}
		if body.PPTSlideNumber != nil {
			st.PPTSlideNumber = *body.PPTSlideNumber
		}
		if body.VideoID != nil {
			st.VideoID = *body.VideoID
		}
		if body.VideoURL != nil {
			st.VideoURL = sanitizeText(*body.VideoURL, 300)
		}
		if body.VideoTitle != nil {
			st.VideoTitle = sanitizeText(*body.VideoTitle, 120)
		}
		if body.VideoStatus != nil {
			vs := strings.ToUpper(strings.TrimSpace(*body.VideoStatus))
			if vs == "PLAYING" || vs == "PAUSED" {
				st.VideoStatus = vs
			}
		}
		if body.VideoPositionSec != nil {
			pos := *body.VideoPositionSec
			if pos < 0 {
				pos = 0
			}
			st.VideoPositionSec = pos
		}
		if body.VideoStartedAtMs != nil {
			st.VideoStartedAtMs = *body.VideoStartedAtMs
		} else if body.VideoStatus != nil {
			if strings.EqualFold(strings.TrimSpace(*body.VideoStatus), "PLAYING") {
				st.VideoStartedAtMs = time.Now().UnixMilli()
			} else {
				st.VideoStartedAtMs = 0
			}
		}
		if body.VideoLoop != nil {
			st.VideoLoop = *body.VideoLoop
		}
		if body.VideoMuted != nil {
			st.VideoMuted = *body.VideoMuted
		}
		if body.VideoEndAction != nil {
			ea := strings.ToUpper(strings.TrimSpace(*body.VideoEndAction))
			if ea == "HOLD" || ea == "LOOP" || ea == "WELCOME" {
				st.VideoEndAction = ea
			}
		}
		if body.VideoBumpSeq || body.VideoStatus != nil || body.VideoPositionSec != nil || body.VideoURL != nil {
			st.VideoCommandSeq++
		}
		if bg != "" {
			st.BgPreset = bg
		}
		if body.BgImageURL != nil {
			st.BgImageURL = sanitizeText(*body.BgImageURL, 300)
		}
		if body.BgOverlayAlpha != nil {
			alpha := *body.BgOverlayAlpha
			if alpha < 0 {
				alpha = 0
			} else if alpha > 90 {
				alpha = 90
			}
			st.BgOverlayAlpha = alpha
		}
		if body.HideStageTimer != nil {
			st.HideStageTimer = *body.HideStageTimer
		}
		st.UpdatedAtMs = time.Now().UnixMilli()
		return st
	}

	targetID := normalizeScreenID(body.ScreenID)
	screens := h.getStageScreens()
	if body.ApplyAll {
		for i := 1; i <= MaxProjectorScreens; i++ {
			k := fmt.Sprintf("%d", i)
			screens[k] = applyPatch(screens[k], false)
		}
		if err := h.saveStageScreens(screens); err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan status semua proyektor")
		}
		st := screens[fmt.Sprintf("%d", targetID)]
		h.Hub.Broadcast("stage_updated", fiber.Map{
			"screen_id": targetID,
			"apply_all": true,
			"stage":     st,
			"screens":   screens,
		})
		return okJSON(c, "Semua proyektor (P1–P4) diperbarui", st)
	}

	key := fmt.Sprintf("%d", targetID)
	updated := applyPatch(screens[key], true)
	st, savedScreens, err := h.saveStageStateForScreen(targetID, updated)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan status layar panggung")
	}
	h.Hub.Broadcast("stage_updated", fiber.Map{
		"screen_id": targetID,
		"apply_all": false,
		"stage":     st,
		"screens":   savedScreens,
	})
	return okJSON(c, fmt.Sprintf("Proyektor P%d (%s) diperbarui", targetID, st.ScreenLabel), st)
}

func (h *Handler) AdminUploadLaunchingLogo(c *fiber.Ctx) error {
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		return errJSON(c, fiber.StatusBadRequest, "pilih gambar logo/ikon launching terlebih dahulu")
	}
	if fh.Size > 15*1024*1024 {
		return errJSON(c, fiber.StatusRequestEntityTooLarge, "ukuran logo maksimal 15 MB")
	}
	src, err := fh.Open()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membaca file logo")
	}
	defer src.Close()
	data, err := io.ReadAll(io.LimitReader(src, 15*1024*1024+1))
	if err != nil || len(data) > 15*1024*1024 {
		return errJSON(c, fiber.StatusBadRequest, "file logo terlalu besar atau rusak")
	}
	ext, ok := detectStageImageExt(data)
	if !ok {
		return errJSON(c, fiber.StatusBadRequest, "format wajib berupa PNG, JPG, WebP, atau GIF")
	}
	bgDir := filepath.Join(h.resolvedPPTDir(), "backgrounds")
	if err := os.MkdirAll(bgDir, 0755); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyiapkan folder logo")
	}
	fn := "launch_" + uuid.NewString() + ext
	if err := os.WriteFile(filepath.Join(bgDir, fn), data, 0644); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan logo launching")
	}
	logoURL := "/uploads/ppt/backgrounds/" + fn
	screens := h.getStageScreens()
	nowMs := time.Now().UnixMilli()
	for i := 1; i <= MaxProjectorScreens; i++ {
		k := fmt.Sprintf("%d", i)
		s := screens[k]
		s.LaunchLogoURL = logoURL
		s.UpdatedAtMs = nowMs
		screens[k] = s
	}
	if err := h.saveStageScreens(screens); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui status launching")
	}
	st := screens["1"]
	h.Hub.Broadcast("stage_updated", fiber.Map{"screen_id": 1, "apply_all": true, "stage": st, "screens": screens})
	return okJSON(c, "Logo reveal Grand Launching diperbarui", st)
}

func (h *Handler) AdminUploadStageBackground(c *fiber.Ctx) error {
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		return errJSON(c, fiber.StatusBadRequest, "pilih file gambar background terlebih dahulu")
	}
	if fh.Size > 15*1024*1024 {
		return errJSON(c, fiber.StatusRequestEntityTooLarge, "ukuran background maksimal 15 MB")
	}
	src, err := fh.Open()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membaca file background")
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, 15*1024*1024+1))
	if err != nil || len(data) > 15*1024*1024 {
		return errJSON(c, fiber.StatusBadRequest, "file gambar terlalu besar atau rusak")
	}
	ext, ok := detectStageImageExt(data)
	if !ok {
		return errJSON(c, fiber.StatusBadRequest, "format wajib berupa gambar PNG, JPG, WebP, atau GIF")
	}

	bgDir := filepath.Join(h.resolvedPPTDir(), "backgrounds")
	if err := os.MkdirAll(bgDir, 0755); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyiapkan folder background")
	}
	fn := "bg_" + uuid.NewString() + ext
	if err := os.WriteFile(filepath.Join(bgDir, fn), data, 0644); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan gambar background")
	}

	screenID, _ := strconv.Atoi(strings.TrimSpace(c.FormValue("screen_id")))
	if screenID <= 0 {
		screenID = c.QueryInt("screen", 1)
	}
	targetID := normalizeScreenID(screenID)
	applyAll := strings.EqualFold(strings.TrimSpace(c.FormValue("apply_all")), "true")
	bgURL := "/uploads/ppt/backgrounds/" + fn

	if applyAll {
		screens := h.getStageScreens()
		nowMs := time.Now().UnixMilli()
		for i := 1; i <= MaxProjectorScreens; i++ {
			k := fmt.Sprintf("%d", i)
			s := screens[k]
			s.BgPreset = "CUSTOM_IMAGE"
			s.BgImageURL = bgURL
			if s.BgOverlayAlpha == 0 {
				s.BgOverlayAlpha = 45
			}
			s.UpdatedAtMs = nowMs
			screens[k] = s
		}
		if err := h.saveStageScreens(screens); err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal menerapkan background semua proyektor")
		}
		st := screens[fmt.Sprintf("%d", targetID)]
		h.Hub.Broadcast("stage_updated", fiber.Map{"screen_id": targetID, "apply_all": true, "stage": st, "screens": screens})
		return okJSON(c, "Background semua proyektor diperbarui real-time", st)
	}

	st := h.getStageStateForScreen(targetID)
	st.BgPreset = "CUSTOM_IMAGE"
	st.BgImageURL = bgURL
	if st.BgOverlayAlpha == 0 {
		st.BgOverlayAlpha = 45
	}
	saved, screens, err := h.saveStageStateForScreen(targetID, st)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menerapkan background panggung")
	}
	h.Hub.Broadcast("stage_updated", fiber.Map{"screen_id": targetID, "apply_all": false, "stage": saved, "screens": screens})
	return okJSON(c, fmt.Sprintf("Background Proyektor P%d diperbarui", targetID), saved)
}

func (h *Handler) AdminListQuizQuestions(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`
		SELECT id, sort_order, question_text, option_a, option_b, option_c, option_d, correct_option, time_limit_sec, points_base
		FROM quiz_questions ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat bank soal quiz")
	}
	defer rows.Close()

	qs := make([]models.QuizQuestion, 0)
	for rows.Next() {
		var q models.QuizQuestion
		if err := rows.Scan(&q.ID, &q.SortOrder, &q.QuestionText, &q.OptionA, &q.OptionB, &q.OptionC, &q.OptionD, &q.CorrectOption, &q.TimeLimitSec, &q.PointsBase); err == nil {
			qs = append(qs, q)
		}
	}
	return okJSON(c, "OK", qs)
}

func (h *Handler) AdminSaveQuizQuestion(c *fiber.Ctx) error {
	var body models.QuizQuestion
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format soal tidak valid")
	}
	body.CorrectOption = strings.ToUpper(strings.TrimSpace(body.CorrectOption))
	if body.QuestionText == "" || (body.CorrectOption != "A" && body.CorrectOption != "B" && body.CorrectOption != "C" && body.CorrectOption != "D") {
		return errJSON(c, fiber.StatusBadRequest, "pertanyaan dan kunci jawaban (A/B/C/D) wajib diisi")
	}
	if body.TimeLimitSec <= 0 {
		body.TimeLimitSec = 20
	}
	if body.PointsBase <= 0 {
		body.PointsBase = 500
	}

	if body.ID > 0 {
		_, err := h.DB.Exec(`
			UPDATE quiz_questions SET sort_order=?, question_text=?, option_a=?, option_b=?, option_c=?, option_d=?, correct_option=?, time_limit_sec=?, points_base=?
			WHERE id=?`,
			body.SortOrder, body.QuestionText, body.OptionA, body.OptionB, body.OptionC, body.OptionD, body.CorrectOption, body.TimeLimitSec, body.PointsBase, body.ID,
		)
		if err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui soal")
		}
		h.Hub.Broadcast("quiz_updated", fiber.Map{"question_id": body.ID})
		return okJSON(c, "Soal diperbarui", body)
	}

	if body.SortOrder <= 0 {
		var maxSort int
		_ = h.DB.QueryRow(`SELECT COALESCE(MAX(sort_order), 0) FROM quiz_questions`).Scan(&maxSort)
		body.SortOrder = maxSort + 1
	}
	res, err := h.DB.Exec(`
		INSERT INTO quiz_questions (sort_order, question_text, option_a, option_b, option_c, option_d, correct_option, time_limit_sec, points_base)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		body.SortOrder, body.QuestionText, body.OptionA, body.OptionB, body.OptionC, body.OptionD, body.CorrectOption, body.TimeLimitSec, body.PointsBase,
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menambah soal")
	}
	body.ID, _ = res.LastInsertId()
	h.Hub.Broadcast("quiz_updated", fiber.Map{"question_id": body.ID})
	return okJSON(c, "Soal ditambahkan", body)
}

func (h *Handler) AdminDeleteQuizQuestion(c *fiber.Ctx) error {
	id := c.Params("id")
	if _, err := h.DB.Exec(`DELETE FROM quiz_questions WHERE id = ?`, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus soal")
	}
	h.Hub.Broadcast("quiz_updated", fiber.Map{"deleted_id": id})
	return okJSON(c, "Soal dihapus", nil)
}

func (h *Handler) AdminImportQuizQuestions(c *fiber.Ctx) error {
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		return errJSON(c, fiber.StatusBadRequest, "pilih file Excel (.xlsx) atau .csv soal quiz")
	}
	if fh.Size > 15*1024*1024 {
		return errJSON(c, fiber.StatusRequestEntityTooLarge, "ukuran file maksimal 15 MB")
	}
	src, err := fh.Open()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membaca file soal")
	}
	defer src.Close()
	rawBytes, err := io.ReadAll(io.LimitReader(src, 15*1024*1024+1))
	if err != nil || len(rawBytes) > 15*1024*1024 {
		return errJSON(c, fiber.StatusBadRequest, "gagal memuat data file soal")
	}

	rows, err := spreadsheet.ParseTableFile(fh.Filename, rawBytes)
	if err != nil {
		return errJSON(c, fiber.StatusBadRequest, err.Error())
	}
	if len(rows) == 0 {
		return errJSON(c, fiber.StatusBadRequest, "file soal kosong")
	}

	colIdx := map[string]int{"q": -1, "a": -1, "b": -1, "c": -1, "d": -1, "key": -1, "sec": -1, "pts": -1}
	startRow := 0
	for cIdx, cell := range rows[0] {
		low := strings.ToLower(strings.TrimSpace(cell))
		switch {
		case strings.Contains(low, "tanya") || strings.Contains(low, "soal") || strings.Contains(low, "question"):
			colIdx["q"] = cIdx
		case low == "a" || strings.Contains(low, "opsi a") || strings.Contains(low, "pilihan a"):
			colIdx["a"] = cIdx
		case low == "b" || strings.Contains(low, "opsi b") || strings.Contains(low, "pilihan b"):
			colIdx["b"] = cIdx
		case low == "c" || strings.Contains(low, "opsi c") || strings.Contains(low, "pilihan c"):
			colIdx["c"] = cIdx
		case low == "d" || strings.Contains(low, "opsi d") || strings.Contains(low, "pilihan d"):
			colIdx["d"] = cIdx
		case strings.Contains(low, "kunci") || strings.Contains(low, "benar") || strings.Contains(low, "key") || strings.Contains(low, "jawab"):
			colIdx["key"] = cIdx
		case strings.Contains(low, "durasi") || strings.Contains(low, "detik") || strings.Contains(low, "time"):
			colIdx["sec"] = cIdx
		case strings.Contains(low, "poin") || strings.Contains(low, "skor") || strings.Contains(low, "point"):
			colIdx["pts"] = cIdx
		}
	}
	if colIdx["q"] >= 0 {
		startRow = 1
	} else {
		colIdx["q"], colIdx["a"], colIdx["b"], colIdx["c"], colIdx["d"], colIdx["key"], colIdx["sec"], colIdx["pts"] = 0, 1, 2, 3, 4, 5, 6, 7
	}

	readCell := func(r []string, key string) string {
		idx := colIdx[key]
		if idx < 0 || idx >= len(r) {
			return ""
		}
		return strings.TrimSpace(r[idx])
	}

	parsed := make([]models.QuizQuestion, 0, len(rows))
	for _, r := range rows[startRow:] {
		qText := sanitizeText(readCell(r, "q"), 300)
		if qText == "" {
			continue
		}
		key := strings.ToUpper(readCell(r, "key"))
		if key != "A" && key != "B" && key != "C" && key != "D" {
			key = "A"
		}
		sec := 20
		if sVal, err := strconv.Atoi(readCell(r, "sec")); err == nil && sVal > 0 {
			sec = sVal
		}
		pts := 500
		if pVal, err := strconv.Atoi(readCell(r, "pts")); err == nil && pVal > 0 {
			pts = pVal
		}
		parsed = append(parsed, models.QuizQuestion{
			QuestionText:  qText,
			OptionA:       sanitizeText(readCell(r, "a"), 200),
			OptionB:       sanitizeText(readCell(r, "b"), 200),
			OptionC:       sanitizeText(readCell(r, "c"), 200),
			OptionD:       sanitizeText(readCell(r, "d"), 200),
			CorrectOption: key,
			TimeLimitSec:  sec,
			PointsBase:    pts,
		})
	}
	if len(parsed) == 0 {
		return errJSON(c, fiber.StatusBadRequest, "tidak ada soal quiz yang valid di dalam file")
	}

	replaceMode := strings.ToLower(strings.TrimSpace(c.FormValue("mode"))) != "append"
	tx, err := h.DB.Begin()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memulai transaksi import quiz")
	}
	defer func() { _ = tx.Rollback() }()

	baseOrder := 0
	if replaceMode {
		_, _ = tx.Exec(`DELETE FROM quiz_answers`)
		_, _ = tx.Exec(`DELETE FROM quiz_questions`)
	} else {
		_ = tx.QueryRow(`SELECT COALESCE(MAX(sort_order), 0) FROM quiz_questions`).Scan(&baseOrder)
	}

	for i, q := range parsed {
		if _, err := tx.Exec(`
			INSERT INTO quiz_questions (sort_order, question_text, option_a, option_b, option_c, option_d, correct_option, time_limit_sec, points_base)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			baseOrder+i+1, q.QuestionText, q.OptionA, q.OptionB, q.OptionC, q.OptionD, q.CorrectOption, q.TimeLimitSec, q.PointsBase,
		); err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan soal quiz")
		}
	}
	if err := tx.Commit(); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyelesaikan import quiz")
	}
	if replaceMode {
		_ = h.saveQuizState(models.QuizLiveState{Status: "IDLE", ActiveQuestionID: 0})
	}
	h.Hub.Broadcast("quiz_updated", fiber.Map{"imported": len(parsed)})
	return okJSON(c, fmt.Sprintf("%d soal quiz berhasil diimpor", len(parsed)), fiber.Map{"inserted": len(parsed)})
}

func (h *Handler) AdminDownloadTemplateXLSX(c *fiber.Ctx) error {
	kind := strings.ToLower(strings.TrimSpace(c.Params("kind")))
	var rows [][]string
	var sheetName, fn string
	switch kind {
	case "rundown", "rundown.xlsx":
		sheetName = "Rundown"
		fn = "template_rundown_elokhub.xlsx"
		rows = [][]string{
			{"Hari", "Jam Mulai", "Jam Selesai", "Durasi (Menit)", "Judul Kegiatan", "Judul Publik", "PIC", "Dress Code"},
			{"Sabtu, 2 Januari 2027", "07.30", "08.00", "30", "Presensi GajiHub dan pembagian ATK", "Presensi GajiHub & Pembagian ATK", "Adinda", "Kemeja Elok Corp"},
			{"Sabtu, 2 Januari 2027", "08.05", "08.25", "20", "Pembukaan, Indonesia Raya, Jingle & PVMV", "Pembukaan Formal", "Tri / Dea / Dicka", "Kemeja Elok Corp"},
			{"Sabtu, 2 Januari 2027", "11.50", "12.10", "20", "Peluncuran Elok Expansion", "Peluncuran Elok Expansion", "Melisa / Zidhan", "Kemeja Elok Corp"},
		}
	case "quiz", "quiz.xlsx":
		sheetName = "BankSoalQuiz"
		fn = "template_quiz_elokhub.xlsx"
		rows = [][]string{
			{"Pertanyaan", "Opsi A", "Opsi B", "Opsi C", "Opsi D", "Kunci", "Durasi (Detik)", "Poin"},
			{"Apa tema besar Annual Meeting Elok 2027?", "Scale Up", "XPANSION", "Transformation", "Velocity", "B", "20", "500"},
			{"Sebutkan nilai budaya kerja Elok!", "BRIGHT", "SMART", "FAST", "PRIME", "A", "20", "500"},
		}
	case "participants", "participants.xlsx", "peserta", "peserta.xlsx":
		sheetName = "PesertaKamar"
		fn = "template_peserta_elokhub.xlsx"
		rows = [][]string{
			{"Nama Lengkap", "Kategori", "Kedatangan", "Divisi", "Jabatan/Peran", "Meja", "Urut Kamar", "No Kamar Fisik", "Tipe Bed", "Jumlah Anak", "Catatan"},
			{"Ariyanto", "TIM_ELOK", "PAGI", "FHC", "Koordinator Acara", "Meja Panitia / LO", "10", "305", "Twin + Extra Bed", "0", "Koordinator acara & ASTON"},
			{"Yoga", "PENDAMPING", "PAGI", "Pendamping / Keluarga", "Pendamping M&S", "Meja M&S - 01", "13", "308", "Single Bed", "0", "Suami Kak Rohima"},
		}
	case "checklist", "checklist.xlsx":
		sheetName = "ChecklistAcara"
		fn = "template_checklist_acara_elokhub.xlsx"
		rows = [][]string{
			{"Kategori", "Item Checklist", "PIC", "Target Tanggal", "Catatan"},
			{"Koordinasi ASTON", "Konfirmasi denah meja divisi & sound system", "Ariyanto", "19 Des 2026", "Pastikan mic wireless 3 unit"},
			{"Perlengkapan Acara", "Siapkan 36 set ATK & Starter Pack", "Adinda", "31 Des 2026", "Taruh sesuai meja divisi"},
		}
	default:
		return errJSON(c, fiber.StatusNotFound, "template tidak ditemukan")
	}

	b, err := spreadsheet.BuildSimpleXLSX(sheetName, rows)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membuat file template Excel")
	}
	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", fn))
	return c.Send(b)
}

func (h *Handler) AdminQuizControl(c *fiber.Ctx) error {
	var body struct {
		Action     string `json:"action"` // open_question | reveal_answer | show_leaderboard | reset_quiz
		QuestionID int64  `json:"question_id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format kontrol quiz tidak valid")
	}

	st := h.getQuizState()
	nowMs := time.Now().UnixMilli()

	switch strings.ToLower(strings.TrimSpace(body.Action)) {
	case "open_question":
		var timeLimit int
		if err := h.DB.QueryRow(`SELECT time_limit_sec FROM quiz_questions WHERE id = ?`, body.QuestionID).Scan(&timeLimit); err != nil {
			return errJSON(c, fiber.StatusNotFound, "soal quiz tidak ditemukan")
		}
		if timeLimit <= 0 {
			timeLimit = 20
		}
		st.Status = "QUESTION_OPEN"
		st.ActiveQuestionID = body.QuestionID
		st.OpenedAtUnixMs = nowMs
		st.EndsAtUnixMs = nowMs + int64(timeLimit)*1000
	case "reveal_answer":
		if body.QuestionID > 0 {
			var qExists int64
			if err := h.DB.QueryRow(`SELECT id FROM quiz_questions WHERE id = ?`, body.QuestionID).Scan(&qExists); err != nil {
				return errJSON(c, fiber.StatusNotFound, "soal quiz tidak ditemukan")
			}
			st.ActiveQuestionID = qExists
		}
		st.Status = "ANSWER_REVEALED"
	case "show_leaderboard":
		st.Status = "LEADERBOARD"
	case "set_idle":
		st.Status = "IDLE"
	case "reset_quiz":
		_, _ = h.DB.Exec(`DELETE FROM quiz_answers`)
		st = models.QuizLiveState{Status: "IDLE", ActiveQuestionID: 0}
	default:
		return errJSON(c, fiber.StatusBadRequest, "aksi quiz tidak dikenali")
	}

	if err := h.saveQuizState(st); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan status quiz")
	}
	h.Hub.Broadcast("quiz_updated", st)
	return okJSON(c, "Status Quiz diperbarui", st)
}

func (h *Handler) AdminUploadPhoto(c *fiber.Ctx) error {
	fh, err := c.FormFile("photo")
	if err != nil {
		return errJSON(c, fiber.StatusBadRequest, "file foto tidak ditemukan")
	}
	if fh.Size > 10*1024*1024 {
		return errJSON(c, fiber.StatusRequestEntityTooLarge, "ukuran foto melebihi batas 10 MB")
	}

	src, err := fh.Open()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membuka file foto")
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
		return errJSON(c, fiber.StatusBadRequest, "format foto hanya mendukung JPG, PNG, atau WebP")
	}
	_, _ = src.Seek(0, io.SeekStart)

	newName := uuid.NewString() + ext
	dstPath := filepath.Join(h.Cfg.UploadDir, newName)
	dst, err := os.Create(dstPath)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan file foto")
	}
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		_ = os.Remove(dstPath)
		return errJSON(c, fiber.StatusInternalServerError, "gagal menulis foto")
	}
	_ = dst.Close()

	caption := sanitizeText(c.FormValue("caption"), 120)
	category := sanitizeText(c.FormValue("category"), 40)
	if category == "" {
		category = "Dokumentasi Panitia"
	}
	uploader := sanitizeText(c.FormValue("uploader_name"), 40)
	if uploader == "" {
		uploader = "Panitia"
	}

	res, err := h.DB.Exec(`
		INSERT INTO photos (file_name, source_type, uploader_name, uploader_division, caption, category, is_featured, is_approved, created_at)
		VALUES (?, 'OFFICIAL_FG', ?, 'Panitia', ?, ?, 1, 1, ?)`,
		newName, uploader, caption, category, nowWIBString(),
	)
	if err != nil {
		_ = os.Remove(dstPath)
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan data foto")
	}
	id, _ := res.LastInsertId()
	h.Hub.Broadcast("photo_added", fiber.Map{"id": id, "url": "/uploads/photos/" + newName})
	return okJSON(c, "Foto dokumentasi diunggah", fiber.Map{"id": id, "url": "/uploads/photos/" + newName})
}

func (h *Handler) AdminUpdatePhotoVisibility(c *fiber.Ctx) error {
	id := c.Params("id")
	var body struct {
		IsApproved *bool `json:"is_approved"`
		IsFeatured *bool `json:"is_featured"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format tidak valid")
	}
	if body.IsApproved != nil {
		val := 0
		if *body.IsApproved {
			val = 1
		}
		_, _ = h.DB.Exec(`UPDATE photos SET is_approved = ? WHERE id = ? AND deleted_at = ''`, val, id)
	}
	if body.IsFeatured != nil {
		val := 0
		if *body.IsFeatured {
			val = 1
		}
		_, _ = h.DB.Exec(`UPDATE photos SET is_featured = ? WHERE id = ? AND deleted_at = ''`, val, id)
	}
	h.Hub.Broadcast("photo_moderated", fiber.Map{"id": id})
	return okJSON(c, "Visibilitas foto diperbarui", nil)
}

// AdminDeletePhoto moves a photo to "Sampah". The file is kept so it can be
// restored; only AdminPurgePhoto removes it for good.
func (h *Handler) AdminDeletePhoto(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "ID foto tidak valid")
	}
	res, err := h.DB.Exec(`UPDATE photos SET deleted_at = ?, deleted_by = 'Panitia' WHERE id = ? AND deleted_at = ''`, nowWIBString(), id)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus foto")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errJSON(c, fiber.StatusNotFound, "foto tidak ditemukan atau sudah di Sampah")
	}
	h.Hub.Broadcast("photo_moderated", fiber.Map{"id": id, "deleted": true})
	return okJSON(c, "Foto dipindahkan ke Sampah", nil)
}

// AdminListTrashedPhotos lists photos in "Sampah", most recently deleted first.
func (h *Handler) AdminListTrashedPhotos(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`
		SELECT id, file_name, source_type, participant_id, uploader_name, uploader_division, caption, category,
		       is_featured, is_approved, created_at, deleted_at, deleted_by
		FROM photos
		WHERE deleted_at != ''
		ORDER BY deleted_at DESC, id DESC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat Sampah foto")
	}
	defer rows.Close()

	photos := make([]models.Photo, 0)
	for rows.Next() {
		var ph models.Photo
		var pid sql.NullInt64
		var isFeat, isApp int
		if err := rows.Scan(&ph.ID, &ph.FileName, &ph.SourceType, &pid, &ph.UploaderName, &ph.UploaderDivision,
			&ph.Caption, &ph.Category, &isFeat, &isApp, &ph.CreatedAt, &ph.DeletedAt, &ph.DeletedBy); err != nil {
			continue
		}
		if pid.Valid {
			v := pid.Int64
			ph.ParticipantID = &v
		}
		ph.URL = "/uploads/photos/" + ph.FileName
		ph.IsFeatured = isFeat == 1
		ph.IsApproved = isApp == 1
		photos = append(photos, ph)
	}
	return okJSON(c, "OK", photos)
}

// AdminRestorePhoto takes a photo out of "Sampah" back into the gallery.
func (h *Handler) AdminRestorePhoto(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "ID foto tidak valid")
	}
	res, err := h.DB.Exec(`UPDATE photos SET deleted_at = '', deleted_by = '' WHERE id = ? AND deleted_at != ''`, id)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memulihkan foto")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errJSON(c, fiber.StatusNotFound, "foto tidak ada di Sampah")
	}
	h.Hub.Broadcast("photo_moderated", fiber.Map{"id": id, "restored": true})
	return okJSON(c, "Foto dipulihkan", nil)
}

// AdminPurgePhoto deletes a photo permanently, file included. It only works on
// photos already in "Sampah", so nothing is lost by a single click.
func (h *Handler) AdminPurgePhoto(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "ID foto tidak valid")
	}
	var fn string
	if err := h.DB.QueryRow(`SELECT file_name FROM photos WHERE id = ? AND deleted_at != ''`, id).Scan(&fn); err != nil {
		return errJSON(c, fiber.StatusNotFound, "foto tidak ada di Sampah. Pindahkan ke Sampah dulu sebelum hapus permanen.")
	}
	if _, err := h.DB.Exec(`DELETE FROM photo_reactions WHERE photo_id = ?`, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus foto")
	}
	if _, err := h.DB.Exec(`DELETE FROM photos WHERE id = ?`, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus foto")
	}
	if fn != "" {
		_ = os.Remove(filepath.Join(h.Cfg.UploadDir, filepath.Base(fn)))
	}
	return okJSON(c, "Foto dihapus permanen", nil)
}

// --- F8: Materials, PPT, Documents & Video Importer (Admin) ---

func (h *Handler) AdminListMaterials(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`
		SELECT id, title, category, description, item_type, file_name, original_name, mime_type, file_size, external_url, is_public, uploaded_by, created_at
		FROM materials ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat daftar materi")
	}
	defer rows.Close()

	list := make([]models.MaterialItem, 0)
	for rows.Next() {
		var m models.MaterialItem
		var isPub int
		if err := rows.Scan(&m.ID, &m.Title, &m.Category, &m.Description, &m.ItemType, &m.FileName,
			&m.OriginalName, &m.MimeType, &m.FileSize, &m.ExternalURL, &isPub, &m.UploadedBy, &m.CreatedAt); err == nil {
			m.IsPublic = isPub == 1
			if m.ItemType == "LINK" {
				m.DownloadURL = m.ExternalURL
			} else {
				m.DownloadURL = "/uploads/materials/" + m.FileName
			}
			list = append(list, m)
		}
	}
	return okJSON(c, "OK", list)
}

func (h *Handler) AdminCreateMaterial(c *fiber.Ctx) error {
	title := sanitizeText(c.FormValue("title"), 120)
	category := sanitizeText(c.FormValue("category"), 60)
	if category == "" {
		category = "Materi Paparan"
	}
	description := sanitizeText(c.FormValue("description"), 240)
	uploadedBy := sanitizeText(c.FormValue("uploaded_by"), 60)
	if uploadedBy == "" {
		uploadedBy = "Panitia"
	}
	isPublic := 1
	if strings.ToLower(strings.TrimSpace(c.FormValue("is_public"))) == "false" {
		isPublic = 0
	}

	externalURL := strings.TrimSpace(c.FormValue("external_url"))
	fh, fileErr := c.FormFile("file")

	if fileErr == nil && fh != nil {
		origName := filepath.Base(fh.Filename)
		if title == "" {
			title = origName
		}
		ext := strings.ToLower(filepath.Ext(origName))
		// Block dangerous executable/script/active-web extensions (including SVG/XML XSS vectors)
		blockedExt := map[string]bool{
			".exe": true, ".bat": true, ".cmd": true, ".ps1": true, ".sh": true,
			".vbs": true, ".msi": true, ".dll": true, ".html": true, ".htm": true,
			".js": true, ".mjs": true, ".cjs": true, ".svg": true, ".svgz": true,
			".xhtml": true, ".xml": true, ".shtml": true, ".phtml": true, ".php": true,
		}
		if blockedExt[ext] {
			return errJSON(c, fiber.StatusBadRequest, "ekstensi file tersebut diblokir demi keamanan")
		}

		src, err := fh.Open()
		if err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal membuka file")
		}
		defer src.Close()

		sniff := make([]byte, 512)
		n, _ := io.ReadFull(src, sniff)
		detectedMime := http.DetectContentType(sniff[:n])
		lowerSniff := strings.ToLower(string(sniff[:n]))
		if strings.HasPrefix(detectedMime, "text/html") ||
			strings.HasPrefix(detectedMime, "image/svg+xml") ||
			strings.HasPrefix(detectedMime, "application/xhtml+xml") ||
			strings.HasPrefix(detectedMime, "text/xml") ||
			strings.HasPrefix(detectedMime, "application/xml") ||
			strings.Contains(lowerSniff, "<svg") ||
			strings.Contains(lowerSniff, "<script") ||
			strings.Contains(lowerSniff, "<!doctype html") ||
			strings.Contains(lowerSniff, "<html") {
			return errJSON(c, fiber.StatusBadRequest, "konten file bertipe HTML/SVG/XML diblokir demi keamanan")
		}
		_, _ = src.Seek(0, io.SeekStart)

		_ = os.MkdirAll(h.Cfg.MaterialsDir, 0755)
		newName := uuid.NewString() + ext
		dstPath := filepath.Join(h.Cfg.MaterialsDir, newName)
		dst, err := os.Create(dstPath)
		if err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan file materi")
		}
		written, err := io.Copy(dst, src)
		_ = dst.Close()
		if err != nil {
			_ = os.Remove(dstPath)
			return errJSON(c, fiber.StatusInternalServerError, "gagal menulis file materi")
		}

		res, err := h.DB.Exec(`
			INSERT INTO materials (title, category, description, item_type, file_name, original_name, mime_type, file_size, external_url, is_public, uploaded_by, created_at)
			VALUES (?, ?, ?, 'FILE', ?, ?, ?, ?, '', ?, ?, ?)`,
			title, category, description, newName, origName, detectedMime, written, isPublic, uploadedBy, nowWIBString(),
		)
		if err != nil {
			_ = os.Remove(dstPath)
			return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan metadata materi")
		}
		id, _ := res.LastInsertId()
		h.Hub.Broadcast("settings_updated", fiber.Map{"material_added": id})
		return okJSON(c, "Materi berhasil diunggah", fiber.Map{
			"id":           id,
			"title":        title,
			"download_url": "/uploads/materials/" + newName,
		})
	}

	if externalURL != "" {
		if !strings.HasPrefix(externalURL, "http://") && !strings.HasPrefix(externalURL, "https://") {
			return errJSON(c, fiber.StatusBadRequest, "tautan eksternal harus diawali http:// atau https://")
		}
		if title == "" {
			title = "Tautan Materi Acara"
		}
		res, err := h.DB.Exec(`
			INSERT INTO materials (title, category, description, item_type, external_url, is_public, uploaded_by, created_at)
			VALUES (?, ?, ?, 'LINK', ?, ?, ?, ?)`,
			title, category, description, externalURL, isPublic, uploadedBy, nowWIBString(),
		)
		if err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan tautan materi")
		}
		id, _ := res.LastInsertId()
		h.Hub.Broadcast("settings_updated", fiber.Map{"material_added": id})
		return okJSON(c, "Tautan materi berhasil ditambahkan", fiber.Map{"id": id, "title": title})
	}

	return errJSON(c, fiber.StatusBadRequest, "pilih file untuk diunggah atau masukkan tautan eksternal")
}

func (h *Handler) AdminDeleteMaterial(c *fiber.Ctx) error {
	id := c.Params("id")
	var fn string
	_ = h.DB.QueryRow(`SELECT file_name FROM materials WHERE id = ?`, id).Scan(&fn)
	if _, err := h.DB.Exec(`DELETE FROM materials WHERE id = ?`, id); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus materi")
	}
	if fn != "" {
		_ = os.Remove(filepath.Join(h.Cfg.MaterialsDir, fn))
	}
	h.Hub.Broadcast("settings_updated", fiber.Map{"material_deleted": id})
	return okJSON(c, "Materi dihapus", nil)
}

func sanitizeDownloadFilename(origName, fallback string) string {
	base := filepath.Base(strings.TrimSpace(origName))
	if base == "" || base == "." || base == ".." {
		base = fallback
	}
	repl := strings.NewReplacer("\r", "", "\n", "", `"`, "", "/", "-", `\`, "-")
	cleaned := strings.TrimSpace(repl.Replace(base))
	if cleaned == "" {
		return fallback
	}
	return cleaned
}

func (h *Handler) ServeMaterialFile(c *fiber.Ctx) error {
	rawParam := strings.TrimSpace(c.Params("filename"))
	fileName := filepath.Base(rawParam)
	if fileName == "" || fileName == "." || fileName == ".." || fileName != rawParam || strings.ContainsAny(fileName, `/\`) {
		return errJSON(c, fiber.StatusBadRequest, "nama berkas tidak valid")
	}

	var isPub int
	var origName string
	err := h.DB.QueryRow(`SELECT is_public, original_name FROM materials WHERE item_type = 'FILE' AND file_name = ? LIMIT 1`, fileName).
		Scan(&isPub, &origName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errJSON(c, fiber.StatusNotFound, "materi tidak ditemukan")
		}
		return errJSON(c, fiber.StatusInternalServerError, "gagal memeriksa akses materi")
	}

	if isPub != 1 {
		token := middleware.ExtractAdminToken(c)
		if !middleware.ValidateAdminJWT(token, h.Cfg.JWTSecret) {
			return errJSON(c, fiber.StatusUnauthorized, "materi ini khusus panitia")
		}
		c.Set("Cache-Control", "private, no-store")
	} else {
		c.Set("Cache-Control", "public, max-age=3600")
	}

	fullPath := filepath.Join(h.Cfg.MaterialsDir, fileName)
	f, openErr := os.Open(fullPath)
	if openErr != nil {
		return errJSON(c, fiber.StatusNotFound, "berkas materi tidak ditemukan di penyimpanan")
	}
	stat, statErr := f.Stat()
	if statErr != nil || stat.IsDir() {
		_ = f.Close()
		return errJSON(c, fiber.StatusNotFound, "berkas materi tidak ditemukan di penyimpanan")
	}

	safeName := sanitizeDownloadFilename(origName, fileName)
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Content-Security-Policy", "sandbox")
	c.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, safeName))
	if ctype := mime.TypeByExtension(filepath.Ext(fileName)); ctype != "" {
		c.Set("Content-Type", ctype)
	}
	return c.SendStream(f, int(stat.Size()))
}

// rundownHeaderKey maps a rundown spreadsheet header to its column key.
// Indonesian keywords match as substrings ("Jam Mulai", "Durasi (Menit)"),
// while short English keywords must be whole words so that e.g. "Agenda"
// is not mistaken for "end" or "Topic" for "pic".
func rundownHeaderKey(header string) string {
	low := strings.ToLower(strings.TrimSpace(header))
	words := map[string]bool{}
	for _, w := range strings.FieldsFunc(low, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		words[w] = true
	}
	has := func(substrs ...string) bool {
		for _, sub := range substrs {
			if strings.Contains(low, sub) {
				return true
			}
		}
		return false
	}
	word := func(ws ...string) bool {
		for _, w := range ws {
			if words[w] {
				return true
			}
		}
		return false
	}
	switch {
	case has("hari", "tanggal") || word("day", "date"):
		return "day"
	case has("blok") || (has("sesi") && has("grup")) || word("block"):
		return "block"
	case has("mulai") || word("start") || low == "jam" || low == "waktu":
		return "start"
	case has("selesai", "berakhir") || word("end", "finish"):
		return "end"
	case has("durasi", "menit") || word("duration", "minutes", "mins"):
		return "dur"
	case has("publik") || word("public"):
		return "public"
	case has("judul", "kegiatan", "agenda") || word("title"):
		return "title"
	case has("pemateri") || word("pic", "speaker"):
		return "pic"
	case has("dress"):
		return "dress"
	}
	return ""
}
