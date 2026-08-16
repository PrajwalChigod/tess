package db

import (
	"path/filepath"
	"testing"
)

func TestOpenInMemory(t *testing.T) {
	conn, err := Open(InMemoryDSN)
	if err != nil {
		t.Fatalf("Open(%q) returned error: %v", InMemoryDSN, err)
	}
	t.Cleanup(func() { conn.Close() })

	if err := conn.Ping(); err != nil {
		t.Fatalf("Ping() returned error: %v", err)
	}
}

func TestOpenAppliesPragmas(t *testing.T) {
	conn, err := Open(InMemoryDSN)
	if err != nil {
		t.Fatalf("Open(%q) returned error: %v", InMemoryDSN, err)
	}
	t.Cleanup(func() { conn.Close() })

	var fk int
	if err := conn.QueryRow("PRAGMA foreign_keys").Scan(&fk); err != nil {
		t.Fatalf("query foreign_keys pragma: %v", err)
	}
	if fk != 1 {
		t.Errorf("foreign_keys = %d, want 1", fk)
	}

	var busyTimeout int
	if err := conn.QueryRow("PRAGMA busy_timeout").Scan(&busyTimeout); err != nil {
		t.Fatalf("query busy_timeout pragma: %v", err)
	}
	if busyTimeout != 5000 {
		t.Errorf("busy_timeout = %d, want 5000", busyTimeout)
	}
}

func TestOpenMissingParentDirFails(t *testing.T) {
	// sqlite cannot create intermediate directories for the DB file.
	path := filepath.Join(t.TempDir(), "missing-subdir", "sessions.db")

	_, err := Open(path)
	if err == nil {
		t.Fatalf("Open(%s) with missing parent dir: expected error, got nil", path)
	}
}

func TestOpenDefault(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	conn, err := OpenDefault()
	if err != nil {
		t.Fatalf("OpenDefault() returned error: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	if err := conn.Ping(); err != nil {
		t.Fatalf("Ping() returned error: %v", err)
	}
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	path, err := DefaultPath()
	if err != nil {
		t.Fatalf("DefaultPath() returned error: %v", err)
	}

	if filepath.Base(path) != "sessions.db" {
		t.Errorf("DefaultPath() = %s, want basename sessions.db", path)
	}

	wantDir := filepath.Join(filepath.Dir(path))
	if filepath.Base(wantDir) != "tess" {
		t.Errorf("DefaultPath() parent dir = %s, want basename tess", wantDir)
	}
}
