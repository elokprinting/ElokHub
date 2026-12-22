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
	return nil
}

func seedSettings(db *sql.DB) error {
	timerJSON, _ := json.Marshal(models.TimerState{
		Status:       "STOPPED",
		SessionTitle: "Pembukaan, Yel-Yel BRIGHT & Foto Bersama",
		PICLabel:     "MC Formal: Tri · Timekeeper: Adinda",
		DurationSec:  1200,
		RemainingSec: 1200,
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
		{Name: "Adinda", Role: "LO Pagi & Timekeeper", Phone: "628117444342"},
		{Name: "Ariyanto", Role: "Koordinator Acara & LO Siang", Phone: "628117444342"},
		{Name: "Zidhan", Role: "Operator & LO Pembagian Kamar / Malam", Phone: "628117444342"},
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
		"checkout_info":                  "Minggu, 3 Januari 2027 — Free-Q-Me Time s.d. Check-Out",
		"dresscode_day":                  "Kemeja Elok Corp + Bawahan Krem (selain jeans)",
		"dresscode_night":                "Baseball Jersey + Bawahan menyesuaikan",
		"yel_yel_lyrics":                 yelYelText,
		"checkin_enabled":                "true",
		"active_checkin_session":         "MORNING",
		"checkin_qr_rotate_minutes":      "15",
		"room_reveal_enabled":             "false",
		"allow_participant_photo_upload":  "true",
		"allow_audience_wall_spotlight":   "true",
		"wall_source_mode":                "ALL",
		"wall_animation_style":            "MORPH_ZOOM",
		"wall_interval_sec":               "6",
		"wall_grid_limit":                 "8",
		"live_announcement":               "Selamat datang di Annual Meeting Elok 2027! Silakan pilih nama Anda untuk presensi sebelum pukul 08.00 WIB.",
		"gdrive_documentation_url":       "https://drive.google.com/drive/folders/1ANQSFxLP0w_LDdsui-sjJ96Qbq9uO2VX",
		"timer_state_json":               string(timerJSON),
		"quiz_state_json":                string(quizJSON),
		"stage_state_json":               string(stageJSON),
		"contacts_json":                  string(contactsJSON),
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
		{DayLabel: day1, BlockName: "Kedatangan & Pembukaan", StartTime: "07.15", EndTime: "07.30", DurationMins: 15, Title: "Panitia Hadir & Siapkan Meja Kehadiran", PublicTitle: "", PICLabel: "Panitia Inti", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Kedatangan & Pembukaan", StartTime: "07.30", EndTime: "08.00", DurationMins: 30, Title: "Kedatangan, Presensi GajiHub & Pembagian ATK", PublicTitle: "Kedatangan & Presensi Peserta (Maks. 08.00 WIB)", PICLabel: "LO: Adinda", DressCode: dcDay, IsPublic: true, IsActive: true},
		{DayLabel: day1, BlockName: "Kedatangan & Pembukaan", StartTime: "08.00", EndTime: "08.10", DurationMins: 10, Title: "Arahkan Peserta ke Kursi & Cek Audio", PublicTitle: "Persiapan Pembukaan & Penempatan Tempat Duduk", PICLabel: "LO: Adinda · Operator: Zidhan", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Kedatangan & Pembukaan", StartTime: "08.10", EndTime: "08.20", DurationMins: 10, Title: "Pembukaan MC, Jingle Elok & Yel-Yel BRIGHT", PublicTitle: "Pembukaan, Jingle Elok & Yel-Yel BRIGHT", PICLabel: "MC: Tri · Dirigen: Dea · Doa: Ardian", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Kedatangan & Pembukaan", StartTime: "08.20", EndTime: "08.25", DurationMins: 5, Title: "Sambutan Pembukaan", PublicTitle: "Sambutan Pembukaan Direktur", PICLabel: "Bang Yusuf", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Kedatangan & Pembukaan", StartTime: "08.25", EndTime: "08.30", DurationMins: 5, Title: "Foto Bersama Sesi Pagi", PublicTitle: "Foto Bersama Sesi Pagi", PICLabel: "Adinda & FG Andra", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Coffee Break 1", StartTime: "08.30", EndTime: "09.00", DurationMins: 30, Title: "Coffee Break 1", PublicTitle: "Coffee Break Pagi", PICLabel: "LO: Adinda", DressCode: dcDay, IsPublic: true},

		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "09.00", EndTime: "09.35", DurationMins: 35, Title: "Pencapaian & Evaluasi 2026 — Direktur", PublicTitle: "Evaluasi 2026: Direktur", PICLabel: "Bang Yusuf", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "09.35", EndTime: "09.55", DurationMins: 20, Title: "Paparan Evaluasi: Marketing & Sales", PublicTitle: "Evaluasi 2026: Marketing & Sales", PICLabel: "Bang Pandi & Kak Rohima", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "09.55", EndTime: "10.10", DurationMins: 15, Title: "Pembahasan Evaluasi: Marketing & Sales", PublicTitle: "Diskusi Evaluasi: Marketing & Sales", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "10.10", EndTime: "10.30", DurationMins: 20, Title: "Paparan Evaluasi: Finance & Human Capital (FHC)", PublicTitle: "Evaluasi 2026: Finance & Human Capital", PICLabel: "Bang Sabirin & Kak Gia", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "10.30", EndTime: "10.45", DurationMins: 15, Title: "Pembahasan Evaluasi: Finance & Human Capital (FHC)", PublicTitle: "Diskusi Evaluasi: FHC", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "10.45", EndTime: "11.15", DurationMins: 30, Title: "Paparan Evaluasi: Operational", PublicTitle: "Evaluasi 2026: Operational", PICLabel: "Bang Dedy (Logistik, Produksi, Desainer, IT)", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "11.15", EndTime: "11.35", DurationMins: 20, Title: "Pembahasan Evaluasi: Operational", PublicTitle: "Diskusi Evaluasi: Operational", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Evaluasi 2026", StartTime: "11.35", EndTime: "12.00", DurationMins: 25, Title: "Pembahasan Lintas Departemen & Penutupan Pagi", PublicTitle: "Pembahasan Lintas Departemen", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: true},

		{DayLabel: day1, BlockName: "Jeda Siang", StartTime: "12.00", EndTime: "13.00", DurationMins: 60, Title: "Jeda Makan Siang & Salat Zuhur", PublicTitle: "Makan Siang & Salat Zuhur", PICLabel: "LO: Ariyanto", DressCode: dcDay, IsPublic: true},

		{DayLabel: day1, BlockName: "Launching & Action Plan 2027", StartTime: "13.00", EndTime: "13.15", DurationMins: 15, Title: "Grand Launching Elok 2027 Xpansion", PublicTitle: "Grand Launching Elok 2027 Xpansion", PICLabel: "MC Siang: Melisa · Operator: Zidhan", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Launching & Action Plan 2027", StartTime: "13.15", EndTime: "13.30", DurationMins: 15, Title: "Action Plan 2027 — Direktur", PublicTitle: "Action Plan 2027: Direktur", PICLabel: "Bang Yusuf", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Launching & Action Plan 2027", StartTime: "13.30", EndTime: "13.55", DurationMins: 25, Title: "Paparan Action Plan: Marketing & Sales", PublicTitle: "Action Plan 2027: Marketing & Sales", PICLabel: "Bang Pandi & Kak Rohima", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Launching & Action Plan 2027", StartTime: "13.55", EndTime: "14.15", DurationMins: 20, Title: "Pembahasan Action Plan: Marketing & Sales", PublicTitle: "Diskusi Action Plan: M&S", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Launching & Action Plan 2027", StartTime: "14.15", EndTime: "14.40", DurationMins: 25, Title: "Paparan Action Plan: Finance & Human Capital (FHC)", PublicTitle: "Action Plan 2027: Finance & Human Capital", PICLabel: "Bang Sabirin & Kak Gia", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Launching & Action Plan 2027", StartTime: "14.40", EndTime: "15.00", DurationMins: 20, Title: "Pembahasan Action Plan: Finance & Human Capital (FHC)", PublicTitle: "Diskusi Action Plan: FHC", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Coffee Break 2", StartTime: "15.00", EndTime: "15.15", DurationMins: 15, Title: "Coffee Break 2", PublicTitle: "Coffee Break Sore", PICLabel: "LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Launching & Action Plan 2027", StartTime: "15.15", EndTime: "15.55", DurationMins: 40, Title: "Paparan Action Plan: Operational", PublicTitle: "Action Plan 2027: Operational", PICLabel: "Bang Dedy (Logistik, Produksi, Desainer, IT)", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Launching & Action Plan 2027", StartTime: "15.55", EndTime: "16.15", DurationMins: 20, Title: "Pembahasan Action Plan: Operational", PublicTitle: "Diskusi Action Plan: Operational", PICLabel: "Moderator · Timekeeper: Adinda", DressCode: dcDay, IsPublic: false},
		{DayLabel: day1, BlockName: "Ibadah", StartTime: "16.15", EndTime: "16.35", DurationMins: 20, Title: "Salat Asar", PublicTitle: "Jeda Salat Asar", PICLabel: "LO: Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Launching & Action Plan 2027", StartTime: "16.35", EndTime: "16.50", DurationMins: 15, Title: "Rangkuman Lintas Departemen & Penutupan Siang", PublicTitle: "Rangkuman & Penutupan Sesi Siang", PICLabel: "Melisa & Adinda", DressCode: dcDay, IsPublic: true},

		{DayLabel: day1, BlockName: "Pembagian Kamar & ISHOMA", StartTime: "16.50", EndTime: "17.00", DurationMins: 10, Title: "Pengumuman Pasangan & Penyerahan Kunci Kamar", PublicTitle: "Pembagian Pasangan & Kunci Kamar (Masuk Kamar 17.00)", PICLabel: "LO: Zidhan & Ariyanto", DressCode: dcDay, IsPublic: true},
		{DayLabel: day1, BlockName: "Pembagian Kamar & ISHOMA", StartTime: "17.00", EndTime: "18.30", DurationMins: 90, Title: "Istirahat di Kamar & Ganti Baseball Jersey", PublicTitle: "Istirahat di Kamar & Persiapan Malam", PICLabel: "LO: Zidhan", DressCode: "Ganti ke Baseball Jersey", IsPublic: true},
		{DayLabel: day1, BlockName: "Pembagian Kamar & ISHOMA", StartTime: "18.30", EndTime: "20.00", DurationMins: 90, Title: "Salat Magrib, Makan Malam & Salat Isya", PublicTitle: "Salat Magrib, Makan Malam & Salat Isya", PICLabel: "LO: Zidhan", DressCode: dcNight, IsPublic: true},

		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "20.00", EndTime: "20.05", DurationMins: 5, Title: "Pembukaan Malam & Yel-Yel BRIGHT", PublicTitle: "Pembukaan Acara Malam & Yel-Yel BRIGHT", PICLabel: "MC Malam: Widi & Partner", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "20.05", EndTime: "20.10", DurationMins: 5, Title: "Tayangan Video Spesial (Bang Pandi / Buffer)", PublicTitle: "", PICLabel: "Widi & Zidhan", DressCode: dcNight, IsPublic: false},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "20.10", EndTime: "20.40", DurationMins: 30, Title: "Prosesi Wisuda LDP Batch 1 & Penyerahan Sertifikat", PublicTitle: "Wisuda Leadership Development Program (LDP) Batch 1", PICLabel: "Peserta Wisuda LDP Batch 1", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "20.40", EndTime: "21.00", DurationMins: 20, Title: "Awarding LDP & Karyawan (termasuk Bingo)", PublicTitle: "Awarding LDP & Karyawan Terbaik", PICLabel: "Widi, Zidhan & Andra", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "21.00", EndTime: "21.15", DurationMins: 15, Title: "Games / Live Quiz Recall Annual Meeting", PublicTitle: "Games & Live Quiz Recall", PICLabel: "MC Malam & Operator", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "21.15", EndTime: "21.25", DurationMins: 10, Title: "Pengumuman & Pembagian Bonus Tahunan", PublicTitle: "", PICLabel: "Manajemen Elok (Kejutan Malam)", DressCode: dcNight, IsPublic: false},
		{DayLabel: day1, BlockName: "Exciting Night Event", StartTime: "21.25", EndTime: "21.40", DurationMins: 15, Title: "Foto Bersama Malam & Closing", PublicTitle: "Foto Bersama & Penutupan Acara Malam", PICLabel: "Adinda, FG Andra & MC", DressCode: dcNight, IsPublic: true},
		{DayLabel: day1, BlockName: "Pasca Sesi", StartTime: "21.40", EndTime: "22.00", DurationMins: 20, Title: "Pembersihan & Serah Terima Ruang Meeting", PublicTitle: "", PICLabel: "Panitia Inti", DressCode: dcNight, IsPublic: false},

		{DayLabel: day2, BlockName: "Hari Kedua", StartTime: "PAGI", EndTime: "CHECK-OUT", DurationMins: 0, Title: "Sarapan Pagi & Free-Q-Me Time", PublicTitle: "Free-Q-Me Time hingga Check-Out", PICLabel: "Waktu Bebas Peserta", DressCode: "Bebas & Sopan", IsPublic: true},
		{DayLabel: day2, BlockName: "Hari Kedua", StartTime: "CHECK-OUT", EndTime: "SELESAI", DurationMins: 0, Title: "Check-Out Hotel & Pengembalian Kunci Kamar", PublicTitle: "Check-Out & Pengembalian Kunci Kamar", PICLabel: "Koordinator: Ariyanto", DressCode: "Bebas & Sopan", IsPublic: true},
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
		{"01", "Single Bed", 2},
		{"02", "Single Bed", 1},
		{"03", "Single Bed", 2},
		{"04", "Single Bed", 1},
		{"05", "Single Bed", 0},
		{"06", "Twin Bed", 0},
		{"07", "Single Bed", 0},
		{"08", "Twin Bed", 0},
		{"09", "Twin Bed", 0},
		{"10", "Twin + Extra Bed", 0},
		{"11", "Twin Bed", 0},
		{"12", "Single Bed", 0},
		{"13", "Single Bed", 0},
		{"14", "Single Bed", 1},
		{"15", "Twin + Extra Bed", 0},
		{"16", "Twin Bed", 0},
		{"17", "Twin Bed", 0},
	}
	for _, r := range roomSpecs {
		if _, err := db.Exec(`INSERT OR IGNORE INTO room_handovers (room_number, bed_type, children_count, status) VALUES (?, ?, ?, 'WAITING')`, r.num, r.bedType, r.children); err != nil {
			return err
		}
	}

	// Exact 36 adults (28 Tim Elok + 8 Pendamping) across 17 rooms from Kontrol Panitia -> Referensi Peserta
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

		{"Ardian Nasution", "TIM_ELOK", "PAGI", "Operational", "Pembaca Doa", "Petugas Doa Pembukaan Pagi", "Meja Ops - 02", "06", 0},
		{"Dicka Erlangga", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "Meja Ops - 02", "06", 0},

		{"Sukirman", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "Meja Ops - 02", "07", 0},
		{"Istri Sukirman", "PENDAMPING", "SORE", "Pendamping / Keluarga", "Pendamping", "Rencana hadir sore", "Meja Ops - 02", "07", 0},

		{"Gilang Saputra Wilis", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "Meja Ops - 03", "08", 0},
		{"Padel M. Rizki", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "Meja Ops - 03", "08", 0},

		{"M. Adam Handika", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "Meja Ops - 03", "09", 0},
		{"Rizky Muhammad Fajar", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "", "Meja Ops - 03", "09", 0},

		{"Handika Syaputra", "TIM_ELOK", "PAGI", "Operational", "Tim Elok", "Kamar Trio (Twin + Extra Bed)", "Meja Ops - 04", "10", 0},
		{"M. Zidhan Apriansyah", "TIM_ELOK", "PAGI", "Operational", "Panitia Inti — Operator & Teknis", "Operator, Website & LO Pembagian Kamar 17.00", "Meja Operator", "10", 0},
		{"Ariyanto", "TIM_ELOK", "PAGI", "FHC", "Panitia Inti — Koordinator Acara", "Koordinator Acara, ASTON & LO Siang", "Meja Panitia / LO", "10", 0},

		{"Sekar Rayhannisa", "TIM_ELOK", "PAGI", "Marketing & Sales", "Tim Elok", "", "Meja M&S - 02", "11", 0},
		{"Shalsa Billa A.", "TIM_ELOK", "PAGI", "Marketing & Sales", "Tim Elok", "", "Meja M&S - 02", "11", 0},

		{"Gia Meilani", "TIM_ELOK", "PAGI", "FHC", "HC Supervisor", "Pemapar Sesi Human Capital", "Meja FHC - 01", "12", 0},
		{"Pasangan Gia", "PENDAMPING", "SORE", "Pendamping / Keluarga", "Pendamping HC", "Rencana hadir sore", "Meja FHC - 01", "12", 0},

		{"Rohima", "TIM_ELOK", "PAGI", "Marketing & Sales", "Sales Supervisor", "Pemapar Sesi Marketing & Sales", "Meja M&S - 01", "13", 0},
		{"Yoga", "PENDAMPING", "PAGI", "Pendamping / Keluarga", "Pendamping M&S", "Jam hadir menyusul", "Meja M&S - 01", "13", 0},

		{"Putri Faizah", "TIM_ELOK", "PAGI", "FHC", "Tim Elok", "", "Meja FHC - 02", "14", 1},
		{"Azril", "PENDAMPING", "SIANG", "Pendamping / Keluarga", "Pendamping", "Hadir siang bersama anak", "Meja FHC - 02", "14", 0},

		{"Kiki", "TIM_ELOK", "PAGI", "Marketing & Sales", "Tim Elok", "Kamar Trio (Twin + Extra Bed)", "Meja M&S - 02", "15", 0},
		{"Tri Yuniati", "TIM_ELOK", "PAGI", "Marketing & Sales", "MC Formal Pagi", "Petugas MC Formal Pembukaan 08.10 WIB", "Meja M&S - 02", "15", 0},
		{"Widi Sukmawati", "TIM_ELOK", "PAGI", "Operational", "MC Nonformal Malam", "Petugas MC Exciting Night Event 20.00 WIB", "Meja Ops - 04", "15", 0},

		{"Melisa Mentari", "TIM_ELOK", "PAGI", "FHC", "MC Nonformal Siang", "Petugas MC Sesi Siang 13.00 WIB", "Meja FHC - 02", "16", 0},
		{"Dea Agustin", "TIM_ELOK", "PAGI", "FHC", "Dirigen", "Petugas Dirigen Pembukaan Pagi", "Meja FHC - 02", "16", 0},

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
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'Lantai Kamar (Konfirmasi ASTON)', 'Ambil kunci melalui LO Zidhan pukul 16.50–17.00 WIB', ?, 1)`,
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
		{"Koordinasi ASTON", "Finalisasi denah ruangan, tata meja per divisi & waktu akses panitia", "Ariyanto", "19 Des 2026", "Pastikan akses persiapan pagi dan batas malam"},
		{"Koordinasi ASTON", "Konfirmasi mekanisme coffee break, lokasi buffet & penanda nama Elok", "Ariyanto", "19 Des 2026", ""},
		{"Koordinasi ASTON", "Konfirmasi waktu ambil 17 kunci kamar & lokasi penyimpanan barang", "Ariyanto & Kak Shakira", "19 Des 2026", ""},
		{"Koordinasi ASTON", "Izin pasang stiker pada stand banner hotel & cek lokasi salat", "Ariyanto", "19 Des 2026", ""},
		{"Keluarga & Kamar", "Finalisasi pasangan kamar (diupayakan jarang berinteraksi) & denah meja", "Ariyanto", "19 Des 2026", "Rahasiakan hingga pengumuman 17.00 WIB"},
		{"Keluarga & Kamar", "Konfirmasi akhir kehadiran keluarga/pendamping & suami Kak Rohima", "Ariyanto", "26 Des 2026", ""},
		{"Perlengkapan Acara", "Siapkan Bendera Elok, spanduk, stiker stand banner & penanda meja divisi", "Adinda & Tim", "26 Des 2026", "Target cetak selesai H-7"},
		{"Perlengkapan Acara", "Siapkan 36 set ATK peserta & Starter Pack di tiap meja divisi", "Adinda & LO", "31 Des 2026", "Sudah siap sebelum hari H"},
		{"Perlengkapan Acara", "Poster dress code, starter pack, & materi countdown H-3/H-2/H-1", "Adinda", "26 Des 2026", ""},
		{"Wisuda & Awarding", "Konfirmasi konsep, toga/kostum wisuda LDP Batch 1, sertifikat & tabung", "Ariyanto", "19 Des 2026", ""},
		{"Wisuda & Awarding", "Finalisasi nominasi awarding LDP/karyawan & hadiah awarding/games", "Ariyanto", "29 Des 2026", ""},
		{"Wisuda & Awarding", "Konfirmasi video acara malam Bang Pandi & pendamping MC malam Widi", "Ariyanto & Bang Pandi", "26 Des 2026", ""},
		{"Teknis & Gladi", "Konfirmasi booking, cakupan kerja & pelunasan fotografer Andra", "Adinda", "26 Des 2026", "ACC Rp500.000 foto + bonus video"},
		{"Teknis & Gladi", "Pengecekan sound system, audio, proyektor, OBS & opsi HT panitia", "Zidhan", "29 Des 2026", ""},
		{"Teknis & Gladi", "Pelaksanaan Gladi Petugas I (MC, Dirigen, Doa, Timekeeper, Operator)", "Ariyanto & Zidhan", "26 Des 2026", "Rentang 21–26 Desember"},
		{"Teknis & Gladi", "Pelaksanaan Gladi Petugas II & verifikasi seluruh hasil cetak ready", "Semua Petugas", "31 Des 2026", "H-2 sebelum acara"},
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
		{"Foto Bersama Sesi Pagi (Formasi Lengkap Tim Elok & Keluarga)", "FG Andra & Adinda", "2 Jan 2027 · 08.25", "Pastikan seluruh 36 peserta masuk frame"},
		{"Dokumentasi Pembukaan, Yel-Yel BRIGHT & Evaluasi 2026", "FG Andra", "2 Jan 2027 · 08.10", "Angle panggung, ekspresi peserta, & Direksi"},
		{"Momen Grand Launching Elok 2027 Xpansion & Paparan Divisi", "FG Andra", "2 Jan 2027 · 13.00", "Ambil foto + klip video pendek reveal"},
		{"Dokumentasi Prosesi Wisuda LDP Batch 1 & Penyerahan Sertifikat", "FG Andra", "2 Jan 2027 · 20.15", "Close-up penerima sertifikat, tabung & toga"},
		{"Dokumentasi Awarding LDP/Karyawan, Games & Bonus Tahunan", "FG Andra", "2 Jan 2027 · 20.40", "Ekspresi pemenang & keseruan quiz"},
		{"Publikasi Countdown H-3/H-2/H-1, Frame Live Report & Upload Drive Utama", "Adinda & Andra", "3 Jan 2027", "Sortir foto pilihan, unggah ke ElokHub & Google Drive"},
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
