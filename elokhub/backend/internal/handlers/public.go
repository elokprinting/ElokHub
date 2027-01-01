package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"elokhub/backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func (h *Handler) GetEventInfo(c *fiber.Ctx) error {
	settings, err := h.getSettingsMap()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat pengaturan acara")
	}

	displayVenue := settings["venue_masked_name"]
	if displayVenue == "" {
		displayVenue = "Hotel Bintang 4 Jambi"
	}
	if settings["reveal_venue_name"] == "true" && settings["venue_name"] != "" {
		displayVenue = settings["venue_name"]
	}

	rows, err := h.DB.Query(`
		SELECT id, day_label, block_name, start_time, end_time, duration_mins, title, public_title, pic_label, dress_code, is_public, sort_order, is_active
		FROM rundown_items
		WHERE is_public = 1
		ORDER BY sort_order ASC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat rundown acara")
	}
	defer rows.Close()

	rundown := make([]models.RundownItem, 0)
	for rows.Next() {
		var it models.RundownItem
		var isPub, isAct int
		if err := rows.Scan(&it.ID, &it.DayLabel, &it.BlockName, &it.StartTime, &it.EndTime, &it.DurationMins,
			&it.Title, &it.PublicTitle, &it.PICLabel, &it.DressCode, &isPub, &it.SortOrder, &isAct); err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal membaca baris rundown")
		}
		if strings.TrimSpace(it.PublicTitle) != "" {
			it.Title = it.PublicTitle
		}
		it.IsPublic = isPub == 1
		it.IsActive = isAct == 1
		rundown = append(rundown, it)
	}

	var contacts []models.LOContact
	_ = json.Unmarshal([]byte(settings["contacts_json"]), &contacts)

	realtimeMode := "sse"
	if h.Cfg != nil && h.Cfg.SharedHostingMode {
		realtimeMode = "polling"
	}

	return okJSON(c, "OK", fiber.Map{
		"realtime_mode":                  realtimeMode,
		"event_title":                    settings["event_title"],
		"venue_name":                     displayVenue,
		"reveal_venue_name":              settings["reveal_venue_name"] == "true",
		"event_dates":                    settings["event_dates"],
		"default_hall_name":              settings["default_hall_name"],
		"default_hall_floor":             settings["default_hall_floor"],
		"prayer_location":                settings["prayer_location"],
		"dining_location":                settings["dining_location"],
		"luggage_location":               settings["luggage_location"],
		"checkout_info":                  settings["checkout_info"],
		"dresscode_day":                  settings["dresscode_day"],
		"dresscode_night":                settings["dresscode_night"],
		"dresscode_sunday":               settings["dresscode_sunday"],
		"dresscode_default_outfit":       settings["dresscode_default_outfit"],
		"yel_yel_lyrics":                 settings["yel_yel_lyrics"],
		"checkin_enabled":                settings["checkin_enabled"] != "false",
		"active_checkin_session":         settings["active_checkin_session"],
		"room_reveal_enabled":            settings["room_reveal_enabled"] == "true",
		"allow_participant_photo_upload": settings["allow_participant_photo_upload"] == "true",
		"allow_audience_wall_spotlight":  settings["allow_audience_wall_spotlight"] != "false",
		"wall_source_mode":               settings["wall_source_mode"],
		"wall_animation_style":           settings["wall_animation_style"],
		"wall_interval_sec":              settings["wall_interval_sec"],
		"wall_grid_limit":                settings["wall_grid_limit"],
		"live_announcement":              settings["live_announcement"],
		"gdrive_documentation_url":       settings["gdrive_documentation_url"],
		"contacts":                       contacts,
		"rundown":                        rundown,
		"timer":                          h.getTimerState(),
		"stage":                          h.getStageState(),
		"stage_screens":                  h.getStageScreens(),
		"hub_theme":                      h.getHubTheme(),
	})
}

func (h *Handler) GetStageState(c *fiber.Ctx) error {
	var totalP, timElokP, morningP, nightP int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM participants`).Scan(&totalP)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM participants WHERE UPPER(participant_type) != 'PENDAMPING'`).Scan(&timElokP)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM attendances WHERE session_code = 'MORNING'`).Scan(&morningP)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM attendances WHERE session_code = 'NIGHT'`).Scan(&nightP)

	screenID := normalizeScreenID(c.QueryInt("screen", 1))
	screens := h.getStageScreens()
	st := screens[fmt.Sprintf("%d", screenID)]
	pptDeck, pptSlide := h.getActivePPTSlidePayload(st.PPTDeckID, st.PPTSlideNumber)

	return okJSON(c, "OK", fiber.Map{
		"screen_id":        screenID,
		"stage":            st,
		"screens":          screens,
		"timer":            h.getTimerState(),
		"total_pax":        totalP,
		"tim_elok_count":   timElokP,
		"morning_count":    morningP,
		"night_count":      nightP,
		"active_ppt_deck":  pptDeck,
		"active_ppt_slide": pptSlide,
	})
}

// GetSyncSnapshot provides an ultra-lightweight (~400B, <2ms) polling payload
// for Shared Hosting Mode so 40+ clients never exhaust cPanel Entry Processes.
func (h *Handler) GetSyncSnapshot(c *fiber.Ctx) error {
	realtimeMode := "sse"
	if h.Cfg != nil && h.Cfg.SharedHostingMode {
		realtimeMode = "polling"
	}

	var photoCount, attendanceCount, quizAnswersCount int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM photos WHERE is_approved = 1 AND deleted_at = ''`).Scan(&photoCount)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM attendances`).Scan(&attendanceCount)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM quiz_answers`).Scan(&quizAnswersCount)

	var announcement, checkinEnabled, activeSess, roomReveal, hubThemeRaw string
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'live_announcement'`).Scan(&announcement)
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'checkin_enabled'`).Scan(&checkinEnabled)
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'active_checkin_session'`).Scan(&activeSess)
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'room_reveal_enabled'`).Scan(&roomReveal)
	_ = h.DB.QueryRow(`SELECT value FROM event_settings WHERE key = 'hub_theme_json'`).Scan(&hubThemeRaw)

	screens := h.getStageScreens()
	return okJSON(c, "OK", fiber.Map{
		"realtime_mode":          realtimeMode,
		"stage":                  screens["1"],
		"stage_screens":          screens,
		"timer":                  h.getTimerState(),
		"quiz":                   h.getQuizState(),
		"quiz_answers_count":     quizAnswersCount,
		"photo_count":            photoCount,
		"attendance_count":       attendanceCount,
		"live_announcement":      announcement,
		"checkin_enabled":        checkinEnabled != "false",
		"active_checkin_session": activeSess,
		"room_reveal_enabled":    roomReveal == "true",
		"hub_theme_json":         hubThemeRaw,
		"latest_push_alert":      h.getRecentPushAlert(),
	})
}

