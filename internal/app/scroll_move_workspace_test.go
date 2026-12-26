package app

import (
	"fmt"
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func scrollingWorkspacesOS(t *testing.T, panes ...int) *OS {
	t.Helper()
	m := sidebarTestOS(t, 200, 40, "left")
	m.sessionLayoutMode = LayoutModeScrolling
	m.NumWorkspaces = 9
	m.Windows = nil
	for i, ws := range panes {
		m.Windows = append(m.Windows, &terminal.Window{
			ID: fmt.Sprintf("p%d", i+1), Width: 80, Height: 30, Workspace: ws,
		})
	}
	m.FocusedWindow = 0
	tileForTest(m)
	m.CompleteAllAnimations()
	return m
}
