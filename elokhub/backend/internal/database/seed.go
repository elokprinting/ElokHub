package database

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"

	"elokhub/backend/internal/models"
)

const tokenAlphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func GenerateSecureToken(length int) (string, error) {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	out := make([]byte, length)
	for i := range b {
		out[i] = tokenAlphabet[int(b[i])%len(tokenAlphabet)]
	}
	return string(out), nil
}

func SeedInitialData(db *sql.DB) error {
	if err := seedSettings(db); err != nil {
		return err
	}
	if err := seedRundown(db); err != nil {
		return err
	}
	if err := seedParticipantsAndRooms(db); err != nil {
		return err
	}
	if err := seedQuizQuestions(db); err != nil {
		return err
	}
	if err := seedAcaraChecklists(db); err != nil {
		return err
	}
	if err := seedDokumentasiChecklists(db); err != nil {
		return err
	}
	if err := seedVenueSpaces(db); err != nil {
		return err
	}
	if err := seedPhotoboothTemplates(db); err != nil {
		return err
	}
	if err := seedAudioTracks(db); err != nil {
		return err
	}
	return nil
}

func seedSettings(db *sql.DB) error {
	timerJSON, _ := json.Marshal(models.TimerState{
		Status:       "STOPPED",
		SessionTitle: "Presensi GajiHub dan pembagian ATK",
		PICLabel:     "LO Pagi: Adinda · ATK: Ariyanto",
		DurationSec:  1800,
		RemainingSec: 1800,
		EndsAtUnixMs: 0,
		FlashCueText: "",
	})
	quizJSON, _ := json.Marshal(models.QuizLiveState{
		Status:           "IDLE",
		ActiveQuestionID: 0,
	})
	stageJSON, _ := json.Marshal(models.StageState{
		Mode:           "WELCOME",
		LaunchStep:     3,
		CustomBadge:    "ELOK 2027 XPANSION",
		CustomTitle:    "Selamat Datang di Annual Meeting 2027",
		CustomSubtitle: "Grand Launching · Company Vision · Strategic Direction",
	})
	contactsJSON, _ := json.Marshal([]models.LOContact{
		{Name: "Adinda", Role: "LO Pagi, Timekeeper & Publikasi", Phone: "628117444342"},
		{Name: "Ariyanto", Role: "Koordinator Acara, ASTON & LO Siang", Phone: "628117444342"},
		{Name: "Zidhan", Role: "Operator & LO Pembagian Kamar / Malam", Phone: "628117444342"},
	})
	hubThemeJSON, _ := json.Marshal(models.HubThemeConfig{
		Preset:      "xpansion_purple",
		Primary:     "#661190",
		Secondary:   "#911CCB",
		Accent:      "#AF6CDA",
		Deep:        "#2B0942",
		Gold:        "#F5CB5C",
		SurfaceBg:   "#F4F2FA",
		DefaultMode: "dark",
		LockMode:    false,
	})
	yelYelText := "ELOK BRIGHT! (Berani · Ramah · Inovatif · Gesit · Harmonis · Tanggung Jawab)"

	defaults := map[string]string{
		"event_title":                    "Annual Meeting Elok 2027 — Xpansion",
		"venue_name":                     "ASTON Hotel Jambi",
		"venue_masked_name":              "Hotel Bintang 4 Jambi",
		"reveal_venue_name":              "false",
		"event_dates":                    "Sabtu – Minggu, 2 – 3 Januari 2027",
		"default_hall_name":              "Ballroom Meeting (Konfirmasi ASTON)",
		"default_hall_floor":             "Lantai Ballroom",
		"prayer_location":                "Mushola Hotel (Arahkan bersama LO)",
		"dining_location":                "Restoran Hotel — Area Buffet Bertanda ELOK",
		"luggage_location":               "Area Penyimpanan Barang Panitia",
		"checkout_info":                  "Minggu, 3 Januari 2027 — Waktu Bebas s.d. Check-Out",
		"dresscode_day":                  "Kemeja Elok Corp + Bawahan Krem (selain jeans)",
		"dresscode_night":                "Baseball Jersey + Bawahan menyesuaikan",
		"yel_yel_lyrics":                 yelYelText,
		"checkin_enabled":                "true",
		"active_checkin_session":         "MORNING",
		"checkin_qr_rotate_minutes":      "15",
		"room_reveal_enabled":            "false",
		"allow_participant_photo_upload": "true",
		"allow_audience_wall_spotlight":  "true",
		"wall_source_mode":               "ALL",
		"wall_animation_style":           "MORPH_ZOOM",
		"wall_interval_sec":              "6",
		"wall_grid_limit":                "8",
		"live_announcement":              "Selamat datang di Annual Meeting Elok 2027! Lakukan presensi GajiHub & ambil ATK di meja registrasi paling lambat pukul 08.10 WIB.",
		"gdrive_documentation_url":       "https://drive.google.com/drive/folders/1ANQSFxLP0w_LDdsui-sjJ96Qbq9uO2VX",
		"timer_state_json":               string(timerJSON),
		"quiz_state_json":                string(quizJSON),
		"stage_state_json":               string(stageJSON),
		"contacts_json":                  string(contactsJSON),
		"hub_theme_json":                 string(hubThemeJSON),
	}

	for k, v := range defaults {
		if _, err := db.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES (?, ?)`, k, v); err != nil {
			return fmt.Errorf("seed setting %s: %w", k, err)
		}
	}
	return nil
}

func seedRundown(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM rundown_items`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	day1 := "Sabtu, 2 Januari 2027"
	day2 := "Minggu, 3 Januari 2027"
	dcDay := "Kemeja Elok Corp + Bawahan Krem (selain jeans)"
	dcNight := "Baseball Jersey + Bawahan menyesuaikan"

	items := []models.RundownItem{
		// Kedatangan & Pembukaan Formal
		{DayLabel: day1, BlockName: "Kedatangan & Pembukaan", StartTime: "07.15", EndTime: "07.30", DurationMins: 15, Title: "Persiapan meja registrasi", PublicTitle: "", PICLabel: "Panitia inti", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Kedatangan & Pembukaan", StartTime: "07.30", EndTime: "08.00", DurationMins: 30, Title: "Presensi GajiHub dan pembagian ATK", PublicTitle: "Presensi GajiHub & Pembagian ATK (Maks. 08.10 WIB)", PICLabel: "Adinda · ATK: Ariyanto", DressCode: dcDay, IsPublic: true, IsActive: true},
		{DayLabel: day1, BlockName: "Kedatangan & Pembukaan", StartTime: "08.00", EndTime: "08.05", DurationMins: 5, Title: "Penempatan peserta dan penutupan presensi serta pembagian ATK", PublicTitle: "Penempatan Peserta (Presensi & ATK tutup 08.10)", PICLabel: "Panitia inti · LO: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan Formal", StartTime: "08.05", EndTime: "08.10", DurationMins: 5, Title: "Pembukaan oleh MC", PublicTitle: "Pembukaan oleh MC", PICLabel: "MC Formal: Tri", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan Formal", StartTime: "08.10", EndTime: "08.16", DurationMins: 6, Title: "Indonesia Raya • 3 stanza", PublicTitle: "Indonesia Raya (3 Stanza)", PICLabel: "Dirigen: Dea · Operator: Zidhan", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan Formal", StartTime: "08.16", EndTime: "08.20", DurationMins: 4, Title: "Jingle Elok", PublicTitle: "Jingle Elok", PICLabel: "Operator: Zidhan", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan Formal", StartTime: "08.20", EndTime: "08.25", DurationMins: 5, Title: "PVMV", PublicTitle: "Pembacaan PVMV", PICLabel: "Dicka (PVMV) · Tri (MC) · Zidhan", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan Formal", StartTime: "08.25", EndTime: "08.35", DurationMins: 10, Title: "Sambutan Direktur", PublicTitle: "Sambutan Direktur", PICLabel: "Bang Yusuf", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan Formal", StartTime: "08.35", EndTime: "08.40", DurationMins: 5, Title: "Pembacaan doa", PublicTitle: "Pembacaan Doa", PICLabel: "Ardian Nasution", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan Formal", StartTime: "08.40", EndTime: "08.45", DurationMins: 5, Title: "Penutupan sesi formal", PublicTitle: "Penutupan Sesi Formal", PICLabel: "MC Formal: Tri", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan Formal", StartTime: "08.45", EndTime: "08.55", DurationMins: 10, Title: "Foto bersama pagi", PublicTitle: "Foto Bersama Pagi", PICLabel: "Adinda & FG Andra", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Coffee Break 1", StartTime: "08.55", EndTime: "09.10", DurationMins: 15, Title: "Coffee break I (Serah terima MC Tri → Melisa 08.55)", PublicTitle: "Coffee Break I (Kembali sebelum 09.10)", PICLabel: "Melisa · Adinda · ASTON", DressCode: dcDay, IsPublic: true},

		// Evaluasi 2026 & Peluncuran Elok Expansion
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "09.10", EndTime: "09.40", DurationMins: 30, Title: "Pencapaian dan Evaluasi 2026 Direktur", PublicTitle: "Pencapaian & Evaluasi 2026: Direktur", PICLabel: "Bang Yusuf", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "09.40", EndTime: "09.42", DurationMins: 2, Title: "Buffer 2 menit • transisi (Direktur → M&S)", PublicTitle: "", PICLabel: "MC / Operator / Timekeeper", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "09.42", EndTime: "10.02", DurationMins: 20, Title: "Evaluasi Marketing and Sales", PublicTitle: "Evaluasi 2026: Marketing & Sales", PICLabel: "Bang Pandi & Kak Rohima", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "10.02", EndTime: "10.16", DurationMins: 14, Title: "Pembahasan evaluasi Marketing and Sales", PublicTitle: "Pembahasan Evaluasi: Marketing & Sales", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "10.16", EndTime: "10.18", DurationMins: 2, Title: "Buffer 2 menit • transisi (M&S → FHC)", PublicTitle: "", PICLabel: "MC / Operator / Timekeeper", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "10.18", EndTime: "10.38", DurationMins: 20, Title: "Evaluasi Finance and Human Capital (FHC)", PublicTitle: "Evaluasi 2026: Finance & Human Capital", PICLabel: "Bang Sabirin & Kak Gia", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "10.38", EndTime: "10.52", DurationMins: 14, Title: "Pembahasan evaluasi Finance and Human Capital (FHC)", PublicTitle: "Pembahasan Evaluasi: FHC", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "10.52", EndTime: "10.54", DurationMins: 2, Title: "Buffer 2 menit • transisi (FHC → Operational)", PublicTitle: "", PICLabel: "MC / Operator / Timekeeper", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "10.54", EndTime: "11.24", DurationMins: 30, Title: "Evaluasi Operational", PublicTitle: "Evaluasi 2026: Operational", PICLabel: "Bang Dedy (Logistik, Produksi, Desainer, IT)", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "11.24", EndTime: "11.43", DurationMins: 19, Title: "Pembahasan evaluasi Operational", PublicTitle: "Pembahasan Evaluasi: Operational", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "11.43", EndTime: "11.45", DurationMins: 2, Title: "Buffer 2 menit • transisi (Evaluasi → Penutupan)", PublicTitle: "", PICLabel: "MC / Operator / Timekeeper", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "11.45", EndTime: "11.50", DurationMins: 5, Title: "Penutupan sesi evaluasi", PublicTitle: "Penutupan Sesi Evaluasi", PICLabel: "Melisa · Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Peluncuran", StartTime: "11.50", EndTime: "12.10", DurationMins: 20, Title: "Peluncuran Elok Expansion", PublicTitle: "Peluncuran Elok Expansion", PICLabel: "Melisa · LO: Ariyanto · Operator: Zidhan", DressCode: dcDay, IsPublic: true},

		// Jeda Siang (Zuhur & Makan Siang)
		{DayLabel: day1, BlockName: "Jeda Siang", StartTime: "12.10", EndTime: "12.40", DurationMins: 30, Title: "Perpindahan, wudu dan salat Zuhur", PublicTitle: "Salat Zuhur", PICLabel: "LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Jeda Siang", StartTime: "12.40", EndTime: "13.10", DurationMins: 30, Title: "Makan siang", PublicTitle: "Makan Siang (Buffet Elok)", PICLabel: "LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Jeda Siang", StartTime: "13.10", EndTime: "13.15", DurationMins: 5, Title: "Pengondisian peserta kembali ke ruang rapat", PublicTitle: "Kembali ke Ruang Rapat", PICLabel: "LO: Ariyanto", DressCode: dcDay, IsPublic: true},

		// Action Plan 2027, Coffee Break 2 & Salat Asar
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "13.15", EndTime: "13.20", DurationMins: 5, Title: "Pembukaan MC siang dan pengondisian peserta", PublicTitle: "Pembukaan Sesi Siang", PICLabel: "MC: Melisa · LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "13.20", EndTime: "13.25", DurationMins: 5, Title: "Ice breaking", PublicTitle: "Ice Breaking", PICLabel: "Melisa · LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "13.25", EndTime: "13.45", DurationMins: 20, Title: "Action Plan 2027 Direktur", PublicTitle: "Action Plan 2027: Direktur", PICLabel: "Bang Yusuf", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "13.45", EndTime: "13.47", DurationMins: 2, Title: "Buffer 2 menit • transisi (AP Direktur → M&S)", PublicTitle: "", PICLabel: "MC / Operator / Timekeeper", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "13.47", EndTime: "14.12", DurationMins: 25, Title: "Action Plan Marketing and Sales", PublicTitle: "Action Plan 2027: Marketing & Sales", PICLabel: "Bang Pandi & Kak Rohima", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "14.12", EndTime: "14.30", DurationMins: 18, Title: "Pembahasan Action Plan Marketing and Sales", PublicTitle: "Pembahasan Action Plan: Marketing & Sales", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "14.30", EndTime: "14.32", DurationMins: 2, Title: "Buffer 2 menit • transisi (AP M&S → FHC)", PublicTitle: "", PICLabel: "MC / Operator / Timekeeper", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "14.32", EndTime: "14.57", DurationMins: 25, Title: "Action Plan Finance and Human Capital (FHC)", PublicTitle: "Action Plan 2027: Finance & Human Capital", PICLabel: "Bang Sabirin & Kak Gia", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "14.57", EndTime: "15.14", DurationMins: 17, Title: "Pembahasan Action Plan Finance and Human Capital (FHC)", PublicTitle: "Pembahasan Action Plan: FHC", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "15.14", EndTime: "15.16", DurationMins: 2, Title: "Buffer 2 menit • transisi (AP FHC → Persiapan Asar)", PublicTitle: "", PICLabel: "MC / Operator / Timekeeper", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Coffee Break 2 & Ibadah", StartTime: "15.16", EndTime: "15.26", DurationMins: 10, Title: "Persiapan wudu dan cadangan menjelang Asar", PublicTitle: "Persiapan Wudu Menjelang Asar", PICLabel: "LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Coffee Break 2 & Ibadah", StartTime: "15.26", EndTime: "15.36", DurationMins: 10, Title: "Coffee Break 2", PublicTitle: "Coffee Break II (10 Menit)", PICLabel: "Ariyanto · ASTON", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Coffee Break 2 & Ibadah", StartTime: "15.36", EndTime: "15.56", DurationMins: 20, Title: "Salat Asar", PublicTitle: "Salat Asar", PICLabel: "LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "15.56", EndTime: "16.36", DurationMins: 40, Title: "Action Plan Operational", PublicTitle: "Action Plan 2027: Operational", PICLabel: "Bang Dedy (Logistik, Produksi, Desainer, IT)", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "16.36", EndTime: "16.53", DurationMins: 17, Title: "Pembahasan Action Plan Operational", PublicTitle: "Pembahasan Action Plan: Operational", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "16.53", EndTime: "16.55", DurationMins: 2, Title: "Buffer 2 menit • transisi (AP Ops → Rangkuman)", PublicTitle: "", PICLabel: "MC / Operator / Timekeeper", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "16.55", EndTime: "17.00", DurationMins: 5, Title: "Rangkuman keputusan lintas departemen", PublicTitle: "Rangkuman Keputusan Lintas Departemen", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "17.00", EndTime: "17.05", DurationMins: 5, Title: "Penutupan sesi siang", PublicTitle: "Penutupan Sesi Siang", PICLabel: "Melisa · Adinda", DressCode: dcDay, IsPublic: true},

		// Pembagian Kamar, Istirahat & ISHOMA Malam
		{DayLabel: day1, BlockName: "Pembagian Kamar & ISHOMA", StartTime: "17.05", EndTime: "17.15", DurationMins: 10, Title: "Pengumuman pasangan dan pembagian kunci", PublicTitle: "Pengumuman Pasangan & Pembagian Kunci Kamar", PICLabel: "LO: Ariyanto & Zidhan", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembagian Kamar & ISHOMA", StartTime: "17.15", EndTime: "17.20", DurationMins: 5, Title: "Menuju kamar", PublicTitle: "Menuju Kamar", PICLabel: "LO: Ariyanto & Zidhan", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembagian Kamar & ISHOMA", StartTime: "17.20", EndTime: "17.50", DurationMins: 30, Title: "Istirahat di kamar", PublicTitle: "Istirahat di Kamar", PICLabel: "LO: Zidhan", DressCode: "Ganti ke Baseball Jersey", IsPublic: true},
		{DayLabel: day1, BlockName: "Pembagian Kamar & ISHOMA", StartTime: "17.50", EndTime: "18.15", DurationMins: 25, Title: "Ganti pakaian dan menuju area salat", PublicTitle: "Ganti Jersey Baseball & Menuju Area Salat", PICLabel: "LO: Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembagian Kamar & ISHOMA", StartTime: "18.15", EndTime: "18.35", DurationMins: 20, Title: "Salat Magrib", PublicTitle: "Salat Magrib (Masuk 18.19 WIB)", PICLabel: "LO: Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembagian Kamar & ISHOMA", StartTime: "18.35", EndTime: "19.15", DurationMins: 40, Title: "Makan malam", PublicTitle: "Makan Malam (Buffet Elok)", PICLabel: "LO: Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembagian Kamar & ISHOMA", StartTime: "19.15", EndTime: "19.30", DurationMins: 15, Title: "Menuju tempat salat dan wudu", PublicTitle: "Menuju Tempat Salat & Wudu", PICLabel: "LO: Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembagian Kamar & ISHOMA", StartTime: "19.30", EndTime: "19.50", DurationMins: 20, Title: "Salat Isya", PublicTitle: "Salat Isya (Masuk 19.33 WIB)", PICLabel: "LO: Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembagian Kamar & ISHOMA", StartTime: "19.50", EndTime: "19.55", DurationMins: 5, Title: "Peserta kembali ke ruang meeting", PublicTitle: "Peserta Kembali ke Ruang Meeting", PICLabel: "LO: Zidhan", DressCode: dcNight, IsPublic: true},

		// Exciting Night Event
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "19.55", EndTime: "20.00", DurationMins: 5, Title: "Pembukaan MC malam", PublicTitle: "Pembukaan Acara Malam", PICLabel: "MC Malam: Widi & Acha", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "20.00", EndTime: "20.03", DurationMins: 3, Title: "Yel-yel BRIGHT", PublicTitle: "Yel-yel BRIGHT", PICLabel: "Widi & Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "20.03", EndTime: "20.08", DurationMins: 5, Title: "Pemutaran dua video • opsional", PublicTitle: "Pemutaran Video Spesial (Opsional)", PICLabel: "Widi & Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "20.08", EndTime: "20.13", DurationMins: 5, Title: "Pemanggilan peserta wisuda", PublicTitle: "Pemanggilan Peserta Wisuda LDP", PICLabel: "Widi & Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "20.13", EndTime: "20.33", DurationMins: 20, Title: "Penyerahan sertifikat LDP", PublicTitle: "Wisuda LDP Batch 1 & Penyerahan Sertifikat", PICLabel: "MC · Petugas Penyerahan · FG Andra", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "20.33", EndTime: "20.38", DurationMins: 5, Title: "Peserta wisuda kembali duduk", PublicTitle: "Peserta Wisuda Kembali Duduk", PICLabel: "Widi & Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "20.38", EndTime: "20.48", DurationMins: 10, Title: "Awarding LDP", PublicTitle: "Awarding LDP", PICLabel: "Widi · Zidhan · FG Andra", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "20.48", EndTime: "20.58", DurationMins: 10, Title: "Awarding karyawan", PublicTitle: "Awarding Karyawan", PICLabel: "Widi · Zidhan · FG Andra", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "20.58", EndTime: "21.13", DurationMins: 15, Title: "Kuis wajib", PublicTitle: "Kuis Wajib Annual Meeting", PICLabel: "Widi · Zidhan · Adinda", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "21.13", EndTime: "21.23", DurationMins: 10, Title: "Pengumuman dan pembagian bonus tahunan", PublicTitle: "Sesi Manajemen", PICLabel: "MC & Manajemen", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "21.23", EndTime: "21.33", DurationMins: 10, Title: "Foto bersama malam", PublicTitle: "Foto Bersama Malam", PICLabel: "Adinda & FG Andra", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "21.33", EndTime: "21.38", DurationMins: 5, Title: "Penutupan acara malam", PublicTitle: "Penutupan Acara Malam", PICLabel: "Widi & Acha", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Pasca Sesi", StartTime: "21.38", EndTime: "21.55", DurationMins: 17, Title: "Pembersihan dan serah terima ruang", PublicTitle: "", PICLabel: "Panitia inti", DressCode: dcNight, IsPublic: false},

		// Hari Kedua (Minggu, 3 Januari 2027)
		{DayLabel: day2, BlockName: "Hari Kedua", StartTime: "PAGI", EndTime: "CHECK-OUT", DurationMins: 0, Title: "Waktu bebas", PublicTitle: "Waktu Bebas (Free-Q-Me Time)", PICLabel: "Peserta", DressCode: "Bebas & Sopan", IsPublic: true},
		{DayLabel: day2, BlockName: "Hari Kedua", StartTime: "MENYUSUL", EndTime: "SELESAI", DurationMins: 0, Title: "Pengembalian kunci dan check-out", PublicTitle: "Pengembalian Kunci & Check-Out", PICLabel: "Ariyanto / ASTON", DressCode: "Bebas & Sopan", IsPublic: true},
	}

	for idx, it := range items {
		activeInt := 0
		if it.IsActive {
			activeInt = 1
		}
		pubInt := 0
		if it.IsPublic {
			pubInt = 1
		}
		_, err := db.Exec(`
			INSERT INTO rundown_items (day_label, block_name, start_time, end_time, duration_mins, title, public_title, pic_label, dress_code, is_public, sort_order, is_active)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			it.DayLabel, it.BlockName, it.StartTime, it.EndTime, it.DurationMins, it.Title, it.PublicTitle, it.PICLabel, it.DressCode, pubInt, idx+1, activeInt,
		)
		if err != nil {
			return fmt.Errorf("insert rundown item %d: %w", idx+1, err)
		}
	}
	return nil
}

func seedParticipantsAndRooms(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM participants`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	type roomSpec struct {
		num      string
		bedType  string
		children int
	}
	roomSpecs := []roomSpec{
		// A. Kamar Keluarga (Single Bed: 01-09)
		{"01", "Single Bed", 2},
		{"02", "Single Bed", 1},
		{"03", "Single Bed", 2},
		{"04", "Single Bed", 1},
		{"05", "Single Bed", 0},
		{"06", "Single Bed", 0},
		{"07", "Single Bed", 0},
		{"08", "Single Bed", 0},
		{"09", "Single Bed", 1},
		// B. Kamar Karyawan Laki-Laki (10-13)
		{"10", "Twin Bed", 0},
		{"11", "Twin Bed", 0},
		{"12", "Twin Bed", 0},
		{"13", "Twin + Extra Bed", 0},
		// C. Kamar Karyawan Perempuan (14-17)
		{"14", "Twin Bed", 0},
		{"15", "Twin + Extra Bed", 0},
		{"16", "Twin Bed", 0},
		{"17", "Twin Bed", 0},
	}
	for _, r := range roomSpecs {
		if _, err := db.Exec(`INSERT OR IGNORE INTO room_handovers (room_number, bed_type, children_count, status) VALUES (?, ?, ?, 'WAITING')`, r.num, r.bedType, r.children); err != nil {
			return err
		}
	}

	// Exact 36 adults (28 Tim Elok + 8 Pendamping) across 17 rooms (01-09 Keluarga, 10-13 Laki-Laki, 14-17 Perempuan)
	people := []struct {
		name, pType, arrival, div, role, notes, tableLbl, roomNum string
		kids                                                      int
	}{
		{"Yusuf", "TIM_ELOK", "PAGI", "Direksi", "Direktur", "Sambutan Pembukaan, Evaluasi 2026 & Action Plan 2027", "Meja Direksi - 01", "01", 2},
		{"Meiza", "PENDAMPING", "PAGI", "Pendamping / Keluarga", "Pendamping Direktur", "Sekamar orang tua dengan 2 anak", "Meja Direksi - 01", "01", 0},

		{"Rd. Ahmad Sabirin", "TIM_ELOK", "PAGI", "FHC", "Manager Finance & Human Capital", "PIC Perusahaan & Koordinator Paparan FHC", "Meja FHC - 01", "02", 1},
		{"Ema", "PENDAMPING", "PAGI", "Pendamping / Keluarga", "Pendamping FHC", "Sekamar orang tua dengan 1 anak", "Meja FHC - 01", "02", 0},

		{"Pandi Saputra", "TIM_ELOK", "PAGI", "Marketing & Sales", "Koordinator Marketing & Sales", "Koordinator Paparan M&S & Video Malam", "Meja M&S - 01", "03", 2},
		{"Iim", "PENDAMPING", "PAGI", "Pendamping / Keluarga", "Pendamping M&S", "Sekamar orang tua dengan 2 anak", "Meja M&S - 01", "03", 0},

		{"M. Dedy Heriansyah", "TIM_ELOK", "PAGI", "Operational", "Koordinator Operational", "Koordinator Paparan Logistik, Produksi, Desainer & IT", "Meja Ops - 01", "04", 1},
		{"Yolla", "PENDAMPING", "SIANG", "Pendamping / Keluarga", "Pendamping Operational", "Hadir siang bersama anak", "Meja Ops - 01", "04", 0},

		{"Panji Septiyan", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "Meja Ops - 01", "05", 0},
		{"Faridah Khairunnisa", "TIM_ELOK", "PAGI", "FHC", "Tim Elok", "", "Meja FHC - 01", "05", 0},

		{"Sukirman", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "Meja Ops - 02", "06", 0},
		{"Istri Sukirman", "PENDAMPING", "SORE", "Pendamping / Keluarga", "Pendamping", "Rencana hadir sore", "Meja Ops - 02", "06", 0},

		{"Gia Meilani", "TIM_ELOK", "PAGI", "FHC", "HC Supervisor", "Pemapar Sesi Human Capital", "Meja FHC - 01", "07", 0},
		{"Pasangan Gia", "PENDAMPING", "SORE", "Pendamping / Keluarga", "Pendamping HC", "Rencana hadir sore", "Meja FHC - 01", "07", 0},

		{"Rohima", "TIM_ELOK", "PAGI", "Marketing & Sales", "Sales Supervisor", "Pemapar Sesi Marketing & Sales", "Meja M&S - 01", "08", 0},
		{"Yoga", "PENDAMPING", "PAGI", "Pendamping / Keluarga", "Pendamping M&S", "Jam hadir menyusul", "Meja M&S - 01", "08", 0},

		{"Putri Faizah", "TIM_ELOK", "PAGI", "FHC", "Tim Elok", "", "Meja FHC - 02", "09", 1},
		{"Azril", "PENDAMPING", "SIANG", "Pendamping / Keluarga", "Pendamping", "Hadir siang bersama anak", "Meja FHC - 02", "09", 0},

		{"Ardian Nasution", "TIM_ELOK", "PAGI", "Operational", "Pembaca Doa", "Petugas Doa Pembukaan Pagi 08.35–08.40 WIB", "Meja Ops - 02", "10", 0},
		{"Dicka Erlangga", "TIM_ELOK", "PAGI", "Operational", "Pembaca PVMV", "Pembaca PVMV resmi 08.20–08.25 WIB", "Meja Ops - 02", "10", 0},

		{"Gilang Saputra Wilis", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "Meja Ops - 03", "11", 0},
		{"Padel M. Rizki", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "Meja Ops - 03", "11", 0},

		{"M. Adam Handika", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "Meja Ops - 03", "12", 0},
		{"Rizky Muhammad Fajar", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "Meja Ops - 03", "12", 0},

		{"Handika Syaputra", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "Kamar Trio (Twin + Extra Bed)", "Meja Ops - 04", "13", 0},
		{"M. Zidhan Apriansyah", "TIM_ELOK", "PAGI", "Operational", "Panitia Inti — Operator & Teknis", "Operator, Website & LO Pembagian Kamar 17.05 WIB", "Meja Operator", "13", 0},
		{"Ariyanto", "TIM_ELOK", "PAGI", "FHC", "Panitia Inti — Koordinator Acara", "Koordinator Acara, ASTON & LO Siang", "Meja Panitia / LO", "13", 0},

		{"Sekar Rayhannisa", "TIM_ELOK", "PAGI", "Marketing & Sales", "Tim Elok", "", "Meja M&S - 02", "14", 0},
		{"Shalsa Billa A.", "TIM_ELOK", "PAGI", "Marketing & Sales", "Tim Elok", "", "Meja M&S - 02", "14", 0},

		{"Kiki", "TIM_ELOK", "PAGI", "Marketing & Sales", "Tim Elok", "Kamar Trio (Twin + Extra Bed)", "Meja M&S - 02", "15", 0},
		{"Tri Yuniati", "TIM_ELOK", "PAGI", "Marketing & Sales", "MC Formal Pagi", "Petugas MC Formal Pembukaan 08.05–08.55 WIB (serah tugas ke Melisa 08.55)", "Meja M&S - 02", "15", 0},
		{"Widi Sukmawati", "TIM_ELOK", "PAGI", "Operational", "MC Nonformal Malam", "Petugas MC Acara Malam 19.55–21.38 WIB (bersama Acha)", "Meja Ops - 04", "15", 0},

		{"Melisa Mentari", "TIM_ELOK", "PAGI", "FHC", "MC Evaluasi & Siang", "Petugas MC Evaluasi & Siang 08.55–17.05 WIB", "Meja FHC - 02", "16", 0},
		{"Dea Agustin", "TIM_ELOK", "PAGI", "FHC", "Dirigen", "Petugas Dirigen Indonesia Raya 3 Stanza 08.10–08.16 WIB", "Meja FHC - 02", "16", 0},

		{"Adinda Salsabila", "TIM_ELOK", "PAGI", "FHC", "Panitia Inti — Timekeeper & Publikasi", "LO Pagi & Timekeeper Seluruh Sesi", "Meja Panitia / LO", "17", 0},
		{"Gendis Witagorit Saca Raca", "TIM_ELOK", "PAGI", "Marketing & Sales", "Tim Elok", "", "Meja M&S - 03", "17", 0},
	}

	for _, p := range people {
		tok, err := GenerateSecureToken(20)
		if err != nil {
			return err
		}
		_, err = db.Exec(`
			INSERT INTO participants (qr_token, full_name, participant_type, arrival_slot, division, role_title, committee_notes, table_label, room_number, room_floor, room_notes, children_count, is_staying)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'Lantai Kamar (Konfirmasi ASTON)', 'Ambil kunci melalui LO Ariyanto/Zidhan pukul 17.05–17.15 WIB', ?, 1)`,
			tok, p.name, p.pType, p.arrival, p.div, p.role, p.notes, p.tableLbl, p.roomNum, p.kids,
		)
		if err != nil {
			return fmt.Errorf("seed participant %s: %w", p.name, err)
		}
	}
	return nil
}

func seedQuizQuestions(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM quiz_questions`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	questions := []models.QuizQuestion{
		{
			SortOrder:     1,
			QuestionText:  "Apa tema besar Annual Meeting Elok Creative Indonesia & Elok Printing tahun 2027?",
			OptionA:       "Elok 2027 Transformation",
			OptionB:       "Elok 2027 Xpansion",
			OptionC:       "Elok 2027 Acceleration",
			OptionD:       "Elok 2027 Synergy",
			CorrectOption: "B",
			TimeLimitSec:  20,
			PointsBase:    500,
		},
		{
			SortOrder:     2,
			QuestionText:  "Bagaimanakah urutan pemaparan tiga area manajemen pada sesi Evaluasi 2026 & Action Plan 2027?",
			OptionA:       "Operational → FHC → Marketing & Sales",
			OptionB:       "FHC → Marketing & Sales → Operational",
			OptionC:       "Marketing & Sales → FHC → Operational",
			OptionD:       "Marketing & Sales → Operational → FHC",
			CorrectOption: "C",
			TimeLimitSec:  20,
			PointsBase:    500,
		},
		{
			SortOrder:     3,
			QuestionText:  "Apa agenda khusus peserta pada Minggu pagi, 3 Januari 2027 hingga waktu check-out?",
			OptionA:       "Free-Q-Me Time",
			OptionB:       "Outbound Lapangan",
			OptionC:       "Sidang Pleno Tambahan",
			OptionD:       "Presentasi Revisi Divisi",
			CorrectOption: "A",
			TimeLimitSec:  15,
			PointsBase:    500,
		},
	}

	for _, q := range questions {
		_, err := db.Exec(`
			INSERT INTO quiz_questions (sort_order, question_text, option_a, option_b, option_c, option_d, correct_option, time_limit_sec, points_base)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			q.SortOrder, q.QuestionText, q.OptionA, q.OptionB, q.OptionC, q.OptionD, q.CorrectOption, q.TimeLimitSec, q.PointsBase,
		)
		if err != nil {
			return fmt.Errorf("seed quiz question %d: %w", q.SortOrder, err)
		}
	}
	return nil
}

func seedAcaraChecklists(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM acara_checklists`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	items := []struct {
		cat, title, pic, due, notes string
	}{
		// 9 Exact Items from Tab Checklist ASTON
		{"Koordinasi ASTON", "Ruang rapat & akses: kapasitas, denah divisi, meja presensi, penitipan barang, izin stiker stand banner", "Ariyanto", "Sebelum acara", "Tanya ukuran bidang tempel stiker sebelum cetak"},
		{"Koordinasi ASTON", "Coffee break I (08.55–09.10 · 15m) & II (15.26–15.36 · 10m): lokasi, jam siap, jumlah pax", "Ariyanto", "2 Jan · 08.55 & 15.26", "Pastikan selesai sebelum azan Asar"},
		{"Koordinasi ASTON", "Makan siang (12.40–13.10), makan malam (18.35–19.15), buffet Elok & rute ibadah Zuhur/Asar/Magrib/Isya", "Ariyanto", "Sebelum acara", "Zuhur 12.10–12.40, persiapan wudu 15.16–15.26, Asar 15.36–15.56"},
		{"Koordinasi ASTON", "Daftar 17 kamar (36 dewasa + 7 anak): cocokkan nomor urut 01–17 dengan nomor fisik & tipe bed", "Ariyanto", "Sebelum pembagian kunci", "Single Bed pasangan & Twin + Extra Bed untuk urut 10 dan 15"},
		{"Koordinasi ASTON", "Kunci & penyerahan kamar (17.05–17.15, menuju kamar s.d. 17.20): waktu terima kunci & titik distribusi", "Ariyanto", "2 Jan · sebelum 17.05", "Konfirmasi target dengan HC/ASTON"},
		{"Koordinasi ASTON", "Audio & presentasi: mic, sound system, proyektor, kabel/adaptor, stopkontak & jaringan OBS", "Zidhan", "Sebelum acara", "Pastikan file offline siap & diuji teknis"},
		{"Koordinasi ASTON", "Foto & akses fotografer vendor Andra (08.00–22.00) serta titik foto pagi & malam", "Adinda", "Sebelum acara", "Harga Rp500.000 foto + bonus video (ACC)"},
		{"Koordinasi ASTON", "Sesi malam (mulai 19.55, tutup 21.33–21.38) & batas serah terima ruang hingga 21.55 WIB", "Ariyanto", "2 Jan · mulai 19.55", "Pastikan batas ruang ASTON disetujui"},
		{"Koordinasi ASTON", "Check-out Minggu (3 Jan 2027): batas jam check-out, lokasi pengembalian kunci & aturan barang", "Ariyanto", "3 Jan · jam menyusul", "Konfirmasi tertulis sebelum Minggu"},

		// Gladi & Kesiapan Panitia (Tab Gladi 22 dan 31 Des + RD Panitia)
		{"Keluarga & Kamar", "Konfirmasi akhir kehadiran keluarga/pendamping, nama istri Sukirman, pasangan Gia & usia 7 anak", "Ariyanto & HC SPV", "26 Des 2026", "Rahasiakan pasangan hingga 17.05 WIB"},
		{"Perlengkapan Acara", "Siapkan Bendera Elok, spanduk, stiker stand banner, penanda meja divisi & 36 set ATK peserta", "Adinda & Tim", "26–31 Des 2026", "Target cetak selesai 26 Des, maks 31 Des siap dibawa"},
		{"Wisuda & Awarding", "Konfirmasi atribut wisuda LDP (usulan selempang & tabung, tanpa toga), sertifikat, awarding & kuis wajib 15m", "Ariyanto & Widi", "29 Des 2026", "Konfirmasi video opsional Bang Pandi (maks 5m) & pendamping MC malam"},
		{"Teknis & Gladi", "Gladi I: uji urutan acara, PVMV Dicka 08.20, serah MC 08.55, buffer 2m & audio offline", "Ariyanto & Semua Petugas", "22 Des 2026 · 10.00–12.00", "Meeting Room Lt 2"},
		{"Teknis & Gladi", "Gladi II: uji ulang seluruh temuan Gladi I, simulasi 17 kunci & cek seluruh materi final siap", "Semua Petugas", "31 Des 2026", "Jam & lokasi konfirmasi"},
	}

	for idx, it := range items {
		_, err := db.Exec(`
			INSERT INTO acara_checklists (category, title, pic_name, due_date, is_done, notes, sort_order)
			VALUES (?, ?, ?, ?, 0, ?, ?)`,
			it.cat, it.title, it.pic, it.due, it.notes, idx+1,
		)
		if err != nil {
			return fmt.Errorf("seed acara checklist %d: %w", idx+1, err)
		}
	}
	return nil
}

func seedDokumentasiChecklists(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM acara_checklists WHERE category = 'Dokumentasi & Foto'`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	var maxSort int
	_ = db.QueryRow(`SELECT COALESCE(MAX(sort_order), 0) FROM acara_checklists`).Scan(&maxSort)

	items := []struct {
		title, pic, due, notes string
	}{
		{"Foto Bersama Sesi Pagi (Formasi Lengkap Tim Elok & Keluarga)", "FG Andra & Adinda", "2 Jan 2027 · 08.45", "Durasi 10 menit sebelum serah MC & Coffee Break I"},
		{"Dokumentasi Pembukaan Formal, Indonesia Raya, PVMV & Evaluasi 2026", "FG Andra", "2 Jan 2027 · 08.05", "Angle panggung, Dicka (PVMV), Direksi & pemapar divisi"},
		{"Momen Peluncuran Elok Expansion & Paparan Action Plan 2027", "FG Andra", "2 Jan 2027 · 11.50", "Ambil foto + klip video pendek peluncuran"},
		{"Dokumentasi Prosesi Wisuda LDP Batch 1 & Penyerahan Sertifikat", "FG Andra", "2 Jan 2027 · 20.13", "Close-up penerima sertifikat & atribut wisuda (20 menit)"},
		{"Dokumentasi Awarding LDP/Karyawan, Kuis Wajib & Sesi Manajemen", "FG Andra", "2 Jan 2027 · 20.38", "Ekspresi pemenang & keseruan kuis 15 menit"},
		{"Foto Bersama Malam (10 menit) & Upload Hasil ke ElokHub / Drive", "Adinda, Andra & Zidhan", "2–3 Jan 2027 · 21.23", "Adinda cek hasil vendor, Zidhan unggah dokumentasi"},
	}

	for idx, it := range items {
		_, err := db.Exec(`
			INSERT INTO acara_checklists (category, title, pic_name, due_date, is_done, notes, sort_order)
			VALUES ('Dokumentasi & Foto', ?, ?, ?, 0, ?, ?)`,
			it.title, it.pic, it.due, it.notes, maxSort+idx+1,
		)
		if err != nil {
			return fmt.Errorf("seed dokumentasi checklist %d: %w", idx+1, err)
		}
	}
	return nil
}

// DefaultBallroomSeats is the participant chair count for the event (about 28 attendees).
const DefaultBallroomSeats = 28

func seedVenueSpaces(db *sql.DB) error {
	if err := migrateBallroomSeatDefault(db); err != nil {
		return err
	}
	var alreadySeeded string
	_ = db.QueryRow(`SELECT value FROM event_settings WHERE key = 'venue_spaces_seeded'`).Scan(&alreadySeeded)
	if alreadySeeded == "true" {
		return nil
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM venue_spaces`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		pins := []models.VenuePin{
			{ID: "P_STAGE", Code: "P0", Title: "Layar & Panggung", Sub: "Depan Ballroom", Zone: "Depan", TableLabel: "", X: 0.0, Y: 2.3, Z: -7.2},
			{ID: "P_DIR", Code: "D1", Title: "Meja Direksi", Sub: "Sisi Depan Tengah", Zone: "Depan", TableLabel: "Meja Direksi - 01", X: 0.0, Y: 1.9, Z: -4.2},
			{ID: "P_FHC1", Code: "F1", Title: "Meja FHC 01", Sub: "Sisi Kiri Depan", Zone: "Kiri Depan", TableLabel: "Meja FHC - 01", X: -3.1, Y: 1.9, Z: -2.4},
			{ID: "P_FHC2", Code: "F2", Title: "Meja FHC 02", Sub: "Sisi Kiri Tengah", Zone: "Kiri Tengah", TableLabel: "Meja FHC - 02", X: -3.1, Y: 1.9, Z: 0.4},
			{ID: "P_MS1", Code: "M1", Title: "Meja M&S 01", Sub: "Sisi Kanan Depan", Zone: "Kanan Depan", TableLabel: "Meja M&S - 01", X: 3.1, Y: 1.9, Z: -2.6},
			{ID: "P_MS2", Code: "M2", Title: "Meja M&S 02", Sub: "Sisi Kanan Tengah", Zone: "Kanan Tengah", TableLabel: "Meja M&S - 02", X: 3.1, Y: 1.9, Z: 0.2},
			{ID: "P_MS3", Code: "M3", Title: "Meja M&S 03", Sub: "Sisi Kanan Belakang", Zone: "Kanan Belakang", TableLabel: "Meja M&S - 03", X: 3.1, Y: 1.9, Z: 2.8},
			{ID: "P_OPS1", Code: "O1", Title: "Meja Ops 01", Sub: "Sisi Kiri Belakang", Zone: "Kiri Belakang", TableLabel: "Meja Ops - 01", X: -3.1, Y: 1.9, Z: 3.0},
			{ID: "P_OPS2", Code: "O2", Title: "Meja Ops 02", Sub: "Belakang Kiri", Zone: "Belakang", TableLabel: "Meja Ops - 02", X: -1.6, Y: 1.9, Z: 5.5},
			{ID: "P_OPS3", Code: "O3", Title: "Meja Ops 03", Sub: "Belakang Tengah", Zone: "Belakang", TableLabel: "Meja Ops - 03", X: 0.2, Y: 1.9, Z: 5.5},
			{ID: "P_OPS4", Code: "O4", Title: "Meja Ops 04", Sub: "Belakang Kanan", Zone: "Belakang", TableLabel: "Meja Ops - 04", X: 1.9, Y: 1.9, Z: 5.5},
			{ID: "P_OPR", Code: "OP", Title: "Meja Operator", Sub: "Kontrol Proyektor", Zone: "Depan Kiri", TableLabel: "Meja Operator", X: -4.6, Y: 1.9, Z: -5.6},
			{ID: "P_LO", Code: "LO", Title: "Pintu & Meja LO", Sub: "Registrasi QR & ATK", Zone: "Sisi Kanan", TableLabel: "Meja Panitia / LO", X: 5.4, Y: 2.1, Z: 3.6},
		}
		kitItems := []models.VenueKitItem{
			{ID: "shirt", Label: "Kemeja Elok Corp & Baseball Jersey", Part: "shirt"},
			{ID: "pants", Label: "Bawahan Krem (Non-Jeans)", Part: "pants"},
			{ID: "lanyard", Label: "ID Card & Lanyard", Part: "lanyard"},
			{ID: "shoes", Label: "Sepatu Nyaman", Part: "shoes"},
			{ID: "bag", Label: "Perlengkapan Ibadah & Charger HP", Part: "bag"},
		}
		pinsJSON, _ := json.Marshal(pins)
		kitJSON, _ := json.Marshal(kitItems)

		_, err := db.Exec(`
			INSERT INTO venue_spaces (name, source_type, layout_type, seat_capacity, floor_label, model_url, photo_url, pins_json, kit_items_json, is_active)
			VALUES (?, 'PHOTO', 'ushape', ?, 'Lantai 2', '', '/ballroom_aston.jpg', ?, ?, 1)`,
			"Ballroom ASTON", DefaultBallroomSeats, string(pinsJSON), string(kitJSON),
		)
		if err != nil {
			return fmt.Errorf("seed venue_spaces: %w", err)
		}
	}
	_, _ = db.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES ('venue_spaces_seeded', 'true')`)
	return nil
}

// migrateBallroomSeatDefault runs once: venue spaces still on the old seeded
// default of 37 chairs move to DefaultBallroomSeats. Spaces the committee set
// to any other number are left alone.
func migrateBallroomSeatDefault(db *sql.DB) error {
	res, err := db.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES ('venue_seat_default_28', 'true')`)
	if err != nil {
		return fmt.Errorf("mark seat default migration: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil
	}
	if _, err := db.Exec(`UPDATE venue_spaces SET seat_capacity = ? WHERE seat_capacity = 37`, DefaultBallroomSeats); err != nil {
		return fmt.Errorf("migrate seat default: %w", err)
	}
	return nil
}

func seedPhotoboothTemplates(db *sql.DB) error {
	// One-time upgrade: replace legacy vector-only xpansion_official row with the 3 official PNG templates.
	_, _ = db.Exec(`DELETE FROM photobooth_templates WHERE slug = 'xpansion_official'`)

	templates := []struct {
		slug, name, subtitle, kind, scope, imgURL string
		isDef, sortOrder                          int
	}{
		{
			slug:      "xpansion_strip3",
			name:      "Xpansion 2027 — Strip 3",
			subtitle:  "Bingkai Resmi ASTON Jambi (3 Foto)",
			kind:      "CUSTOM_OVERLAY",
			scope:     "strip3",
			imgURL:    "/photobooth/xpansion-strip3.png",
			isDef:     1,
			sortOrder: 1,
		},
		{
			slug:      "xpansion_strip4",
			name:      "Xpansion 2027 — Strip 4",
			subtitle:  "Bingkai Resmi ASTON Jambi (4 Foto)",
			kind:      "CUSTOM_OVERLAY",
			scope:     "strip4",
			imgURL:    "/photobooth/xpansion-strip4.png",
			isDef:     0,
			sortOrder: 2,
		},
		{
			slug:      "xpansion_grid2x2",
			name:      "Xpansion 2027 — Grid 2×2",
			subtitle:  "Bingkai Resmi ASTON Jambi (Grid 4 Foto)",
			kind:      "CUSTOM_OVERLAY",
			scope:     "grid2x2",
			imgURL:    "/photobooth/xpansion-grid2x2.png",
			isDef:     0,
			sortOrder: 3,
		},
	}

	// Only seed each official template once (tracked via event_settings marker so committee deletions are respected).
	for _, t := range templates {
		markerKey := "photobooth_seeded_" + t.slug
		res, err := db.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES (?, 'true')`, markerKey)
		if err != nil {
			return fmt.Errorf("mark photobooth seed %s: %w", t.slug, err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			continue
		}
		if _, err := db.Exec(`
			INSERT OR IGNORE INTO photobooth_templates (slug, name, subtitle, kind, layout_scope, image_url, border_start, border_end, is_active, is_default, sort_order)
			VALUES (?, ?, ?, ?, ?, ?, '#B51ED8', '#38BDF8', 1, ?, ?)`,
			t.slug, t.name, t.subtitle, t.kind, t.scope, t.imgURL, t.isDef, t.sortOrder,
		); err != nil {
			return fmt.Errorf("seed photobooth template %s: %w", t.slug, err)
		}
	}
	return nil
}

