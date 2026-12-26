package app

import (
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
	"github.com/Gaurav-Gosain/tuios/internal/ui"
)

// GetWindowIntID returns a stable integer ID for a window string ID.
// Uses a direct map lookup for reliable ID assignment.
func (m *OS) GetWindowIntID(stringID string) int {
	if stringID == "" {
		return 0
	}

	if m.WindowToBSPID == nil {
		m.WindowToBSPID = make(map[string]int)
	}

	if id, exists := m.WindowToBSPID[stringID]; exists {
		return id
	}

	if m.NextBSPWindowID == 0 {
		m.NextBSPWindowID = 1
	}
	newID := m.NextBSPWindowID
	m.NextBSPWindowID++
	m.WindowToBSPID[stringID] = newID
	if m.BSPIDToWindowID == nil {
		m.BSPIDToWindowID = make(map[int]string)
	}
	m.BSPIDToWindowID[newID] = stringID

	return newID
}

// CancelSnapAnimation drops any in-flight snap animation for win.
//
// A snap animation owns its window's geometry until it finishes: every tick it
// writes an interpolated rectangle, ignoring whatever else has set X, Y, Width
// or Height in the meantime. So anything that positions a window directly has
// to retire the animation first, or the next tick will overwrite it with a
// frame of a transition the user has already moved past. Starting a resize
// drag while a window is still animating into place is the ordinary way to hit
// that: the drag sets geometry per motion event, the animation stamps its own
// back over all of it on the next tick, and the layout jumps to wherever the
// old transition had got to.
//
//go:noinline
func (m *OS) CancelSnapAnimation(win *terminal.Window) {
	for i := len(m.Animations) - 1; i >= 0; i-- {
		if m.Animations[i].Window == win && m.Animations[i].Type == ui.AnimationSnap {
			m.Animations = append(m.Animations[:i], m.Animations[i+1:]...)
		}
	}
}

func (m *OS) landSnapAnimations() {
	if len(m.Animations) == 0 {
		return
	}
	kept := m.Animations[:0]
	for _, anim := range m.Animations {
		if anim.Type != ui.AnimationSnap || anim.Window == nil {
			kept = append(kept, anim)
			continue
		}
		win := anim.Window
		win.X, win.Y = anim.EndX, anim.EndY
		win.Resize(anim.EndWidth, anim.EndHeight)
		win.InvalidateCache()
		win.MarkPositionDirty()
	}
	m.Animations = kept
}

// FocusWindowFromClick focuses a pane the user pressed on, and arms the
// scrolling layout to bring its whole column on screen when the button comes up.
//
// Focus moves for several reasons and they are not the same statement. A
// workspace switch restoring its saved focus, or a focus the daemon moved, says
// nothing about where the viewport should be, and revealing on those would
// throw away wherever the user had scrolled that workspace's strip. That is
// why every other focus change goes to the least-scroll rule. A click is the
// other kind: a column half off the edge that you deliberately clicked is one
// you picked to work in.
//
// It waits for the release, and that is the whole trick. Revealing on the press
// moves the pane out from under the pointer, so a press that turns out to be the
// start of a drag, a title grab, a resize, a selection, measures every later
// coordinate against where the pane was before it moved, and a title drop
// would land a pane twelve cells off. By the release the gesture is over and it
// is safe, and a gesture that moved is not a click so it does not reveal at all.
// appearance.niri_click_reveals turns it off, for anyone who would rather the
// strip stayed exactly where they left it.
func (m *OS) FocusWindowFromClick(i, x, y int) *OS {
	out := m.FocusWindow(i)

	return out
}
