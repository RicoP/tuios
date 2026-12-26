package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/session"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func popupOS(t testing.TB, width, height string) (*OS, *terminal.Window) {
	t.Helper()
	tiled := newTestWindow(t, "tiled", 80, 24)
	popup := newTestWindow(t, "popup", 80, 24)
	popup.IsFloating = true
	popup.IsPopup = true
	popup.PopupWidth = width
	popup.PopupHeight = height
	m := &OS{
		Settings:         config.Global,
		Windows:          []*terminal.Window{tiled, popup},
		FocusedWindow:    1,
		WorkspaceFocus:   map[int]int{},
		NumWorkspaces:    9,
		Width:            120,
		Height:           40,
		CurrentWorkspace: 1,
		PendingResizes:   map[string][2]int{},
	}
	tiled.Workspace = 1
	popup.Workspace = 1
	return m, popup
}

// TestAPopupIsNotInTheWindowCycle pins the exclusion. A popup is one command
// with a lifetime, so cycling onto it would move the focus into a box that is
// about to close.
//
// Negative control, confirmed red: drop the !w.IsPopup term in cyclableWindows.
// The cycle then lists both windows and the test names the popup in it.
func TestAPopupIsNotInTheWindowCycle(t *testing.T) {
	m, popup := popupOS(t, "50%", "50%")
	m.FocusedWindow = 0

	cyclable := m.cyclableWindows()
	if len(cyclable) != 1 || m.Windows[cyclable[0]] == popup {
		t.Fatalf("the cycle lists %d windows including the popup, want only the tiled pane", len(cyclable))
	}

	m.CycleToNextVisibleWindow()
	if m.FocusedWindow != 0 {
		t.Errorf("cycling forward landed on window %d, want the tiled pane at 0", m.FocusedWindow)
	}
	m.CycleToPreviousVisibleWindow()
	if m.FocusedWindow != 0 {
		t.Errorf("cycling back landed on window %d, want the tiled pane at 0", m.FocusedWindow)
	}
}

// TestAPopupCannotBeMinimized is the dock exclusion, made where the dock reads
// from: the dock lists minimized panes, so a popup that cannot be minimized can
// never leave a pill behind for a pane that has closed itself.
//
// Negative control, confirmed red: remove the IsPopup guard at the top of
// MinimizeWindow. The popup is then minimized and getDockItems lists it.
func TestAPopupCannotBeMinimized(t *testing.T) {
	m, popup := popupOS(t, "50%", "50%")

	m.MinimizeWindow(1)
	if popup.Minimized {
		t.Error("the popup was minimized")
	}
	for _, item := range m.getDockItems() {
		if item.WindowIndex == 1 {
			t.Error("the popup reached the dock as a pill")
		}
	}

	m.MinimizeWindow(0)
	if !m.Windows[0].Minimized {
		t.Error("an ordinary pane no longer minimizes")
	}
}

// A plain popup follows popup_dim and a TML popup modal_dim, and an explicit
// override wins over both, zero included.
func TestPopupScrimPercent(t *testing.T) {
	for _, c := range []struct {
		name     string
		tml      bool
		override *config.PopupDim
		want     int
	}{
		{"plain", false, nil, 40},
		{"tml", true, nil, 30},
		{"override", true, &config.PopupDim{Percent: 60}, 60},
		{"explicit zero", false, &config.PopupDim{}, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, w := popupOS(t, "50%", "50%")
			m.Settings.PopupDim, m.Settings.ModalDim = 40, 30
			m.DaemonClient = &session.TUIClient{}
			if c.tml {
				w.Kind = session.WindowKindTML
			}
			w.PopupDim = c.override
			if _, dim := m.popupScrimTarget(); dim != c.want {
				t.Fatalf("dim = %d, want %d", dim, c.want)
			}
		})
	}
}

// A lone popup can fill the pane region. Its dock still needs the canvas
// scrim, while the same popup with dim off can take the fullscreen shortcut.
func TestPopupScrimNeedsTheCanvas(t *testing.T) {
	m := keystrokeOS(t, 1, 120, 40)
	m.Settings.SidebarEnabled = false
	m.Settings.DockbarPosition = "bottom"
	w := m.Windows[0]
	w.IsPopup, w.IsFloating = true, true
	w.X, w.Y, w.Width, w.Height = 0, m.GetTopMargin(), m.GetRenderWidth(), m.GetUsableHeight()
	m.Settings.PopupDim = 0
	if _, ok := m.fullscreenFastWindow(); !ok {
		t.Fatal("the undimmed fullscreen popup did not take the fast path")
	}
	m.Settings.PopupDim = 30
	if _, ok := m.fullscreenFastWindow(); ok {
		t.Fatal("the dimmed fullscreen popup skipped the dock's scrim")
	}
}
