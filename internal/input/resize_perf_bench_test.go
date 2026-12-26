package input

import (
	tea "charm.land/bubbletea/v2"
	"github.com/Gaurav-Gosain/tuios/internal/config"
	uv "github.com/charmbracelet/ultraviolet"
)

const (
	benchCols = 207
	benchRows = 55
)

func motionAt(x, y int) tea.MouseMotionMsg {
	return tea.MouseMotionMsg(uv.MouseMotionEvent{
		X:      x,
		Y:      y,
		Button: uv.MouseButton(tea.MouseLeft),
	})
}

func sharedGap() int {
	if config.Global.SharedBorders {
		return 1
	}
	return 0
}
