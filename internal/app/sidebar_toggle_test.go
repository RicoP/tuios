package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
)

// The control beside the clock hides the side panel outright, and brings it
// back at its full width, from the folded strip too.
func TestSidebarPanelToggleLeavesNoColumns(t *testing.T) {
	m := &OS{Settings: config.Global, Width: 160, Height: 40}
	m.Settings.SidebarEnabled = true
	m.Settings.SidebarPosition = "right"
	full := m.GetRightMargin()

	m.ToggleSidebarPanel()
	if got := m.GetRightMargin(); got != 0 {
		t.Fatalf("hidden panel keeps %d columns", got)
	}
	m.ToggleSidebarPanel()
	if got := m.GetRightMargin(); got != full {
		t.Fatalf("shown panel has %d columns, want %d", got, full)
	}

	m.SidebarCollapsed = true
	m.ToggleSidebarPanel()
	if got := m.GetRightMargin(); got != full {
		t.Errorf("folded panel opened to %d columns, want %d", got, full)
	}
}
