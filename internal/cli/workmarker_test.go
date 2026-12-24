package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// markerPath is the marker location under the scratch HOME that
// newScratchStore installs.
func markerPath() string { return filepath.Join(os.Getenv("HOME"), workMarkerName) }

func markerExists(t *testing.T) bool {
	t.Helper()
	_, err := os.Stat(markerPath())
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("stat marker: %v", err)
	}
	return err == nil
}

func TestStartCreatesAndStopRemovesWorkMarker(t *testing.T) {
	store := newScratchStore(t)
	if markerExists(t) {
		t.Fatal("marker present before start")
	}
	if _, err := runWork(t, store, "start"); err != nil {
		t.Fatalf("start: %v", err)
	}
	if !markerExists(t) {
		t.Fatal("start did not create the marker")
	}
	if _, err := runWork(t, store, "stop"); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if markerExists(t) {
		t.Fatal("stop did not remove the marker")
	}
}

// A refused start never creates the marker (the open session may belong to
// another host), a --host entry never touches it, and a refused stop heals a
// stale one.
func TestWorkMarkerHostAndRefusals(t *testing.T) {
	store := newScratchStore(t)
	if _, err := runWork(t, store, "start", "--host", "someotherbox"); err != nil {
		t.Fatalf("start --host: %v", err)
	}
	if markerExists(t) {
		t.Fatal("start --host must not create this machine's marker")
	}
	if _, err := runWork(t, store, "start"); err == nil {
		t.Fatal("start should be refused: work is open on another host")
	}
	if markerExists(t) {
		t.Fatal("refused start must not create the marker")
	}
	if _, err := runWork(t, store, "stop", "--host", "someotherbox"); err != nil {
		t.Fatalf("stop --host: %v", err)
	}
	writeFile(t, markerPath(), "")
	if _, err := runWork(t, store, "stop"); err == nil {
		t.Fatal("stop with nothing open should be refused")
	}
	if markerExists(t) {
		t.Fatal("refused stop should remove a stale marker")
	}
}

// Undo changes the store without going through start/stop, so it has to bring
// the marker along itself (task zi5). The undone record alone cannot decide
// that: another session may still be open here, or the reverted stop may have
// closed a session on another host. Undoing another host's entry never touches
// the marker, exactly like recording one with --host.
func TestUndoSyncsWorkMarker(t *testing.T) {
	tests := []struct {
		name  string
		steps []string // `work` command lines, run in order
		want  bool     // marker exists afterwards
	}{
		{"local start", []string{"start", "undo"}, false},
		{"local stop", []string{"start", "stop", "undo"}, true},
		{"second local start", []string{"start", "start selfdevelopment", "undo"}, true},
		{"local stop of a remote session", []string{"start --host otherbox", "stop", "undo"}, false},
		{"remote start while working here", []string{"start", "start selfdevelopment --host otherbox", "undo --host otherbox"}, true},
		{"remote stop while idle here", []string{"start --host otherbox", "stop --host otherbox", "undo --host otherbox"}, false},
		{"remote add after a remote stop", []string{"start --at 2026-01-05T09:00", "stop --at 2026-01-05T17:00 --host otherbox", "add 1h --host otherbox", "undo --host otherbox"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newScratchStore(t)
			for _, step := range tt.steps {
				if _, err := runWork(t, store, strings.Fields(step)...); err != nil {
					t.Fatalf("work %s: %v", step, err)
				}
			}
			if got := markerExists(t); got != tt.want {
				t.Errorf("marker exists = %v, want %v", got, tt.want)
			}
		})
	}
}
