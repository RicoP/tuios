package app

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/session"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

// Sides snap to halves and corners to quarters. The top row between the
// corners maximizes, and the rows just under it do nothing.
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
		{midX, top, SnapFullScreen},
		{midX, top + 1, NoSnap},
		{midX, midY, NoSnap},
		{midX, bottom, SnapBottom},
		{midX, bottom - 1, NoSnap},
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

// A snapped window's title bar is one capsule across its width, with no border
// corners, and its buttons answer where they are drawn.
func TestSnappedTitleBarSpansTheWindow(t *testing.T) {
	m := &OS{Settings: config.DefaultSettings(), Width: 120, Height: 40, CurrentWorkspace: 1, WorkspaceFocus: map[int]int{}}
	w := newTestWindow(t, "bar", 40, 12)
	w.Workspace = 1
	w.SnapZone = int(SnapFullScreen)
	w.CustomName = "htop"
	m.Windows = []*terminal.Window{w}

	row := []rune(ansi.Strip(m.snappedTitleBar(w, true, lipgloss.Color("#7dd3fc"))))
	s := &m.Settings
	if len(row) != w.Width || string(row[0]) != s.GetWindowPillLeft() || string(row[len(row)-1]) != s.GetWindowPillRight() {
		t.Fatalf("title bar %q is %d cells, want a %d cell capsule", string(row), len(row), w.Width)
	}
	if text := string(row); !strings.Contains(text, "htop") || strings.ContainsAny(text, "╭╮─") {
		t.Errorf("title bar %q", text)
	}
	rects := m.windowButtonRects[w.ID]
	if len(rects) != 3 || rects[2].Action != WindowButtonClose || rects[2].X+rects[2].W != w.X+w.Width-1 {
		t.Errorf("buttons %+v", rects)
	}
}

// A snapped window's rectangle comes from its zone, whatever an older state
// from the daemon says: the daemon can echo the layout of a side panel that
// has since closed.
func TestASnappedWindowIgnoresStaleDaemonGeometry(t *testing.T) {
	m := &OS{Settings: config.DefaultSettings(), Width: 120, Height: 40, CurrentWorkspace: 1, WorkspaceFocus: map[int]int{}}
	m.Settings.Motion = config.MotionNone
	w := newTestWindow(t, "stale", 40, 12)
	w.Workspace = 1
	m.Windows = []*terminal.Window{w}
	m.Snap(0, SnapTopLeft)
	m.landSnapAnimations()
	width := w.Width

	m.updateWindowFromState(w, &session.WindowState{ID: w.ID, Workspace: 1, Width: width + 12, Height: w.Height, SnapZone: w.SnapZone})
	if w.Width != width {
		t.Errorf("the stale state made the window %d wide, want %d", w.Width, width)
	}

	w.Resize(width+12, w.Height)
	m.settleSnapped()
	if w.Width != width {
		t.Errorf("window stayed %d wide, want %d", w.Width, width)
	}
}

// A snapped window shows its state before its name, in white on black, in the
// title bar and the taskbar. A floating window shows no symbol.
func TestSnappedWindowsShowTheirStateBeforeTheName(t *testing.T) {
	m := &OS{Settings: config.DefaultSettings(), Width: 120, Height: 40, CurrentWorkspace: 1, WorkspaceFocus: map[int]int{}}
	w := newTestWindow(t, "icon", 60, 12)
	w.Workspace = 1
	w.CustomName = "htop"
	m.Windows = []*terminal.Window{w}

	if items := m.getDockItems(); len(items) != 1 || items[0].Label != " htop " {
		t.Fatalf("a floating window's taskbar entry is %+v", items)
	}
	w.SnapZone = int(SnapTopLeft)
	if label := m.getDockItems()[0].Label; label != " ▘ htop " {
		t.Errorf("taskbar entry %q, want the top left symbol before the name", label)
	}
	bar := m.snappedTitleBar(w, true, lipgloss.Color("#3366cc"))
	if !strings.Contains(ansi.Strip(bar), "▘ htop") || !strings.Contains(bar, paintSnapIcon("▘")) {
		t.Errorf("title bar %q has no white on black symbol before the name", bar)
	}
}

// The cursor sits on the content, which starts one column further left once a
// snapped window drops its side borders.
func TestSnappedWindowCursorSitsOnItsContent(t *testing.T) {
	m := &OS{Settings: config.DefaultSettings(), Width: 120, Height: 40, CurrentWorkspace: 1, WorkspaceFocus: map[int]int{}}
	w := newTestWindow(t, "cursor", 60, 12)
	w.Workspace = 1
	w.X, w.Y = 10, 5
	m.Windows = []*terminal.Window{w}
	m.FocusedWindow = 0
	m.Mode = TerminalMode
	if _, err := w.Terminal.Write([]byte("abc")); err != nil {
		t.Fatal(err)
	}

	if c, _ := m.paneCursor(); c == nil || c.X != 14 || c.Y != 6 {
		t.Fatalf("floating cursor at %+v, want 14,6", c)
	}
	w.SnapZone = int(SnapLeft)
	if c, _ := m.paneCursor(); c == nil || c.X != 13 || c.Y != 6 {
		t.Errorf("snapped cursor at %+v, want 13,6", c)
	}
}
