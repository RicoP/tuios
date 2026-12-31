package app

import (
	"charm.land/lipgloss/v2"

	"github.com/Gaurav-Gosain/tuios/internal/terminal"
)

func snapIcon(w *terminal.Window) string {
	if !w.Snapped() {
		return ""
	}
	switch SnapQuarter(w.SnapZone) {
	case SnapTopLeft:
		return "▘"
	case SnapTopRight:
		return "▝"
	case SnapBottomLeft:
		return "▖"
	case SnapBottomRight:
		return "▗"
	case SnapLeft:
		return "▌"
	case SnapRight:
		return "▐"
	case SnapBottom:
		return "▄"
	case SnapFullScreen:
		return "█"
	}
	return ""
}

func paintSnapIcon(icon string) string {
	return sgrRun(sgrStyle{fg: lipgloss.Color("#ffffff"), bg: lipgloss.Color("#000000")}, icon, "", 0, "") //tuios:allow-color the symbol is white on black whatever the theme and selection
}
