package database

import (
	"path/filepath"
	"testing"
)

// Venue spaces still on the old 37-seat default move to 28 once; a capacity the
// committee chose themselves is kept, and the migration never runs twice.
func TestBallroomSeatDefaultMigration(t *testing.T) {
	db, err := ConnectAndMigrate(filepath.Join(t.TempDir(), "seats.db"))
	if err != nil {
		t.Fatalf("ConnectAndMigrate: %v", err)
	}
	defer db.Close()
	if err := SeedInitialData(db); err != nil {
		t.Fatalf("seed: %v", err)
	}

	seats := func(name string) int {
		t.Helper()
		var n int
		if err := db.QueryRow(`SELECT seat_capacity FROM venue_spaces WHERE name = ?`, name).Scan(&n); err != nil {
			t.Fatalf("select %s: %v", name, err)
		}
		return n
	}
	if got := seats("Ballroom ASTON"); got != DefaultBallroomSeats {
		t.Fatalf("fresh seed: seat_capacity = %d, want %d", got, DefaultBallroomSeats)
	}

	// Simulate a database seeded before the change.
	mustExec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	mustExec(`UPDATE venue_spaces SET seat_capacity = 37 WHERE name = 'Ballroom ASTON'`)
	mustExec(`INSERT INTO venue_spaces (name, layout_type, seat_capacity) VALUES ('Ruang Custom', 'round', 40)`)
	mustExec(`DELETE FROM event_settings WHERE key = 'venue_seat_default_28'`)

	if err := SeedInitialData(db); err != nil {
		t.Fatalf("reseed: %v", err)
	}
	if got := seats("Ballroom ASTON"); got != DefaultBallroomSeats {
		t.Fatalf("legacy default not migrated: seat_capacity = %d", got)
	}
	if got := seats("Ruang Custom"); got != 40 {
		t.Fatalf("custom capacity changed: %d", got)
	}

	// Committee later sets 37 on purpose: a restart must not undo it.
	mustExec(`UPDATE venue_spaces SET seat_capacity = 37 WHERE name = 'Ballroom ASTON'`)
	if err := SeedInitialData(db); err != nil {
		t.Fatalf("restart seed: %v", err)
	}
	if got := seats("Ballroom ASTON"); got != 37 {
		t.Fatalf("migration ran twice: seat_capacity = %d", got)
	}
}