func (h *Handler) GetPublicMaterials(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`
		SELECT id, title, category, description, item_type, file_name, original_name, mime_type, file_size, external_url, is_public, uploaded_by, created_at
		FROM materials
		WHERE is_public = 1
		ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat daftar materi")
	}
	defer rows.Close()

	list := make([]models.MaterialItem, 0)
	for rows.Next() {
		var m models.MaterialItem
		var isPub int
		if err := rows.Scan(&m.ID, &m.Title, &m.Category, &m.Description, &m.ItemType, &m.FileName,
			&m.OriginalName, &m.MimeType, &m.FileSize, &m.ExternalURL, &isPub, &m.UploadedBy, &m.CreatedAt); err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal membaca materi")
		}
		m.IsPublic = isPub == 1
		if m.ItemType == "LINK" {
			m.DownloadURL = m.ExternalURL
		} else {
			m.DownloadURL = "/uploads/materials/" + m.FileName
		}
		list = append(list, m)
	}
	return okJSON(c, "OK", list)
}

func (h *Handler) LookupParticipants(c *fiber.Ctx) error {
	q := strings.TrimSpace(c.Query("q"))
	rows, err := h.DB.Query(`
		SELECT p.id, p.full_name, p.participant_type, p.arrival_slot, p.division, p.role_title, p.device_bound_at != '' AS bound,
			EXISTS(SELECT 1 FROM attendances a WHERE a.participant_id = p.id AND a.session_code = 'MORNING') AS m_in,
			EXISTS(SELECT 1 FROM attendances a WHERE a.participant_id = p.id AND a.session_code = 'NIGHT') AS n_in
		FROM participants p
		WHERE UPPER(p.participant_type) != 'PENDAMPING'
		  AND (? = '' OR LOWER(p.full_name) LIKE '%' || LOWER(?) || '%' OR LOWER(p.division) LIKE '%' || LOWER(?) || '%')
		ORDER BY p.full_name ASC`, q, q, q)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal mencari peserta")
	}
	defer rows.Close()

	items := make([]models.ParticipantLookupItem, 0)
	for rows.Next() {
		var it models.ParticipantLookupItem
		var bound, mIn, nIn int
		if err := rows.Scan(&it.ID, &it.FullName, &it.ParticipantType, &it.ArrivalSlot, &it.Division, &it.RoleTitle, &bound, &mIn, &nIn); err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal membaca data peserta")
		}
		it.DeviceBound = bound == 1
		it.MorningCheckedIn = mIn == 1
		it.NightCheckedIn = nIn == 1
		items = append(items, it)
	}
	return okJSON(c, "OK", items)
}

func (h *Handler) SelfCheckIn(c *fiber.Ctx) error {
	var body struct {
		ParticipantID int64  `json:"participant_id"`
		QRToken       string `json:"qr_token"`
		CheckinCode   string `json:"checkin_code"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format permintaan tidak valid")
	}

	settings, err := h.getSettingsMap()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membaca sesi aktif")
	}
	if settings["checkin_enabled"] == "false" {
		return errJSON(c, fiber.StatusForbidden, "presensi QR sedang ditutup oleh panitia")
	}

	// Attendance must come from scanning the dynamic QR at the venue.
	if ok, _ := h.validateCheckinCode(body.CheckinCode); !ok {
		return errJSON(c, fiber.StatusForbidden, "QR absen sudah kedaluwarsa atau tidak valid. Silakan scan ulang QR Absen di lokasi acara.")
	}

	// The session always follows the committee's active session setting; a
	// session sent by the browser is ignored.
	sess := settings["active_checkin_session"]
	if sess != "MORNING" && sess != "NIGHT" {
		sess = "MORNING"
	}

	token := strings.TrimSpace(body.QRToken)
	var pID int64
	var qrToken, pType, boundAt string
	if token != "" {
		err = h.DB.QueryRow(`SELECT id, qr_token, participant_type, device_bound_at FROM participants WHERE qr_token = ?`, token).Scan(&pID, &qrToken, &pType, &boundAt)
	} else if body.ParticipantID > 0 {
		err = h.DB.QueryRow(`SELECT id, qr_token, participant_type, device_bound_at FROM participants WHERE id = ?`, body.ParticipantID).Scan(&pID, &qrToken, &pType, &boundAt)
	} else {
		return errJSON(c, fiber.StatusBadRequest, "pilih nama peserta terlebih dahulu")
	}
	if err != nil {
		if token != "" {
			return errJSON(c, fiber.StatusNotFound, "sesi HP ini sudah tidak berlaku. Hubungi LO untuk pindah perangkat.")
		}
		return errJSON(c, fiber.StatusNotFound, "peserta tidak ditemukan")
	}
	if strings.EqualFold(pType, "PENDAMPING") {
		return errJSON(c, fiber.StatusForbidden, "Peserta berstatus Pendamping/Keluarga tidak perlu melakukan absensi.")
	}

	// Name lock: claiming a name from the list binds it to this device for good.
	// The conditional UPDATE makes two phones racing for one name safe.
	if token == "" {
		res, err := h.DB.Exec(`UPDATE participants SET device_bound_at = ? WHERE id = ? AND device_bound_at = ''`, nowWIBString(), pID)
		if err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal mencatat presensi")
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return errJSON(c, fiber.StatusConflict, "Nama ini sudah terdaftar di HP lain. Jika ini nama Anda, hubungi LO untuk pindah perangkat.")
		}
	} else if boundAt == "" {
		_, _ = h.DB.Exec(`UPDATE participants SET device_bound_at = ? WHERE id = ? AND device_bound_at = ''`, nowWIBString(), pID)
	}

	method := "SELF_QR"
	if token != "" {
		method = "UNIQUE_QR"
	}

	res, err := h.DB.Exec(`
		INSERT OR IGNORE INTO attendances (participant_id, session_code, checked_in_at, method, checked_by)
		VALUES (?, ?, ?, ?, 'Self Check-In')`,
		pID, sess, nowWIBString(), method,
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal mencatat presensi")
	}
	newlyRecorded := false
	if n, _ := res.RowsAffected(); n > 0 {
		newlyRecorded = true
		h.Hub.Broadcast("attendance_updated", fiber.Map{
			"participant_id": pID,
			"session_code":   sess,
		})
	}

	payload, err := h.buildPassPayload(qrToken, settings)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat kartu akses")
	}
	payload["checked_in_session"] = sess
	msg := "Presensi berhasil tercatat"
	if !newlyRecorded {
		msg = "Anda sudah tercatat hadir di sesi ini"
	}
	return okJSON(c, msg, payload)
}

