package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
)

// Only the top edge is a snap zone: a window dropped there is maximized, and a
// window dropped on a side or a corner stays where it was put.
func TestOnlyTheTopEdgeSnaps(t *testing.T) {
	const cols, rows = 120, 40
	m := &OS{Settings: config.Global, Width: cols, Height: rows}

	left, right := m.GetLeftMargin(), m.GetRenderWidth()-m.GetRightMargin()
	top := m.GetTopMargin()
	midX, midY := left+(right-left)/2, top+m.GetUsableHeight()/2

	for _, x := range []int{left, midX, right - 1} {
		if got := m.SnapZoneAt(x, top); got != SnapFullScreen {
			t.Errorf("dropped on the top edge at x=%d: got %v, want SnapFullScreen", x, got)
		}
		if got := m.SnapZoneAt(x, midY); got != NoSnap {
			t.Errorf("dropped mid-height at x=%d: got %v, want NoSnap", x, got)
		}
	}
}
