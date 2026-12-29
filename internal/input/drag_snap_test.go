package input

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/Gaurav-Gosain/tuios/internal/config"
)

// The pointer decides where a drag snaps: a window hanging over an edge stays
// where it was dropped, and a pointer in a side panel snaps to that side.
func TestOnlyThePointerSnapsAtTheSides(t *testing.T) {
	for _, c := range []struct {
		name, sidebar string
		toX           func(left, width int) int
		snaps         bool
	}{
		{"in the right panel", "right", func(l, w int) int { return l + w + 4 }, true},
		{"in the left panel", "left", func(l, w int) int { return l - 4 }, true},
		{"window over the right edge", "right", func(l, w int) int { return l + w - 30 }, false},
		{"window over the left edge", "left", func(l, w int) int { return l + 15 }, false},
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
			if c.sidebar == "right" {
				grab = w.X + 2
			}
			to := c.toX(region.X, region.W)

			HandleInput(clickMsg(grab, 8), m)
			HandleInput(motionMsg(to, 12), m)
			HandleInput(releaseMsg(to, 12), m)

			if got := w.Snapped(); got != c.snaps {
				t.Errorf("window at x=%d w=%d, snapped=%v want %v", w.X, w.Width, got, c.snaps)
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
