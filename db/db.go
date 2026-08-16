// Package db owns the sqlite connection lifecycle for tess: resolving the
// on-disk database path, opening a configured *sql.DB, and applying schema
// migrations (see migrate.go and db/migrations/*.sql — the source of truth
// for the schema, mirroring the draft in misc/tess-prd.md §6).
package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // pure-Go sqlite driver, registers itself as "sqlite"
)

// driverName is the database/sql driver registered by modernc.org/sqlite.
const driverName = "sqlite"

// InMemoryDSN opens a private, non-shared in-memory database. Intended for
// tests: each call to Open(InMemoryDSN) gets its own isolated database.
const InMemoryDSN = ":memory:"

// DefaultPath returns the on-disk location of the tess database:
// ~/.local/share/tess/sessions.db (see misc/tess-prd.md §6). It creates the
// parent directory (mode 0o700) if it does not already exist, but does not
// create or touch the database file itself.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("db: resolve home directory: %w", err)
	}

	dir := filepath.Join(home, ".local", "share", "tess")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("db: create data directory %s: %w", dir, err)
	}

	return filepath.Join(dir, "sessions.db"), nil
}

// Open opens a sqlite database at dsn (a filesystem path, or InMemoryDSN)
// and applies tess's baseline pragmas:
//
//   - foreign_keys=ON      cascading deletes across sessions/windows/panes/snapshots
//   - journal_mode=WAL     concurrent readers don't block a writer (no-op for :memory:)
//   - busy_timeout=5000    retry on transient locks instead of failing immediately
//
// The caller owns the returned *sql.DB and must Close it.
func Open(dsn string) (*sql.DB, error) {
	conn, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("db: open %s: %w", dsn, err)
	}

	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("db: ping %s: %w", dsn, err)
	}

	if err := applyPragmas(conn); err != nil {
		conn.Close()
		return nil, err
	}

	return conn, nil
}

// OpenDefault opens the standard tess database at DefaultPath.
func OpenDefault() (*sql.DB, error) {
	path, err := DefaultPath()
	if err != nil {
		return nil, err
	}
	return Open(path)
}

func applyPragmas(conn *sql.DB) error {
	pragmas := []string{
		"PRAGMA foreign_keys = ON",
		"PRAGMA journal_mode = WAL",
		"PRAGMA busy_timeout = 5000",
	}

	for _, p := range pragmas {
		if _, err := conn.Exec(p); err != nil {
			return fmt.Errorf("db: apply %q: %w", p, err)
		}
	}

	return nil
}
