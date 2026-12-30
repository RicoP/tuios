package input

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/app"
	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func freeWindow(t *testing.T) (*app.OS, *terminal.Window) {
	t.Helper()
	m, w, _ := twoPaneBSP(t)
	m.Settings.SidebarEnabled = false
	m.Settings.Motion = config.MotionNone
	m.Windows = m.Windows[:1]
	w.X, w.Y = 20, 8
	w.Resize(60, 15)
	return m, w
}

func drag(m *app.OS, fromX, fromY, toX, toY int) {
	HandleInput(clickMsg(fromX, fromY), m)
	HandleInput(motionMsg(toX, toY), m)
	HandleInput(releaseMsg(toX, toY), m)
}

func wantRect(t *testing.T, w *terminal.Window, x, y, width, height int) {
	t.Helper()
	if w.X != x || w.Y != y || w.Width != width || w.Height != height {
		t.Errorf("window at %d,%d %dx%d, want %d,%d %dx%d", w.X, w.Y, w.Width, w.Height, x, y, width, height)
	}
}

// A window dropped on the top row fills the screen with no side or bottom
// border, and the maximize button puts it back where it was before the drag.
func TestDragToTheTopMaximizes(t *testing.T) {
	m, w := freeWindow(t)
	region := usableForTest(m)
	drag(m, 30, 8, 60, region.Y)

	wantRect(t, w, region.X, region.Y, region.W, region.H)
	if !w.Snapped() || w.ContentWidth() != region.W || w.ContentHeight() != region.H-1 {
		t.Errorf("snapped=%v content %dx%d, want %dx%d", w.Snapped(), w.ContentWidth(), w.ContentHeight(), region.W, region.H-1)
	}

	m.ToggleMaximize(0)
	wantRect(t, w, 20, 8, 60, 15)
	if w.Snapped() || w.ContentWidth() != 58 {
		t.Errorf("snapped=%v content width %d after restoring", w.Snapped(), w.ContentWidth())
	}
}

// Dragging the title bar of a snapped window gives it its old size, with the
// title bar under the pointer and the pointer clear of the buttons.
func TestDraggingASnappedTitleBarFreesIt(t *testing.T) {
	for name, grab := range map[string]int{"left end": 7, "middle": 60, "near the buttons": 100} {
		t.Run(name, func(t *testing.T) {
			m, w := freeWindow(t)
			m.ToggleMaximize(0)
			region := usableForTest(m)

			HandleInput(clickMsg(region.X+grab, region.Y), m)
			HandleInput(motionMsg(region.X+grab, region.Y+10), m)

			x, y := region.X+grab, region.Y+10
			if w.Snapped() || w.Width != 60 || w.Height != 15 || w.Y != y {
				t.Fatalf("snapped=%v %dx%d at y=%d, want a free 60x15 at y=%d", w.Snapped(), w.Width, w.Height, w.Y, y)
			}
			if off := x - w.X; off < 2 || off > 60-10 {
				t.Errorf("pointer at column %d of the title bar", off)
			}
		})
	}
}

// Only the title bar frees a snapped window.
func TestASnappedWindowStaysPutUnderAClick(t *testing.T) {
	m, w := freeWindow(t)
	m.ToggleMaximize(0)
	region := usableForTest(m)

	drag(m, region.X+30, region.Y, region.X+30, region.Y)
	drag(m, region.X+30, region.Y+8, region.X+50, region.Y+12)

	wantRect(t, w, region.X, region.Y, region.W, region.H)
}

func TestDoubleClickOnTheTitleBarMaximizesAndRestores(t *testing.T) {
	m, w := freeWindow(t)
	region := usableForTest(m)

	drag(m, 30, 8, 30, 8)
	drag(m, 30, 8, 30, 8)
	wantRect(t, w, region.X, region.Y, region.W, region.H)

	drag(m, 30, region.Y, 30, region.Y)
	drag(m, 30, region.Y, 30, region.Y)
	wantRect(t, w, 20, 8, 60, 15)
}

