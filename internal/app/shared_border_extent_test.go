package app

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/layout"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func extentOS(t *testing.T, n int, dock, sidebar string) *OS {
	t.Helper()
	return extentOSStyled(t, n, dock, sidebar, "rounded")
}

func extentOSStyled(t *testing.T, n int, dock, sidebar, borderStyle string) *OS {
	t.Helper()
	shared, anim, ascii := config.Global.SharedBorders, config.Global.Motion, config.Global.UseASCIIOnly
	style, dockPos := config.Global.BorderStyle, config.Global.DockbarPosition
	sidebarOn, sidebarPos := config.Global.SidebarEnabled, config.Global.SidebarPosition
	config.Global.SharedBorders = true
	config.Global.Motion = config.MotionNone
	config.Global.UseASCIIOnly = false
	config.Global.BorderStyle = borderStyle
	config.Global.DockbarPosition = dock
	config.Global.SidebarEnabled = sidebar != ""
	if sidebar != "" {
		config.Global.SidebarPosition = sidebar
	}
	t.Cleanup(func() {
		config.Global.SharedBorders, config.Global.Motion, config.Global.UseASCIIOnly = shared, anim, ascii
		config.Global.BorderStyle, config.Global.DockbarPosition = style, dockPos
		config.Global.SidebarEnabled, config.Global.SidebarPosition = sidebarOn, sidebarPos
	})

	m := &OS{
		Settings:         config.Global,
		SharedBorders:    config.Global.SharedBorders,
		PaneGap:          config.Global.PaneGap,
		Windows:          make([]*terminal.Window, 0, n),
		FocusedWindow:    0,
		WorkspaceFocus:   map[int]int{},
		WorkspaceTrees:   map[int]*layout.BSPTree{},
		NumWorkspaces:    9,
		CurrentWorkspace: 1,
		Width:            160,
		Height:           48,
		MasterRatio:      0.5,
	}
	for i := range n {
		win := newTestWindow(t, fmt.Sprintf("extent-%s-%s-%s-%d-%d", borderStyle, dock, sidebar, n, i), 40, 20)
		win.Workspace = 1
		m.Windows = append(m.Windows, win)
	}
	tileForTest(m)
	return m
}

func frameCells(t *testing.T, m *OS) [][]rune {
	t.Helper()
	var g [][]rune
	for line := range strings.SplitSeq(lipgloss.Sprint(m.GetCanvas(true).Render()), "\n") {
		g = append(g, []rune(ansi.Strip(line)))
	}
	return g
}

func sidebarName(side string) string {
	if side == "" {
		return "no-sidebar"
	}
	return side + "-sidebar"
}
