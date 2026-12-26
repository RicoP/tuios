package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

type division struct {
	a, b     *terminal.Window
	cells    int
	vertical bool
}

func wantCells(d division) int {
	if d.a.Tiled && d.b.Tiled {
		return 1
	}
	return 0
}

func paneDivisions(m *OS) []division {
	var vis []*terminal.Window
	for _, w := range m.Windows {
		if w.Workspace == m.CurrentWorkspace && !w.Minimized && !w.IsFloating {
			vis = append(vis, w)
		}
	}
	var out []division
	for _, a := range vis {
		for _, b := range vis {
			if a == b {
				continue
			}
			if b.X > a.X && a.Y < b.Y+b.Height && b.Y < a.Y+a.Height {
				if g := b.X - (a.X + a.Width); g >= 0 && g <= 2 {
					out = append(out, division{a: a, b: b, cells: g, vertical: true})
				}
			}
			if b.Y > a.Y && a.X < b.X+b.Width && b.X < a.X+a.Width {
				if g := b.Y - (a.Y + a.Height); g >= 0 && g <= 2 {
					out = append(out, division{a: a, b: b, cells: g})
				}
			}
		}
	}
	return out
}

func checkDivisions(t *testing.T, m *OS, label string) {
	t.Helper()
	for _, d := range paneDivisions(m) {
		if want := wantCells(d); d.cells != want {
			t.Errorf("%s: division between %s and %s holds %d cells, want %d (tiled %v/%v)",
				label, d.a.ID, d.b.ID, d.cells, want, d.a.Tiled, d.b.Tiled)
		}
	}
}