func (h *Handler) GetParticipantPass(c *fiber.Ctx) error {
	token := strings.TrimSpace(c.Params("qr_token"))
	if token == "" {
		return errJSON(c, fiber.StatusBadRequest, "token peserta wajib diisi")
	}
	settings, err := h.getSettingsMap()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat pengaturan")
	}
	payload, err := h.buildPassPayload(token, settings)
	if err != nil {
		if err == sql.ErrNoRows {
			return errJSON(c, fiber.StatusNotFound, "kartu akses tidak ditemukan")
		}
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat kartu akses")
	}
	// Opening a personal pass link (/p/<token>) hands the token to a device, so
	// the name is locked in the public name list from then on.
	_, _ = h.DB.Exec(`UPDATE participants SET device_bound_at = ? WHERE qr_token = ? AND device_bound_at = ''`, nowWIBString(), token)
	return okJSON(c, "OK", payload)
}

func (h *Handler) buildPassPayload(qrToken string, settings map[string]string) (fiber.Map, error) {
	var p models.Participant
	var isStay int
	err := h.DB.QueryRow(`
		SELECT id, qr_token, full_name, COALESCE(gender, 'L'), participant_type, arrival_slot, division, role_title, committee_notes,
		       table_label, hall_name, hall_floor, room_number, room_floor, room_notes, children_count, is_staying
		FROM participants
		WHERE qr_token = ?`, qrToken).Scan(
		&p.ID, &p.QRToken, &p.FullName, &p.Gender, &p.ParticipantType, &p.ArrivalSlot, &p.Division, &p.RoleTitle, &p.CommitteeNotes,
		&p.TableLabel, &p.HallName, &p.HallFloor, &p.RoomNumber, &p.RoomFloor, &p.RoomNotes, &p.ChildrenCount, &isStay,
	)
	if err != nil {
		return nil, err
	}
	p.IsStaying = isStay == 1
	if p.HallName == "" {
		p.HallName = settings["default_hall_name"]
	}
	if p.HallFloor == "" {
		p.HallFloor = settings["default_hall_floor"]
	}

	var morningAt, nightAt string
	_ = h.DB.QueryRow(`SELECT checked_in_at FROM attendances WHERE participant_id = ? AND session_code = 'MORNING'`, p.ID).Scan(&morningAt)
	_ = h.DB.QueryRow(`SELECT checked_in_at FROM attendances WHERE participant_id = ? AND session_code = 'NIGHT'`, p.ID).Scan(&nightAt)

	roomRevealed := settings["room_reveal_enabled"] == "true"

	passData := fiber.Map{
		"id":                       p.ID,
		"qr_token":                 p.QRToken,
		"full_name":                p.FullName,
		"gender":                   p.Gender,
		"participant_type":         p.ParticipantType,
		"arrival_slot":             p.ArrivalSlot,
		"division":                 p.Division,
		"role_title":               p.RoleTitle,
		"committee_notes":          p.CommitteeNotes,
		"table_label":              p.TableLabel,
		"hall_name":                p.HallName,
		"hall_floor":               p.HallFloor,
		"is_staying":               p.IsStaying,
		"show_gajihub_reminder":    p.ParticipantType == "TIM_ELOK",
		"morning_checked_in":       morningAt != "",
		"morning_checked_in_at":    morningAt,
		"night_checked_in":         nightAt != "",
		"night_checked_in_at":      nightAt,
		"room_revealed":            roomRevealed,
		"room_number":              nil,
		"physical_room_number":     nil,
		"bed_type":                 nil,
		"room_floor":               nil,
		"room_notes":               nil,
		"roommates":                []string{},
		"room_children_count":      0,
		"room_handover":            nil,
	}

	// Server-Side Room Reveal Lock (per security.md)
	if roomRevealed && p.RoomNumber != "" {
		var ho models.RoomHandover
		var pAt, rAt sql.NullString
		err := h.DB.QueryRow(`
			SELECT room_number, physical_room_number, bed_type, children_count, status, picked_up_by_name, picked_up_at, returned_by_name, returned_at, notes
			FROM room_handovers WHERE room_number = ?`, p.RoomNumber).Scan(
			&ho.RoomNumber, &ho.PhysicalRoomNumber, &ho.BedType, &ho.ChildrenCount,
			&ho.Status, &ho.PickedUpByName, &pAt, &ho.ReturnedByName, &rAt, &ho.Notes,
		)
		if pAt.Valid {
			ho.PickedUpAt = pAt.String
		}
		if rAt.Valid {
			ho.ReturnedAt = rAt.String
		}

		roommates := make([]string, 0)
		rmRows, rmErr := h.DB.Query(`SELECT full_name FROM participants WHERE room_number = ? AND id != ? ORDER BY full_name ASC`, p.RoomNumber, p.ID)
		if rmErr == nil {
			defer rmRows.Close()
			for rmRows.Next() {
				var rmName string
				if err := rmRows.Scan(&rmName); err == nil {
					roommates = append(roommates, rmName)
				}
			}
		}

		passData["room_number"] = p.RoomNumber
		passData["room_floor"] = p.RoomFloor
		passData["room_notes"] = p.RoomNotes
		passData["roommates"] = roommates
		if err == nil {
			passData["physical_room_number"] = ho.PhysicalRoomNumber
			passData["bed_type"] = ho.BedType
			passData["room_children_count"] = ho.ChildrenCount
			passData["room_handover"] = ho
		}
	}

	return passData, nil
}

