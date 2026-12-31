package layout

import "math"

// SnapMinWidth and SnapMinHeight are the smallest a pivot may make a snapped
// window.
const (
	SnapMinWidth  = 8
	SnapMinHeight = 4
)

// Pivot is where the columns and rows of the snapped windows meet, as an
// offset from the middle of the region in fractions of its size. The zero
// value is the middle.
type Pivot struct {
	DX float64 `json:"dx,omitempty"`
	DY float64 `json:"dy,omitempty"`
}

// Clamp keeps the pivot far enough from the edges of region for every snapped
// window to have its least size.
func (p Pivot) Clamp(region Rect) Pivot {
	limit := func(d float64, size, least int) float64 {
		most := max(0.5-float64(least)/float64(max(size, 1)), 0)
		return min(max(d, -most), most)
	}
	return Pivot{DX: limit(p.DX, region.W, SnapMinWidth), DY: limit(p.DY, region.H, 2*SnapMinHeight)}
}

// SnapSet is the snap zones that have a window to show.
type SnapSet uint32

// With is the set with q in it.
func (s SnapSet) With(q Snap) SnapSet { return s | 1<<q }

// Has reports whether q is in the set.
func (s SnapSet) Has(q Snap) bool { return s&(1<<q) != 0 }

// SnapRect is the rectangle of zone q in region, given the other zones in use.
//
// Each column holds a top corner, a side and a bottom corner. A side takes
// what the corners of its column leave, with a weight of two against one for
// each corner at a centred pivot. Corners without a side keep to their own
// part. The bottom zone takes what is under the pivot, and while it is in use
// the columns share what is over it, by the weights of a centred pivot.
func SnapRect(region Rect, pivot Pivot, used SnapSet, q Snap) Rect {
	var column [3]Snap
	left := false
	pivot = pivot.Clamp(region)
	upper := region.H/2 + int(math.Round(pivot.DY*float64(region.H)))
	if region.H >= 4*SnapMinHeight {
		upper = min(max(upper, 3*SnapMinHeight), region.H-SnapMinHeight)
	}

	switch q {
	case SnapBottom:
		return Rect{X: region.X, Y: region.Y + upper, W: region.W, H: region.H - upper}
	case SnapTopLeft, SnapLeft, SnapBottomLeft:
		column, left = [3]Snap{SnapTopLeft, SnapLeft, SnapBottomLeft}, true
	case SnapTopRight, SnapRight, SnapBottomRight:
		column = [3]Snap{SnapTopRight, SnapRight, SnapBottomRight}
	default:
		return SnapBounds(region, q)
	}
	used = used.With(q)

	split := region.W/2 + int(math.Round(pivot.DX*float64(region.W)))
	if region.W >= 2*SnapMinWidth {
		split = min(max(split, SnapMinWidth), region.W-SnapMinWidth)
	}
	r := Rect{X: region.X, Y: region.Y, W: split, H: region.H}
	if !left {
		r.X, r.W = region.X+split, region.W-split
	}

	var weight [3]float64
	height := region.H
	switch {
	case used.Has(SnapBottom):
		height = upper
		weight = columnWeights(used, column, 0.5)
	case used.Has(column[1]):
		weight = columnWeights(used, column, 0.5+pivot.DY)
	default:
		row := region.H/2 + int(math.Round(pivot.DY*float64(region.H)))
		if q == column[0] {
			r.H = row
		} else {
			r.Y, r.H = region.Y+row, region.H-row
		}
		return r
	}

	total := weight[0] + weight[1] + weight[2]
	before := 0.0
	for i, zone := range column {
		if zone == q {
			top := int(math.Round(before / total * float64(height)))
			bottom := int(math.Round((before + weight[i]) / total * float64(height)))
			r.Y, r.H = region.Y+top, bottom-top
			break
		}
		before += weight[i]
	}
	return r
}

func columnWeights(used SnapSet, column [3]Snap, share float64) [3]float64 {
	weight := [3]float64{2 * share, 2, 2 * (1 - share)}
	for i, zone := range column {
		if !used.Has(zone) {
			weight[i] = 0
		}
	}
	return weight
}
