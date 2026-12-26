package layout

import (
	"slices"
)

// MasterParams is everything the master-stack tiler reads besides the region
// and the pane count.
//
// The shape follows dwm and its descendants. The first Count panes are the
// masters and share one column (or one row, with the master on the top or the
// bottom). The rest are the stack and share what is left. Position names the
// side the masters take. Ratio is the masters' share of the region along the
// axis that separates them from the stack.
type MasterParams struct {
	// Position is one of the MasterPosition* values. Anything else,
	// the empty string included, is left.
	Position string
	// Count is how many panes are masters. Zero and below mean one, and a
	// count above the pane count makes every pane a master.
	Count int
	// Ratio is the masters' share. Zero and below mean the default, and the
	// value is clamped to MinSplitRatio..MaxSplitRatio.
	Ratio float64
	// StackRatio is the first stack pane's share when the stack holds exactly
	// two panes in one column or row. Zero and below mean an equal split.
	StackRatio float64
	// Grid lays four or more panes out as an equal grid instead, but only with
	// one master on the left. That is the layout as it was before positions
	// and counts existed, and the default keeps it so nobody's screen changes
	// on an upgrade. Any other position or count asks for a master, and gets
	// one at every pane count.
	Grid bool
	// Gap is the cells kept between neighbours, as for spans.
	Gap int
	// Splits is the share of every other pane the user resized. A list whose
	// length does not match the panes it describes is ignored, and those panes
	// share their space equally. See MasterSplits.
	Splits MasterSplits
}

// MasterSplits is the size of every pane a master-stack workspace lays out,
// as relative weights, so a resize the user made survives the next retile.
//
// The master ratio covers one split and StackRatio one more, for a stack of
// exactly two. Every other split (a third stack pane, a second master, a row
// or a cell of the grid) lived only in the rectangles, and the next retile,
// which a terminal resize always is, put it back to equal shares. The weights
// are what the tiler reads instead of equal shares, so any split the user can
// move is one the layout keeps.
//
// Each list holds one weight per pane (or row) in the order the tiler places
// them, and only the ratio between weights counts. A list is used only while
// its length matches what it describes, so a pane opened or closed returns
// that part of the layout to equal shares rather than to weights that
// belonged to a different set of panes.
type MasterSplits struct {
	// Masters are the masters' shares across the master column or row.
	Masters []float64 `json:"masters,omitempty"`
	// Stack are the stack panes' shares across the stack. With the masters in
	// the centre each side is shared between its own panes.
	Stack []float64 `json:"stack,omitempty"`
	// Rows are the grid rows' shares of the height.
	Rows []float64 `json:"rows,omitempty"`
	// Cells are the grid panes' shares of the width of their row.
	Cells []float64 `json:"cells,omitempty"`
}

// IsZero reports whether the splits say nothing, so every pane takes an
// equal share.
func (s MasterSplits) IsZero() bool {
	return len(s.Masters) == 0 && len(s.Stack) == 0 && len(s.Rows) == 0 && len(s.Cells) == 0
}

// Equal reports whether two sets of splits lay panes out the same way.
func (s MasterSplits) Equal(o MasterSplits) bool {
	return slices.Equal(s.Masters, o.Masters) && slices.Equal(s.Stack, o.Stack) &&
		slices.Equal(s.Rows, o.Rows) && slices.Equal(s.Cells, o.Cells)
}

// Clone returns a copy that shares no backing array with s.
func (s MasterSplits) Clone() MasterSplits {
	return MasterSplits{
		Masters: slices.Clone(s.Masters), Stack: slices.Clone(s.Stack),
		Rows: slices.Clone(s.Rows), Cells: slices.Clone(s.Cells),
	}
}

type masterShape struct {
	grid     bool
	position string
	masters  int
	stack    int
}

func resolveMasterShape(n, w, h int, p MasterParams) masterShape {
	pos := ValidMasterPosition(p.Position)
	k := min(max(p.Count, 1), max(n, 1))
	s := masterShape{position: pos, masters: k, stack: max(n-k, 0)}
	if p.Grid && pos == MasterPositionLeft && k == 1 && n >= 4 {
		s.grid = true
		return s
	}
	if pos == MasterPositionCenter && s.stack < 2 {
		s.position = MasterPositionLeft
	}
	if n == 2 && k == 1 && !MasterStackSideBySide(w, h) {
		switch s.position {
		case MasterPositionLeft:
			s.position = MasterPositionTop
		case MasterPositionRight:
			s.position = MasterPositionBottom
		}
	}
	return s
}

func alongX(pos string) bool {
	return pos != MasterPositionTop && pos != MasterPositionBottom
}

