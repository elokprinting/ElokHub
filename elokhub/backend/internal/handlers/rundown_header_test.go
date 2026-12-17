package handlers

import "testing"

func TestRundownHeaderKey(t *testing.T) {
	cases := map[string]string{
		// Built-in template headers
		"Hari":           "day",
		"Jam Mulai":      "start",
		"Jam Selesai":    "end",
		"Durasi (Menit)": "dur",
		"Judul Kegiatan": "title",
		"Judul Publik":   "public",
		"PIC":            "pic",
		"Dress Code":     "dress",
		// Headers that used to be misread via substring matching
		"Agenda":        "title",
		"Nama Agenda":   "title",
		"Topic":         "",
		"End Time":      "end",
		"Start":         "start",
		"Day / Tanggal": "day",
		"Speaker":       "pic",
		"Public Title":  "public",
		"Keterangan":    "",
	}
	for header, want := range cases {
		if got := rundownHeaderKey(header); got != want {
			t.Errorf("rundownHeaderKey(%q) = %q, want %q", header, got, want)
		}
	}
}