func TestDragToTheBottomTakesTheLowerHalf(t *testing.T) {
	m, w := freeWindow(t)
	region := usableForTest(m)
	drag(m, 30, 8, 60, region.Y+region.H-1)

	half := region.H / 2
	wantRect(t, w, region.X, region.Y+half, region.W, region.H-half)
	m.ToggleMaximize(0)
	wantRect(t, w, 20, 8, 60, 15)
}

// The taskbar snaps as soon as the pointer is on it, so a lost release still
// leaves the window snapped, and coming back up frees it.
func TestTheTaskbarSnapsWhileDragging(t *testing.T) {
	m, w := freeWindow(t)
	region := usableForTest(m)
	bar, half := region.Y+region.H, region.H/2

	HandleInput(clickMsg(30, 8), m)
	HandleInput(motionMsg(60, bar), m)
	wantRect(t, w, region.X, region.Y+half, region.W, region.H-half)

	HandleInput(motionMsg(60, 10), m)
	if w.Snapped() || w.Width != 60 || w.Height != 15 || w.Y != 10 {
		t.Fatalf("snapped=%v %dx%d at y=%d after leaving the taskbar", w.Snapped(), w.Width, w.Height, w.Y)
	}

	HandleInput(motionMsg(60, bar), m)
	HandleInput(releaseMsg(60, bar), m)
	wantRect(t, w, region.X, region.Y+half, region.W, region.H-half)
	m.ToggleMaximize(0)
	wantRect(t, w, 20, 8, 60, 15)
}

// Every zone behaves alike: the window takes the zone while the pointer is in
// it, gives its old size back when the pointer leaves, and the maximize button
// returns a dropped one to where the drag began.
func TestEveryZonePreviewsWhileDragging(t *testing.T) {
	probe, _ := freeWindow(t)
	r := usableForTest(probe)
	right, bottom, midX, midY := r.X+r.W-1, r.Y+r.H, r.X+r.W/2, r.Y+r.H/2
	for name, c := range map[string]struct {
		x, y int
		zone app.SnapQuarter
	}{
		"left":         {r.X, midY, app.SnapLeft},
		"right":        {right, midY, app.SnapRight},
		"top":          {midX, r.Y, app.SnapFullScreen},
		"bottom":       {midX, bottom, app.SnapBottom},
		"top left":     {r.X, r.Y, app.SnapTopLeft},
		"top right":    {right, r.Y, app.SnapTopRight},
		"bottom left":  {r.X, bottom, app.SnapBottomLeft},
		"bottom right": {right, bottom, app.SnapBottomRight},
	} {
		t.Run(name, func(t *testing.T) {
			m, w := freeWindow(t)

			HandleInput(clickMsg(30, 8), m)
			HandleInput(motionMsg(c.x, c.y), m)
			if w.SnapZone != int(c.zone) {
				t.Fatalf("zone %d while dragging, want %d", w.SnapZone, c.zone)
			}
			HandleInput(motionMsg(midX, midY), m)
			if w.Snapped() || w.Width != 60 || w.Height != 15 || w.Y != midY {
				t.Fatalf("snapped=%v %dx%d at y=%d after leaving", w.Snapped(), w.Width, w.Height, w.Y)
			}
			HandleInput(motionMsg(c.x, c.y), m)
			HandleInput(releaseMsg(c.x, c.y), m)
			if w.SnapZone != int(c.zone) {
				t.Fatalf("zone %d after the drop, want %d", w.SnapZone, c.zone)
			}
			m.ToggleMaximize(0)
			wantRect(t, w, 20, 8, 60, 15)
		})
	}
}

// A press that starts no drag or resize must not hold back pane sizes: the
// side panel button resizes panes, and its release can go missing.
func TestOnlyAGestureHoldsPaneSizesAfterAPress(t *testing.T) {
	m, w := freeWindow(t)
	app.SetInputHandler(HandleInput)

	m.Update(clickMsg(2, 2))
	if m.AnnounceGestureHeld() {
		t.Error("a press that starts no gesture left pane sizes held")
	}
	m.Update(releaseMsg(2, 2))

	m.Update(clickMsg(w.X+10, w.Y))
	if !m.AnnounceGestureHeld() {
		t.Error("a title bar drag does not hold pane sizes")
	}
}
