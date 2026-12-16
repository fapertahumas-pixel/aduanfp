package database

import (
	"database/sql"
	_ "embed"
	"fmt"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

// Open membuka koneksi database SQL murni (SQLite) dan menjalankan skema SQL.
func Open(dbPath string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka database SQL: %w", err)
	}
	db.SetMaxOpenConns(1) // SQLite optimal single writer

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("gagal ping database: %w", err)
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		return nil, fmt.Errorf("gagal eksekusi skema SQL: %w", err)
	}

	// Migrasi kolom tambahan yang aman untuk database existing
	migrations := []string{
		`ALTER TABLE complaints ADD COLUMN public_reporter_name TEXT DEFAULT ''`,
		`ALTER TABLE complaints ADD COLUMN public_reporter_nim TEXT DEFAULT ''`,
		`ALTER TABLE complaints ADD COLUMN public_reporter_phone TEXT DEFAULT ''`,
		`ALTER TABLE complaints ADD COLUMN photo_url TEXT DEFAULT ''`,
		`ALTER TABLE complaint_logs ADD COLUMN actor_label TEXT DEFAULT ''`,
		`ALTER TABLE complaints ADD COLUMN needs_part_replacement TEXT DEFAULT ''`,
		`ALTER TABLE complaints ADD COLUMN part_replacement_notes TEXT DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN whatsapp TEXT DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN employment_status TEXT DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN photo_url TEXT DEFAULT ''`,
	}
	for _, m := range migrations {
		_, _ = db.Exec(m) // abaikan jika kolom sudah ada
	}

	// Seed kategori status default (CS, P3K, PNS, dll.) jika belum ada
	defaultStatuses := []string{"CS", "P3K", "PNS", "Honorer", "Tendik Tetap", "Dosen Tetap", "Mahasiswa"}
	for _, st := range defaultStatuses {
		_, _ = db.Exec(`INSERT OR IGNORE INTO employment_statuses (name) VALUES (?)`, st)
	}

	return db, nil
}