func (h *Handler) GetPhotos(c *fiber.Ctx) error {
	category := strings.TrimSpace(c.Query("category"))
	qrToken := strings.TrimSpace(c.Query("qr_token"))
	var viewerID int64
	if qrToken != "" {
		_ = h.DB.QueryRow(`SELECT id FROM participants WHERE qr_token = ?`, qrToken).Scan(&viewerID)
	}

	rows, err := h.DB.Query(`
		SELECT id, file_name, source_type, participant_id, uploader_name, uploader_division, caption, category, is_featured, is_approved, created_at
		FROM photos
		WHERE is_approved = 1 AND deleted_at = '' AND (? = '' OR ? = 'Semua' OR category = ?)
		ORDER BY is_featured DESC, id DESC`, category, category, category)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat galeri foto")
	}
	defer rows.Close()

	photos := make([]models.Photo, 0)
	for rows.Next() {
		var ph models.Photo
		var pid sql.NullInt64
		var isFeat, isApp int
		if err := rows.Scan(&ph.ID, &ph.FileName, &ph.SourceType, &pid, &ph.UploaderName, &ph.UploaderDivision,
			&ph.Caption, &ph.Category, &isFeat, &isApp, &ph.CreatedAt); err != nil {
			_ = rows.Close()
			return errJSON(c, fiber.StatusInternalServerError, "gagal membaca data foto")
		}
		if pid.Valid {
			v := pid.Int64
			ph.ParticipantID = &v
		}
		ph.URL = "/uploads/photos/" + ph.FileName
		ph.IsFeatured = isFeat == 1
		ph.IsApproved = isApp == 1
		ph.Reactions = map[string]int{"FIRE": 0, "HEART": 0, "CLAP": 0, "SPARKLE": 0}
		photos = append(photos, ph)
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
		if viewerID > 0 {
			_ = h.DB.QueryRow(`SELECT emoji FROM photo_reactions WHERE photo_id = ? AND participant_id = ?`, photos[i].ID, viewerID).Scan(&photos[i].MyReaction)
		}
	}

	return okJSON(c, "OK", photos)
}

func (h *Handler) UploadInstanPhoto(c *fiber.Ctx) error {
	settings, err := h.getSettingsMap()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membaca pengaturan unggah")
	}
	if settings["allow_participant_photo_upload"] != "true" {
		return errJSON(c, fiber.StatusForbidden, "unggahan foto peserta sedang ditutup oleh panitia")
	}

	qrToken := strings.TrimSpace(c.FormValue("qr_token"))
	var pID int64
	var pName, pDiv string
	if err := h.DB.QueryRow(`SELECT id, full_name, division FROM participants WHERE qr_token = ?`, qrToken).Scan(&pID, &pName, &pDiv); err != nil {
		return errJSON(c, fiber.StatusUnauthorized, "silakan absen/pilih nama terlebih dahulu untuk mengirim foto Instan")
	}

	fh, err := c.FormFile("photo")
	if err != nil {
		return errJSON(c, fiber.StatusBadRequest, "file foto tidak ditemukan")
	}
	if fh.Size > 10*1024*1024 {
		return errJSON(c, fiber.StatusRequestEntityTooLarge, "ukuran foto melebihi batas 10 MB")
	}

	src, err := fh.Open()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membaca file foto")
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
		return errJSON(c, fiber.StatusBadRequest, "format foto tidak didukung (hanya JPG, PNG, atau WebP)")
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memproses file foto")
	}

	_ = os.MkdirAll(h.Cfg.UploadDir, 0755)
	newName := uuid.NewString() + ext
	dstPath := filepath.Join(h.Cfg.UploadDir, newName)
	dst, err := os.Create(dstPath)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan foto")
	}
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		_ = os.Remove(dstPath)
		return errJSON(c, fiber.StatusInternalServerError, "gagal menulis foto ke penyimpanan")
	}
	_ = dst.Close()

	caption := sanitizeText(c.FormValue("caption"), 80)
	category := sanitizeText(c.FormValue("category"), 40)
	if category == "" {
		category = "Instan Momen"
	}

	res, err := h.DB.Exec(`
		INSERT INTO photos (file_name, source_type, participant_id, uploader_name, uploader_division, caption, category, is_featured, is_approved, created_at)
		VALUES (?, 'INSTAN_CAMERA', ?, ?, ?, ?, ?, 0, 1, ?)`,
		newName, pID, pName, pDiv, caption, category, nowWIBString(),
	)
	if err != nil {
		_ = os.Remove(dstPath)
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan metadata foto")
	}
	photoID, _ := res.LastInsertId()

	photoPayload := models.Photo{
		ID:               photoID,
		FileName:         newName,
		URL:              "/uploads/photos/" + newName,
		SourceType:       "INSTAN_CAMERA",
		ParticipantID:    &pID,
		UploaderName:     pName,
		UploaderDivision: pDiv,
		Caption:          caption,
		Category:         category,
		IsApproved:       true,
		Reactions:        map[string]int{"FIRE": 0, "HEART": 0, "CLAP": 0, "SPARKLE": 0},
		CreatedAt:        nowWIBString(),
	}

	h.Hub.Broadcast("photo_added", photoPayload)
	return okJSON(c, "Foto Instan berhasil dibagikan", photoPayload)
}

