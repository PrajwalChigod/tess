package db

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

const migrationsDir = "migrations"

// migration is one parsed migrations/NNNN_name.sql file.
type migration struct {
	version int
	name    string
	sql     string
}

// Migrate brings conn's schema up to date by applying any migration in
// db/migrations/ not yet recorded in schema_migrations, in ascending
// version order. Each migration runs in its own transaction alongside the
// bookkeeping insert, so a failed migration leaves no partial schema
// change and no false "applied" record. Migrate is idempotent — calling
// it again after success (or after a prior no-op) applies nothing new.
func Migrate(conn *sql.DB) error {
	if err := ensureMigrationsTable(conn); err != nil {
		return err
	}

	migrations, err := loadMigrations()
	if err != nil {
		return err
	}

	applied, err := appliedVersions(conn)
	if err != nil {
		return err
	}

	for _, m := range migrations {
		if applied[m.version] {
			continue
		}
		if err := applyMigration(conn, m); err != nil {
			return err
		}
	}

	return nil
}

func ensureMigrationsTable(conn *sql.DB) error {
	const stmt = `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    INTEGER PRIMARY KEY,
			name       TEXT NOT NULL,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`

	if _, err := conn.Exec(stmt); err != nil {
		return fmt.Errorf("db: create schema_migrations table: %w", err)
	}

	return nil
}

// loadMigrations reads and parses every migrations/*.sql file embedded at
// build time, sorted by ascending version.
func loadMigrations() ([]migration, error) {
	entries, err := fs.ReadDir(migrationFiles, migrationsDir)
	if err != nil {
		return nil, fmt.Errorf("db: read migrations dir: %w", err)
	}

	migrations := make([]migration, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		version, name, err := parseMigrationFilename(entry.Name())
		if err != nil {
			return nil, err
		}

		data, err := migrationFiles.ReadFile(migrationsDir + "/" + entry.Name())
		if err != nil {
			return nil, fmt.Errorf("db: read migration %s: %w", entry.Name(), err)
		}

		migrations = append(migrations, migration{version: version, name: name, sql: string(data)})
	}

	sort.Slice(migrations, func(i, j int) bool { return migrations[i].version < migrations[j].version })

	return migrations, nil
}

// parseMigrationFilename splits "0001_init.sql" into version 1, name "init".
func parseMigrationFilename(filename string) (version int, name string, err error) {
	base := strings.TrimSuffix(filename, ".sql")

	prefix, rest, ok := strings.Cut(base, "_")
	if !ok {
		return 0, "", fmt.Errorf("db: migration filename %q missing version_name format", filename)
	}

	version, err = strconv.Atoi(prefix)
	if err != nil {
		return 0, "", fmt.Errorf("db: migration filename %q has non-numeric version: %w", filename, err)
	}

	return version, rest, nil
}

func appliedVersions(conn *sql.DB) (map[int]bool, error) {
	rows, err := conn.Query("SELECT version FROM schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("db: query schema_migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[int]bool)
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("db: scan schema_migrations row: %w", err)
		}
		applied[v] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db: iterate schema_migrations rows: %w", err)
	}

	return applied, nil
}

func applyMigration(conn *sql.DB, m migration) error {
	tx, err := conn.Begin()
	if err != nil {
		return fmt.Errorf("db: begin transaction for migration %04d_%s: %w", m.version, m.name, err)
	}
	defer func() { _ = tx.Rollback() }() // no-op once Commit succeeds

	if _, err := tx.Exec(m.sql); err != nil {
		return fmt.Errorf("db: apply migration %04d_%s: %w", m.version, m.name, err)
	}

	if _, err := tx.Exec(
		"INSERT INTO schema_migrations (version, name) VALUES (?, ?)",
		m.version, m.name,
	); err != nil {
		return fmt.Errorf("db: record migration %04d_%s: %w", m.version, m.name, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("db: commit migration %04d_%s: %w", m.version, m.name, err)
	}

	return nil
}
