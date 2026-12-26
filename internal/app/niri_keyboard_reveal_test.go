package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func scrollingOS(t *testing.T, count int) *OS {
	t.Helper()
	m := sidebarTestOS(t, 120, 40, "left")
	m.CurrentWorkspace = 1
	for i := range count {
		m.Windows = append(m.Windows, &terminal.Window{
			ID: string(rune('a' + i)), Width: 80, Height: 30, Workspace: 1,
		})
	}
	m.FocusedWindow = 0
	tileForTest(m)
	return m
}
