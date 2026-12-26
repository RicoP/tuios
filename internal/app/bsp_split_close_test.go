package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/layout"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func splitOS(t *testing.T) *OS {
	t.Helper()
	prevAnim := config.Global.Motion
	config.Global.Motion = config.MotionNone
	t.Cleanup(func() { config.Global.Motion = prevAnim })

	m := &OS{
		Settings:         config.Global,
		NumWorkspaces:    9,
		CurrentWorkspace: 1,
		WorkspaceFocus:   make(map[int]int),
		Width:            200,
		Height:           60,
		EffectiveWidth:   200,
		EffectiveHeight:  60,
		Windows:          []*terminal.Window{{ID: "window-0001", Workspace: 1, Width: 200, Height: 60}},
		FocusedWindow:    0,
	}
	tileForTest(m)
	return m
}

func checkWorkspaceLayout(t *testing.T, m *OS, what string) {
	t.Helper()

	visible := map[int]string{}
	for _, w := range m.Windows {
		if w.Workspace == m.CurrentWorkspace && !w.Minimized && !w.IsFloating {
			visible[m.GetWindowIntID(w.ID)] = w.ID
		}
	}

	tree := m.WorkspaceTrees[m.CurrentWorkspace]
	if tree == nil || tree.IsEmpty() {
		if len(visible) > 0 {
			t.Errorf("%s: %d visible panes but no tree to place them", what, len(visible))
		}
		return
	}

	inTree := map[int]bool{}
	for _, id := range tree.GetAllWindowIDs() {
		if _, ok := visible[id]; !ok {
			t.Errorf("%s: the tree still holds window %d, which is gone", what, id)
		}
		inTree[id] = true
	}
	for id, stringID := range visible {
		if !inTree[id] {
			t.Errorf("%s: visible pane %s (%d) has no tile", what, stringID, id)
		}
	}
	if got, want := tree.WindowCount(), len(tree.GetAllWindowIDs()); got != want {
		t.Errorf("%s: the index holds %d windows, the tree holds %d", what, got, want)
	}

	bounds := usableForTest(m)
	covered := map[[2]int]int{}
	for id, r := range tree.ApplyLayout(bounds, m.separatorGap()) {
		if r.W <= 0 || r.H <= 0 {
			t.Errorf("%s: window %d has size %dx%d", what, id, r.W, r.H)
			continue
		}
		if r.X < bounds.X || r.Y < bounds.Y || r.X+r.W > bounds.X+bounds.W || r.Y+r.H > bounds.Y+bounds.H {
			t.Errorf("%s: window %d at %+v escapes the content region %+v", what, id, r, bounds)
			continue
		}
		for y := r.Y; y < r.Y+r.H; y++ {
			for x := r.X; x < r.X+r.W; x++ {
				if other, taken := covered[[2]int{x, y}]; taken {
					t.Fatalf("%s: windows %d and %d overlap at (%d,%d)", what, other, id, x, y)
				}
				covered[[2]int{x, y}] = id
			}
		}
	}
	if len(covered) != bounds.W*bounds.H {
		t.Errorf("%s: the panes cover %d cells of %d, leaving a gap", what, len(covered), bounds.W*bounds.H)
	}
}

func skewTreeRatios(tree *layout.BSPTree, ratio float64) {
	if tree == nil {
		return
	}
	i := 0
	var walk func(n *layout.TileNode)
	walk = func(n *layout.TileNode) {
		if n == nil || n.IsLeaf() {
			return
		}
		if i%2 == 0 {
			n.SplitRatio = ratio
		} else {
			n.SplitRatio = 1 - ratio
		}
		i++
		walk(n.Left)
		walk(n.Right)
	}
	walk(tree.Root)
}
