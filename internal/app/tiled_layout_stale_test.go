package app

import (
	"fmt"
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/layout"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func nPaneTiledOS(t testing.TB, n, w, h int) *OS {
	t.Helper()
	wins := make([]*terminal.Window, 0, n)
	for i := range n {
		win := newTestWindow(t, fmt.Sprintf("stale-%d-%d", n, i), 40, 20)
		win.Workspace = 1
		wins = append(wins, win)
	}
	m := &OS{
		Settings:         config.Global,
		SharedBorders:    config.Global.SharedBorders,
		PaneGap:          config.Global.PaneGap,
		Windows:          wins,
		FocusedWindow:    0,
		CurrentWorkspace: 1,
		WorkspaceFocus:   map[int]int{},
		WorkspaceTrees:   map[int]*layout.BSPTree{},
		NumWorkspaces:    9,
		Width:            w,
		Height:           h,
		MasterRatio:      0.5,
	}
	tileForTest(m)
	return m
}