func (h *Handler) ReactToPhoto(c *fiber.Ctx) error {
	photoID := c.Params("id")
	var body struct {
		QRToken string `json:"qr_token"`
		Emoji   string `json:"emoji"` // FIRE | HEART | CLAP | SPARKLE
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format tidak valid")
	}

	em := strings.ToUpper(strings.TrimSpace(body.Emoji))
	if em != "FIRE" && em != "HEART" && em != "CLAP" && em != "SPARKLE" {
		return errJSON(c, fiber.StatusBadRequest, "kode apresiasi tidak valid")
	}

	var pID int64
	if err := h.DB.QueryRow(`SELECT id FROM participants WHERE qr_token = ?`, strings.TrimSpace(body.QRToken)).Scan(&pID); err != nil {
		return errJSON(c, fiber.StatusUnauthorized, "sesi peserta tidak valid")
	}
	var visible int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM photos WHERE id = ? AND is_approved = 1 AND deleted_at = ''`, photoID).Scan(&visible)
	if visible == 0 {
		return errJSON(c, fiber.StatusNotFound, "foto tidak ditemukan atau sudah dihapus")
	}

	_, err := h.DB.Exec(`
		INSERT INTO photo_reactions (photo_id, participant_id, emoji, created_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(photo_id, participant_id) DO UPDATE SET emoji = excluded.emoji, created_at = excluded.created_at`,
		photoID, pID, em, nowWIBString(),
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan apresiasi")
	}

	counts := map[string]int{"FIRE": 0, "HEART": 0, "CLAP": 0, "SPARKLE": 0}
	rows, err := h.DB.Query(`SELECT emoji, COUNT(*) FROM photo_reactions WHERE photo_id = ? GROUP BY emoji`, photoID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var k string
			var v int
			if err := rows.Scan(&k, &v); err == nil {
				counts[k] = v
			}
		}
	}

	return okJSON(c, "Apresiasi tercatat", fiber.Map{
		"photo_id":    photoID,
		"my_reaction": em,
		"reactions":   counts,
	})
}

// TrashOwnPhoto lets a participant delete a photo they uploaded with the Instan
// camera. The photo moves to the committee's "Sampah" (deleted_at is set): it
// disappears from the gallery and /wall, but the file stays on the server so
// the committee can restore it.
func (h *Handler) TrashOwnPhoto(c *fiber.Ctx) error {
	photoID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || photoID <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "ID foto tidak valid")
	}
	var body struct {
		QRToken string `json:"qr_token"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format tidak valid")
	}

	var pID int64
	var pName string
	if err := h.DB.QueryRow(`SELECT id, full_name FROM participants WHERE qr_token = ?`, strings.TrimSpace(body.QRToken)).Scan(&pID, &pName); err != nil {
		return errJSON(c, fiber.StatusUnauthorized, "sesi peserta tidak valid")
	}

	res, err := h.DB.Exec(`
		UPDATE photos SET deleted_at = ?, deleted_by = ?
		WHERE id = ? AND participant_id = ? AND source_type = 'INSTAN_CAMERA' AND deleted_at = ''`,
		nowWIBString(), "Peserta: "+pName, photoID, pID,
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus foto")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errJSON(c, fiber.StatusForbidden, "Anda hanya dapat menghapus foto Instan milik Anda sendiri")
	}

	h.Hub.Broadcast("photo_moderated", fiber.Map{"id": photoID, "deleted": true})
	return okJSON(c, "Foto dihapus", fiber.Map{"id": photoID})
}