// CalculateMasterLayout returns the master-stack rectangles for n panes in the
// region w by h whose first row is top. The rectangles are in pane order:
// masters first, then the stack.
//
// Every rectangle is inside the region and disjoint from every other one, at
// any size and any pane count, which is the contract CalculateMasterStackLayout
// states at length.
func CalculateMasterLayout(n, w, h, top int, p MasterParams) []TileLayout {
	if n <= 0 {
		return nil
	}
	if n == 1 {
		return []TileLayout{{X: 0, Y: top, Width: w, Height: h}}
	}
	ratio := p.Ratio
	if ratio <= 0 {
		ratio = float64(MasterRatioDefault) / 100
	}
	ratio = clampSplitRatio(ratio)

	shape := resolveMasterShape(n, w, h, p)
	if shape.grid {
		return gridLayout(n, w, h, top, p.Gap, p.Splits)
	}

	alongLen, acrossLen, alongOrigin, acrossOrigin := w, h, 0, top
	if !alongX(shape.position) {
		alongLen, acrossLen, alongOrigin, acrossOrigin = h, w, top, 0
	}
	place := func(along, across span) TileLayout {
		if alongX(shape.position) {
			return TileLayout{X: along.Pos, Y: across.Pos, Width: along.Size, Height: across.Size}
		}
		return TileLayout{X: across.Pos, Y: along.Pos, Width: across.Size, Height: along.Size}
	}

	out := make([]TileLayout, 0, n)
	if shape.stack == 0 {
		for _, c := range weightedSpans(acrossOrigin, acrossLen, n, p.Splits.Masters, p.Gap) {
			out = append(out, place(span{Pos: alongOrigin, Size: alongLen}, c))
		}
		return out
	}
	masterCells := weightedSpans(acrossOrigin, acrossLen, shape.masters, p.Splits.Masters, p.Gap)

	stackCells := func(count int) []span {
		if len(p.Splits.Stack) != count && count == 2 && p.StackRatio > 0 {
			a, b := splitByRatio(acrossOrigin, acrossLen, clampSplitRatio(p.StackRatio), p.Gap)
			return []span{a, b}
		}
		return weightedSpans(acrossOrigin, acrossLen, count, p.Splits.Stack, p.Gap)
	}

	if shape.position == MasterPositionCenter {
		left, master, right := splitThree(alongOrigin, alongLen, ratio, p.Gap)
		for _, c := range masterCells {
			out = append(out, place(master, c))
		}
		rightCount := (shape.stack + 1) / 2
		leftCount := shape.stack / 2
		var rightWeights, leftWeights []float64
		if len(p.Splits.Stack) == shape.stack {
			for i, wt := range p.Splits.Stack {
				if i%2 == 0 {
					rightWeights = append(rightWeights, wt)
				} else {
					leftWeights = append(leftWeights, wt)
				}
			}
		}
		rightCells := weightedSpans(acrossOrigin, acrossLen, rightCount, rightWeights, p.Gap)
		leftCells := weightedSpans(acrossOrigin, acrossLen, leftCount, leftWeights, p.Gap)
		for i := range shape.stack {
			if i%2 == 0 {
				out = append(out, place(right, rightCells[i/2]))
			} else {
				out = append(out, place(left, leftCells[i/2]))
			}
		}
		return out
	}

	near, far := splitByRatio(alongOrigin, alongLen, ratio, p.Gap)
	master, stack := near, far
	if shape.position == MasterPositionRight || shape.position == MasterPositionBottom {
		stack = span{Pos: alongOrigin, Size: far.Size}
		master = span{Pos: alongOrigin + far.Size + (far.Pos - near.Pos - near.Size), Size: near.Size}
	}
	for _, c := range masterCells {
		out = append(out, place(master, c))
	}
	for _, c := range stackCells(shape.stack) {
		out = append(out, place(stack, c))
	}
	return out
}

func splitThree(origin, total int, ratio float64, gap int) (left, middle, right span) {
	if total-2*gap < 3 {
		gap = max((total-3)/2, 0)
	}
	avail := max(total-2*gap, 3)
	mid := min(max(int(float64(avail)*ratio), 1), avail-2)
	rest := avail - mid
	l := rest / 2
	left = span{Pos: origin, Size: l}
	middle = span{Pos: origin + l + gap, Size: mid}
	right = span{Pos: middle.Pos + mid + gap, Size: rest - l}
	return left, middle, right
}

func gridLayout(n, w, h, top, gap int, splits MasterSplits) []TileLayout {
	cols := gridColumns(n)
	rowCount := (n + cols - 1) / cols
	rows := weightedSpans(top, h, rowCount, splits.Rows, gap)
	cellWeights := splits.Cells
	if len(cellWeights) != n {
		cellWeights = nil
	}
	out := make([]TileLayout, 0, n)
	for row := range rowCount {
		inRow := min(cols, n-row*cols)
		var rowWeights []float64
		if cellWeights != nil {
			rowWeights = cellWeights[row*cols : row*cols+inRow]
		}
		cells := weightedSpans(0, w, inRow, rowWeights, gap)
		for col := range inRow {
			out = append(out, TileLayout{X: cells[col].Pos, Y: rows[row].Pos, Width: cells[col].Size, Height: rows[row].Size})
		}
	}
	return out
}
