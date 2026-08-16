package tmux

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// ErrTmuxNotInstalled is returned when the tmux binary can't be found on
// PATH, as opposed to tmux running but reporting a normal failure (e.g. a
// session that doesn't exist).
var ErrTmuxNotInstalled = errors.New("tmux: not installed (tmux binary not found on PATH)")

// execClient is the real Client, backed by exec.Command("tmux", ...).
type execClient struct{}

// New returns a Client that talks to a real, locally installed tmux.
func New() Client {
	return &execClient{}
}

var _ Client = (*execClient)(nil)

func (c *execClient) ListSessions() ([]Session, error) {
	out, err := c.run("list-sessions", "-F", "#{session_name}").allowMissing()
	if err != nil {
		return nil, err
	}
	return parseSessions(out), nil
}

func (c *execClient) ListWindows(session string) ([]Window, error) {
	out, err := c.run("list-windows", "-t", session, "-F", windowFormat).allowMissing()
	if err != nil {
		return nil, err
	}
	return parseWindows(out)
}

func (c *execClient) ListPanes(session string, window int) ([]Pane, error) {
	out, err := c.run("list-panes", "-t", windowTarget(session, window), "-F", paneFormat).allowMissing()
	if err != nil {
		return nil, err
	}
	return parsePanes(out)
}

func (c *execClient) NewSession(name string) error {
	return c.runInteractive("new-session", "-s", name)
}

func (c *execClient) SplitWindow(session string, window int, opts SplitOpts) error {
	args := append([]string{"split-window"}, splitWindowArgs(session, window, opts)...)
	_, err := c.run(args...).requireSuccess("split window")
	return err
}

func (c *execClient) SendKeys(session string, window, pane int, keys string) error {
	_, err := c.run("send-keys", "-t", paneTarget(session, window, pane), keys, "Enter").requireSuccess("send keys")
	return err
}

func (c *execClient) SelectLayout(session string, window int, layout string) error {
	_, err := c.run("select-layout", "-t", windowTarget(session, window), layout).requireSuccess("select layout")
	return err
}

func (c *execClient) AttachSession(name string) error {
	return c.runInteractive("attach-session", "-t", name)
}

func (c *execClient) DetachSession(name string) error {
	_, err := c.run("detach-client", "-s", name).requireSuccess("detach session")
	return err
}

func (c *execClient) RenameSession(oldName, newName string) error {
	_, err := c.run("rename-session", "-t", oldName, newName).requireSuccess("rename session")
	return err
}

func (c *execClient) KillSession(name string) error {
	_, err := c.run("kill-session", "-t", name).requireSuccess("kill session")
	return err
}

func (c *execClient) SessionExists(name string) (bool, error) {
	r := c.run("has-session", "-t", name)
	if r.err == nil {
		return true, nil
	}
	if err := notInstalledErr(r.err); err != nil {
		return false, err
	}
	// Any other non-zero exit from has-session is tmux's normal "no such
	// session" signal, not a real error.
	return false, nil
}

// --- low-level execution ---

const (
	windowFormat = "#{window_index}\t#{window_name}\t#{window_layout}"
	paneFormat   = "#{pane_index}\t#{pane_current_path}\t#{pane_current_command}"
)

// runResult is the raw outcome of one non-interactive tmux invocation.
// Callers decide how to interpret a non-zero exit via requireSuccess or
// allowMissing — the two differ only in whether "tmux ran fine but found
// nothing" counts as an error.
type runResult struct {
	stdout string
	stderr string
	err    error // raw error from cmd.Run(): nil, *exec.Error, or *exec.ExitError
}

