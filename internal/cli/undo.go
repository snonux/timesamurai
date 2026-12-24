package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"git.buetow.org/timesamurai/internal/ansi"
	"git.buetow.org/timesamurai/internal/worktime"
)

// newUndoCmd builds `work undo`, reverting the most recent
// insert/modify/delete this machine performed and reporting what was undone.
//
// Because entries are addressed <host>:<id>, a change made here can land in
// another host's undo log, so a bare undo searches every log for the newest
// record this machine authored rather than only its own. --host overrides
// that to pop a specific host's log, which is how you revert something a
// different machine did without having to go and use it.
func newUndoCmd() *cobra.Command {
	var host string
	cmd := &cobra.Command{
		Use:   "undo",
		Short: "Revert the last insert/modify/delete made from this machine",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUndo(cmd, host)
		},
	}
	cmd.Flags().StringVar(&host, "host", "", "undo the last change in this host's log instead of the last one made from this machine")
	registerFlagCompletion(cmd, "host", completeHosts)
	return cmd
}

// runUndo reverts the selected record and then brings the
// ~/.timesamurai_work_started marker back in step: undoing a start or stop
// changes whether this machine is working just as running one does.
func runUndo(cmd *cobra.Command, host string) error {
	rt, err := newRuntime(cmd)
	if err != nil {
		return err
	}

	var rec worktime.UndoRecord
	if host != "" {
		rec, err = rt.store.UndoLast(cmdContext(cmd), host)
	} else {
		rec, err = rt.store.UndoLastByActor(cmdContext(cmd), rt.host)
	}
	if err != nil {
		return err
	}
	syncWorkMarkerAfterUndo(cmd, rt, undoRecordHost(rec))
	printUndoResult(cmd, rt.theme, rec, rt.verbose)
	return nil
}

// printUndoResult reports which op was undone and which entry it affected.
// --verbose additionally prints the before/after (or restored) entry so a
// caller can confirm exactly what came back, the same level of detail
// printEntryResult gives every other mutation.
func printUndoResult(cmd *cobra.Command, theme ansi.Theme, rec worktime.UndoRecord, verbose bool) {
	w := cmd.OutOrStdout()
	host := undoRecordHost(rec)
	_, _ = fmt.Fprintf(w, "%s %s\n", theme.Wrap(ansi.RoleSuccess, "undo "+rec.Op), theme.Wrap(ansi.RoleAddress, fmt.Sprintf("%s:%d", host, rec.ID)))
	if !verbose {
		return
	}
	printUndoDetail(w, theme, rec)
}

// printUndoDetail writes the verbose detail line for one undo record, split
// out of printUndoResult so that function's terse/verbose branching stays a
// flat read. Wording matches what UndoLast actually did to the entry:
// undoing an insert removes it, undoing a delete restores it, and undoing a
// modify reverts it from its post-modify state back to its pre-modify one.
// The labels are faint so the entries themselves stand out (task m83).
func printUndoDetail(w io.Writer, theme ansi.Theme, rec worktime.UndoRecord) {
	switch rec.Op {
	case worktime.OpInsert:
		if rec.After != nil {
			_, _ = fmt.Fprintf(w, "  %s %s\n", theme.Wrap(ansi.RoleDim, "removed:"), formatEntry(*rec.After, theme))
		}
	case worktime.OpDelete:
		if rec.Before != nil {
			_, _ = fmt.Fprintf(w, "  %s %s\n", theme.Wrap(ansi.RoleDim, "restored:"), formatEntry(*rec.Before, theme))
		}
	case worktime.OpModify:
		if rec.Before != nil && rec.After != nil {
			_, _ = fmt.Fprintf(w, "  %s %s\n  %s       %s\n",
				theme.Wrap(ansi.RoleDim, "reverted from:"), formatEntry(*rec.After, theme),
				theme.Wrap(ansi.RoleDim, "back to:"), formatEntry(*rec.Before, theme))
		}
	}
}

// undoRecordHost reads the host off whichever of Before/After is present,
// since UndoRecord itself carries no separate Host field.
func undoRecordHost(rec worktime.UndoRecord) string {
	if rec.After != nil {
		return rec.After.Host
	}
	if rec.Before != nil {
		return rec.Before.Host
	}
	return ""
}
