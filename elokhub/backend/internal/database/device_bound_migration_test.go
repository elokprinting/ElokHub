package database

import (
	"path/filepath"
	"testing"
)

// A database created before device_bound_at existed: participants who already
// self-checked-in must come out locked, the rest unlocked.
func TestDeviceBoundBackfillForExistingDatabase(t *testing.T) {
	db, err := ConnectAndMigrate(filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatalf("ConnectAndMigrate: %v", err)
	}
	defer db.Close()
	if err := SeedInitialData(db); err != nil {
		t.Fatalf("seed: %v", err)
	}

	var selfID, manualID, noneID int64
	rows, err := db.Query(`SELECT id FROM participants ORDER BY id LIMIT 3`)
	if err != nil {
		t.Fatalf("select participants: %v", err)
	}
	ids := []*int64{&selfID, &manualID, &noneID}
	for i := 0; rows.Next(); i++ {
		_ = rows.Scan(ids[i])
	}
	rows.Close()

	mustExec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	mustExec(`INSERT INTO attendances (participant_id, session_code, checked_in_at, method) VALUES (?, 'MORNING', '2027-01-02 07:40:00', 'SELF_QR')`, selfID)
	mustExec(`INSERT INTO attendances (participant_id, session_code, checked_in_at, method) VALUES (?, 'MORNING', '2027-01-02 07:45:00', 'MANUAL_LO')`, manualID)
	// Simulate the old schema, then migrate again.
	mustExec(`ALTER TABLE participants DROP COLUMN device_bound_at`)
	if err := runMigrations(db); err != nil {
		t.Fatalf("runMigrations on legacy schema: %v", err)
	}

	bound := func(id int64) string {
		var v string
		if err := db.QueryRow(`SELECT device_bound_at FROM participants WHERE id = ?`, id).Scan(&v); err != nil {
			t.Fatalf("read device_bound_at: %v", err)
		}
		return v
	}
	if got := bound(selfID); got != "2027-01-02 07:40:00" {
		t.Errorf("self-checked-in participant: device_bound_at=%q", got)
	}
	if got := bound(manualID); got != "" {
		t.Errorf("LO-marked participant should stay claimable, got %q", got)
	}
	if got := bound(noneID); got != "" {
		t.Errorf("absent participant should stay claimable, got %q", got)
	}

	// Running migrations again must not touch anything.
	mustExec(`UPDATE participants SET device_bound_at = '' WHERE id = ?`, selfID)
	if err := runMigrations(db); err != nil {
		t.Fatalf("second runMigrations: %v", err)
	}
	if got := bound(selfID); got != "" {
		t.Errorf("backfill re-ran on an already-migrated database")
	}
}
