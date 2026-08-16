// Package tmux is the only part of tess that shells out to the tmux CLI.
// cmd/ and db/ must never call exec.Command("tmux", ...) directly — every
// tmux interaction goes through the Client interface defined here, so
// callers can swap in Mock for unit tests instead of touching a real tmux
// server.
package tmux

import "errors"

// ErrSessionNotFound is returned when a command targets a session that
// does not exist in the live tmux server.
var ErrSessionNotFound = errors.New("tmux: session not found")

// Session is one row of `tmux list-sessions`.
type Session struct {
	Name string
}

// Window is one row of `tmux list-windows -t <session>`.
type Window struct {
	Index  int
	Name   string
	Layout string // tmux layout string, e.g. "80x24,0,0,0"
}

// Pane is one row of `tmux list-panes -t <session:window>`.
type Pane struct {
	Index   int
	CWD     string
	Command string // the pane's currently running command
}

// SplitOpts controls how SplitWindow divides an existing pane.
type SplitOpts struct {
	Horizontal bool   // -h (side-by-side) instead of tmux's default vertical stacking
	CWD        string // -c <path>; empty inherits the source pane's cwd
}

// Client is every tmux operation tess needs. The exec-backed implementation
// is New(); Mock implements the same interface for tests.
type Client interface {
	ListSessions() ([]Session, error)
	ListWindows(session string) ([]Window, error)
	ListPanes(session string, window int) ([]Pane, error)
	NewSession(name string) error
	SplitWindow(session string, window int, opts SplitOpts) error
	SendKeys(session string, window, pane int, keys string) error
	SelectLayout(session string, window int, layout string) error
	AttachSession(name string) error
	DetachSession(name string) error
	RenameSession(oldName, newName string) error
	KillSession(name string) error
	SessionExists(name string) (bool, error)
}
