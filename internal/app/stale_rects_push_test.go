package app

import (
	"github.com/Gaurav-Gosain/tuios/internal/layout"
	"github.com/Gaurav-Gosain/tuios/internal/session"
)

func windowRects(m *OS) map[string]layout.Rect {
	out := make(map[string]layout.Rect, len(m.Windows))
	for _, w := range m.Windows {
		out[w.ID] = layout.Rect{X: w.X, Y: w.Y, W: w.Width, H: w.Height}
	}
	return out
}

func stateRects(st *session.SessionState) map[string]layout.Rect {
	out := make(map[string]layout.Rect, len(st.Windows))
	for _, w := range st.Windows {
		out[w.ID] = layout.Rect{X: w.X, Y: w.Y, W: w.Width, H: w.Height}
	}
	return out
}

func sameRects(a, b map[string]layout.Rect) bool {
	if len(a) != len(b) {
		return false
	}
	for id, r := range a {
		if b[id] != r {
			return false
		}
	}
	return true
}
