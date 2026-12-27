package input

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/Gaurav-Gosain/tuios/internal/config"
)

// A window pushed into the side panel snaps to that side, although the pointer
// holding its title bar is still far from the edge. A window moved without
// crossing an edge stays where it was dropped.
func TestWindowPushedPastASideSnaps(t *testing.T) {
	for _, c := range []struct {
		name, sidebar string
		dx            int
		snaps         bool
	}{
		{"into the right panel", "right", 40, true},
		{"into the left panel", "left", -30, true},
		{"short of the right panel", "right", 10, false},
		{"short of the left panel", "left", -10, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, w, _ := twoPaneBSP(t)
			m.Settings.SidebarEnabled = true
			m.Settings.SidebarPosition = c.sidebar
			m.Settings.Motion = config.MotionNone
			m.Width = 160
			m.Windows = m.Windows[:1]
			region := usableForTest(m)
			w.X, w.Y = region.X+20, 8
			w.Resize(80, 15)
			grab := w.X + 6

			HandleInput(clickMsg(grab, 8), m)
			HandleInput(motionMsg(grab+c.dx, 12), m)
			HandleInput(releaseMsg(grab+c.dx, 12), m)

			wantX, wantW := region.X+20+c.dx, 80
			if c.snaps {
				wantX, wantW = region.X, region.W/2
				if c.dx > 0 {
					wantX, wantW = region.X+region.W/2, region.W-region.W/2
				}
			}
			if w.X != wantX || w.Width != wantW {
				t.Errorf("window at x=%d w=%d, want x=%d w=%d", w.X, w.Width, wantX, wantW)
			}
		})
	}
}

// Kitty sends no release for a button let go on its right border: the next
// event is a motion with no button. The window still snaps.
func TestLostReleaseOnAnEdgeSnaps(t *testing.T) {
	for _, c := range []struct {
		name  string
		toX   int
		snaps bool
	}{
		{"on the last column", 119, true},
		{"in the middle", 70, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, w, _ := twoPaneBSP(t)
			m.Settings.SidebarEnabled = false
			m.Settings.Motion = config.MotionNone
			m.Windows = m.Windows[:1]
			region := usableForTest(m)
			w.X, w.Y = 10, 8
			w.Resize(40, 15)

			HandleInput(clickMsg(16, 8), m)
			HandleInput(motionMsg(c.toX, 12), m)
			m.Update(tea.MouseMotionMsg{Button: tea.MouseNone, X: c.toX - 1, Y: 12})

			if m.Dragging {
				t.Fatal("the drag is still running")
			}
			if got := w.X == region.X+region.W/2 && w.Width == region.W-region.W/2; got != c.snaps {
				t.Errorf("window at x=%d w=%d, snapped=%v want %v", w.X, w.Width, got, c.snaps)
			}
		})
	}
}
