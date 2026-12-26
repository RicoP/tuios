package app

import (
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func zoomAndSettle(m *OS, i int) {
	m.FocusedWindow = i
	m.ToggleZoom()
	m.CompleteAllAnimations()
}

func smallestGapBetweenPanes(m *OS) int {
	best := -1
	for _, a := range m.Windows {
		for _, b := range m.Windows {
			if a == b || a.Workspace != m.CurrentWorkspace || b.Workspace != m.CurrentWorkspace {
				continue
			}
			if b.X <= a.X+a.Width {
				continue
			}
			if a.Y >= b.Y+b.Height || b.Y >= a.Y+a.Height {
				continue
			}
			if d := b.X - (a.X + a.Width); best < 0 || d < best {
				best = d
			}
		}
	}
	return best
}

func neighbourSides(m *OS, w *terminal.Window) (left, right, top, bottom bool) {
	x, y := w.X-m.GetLeftMargin(), w.Y-m.GetTopMargin()
	return x > 0, x+w.Width < m.GetContentWidth(), y > 0, y+w.Height < m.GetUsableHeight()
}
