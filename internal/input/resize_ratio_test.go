package input

import (
	"github.com/Gaurav-Gosain/tuios/internal/app"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func nestedRatio(m *app.OS) float64 {
	return m.WorkspaceTrees[1].Root.Right.Right.SplitRatio
}

func pair(m *app.OS) (int, int) {
	return m.Windows[2].Height, m.Windows[3].Height
}

func startDrag(m *app.OS) (startX, startY int) {
	win := m.Windows[0]
	m.FocusedWindow = 0
	m.DraggedWindowIndex = 0
	m.Resizing = true
	m.InteractionMode = true
	m.ResizeCorner = app.BottomRight
	m.PreResizeState = terminal.Window{
		ID: win.ID, X: win.X, Y: win.Y, Z: win.Z,
		Width: win.Width, Height: win.Height,
	}
	startX, startY = win.X+win.Width, win.Y+win.Height
	m.ResizeStartX, m.ResizeStartY = startX, startY
	return startX, startY
}
