package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/layout"
)

func paneRectsByID(m *OS) map[string]layout.Rect {
	out := make(map[string]layout.Rect, len(m.Windows))
	for _, w := range m.Windows {
		out[w.ID] = layout.Rect{X: w.X, Y: w.Y, W: w.Width, H: w.Height}
	}
	return out
}

func retile(m *OS) {
	tileForTest(m)
	m.CompleteAllAnimations()
}

func requireSurvives(t *testing.T, m *OS, resized map[string]layout.Rect, id string, height bool) {
	t.Helper()
	after := paneRectsByID(m)
	want, got := resized[id], after[id]
	if height && got.H != want.H {
		t.Errorf("the resized pane is %d rows after a retile, want the %d the resize left it at", got.H, want.H)
	}
	if !height && got.W != want.W {
		t.Errorf("the resized pane is %d columns after a retile, want the %d the resize left it at", got.W, want.W)
	}
	for wid, w := range resized {
		g := after[wid]
		if abs(g.X-w.X) > 1 || abs(g.Y-w.Y) > 1 || abs(g.W-w.W) > 1 || abs(g.H-w.H) > 1 {
			t.Errorf("pane %s moved from %+v to %+v on the retile", wid, w, g)
		}
	}
}
