package input

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/app"
)

// The + after the task list is drawn and answers a click where it is drawn.
func TestDockPlusSitsAfterTheTasks(t *testing.T) {
	m, _, _ := twoPaneBSP(t)
	m.View()

	y := m.Height - 1
	lastTask, plus := -1, -1
	for x := range m.Width {
		if m.DockItemAt(x, y) >= 0 {
			lastTask = x
		}
		if plus < 0 && m.DockCustomComponentAt(x, y) == app.DockNewWindow {
			plus = x
		}
	}
	if lastTask < 0 || plus <= lastTask {
		t.Fatalf("last task ends at %d, the plus starts at %d", lastTask, plus)
	}
}