func (h *Handler) GetWallData(c *fiber.Ctx) error {
	settings, _ := h.getSettingsMap()
	sourceMode := strings.ToUpper(strings.TrimSpace(settings["wall_source_mode"]))
	if sourceMode != "FEATURED" && sourceMode != "OFFICIAL_FG" {
		sourceMode = "ALL"
	}
	animStyle := strings.ToUpper(strings.TrimSpace(settings["wall_animation_style"]))
	if animStyle != "MORPH_ZOOM" && animStyle != "PARALLAX_GLIDE" && animStyle != "POLAROID_DROP" && animStyle != "CASCADE_RISE" {
		animStyle = "POLAROID_PILE"
	}
	intervalSec := 6
	if v := strings.TrimSpace(settings["wall_interval_sec"]); v == "4" || v == "8" || v == "12" {
		switch v {
		case "4":
			intervalSec = 4
		case "8":
			intervalSec = 8
		case "12":
			intervalSec = 12
		}
	}
	gridLimit := 8
	if v := strings.TrimSpace(settings["wall_grid_limit"]); v == "4" || v == "6" {
		if v == "4" {
			gridLimit = 4
		} else {
			gridLimit = 6
		}
	}

	whereClause := "WHERE is_approved = 1 AND deleted_at = ''"
	if sourceMode == "FEATURED" {
		whereClause += " AND is_featured = 1"
	} else if sourceMode == "OFFICIAL_FG" {
		whereClause += " AND source_type = 'OFFICIAL_FG'"
	}

	pRows, err := h.DB.Query(`
		SELECT id, file_name, source_type, uploader_name, uploader_division, caption, category, is_featured, created_at,
		       (SELECT COUNT(*) FROM photo_reactions r WHERE r.photo_id = photos.id) AS react_cnt
		FROM photos ` + whereClause + `
		ORDER BY is_featured DESC, id DESC LIMIT 60`)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat data wall")
	}
	defer pRows.Close()

	photos := make([]fiber.Map, 0)
	for pRows.Next() {
		var id int64
		var fn, srcType, name, div, capTxt, cat, catAt string
		var isFeat, reactCnt int
		if err := pRows.Scan(&id, &fn, &srcType, &name, &div, &capTxt, &cat, &isFeat, &catAt, &reactCnt); err == nil {
			photos = append(photos, fiber.Map{
				"id":                id,
				"url":               "/uploads/photos/" + fn,
				"source_type":       srcType,
				"uploader_name":     name,
				"uploader_division": div,
				"caption":           capTxt,
				"category":          cat,
				"is_featured":       isFeat == 1,
				"reaction_count":    reactCnt,
				"created_at":        catAt,
			})
		}
	}
	_ = pRows.Close()

	rRows, err := h.DB.Query(`
		SELECT n.id, p.full_name, p.division, n.content, n.updated_at
		FROM participant_notes n
		JOIN participants p ON p.id = n.participant_id
		WHERE n.note_type = 'RESOLUTION_2027' AND n.show_on_wall = 1
		ORDER BY n.id DESC LIMIT 50`)
	resolutions := make([]fiber.Map, 0)
	if err == nil {
		defer rRows.Close()
		for rRows.Next() {
			var id int64
			var name, div, content, upd string
			if err := rRows.Scan(&id, &name, &div, &content, &upd); err == nil {
				resolutions = append(resolutions, fiber.Map{
					"id":         id,
					"full_name":  name,
					"division":   div,
					"content":    content,
					"updated_at": upd,
				})
			}
		}
	}

	return okJSON(c, "OK", fiber.Map{
		"photos":      photos,
		"resolutions": resolutions,
		"config": fiber.Map{
			"source_mode":              sourceMode,
			"animation_style":          animStyle,
			"interval_sec":             intervalSec,
			"grid_limit":               gridLimit,
			"allow_audience_spotlight": settings["allow_audience_wall_spotlight"] != "false",
		},
	})
}

func (h *Handler) SpotlightWallPhoto(c *fiber.Ctx) error {
	settings, err := h.getSettingsMap()
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal membaca pengaturan photo wall")
	}
	if settings["allow_audience_wall_spotlight"] == "false" {
		return errJSON(c, fiber.StatusForbidden, "fitur kirim foto ke Photo Wall sedang dinonaktifkan oleh panitia")
	}

	var body struct {
		PhotoID int64  `json:"photo_id"`
		QRToken string `json:"qr_token"`
	}
	if err := c.BodyParser(&body); err != nil || body.PhotoID <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "pilih foto yang ingin ditayangkan ke Photo Wall")
	}

	var pName string
	if err := h.DB.QueryRow(`SELECT full_name FROM participants WHERE qr_token = ?`, strings.TrimSpace(body.QRToken)).Scan(&pName); err != nil {
		return errJSON(c, fiber.StatusUnauthorized, "silakan login peserta terlebih dahulu")
	}

	var fn, upName, upDiv, capTxt, cat, catAt string
	err = h.DB.QueryRow(`
		SELECT file_name, uploader_name, uploader_division, caption, category, created_at
		FROM photos WHERE id = ? AND is_approved = 1 AND deleted_at = ''`, body.PhotoID).
		Scan(&fn, &upName, &upDiv, &capTxt, &cat, &catAt)
	if err != nil {
		return errJSON(c, fiber.StatusNotFound, "foto tidak ditemukan atau sedang disembunyikan")
	}

	payload := fiber.Map{
		"photo": fiber.Map{
			"id":                body.PhotoID,
			"url":               "/uploads/photos/" + fn,
			"uploader_name":     upName,
			"uploader_division": upDiv,
			"caption":           capTxt,
			"category":          cat,
			"created_at":        catAt,
		},
		"triggered_by":    pName,
		"triggered_at_ms": time.Now().UnixMilli(),
	}
	h.Hub.Broadcast("wall_spotlight", payload)
	return okJSON(c, "Foto ditayangkan sebagai Spotlight di Photo Wall!", payload)
}

func (h *Handler) GetTimerState(c *fiber.Ctx) error {
	return okJSON(c, "OK", h.getTimerState())
}

