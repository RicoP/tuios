package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/session"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func tiledOS(t testing.TB, existingID string) *OS {
	m := &OS{
		Settings:         config.Global,
		NumWorkspaces:    9,
		CurrentWorkspace: 1,
		WorkspaceFocus:   make(map[int]int),
		Width:            120,
		Height:           40,
		Windows: []*terminal.Window{
			{ID: existingID, Workspace: 1, Width: 120, Height: 40},
		},
		FocusedWindow: 0,
	}
	closeWindowsAtEnd(t, m)
	tileForTest(m)
	return m
}

func syncWith(existingID, daemonID string, width, height int) *session.SessionState {
	return &session.SessionState{
		Name:             "test-session",
		CurrentWorkspace: 1,
		FocusedWindowID:  daemonID,
		WorkspaceFocus:   map[int]string{},
		Windows: []session.WindowState{
			{ID: existingID, PTYID: "pty-1", Workspace: 1, Width: width, Height: height},
			{ID: daemonID, PTYID: "pty-2", Workspace: 1, Width: width, Height: height},
		},
		Version: 2,
	}
}

// TestSyncFromAnEqualPeerDoesNotRetile keeps the retile targeted. A sync from a
// peer the same size as this client carries the layout this client would itself
// compute, so it must be adopted as it stands: retiling on every peer render
// would have each client re-running tiling for the other's benefit.
//
// It does not assert that a geometry-only sync is adopted verbatim whatever it
// says. Under tiling a pane's rectangle is not shared state: it is what the
// shared tree and the client's own render size come to between them, so a
// rectangle from a differently sized peer is not this client's answer.
func TestSyncFromAnEqualPeerDoesNotRetile(t *testing.T) {
	const existingID = "win-0000-0000-0000-0000-000000000001"

	m := tiledOS(t, existingID)
	w := m.Windows[0]
	x, y, width, height := w.X, w.Y, w.Width, w.Height

	state := &session.SessionState{
		Name:             "test-session",
		CurrentWorkspace: 1,
		FocusedWindowID:  existingID,
		WorkspaceFocus:   map[int]string{},
		Windows: []session.WindowState{
			{ID: existingID, PTYID: "pty-1", Workspace: 1, X: x, Y: y, Width: width, Height: height},
		},
		Version: 2,
	}
	if err := m.ApplyStateSync(state); err != nil {
		t.Fatalf("ApplyStateSync failed: %v", err)
	}

	if w.X != x || w.Y != y || w.Width != width || w.Height != height {
		t.Errorf("geometry = (%d,%d) %dx%d, want the synced (%d,%d) %dx%d: the sync was retiled",
			w.X, w.Y, w.Width, w.Height, x, y, width, height)
	}
}
