package app

import (
	"fmt"
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
)

func twoWorkspaceOS(t *testing.T, shared bool) *OS {
	t.Helper()
	origShared, origAnim := config.Global.SharedBorders, config.Global.Motion
	origStyle, origASCII, origSidebar := config.Global.BorderStyle, config.Global.UseASCIIOnly, config.Global.SidebarEnabled
	config.Global.SharedBorders = shared
	config.Global.Motion = config.MotionNone
	config.Global.BorderStyle = "rounded"
	config.Global.UseASCIIOnly = false
	config.Global.SidebarEnabled = false
	t.Cleanup(func() {
		config.Global.SharedBorders, config.Global.Motion = origShared, origAnim
		config.Global.BorderStyle, config.Global.UseASCIIOnly = origStyle, origASCII
		config.Global.SidebarEnabled = origSidebar
	})

	m := &OS{
		Settings:             config.Global,
		SharedBorders:        config.Global.SharedBorders,
		PaneGap:              config.Global.PaneGap,
		NumWorkspaces:        9,
		CurrentWorkspace:     1,
		WorkspaceFocus:       make(map[int]int),
		WorkspaceLayouts:     make(map[int][]WindowLayout),
		WorkspaceHasCustom:   make(map[int]bool),
		WorkspaceMasterRatio: make(map[int]float64),
		Width:                120,
		Height:               40,
		FocusedWindow:        0,
	}
	for i := range 2 {
		w := benchWindow(t, fmt.Sprintf("ws1-%d", i), 120, 40)
		w.Workspace, w.Width, w.Height = 1, 120, 40
		m.Windows = append(m.Windows, w)
	}
	other := benchWindow(t, "ws2-0", 120, 40)
	other.Workspace, other.Width, other.Height = 2, 120, 40
	m.Windows = append(m.Windows, other)

	tileForTest(m)
	return m
}

// TestAbandonedGestureLeavesNoWindowFlagged pins the other way a pane can be
// reached carrying state from a gesture that is over. IsBeingManipulated freezes
// a pane at its cached frame, and the release that clears it is exactly what goes
// missing when the user leaves the pane by some other route.
func TestAbandonedGestureLeavesNoWindowFlagged(t *testing.T) {
	abandon := map[string]func(m *OS){
		"workspace-switch": func(m *OS) { m.SwitchToWorkspace(2) },
		"zoom":             func(m *OS) { m.ToggleZoom() },
	}
	for name, leave := range abandon {
		t.Run(name, func(t *testing.T) {
			m := twoWorkspaceOS(t, true)

			m.Resizing = true
			m.InteractionMode = true
			m.DraggedWindowIndex = 0
			m.Windows[0].IsBeingManipulated = true

			leave(m)
			m.pointerDown = false
			m.endGestureWithoutButton()
			m.clearStaleManipulation()

			for _, w := range m.Windows {
				if w.IsBeingManipulated {
					t.Errorf("window %s still flagged as being manipulated after the gesture was abandoned by a %s", w.ID, name)
				}
			}
			if m.Resizing || m.InteractionMode {
				t.Errorf("gesture state survived a %s: Resizing=%v InteractionMode=%v", name, m.Resizing, m.InteractionMode)
			}
		})
	}
}
