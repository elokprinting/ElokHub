package spreadsheet

import (
	"testing"
)

func TestBuildAndParseXLSXAndCSV(t *testing.T) {
	input := [][]string{
		{"Jam Mulai", "Jam Selesai", "Durasi (Menit)", "Judul Sesi"},
		{"07.30", "08.00", "30", "Kedatangan & Presensi"},
		{"08.00", "08.30", "30", "Pembukaan Acara"},
	}

	raw, err := BuildSimpleXLSX("Rundown", input)
	if err != nil {
		t.Fatalf("BuildSimpleXLSX failed: %v", err)
	}
	parsed, err := ParseTableFile("rundown.xlsx", raw)
	if err != nil {
		t.Fatalf("ParseTableFile xlsx failed: %v", err)
	}
	if len(parsed) != 3 || parsed[1][3] != "Kedatangan & Presensi" {
		t.Fatalf("unexpected xlsx parsed output: %#v", parsed)
	}

	csvRaw := []byte("Pertanyaan;Opsi A;Opsi B;Opsi C;Opsi D;Kunci;Durasi;Poin\nTema 2027?;XPANSION;GROWTH;SYNERGY;SCALE;A;20;500\n")
	csvRows, err := ParseTableFile("quiz.csv", csvRaw)
	if err != nil || len(csvRows) != 2 || csvRows[1][1] != "XPANSION" {
		t.Fatalf("unexpected csv parsed output: err=%v rows=%#v", err, csvRows)
	}
}
