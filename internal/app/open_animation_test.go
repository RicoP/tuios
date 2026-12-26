package app

import (
	"fmt"
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/layout"
	"github.com/Gaurav-Gosain/tuios/internal/session"
	"github.com/Gaurav-Gosain/tuios/internal/ui"
)

type openAnimHarness struct {
	m     *OS
	state *session.SessionState
	next  int
}

func newOpenAnimHarness(t testing.TB, width, height int) *openAnimHarness {
	return newOpenAnimHarnessWithLayout(t, width, height, true)
}

func newOpenAnimHarnessWithLayout(t testing.TB, width, height int, bsp bool) *openAnimHarness {
	h := &openAnimHarness{
		m: &OS{
			Settings:         config.Global,
			NumWorkspaces:    9,
			CurrentWorkspace: 1,
			WorkspaceFocus:   make(map[int]int),
			Width:            width,
			Height:           height,
			UseBSPLayout:     bsp,
		},
		state: &session.SessionState{
			Name:             "open-anim",
			CurrentWorkspace: 1,
			WorkspaceFocus:   map[int]string{},
			Version:          1,
		},
	}
	closeWindowsAtEnd(t, h.m)
	return h
}

func (h *openAnimHarness) createWindow(t *testing.T) []*ui.Animation {
	t.Helper()
	h.next++
	id := fmt.Sprintf("win-%036d", h.next)
	h.state.Windows = append(h.state.Windows, session.WindowState{
		ID:        id,
		PTYID:     fmt.Sprintf("pty-%d", h.next),
		Title:     id,
		Width:     h.m.Width,
		Height:    h.m.Height,
		Workspace: 1,
		Unplaced:  true,
	})
	h.state.FocusedWindowID = id
	h.state.Version++

	h.m.Animations = nil
	if err := h.m.ApplyStateSync(h.state); err != nil {
		t.Fatalf("window %d: ApplyStateSync: %v", h.next, err)
	}
	anims := h.m.Animations
	h.m.CompleteAllAnimations()

	h.state = h.m.BuildSessionState()
	h.state.Version = h.next + 1
	return anims
}

func (h *openAnimHarness) newestWindowAnim(t *testing.T, anims []*ui.Animation) *ui.Animation {
	t.Helper()
	newest := h.m.Windows[len(h.m.Windows)-1]
	for _, a := range anims {
		if a.Window == newest {
			return a
		}
	}
	t.Fatalf("no animation armed for the pane that was just created")
	return nil
}

// TestRepeatCreationSyncLeavesAPlacedPaneAlone is the second half of the bug,
// and the half that kept it on screen after the start rectangle was already
// right. The daemon re-broadcasts the creating state after a following mutation,
// still carrying Unplaced, because this client's placing push has not landed
// yet. Acting on that echo re-placed a pane the client had already placed: a few
// frames into the open animation the pane was moved back to the raw placement
// box in the middle of the screen and the layout restarted the snap from there,
// which is the corner-to-tile flight the report described.
//
// So the echo must move nothing at all, and must not arm a fresh animation.
func TestRepeatCreationSyncLeavesAPlacedPaneAlone(t *testing.T) {
	prev := config.Global.Motion
	config.Global.Motion = config.MotionFull
	defer func() { config.Global.Motion = prev }()

	h := newOpenAnimHarness(t, 120, 40)
	h.createWindow(t)
	h.createWindow(t)

	target := h.m.Windows[len(h.m.Windows)-1]
	before := layout.Rect{X: target.X, Y: target.Y, W: target.Width, H: target.Height}

	replay := h.m.BuildSessionState()
	replay.Version = h.state.Version + 1
	nominal := &replay.Windows[len(replay.Windows)-1]
	nominal.Unplaced = true
	nominal.X, nominal.Y = 0, 0
	nominal.Width, nominal.Height = h.m.Width, h.m.Height

	h.m.Animations = nil
	if err := h.m.ApplyStateSync(replay); err != nil {
		t.Fatalf("replayed sync: %v", err)
	}

	if target.X != before.X || target.Y != before.Y ||
		target.Width != before.W || target.Height != before.H {
		t.Errorf("the echo moved a placed pane from (%d,%d %dx%d) to (%d,%d %dx%d)",
			before.X, before.Y, before.W, before.H,
			target.X, target.Y, target.Width, target.Height)
	}
	if target.Opening {
		t.Error("the echo marked an already placed pane as opening")
	}
	for _, a := range h.m.Animations {
		if a.Window == target {
			t.Errorf("the echo armed an animation on a settled pane: (%d,%d %dx%d) -> (%d,%d %dx%d)",
				a.StartX, a.StartY, a.StartWidth, a.StartHeight,
				a.EndX, a.EndY, a.EndWidth, a.EndHeight)
		}
	}
}
