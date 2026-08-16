package tmux

import (
	"errors"
	"reflect"
	"testing"
)

func TestMockDefaultsToZeroValue(t *testing.T) {
	m := &Mock{}

	sessions, err := m.ListSessions()
	if sessions != nil || err != nil {
		t.Errorf("ListSessions() = %v, %v, want nil, nil", sessions, err)
	}

	exists, err := m.SessionExists("nvim")
	if exists || err != nil {
		t.Errorf("SessionExists() = %v, %v, want false, nil", exists, err)
	}

	if err := m.KillSession("nvim"); err != nil {
		t.Errorf("KillSession() = %v, want nil", err)
	}
}

func TestMockUsesOverriddenFunc(t *testing.T) {
	wantErr := errors.New("boom")
	wantSessions := []Session{{Name: "nvim"}}

	m := &Mock{
		ListSessionsFunc: func() ([]Session, error) { return wantSessions, nil },
		KillSessionFunc:  func(name string) error { return wantErr },
	}

	sessions, err := m.ListSessions()
	if !reflect.DeepEqual(sessions, wantSessions) || err != nil {
		t.Errorf("ListSessions() = %v, %v, want %v, nil", sessions, err, wantSessions)
	}

	if err := m.KillSession("nvim"); !errors.Is(err, wantErr) {
		t.Errorf("KillSession() error = %v, want %v", err, wantErr)
	}
}
