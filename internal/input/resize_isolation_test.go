package input

import (
	"fmt"
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/app"
	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/layout"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func isoOS(tb testing.TB, n int) *app.OS {
	tb.Helper()

	prevAnim := config.Global.Motion
	config.Global.Motion = config.MotionNone
	tb.Cleanup(func() { config.Global.Motion = prevAnim })

	m := &app.OS{
		Settings:         config.Global,
		NumWorkspaces:    9,
		CurrentWorkspace: 1,
		WorkspaceFocus:   make(map[int]int),
		SharedBorders:    config.Global.SharedBorders,
		Width:            160,
		Height:           48,
		FocusedWindow:    0,
		PendingResizes:   make(map[string][2]int),

		WorkspaceHasCustom:   make(map[int]bool),
		WorkspaceLayouts:     make(map[int][]app.WindowLayout),
		WorkspaceMasterRatio: make(map[int]float64),
	}

	for i := range n {
		id := fmt.Sprintf("iso-%d-%d", n, i+1)
		ptyData := make(chan struct{}, 1)
		done := make(chan struct{})
		go func() {
			for {
				select {
				case <-ptyData:
				case <-done:
					return
				}
			}
		}()
		tb.Cleanup(func() { close(done) })

		win := terminal.NewDaemonWindow(id, "test", 0, 0, 40, 12, 0, "pty-"+id, ptyData, config.DefaultScrollbackLines)
		if win == nil {
			tb.Fatal("NewDaemonWindow returned nil")
		}
		tb.Cleanup(win.Close)
		win.Workspace = 1
		win.Tiled = m.Settings.SharedBorders
		m.Windows = append(m.Windows, win)
	}

	return m
}

func v(ratio float64, l, r *layout.TileNode) *layout.TileNode {
	return layout.NewInternalNode(layout.SplitVertical, ratio, l, r)
}

func h(ratio float64, l, r *layout.TileNode) *layout.TileNode {
	return layout.NewInternalNode(layout.SplitHorizontal, ratio, l, r)
}

type isoCase struct {
	name     string
	count    int
	build    func(leaf func(int) *layout.TileNode) *layout.TileNode
	pane     int
	edge     layout.ResizeEdge
	affected []int
}

var isoCases = []isoCase{
	{
		name:  "grid/left_column_divider",
		count: 4,
		build: func(leaf func(int) *layout.TileNode) *layout.TileNode {
			return v(0.5, h(0.5, leaf(1), leaf(2)), h(0.5, leaf(3), leaf(4)))
		},
		pane: 1, edge: layout.ResizeEdgeBottom,
		affected: []int{1, 2},
	},
	{
		name:  "grid/right_column_divider",
		count: 4,
		build: func(leaf func(int) *layout.TileNode) *layout.TileNode {
			return v(0.5, h(0.5, leaf(1), leaf(2)), h(0.5, leaf(3), leaf(4)))
		},
		pane: 4, edge: layout.ResizeEdgeTop,
		affected: []int{3, 4},
	},
	{
		name:  "grid/root_divider",
		count: 4,
		build: func(leaf func(int) *layout.TileNode) *layout.TileNode {
			return v(0.5, h(0.5, leaf(1), leaf(2)), h(0.5, leaf(3), leaf(4)))
		},
		pane: 1, edge: layout.ResizeEdgeRight,
		affected: []int{1, 2, 3, 4},
	},
	{
		name:  "tall_left/right_column_divider",
		count: 3,
		build: func(leaf func(int) *layout.TileNode) *layout.TileNode {
			return v(0.5, leaf(1), h(0.5, leaf(2), leaf(3)))
		},
		pane: 2, edge: layout.ResizeEdgeBottom,
		affected: []int{2, 3},
	},
	{
		name:  "three_columns/middle_divider",
		count: 6,
		build: func(leaf func(int) *layout.TileNode) *layout.TileNode {
			return v(0.34, h(0.5, leaf(1), leaf(2)),
				v(0.5, h(0.5, leaf(3), leaf(4)), h(0.5, leaf(5), leaf(6))))
		},
		pane: 3, edge: layout.ResizeEdgeBottom,
		affected: []int{3, 4},
	},
	{
		name:  "three_columns/inner_column_divider",
		count: 6,
		build: func(leaf func(int) *layout.TileNode) *layout.TileNode {
			return v(0.34, h(0.5, leaf(1), leaf(2)),
				v(0.5, h(0.5, leaf(3), leaf(4)), h(0.5, leaf(5), leaf(6))))
		},
		pane: 5, edge: layout.ResizeEdgeLeft,
		affected: []int{3, 4, 5, 6},
	},
	{
		name:  "deep_nest/innermost_divider",
		count: 5,
		build: func(leaf func(int) *layout.TileNode) *layout.TileNode {
			return v(0.4, leaf(1), h(0.6, h(0.5, leaf(2), v(0.5, leaf(3), leaf(4))), leaf(5)))
		},
		pane: 3, edge: layout.ResizeEdgeRight,
		affected: []int{3, 4},
	},
}

type geom map[string][4]int

func geomOf(m *app.OS) geom {
	g := make(geom, len(m.Windows))
	for _, w := range m.Windows {
		g[w.ID] = [4]int{w.X, w.Y, w.Width, w.Height}
	}
	return g
}

func checkIsolation(t *testing.T, label string, c isoCase, m *app.OS, before, after geom) {
	t.Helper()

	inSubtree := make(map[string]bool, len(c.affected))
	for _, p := range c.affected {
		inSubtree[m.Windows[p-1].ID] = true
	}

	changed := false
	for id, b := range before {
		a := after[id]
		if inSubtree[id] {
			if a != b {
				changed = true
			}
			continue
		}
		if a != b {
			t.Errorf("%s: pane %s is outside the dragged divider's subtrees but moved: %v -> %v",
				label, id, b, a)
		}
	}
	if !changed {
		t.Errorf("%s: the resize did not move any pane; the drag was a no-op", label)
	}
}

func checkSurvivesRetile(t *testing.T, label string, m *app.OS, after geom) {
	t.Helper()

	frameBefore := m.View().Content
	tileForTest(m)
	for id, want := range after {
		var got [4]int
		for _, w := range m.Windows {
			if w.ID == id {
				got = [4]int{w.X, w.Y, w.Width, w.Height}
			}
		}
		if got != want {
			t.Errorf("%s: retile moved pane %s: %v -> %v; the resize was not committed to the tree",
				label, id, want, got)
		}
	}
	if frameAfter := m.View().Content; frameAfter != frameBefore {
		t.Errorf("%s: the composed frame changed across a retile that should have been a no-op", label)
	}
}
