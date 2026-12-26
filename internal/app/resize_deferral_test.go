package app

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func newDeferralOS(t *testing.T, width, height, windows int) *OS {
	t.Helper()

	prevAnim := config.Global.Motion
	config.Global.Motion = config.MotionNone
	t.Cleanup(func() { config.Global.Motion = prevAnim })

	m := &OS{
		Settings:         config.Global,
		NumWorkspaces:    9,
		CurrentWorkspace: 1,
		WorkspaceFocus:   make(map[int]int),
		PendingResizes:   make(map[string][2]int),
		Width:            width,
		Height:           height,
		FocusedWindow:    0,
	}
	for i := range windows {
		m.Windows = append(m.Windows, newDeferralWindow(t, fmt.Sprintf("win-%036d", i+1)))
	}
	tileForTest(m)
	return m
}

func newDeferralWindow(t *testing.T, id string) *terminal.Window {
	t.Helper()
	ptyDataChan := make(chan struct{}, 1)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-ptyDataChan:
			case <-done:
				return
			}
		}
	}()
	t.Cleanup(func() { close(done) })

	win := terminal.NewDaemonWindow(id, "test", 0, 0, 10, 5, 0, "pty-"+id, ptyDataChan, config.DefaultScrollbackLines)
	if win == nil {
		t.Fatal("NewDaemonWindow returned nil")
	}
	win.Workspace = 1
	t.Cleanup(func() { win.Close() })
	return win
}

func tiledRects(m *OS) []*terminal.Window {
	var out []*terminal.Window
	for _, w := range m.Windows {
		if w.Workspace == m.CurrentWorkspace && !w.Minimized && !w.IsFloating {
			out = append(out, w)
		}
	}
	return out
}

func assertNoOverlap(t *testing.T, m *OS, when string) {
	t.Helper()
	wins := tiledRects(m)
	for i := range wins {
		for j := i + 1; j < len(wins); j++ {
			a, b := wins[i], wins[j]
			ox := min(a.X+a.Width, b.X+b.Width) - max(a.X, b.X)
			oy := min(a.Y+a.Height, b.Y+b.Height) - max(a.Y, b.Y)
			if ox > 0 && oy > 0 {
				t.Errorf("%s: %s (%d,%d %dx%d) overlaps %s (%d,%d %dx%d) by %dx%d",
					when, a.ID, a.X, a.Y, a.Width, a.Height,
					b.ID, b.X, b.Y, b.Width, b.Height, ox, oy)
			}
		}
	}
}

// TestLostMouseReleaseDoesNotFreezePaneContent covers the other half of the
// same class: a drag whose release is lost (a browser pointer that left the
// tab) leaves IsBeingManipulated set, and that flag makes a pane render its
// cached frame forever.
func TestLostMouseReleaseDoesNotFreezePaneContent(t *testing.T) {
	m := newDeferralOS(t, 120, 40, 2)

	m.Dragging = true
	m.InteractionMode = true
	m.Windows[0].IsBeingManipulated = true

	m.clearStaleManipulation()
	if !m.Windows[0].IsBeingManipulated {
		t.Fatal("manipulation flag cleared while a drag was still in progress")
	}

	m.Dragging = false
	m.InteractionMode = false

	m.clearStaleManipulation()
	if m.Windows[0].IsBeingManipulated {
		t.Error("IsBeingManipulated still set with no drag or resize in progress")
	}
	if !m.Windows[0].ContentDirty {
		t.Error("the pane was not marked dirty, so it would keep serving its cached frame")
	}
}

// TestGestureCannotSurviveAFrameWithNoButtonHeld pins the backstop for the
// resize that got stuck: however the release goes missing, the next frame with
// no button held ends the gesture and clears every flag it set.
func TestGestureCannotSurviveAFrameWithNoButtonHeld(t *testing.T) {
	m := newDeferralOS(t, 120, 40, 2)

	m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: 10, Y: 10})
	m.Resizing = true
	m.BorderResizing = true
	m.BorderResizeEdge = BorderEdgeRight
	m.InteractionMode = true
	m.Windows[0].IsBeingManipulated = true

	m.endGestureWithoutButton()
	if !m.Resizing {
		t.Fatal("a frame during the drag ended the resize while the button was still held")
	}

	m.pointerDown = false
	m.endGestureWithoutButton()

	if m.Resizing || m.BorderResizing {
		t.Errorf("resize survived a frame with no button held (resizing=%v border=%v)", m.Resizing, m.BorderResizing)
	}
	if m.BorderResizeEdge != BorderEdgeNone {
		t.Errorf("BorderResizeEdge = %v, want BorderEdgeNone", m.BorderResizeEdge)
	}
	if m.InteractionMode {
		t.Error("InteractionMode survived a frame with no button held")
	}
	if m.Windows[0].IsBeingManipulated {
		t.Error("the pane is still frozen at its cached frame")
	}
}
