package tmux

import (
	"reflect"
	"testing"
)

func TestParseSessions(t *testing.T) {
	tests := []struct {
		name string
		out  string
		want []Session
	}{
		{name: "empty", out: "", want: nil},
		{name: "trailing newline only", out: "\n", want: nil},
		{
			name: "two sessions",
			out:  "nvim\nwork\n",
			want: []Session{{Name: "nvim"}, {Name: "work"}},
		},
		{
			name: "no trailing newline",
			out:  "nvim",
			want: []Session{{Name: "nvim"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseSessions(tt.out)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseSessions(%q) = %#v, want %#v", tt.out, got, tt.want)
			}
		})
	}
}

func TestParseWindows(t *testing.T) {
	tests := []struct {
		name    string
		out     string
		want    []Window
		wantErr bool
	}{
		{name: "empty", out: "", want: nil},
		{
			name: "two windows",
			out:  "0\tbash\t80x24,0,0,0\n1\tcode\t80x24,0,0[80x12,0,0,1,80x11,0,13,2]\n",
			want: []Window{
				{Index: 0, Name: "bash", Layout: "80x24,0,0,0"},
				{Index: 1, Name: "code", Layout: "80x24,0,0[80x12,0,0,1,80x11,0,13,2]"},
			},
		},
		{name: "missing field", out: "0\tbash\n", wantErr: true},
		{name: "non-numeric index", out: "x\tbash\t80x24,0,0,0\n", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseWindows(tt.out)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseWindows(%q): expected error, got nil", tt.out)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseWindows(%q) returned error: %v", tt.out, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseWindows(%q) = %#v, want %#v", tt.out, got, tt.want)
			}
		})
	}
}

func TestParsePanes(t *testing.T) {
	tests := []struct {
		name    string
		out     string
		want    []Pane
		wantErr bool
	}{
		{name: "empty", out: "", want: nil},
		{
			name: "two panes",
			out:  "0\t/home/you\tbash\n1\t/home/you/proj\tnvim\n",
			want: []Pane{
				{Index: 0, CWD: "/home/you", Command: "bash"},
				{Index: 1, CWD: "/home/you/proj", Command: "nvim"},
			},
		},
		{name: "missing field", out: "0\t/home/you\n", wantErr: true},
		{name: "non-numeric index", out: "x\t/home/you\tbash\n", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePanes(tt.out)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("parsePanes(%q): expected error, got nil", tt.out)
				}
				return
			}
			if err != nil {
				t.Fatalf("parsePanes(%q) returned error: %v", tt.out, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parsePanes(%q) = %#v, want %#v", tt.out, got, tt.want)
			}
		})
	}
}
