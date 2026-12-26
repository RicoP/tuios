package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
)

func borderModeOS(t *testing.T, n int, shared, animations bool) *OS {
	t.Helper()
	origShared, origAnim := config.Global.SharedBorders, config.Global.Motion
	origStyle, origASCII := config.Global.BorderStyle, config.Global.UseASCIIOnly
	origSidebar := config.Global.SidebarEnabled
	config.Global.SharedBorders = shared
	config.Global.SetAnimationsOn(animations)
	config.Global.BorderStyle = "rounded"
	config.Global.UseASCIIOnly = false
	config.Global.SidebarEnabled = false
	t.Cleanup(func() {
		config.Global.SharedBorders = origShared
		config.Global.Motion = origAnim
		config.Global.BorderStyle = origStyle
		config.Global.UseASCIIOnly = origASCII
		config.Global.SidebarEnabled = origSidebar
	})

	m := &OS{
		Settings:         config.Global,
		SharedBorders:    config.Global.SharedBorders,
		PaneGap:          config.Global.PaneGap,
		NumWorkspaces:    9,
		CurrentWorkspace: 1,
		WorkspaceFocus:   make(map[int]int),
		Width:            120,
		Height:           40,
		FocusedWindow:    0,
	}
	for i := range n {
		w := benchWindow(t, fmt.Sprintf("border-%d-%d", n, i), 120, 40)
		w.Workspace = 1
		w.Width, w.Height = 120, 40
		m.Windows = append(m.Windows, w)
	}
	tileForTest(m)
	return m
}

func frameGrid(t *testing.T, m *OS) [][]rune {
	t.Helper()
	plain := stripANSIForTrace(fmt.Sprint(m.GetCanvas(false).Render()))
	var g [][]rune
	for line := range strings.SplitSeq(plain, "\n") {
		g = append(g, []rune(line))
	}
	return g
}
