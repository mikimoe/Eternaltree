package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"eternaltree-ps/config"
)

type Store struct {
	db *sql.DB
}

func Open() (*Store, error) {
	if err := os.MkdirAll(config.DataDir, 0755); err != nil {
		return nil, fmt.Errorf("mkdir data: %w", err)
	}
	dsn := filepath.ToSlash(config.DBPath) + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    account TEXT UNIQUE NOT NULL,
    password TEXT DEFAULT '',
    mobile TEXT DEFAULT '',
    mail TEXT DEFAULT '',
    nickname TEXT DEFAULT '',
    is_real_name INTEGER DEFAULT 0,
    birthday TEXT DEFAULT '',
    buid TEXT DEFAULT '',
    is_bind_buid INTEGER DEFAULT 0,
    is_bind_mobile INTEGER DEFAULT 0,
    is_bind_mail INTEGER DEFAULT 0,
    is_bind_psw INTEGER DEFAULT 0,
    create_time INTEGER DEFAULT 0
);
CREATE TABLE IF NOT EXISTS tokens (
    access_token TEXT PRIMARY KEY,
    uid INTEGER NOT NULL,
    account TEXT NOT NULL,
    expire_time INTEGER NOT NULL,
    access_key TEXT DEFAULT ''
);
CREATE TABLE IF NOT EXISTS codes (
    code_token TEXT PRIMARY KEY,
    account TEXT NOT NULL,
    op INTEGER DEFAULT 0,
    code TEXT NOT NULL,
    expire_time INTEGER NOT NULL
);
DELETE FROM tokens WHERE expire_time < strftime('%s','now');
DELETE FROM codes WHERE expire_time < strftime('%s','now');
`
	_, err := s.db.Exec(schema)
	if err != nil {
		return err
	}
	if err := s.migrateGame(); err != nil {
		return err
	}
	// users.id AUTOINCREMENT start at 1337 (seq=1336 → next id=1337)
	_, err = s.db.Exec(
		`INSERT OR IGNORE INTO sqlite_sequence (name, seq) VALUES ('users', 1336);
		 UPDATE sqlite_sequence SET seq = MAX(seq, 1336) WHERE name = 'users';`)
	return err
}
