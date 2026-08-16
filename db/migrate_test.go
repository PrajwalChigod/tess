package db

import (
	"database/sql"
	"testing"
)

// openMigrated returns a fresh in-memory database with all migrations applied.
func openMigrated(t *testing.T) *sql.DB {
	t.Helper()

	conn, err := Open(InMemoryDSN)
	if err != nil {
		t.Fatalf("Open(%q) returned error: %v", InMemoryDSN, err)
	}
	t.Cleanup(func() { conn.Close() })

	if err := Migrate(conn); err != nil {
		t.Fatalf("Migrate() returned error: %v", err)
	}

	return conn
}

func TestMigrateCreatesExpectedTables(t *testing.T) {
	conn := openMigrated(t)

	want := []string{"sessions", "windows", "panes", "tags", "session_tags", "schema_migrations"}
	for _, table := range want {
		var name string
		err := conn.QueryRow(
			"SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?", table,
		).Scan(&name)
		if err != nil {
			t.Errorf("table %q not found after Migrate(): %v", table, err)
		}
	}
}

func TestMigrateRecordsVersion(t *testing.T) {
	conn := openMigrated(t)

	var version int
	var name string
	err := conn.QueryRow("SELECT version, name FROM schema_migrations WHERE version = 1").Scan(&version, &name)
	if err != nil {
		t.Fatalf("query schema_migrations: %v", err)
	}

	if version != 1 || name != "init" {
		t.Errorf("schema_migrations row = (version=%d, name=%q), want (1, \"init\")", version, name)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	conn := openMigrated(t)

	// Calling Migrate again on an already-migrated DB must not error and
	// must not re-apply (or duplicate-record) migration 1.
	if err := Migrate(conn); err != nil {
		t.Fatalf("second Migrate() call returned error: %v", err)
	}

	var count int
	if err := conn.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = 1").Scan(&count); err != nil {
		t.Fatalf("count schema_migrations rows: %v", err)
	}
	if count != 1 {
		t.Errorf("schema_migrations has %d rows for version 1, want 1", count)
	}
}

func TestForeignKeyCascadeDeletesSession(t *testing.T) {
	conn := openMigrated(t)

	mustExec(t, conn, "INSERT INTO sessions (id, name) VALUES (1, 'work')")
	mustExec(t, conn, "INSERT INTO windows (id, session_id, window_index) VALUES (1, 1, 0)")
	mustExec(t, conn, "INSERT INTO panes (id, window_id, pane_index) VALUES (1, 1, 0)")
	mustExec(t, conn, "INSERT INTO tags (id, name) VALUES (1, 'backend')")
	mustExec(t, conn, "INSERT INTO session_tags (session_id, tag_id) VALUES (1, 1)")

	mustExec(t, conn, "DELETE FROM sessions WHERE id = 1")

	for _, q := range []string{
		"SELECT COUNT(*) FROM windows WHERE session_id = 1",
		"SELECT COUNT(*) FROM panes WHERE window_id = 1",
		"SELECT COUNT(*) FROM session_tags WHERE session_id = 1",
	} {
		var count int
		if err := conn.QueryRow(q).Scan(&count); err != nil {
			t.Fatalf("query %q: %v", q, err)
		}
		if count != 0 {
			t.Errorf("query %q = %d rows, want 0 after cascading delete", q, count)
		}
	}

	// The tag itself is not session-owned and must survive.
	var tagCount int
	if err := conn.QueryRow("SELECT COUNT(*) FROM tags WHERE id = 1").Scan(&tagCount); err != nil {
		t.Fatalf("query tags: %v", err)
	}
	if tagCount != 1 {
		t.Errorf("tags row was deleted by session cascade, want it to survive")
	}
}

func TestUniqueConstraints(t *testing.T) {
	tests := []struct {
		name  string
		setup []string
		stmt  string
	}{
		{
			name:  "duplicate session name",
			setup: []string{"INSERT INTO sessions (id, name) VALUES (1, 'work')"},
			stmt:  "INSERT INTO sessions (id, name) VALUES (2, 'work')",
		},
		{
			name: "duplicate window_index within a session",
			setup: []string{
				"INSERT INTO sessions (id, name) VALUES (1, 'work')",
				"INSERT INTO windows (id, session_id, window_index) VALUES (1, 1, 0)",
			},
			stmt: "INSERT INTO windows (id, session_id, window_index) VALUES (2, 1, 0)",
		},
		{
			name: "duplicate pane_index within a window",
			setup: []string{
				"INSERT INTO sessions (id, name) VALUES (1, 'work')",
				"INSERT INTO windows (id, session_id, window_index) VALUES (1, 1, 0)",
				"INSERT INTO panes (id, window_id, pane_index) VALUES (1, 1, 0)",
			},
			stmt: "INSERT INTO panes (id, window_id, pane_index) VALUES (2, 1, 0)",
		},
		{
			name:  "duplicate tag name",
			setup: []string{"INSERT INTO tags (id, name) VALUES (1, 'backend')"},
			stmt:  "INSERT INTO tags (id, name) VALUES (2, 'backend')",
		},
		{
			name: "duplicate session_tags pair",
			setup: []string{
				"INSERT INTO sessions (id, name) VALUES (1, 'work')",
				"INSERT INTO tags (id, name) VALUES (1, 'backend')",
				"INSERT INTO session_tags (session_id, tag_id) VALUES (1, 1)",
			},
			stmt: "INSERT INTO session_tags (session_id, tag_id) VALUES (1, 1)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := openMigrated(t)

			for _, stmt := range tt.setup {
				mustExec(t, conn, stmt)
			}

			if _, err := conn.Exec(tt.stmt); err == nil {
				t.Errorf("Exec(%q): expected a uniqueness violation, got nil error", tt.stmt)
			}
		})
	}
}

func TestParseMigrationFilename(t *testing.T) {
	tests := []struct {
		filename    string
		wantVersion int
		wantName    string
		wantErr     bool
	}{
		{filename: "0001_init.sql", wantVersion: 1, wantName: "init"},
		{filename: "0002_add_snapshots.sql", wantVersion: 2, wantName: "add_snapshots"},
		{filename: "init.sql", wantErr: true},      // missing version_name separator
		{filename: "abcd_init.sql", wantErr: true}, // non-numeric version
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			version, name, err := parseMigrationFilename(tt.filename)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseMigrationFilename(%q): expected error, got nil", tt.filename)
				}
				return
			}

			if err != nil {
				t.Fatalf("parseMigrationFilename(%q) returned error: %v", tt.filename, err)
			}
			if version != tt.wantVersion || name != tt.wantName {
				t.Errorf("parseMigrationFilename(%q) = (%d, %q), want (%d, %q)",
					tt.filename, version, name, tt.wantVersion, tt.wantName)
			}
		})
	}
}

func mustExec(t *testing.T, conn *sql.DB, stmt string) {
	t.Helper()
	if _, err := conn.Exec(stmt); err != nil {
		t.Fatalf("Exec(%q) returned error: %v", stmt, err)
	}
}
