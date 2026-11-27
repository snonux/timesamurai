package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/snonux/timesamurai/internal/ansi"
	"github.com/snonux/timesamurai/internal/worktime"
)

// workMarkerName is the file, relative to $HOME, that exists while work is
// started on this machine. It is a plain hint for shell prompts and scripts
// that want a cheap file test instead of running timesamurai; the store stays
// the source of truth. (It replaces the earlier ~/.tsloggedin marker, which
// was dropped in 821d33b.)
const workMarkerName = ".timesamurai_work_started"

// workMarkerPath returns ~/.timesamurai_work_started.
func workMarkerPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, workMarkerName), nil
}

// syncWorkMarker creates the marker after a successful start ("start" or its
// "login" aliases) and removes it after a successful stop. Hooking it into
// the shared start/stop paths means `work start`/`work stop`, the hidden
// login/logout aliases and the legacy --login/--logout shim all behave alike.
//
// The marker answers "is THIS machine working", so it is left alone when
// --host records the entry for another machine. A refused stop
// (ErrNotLoggedIn: nothing open) also removes it so a stale marker heals; a
// refused start never creates one, because the open session blocking it may
// belong to another host. Marker I/O failures only warn: the entry is already
// persisted and failing now would invite a retry that double-books it.
func syncWorkMarker(cmd *cobra.Command, rt *runtime, verb string, actionErr error) {
	start := verb == "start" || verb == "login"
	switch {
	case actionErr == nil:
	case !start && errors.Is(actionErr, worktime.ErrNotLoggedIn):
	default:
		return
	}
	if own, err := resolveHost(rt.cfg); err == nil && rt.host != own {
		return
	}
	path, err := workMarkerPath()
	if err == nil {
		if start {
			err = touchMarker(path)
		} else {
			err = removeMarker(path)
		}
	}
	if err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), rt.errTheme.Wrap(ansi.RoleWarn, fmt.Sprintf("warning: work marker %s: %v", path, err)))
	}
}

// touchMarker creates the marker file if missing; an existing one is left as is.
func touchMarker(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	return f.Close()
}

// removeMarker deletes the marker; an already-absent file is the desired
// state, not an error (e.g. `work stop` twice).
func removeMarker(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
