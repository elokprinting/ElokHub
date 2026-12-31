package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func ConnectAndMigrate(dbPath string) (*sql.DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// Single writer friendliness + WAL concurrency for SQLite
	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA wal_autocheckpoint = 200;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA synchronous = NORMAL;",
		"PRAGMA foreign_keys = ON;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("exec pragma %s: %w", p, err)
		}
	}
	_, _ = db.Exec("PRAGMA wal_checkpoint(TRUNCATE);")

	if err := runMigrations(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

func runMigrations(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS participants (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		qr_token TEXT UNIQUE NOT NULL,
		full_name TEXT NOT NULL,
		gender TEXT NOT NULL DEFAULT 'L',
		participant_type TEXT NOT NULL DEFAULT 'TIM_ELOK',
		arrival_slot TEXT NOT NULL DEFAULT 'PAGI',
		division TEXT NOT NULL,
		role_title TEXT NOT NULL DEFAULT '',
		committee_notes TEXT NOT NULL DEFAULT '',
		table_label TEXT NOT NULL DEFAULT '',
		hall_name TEXT NOT NULL DEFAULT '',
		hall_floor TEXT NOT NULL DEFAULT '',
		room_number TEXT NOT NULL DEFAULT '',
		room_floor TEXT NOT NULL DEFAULT '',
		room_notes TEXT NOT NULL DEFAULT '',
		children_count INTEGER NOT NULL DEFAULT 0,
		is_staying INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS attendances (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		participant_id INTEGER NOT NULL,
		session_code TEXT NOT NULL,
		checked_in_at DATETIME NOT NULL,
		method TEXT NOT NULL,
		checked_by TEXT NOT NULL DEFAULT '',
		UNIQUE(participant_id, session_code),
		FOREIGN KEY(participant_id) REFERENCES participants(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS room_handovers (
		room_number TEXT PRIMARY KEY,
		physical_room_number TEXT NOT NULL DEFAULT '',
		bed_type TEXT NOT NULL DEFAULT 'Twin Bed',
		children_count INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'WAITING',
		picked_up_by_name TEXT NOT NULL DEFAULT '',
		picked_up_at DATETIME NULL,
		returned_by_name TEXT NOT NULL DEFAULT '',
		returned_at DATETIME NULL,
		notes TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS rundown_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		day_label TEXT NOT NULL,
		block_name TEXT NOT NULL,
		start_time TEXT NOT NULL,
		end_time TEXT NOT NULL,
		duration_mins INTEGER NOT NULL DEFAULT 0,
		title TEXT NOT NULL,
		public_title TEXT NOT NULL DEFAULT '',
		pic_label TEXT NOT NULL DEFAULT '',
		dress_code TEXT NOT NULL DEFAULT '',
		is_public INTEGER NOT NULL DEFAULT 1,
		sort_order INTEGER NOT NULL,
		is_active INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS photos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		file_name TEXT NOT NULL,
		source_type TEXT NOT NULL DEFAULT 'INSTAN_CAMERA',
		participant_id INTEGER NULL,
		uploader_name TEXT NOT NULL DEFAULT 'Panitia',
		uploader_division TEXT NOT NULL DEFAULT '',
		caption TEXT NOT NULL DEFAULT '',
		category TEXT NOT NULL DEFAULT 'Momen Acara',
		is_featured INTEGER NOT NULL DEFAULT 0,
		is_approved INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(participant_id) REFERENCES participants(id) ON DELETE SET NULL
	);

	CREATE TABLE IF NOT EXISTS photo_reactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_id INTEGER NOT NULL,
		participant_id INTEGER NOT NULL,
		emoji TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(photo_id, participant_id),
		FOREIGN KEY(photo_id) REFERENCES photos(id) ON DELETE CASCADE,
		FOREIGN KEY(participant_id) REFERENCES participants(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS participant_notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		participant_id INTEGER NOT NULL,
		note_type TEXT NOT NULL,
		session_ref TEXT NOT NULL DEFAULT '',
		content TEXT NOT NULL,
		show_on_wall INTEGER NOT NULL DEFAULT 1,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(participant_id) REFERENCES participants(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS quiz_questions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sort_order INTEGER NOT NULL,
		question_text TEXT NOT NULL,
		option_a TEXT NOT NULL,
		option_b TEXT NOT NULL,
		option_c TEXT NOT NULL,
		option_d TEXT NOT NULL,
		correct_option TEXT NOT NULL,
		time_limit_sec INTEGER NOT NULL DEFAULT 20,
		points_base INTEGER NOT NULL DEFAULT 500
	);

	CREATE TABLE IF NOT EXISTS quiz_answers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		question_id INTEGER NOT NULL,
		participant_id INTEGER NOT NULL,
		selected_option TEXT NOT NULL,
		is_correct INTEGER NOT NULL DEFAULT 0,
		response_ms INTEGER NOT NULL DEFAULT 0,
		score_awarded INTEGER NOT NULL DEFAULT 0,
		answered_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(question_id, participant_id),
		FOREIGN KEY(question_id) REFERENCES quiz_questions(id) ON DELETE CASCADE,
		FOREIGN KEY(participant_id) REFERENCES participants(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS event_settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS materials (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'Materi Paparan',
		description TEXT NOT NULL DEFAULT '',
		item_type TEXT NOT NULL DEFAULT 'FILE',
		file_name TEXT NOT NULL DEFAULT '',
		original_name TEXT NOT NULL DEFAULT '',
		mime_type TEXT NOT NULL DEFAULT '',
		file_size INTEGER NOT NULL DEFAULT 0,
		external_url TEXT NOT NULL DEFAULT '',
		is_public INTEGER NOT NULL DEFAULT 1,
		uploaded_by TEXT NOT NULL DEFAULT 'Panitia',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS ppt_decks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		original_name TEXT NOT NULL,
		slide_count INTEGER NOT NULL DEFAULT 0,
		folder_name TEXT NOT NULL DEFAULT '',
		uploaded_by TEXT NOT NULL DEFAULT 'Operator',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS ppt_slides (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		deck_id INTEGER NOT NULL,
		slide_number INTEGER NOT NULL,
		badge TEXT NOT NULL DEFAULT '',
		title TEXT NOT NULL DEFAULT '',
		subtitle TEXT NOT NULL DEFAULT '',
		bullets_json TEXT NOT NULL DEFAULT '[]',
		notes TEXT NOT NULL DEFAULT '',
		image_url TEXT NOT NULL DEFAULT '',
		layout_hint TEXT NOT NULL DEFAULT 'CONTENT',
		FOREIGN KEY(deck_id) REFERENCES ppt_decks(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS acara_checklists (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		category TEXT NOT NULL DEFAULT 'Perlengkapan Acara',
		title TEXT NOT NULL,
		pic_name TEXT NOT NULL DEFAULT 'Panitia',
		due_date TEXT NOT NULL DEFAULT '',
		is_done INTEGER NOT NULL DEFAULT 0,
		notes TEXT NOT NULL DEFAULT '',
		sort_order INTEGER NOT NULL DEFAULT 0,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS venue_spaces (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		source_type TEXT NOT NULL DEFAULT 'TEMPLATE',
		layout_type TEXT NOT NULL DEFAULT 'ushape',
		seat_capacity INTEGER NOT NULL DEFAULT 28,
		floor_label TEXT NOT NULL DEFAULT 'Lantai 2',
		model_url TEXT NOT NULL DEFAULT '',
		photo_url TEXT NOT NULL DEFAULT '',
		pins_json TEXT NOT NULL DEFAULT '[]',
		kit_items_json TEXT NOT NULL DEFAULT '[]',
		is_active INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS audio_tracks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		channel TEXT NOT NULL DEFAULT 'BGM',
		category TEXT NOT NULL DEFAULT 'Umum',
		file_url TEXT NOT NULL,
		original_name TEXT NOT NULL DEFAULT '',
		mime_type TEXT NOT NULL DEFAULT '',
		file_size INTEGER NOT NULL DEFAULT 0,
		duration_sec REAL NOT NULL DEFAULT 0,
		trim_start_sec REAL NOT NULL DEFAULT 0,
		trim_end_sec REAL NOT NULL DEFAULT 0,
		default_vol REAL NOT NULL DEFAULT 0.85,
		fade_in_sec REAL NOT NULL DEFAULT 1.5,
		fade_out_sec REAL NOT NULL DEFAULT 2.0,
		loop_enabled INTEGER NOT NULL DEFAULT 1,
		playback_rate REAL NOT NULL DEFAULT 1.0,
		hotkey TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS stage_videos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		file_url TEXT NOT NULL,
		original_name TEXT NOT NULL DEFAULT '',
		mime_type TEXT NOT NULL DEFAULT '',
		file_size INTEGER NOT NULL DEFAULT 0,
		duration_sec REAL NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS push_subscriptions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		endpoint TEXT NOT NULL UNIQUE,
		p256dh TEXT NOT NULL,
		auth TEXT NOT NULL,
		participant_id INTEGER NOT NULL DEFAULT 0,
		qr_token TEXT NOT NULL DEFAULT '',
		user_agent TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS push_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		body TEXT NOT NULL,
		target_type TEXT NOT NULL DEFAULT 'ALL',
		target_value TEXT NOT NULL DEFAULT '',
		target_label TEXT NOT NULL DEFAULT '',
		sent_by TEXT NOT NULL DEFAULT 'Panitia',
		push_total INTEGER NOT NULL DEFAULT 0,
		push_delivered INTEGER NOT NULL DEFAULT 0,
		push_failed INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS photobooth_templates (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		slug TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL,
		subtitle TEXT NOT NULL DEFAULT '',
		kind TEXT NOT NULL DEFAULT 'CUSTOM_OVERLAY',
		layout_scope TEXT NOT NULL DEFAULT 'ALL',
		image_url TEXT NOT NULL DEFAULT '',
		border_start TEXT NOT NULL DEFAULT '#B51ED8',
		border_end TEXT NOT NULL DEFAULT '#38BDF8',
		is_active INTEGER NOT NULL DEFAULT 1,
		is_default INTEGER NOT NULL DEFAULT 0,
		sort_order INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}

	// Idempotent column migrations for existing databases
	alters := [][3]string{
		{"participants", "participant_type", "TEXT NOT NULL DEFAULT 'TIM_ELOK'"},
		{"participants", "arrival_slot", "TEXT NOT NULL DEFAULT 'PAGI'"},
		{"participants", "children_count", "INTEGER NOT NULL DEFAULT 0"},
		{"room_handovers", "physical_room_number", "TEXT NOT NULL DEFAULT ''"},
		{"room_handovers", "bed_type", "TEXT NOT NULL DEFAULT 'Twin Bed'"},
		{"room_handovers", "children_count", "INTEGER NOT NULL DEFAULT 0"},
		{"rundown_items", "public_title", "TEXT NOT NULL DEFAULT ''"},
		{"rundown_items", "is_public", "INTEGER NOT NULL DEFAULT 1"},
		{"rundown_items", "exec_status", "TEXT NOT NULL DEFAULT 'PENDING'"},
		{"rundown_items", "actual_start", "TEXT NOT NULL DEFAULT ''"},
		{"rundown_items", "actual_end", "TEXT NOT NULL DEFAULT ''"},
		{"rundown_items", "committee_note", "TEXT NOT NULL DEFAULT ''"},
		{"ppt_decks", "theme_bg_url", "TEXT NOT NULL DEFAULT ''"},
		{"ppt_decks", "theme_accent", "TEXT NOT NULL DEFAULT ''"},
		// Soft delete ("Sampah"): trashed photos are hidden everywhere but the file is kept.
		{"photos", "deleted_at", "TEXT NOT NULL DEFAULT ''"},
		{"photos", "deleted_by", "TEXT NOT NULL DEFAULT ''"},
	}

	// device_bound_at marks that a participant's qr_token has been handed to a
	// device. Once set, the name can no longer be claimed from the public name list.
	hadDeviceBound, err := hasColumn(db, "participants", "device_bound_at")
	if err != nil {
		return err
	}
	alters = append(alters, [3]string{"participants", "device_bound_at", "TEXT NOT NULL DEFAULT ''"})

	for _, a := range alters {
		if err := ensureColumn(db, a[0], a[1], a[2]); err != nil {
			return err
		}
	}

	// Always ensure new columns exist on existing SQLite files
	if err := ensureColumn(db, "participants", "gender", "TEXT NOT NULL DEFAULT 'L'"); err != nil {
		return err
	}
	if !hadDeviceBound {
		// One-time backfill for existing databases: a participant who already
		// self-checked-in has a device holding their token, so lock the name.
		if _, err := db.Exec(`
			UPDATE participants
			SET device_bound_at = (
				SELECT MIN(a.checked_in_at) FROM attendances a
				WHERE a.participant_id = participants.id AND a.method IN ('SELF_QR', 'UNIQUE_QR')
			)
			WHERE device_bound_at = ''
			  AND EXISTS (
				SELECT 1 FROM attendances a
				WHERE a.participant_id = participants.id AND a.method IN ('SELF_QR', 'UNIQUE_QR')
			  )`); err != nil {
			return fmt.Errorf("backfill device_bound_at: %w", err)
		}
	}
	return nil
}

func hasColumn(db *sql.DB, table, col string) (bool, error) {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return false, fmt.Errorf("pragma table_info %s: %w", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt interface{}
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil && name == col {
			return true, nil
		}
	}
	return false, rows.Err()
}

func ensureColumn(db *sql.DB, table, col, def string) error {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return fmt.Errorf("pragma table_info %s: %w", table, err)
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt interface{}
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			if name == col {
				return nil
			}
		}
	}
	_ = rows.Close()

	_, err = db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, col, def))
	if err != nil {
		return fmt.Errorf("alter table %s add %s: %w", table, col, err)
	}
	return nil
}

// EnsureJWTSecret returns a persistent JWT signing key stored in SQLite so admin
// sessions survive server restarts when JWT_SECRET is not explicitly configured.
func EnsureJWTSecret(db *sql.DB, fallbackSecret string) (string, error) {
	_, err := db.Exec(`INSERT OR IGNORE INTO event_settings (key, value) VALUES ('system_jwt_secret', ?)`, fallbackSecret)
	if err != nil {
		return fallbackSecret, fmt.Errorf("store jwt secret: %w", err)
	}
	var stored string
	if err := db.QueryRow(`SELECT value FROM event_settings WHERE key = 'system_jwt_secret'`).Scan(&stored); err != nil {
		return fallbackSecret, fmt.Errorf("read jwt secret: %w", err)
	}
	if stored != "" {
		return stored, nil
	}
	return fallbackSecret, nil
}
