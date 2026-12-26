package input

import (
	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

func releaseAt(x, y int) tea.MouseReleaseMsg {
	return tea.MouseReleaseMsg(uv.MouseReleaseEvent{
		X:      x,
		Y:      y,
		Button: uv.MouseButton(tea.MouseLeft),
	})
}
