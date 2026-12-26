package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

// TestSidebarFloatingClampRespectsReservedRegion checks a floating pane cannot be
// left hidden under the sidebar: ClampWindowsToView keeps it inside the content
// region.
func TestSidebarFloatingClampRespectsReservedRegion(t *testing.T) {
	const width, height = 120, 40
	withSidebar(t, true, "left", config.SidebarDefaultWidth)

	m := &OS{
		Settings:         config.Global,
		NumWorkspaces:    9,
		CurrentWorkspace: 1,
		WorkspaceFocus:   make(map[int]int),
		Width:            width,
		Height:           height,
	}
	win := &terminal.Window{ID: "float", X: -5, Y: 5, Width: 20, Height: 10, Workspace: 1}
	m.Windows = []*terminal.Window{win}

	m.ClampWindowsToView()

	leftMargin := m.GetLeftMargin()
	minVisibleX := 20
	if win.X+win.Width < leftMargin+minVisibleX {
		t.Errorf("floating window clamped to x=%d (w=%d) is not visible past the sidebar (leftMargin=%d)",
			win.X, win.Width, leftMargin)
	}
	if win.X+win.Width > leftMargin+m.GetContentWidth() {
		t.Errorf("floating window right edge %d exceeds content region %d",
			win.X+win.Width, leftMargin+m.GetContentWidth())
	}
}
