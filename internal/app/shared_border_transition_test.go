package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/layout"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func restoreTransitionConfig(t *testing.T) {
	t.Helper()
	shared, anim := config.Global.SharedBorders, config.Global.Motion
	dock, style, ascii := config.Global.DockbarPosition, config.Global.BorderStyle, config.Global.UseASCIIOnly
	config.Global.DockbarPosition = "bottom"
	config.Global.BorderStyle = "rounded"
	config.Global.UseASCIIOnly = false
	t.Cleanup(func() {
		config.Global.SharedBorders, config.Global.Motion = shared, anim
		config.Global.DockbarPosition, config.Global.BorderStyle, config.Global.UseASCIIOnly = dock, style, ascii
	})
}

func newTransitionWindow(t *testing.T, i int) *terminal.Window {
	t.Helper()
	win := newTestWindow(t, fmt.Sprintf("tw-%d", i), 40, 12)
	win.Workspace = 1
	return win
}

func settle(m *OS) {
	for range 200 {
		if len(m.Animations) == 0 {
			return
		}
		seekTransition(m, 1)
	}
}

func seekTransition(m *OS, f float64) {
	now := time.Now()
	for _, a := range m.Animations {
		a.StartTime = now.Add(-time.Duration(float64(a.Duration) * f))
	}
	m.UpdateAnimations()
}

var transitionSteps = []float64{0, 0.2, 0.4, 0.6, 0.8, 0.999}

func onSomePaneEdge(stack []layout.Rect, x, y int) bool {
	for depth, r := range stack {
		onRing := x >= r.X-1 && x <= r.X+r.W && y >= r.Y-1 && y <= r.Y+r.H &&
			(x == r.X-1 || x == r.X+r.W || y == r.Y-1 || y == r.Y+r.H)
		if !onRing {
			continue
		}
		covered := false
		for above := depth + 1; above < len(stack); above++ {
			a := stack[above]
			if x >= a.X && x < a.X+a.W && y >= a.Y && y < a.Y+a.H {
				covered = true
				break
			}
		}
		if !covered {
			return true
		}
	}
	return false
}
