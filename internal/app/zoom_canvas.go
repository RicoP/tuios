package app

import (
	"github.com/Gaurav-Gosain/tuios/internal/layout"
)

const zoomPeekMinRows = 2

const zoomFitPasses = 8

type zoomCanvas struct {
	on         bool
	bounds     layout.Rect
	panX, panY int
}