func seedAudioTracks(db *sql.DB) error {
	tracks := []struct {
		slug, title, channel, category, fileURL, origName, hotkey string
		fileSize                                                  int64
		durationSec                                               float64
		loopInt                                                   int
	}{
		{
			slug:        "elok_anthem_sambutan",
			title:       "ELOK ANTHEM - SAMBUTAN",
			channel:     "BGM",
			category:    "Registrasi",
			fileURL:     "/audio/elok-anthem-sambutan.mp3",
			origName:    "ELOK ANTHEM - SAMBUTAN.mp3",
			hotkey:      "1",
			fileSize:    4980985,
			durationSec: 213.0,
			loopInt:     1,
		},
		{
			slug:        "elok_anthem_dine_coffee",
			title:       "ELOK ANTHEM - DINE & COFFEE BREAK",
			channel:     "BGM",
			category:    "Coffee Break",
			fileURL:     "/audio/elok-anthem-dine-coffee-break.mp3",
			origName:    "ELOK ANTHEM - DINE & COFFEE BREAK.mp3",
			hotkey:      "2",
			fileSize:    4586624,
			durationSec: 196.0,
			loopInt:     1,
		},
		{
			slug:        "elok_anthem_ice_break_foto",
			title:       "ELOK ANTHEM - ICE BREAK, ENJOY, FOTO BARENG",
			channel:     "BGM",
			category:    "Latar",
			fileURL:     "/audio/elok-anthem-ice-break-foto.mp3",
			origName:    "ELOK ANTHEM - ICE BREAK, ENJOY, FOTO BARENG.mp3",
			hotkey:      "3",
			fileSize:    5281367,
			durationSec: 221.0,
			loopInt:     1,
		},
		{
			slug:        "elok_anthem_awarding",
			title:       "ELOK ANTHEM - AWARDING",
			channel:     "BGM",
			category:    "Awarding",
			fileURL:     "/audio/elok-anthem-awarding.mp3",
			origName:    "ELOK ANTHEM - AWARDING.mp3",
			hotkey:      "4",
			fileSize:    4728104,
			durationSec: 207.0,
			loopInt:     1,
		},
		{
			slug:        "elok_dan_indonesia",
			title:       "Elok dan Indonesia",
			channel:     "BGM",
			category:    "Launching",
			fileURL:     "/audio/elok-dan-indonesia.mp3",
			origName:    "Elok dan Indonesia.mp3",
			hotkey:      "5",
			fileSize:    2341868,
			durationSec: 150.0,
			loopInt:     0,
		},
		{
			slug:        "elok_untuk_indonesia",
			title:       "Elok untuk Indonesia",
			channel:     "BGM",
			category:    "Launching",
			fileURL:     "/audio/elok-untuk-indonesia.mp3",
			origName:    "Elok untuk Indonesia.mp3",
			hotkey:      "6",
			fileSize:    2992748,
			durationSec: 191.0,
			loopInt:     0,
		},
	}

	for _, tr := range tracks {
		markerKey := "audio_seeded_" + tr.slug
		res, err := db.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES (?, 'true')`, markerKey)
		if err != nil {
			return fmt.Errorf("mark audio seed %s: %w", tr.slug, err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			continue
		}
		var exists int
		_ = db.QueryRow(`SELECT COUNT(*) FROM audio_tracks WHERE file_url = ?`, tr.fileURL).Scan(&exists)
		if exists > 0 {
			continue
		}
		if _, err := db.Exec(`
			INSERT INTO audio_tracks (
				title, channel, category, file_url, original_name, mime_type, file_size,
				duration_sec, trim_start_sec, trim_end_sec, default_vol, fade_in_sec, fade_out_sec,
				loop_enabled, playback_rate, hotkey
			) VALUES (?, ?, ?, ?, ?, 'audio/mpeg', ?, ?, 0, ?, 0.85, 1.5, 2.0, ?, 1.0, ?)`,
			tr.title, tr.channel, tr.category, tr.fileURL, tr.origName, tr.fileSize,
			tr.durationSec, tr.durationSec, tr.loopInt, tr.hotkey,
		); err != nil {
			return fmt.Errorf("seed audio track %s: %w", tr.slug, err)
		}
	}
	return nil
}
