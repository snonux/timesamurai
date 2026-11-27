package cli

import (
	"os"
	"path/filepath"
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
