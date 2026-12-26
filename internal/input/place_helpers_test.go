package input

import (
	"github.com/Gaurav-Gosain/tuios/internal/app"
	"github.com/Gaurav-Gosain/tuios/internal/layout"
)

func usableForTest(m *app.OS) layout.Rect {
	return layout.Rect{X: m.PaneLeft(), Y: m.PaneTop(), W: m.PaneWidth(), H: m.PaneHeight()}
}

func tileForTest(m *app.OS) {
	var shown []int
	for i, w := range m.Windows {
		if w.Workspace == m.CurrentWorkspace && !w.Minimized {
			shown = append(shown, i)
		}
	}
	if len(shown) == 0 {
		return
	}
	area := usableForTest(m)
	rects := layout.CalculateMasterStackLayout(len(shown), area.W, area.H, area.Y, 0.5, 0.5, 0)
	for n, i := range shown {
		w, r := m.Windows[i], rects[n]
		w.X, w.Y = area.X+r.X, r.Y
		w.Resize(r.Width, r.Height)
		w.MarkPositionDirty()
	}
	m.MarkAllDirty()
}
