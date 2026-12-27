package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

// Sides snap to halves and corners to quarters. The top edge between the
// corners does nothing: only the maximize button maximizes.
func TestDragSnapZones(t *testing.T) {
	const cols, rows = 120, 40
	m := &OS{Settings: config.Global, Width: cols, Height: rows}

	left, right := m.GetLeftMargin(), m.GetLeftMargin()+m.GetContentWidth()-1
	top := m.GetTopMargin()
	bottom := top + m.GetUsableHeight() - 1
	midX, midY := left+(right-left)/2, top+(bottom-top)/2

	for _, c := range []struct {
		x, y int
		want SnapQuarter
	}{
		{left, midY, SnapLeft},
		{right, midY, SnapRight},
		{left, top, SnapTopLeft},
		{right, top, SnapTopRight},
		{left, bottom, SnapBottomLeft},
		{right, bottom, SnapBottomRight},
		{midX, top, NoSnap},
		{midX, midY, NoSnap},
	} {
		if got := m.SnapZoneAt(c.x, c.y); got != c.want {
			t.Errorf("dropped at %d,%d: got %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

// A second press of the maximize button puts the window back.
func TestToggleMaximizeRestores(t *testing.T) {
	m := &OS{Settings: config.Global, Width: 120, Height: 40, CurrentWorkspace: 1, WorkspaceFocus: map[int]int{}}
	m.Settings.Motion = config.MotionNone
	w := newTestWindow(t, "max", 40, 12)
	w.Workspace = 1
	w.X, w.Y = 7, 3
	m.Windows = []*terminal.Window{w}

	m.ToggleMaximize(0)
	m.landSnapAnimations()
	if w.Width != m.GetContentWidth() || w.Height != m.GetUsableHeight() {
		t.Fatalf("maximized to %dx%d, want %dx%d", w.Width, w.Height, m.GetContentWidth(), m.GetUsableHeight())
	}
	m.ToggleMaximize(0)
	m.landSnapAnimations()
	if w.X != 7 || w.Y != 3 || w.Width != 40 || w.Height != 12 {
		t.Errorf("restored to %d,%d %dx%d, want 7,3 40x12", w.X, w.Y, w.Width, w.Height)
	}
}
