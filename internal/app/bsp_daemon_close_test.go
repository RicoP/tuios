package app

import (
	"github.com/Gaurav-Gosain/tuios/internal/layout"
)

func union(a, b layout.Rect) layout.Rect {
	x, y := min(a.X, b.X), min(a.Y, b.Y)
	right, bottom := max(a.X+a.W, b.X+b.W), max(a.Y+a.H, b.Y+b.H)
	return layout.Rect{X: x, Y: y, W: right - x, H: bottom - y}
}
