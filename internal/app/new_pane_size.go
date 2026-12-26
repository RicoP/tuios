package app

import (
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func (m *OS) newPaneBox(placing *terminal.Window) (w, h int, tiled, ok bool) {
	if m.InScratchView() || m.daemonWindowIntent {
		return 0, 0, false, false
	}
	_, _, w, h = m.NewWindowPlacement()
	return w, h, false, true
}

func (m *OS) newPaneContentSize() (cols, rows int, ok bool) {
	w, h, tiled, ok := m.newPaneBox(nil)
	if !ok {
		return 0, 0, false
	}
	cols, rows = terminal.ContentSize(w, h, tiled)
	return cols, rows, true
}
