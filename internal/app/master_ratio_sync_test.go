package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/layout"
)

func ratioClient(t *testing.T) *OS {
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
		MasterRatio:          config.Global.MasterRatioFraction(),
	}
	closeWindowsAtEnd(t, m)
	return m
}
