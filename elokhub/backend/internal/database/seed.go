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
	if err := migrateOfficial2027RundownAndSeating(db); err != nil {
		return err
	}
	if err := migrateOfficial2027RundownV4(db); err != nil {
		return err
	}
	if err := migrateOfficial2027RundownV5(db); err != nil {
		return err
	}
	if err := migrateWallPolaroidPileDefault(db); err != nil {
		return err
	}
	return syncParticipantGenders(db)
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
		"wall_animation_style":           "POLAROID_PILE",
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

func official2027RundownItems() []models.RundownItem {
	day1 := "Sabtu, 2 Januari 2027"
	day2 := "Minggu, 3 Januari 2027"
	dcDay := "Kemeja Elok Corp + bawahan krem (selain jeans)"
	dcNight := "Jersey baseball, bawahan bebas"

	return []models.RundownItem{
		// 1. PAGI (07.15 – 12.10) — PEMBUKAAN
		{DayLabel: day1, BlockName: "Pembukaan", StartTime: "07.15", EndTime: "07.30", DurationMins: 15, Title: "Persiapan meja registrasi", PublicTitle: "", PICLabel: "Ariyanto / Zidhan / Adinda · LO: Semua", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Pembukaan", StartTime: "07.30", EndTime: "08.00", DurationMins: 30, Title: "Presensi GajiHub dan pembagian ATK", PublicTitle: "Presensi GajiHub dan pembagian ATK", PICLabel: "Adinda", DressCode: dcDay, IsPublic: true, IsActive: true},
		{DayLabel: day1, BlockName: "Pembukaan", StartTime: "08.00", EndTime: "08.05", DurationMins: 5, Title: "Penempatan peserta dan penutupan presensi serta pembagian ATK", PublicTitle: "Penempatan peserta dan penutupan presensi serta pembagian ATK", PICLabel: "Adinda / Zidhan / Tri / Ariyanto · LO: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan", StartTime: "08.05", EndTime: "08.10", DurationMins: 5, Title: "Pembukaan oleh MC", PublicTitle: "Pembukaan oleh MC", PICLabel: "Tri · LO: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan", StartTime: "08.10", EndTime: "08.16", DurationMins: 6, Title: "Indonesia Raya · 3 stanza", PublicTitle: "Indonesia Raya · 3 stanza", PICLabel: "Dea dan Zidhan · LO: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan", StartTime: "08.16", EndTime: "08.21", DurationMins: 5, Title: "Jingle Elok", PublicTitle: "Jingle Elok", PICLabel: "Dea / Zidhan · LO: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan", StartTime: "08.21", EndTime: "08.28", DurationMins: 7, Title: "PVMV", PublicTitle: "PVMV", PICLabel: "Dicka / Tri / Zidhan · LO: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan", StartTime: "08.28", EndTime: "08.38", DurationMins: 10, Title: "Sambutan Direktur", PublicTitle: "Sambutan Direktur", PICLabel: "Bang Yusuf · LO: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan", StartTime: "08.38", EndTime: "08.45", DurationMins: 7, Title: "Pembacaan doa", PublicTitle: "Pembacaan doa", PICLabel: "Ardian Nasution · LO: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan", StartTime: "08.45", EndTime: "08.50", DurationMins: 5, Title: "Penutupan sesi formal", PublicTitle: "Penutupan sesi formal", PICLabel: "Tri · LO: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan", StartTime: "08.50", EndTime: "09.00", DurationMins: 10, Title: "Foto bersama pagi", PublicTitle: "Foto bersama pagi", PICLabel: "Adinda / Andra", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembukaan", StartTime: "09.00", EndTime: "09.15", DurationMins: 15, Title: "Coffee break I", PublicTitle: "Coffee break I", PICLabel: "Melisa / Adinda / ASTON", DressCode: dcDay, IsPublic: true},

		// EVALUASI 2026 (09.15 – 12.10) — Direktur → MS → Operational → FHC
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "09.15", EndTime: "09.30", DurationMins: 15, Title: "Pemaparan Evaluasi 2026 Direktur", PublicTitle: "Pemaparan Evaluasi 2026 Direktur", PICLabel: "Bang Yusuf · LO: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "09.30", EndTime: "09.44", DurationMins: 14, Title: "Tanya jawab Evaluasi Direktur", PublicTitle: "Tanya jawab Evaluasi Direktur", PICLabel: "Melisa (moderator) / Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "09.44", EndTime: "09.47", DurationMins: 3, Title: "Transisi 3 menit", PublicTitle: "Transisi 3 menit", PICLabel: "Melisa / Zidhan / Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "09.47", EndTime: "10.02", DurationMins: 15, Title: "Pemaparan Evaluasi Marketing and Sales", PublicTitle: "Pemaparan Evaluasi Marketing and Sales", PICLabel: "Bang Pandi · LO: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "10.02", EndTime: "10.26", DurationMins: 24, Title: "Tanya jawab Evaluasi Marketing and Sales", PublicTitle: "Tanya jawab Evaluasi Marketing and Sales", PICLabel: "Melisa (moderator) / Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "10.26", EndTime: "10.29", DurationMins: 3, Title: "Transisi 3 menit", PublicTitle: "Transisi 3 menit", PICLabel: "Melisa / Zidhan / Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "10.29", EndTime: "10.44", DurationMins: 15, Title: "Pemaparan Evaluasi Operational", PublicTitle: "Pemaparan Evaluasi Operational", PICLabel: "Bang Dedy · LO: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "10.44", EndTime: "11.10", DurationMins: 26, Title: "Tanya jawab Evaluasi Operational", PublicTitle: "Tanya jawab Evaluasi Operational", PICLabel: "Melisa (moderator) / Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "11.10", EndTime: "11.13", DurationMins: 3, Title: "Transisi 3 menit", PublicTitle: "Transisi 3 menit", PICLabel: "Melisa / Zidhan / Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "11.13", EndTime: "11.28", DurationMins: 15, Title: "Pemaparan Evaluasi Finance and Human Capital (FHC)", PublicTitle: "Pemaparan Evaluasi Finance and Human Capital (FHC)", PICLabel: "Bang Sabirin · LO: Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "11.28", EndTime: "11.52", DurationMins: 24, Title: "Tanya jawab Evaluasi Finance and Human Capital (FHC)", PublicTitle: "Tanya jawab Evaluasi Finance and Human Capital (FHC)", PICLabel: "Melisa (moderator) / Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "11.52", EndTime: "11.55", DurationMins: 3, Title: "Transisi 3 menit", PublicTitle: "Transisi 3 menit", PICLabel: "Melisa / Zidhan / Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "11.55", EndTime: "12.00", DurationMins: 5, Title: "Penutupan sesi evaluasi", PublicTitle: "Penutupan sesi evaluasi", PICLabel: "Melisa / Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "12.00", EndTime: "12.10", DurationMins: 10, Title: "Pengarahan panitia", PublicTitle: "Pengarahan panitia", PICLabel: "Ariyanto / panitia inti", DressCode: dcDay, IsPublic: true},

		// ISHOMA (12.10 – 13.15)
		{DayLabel: day1, BlockName: "ISHOMA", StartTime: "12.10", EndTime: "12.40", DurationMins: 30, Title: "Perpindahan, wudu dan salat Zuhur", PublicTitle: "Perpindahan, wudu dan salat Zuhur", PICLabel: "LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "ISHOMA", StartTime: "12.40", EndTime: "13.10", DurationMins: 30, Title: "Makan siang", PublicTitle: "Makan siang", PICLabel: "LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "ISHOMA", StartTime: "13.10", EndTime: "13.15", DurationMins: 5, Title: "Pengondisian peserta kembali ke ruang rapat", PublicTitle: "Pengondisian peserta kembali ke ruang rapat", PICLabel: "Ariyanto / Adinda · LO: Ariyanto", DressCode: dcDay, IsPublic: true},

		// 2. SIANG (13.15 – 17.00) — ACTION PLAN 2027 & PELUNCURAN ELOK EXPANSION
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "13.15", EndTime: "13.20", DurationMins: 5, Title: "Pembukaan MC siang dan pengondisian peserta", PublicTitle: "Pembukaan MC siang dan pengondisian peserta", PICLabel: "Melisa / Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "13.20", EndTime: "13.35", DurationMins: 15, Title: "Ice breaking", PublicTitle: "Ice breaking", PICLabel: "Melisa / Bang Dedy · LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "13.35", EndTime: "13.55", DurationMins: 20, Title: "Peluncuran Elok Expansion", PublicTitle: "Peluncuran Elok Expansion", PICLabel: "Bang Yusuf · LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "13.55", EndTime: "14.55", DurationMins: 60, Title: "Action Plan 2027 Direktur", PublicTitle: "Action Plan 2027 Direktur", PICLabel: "Bang Yusuf · LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "14.55", EndTime: "14.57", DurationMins: 2, Title: "Buffer 2 menit · transisi", PublicTitle: "Buffer 2 menit · transisi", PICLabel: "Melisa / Zidhan / Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "14.57", EndTime: "15.22", DurationMins: 25, Title: "Action Plan Marketing and Sales", PublicTitle: "Action Plan Marketing and Sales", PICLabel: "Bang Pandi · LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "15.22", EndTime: "15.26", DurationMins: 4, Title: "Transisi dan buffer 4 menit", PublicTitle: "Transisi dan buffer 4 menit", PICLabel: "Melisa / Zidhan / Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "15.26", EndTime: "15.36", DurationMins: 10, Title: "Coffee Break 2", PublicTitle: "Coffee Break 2", PICLabel: "Ariyanto / ASTON", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "15.36", EndTime: "15.56", DurationMins: 20, Title: "Salat Asar", PublicTitle: "Salat Asar", PICLabel: "LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "15.56", EndTime: "16.01", DurationMins: 5, Title: "Pengondisian peserta setelah Asar", PublicTitle: "Pengondisian peserta setelah Asar", PICLabel: "LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "16.01", EndTime: "16.26", DurationMins: 25, Title: "Action Plan Operational", PublicTitle: "Action Plan Operational", PICLabel: "Bang Dedy · LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "16.26", EndTime: "16.28", DurationMins: 2, Title: "Buffer 2 menit · transisi", PublicTitle: "Buffer 2 menit · transisi", PICLabel: "Melisa / Zidhan / Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "16.28", EndTime: "16.53", DurationMins: 25, Title: "Action Plan Finance and Human Capital (FHC)", PublicTitle: "Action Plan Finance and Human Capital (FHC)", PICLabel: "Bang Sabirin · LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "16.53", EndTime: "16.55", DurationMins: 2, Title: "Buffer 2 menit · transisi", PublicTitle: "Buffer 2 menit · transisi", PICLabel: "Melisa / Zidhan / Adinda", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Action Plan 2027", StartTime: "16.55", EndTime: "17.00", DurationMins: 5, Title: "Penutupan sesi siang", PublicTitle: "Penutupan sesi siang", PICLabel: "Melisa / Adinda · LO: Ariyanto", DressCode: dcDay, IsPublic: true},

		// PEMBAGIAN KAMAR (17.00 – 17.15)
		{DayLabel: day1, BlockName: "Pembagian Kamar", StartTime: "17.00", EndTime: "17.10", DurationMins: 10, Title: "Pengumuman pasangan dan pembagian kunci", PublicTitle: "Pengumuman pasangan dan pembagian kunci", PICLabel: "Ariyanto / Zidhan · LO: Zidhan", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembagian Kamar", StartTime: "17.10", EndTime: "17.15", DurationMins: 5, Title: "Menuju kamar", PublicTitle: "Menuju kamar", PICLabel: "Ariyanto / Zidhan · LO: Zidhan", DressCode: dcDay, IsPublic: true},

		// 3. MALAM (17.15 – 20.00) — ISTIRAHAT & ISHOMA
		{DayLabel: day1, BlockName: "Istirahat & ISHOMA", StartTime: "17.15", EndTime: "17.50", DurationMins: 35, Title: "Istirahat di kamar", PublicTitle: "Istirahat di kamar", PICLabel: "LO: Zidhan", DressCode: "Ganti ke jersey baseball", IsPublic: true},
		{DayLabel: day1, BlockName: "Istirahat & ISHOMA", StartTime: "17.50", EndTime: "18.15", DurationMins: 25, Title: "Ganti pakaian dan menuju area salat", PublicTitle: "Ganti pakaian dan menuju area salat", PICLabel: "LO: Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Istirahat & ISHOMA", StartTime: "18.15", EndTime: "18.35", DurationMins: 20, Title: "Salat Magrib", PublicTitle: "Salat Magrib", PICLabel: "LO: Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Istirahat & ISHOMA", StartTime: "18.35", EndTime: "19.15", DurationMins: 40, Title: "Makan malam", PublicTitle: "Makan malam", PICLabel: "LO: Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Istirahat & ISHOMA", StartTime: "19.15", EndTime: "19.30", DurationMins: 15, Title: "Menuju tempat salat dan wudu", PublicTitle: "Menuju tempat salat dan wudu", PICLabel: "LO: Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Istirahat & ISHOMA", StartTime: "19.30", EndTime: "19.50", DurationMins: 20, Title: "Salat Isya", PublicTitle: "Salat Isya", PICLabel: "LO: Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Istirahat & ISHOMA", StartTime: "19.50", EndTime: "20.00", DurationMins: 10, Title: "Pengondisian peserta setelah Isya", PublicTitle: "Pengondisian peserta setelah Isya", PICLabel: "Ariyanto / Zidhan", DressCode: dcNight, IsPublic: true},

		// ELOK CELEBRATION NIGHT (20.00 – 20.33)
		{DayLabel: day1, BlockName: "Elok Celebration Night", StartTime: "20.00", EndTime: "20.03", DurationMins: 3, Title: "Pembukaan MC malam", PublicTitle: "Pembukaan MC malam", PICLabel: "Widi dan Acha", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Elok Celebration Night", StartTime: "20.03", EndTime: "20.13", DurationMins: 10, Title: "Penayangan video malam Marketing", PublicTitle: "Penayangan video malam Marketing", PICLabel: "Widi / Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Elok Celebration Night", StartTime: "20.13", EndTime: "20.15", DurationMins: 2, Title: "Transisi · serah mic untuk kuis", PublicTitle: "Transisi · serah mic untuk kuis", PICLabel: "Widi / Acha / Ariyanto / Zidhan", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Elok Celebration Night", StartTime: "20.15", EndTime: "20.27", DurationMins: 12, Title: "Kuis Annual Meeting", PublicTitle: "Kuis Annual Meeting", PICLabel: "Ariyanto / Zidhan / Adinda", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Elok Celebration Night", StartTime: "20.27", EndTime: "20.33", DurationMins: 6, Title: "Elok BRIGHT Anthem + transisi", PublicTitle: "Elok BRIGHT Anthem + transisi", PICLabel: "Widi / Acha / Bang Dedy / Zidhan", DressCode: dcNight, IsPublic: true},

		// PENGHARGAAN (20.33 – 21.33)
		{DayLabel: day1, BlockName: "Penghargaan", StartTime: "20.33", EndTime: "20.58", DurationMins: 25, Title: "Wisuda LDP Batch 1 + persiapan/transisi", PublicTitle: "Wisuda LDP Batch 1 + persiapan/transisi", PICLabel: "Widi / Acha / Bang Yusuf / Zidhan / Andra", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Penghargaan", StartTime: "20.58", EndTime: "21.05", DurationMins: 7, Title: "Awarding LDP + transisi", PublicTitle: "Awarding LDP + transisi", PICLabel: "Widi / Acha / Zidhan / Andra", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Penghargaan", StartTime: "21.05", EndTime: "21.12", DurationMins: 7, Title: "Apresiasi Trainer LDP + transisi", PublicTitle: "Apresiasi Trainer LDP + transisi", PICLabel: "Widi / Acha / Zidhan / Andra", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Penghargaan", StartTime: "21.12", EndTime: "21.33", DurationMins: 21, Title: "Awarding Karyawan + transisi", PublicTitle: "Awarding Karyawan + transisi", PICLabel: "Widi / Acha / Bang Yusuf / Bang Pandi / Bang Dedy / Bang Sabirin / Zidhan / Andra", DressCode: dcNight, IsPublic: true},

		// PENUTUP (21.33 – 22.17)
		{DayLabel: day1, BlockName: "Penutup", StartTime: "21.33", EndTime: "21.48", DurationMins: 15, Title: "Pengumuman bonus tahunan + transisi", PublicTitle: "Sesi manajemen", PICLabel: "Widi / Acha / Pandi / Dedy / Sabirin / Zidhan / Andra", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Penutup", StartTime: "21.48", EndTime: "21.55", DurationMins: 7, Title: "Foto bersama malam", PublicTitle: "Foto bersama malam", PICLabel: "Adinda / Andra", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Penutup", StartTime: "21.55", EndTime: "22.00", DurationMins: 5, Title: "Penutupan MC malam", PublicTitle: "Penutupan MC malam", PICLabel: "Widi dan Acha", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Pasca Sesi", StartTime: "22.00", EndTime: "22.17", DurationMins: 17, Title: "Pengamanan alat dan serah terima ruang (pascaacara)", PublicTitle: "", PICLabel: "Ariyanto / Zidhan / ASTON · LO: Panitia inti", DressCode: dcNight, IsPublic: false},

		// HARI KEDUA (Minggu, 3 Januari 2027)
		{DayLabel: day2, BlockName: "Hari Kedua", StartTime: "Pagi", EndTime: "Check-out", DurationMins: 0, Title: "Waktu bebas", PublicTitle: "Waktu bebas", PICLabel: "Peserta", DressCode: "Menyusul", IsPublic: true},
		{DayLabel: day2, BlockName: "Hari Kedua", StartTime: "Menyusul", EndTime: "Menyusul", DurationMins: 0, Title: "Pengembalian kunci dan check-out", PublicTitle: "Pengembalian kunci dan check-out", PICLabel: "Ariyanto / ASTON", DressCode: "Menyusul", IsPublic: true},
	}
}

func seedRundown(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM rundown_items`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	items := official2027RundownItems()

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
	// and U-Shape 32-seat Ballroom Seating (D01-D06 Manajemen, L01-L10 Kiri, R01-R09 Kanan, OP01 Operator Kanan, MC01 Standby Kiri, P01-P05 Panitia & Tamu)
	people := []struct {
		name, pType, arrival, div, role, notes, tableLbl, roomNum string
		kids                                                      int
	}{
		{"Yusuf", "TIM_ELOK", "PAGI", "Direksi", "Direktur", "Sambutan Pembukaan, Evaluasi 2026 & Action Plan 2027", "U-Shape Depan · D03", "01", 2},
		{"Meiza", "PENDAMPING", "PAGI", "Pendamping / Keluarga", "Pendamping Direktur", "Sekamar orang tua dengan 2 anak", "Area Keluarga & Tamu", "01", 0},

		{"Rd. Ahmad Sabirin", "TIM_ELOK", "PAGI", "FHC", "Manager Finance & Human Capital", "PIC Perusahaan & Koordinator Paparan FHC", "U-Shape Depan · D02", "02", 1},
		{"Ema", "PENDAMPING", "PAGI", "Pendamping / Keluarga", "Pendamping FHC", "Sekamar orang tua dengan 1 anak", "Area Keluarga & Tamu", "02", 0},

		{"Pandi Saputra", "TIM_ELOK", "PAGI", "Marketing & Sales", "Koordinator Marketing & Sales", "Koordinator Paparan M&S & Video Malam", "U-Shape Depan · D05", "03", 2},
		{"Iim", "PENDAMPING", "PAGI", "Pendamping / Keluarga", "Pendamping M&S", "Sekamar orang tua dengan 2 anak", "Area Keluarga & Tamu", "03", 0},

		{"M. Dedy Heriansyah", "TIM_ELOK", "PAGI", "Operational", "Koordinator Operational", "Koordinator Paparan Logistik, Produksi, Desainer & IT", "U-Shape Depan · D04", "04", 1},
		{"Yolla", "PENDAMPING", "SIANG", "Pendamping / Keluarga", "Pendamping Operational", "Hadir siang bersama anak", "Area Keluarga & Tamu", "04", 0},

		{"Panji Septiyan", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "U-Shape Kiri · L06", "05", 0},
		{"Faridah Khairunnisa", "TIM_ELOK", "PAGI", "FHC", "Tim Elok", "", "U-Shape Kanan · R01", "05", 0},

		{"Sukirman", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "U-Shape Kanan · R09", "06", 0},
		{"Istri Sukirman", "PENDAMPING", "SORE", "Pendamping / Keluarga", "Pendamping", "Rencana hadir sore", "Area Keluarga & Tamu", "06", 0},

		{"Gia Meilani", "TIM_ELOK", "PAGI", "FHC", "HC Supervisor", "Pemapar Sesi Human Capital", "U-Shape Depan · D01", "07", 0},
		{"Pasangan Gia", "PENDAMPING", "SORE", "Pendamping / Keluarga", "Pendamping HC", "Rencana hadir sore", "Area Keluarga & Tamu", "07", 0},

		{"Rohima", "TIM_ELOK", "PAGI", "Marketing & Sales", "Sales Supervisor", "Pemapar Sesi Marketing & Sales", "U-Shape Depan · D06", "08", 0},
		{"Yoga", "PENDAMPING", "PAGI", "Pendamping / Keluarga", "Pendamping M&S", "Jam hadir menyusul", "Area Keluarga & Tamu", "08", 0},

		{"Putri Faizah", "TIM_ELOK", "PAGI", "FHC", "Tim Elok", "", "U-Shape Kanan · R05", "09", 1},
		{"Azril", "PENDAMPING", "SIANG", "Pendamping / Keluarga", "Pendamping", "Hadir siang bersama anak", "Area Keluarga & Tamu", "09", 0},

		{"Ardian Nasution", "TIM_ELOK", "PAGI", "Operational", "Pembaca Doa", "Petugas Doa Pembukaan Pagi 08.35–08.40 WIB", "U-Shape Kanan · R08", "10", 0},
		{"Dicka Erlangga", "TIM_ELOK", "PAGI", "Operational", "Pembaca PVMV", "Pembaca PVMV resmi 08.20–08.25 WIB", "U-Shape Kiri · L07", "10", 0},

		{"Gilang Saputra Wilis", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "U-Shape Kiri · L08", "11", 0},
		{"Padel M. Rizki", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "U-Shape Kiri · L10", "11", 0},

		{"M. Adam Handika", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "U-Shape Kanan · R07", "12", 0},
		{"Rizky Muhammad Fajar", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "U-Shape Kiri · L09", "12", 0},

		{"Handika Syaputra", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "Kamar Trio (Twin + Extra Bed)", "U-Shape Kiri · L05", "13", 0},
		{"M. Zidhan Apriansyah", "TIM_ELOK", "PAGI", "Operational", "Panitia Inti — Operator & Teknis", "Operator, Website & LO Pembagian Kamar 17.05 WIB", "Meja Operator · OP01", "13", 0},
		{"Ariyanto", "TIM_ELOK", "PAGI", "FHC", "Panitia Inti — Koordinator Acara", "Koordinator Acara, ASTON & LO Siang", "Panitia & Tamu · P01", "13", 0},

		{"Sekar Rayhannisa", "TIM_ELOK", "PAGI", "Marketing & Sales", "Tim Elok", "", "U-Shape Kanan · R06", "14", 0},
		{"Shalsa Billa A.", "TIM_ELOK", "PAGI", "Marketing & Sales", "Tim Elok", "", "U-Shape Kiri · L04", "14", 0},

		{"Kiki", "TIM_ELOK", "PAGI", "Marketing & Sales", "Tim Elok", "Kamar Trio (Twin + Extra Bed)", "U-Shape Kiri · L03", "15", 0},
		{"Tri Yuniati", "TIM_ELOK", "PAGI", "Marketing & Sales", "MC Formal Pagi", "Petugas MC Formal Pembukaan 08.05–08.55 WIB (serah tugas ke Melisa 08.55)", "U-Shape Kiri · L01", "15", 0},
		{"Widi Sukmawati", "TIM_ELOK", "PAGI", "Operational", "MC Nonformal Malam", "Petugas MC Acara Malam 20.00–22.00 WIB (bersama Acha)", "U-Shape Kanan · R03", "15", 0},

		{"Melisa Mentari", "TIM_ELOK", "PAGI", "FHC", "MC Evaluasi & Siang", "Petugas MC Evaluasi & Siang 08.55–17.05 WIB", "U-Shape Kanan · R02", "16", 0},
		{"Dea Agustin", "TIM_ELOK", "PAGI", "FHC", "Dirigen", "Petugas Dirigen Indonesia Raya 3 Stanza 08.10–08.16 WIB", "U-Shape Kiri · L02", "16", 0},

		{"Adinda Salsabila", "TIM_ELOK", "PAGI", "FHC", "Panitia Inti — Timekeeper & Publikasi", "LO Pagi & Timekeeper Seluruh Sesi", "Panitia & Tamu · P02", "17", 0},
		{"Gendis Witagorit Saca Raca", "TIM_ELOK", "PAGI", "Marketing & Sales", "Tim Elok", "", "U-Shape Kanan · R04", "17", 0},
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
			CorrectOption: "D",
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

// DefaultBallroomSeats is the official U-Shape Ballroom chair count (32 kursi: 31 orang + 1 standby).
const DefaultBallroomSeats = 32

func official2027UShapePins() []models.VenuePin {
	return []models.VenuePin{
		{ID: "P_STAGE", Code: "PANGGUNG", Title: "Panggung & Podium", Sub: "Layar XPANSION & Podium Kiri", Zone: "Depan", TableLabel: "", X: 0.0, Y: 2.3, Z: -7.1},
		{ID: "P_MC", Code: "MC01", Title: "Standby MC", Sub: "MC01 · Sisi Kiri Depan", Zone: "Depan Kiri", TableLabel: "", X: -3.9, Y: 1.9, Z: -5.45},
		{ID: "P_OPR", Code: "OP01", Title: "Meja Operator & Equalizer", Sub: "OP01 Zidhan · Equalizer ASTON", Zone: "Depan Kanan", TableLabel: "Meja Operator · OP01", X: 2.6, Y: 1.9, Z: -5.45},
		{ID: "P_DEPAN", Code: "D1–D6", Title: "Baris Manajemen", Sub: "D01 Gia · D02 Sabirin · D03 Yusuf · D04 Dedy · D05 Pandi · D06 Rohima", Zone: "U-Shape Depan", TableLabel: "U-Shape Depan · D03", X: 0.0, Y: 1.9, Z: 4.35},
		{ID: "P_KIRI_A", Code: "L6–L10", Title: "Sayap Kiri Atas", Sub: "L06 Panji · L07 Dicka · L08 Gilang · L09 Fajar · L10 Padel", Zone: "Sayap Kiri", TableLabel: "U-Shape Kiri · L08", X: -3.15, Y: 1.9, Z: -2.4},
		{ID: "P_KIRI_B", Code: "L1–L5", Title: "Sayap Kiri Bawah", Sub: "L01 Tri · L02 Dea · L03 Kiki · L04 Shalsa · L05 Handika", Zone: "Sayap Kiri", TableLabel: "U-Shape Kiri · L03", X: -3.15, Y: 1.9, Z: 1.2},
		{ID: "P_KANAN_A", Code: "R6–R9", Title: "Sayap Kanan Atas", Sub: "R06 Sekar · R07 Adam · R08 Ardian · R09 Sukirman", Zone: "Sayap Kanan", TableLabel: "U-Shape Kanan · R08", X: 3.15, Y: 1.9, Z: -2.2},
		{ID: "P_KANAN_B", Code: "R1–R5", Title: "Sayap Kanan Bawah", Sub: "R01 Faridah · R02 Melisa · R03 Widi · R04 Gendis · R05 Putri", Zone: "Sayap Kanan", TableLabel: "U-Shape Kanan · R03", X: 3.15, Y: 1.9, Z: 1.2},
		{ID: "P_PANITIA", Code: "P1–P5", Title: "Panitia & Tamu", Sub: "P01 Ari · P02 Adinda · P03 Willy · P04 Tamu 1 · P05 Tamu 2", Zone: "Belakang", TableLabel: "Panitia & Tamu · P01", X: -1.1, Y: 1.9, Z: 6.8},
		{ID: "P_PINTU", Code: "PINTU", Title: "Pintu 1 & Pintu 2", Sub: "Akses Masuk Ballroom ASTON", Zone: "Sisi Kanan", TableLabel: "", X: 5.9, Y: 2.0, Z: -0.2},
	}
}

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
		pins := official2027UShapePins()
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
	// One-time upgrade: replace legacy templates with the 3 official 9:16 Xpansion 2027 PNG templates.
	_, _ = db.Exec(`DELETE FROM photobooth_templates WHERE slug = 'xpansion_official'`)
	if res, err := db.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES ('photobooth_v4_three_story_templates', 'true')`); err == nil {
		if n, _ := res.RowsAffected(); n > 0 {
			_, _ = db.Exec(`DELETE FROM photobooth_templates WHERE slug IN ('xpansion_strip3', 'xpansion_strip4', 'xpansion_grid2x2', 'xpansion_ig_story')`)
		}
	}

	templates := []struct {
		slug, name, subtitle, kind, scope, imgURL string
		isDef, sortOrder                          int
	}{
		{
			slug:      "xpansion_story_sky",
			name:      "Xpansion 2027 — Sky Cloud",
			subtitle:  "Bingkai Resmi ASTON Jambi · Awan Biru (9:16)",
			kind:      "CUSTOM_OVERLAY",
			scope:     "story1",
			imgURL:    "/photobooth/xpansion-story-sky.png",
			isDef:     1,
			sortOrder: 1,
		},
		{
			slug:      "xpansion_story_wave",
			name:      "Xpansion 2027 — Blue Wave",
			subtitle:  "Bingkai Resmi ASTON Jambi · Gelombang Biru (9:16)",
			kind:      "CUSTOM_OVERLAY",
			scope:     "story1",
			imgURL:    "/photobooth/xpansion-story-wave.png",
			isDef:     0,
			sortOrder: 2,
		},
		{
			slug:      "xpansion_story_ribbon",
			name:      "Xpansion 2027 — Purple Ribbon",
			subtitle:  "Bingkai Resmi ASTON Jambi · Pita Biru Ungu (9:16)",
			kind:      "CUSTOM_OVERLAY",
			scope:     "story1",
			imgURL:    "/photobooth/xpansion-story-ribbon.png",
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
		{
			slug:        "pengingat_5_menit",
			title:       "Pengingat 5 Menit",
			channel:     "SFX",
			category:    "Pengingat Waktu",
			fileURL:     "/audio/pengingat-5-menit.mp3",
			origName:    "Pengingat 5 Menit.mp3",
			hotkey:      "7",
			fileSize:    75903,
			durationSec: 3.1,
			loopInt:     0,
		},
		{
			slug:        "pengingat_3_menit",
			title:       "Pengingat 3 Menit",
			channel:     "SFX",
			category:    "Pengingat Waktu",
			fileURL:     "/audio/pengingat-3-menit.mp3",
			origName:    "Pengingat 3 Menit.mp3",
			hotkey:      "8",
			fileSize:    82800,
			durationSec: 3.39,
			loopInt:     0,
		},
		{
			slug:        "pengingat_1_menit",
			title:       "Pengingat 1 Menit",
			channel:     "SFX",
			category:    "Pengingat Waktu",
			fileURL:     "/audio/pengingat-1-menit.mp3",
			origName:    "Pengingat 1 Menit.mp3",
			hotkey:      "9",
			fileSize:    78411,
			durationSec: 3.19,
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
		defVol := 0.85
		fadeIn := 1.5
		fadeOut := 2.0
		if tr.channel == "SFX" {
			defVol = 1.0
			fadeIn = 0.0
			fadeOut = 0.2
		}
		if _, err := db.Exec(`
			INSERT INTO audio_tracks (
				title, channel, category, file_url, original_name, mime_type, file_size,
				duration_sec, trim_start_sec, trim_end_sec, default_vol, fade_in_sec, fade_out_sec,
				loop_enabled, playback_rate, hotkey
			) VALUES (?, ?, ?, ?, ?, 'audio/mpeg', ?, ?, 0, ?, ?, ?, ?, ?, 1.0, ?)`,
			tr.title, tr.channel, tr.category, tr.fileURL, tr.origName, tr.fileSize,
			tr.durationSec, tr.durationSec, defVol, fadeIn, fadeOut, tr.loopInt, tr.hotkey,
		); err != nil {
			return fmt.Errorf("seed audio track %s: %w", tr.slug, err)
		}
	}
	return nil
}

// migrateOfficial2027RundownAndSeating runs once on existing databases to apply
// the finalized 2-3 Jan 2027 Rundown, U-Shape 32-seat Ballroom map, and 01-17
// room grouping without touching attendance records, QR tokens, photos, or settings.
func migrateOfficial2027RundownAndSeating(db *sql.DB) error {
	res, err := db.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES ('official_2027_rundown_ushape_v3', 'true')`)
	if err != nil {
		return fmt.Errorf("mark official 2027 rundown/ushape migration: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil
	}

	// If this database was just freshly seeded with the final 32-seat U-Shape labels, nothing to migrate.
	var giaSeat string
	_ = db.QueryRow(`SELECT table_label FROM participants WHERE full_name = 'Gia Meilani'`).Scan(&giaSeat)
	var currentSeats int
	_ = db.QueryRow(`SELECT seat_capacity FROM venue_spaces WHERE name = 'Ballroom ASTON'`).Scan(&currentSeats)
	if giaSeat == "U-Shape Depan · D01" && currentSeats == DefaultBallroomSeats {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// 1. Refresh rundown_items with finalized official schedule
	if _, err := tx.Exec(`DELETE FROM rundown_items`); err != nil {
		return fmt.Errorf("clear legacy rundown: %w", err)
	}
	for idx, it := range official2027RundownItems() {
		activeInt, pubInt := 0, 0
		if it.IsActive {
			activeInt = 1
		}
		if it.IsPublic {
			pubInt = 1
		}
		if _, err := tx.Exec(`
			INSERT INTO rundown_items (day_label, block_name, start_time, end_time, duration_mins, title, public_title, pic_label, dress_code, is_public, sort_order, is_active)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			it.DayLabel, it.BlockName, it.StartTime, it.EndTime, it.DurationMins, it.Title, it.PublicTitle, it.PICLabel, it.DressCode, pubInt, idx+1, activeInt,
		); err != nil {
			return fmt.Errorf("migrate rundown item %d: %w", idx+1, err)
		}
	}

	// 2. Update participants' U-Shape 32-seat & grouped room number (preserving QR tokens & check-ins)
	seatAndRoom := map[string][2]string{
		"Yusuf":                      {"U-Shape Depan · D03", "01"},
		"Meiza":                      {"Area Keluarga & Tamu", "01"},
		"Rd. Ahmad Sabirin":          {"U-Shape Depan · D02", "02"},
		"Ema":                        {"Area Keluarga & Tamu", "02"},
		"Pandi Saputra":              {"U-Shape Depan · D05", "03"},
		"Iim":                        {"Area Keluarga & Tamu", "03"},
		"M. Dedy Heriansyah":         {"U-Shape Depan · D04", "04"},
		"Yolla":                      {"Area Keluarga & Tamu", "04"},
		"Panji Septiyan":             {"U-Shape Kiri · L06", "05"},
		"Faridah Khairunnisa":        {"U-Shape Kanan · R01", "05"},
		"Sukirman":                   {"U-Shape Kanan · R09", "06"},
		"Istri Sukirman":             {"Area Keluarga & Tamu", "06"},
		"Gia Meilani":                {"U-Shape Depan · D01", "07"},
		"Pasangan Gia":               {"Area Keluarga & Tamu", "07"},
		"Rohima":                     {"U-Shape Depan · D06", "08"},
		"Yoga":                       {"Area Keluarga & Tamu", "08"},
		"Putri Faizah":               {"U-Shape Kanan · R05", "09"},
		"Azril":                      {"Area Keluarga & Tamu", "09"},
		"Ardian Nasution":            {"U-Shape Kanan · R08", "10"},
		"Dicka Erlangga":             {"U-Shape Kiri · L07", "10"},
		"Gilang Saputra Wilis":       {"U-Shape Kiri · L08", "11"},
		"Padel M. Rizki":             {"U-Shape Kiri · L10", "11"},
		"M. Adam Handika":            {"U-Shape Kanan · R07", "12"},
		"Rizky Muhammad Fajar":       {"U-Shape Kiri · L09", "12"},
		"Handika Syaputra":           {"U-Shape Kiri · L05", "13"},
		"M. Zidhan Apriansyah":       {"Meja Operator · OP01", "13"},
		"Ariyanto":                   {"Panitia & Tamu · P01", "13"},
		"Sekar Rayhannisa":           {"U-Shape Kanan · R06", "14"},
		"Shalsa Billa A.":            {"U-Shape Kiri · L04", "14"},
		"Kiki":                       {"U-Shape Kiri · L03", "15"},
		"Tri Yuniati":                {"U-Shape Kiri · L01", "15"},
		"Widi Sukmawati":             {"U-Shape Kanan · R03", "15"},
		"Melisa Mentari":             {"U-Shape Kanan · R02", "16"},
		"Dea Agustin":                {"U-Shape Kiri · L02", "16"},
		"Adinda Salsabila":           {"Panitia & Tamu · P02", "17"},
		"Gendis Witagorit Saca Raca": {"U-Shape Kanan · R04", "17"},
	}
	for name, sr := range seatAndRoom {
		if _, err := tx.Exec(`UPDATE participants SET table_label = ?, room_number = ? WHERE full_name = ?`, sr[0], sr[1], name); err != nil {
			return fmt.Errorf("migrate seat/room %s: %w", name, err)
		}
	}

	// 3. Sync room_handovers bed types & children counts for rooms 06-14
	rhSpecs := []struct {
		num, bed string
		kids     int
	}{
		{"06", "Single Bed", 0},
		{"07", "Single Bed", 0},
		{"08", "Single Bed", 0},
		{"09", "Single Bed", 1},
		{"10", "Twin Bed", 0},
		{"11", "Twin Bed", 0},
		{"12", "Twin Bed", 0},
		{"13", "Twin + Extra Bed", 0},
		{"14", "Twin Bed", 0},
	}
	for _, r := range rhSpecs {
		if _, err := tx.Exec(`UPDATE room_handovers SET bed_type = ?, children_count = ? WHERE room_number = ?`, r.bed, r.kids, r.num); err != nil {
			return fmt.Errorf("migrate room_handover %s: %w", r.num, err)
		}
	}

	// 4. Update default Ballroom ASTON space to 32-seat U-Shape with updated zone pins
	pinsJSON, _ := json.Marshal(official2027UShapePins())
	if _, err := tx.Exec(`UPDATE venue_spaces SET layout_type = 'ushape', seat_capacity = ?, pins_json = ? WHERE name = 'Ballroom ASTON'`, DefaultBallroomSeats, string(pinsJSON)); err != nil {
		return fmt.Errorf("migrate Ballroom ASTON space: %w", err)
	}

	return tx.Commit()
}

// migrateOfficial2027RundownV4 upgrades existing databases once to the latest
// RD Panitia & RD Peserta sheet (72 items: 09:00 Coffee Break I, Pemaparan + Tanya Jawab
// + Transisi 3m, Pengarahan Panitia 12:00, Peluncuran Elok Expansion 13:25, Buffer 2m).
func migrateOfficial2027RundownV4(db *sql.DB) error {
	res, err := db.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES ('official_2027_rundown_v4_rd_panitia', 'true')`)
	if err != nil {
		return fmt.Errorf("mark rundown v4 migration: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil
	}

	var hasLatest int
	_ = db.QueryRow(`SELECT COUNT(*) FROM rundown_items WHERE start_time = '13.25' AND title = 'Peluncuran Elok Expansion'`).Scan(&hasLatest)
	if hasLatest > 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM rundown_items`); err != nil {
		return fmt.Errorf("clear rundown_items v4: %w", err)
	}
	for idx, it := range official2027RundownItems() {
		activeInt := 0
		if it.IsActive {
			activeInt = 1
		}
		pubInt := 0
		if it.IsPublic {
			pubInt = 1
		}
		if _, err := tx.Exec(`
			INSERT INTO rundown_items (day_label, block_name, start_time, end_time, duration_mins, title, public_title, pic_label, dress_code, is_public, sort_order, is_active)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			it.DayLabel, it.BlockName, it.StartTime, it.EndTime, it.DurationMins, it.Title, it.PublicTitle, it.PICLabel, it.DressCode, pubInt, idx+1, activeInt,
		); err != nil {
			return fmt.Errorf("insert rundown v4 item %d: %w", idx+1, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// migrateOfficial2027RundownV5 upgrades existing databases once to the finalized
// 2 Jan 2027 RD Panitia & RD Peserta sheet (MS -> Operational -> FHC order,
// 13:20 Ice Breaking 15m, 13:35 Launching, 13:55 AP Direktur 60m, 25m dept APs,
// 17:00 Kunci Kamar, 20:00-22:00 Malam with 15m Bonus Tahunan & 7m Foto Malam).
func migrateOfficial2027RundownV5(db *sql.DB) error {
	res, err := db.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES ('official_2027_rundown_v5_final', 'true')`)
	if err != nil {
		return fmt.Errorf("mark rundown v5 migration: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM rundown_items`); err != nil {
		return fmt.Errorf("clear rundown_items v5: %w", err)
	}
	for idx, it := range official2027RundownItems() {
		activeInt := 0
		if it.IsActive {
			activeInt = 1
		}
		pubInt := 0
		if it.IsPublic {
			pubInt = 1
		}
		if _, err := tx.Exec(`
			INSERT INTO rundown_items (day_label, block_name, start_time, end_time, duration_mins, title, public_title, pic_label, dress_code, is_public, sort_order, is_active)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			it.DayLabel, it.BlockName, it.StartTime, it.EndTime, it.DurationMins, it.Title, it.PublicTitle, it.PICLabel, it.DressCode, pubInt, idx+1, activeInt,
		); err != nil {
			return fmt.Errorf("insert rundown v5 item %d: %w", idx+1, err)
		}
	}

	// Keep built-in Quiz #2 answer aligned with new MS -> Operational -> FHC order
	_, _ = tx.Exec(`
		UPDATE quiz_questions
		SET correct_option = 'D'
		WHERE question_text LIKE '%urutan pemaparan tiga area manajemen%' AND option_d LIKE '%Operational%FHC%'
	`)

	return tx.Commit()
}

// migrateWallPolaroidPileDefault switches existing DBs still on the legacy
// grid default (MORPH_ZOOM) to the scattered Polaroid pile mode (POLAROID_PILE).
func migrateWallPolaroidPileDefault(db *sql.DB) error {
	res, err := db.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES ('wall_default_polaroid_pile_v1', 'true')`)
	if err != nil {
		return fmt.Errorf("mark wall polaroid pile migration: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil
	}
	_, err = db.Exec(`UPDATE event_settings SET value = 'POLAROID_PILE' WHERE key = 'wall_animation_style' AND value = 'MORPH_ZOOM'`)
	return err
}

// syncParticipantGenders backfills gender ('L' | 'P') for known official participants
// and seeds default Starting Kit dresscode settings if missing.
func syncParticipantGenders(db *sql.DB) error {
	defaults := map[string]string{
		"dresscode_default_outfit": "pagi",
		"dresscode_day":            "Kemeja Elok Corp Navy lengan panjang + bawahan krem (Perempuan: jilbab krem menutup dada & rok/rokcel panjang krem)",
		"dresscode_night":          "Jersey Baseball Elok + celana/rok panjang krem (Perempuan: manset lengan putih & jilbab krem menutup dada)",
		"dresscode_sunday":         "Kasual santai & sepatu nyaman",
	}
	for k, v := range defaults {
		_, _ = db.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES (?, ?)`, k, v)
	}

	var migrated string
	_ = db.QueryRow(`SELECT value FROM event_settings WHERE key = 'participant_gender_seeded_v1'`).Scan(&migrated)
	if migrated == "true" {
		return nil
	}

	femaleNames := []string{
		"Meiza",
		"Ema",
		"Iim",
		"Yolla",
		"Faridah Khairunnisa",
		"Istri Sukirman",
		"Gia Meilani",
		"Rohima",
		"Putri Faizah",
		"Sekar Rayhannisa",
		"Shalsa Billa A.",
		"Kiki",
		"Tri Yuniati",
		"Widi Sukmawati",
		"Melisa Mentari",
		"Dea Agustin",
		"Adinda Salsabila",
		"Gendis Witagorit Saca Raca",
	}
	for _, name := range femaleNames {
		if _, err := db.Exec(`UPDATE participants SET gender = 'P' WHERE full_name = ?`, name); err != nil {
			return fmt.Errorf("seed gender %s: %w", name, err)
		}
	}
	_, _ = db.Exec(`INSERT INTO event_settings (key, value) VALUES ('participant_gender_seeded_v1', 'true')
		ON CONFLICT(key) DO UPDATE SET value = 'true'`)
	return nil
}
