package layout

import "testing"

// Every snap on the right reaches the region's right edge, at an odd width too.
func TestRightSnapsReachTheEdge(t *testing.T) {
	region := Rect{X: 3, Y: 1, W: 121, H: 31}
	for _, q := range []Snap{SnapRight, SnapTopRight, SnapBottomRight} {
		if r := SnapBounds(region, q); r.X+r.W != region.X+region.W {
			t.Errorf("snap %d ends at column %d, want %d", q, r.X+r.W, region.X+region.W)
		}
	}
}
