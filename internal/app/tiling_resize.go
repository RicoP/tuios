package app

import (
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

type resizeOp func(m *OS, win *terminal.Window, width, height int)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