func (h *Handler) GetQuizState(c *fiber.Ctx) error {
	qrToken := strings.TrimSpace(c.Query("qr_token"))
	var pID int64
	if qrToken != "" {
		_ = h.DB.QueryRow(`SELECT id FROM participants WHERE qr_token = ?`, qrToken).Scan(&pID)
	}

	st := h.getQuizState()
	var activeQ *models.QuizQuestion
	var myAnswer string
	var totalAnswers int
	optionCounts := map[string]int{"A": 0, "B": 0, "C": 0, "D": 0}

	if st.ActiveQuestionID > 0 {
		var q models.QuizQuestion
		err := h.DB.QueryRow(`
			SELECT id, sort_order, question_text, option_a, option_b, option_c, option_d, correct_option, time_limit_sec, points_base
			FROM quiz_questions WHERE id = ?`, st.ActiveQuestionID).Scan(
			&q.ID, &q.SortOrder, &q.QuestionText, &q.OptionA, &q.OptionB, &q.OptionC, &q.OptionD, &q.CorrectOption, &q.TimeLimitSec, &q.PointsBase,
		)
		if err == nil {
			// Security: only expose correct_option after MC/Operator reveals the answer
			if st.Status != "ANSWER_REVEALED" {
				q.CorrectOption = ""
			}
			activeQ = &q

			if pID > 0 {
				_ = h.DB.QueryRow(`SELECT selected_option FROM quiz_answers WHERE question_id = ? AND participant_id = ?`, q.ID, pID).Scan(&myAnswer)
			}
			aRows, aErr := h.DB.Query(`SELECT selected_option, COUNT(*) FROM quiz_answers WHERE question_id = ? GROUP BY selected_option`, q.ID)
			if aErr == nil {
				for aRows.Next() {
					var opt string
					var cnt int
					if err := aRows.Scan(&opt, &cnt); err == nil {
						optionCounts[opt] = cnt
						totalAnswers += cnt
					}
				}
				_ = aRows.Close()
			}
		}
	}

	leaderboard := h.buildQuizLeaderboard(10)

	return okJSON(c, "OK", fiber.Map{
		"state":           st,
		"active_question": activeQ,
		"my_answer":       myAnswer,
		"total_answers":   totalAnswers,
		"option_counts":   optionCounts,
		"leaderboard":     leaderboard,
		// Lets clients correct for phone clock drift when showing the countdown.
		"server_now_ms": time.Now().UnixMilli(),
	})
}

func (h *Handler) buildQuizLeaderboard(limit int) []fiber.Map {
	rows, err := h.DB.Query(`
		SELECT p.id, p.full_name, p.division,
		       COALESCE(SUM(qa.score_awarded), 0) AS total_score,
		       COALESCE(SUM(qa.is_correct), 0) AS correct_count
		FROM participants p
		JOIN quiz_answers qa ON qa.participant_id = p.id
		GROUP BY p.id
		ORDER BY total_score DESC, correct_count DESC, MIN(qa.response_ms) ASC
		LIMIT ?`, limit)
	res := make([]fiber.Map, 0)
	if err != nil {
		return res
	}
	defer rows.Close()

	rank := 0
	for rows.Next() {
		rank++
		var id int64
		var name, div string
		var score, corr int
		if err := rows.Scan(&id, &name, &div, &score, &corr); err == nil {
			res = append(res, fiber.Map{
				"rank":          rank,
				"participant_id": id,
				"full_name":     name,
				"division":      div,
				"total_score":   score,
				"correct_count": corr,
			})
		}
	}
	return res
}

func (h *Handler) SubmitQuizAnswer(c *fiber.Ctx) error {
	var body struct {
		QRToken        string `json:"qr_token"`
		QuestionID     int64  `json:"question_id"`
		SelectedOption string `json:"selected_option"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format tidak valid")
	}

	opt := strings.ToUpper(strings.TrimSpace(body.SelectedOption))
	if opt != "A" && opt != "B" && opt != "C" && opt != "D" {
		return errJSON(c, fiber.StatusBadRequest, "pilihan jawaban harus A, B, C, atau D")
	}

	var pID int64
	if err := h.DB.QueryRow(`SELECT id FROM participants WHERE qr_token = ?`, strings.TrimSpace(body.QRToken)).Scan(&pID); err != nil {
		return errJSON(c, fiber.StatusUnauthorized, "sesi peserta tidak ditemukan")
	}

	st := h.getQuizState()
	if st.Status != "QUESTION_OPEN" || st.ActiveQuestionID != body.QuestionID {
		return errJSON(c, fiber.StatusConflict, "soal tidak sedang dibuka untuk menjawab")
	}

	nowMs := time.Now().UnixMilli()
	if st.EndsAtUnixMs > 0 && nowMs > st.EndsAtUnixMs+1500 {
		return errJSON(c, fiber.StatusConflict, "waktu menjawab soal sudah habis")
	}

	var correctOpt string
	var timeLimitSec, pointsBase int
	if err := h.DB.QueryRow(`SELECT correct_option, time_limit_sec, points_base FROM quiz_questions WHERE id = ?`, body.QuestionID).Scan(&correctOpt, &timeLimitSec, &pointsBase); err != nil {
		return errJSON(c, fiber.StatusNotFound, "soal tidak ditemukan")
	}

	responseMs := int(nowMs - st.OpenedAtUnixMs)
	if responseMs < 0 {
		responseMs = 0
	}

	isCorrect := 0
	scoreAwarded := 0
	if opt == correctOpt {
		isCorrect = 1
		limitMs := timeLimitSec * 1000
		if limitMs <= 0 {
			limitMs = 20000
		}
		remainingRatio := float64(limitMs-responseMs) / float64(limitMs)
		if remainingRatio < 0 {
			remainingRatio = 0
		}
		if remainingRatio > 1 {
			remainingRatio = 1
		}
		scoreAwarded = pointsBase + int(remainingRatio*500)
	}

	res, err := h.DB.Exec(`
		INSERT OR IGNORE INTO quiz_answers (question_id, participant_id, selected_option, is_correct, response_ms, score_awarded, answered_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		body.QuestionID, pID, opt, isCorrect, responseMs, scoreAwarded, nowWIBString(),
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan jawaban")
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return errJSON(c, fiber.StatusConflict, "Anda sudah mengirim jawaban untuk soal ini")
	}

	h.Hub.Broadcast("quiz_updated", fiber.Map{
		"question_id": body.QuestionID,
		"status":      st.Status,
	})

	return okJSON(c, "Jawaban terkirim", fiber.Map{
		"question_id":     body.QuestionID,
		"selected_option": opt,
		"response_ms":     responseMs,
	})
}

func (h *Handler) GetParticipantNotes(c *fiber.Ctx) error {
	token := strings.TrimSpace(c.Params("qr_token"))
	var pID int64
	if err := h.DB.QueryRow(`SELECT id FROM participants WHERE qr_token = ?`, token).Scan(&pID); err != nil {
		return errJSON(c, fiber.StatusUnauthorized, "sesi peserta tidak valid")
	}

	rows, err := h.DB.Query(`
		SELECT id, participant_id, note_type, session_ref, content, show_on_wall, updated_at
		FROM participant_notes WHERE participant_id = ? ORDER BY id DESC`, pID)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal memuat catatan")
	}
	defer rows.Close()

	notes := make([]models.ParticipantNote, 0)
	for rows.Next() {
		var n models.ParticipantNote
		var show int
		if err := rows.Scan(&n.ID, &n.ParticipantID, &n.NoteType, &n.SessionRef, &n.Content, &show, &n.UpdatedAt); err == nil {
			n.ShowOnWall = show == 1
			notes = append(notes, n)
		}
	}
	return okJSON(c, "OK", notes)
}

