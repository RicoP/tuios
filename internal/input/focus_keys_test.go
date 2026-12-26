package input

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/app"
	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

// Issue #231: h and l moved focus between tiled panes in window mode, and j
// and k did nothing, because nothing bound them. Every pane above or below
// the focused one was out of reach from the home row.
//
// NEGATIVE CONTROLS, each run by mutating the shipped code:
//
//   - focus_down and focus_up dropped from the default layout keybinds: every
//     j and k row of TestWindowModeHJKLReachEveryPane and
//     TestJKInAScrollingColumn fails saying focus stayed put.
//   - handleTerminalFocusDirection answering only left and right in the
//     scrolling layout, which is what it did before: both rows of
//     TestJKInAScrollingColumn and TestAltUpDownInAScrollingColumn fail.

func spiral(t *testing.T, tiled bool) *app.OS {
	t.Helper()
	cfg := config.DefaultConfig()
	o := app.NewOS(app.OSOptions{UserConfig: cfg, KeybindRegistry: config.NewKeybindRegistry(cfg)})
	o.Width, o.Height = 160, 48
	o.EffectiveWidth, o.EffectiveHeight = 160, 48
	o.Mode = app.WindowManagementMode
	o.CurrentWorkspace = 1
	o.Windows = []*terminal.Window{
		{ID: "pane-0", X: 0, Y: 0, Width: 80, Height: 46, Workspace: 1},
		{ID: "pane-1", X: 80, Y: 0, Width: 80, Height: 23, Workspace: 1},
		{ID: "pane-2", X: 80, Y: 23, Width: 40, Height: 23, Workspace: 1},
		{ID: "pane-3", X: 120, Y: 23, Width: 40, Height: 23, Workspace: 1},
	}
	o.FocusedWindow = 0
	o.AutoTiling = tiled
	return o
}
