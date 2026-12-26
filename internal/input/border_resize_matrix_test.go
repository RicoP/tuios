package input

import (
	tea "charm.land/bubbletea/v2"
	"github.com/Gaurav-Gosain/tuios/internal/app"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func dividerColumn(w *terminal.Window) int {
	return w.X + w.Width - w.BorderOffset()
}

func send(m *app.OS, msg tea.Msg) *app.OS {
	next, _ := m.Update(msg)
	return next.(*app.OS)
}
