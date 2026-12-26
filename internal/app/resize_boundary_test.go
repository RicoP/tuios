package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func twoPaneSideBySide(t *testing.T) (m *OS, left, right *terminal.Window) {
	t.Helper()
	const width, height = 120, 40
	left = newTestWindow(t, "left-000000000000000000000000000001", 60, height)
	right = newTestWindow(t, "right-00000000000000000000000000001", 60, height)
	left.X, left.Y, left.Width, left.Height = 0, 0, 60, height
	right.X, right.Y, right.Width, right.Height = 60, 0, 60, height
	left.Tiled, right.Tiled = true, true
	m = &OS{
		Settings:             config.Global,
		Windows:              []*terminal.Window{left, right},
		FocusedWindow:        1,
		WorkspaceFocus:       map[int]int{},
		WorkspaceHasCustom:   map[int]bool{},
		WorkspaceLayouts:     map[int][]WindowLayout{},
		WorkspaceMasterRatio: map[int]float64{},
		NumWorkspaces:        9,
		Width:                width,
		Height:               height,
	}
	return m, left, right
}
