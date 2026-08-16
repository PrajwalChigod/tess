package tmux

import (
	"reflect"
	"testing"
)

func TestWindowTarget(t *testing.T) {
	got := windowTarget("nvim", 1)
	want := "nvim:1"
	if got != want {
		t.Errorf("windowTarget(%q, %d) = %q, want %q", "nvim", 1, got, want)
	}
}

func TestPaneTarget(t *testing.T) {
	got := paneTarget("nvim", 1, 2)
	want := "nvim:1.2"
	if got != want {
		t.Errorf("paneTarget(%q, %d, %d) = %q, want %q", "nvim", 1, 2, got, want)
	}
}

func TestSplitWindowArgs(t *testing.T) {
	tests := []struct {
		name string
		opts SplitOpts
		want []string
	}{
		{
			name: "default vertical, no cwd",
			opts: SplitOpts{},
			want: []string{"-t", "nvim:1"},
		},
		{
			name: "horizontal",
			opts: SplitOpts{Horizontal: true},
			want: []string{"-t", "nvim:1", "-h"},
		},
		{
			name: "with cwd",
			opts: SplitOpts{CWD: "/home/you/proj"},
			want: []string{"-t", "nvim:1", "-c", "/home/you/proj"},
		},
		{
			name: "horizontal with cwd",
			opts: SplitOpts{Horizontal: true, CWD: "/home/you/proj"},
			want: []string{"-t", "nvim:1", "-h", "-c", "/home/you/proj"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitWindowArgs("nvim", 1, tt.opts)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("splitWindowArgs(%q, %d, %+v) = %v, want %v", "nvim", 1, tt.opts, got, tt.want)
			}
		})
	}
}