func (c *execClient) run(args ...string) runResult {
	cmd := exec.Command("tmux", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return runResult{stdout: stdout.String(), stderr: strings.TrimSpace(stderr.String()), err: err}
}

// runInteractive runs a tmux command that needs a real terminal attached
// (new-session, attach-session) — stdio is inherited so tmux can actually
// draw and the user can interact with it.
func (c *execClient) runInteractive(args ...string) error {
	cmd := exec.Command("tmux", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if notErr := notInstalledErr(err); notErr != nil {
			return notErr
		}
		return fmt.Errorf("tmux: %w", err)
	}
	return nil
}

// requireSuccess treats any non-zero exit as a hard error, surfacing
// tmux's own stderr message where available.
func (r runResult) requireSuccess(context string) (string, error) {
	if r.err == nil {
		return r.stdout, nil
	}
	if err := notInstalledErr(r.err); err != nil {
		return "", err
	}
	if r.stderr != "" {
		return "", fmt.Errorf("tmux: %s: %s", context, r.stderr)
	}
	return "", fmt.Errorf("tmux: %s: %w", context, r.err)
}

// allowMissing treats a normal non-zero exit (no server running, session
// not found) as an empty result rather than an error — only a missing
// tmux binary is still a hard error. Used by the list-* commands, which
// tess needs to succeed with "nothing found" even before any session
// exists.
func (r runResult) allowMissing() (string, error) {
	if r.err == nil {
		return r.stdout, nil
	}
	if err := notInstalledErr(r.err); err != nil {
		return "", err
	}
	return "", nil
}

// notInstalledErr returns a wrapped ErrTmuxNotInstalled if err is an
// *exec.Error (tmux not found on PATH), or nil for any other error type
// (including a normal non-zero exit, which callers handle themselves).
func notInstalledErr(err error) error {
	var execErr *exec.Error
	if errors.As(err, &execErr) {
		return fmt.Errorf("%w: %v", ErrTmuxNotInstalled, execErr)
	}
	return nil
}

// --- target string / arg builders (pure, unit-testable without exec) ---

func windowTarget(session string, window int) string {
	return fmt.Sprintf("%s:%d", session, window)
}

func paneTarget(session string, window, pane int) string {
	return fmt.Sprintf("%s:%d.%d", session, window, pane)
}

func splitWindowArgs(session string, window int, opts SplitOpts) []string {
	args := []string{"-t", windowTarget(session, window)}
	if opts.Horizontal {
		args = append(args, "-h")
	}
	if opts.CWD != "" {
		args = append(args, "-c", opts.CWD)
	}
	return args
}

// --- output parsers (pure, unit-testable without exec) ---

func parseSessions(out string) []Session {
	lines := splitLines(out)
	if lines == nil {
		return nil
	}
	sessions := make([]Session, 0, len(lines))
	for _, line := range lines {
		sessions = append(sessions, Session{Name: line})
	}
	return sessions
}

func parseWindows(out string) ([]Window, error) {
	lines := splitLines(out)
	if lines == nil {
		return nil, nil
	}
	windows := make([]Window, 0, len(lines))
	for _, line := range lines {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			return nil, fmt.Errorf("tmux: unexpected list-windows output line %q", line)
		}
		index, err := strconv.Atoi(fields[0])
		if err != nil {
			return nil, fmt.Errorf("tmux: parse window index %q: %w", fields[0], err)
		}
		windows = append(windows, Window{Index: index, Name: fields[1], Layout: fields[2]})
	}
	return windows, nil
}

func parsePanes(out string) ([]Pane, error) {
	lines := splitLines(out)
	if lines == nil {
		return nil, nil
	}
	panes := make([]Pane, 0, len(lines))
	for _, line := range lines {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			return nil, fmt.Errorf("tmux: unexpected list-panes output line %q", line)
		}
		index, err := strconv.Atoi(fields[0])
		if err != nil {
			return nil, fmt.Errorf("tmux: parse pane index %q: %w", fields[0], err)
		}
		panes = append(panes, Pane{Index: index, CWD: fields[1], Command: fields[2]})
	}
	return panes, nil
}

func splitLines(out string) []string {
	out = strings.TrimRight(out, "\n")
	if out == "" {
		return nil
	}
	return strings.Split(out, "\n")
}
