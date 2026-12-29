package input

import (
	"github.com/Gaurav-Gosain/tuios/internal/app"
	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

const touchBorderSlop = 1

func borderSlop(o *app.OS) int {
	if o.TouchClient {
		return touchBorderSlop
	}
	return 0
}

func armBorderResize(x, y int, o *app.OS) bool {
	if o.SidebarBandContains(x, y) || o.InDockBand(y) {
		return false
	}

	return armFloatingBorderResize(x, y, o)
}

func armFloatingBorderResize(x, y int, o *app.OS) bool {
	idx := findClickedWindow(x, y, o)
	if idx < 0 {
		return false
	}
	w := o.Windows[idx]
	if w.Zoomed || w.Snapped() {
		return false
	}
	slop := borderSlop(o)
	onLeft := x-w.X <= slop
	onRight := (w.X+w.Width-1)-x <= slop
	onBottom := (w.Y+w.Height-1)-y <= slop
	onTop := y == w.Y

	switch {
	case onLeft && !onTop:
		beginBorderResize(o, idx, app.BorderEdgeLeft, w.X-x)
	case onRight && !onTop:
		beginBorderResize(o, idx, app.BorderEdgeRight, w.X+w.Width-x)
	case onBottom && !onLeft && !onRight:
		beginBorderResize(o, idx, app.BorderEdgeBottom, w.Y+w.Height-y)
	default:
		return false
	}
	return true
}

func beginBorderResize(o *app.OS, idx int, edge app.BorderResizeEdge, grab int) {
	beginBorderResizeAt(o, idx, edge, grab, true)
}

func beginBorderResizeAt(o *app.OS, idx int, edge app.BorderResizeEdge, grab int, focus bool) {
	w := o.Windows[idx]
	if focus {
		o.FocusWindow(idx)
	}
	o.BeginPointerGesture()
	o.Resizing = true
	o.BorderResizing = true
	o.BorderResizeEdge = edge
	o.BorderResizeGrab = grab
	o.InteractionMode = true
	o.DraggedWindowIndex = idx
	w.IsBeingManipulated = true
	o.PreResizeState = terminal.Window{X: w.X, Y: w.Y, Width: w.Width, Height: w.Height, Z: w.Z, ID: w.ID}
}

func applyBorderResize(o *app.OS, mx, my int) {
	idx := o.DraggedWindowIndex
	if idx < 0 || idx >= len(o.Windows) {
		return
	}
	w := o.Windows[idx]

	grab := o.BorderResizeGrab

	newX, newY, newW, newH := w.X, w.Y, w.Width, w.Height
	switch o.BorderResizeEdge {
	case app.BorderEdgeRight:
		newW = mx + grab - w.X
	case app.BorderEdgeLeft:
		right := w.X + w.Width
		newX = mx + grab
		newW = right - newX
	case app.BorderEdgeBottom:
		newH = my + grab - w.Y
	case app.BorderEdgeTop:
		bottom := w.Y + w.Height
		newY = my + grab
		newH = bottom - newY
	case app.BorderEdgeNone:
		return
	}

	tiled := false

	if tiled {
		treeInSync := false
		if o.SharedBorders && !treeInSync {

		}
		return
	}

	if newW < config.DefaultWindowWidth {
		if o.BorderResizeEdge == app.BorderEdgeLeft {
			newX = w.X + w.Width - config.DefaultWindowWidth
		}
		newW = config.DefaultWindowWidth
	}
	if newH < config.DefaultWindowHeight {
		if o.BorderResizeEdge == app.BorderEdgeTop {
			newY = w.Y + w.Height - config.DefaultWindowHeight
		}
		newH = config.DefaultWindowHeight
	}
	w.X, w.Y = newX, newY
	w.ResizeVisual(newW, newH)
	w.MarkPositionDirty()
	o.PendingResizes[w.ID] = [2]int{newW, newH}
}
