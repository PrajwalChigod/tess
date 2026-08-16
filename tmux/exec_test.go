package tmux

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// writeFakeTmux points PATH at a directory containing a fake "tmux"
// executable running the given shell script body, so tests exercise the
// real exec.Command plumbing without needing an actual tmux server. This
// is deliberately not the same thing as the real-tmux e2e suite (behind
// //go:build e2e per misc/tess-tests.md) — it never talks to a real tmux
// server, it only verifies tess's own argument passing / exit-code /
// stderr handling.
func writeFakeTmux(t *testing.T, script string) {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "tmux")
	content := "#!/bin/sh\n" + script + "\n"
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("write fake tmux script: %v", err)
	}
	t.Setenv("PATH", dir)
}

// writeFakeTmuxLoggingArgs is like writeFakeTmux, but the fake tmux logs
// its argv (one arg per line, so args containing spaces are unambiguous)
// to the returned path instead of doing anything else.
func writeFakeTmuxLoggingArgs(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	logPath := filepath.Join(dir, "args.log")
	script := "printf '%s\\n' \"$@\" > '" + logPath + "'\nexit 0\n"
	writeFakeTmux(t, script)

	return logPath
}

func readLoggedArgs(t *testing.T, logPath string) []string {
	t.Helper()

	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read args log: %v", err)
	}
	return strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
}

func TestNotInstalled(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // empty dir: no tmux binary to find

	c := New()

	if _, err := c.ListSessions(); !errors.Is(err, ErrTmuxNotInstalled) {
		t.Errorf("ListSessions() error = %v, want ErrTmuxNotInstalled", err)
	}
	if _, err := c.SessionExists("nvim"); !errors.Is(err, ErrTmuxNotInstalled) {
		t.Errorf("SessionExists() error = %v, want ErrTmuxNotInstalled", err)
	}
	if err := c.KillSession("nvim"); !errors.Is(err, ErrTmuxNotInstalled) {
		t.Errorf("KillSession() error = %v, want ErrTmuxNotInstalled", err)
	}
	if err := c.NewSession("nvim"); !errors.Is(err, ErrTmuxNotInstalled) {
		t.Errorf("NewSession() error = %v, want ErrTmuxNotInstalled", err)
	}
}

func TestListSessionsParsesRealOutput(t *testing.T) {
	writeFakeTmux(t, `printf 'nvim\nwork\n'; exit 0`)

	got, err := New().ListSessions()
	if err != nil {
		t.Fatalf("ListSessions() returned error: %v", err)
	}
	want := []Session{{Name: "nvim"}, {Name: "work"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ListSessions() = %#v, want %#v", got, want)
	}
}

func TestListSessionsNoServerRunning(t *testing.T) {
	writeFakeTmux(t, `echo "no server running on /tmp/tmux-0/default" >&2; exit 1`)

	got, err := New().ListSessions()
	if err != nil {
		t.Fatalf("ListSessions() returned error: %v", err)
	}
	if got != nil {
		t.Errorf("ListSessions() = %#v, want nil", got)
	}
}

func TestListWindowsParsesRealOutput(t *testing.T) {
	writeFakeTmux(t, `printf '0\tbash\t80x24,0,0,0\n1\tcode\t80x24,0,0[80x12,0,0,1,80x11,0,13,2]\n'; exit 0`)

	got, err := New().ListWindows("nvim")
	if err != nil {
		t.Fatalf("ListWindows() returned error: %v", err)
	}
	want := []Window{
		{Index: 0, Name: "bash", Layout: "80x24,0,0,0"},
		{Index: 1, Name: "code", Layout: "80x24,0,0[80x12,0,0,1,80x11,0,13,2]"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ListWindows() = %#v, want %#v", got, want)
	}
}

func TestListPanesParsesRealOutput(t *testing.T) {
	writeFakeTmux(t, `printf '0\t/home/you\tbash\n'; exit 0`)

	got, err := New().ListPanes("nvim", 0)
	if err != nil {
		t.Fatalf("ListPanes() returned error: %v", err)
	}
	want := []Pane{{Index: 0, CWD: "/home/you", Command: "bash"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ListPanes() = %#v, want %#v", got, want)
	}
}

func TestSessionExistsTrue(t *testing.T) {
	writeFakeTmux(t, `exit 0`)

	got, err := New().SessionExists("nvim")
	if err != nil {
		t.Fatalf("SessionExists() returned error: %v", err)
	}
	if !got {
		t.Errorf("SessionExists() = false, want true")
	}
}

func TestSessionExistsFalse(t *testing.T) {
	writeFakeTmux(t, `echo "can't find session: nvim" >&2; exit 1`)

	got, err := New().SessionExists("nvim")
	if err != nil {
		t.Fatalf("SessionExists() returned error: %v", err)
	}
	if got {
		t.Errorf("SessionExists() = true, want false")
	}
}

func TestKillSessionSuccess(t *testing.T) {
	writeFakeTmux(t, `exit 0`)

	if err := New().KillSession("nvim"); err != nil {
		t.Errorf("KillSession() returned error: %v", err)
	}
}

func TestKillSessionSurfacesStderr(t *testing.T) {
	writeFakeTmux(t, `echo "can't find session: ghost" >&2; exit 1`)

	err := New().KillSession("ghost")
	if err == nil {
		t.Fatal("KillSession() expected error, got nil")
	}
	if !strings.Contains(err.Error(), "can't find session: ghost") {
		t.Errorf("KillSession() error = %v, want it to contain tmux's stderr message", err)
	}
}

func TestNewSessionAndAttachSession(t *testing.T) {
	writeFakeTmux(t, `exit 0`)

	c := New()
	if err := c.NewSession("nvim"); err != nil {
		t.Errorf("NewSession() returned error: %v", err)
	}
	if err := c.AttachSession("nvim"); err != nil {
		t.Errorf("AttachSession() returned error: %v", err)
	}
}

func TestMutationCommandsPassExpectedArgs(t *testing.T) {
	tests := []struct {
		name string
		call func(c Client) error
		want []string
	}{
		{
			name: "SendKeys",
			call: func(c Client) error { return c.SendKeys("nvim", 1, 0, "ls -la") },
			want: []string{"send-keys", "-t", "nvim:1.0", "ls -la", "Enter"},
		},
		{
			name: "SelectLayout",
			call: func(c Client) error { return c.SelectLayout("nvim", 1, "80x24,0,0,0") },
			want: []string{"select-layout", "-t", "nvim:1", "80x24,0,0,0"},
		},
		{
			name: "DetachSession",
			call: func(c Client) error { return c.DetachSession("nvim") },
			want: []string{"detach-client", "-s", "nvim"},
		},
		{
			name: "RenameSession",
			call: func(c Client) error { return c.RenameSession("nvim", "editor") },
			want: []string{"rename-session", "-t", "nvim", "editor"},
		},
		{
			name: "SplitWindow",
			call: func(c Client) error { return c.SplitWindow("nvim", 1, SplitOpts{Horizontal: true, CWD: "/tmp"}) },
			want: []string{"split-window", "-t", "nvim:1", "-h", "-c", "/tmp"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logPath := writeFakeTmuxLoggingArgs(t)

			if err := tt.call(New()); err != nil {
				t.Fatalf("%s returned error: %v", tt.name, err)
			}

			got := readLoggedArgs(t, logPath)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("%s: tmux invoked with args %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}
