package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
)

// TestOpeningAPaneWhileZoomedGivesItTheZoom is the report: creating a window
// while zoomed bugged the layout out.
//
// This drives the daemon path, which is the one a session actually takes: the
// daemon creates the pane and marks it Unplaced, the client places it, and the
// focus arrives by assignment rather than through FocusWindow. So the handover
// that key presses get never ran, and the new pane was focused underneath
// somebody else's zoom, which is a pane you are typing into and cannot see.
func TestOpeningAPaneWhileZoomedGivesItTheZoom(t *testing.T) {
	for _, size := range []int{100, 85} {
		name := "full"
		if size < 100 {
			name = "camera"
		}
		t.Run(name, func(t *testing.T) {
			prev := config.Global.Motion
			config.Global.Motion = config.MotionNone
			defer func() { config.Global.Motion = prev }()

			h := newOpenAnimHarness(t, 120, 40)
			h.m.Settings.ZoomSize = size
			h.m.Settings.Aspects[config.AspectZoom].Off = true
			h.createWindow(t)
			h.createWindow(t)

			first := h.m.Windows[0]
			h.m.FocusedWindow = 0
			h.m.ToggleZoom()
			h.m.CompleteAllAnimations()
			if !first.Zoomed {
				t.Fatal("setup: the pane did not zoom")
			}
			h.state = h.m.BuildSessionState()
			h.state.Version = h.next + 1

			h.createWindow(t)
			h.m.CompleteAllAnimations()

			fresh := h.m.Windows[len(h.m.Windows)-1]
			if h.m.GetFocusedWindow() != fresh {
				t.Fatal("the new pane is not focused")
			}
			if !fresh.Zoomed {
				t.Error("the new pane is focused underneath somebody else's zoom")
			}
			if first.Zoomed {
				t.Error("the pane that had the zoom kept it")
			}
			zoomedCount := 0
			for _, w := range h.m.Windows {
				if w.Zoomed {
					zoomedCount++
				}
			}
			if zoomedCount != 1 {
				t.Errorf("%d panes hold the zoom, want one", zoomedCount)
			}

			if fresh.Width <= 0 || fresh.Height <= 0 {
				t.Fatalf("the new pane is %dx%d", fresh.Width, fresh.Height)
			}
			if fresh.Width > h.m.GetContentWidth() || fresh.Height > h.m.GetUsableHeight() {
				t.Errorf("the new pane is %dx%d, larger than the %dx%d region",
					fresh.Width, fresh.Height, h.m.GetContentWidth(), h.m.GetUsableHeight())
			}
		})
	}
}

// TestTheHandoverOnACreationReachesTheDaemon is the second half of the report:
// creating a pane while zoomed still bugged out after the handover was added.
//
// Which pane is zoomed is session state. The retile that absorbs a creation
// pushes, and the handover runs after it, so the handover lived on this client
// alone: the daemon went on believing the old pane was zoomed and put it back
// on its next broadcast. The zoom came off a moment after the pane appeared,
// which is the same symptom as never having moved it.
func TestTheHandoverOnACreationReachesTheDaemon(t *testing.T) {
	for _, size := range []int{100, 85} {
		name := "full"
		if size < 100 {
			name = "camera"
		}
		t.Run(name, func(t *testing.T) {
			prev := config.Global.Motion
			config.Global.Motion = config.MotionNone
			defer func() { config.Global.Motion = prev }()

			h := newOpenAnimHarness(t, 120, 40)
			h.m.Settings.ZoomSize = size
			h.m.Settings.Aspects[config.AspectZoom].Off = true
			h.createWindow(t)
			h.createWindow(t)

			first := h.m.Windows[0]
			h.m.FocusedWindow = 0
			h.m.ToggleZoom()
			h.m.CompleteAllAnimations()
			h.state = h.m.BuildSessionState()
			h.state.Version = h.next + 1

			h.createWindow(t)
			h.m.CompleteAllAnimations()
			fresh := h.m.Windows[len(h.m.Windows)-1]
			if !fresh.Zoomed {
				t.Fatal("setup: the new pane did not take the zoom")
			}

			echo := h.m.BuildSessionState()
			echo.Version = h.state.Version + 5
			if err := h.m.ApplyStateSync(echo); err != nil {
				t.Fatalf("echo: %v", err)
			}
			h.m.CompleteAllAnimations()

			if !fresh.Zoomed {
				t.Error("the daemon's next broadcast took the zoom off the new pane")
			}
			if first.Zoomed {
				t.Error("the daemon's next broadcast put the zoom back on the old pane")
			}
		})
	}
}
