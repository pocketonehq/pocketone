package check

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

// NewCommand returns `check [folder]`. checker names the binary in the report ("pocketone 0.0.12"). syntax is
// [Options].Syntax.
func NewCommand(checker string, syntax SyntaxFunc) *cobra.Command {
	var (
		from     string
		withDB   bool
		outgoing bool
		asJSON   bool
	)
	cmd := &cobra.Command{
		Use:   "check [folder]",
		Short: "Checks an app folder for what won't work on PocketOne and the newest PocketBase",
		Long: "Reads the app's pb_hooks, pb_migrations and pb_pages (and with --db, pb_data/data.db, read-only) and " +
			"lists what to change: files with syntax errors, code for PocketBase 0.22, PocketPages 0.x (retired; 0.9 and older don't start), calls a shared host turns " +
			"off, requests to private addresses, JSON values over 1 MB, and the Authorization header change in 0.42. " +
			"Each finding links how to fix it (" + DocBase + "). Exits 1 when a finding blocks.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			dir := "."
			if len(args) == 1 {
				dir = args[0]
			}
			r, err := Run(cmd.Context(), dir, Options{From: from, DB: withDB, Outgoing: outgoing, Syntax: syntax, Checker: checker})
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if asJSON {
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				if err := enc.Encode(r); err != nil {
					return err
				}
			} else {
				printReport(cmd, r)
			}
			if r.Blocking() {
				cmd.SilenceErrors = asJSON
				return errors.New("a finding blocks: the app isn't expected to work until it's changed")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&from, "from", "", `the PocketBase version the app runs on today ("0.22.10"); empty runs every check`)
	cmd.Flags().BoolVar(&withDB, "db", false, "also read pb_data/data.db (read-only; use a copy or a stopped app)")
	cmd.Flags().BoolVar(&outgoing, "outgoing", false, "also list the services the app connects to, for a move to a server with another IP address (with --db, the ones in its settings too)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the report as JSON")
	return cmd
}

func printReport(cmd *cobra.Command, r Report) {
	out := cmd.OutOrStdout()
	if len(r.Findings) == 0 {
		fmt.Fprintln(out, "No known problems found.")
		return
	}
	for _, f := range r.Findings {
		where := f.File
		if where == "" {
			where = "the app"
		}
		if f.Line > 0 {
			where = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		fmt.Fprintf(out, "%s [%s] %s\n  %s\n  Fix: %s\n  %s\n\n", where, f.Severity, f.ID, f.What, f.Fix, f.Doc)
	}
	blocks := 0
	for _, f := range r.Findings {
		if f.Severity == Blocks {
			blocks++
		}
	}
	fmt.Fprintf(out, "%d finding(s), %d blocking.\n", len(r.Findings), blocks)
}
