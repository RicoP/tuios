package app

import "github.com/Gaurav-Gosain/tuios/internal/errfmt"

// FocusPane focuses the window with id.
func (m *OS) FocusPane(id string) error {
	if m.windowIndexByID(id) < 0 {
		return errfmt.Errorf("no pane %s", id)
	}
	return m.FocusWindowByID(id)
}
