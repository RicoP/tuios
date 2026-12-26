package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

// TestGuestCellsExcusesOnlyAPaneInFront is the guard in the other direction.
// The escape reads the pane rectangles and nothing else, so a divider, a toast,
// a tooltip or a scrollbar reaching into a pane is still a violation: none of
// them is a pane, and none of them can put a rectangle in this list.
func TestGuestCellsExcusesOnlyAPaneInFront(t *testing.T) {
	m := gapTestOS(t, 2)
	front, back := m.Windows[0], m.Windows[1]
	back.X, back.Y, back.Width, back.Height = 10, 0, 20, 10
	front.X, front.Y, front.Width, front.Height = 10, 0, 20, 10

	panes := visibleFuzzPanes(m)
	if !coveredByAPaneAbove(m, panes, 0, back.X, back.Y, 9) {
		t.Error("a pane stacked under another one is not reported as covered")
	}
	if coveredByAPaneAbove(m, panes, 1, front.X, front.Y, 9) {
		t.Error("the pane in front is reported as covered by the one behind it")
	}

	if coveredByAPaneAbove(m, panes, 0, back.X+30, back.Y, 9) {
		t.Error("a cell outside every other pane is reported as covered")
	}
}

// TestPaneDrawOrderMatchesTheCompositor pins the ordering the escape depends on:
// a floating pane sits above the separators, and two panes at the same depth are
// settled by the order the compositor appends their layers.
func TestPaneDrawOrderMatchesTheCompositor(t *testing.T) {
	plain := &terminal.Window{}
	later := &terminal.Window{}
	floating := &terminal.Window{IsFloating: true}
	raised := &terminal.Window{Z: 3}

	if !fuzzPaneDrawsAbove(later, 1, plain, 0) {
		t.Error("the pane appended later does not draw above the one before it")
	}
	if fuzzPaneDrawsAbove(plain, 0, later, 1) {
		t.Error("the pane appended first draws above the one after it")
	}
	if !fuzzPaneDrawsAbove(floating, 0, raised, 1) {
		t.Error("a floating pane does not draw above a raised tiled one")
	}
	if got, want := fuzzPaneZ(floating), config.ZIndexFloating; got != want {
		t.Errorf("a floating pane sits at z %d, the compositor puts it at %d", got, want)
	}
}
