package input

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/Gaurav-Gosain/tuios/internal/app"
	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/layout"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func threeWindows(t *testing.T) (*app.OS, []*terminal.Window) {
	t.Helper()
	m, a, b := twoPaneBSP(t)
	m.Settings.SidebarEnabled = false
	m.Settings.Motion = config.MotionNone
	c := terminal.NewDaemonWindow("c", "test", 10, 10, 40, 12, 0, "pty-c", make(chan struct{}, 8), config.DefaultScrollbackLines)
	t.Cleanup(c.Close)
	c.Workspace = a.Workspace
	m.Windows = []*terminal.Window{a, b, c}
	app.SetInputHandler(HandleInput)
	return m, m.Windows
}

func snapAll(m *app.OS, zones ...app.SnapQuarter) {
	for i, z := range zones {
		m.FocusWindow(i)
		m.Snap(i, z)
	}
	m.Update(app.ViewportResizeSettledMsg{})
}

// A side takes what the corners of its column leave, and takes it all while
// they are minimized.
func TestASideSharesItsColumnAndReclaimsIt(t *testing.T) {
	m, w := threeWindows(t)
	region := usableForTest(m)
	snapAll(m, app.SnapRight, app.SnapTopRight)
	third := region.H / 3
	if d := w[1].Height - third; d < -1 || d > 1 || w[0].Y != region.Y+w[1].Height || w[0].Height != region.H-w[1].Height {
		t.Fatalf("top %+d high %d, side at %d high %d in %d rows", w[1].Y, w[1].Height, w[0].Y, w[0].Height, region.H)
	}

	m.MinimizeWindow(1)
	m.Update(app.ViewportResizeSettledMsg{})
	wantRect(t, w[0], region.X+region.W/2, region.Y, region.W-region.W/2, region.H)

	m.RestoreWindow(1)
	m.Update(app.ViewportResizeSettledMsg{})
	if w[0].Height == region.H {
		t.Error("the side kept the whole column after the corner came back")
	}
}

// Clicking one snapped window brings the others above the floating windows,
// and clicking a floating window puts it above them.
func TestSnappedWindowsComeToTheFrontTogether(t *testing.T) {
	m, w := threeWindows(t)
	snapAll(m, app.SnapLeft, app.SnapRight)
	m.FocusWindow(2)
	if w[2].Z < w[0].Z || w[2].Z < w[1].Z {
		t.Fatalf("the floating window is not in front: %d %d %d", w[0].Z, w[1].Z, w[2].Z)
	}
	m.FocusWindow(0)
	if w[0].Z < w[1].Z || w[1].Z < w[2].Z {
		t.Errorf("z order %d %d %d, want the clicked window, then the other snapped one, then the floating one", w[0].Z, w[1].Z, w[2].Z)
	}
}

// Moving the pointer with Alt held moves the pivot, and the snapped windows
// follow it. The move ends when the pointer rests or moves without Alt.
func TestAltMotionMovesThePivot(t *testing.T) {
	m, w := threeWindows(t)
	region := usableForTest(m)
	snapAll(m, app.SnapLeft, app.SnapRight)
	half := region.W / 2

	alt := func(x, y int) tea.Cmd {
		msg := app.FilterMouseMotion(m, tea.MouseMotionMsg{X: x, Y: y, Mod: tea.ModAlt})
		if msg == nil {
			t.Fatal("the motion filter dropped an Alt motion")
		}
		_, cmd := m.Update(msg)
		return cmd
	}
	alt(50, 10)
	rest := alt(60, 10)
	if w[0].Width != half+10 || w[1].X != region.X+half+10 || w[1].Width != region.W-half-10 {
		t.Fatalf("after the move: left %d wide, right at %d and %d wide", w[0].Width, w[1].X, w[1].Width)
	}
	if !m.PivotMoving() || !m.AnnounceGestureHeld() || rest == nil {
		t.Fatal("the move does not hold pane sizes until it ends")
	}
	m.Update(tea.MouseMotionMsg{X: 70, Y: 10})
	if m.PivotMoving() || m.AnnounceGestureHeld() || w[0].Width != half+10 {
		t.Errorf("a move without Alt left moving=%v, held=%v, width %d", m.PivotMoving(), m.AnnounceGestureHeld(), w[0].Width)
	}

	alt(60, 10)
	alt(-500, 10)
	if w[0].Width != layout.SnapMinWidth {
		t.Errorf("the left window is %d wide, want the least, %d", w[0].Width, layout.SnapMinWidth)
	}
	m.Update(app.PivotRestedMsg{Gen: 0})
	if !m.PivotMoving() {
		t.Error("an old timer ended the move")
	}
}

// Two presses of Alt with nothing between them put the pivot back.
func TestTappingAltTwiceResetsThePivot(t *testing.T) {
	m, w := threeWindows(t)
	region := usableForTest(m)
	snapAll(m, app.SnapLeft, app.SnapRight)
	move := func() {
		for _, x := range []int{50, 60} {
			m.Update(tea.MouseMotionMsg{X: x, Y: 10, Mod: tea.ModAlt})
		}
	}
	tap := func() { m.Update(tea.KeyPressMsg{Code: tea.KeyLeftAlt, Mod: tea.ModAlt}) }

	move()
	tap()
	move()
	tap()
	if w[0].Width == region.W/2 {
		t.Fatal("two presses with a move between them reset the pivot")
	}
	tap()
	if w[0].Width != region.W/2 || w[1].Width != region.W-region.W/2 {
		t.Errorf("after two taps: %d and %d wide", w[0].Width, w[1].Width)
	}
}
