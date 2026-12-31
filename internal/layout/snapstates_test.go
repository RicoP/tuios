package layout

import "testing"

// The heights of a column for each mix of zones, on a region 120 wide and 48
// high.
func TestSnapRectSharesAColumnByWeight(t *testing.T) {
	region := Rect{W: 120, H: 48}
	set := func(zones ...Snap) (s SnapSet) {
		for _, z := range zones {
			s = s.With(z)
		}
		return s
	}
	for _, c := range []struct {
		name  string
		used  SnapSet
		pivot Pivot
		want  map[Snap][2]int
	}{
		{"side alone", set(SnapRight), Pivot{}, map[Snap][2]int{SnapRight: {0, 48}}},
		{"top and side", set(SnapTopRight, SnapRight), Pivot{}, map[Snap][2]int{SnapTopRight: {0, 16}, SnapRight: {16, 32}}},
		{"side and bottom", set(SnapRight, SnapBottomRight), Pivot{}, map[Snap][2]int{SnapRight: {0, 32}, SnapBottomRight: {32, 16}}},
		{"all three", set(SnapTopRight, SnapRight, SnapBottomRight), Pivot{}, map[Snap][2]int{SnapTopRight: {0, 12}, SnapRight: {12, 24}, SnapBottomRight: {36, 12}}},
		{"pivot up", set(SnapTopRight, SnapRight, SnapBottomRight), Pivot{DY: -0.25}, map[Snap][2]int{SnapTopRight: {0, 6}, SnapRight: {6, 24}, SnapBottomRight: {30, 18}}},
		{"corner alone", set(SnapTopRight), Pivot{}, map[Snap][2]int{SnapTopRight: {0, 24}}},
		{"two corners", set(SnapTopRight, SnapBottomRight), Pivot{DY: 0.25}, map[Snap][2]int{SnapTopRight: {0, 36}, SnapBottomRight: {36, 12}}},
		{"under the bottom zone", set(SnapBottom, SnapTopRight, SnapRight, SnapBottomRight), Pivot{DY: 0.25}, map[Snap][2]int{SnapTopRight: {0, 9}, SnapRight: {9, 18}, SnapBottomRight: {27, 9}, SnapBottom: {36, 12}}},
		{"bottom zone, two corners", set(SnapBottom, SnapTopRight, SnapBottomRight), Pivot{}, map[Snap][2]int{SnapTopRight: {0, 12}, SnapBottomRight: {12, 12}}},
		{"bottom zone, top and side", set(SnapBottom, SnapTopRight, SnapRight), Pivot{}, map[Snap][2]int{SnapTopRight: {0, 8}, SnapRight: {8, 16}}},
		{"bottom zone, pivot up", set(SnapBottom, SnapRight), Pivot{DY: -0.25}, map[Snap][2]int{SnapRight: {0, 12}, SnapBottom: {12, 36}}},
	} {
		for zone, want := range c.want {
			if r := SnapRect(region, c.pivot, c.used, zone); r.Y != want[0] || r.H != want[1] {
				t.Errorf("%s: zone %d at row %d height %d, want row %d height %d", c.name, zone, r.Y, r.H, want[0], want[1])
			}
		}
	}
}

// The pivot moves the columns, and stops while each still has its least size.
func TestSnapRectFollowsThePivotSideways(t *testing.T) {
	region := Rect{X: 2, W: 121, H: 40}
	left := SnapRect(region, Pivot{}, 0, SnapLeft)
	right := SnapRect(region, Pivot{}, 0, SnapRight)
	if left.W != 60 || right.X != 62 || right.W != 61 {
		t.Errorf("centred: left %+v right %+v", left, right)
	}
	for _, d := range []float64{-5, 5} {
		l := SnapRect(region, Pivot{DX: d, DY: d}, SnapSet(0).With(SnapTopLeft).With(SnapBottomLeft).With(SnapLeft), SnapTopLeft)
		r := SnapRect(region, Pivot{DX: d, DY: d}, 0, SnapRight)
		if l.W < SnapMinWidth || r.W < SnapMinWidth || l.H < SnapMinHeight || l.W+r.W != region.W {
			t.Errorf("pivot %v: left %+v right %+v", d, l, r)
		}
	}
}
