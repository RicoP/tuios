package app

import (
	"fmt"
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
)

// TestDefaultSidebarOnNarrowTerminals runs the shipped rail (on, on the right,
// 24 columns wide) and the shipped dock (on top) against screens from wide
// down to tiny. The rail steps down to its narrow and glyph variants and then
// hides, and at no width does it leave the panes fewer than the pane floor.
func TestDefaultSidebarOnNarrowTerminals(t *testing.T) {
	cases := []struct {
		width     int
		wantRail  int
		wantPanes int
	}{
		{200, config.SidebarDefaultWidth, 200 - config.SidebarDefaultWidth},
		{120, config.SidebarDefaultWidth, 120 - config.SidebarDefaultWidth},
		{90, config.SidebarDefaultWidth, 90 - config.SidebarDefaultWidth},
		{89, config.SidebarNarrowWidth, 89 - config.SidebarNarrowWidth},
		{80, config.SidebarNarrowWidth, 80 - config.SidebarNarrowWidth},
		{79, config.SidebarNarrowWidth, 79 - config.SidebarNarrowWidth},
		{60, config.SidebarNarrowWidth, 60 - config.SidebarNarrowWidth},
		{59, config.SidebarGlyphWidth, 59 - config.SidebarGlyphWidth},
		{45, config.SidebarGlyphWidth, 45 - config.SidebarGlyphWidth},
		{40, config.SidebarGlyphWidth, 40 - config.SidebarGlyphWidth},
		{39, 0, 39},
		{20, 0, 20},
		{1, 0, 1},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%d columns", c.width), func(t *testing.T) {
			m := &OS{Settings: config.DefaultSettings(), Width: c.width, Height: 30}
			if got := m.GetSidebarWidth(); got != c.wantRail {
				t.Errorf("rail = %d, want %d", got, c.wantRail)
			}
			if m.GetLeftMargin() != 0 {
				t.Errorf("the rail is on the right, yet the left margin is %d", m.GetLeftMargin())
			}
			if got := m.GetRightMargin(); got != c.wantRail {
				t.Errorf("right margin = %d, want %d", got, c.wantRail)
			}
			if got := m.GetContentWidth(); got != c.wantPanes {
				t.Errorf("pane width = %d, want %d", got, c.wantPanes)
			}
			if c.wantRail > 0 && m.GetContentWidth() < config.SidebarMinPaneFloor {
				t.Errorf("pane width %d is below the floor %d", m.GetContentWidth(), config.SidebarMinPaneFloor)
			}
			if m.GetTopMargin() != 0 || m.GetBottomMargin() != m.Settings.DockHeight() {
				t.Errorf("dock margins top=%d bottom=%d, want the dock at the bottom", m.GetTopMargin(), m.GetBottomMargin())
			}
		})
	}
}
