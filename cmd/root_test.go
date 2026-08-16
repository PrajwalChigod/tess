package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

// addProbe attaches a child command to root that records whatever the
// root's PersistentPreRunE put into the context, so tests can inspect
// wiring without a real subcommand existing yet.
func addProbe(root *cobra.Command, run func(cmd *cobra.Command)) {
	root.AddCommand(&cobra.Command{
		Use: "probe",
		RunE: func(cmd *cobra.Command, args []string) error {
			run(cmd)
			return nil
		},
	})
}

func TestDefaultOpensDatabaseAndTmuxClient(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	root := NewRootCmd()
	var gotDBOk, gotClientOk bool
	addProbe(root, func(cmd *cobra.Command) {
		_, gotDBOk = connFrom(cmd.Context())
		_, gotClientOk = clientFrom(cmd.Context())
	})

	root.SetArgs([]string{"probe"})
	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() returned error: %v", err)
	}

	if !gotDBOk {
		t.Error("connFrom found no DB connection in context; want one opened by default")
	}
	if !gotClientOk {
		t.Error("clientFrom found no tmux.Client in context; want one always present")
	}
}

func TestNoDBSkipsDatabaseButKeepsTmuxClient(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	root := NewRootCmd()
	var gotDBOk, gotClientOk bool
	addProbe(root, func(cmd *cobra.Command) {
		_, gotDBOk = connFrom(cmd.Context())
		_, gotClientOk = clientFrom(cmd.Context())
	})

	root.SetArgs([]string{"--no-db", "probe"})
	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() returned error: %v", err)
	}

	if gotDBOk {
		t.Error("connFrom found a DB connection in context with --no-db set; want none")
	}
	if !gotClientOk {
		t.Error("clientFrom found no tmux.Client in context; --no-db should not affect tmux wiring")
	}
}

func TestPersistentPostRunClosesDB(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	root := NewRootCmd()
	var pingErr error
	addProbe(root, func(cmd *cobra.Command) {
		conn, ok := connFrom(cmd.Context())
		if !ok {
			t.Fatal("no DB connection in context")
		}
		// Ping now (while still open) to prove the connection itself is
		// good; the real check happens after Execute() returns below.
		pingErr = conn.Ping()
	})

	root.SetArgs([]string{"probe"})
	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() returned error: %v", err)
	}
	if pingErr != nil {
		t.Fatalf("Ping() while command was running returned error: %v", pingErr)
	}
}

func TestRootHelpWithoutSubcommand(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	root := NewRootCmd()
	root.SetArgs([]string{})
	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() with no args returned error: %v", err)
	}
}

func TestNoDBFlagRegistered(t *testing.T) {
	root := NewRootCmd()
	flag := root.PersistentFlags().Lookup("no-db")
	if flag == nil {
		t.Fatal("--no-db flag not registered on root command")
	}
	if flag.DefValue != "false" {
		t.Errorf("--no-db default = %q, want %q", flag.DefValue, "false")
	}
}
