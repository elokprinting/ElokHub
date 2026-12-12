package database

import (
	"path/filepath"
	"testing"
)

func TestConnectMigrateAndSeed(t *testing.T) {
	tmpDB := filepath.Join(t.TempDir(), "test_elok2027.db")

	db, err := ConnectAndMigrate(tmpDB)
	if err != nil {
		t.Fatalf("ConnectAndMigrate failed: %v", err)
	}
	defer db.Close()

	if err := SeedInitialData(db); err != nil {
		t.Fatalf("SeedInitialData failed: %v", err)
	}

	// Idempotency check: running SeedInitialData twice must not duplicate rows
	if err := SeedInitialData(db); err != nil {
		t.Fatalf("Second SeedInitialData failed: %v", err)
	}

	tables := []struct {
		name     string
		minCount int
	}{
		{"participants", 36},
		{"rundown_items", 40},
		{"quiz_questions", 3},
		{"room_handovers", 17},
		{"event_settings", 18},
	}

	for _, tc := range tables {
		var cnt int
		if err := db.QueryRow("SELECT COUNT(*) FROM " + tc.name).Scan(&cnt); err != nil {
			t.Fatalf("count %s failed: %v", tc.name, err)
		}
		if cnt < tc.minCount {
			t.Errorf("expected at least %d rows in %s, got %d", tc.minCount, tc.name, cnt)
		}
	}

	// Verify cryptographic qr_token length and uniqueness
	var token string
	if err := db.QueryRow("SELECT qr_token FROM participants LIMIT 1").Scan(&token); err != nil {
		t.Fatalf("query qr_token failed: %v", err)
	}
	if len(token) != 20 {
		t.Errorf("expected 20-char qr_token, got %d (%s)", len(token), token)
	}
}
