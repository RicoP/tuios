package input

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/Gaurav-Gosain/tuios/internal/app"
	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

// h and l are snap_left and snap_right in window-management mode. With tiling
// off they snap the focused window to a half of the screen. With tiling on
// they must not be dead keys, since tiling is the default.
//
// Under tiling they move focus to the neighbour in that direction, which
// completes the row the other two vim pairs already have: H and L swap that
// way, alt+h and alt+l preselect there.
//
// NEGATIVE CONTROLS, each run by mutating the shipped code and watching the
// named row fail:
//
//   - snapOrFocus returning before SnapByDirection with tiling on, which is
//     the handler before this change: both tiled rows of
//     TestSnapKeysFocusANeighbourUnderTiling fail saying focus stayed on the
//     pane it started on.
//   - SnapByDirection erroring under tiling for every direction, which is the
//     executor before this change: the same two rows fail the same way, and
//     TestRunCommandSnapLeftFocusesUnderTiling fails on the error.
//
// One control turned out invalid and is recorded rather than claimed:
// focusTiledNeighbour asking the geometry in the scrolling layout fails
// nothing here, because FocusWindow already brings the strip's focused column
// along with it. The scrolling row pins that the strip follows, not which
// road got it there.

func sideBySide(t *testing.T, tiled bool) *app.OS {
	t.Helper()
	cfg := config.DefaultConfig()
	o := app.NewOS(app.OSOptions{UserConfig: cfg, KeybindRegistry: config.NewKeybindRegistry(cfg)})
	o.Width, o.Height = 100, 30
	o.EffectiveWidth, o.EffectiveHeight = 100, 30
	o.Mode = app.WindowManagementMode
	o.Windows = []*terminal.Window{
		{ID: "left-window-0001", X: 0, Y: 0, Width: 50, Height: 28, Workspace: 1},
		{ID: "right-window-001", X: 50, Y: 0, Width: 50, Height: 28, Workspace: 1},
	}
	o.CurrentWorkspace, o.FocusedWindow = 1, 0
	o.AutoTiling = tiled
	return o
}

func pressWM(o *app.OS, key string) {
	HandleWindowManagementModeKey(tea.KeyPressMsg{Code: rune(key[0]), Text: key}, o)
}
