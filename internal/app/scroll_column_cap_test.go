package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/layout"
)

// TestMaximizeColumnClearsFixedWidth pins the half of MaximizeColumn a fresh
// setup cannot see: a column the resize keys pinned to a fixed cell count
// (FixedWidth > 0) keeps that pin when MaximizeColumn is called, because
// resolveWidth prefers FixedWidth over Proportion. MaximizeColumn has to
// clear it, the way CycleWidth does, or the action looks like it did nothing.
//
// NEGATIVE CONTROL: drop `col.FixedWidth = 0` from MaximizeColumn and the
// width stays pinned at the resize key's last value.
func TestMaximizeColumnClearsFixedWidth(t *testing.T) {
	s := layout.NewScrollingLayout()
	s.Columns = []layout.ScrollColumn{
		{WindowIDs: []int{1}, FixedWidth: 30},
	}
	s.FocusedCol = 0
	s.MaxProportion = 0.9

	s.MaximizeColumn()
	if s.Columns[0].FixedWidth != 0 {
		t.Errorf("MaximizeColumn left FixedWidth at %d, want 0 so resolveWidth reads the new Proportion",
			s.Columns[0].FixedWidth)
	}
	if s.Columns[0].Proportion != 0.9 {
		t.Errorf("MaximizeColumn left Proportion at %v, want 0.9", s.Columns[0].Proportion)
	}
}

// TestScrollingColumnCapConstantsCross is the rule behind the cap: the
// default ceiling must leave the next column peeking in at the edge, and the
// floor of scroll_column_max must still be a usable column width.
func TestScrollingColumnCapConstantsCross(t *testing.T) {
	if config.ScrollColumnWidthCeiling <= config.ScrollColumnWidthMax {
		t.Errorf("the ceiling (%d) must be above the default cap (%d) for scroll_column_max to widen it",
			config.ScrollColumnWidthCeiling, config.ScrollColumnWidthMax)
	}
	if config.ScrollColumnWidthMin < 20 {
		t.Errorf("the floor (%d) is below the narrowest shell", config.ScrollColumnWidthMin)
	}
}
