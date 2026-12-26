package app

import (
	"sort"
)

func tiledColumns(m *OS) []struct{ X, Y, W, H int } {
	var out []struct{ X, Y, W, H int }
	for _, w := range m.Windows {
		if w.Workspace == m.CurrentWorkspace {
			out = append(out, struct{ X, Y, W, H int }{w.X, w.Y, w.Width, w.Height})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].X < out[j].X })
	return out
}
