// Package cmd is the cobra command tree for tess. It owns wiring the
// shared db.DB connection and tmux.Client into every subcommand's context
// — subcommands should never call db.Open or tmux.New themselves.
package cmd

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/PrajwalChigod/tess/db"
	"github.com/PrajwalChigod/tess/tmux"
)

type dbConnKey struct{}
type tmuxClientKey struct{}

// NewRootCmd builds the tess root command: the --no-db global flag, and
// the PersistentPreRunE/PostRunE pair that opens (and later closes) the DB
// connection and tmux client every subcommand needs.
//
// cobra.EnableTraverseRunHooks is turned on so these persistent hooks run
// for every subcommand invocation, not just when root itself is run with
// no subcommand.
func NewRootCmd() *cobra.Command {
	cobra.EnableTraverseRunHooks = true

	var noDB bool

	root := &cobra.Command{
		Use:   "tess",
		Short: "tmux session manager with persistent SQLite storage",
		Long: "tess wraps tmux session management with persistent storage: sessions,\n" +
			"windows, and panes survive reboots and are queryable by project, tags,\n" +
			"and date.",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			ctx := withClient(cmd.Context(), tmux.New())

			if !noDB {
				conn, err := db.OpenDefault()
				if err != nil {
					return fmt.Errorf("open database: %w", err)
				}
				if err := db.Migrate(conn); err != nil {
					conn.Close()
					return fmt.Errorf("migrate database: %w", err)
				}
				ctx = withDB(ctx, conn)
			}

			cmd.SetContext(ctx)
			return nil
		},
		PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
			if conn, ok := connFrom(cmd.Context()); ok {
				return conn.Close()
			}
			return nil
		},
	}

	root.PersistentFlags().BoolVar(&noDB, "no-db", false,
		"perform the tmux action only, skip all DB interaction")

	return root
}

// Execute runs the tess command tree; main calls this and exits non-zero
// on error.
func Execute() error {
	return NewRootCmd().Execute()
}

func withDB(ctx context.Context, conn *sql.DB) context.Context {
	return context.WithValue(ctx, dbConnKey{}, conn)
}

// connFrom returns the *sql.DB stashed in ctx by the root command's
// PersistentPreRunE, or ok=false if --no-db was set (no connection was
// opened at all).
func connFrom(ctx context.Context) (*sql.DB, bool) {
	conn, ok := ctx.Value(dbConnKey{}).(*sql.DB)
	return conn, ok
}

func withClient(ctx context.Context, client tmux.Client) context.Context {
	return context.WithValue(ctx, tmuxClientKey{}, client)
}

// clientFrom returns the tmux.Client stashed in ctx by the root command's
// PersistentPreRunE. Always present — unlike the DB, tmux access isn't
// gated by --no-db.
func clientFrom(ctx context.Context) (tmux.Client, bool) {
	client, ok := ctx.Value(tmuxClientKey{}).(tmux.Client)
	return client, ok
}
