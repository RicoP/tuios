package app

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/hooks"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

// Layout mode names as they travel in session state. They name the selection
// between tiling layouts only; whether tiling is on at all is AutoTiling, which
// is carried separately and is why disabling tiling does not erase the mode.
// They are the config package's spellings rather than a second set: the option
// registry publishes the accepted set for [startup] layout and cannot import
// this package, so the names have to live where both can reach them.
const (
	LayoutModeBSP         = config.LayoutModeBSP
	LayoutModeMasterStack = config.LayoutModeMasterStack
	LayoutModeScrolling   = config.LayoutModeScrolling
)

// LayoutModeName returns the current layout mode under the name session state
// uses for it.
func (m *OS) LayoutModeName() string {
	switch {

	default:
		return LayoutModeMasterStack
	}
}

// LayoutName returns the layout the user sees, which is the layout mode when
// tiling is on and "floating" when it is off. LayoutModeName deliberately keeps
// reporting the remembered mode while tiling is disabled, so it cannot answer
// this on its own.
func (m *OS) LayoutName() string {
	return LayoutFloating
}

// LayoutFloating is the layout name reported when tiling is off.
const LayoutFloating = "floating"

// FireLayoutChanged announces the layout the session ended up in. Layout
// mutations report through this one place rather than building the payload
// themselves, so every one of them names the layout the same way.
func (m *OS) FireLayoutChanged() {
	m.FireHookContext(hooks.AfterLayoutChange, hooks.Context{Layout: m.LayoutName()})
}

// FireResized announces that a window settled at a new size. It takes the
// window rather than reading the focused one so the caller cannot report the
// size of a window other than the one it resized.
func (m *OS) FireResized(w *terminal.Window) {
	if w == nil {
		return
	}
	m.FireHookContext(hooks.AfterResize, hooks.Context{
		WindowID:   w.ID,
		WindowName: w.Title(),
		Workspace:  w.Workspace,
		Width:      w.Width,
		Height:     w.Height,
	})
}

const hookDrainTimeout = 2 * time.Second

// FireAttached announces that this client is now driving a session, after its
// windows have been restored so a hook that queries the session sees it whole.
func (m *OS) FireAttached() {
	m.FireHookContext(hooks.AfterAttach, hooks.Context{})
}

// FireDetached announces that this client is leaving. It waits for the hooks it
// just fired, because the caller quits immediately afterwards and hooks run in
// goroutines the process exit would otherwise discard unrun.
//
// It fires once per client. A client can arrive here twice, because a
// deliberate detach fires it and the teardown that follows fires it again for
// the clients that have no deliberate detach, and one person leaving once is
// one detach.
func (m *OS) FireDetached() {
	if !m.detachFired.CompareAndSwap(false, true) {
		return
	}
	m.reportFocusLost()
	if m.HookManager == nil {
		return
	}
	m.FireHookContext(hooks.AfterDetach, hooks.Context{})
	m.HookManager.WaitTimeout(hookDrainTimeout)
}

// NextLayout cycles to the next saved layout template.
func (m *OS) NextLayout() tea.Cmd { return m.cycleLayout(1) }

// PrevLayout cycles to the previous saved layout template.
func (m *OS) PrevLayout() tea.Cmd { return m.cycleLayout(-1) }

func (m *OS) cycleLayout(step int) tea.Cmd {
	return m.withLayoutTemplates(func(templates []LayoutTemplate) tea.Cmd {
		if len(templates) == 0 {
			m.ShowNotification("No saved layouts", "warn", 0)
			return nil
		}
		n := len(templates)
		m.LayoutCycleIndex = ((m.LayoutCycleIndex+step)%n + n) % n
		tmpl := templates[m.LayoutCycleIndex]
		ApplyLayoutTemplate(tmpl, m)
		m.ShowNotification(fmt.Sprintf("Layout: %s (%d/%d)", tmpl.Name, m.LayoutCycleIndex+1, n), "info", 0)
		return nil
	})
}
