package tmux

// Mock is a Client test double: each method's behavior is driven by a
// same-named func field. Tests set only the funcs they care about; unset
// funcs return the type's zero value and a nil error, which is enough for
// tests that don't care about tmux's response but need a Client to pass
// in.
type Mock struct {
	ListSessionsFunc  func() ([]Session, error)
	ListWindowsFunc   func(session string) ([]Window, error)
	ListPanesFunc     func(session string, window int) ([]Pane, error)
	NewSessionFunc    func(name string) error
	SplitWindowFunc   func(session string, window int, opts SplitOpts) error
	SendKeysFunc      func(session string, window, pane int, keys string) error
	SelectLayoutFunc  func(session string, window int, layout string) error
	AttachSessionFunc func(name string) error
	DetachSessionFunc func(name string) error
	RenameSessionFunc func(oldName, newName string) error
	KillSessionFunc   func(name string) error
	SessionExistsFunc func(name string) (bool, error)
}

var _ Client = (*Mock)(nil)

func (m *Mock) ListSessions() ([]Session, error) {
	if m.ListSessionsFunc != nil {
		return m.ListSessionsFunc()
	}
	return nil, nil
}

func (m *Mock) ListWindows(session string) ([]Window, error) {
	if m.ListWindowsFunc != nil {
		return m.ListWindowsFunc(session)
	}
	return nil, nil
}

func (m *Mock) ListPanes(session string, window int) ([]Pane, error) {
	if m.ListPanesFunc != nil {
		return m.ListPanesFunc(session, window)
	}
	return nil, nil
}

func (m *Mock) NewSession(name string) error {
	if m.NewSessionFunc != nil {
		return m.NewSessionFunc(name)
	}
	return nil
}

func (m *Mock) SplitWindow(session string, window int, opts SplitOpts) error {
	if m.SplitWindowFunc != nil {
		return m.SplitWindowFunc(session, window, opts)
	}
	return nil
}

func (m *Mock) SendKeys(session string, window, pane int, keys string) error {
	if m.SendKeysFunc != nil {
		return m.SendKeysFunc(session, window, pane, keys)
	}
	return nil
}

func (m *Mock) SelectLayout(session string, window int, layout string) error {
	if m.SelectLayoutFunc != nil {
		return m.SelectLayoutFunc(session, window, layout)
	}
	return nil
}

func (m *Mock) AttachSession(name string) error {
	if m.AttachSessionFunc != nil {
		return m.AttachSessionFunc(name)
	}
	return nil
}

func (m *Mock) DetachSession(name string) error {
	if m.DetachSessionFunc != nil {
		return m.DetachSessionFunc(name)
	}
	return nil
}

func (m *Mock) RenameSession(oldName, newName string) error {
	if m.RenameSessionFunc != nil {
		return m.RenameSessionFunc(oldName, newName)
	}
	return nil
}

func (m *Mock) KillSession(name string) error {
	if m.KillSessionFunc != nil {
		return m.KillSessionFunc(name)
	}
	return nil
}

func (m *Mock) SessionExists(name string) (bool, error) {
	if m.SessionExistsFunc != nil {
		return m.SessionExistsFunc(name)
	}
	return false, nil
}