func (h *Handler) SaveParticipantNote(c *fiber.Ctx) error {
	token := strings.TrimSpace(c.Params("qr_token"))
	var pID int64
	if err := h.DB.QueryRow(`SELECT id FROM participants WHERE qr_token = ?`, token).Scan(&pID); err != nil {
		return errJSON(c, fiber.StatusUnauthorized, "sesi peserta tidak valid")
	}

	var body struct {
		ID         int64  `json:"id"`
		NoteType   string `json:"note_type"` // SESSION_NOTE | RESOLUTION_2027
		SessionRef string `json:"session_ref"`
		Content    string `json:"content"`
		ShowOnWall *bool  `json:"show_on_wall"`
	}
	if err := c.BodyParser(&body); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format catatan tidak valid")
	}

	nt := strings.ToUpper(strings.TrimSpace(body.NoteType))
	if nt != "SESSION_NOTE" && nt != "RESOLUTION_2027" {
		nt = "SESSION_NOTE"
	}
	maxLen := 600
	if nt == "RESOLUTION_2027" {
		maxLen = 240
	}
	content := sanitizeText(body.Content, maxLen)
	if content == "" {
		return errJSON(c, fiber.StatusBadRequest, "isi catatan tidak boleh kosong")
	}
	sessionRef := sanitizeText(body.SessionRef, 80)
	showInt := 1
	if body.ShowOnWall != nil && !*body.ShowOnWall {
		showInt = 0
	}

	if nt == "RESOLUTION_2027" {
		// One main resolution card per participant (upsert by participant + RESOLUTION_2027)
		var existingID int64
		_ = h.DB.QueryRow(`SELECT id FROM participant_notes WHERE participant_id = ? AND note_type = 'RESOLUTION_2027' LIMIT 1`, pID).Scan(&existingID)
		if existingID > 0 {
			_, err := h.DB.Exec(`UPDATE participant_notes SET content = ?, show_on_wall = ?, updated_at = ? WHERE id = ?`, content, showInt, nowWIBString(), existingID)
			if err != nil {
				return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui resolusi")
			}
			h.Hub.Broadcast("wall_updated", fiber.Map{"resolution_id": existingID})
			return okJSON(c, "Resolusi 2027 diperbarui", fiber.Map{"id": existingID, "content": content})
		}
	} else if body.ID > 0 {
		_, err := h.DB.Exec(`UPDATE participant_notes SET session_ref = ?, content = ?, updated_at = ? WHERE id = ? AND participant_id = ?`,
			sessionRef, content, nowWIBString(), body.ID, pID)
		if err != nil {
			return errJSON(c, fiber.StatusInternalServerError, "gagal memperbarui catatan")
		}
		return okJSON(c, "Catatan diperbarui", fiber.Map{"id": body.ID, "content": content})
	}

	res, err := h.DB.Exec(`
		INSERT INTO participant_notes (participant_id, note_type, session_ref, content, show_on_wall, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		pID, nt, sessionRef, content, showInt, nowWIBString(),
	)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menyimpan catatan")
	}
	newID, _ := res.LastInsertId()
	if nt == "RESOLUTION_2027" {
		h.Hub.Broadcast("wall_updated", fiber.Map{"resolution_id": newID})
	}
	return okJSON(c, "Catatan tersimpan", fiber.Map{"id": newID, "content": content})
}

func (h *Handler) DeleteParticipantNote(c *fiber.Ctx) error {
	token := strings.TrimSpace(c.Params("qr_token"))
	noteID := c.Params("id")
	var pID int64
	if err := h.DB.QueryRow(`SELECT id FROM participants WHERE qr_token = ?`, token).Scan(&pID); err != nil {
		return errJSON(c, fiber.StatusUnauthorized, "sesi peserta tidak valid")
	}

	var noteType string
	_ = h.DB.QueryRow(`SELECT note_type FROM participant_notes WHERE id = ? AND participant_id = ?`, noteID, pID).Scan(&noteType)

	res, err := h.DB.Exec(`DELETE FROM participant_notes WHERE id = ? AND participant_id = ?`, noteID, pID)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "gagal menghapus catatan")
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return errJSON(c, fiber.StatusNotFound, "catatan tidak ditemukan")
	}
	if noteType == "RESOLUTION_2027" {
		h.Hub.Broadcast("wall_updated", fiber.Map{"resolution_deleted": noteID})
	}
	return okJSON(c, "Catatan dihapus", nil)
}
