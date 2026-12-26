package app

import (
	"fmt"
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/layout"
	"github.com/Gaurav-Gosain/tuios/internal/session"
)

func customClient(t *testing.T, name string) *OS {
	t.Helper()
	m := &OS{
		Settings:             config.Global,
		SharedBorders:        config.Global.SharedBorders,
		PaneGap:              config.Global.PaneGap,
		WorkspaceLayouts:     map[int][]WindowLayout{},
		WorkspaceMasterRatio: map[int]float64{},
		WorkspaceHasCustom:   map[int]bool{},
		WorkspaceFocus:       map[int]int{},
		WorkspaceTrees:       map[int]*layout.BSPTree{},
		CurrentWorkspace:     1,
		NumWorkspaces:        9,
		Width:                160,
		Height:               40,
		MasterRatio:          config.Global.MasterRatioFraction(),
		FocusedWindow:        -1,
	}
	closeWindowsAtEnd(t, m)
	for i := range 2 {
		w := benchWindow(t, fmt.Sprintf("%s-w%d", name, i), 80, 40)
		w.Workspace, w.Width, w.Height = 3, 80, 40
		m.Windows = append(m.Windows, w)
	}
	return m
}

func paneWidths(m *OS) string {
	out := ""
	for _, w := range m.Windows {
		if out != "" {
			out += "/"
		}
		out += fmt.Sprint(w.Width)
	}
	return out
}

func pushedWidths(s *session.SessionState) string {
	out := ""
	for _, w := range s.Windows {
		if out != "" {
			out += "/"
		}
		out += fmt.Sprint(w.Width)
	}
	return out
}

func noAnimations(t *testing.T) {
	t.Helper()
	prev := config.Global.Motion
	t.Cleanup(func() { config.Global.Motion = prev })
	config.Global.Motion = config.MotionNone
}
