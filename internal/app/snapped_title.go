package app

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/terminal"
	"github.com/Gaurav-Gosain/tuios/internal/theme"
)

func (m *OS) snappedTitleBar(window *terminal.Window, isFocused bool, col color.Color) string {
	s := &m.Settings
	inner := window.Width - 2
	if inner < 0 {
		m.recordWindowButtons(window.ID, nil)
		return strings.Repeat(" ", max(window.Width, 0))
	}
	ink := theme.ContrastText(col)
	bar := lipgloss.NewStyle().Foreground(ink).Background(col)

	buttons, hits := m.snappedButtons(window, col, bar)
	if lipgloss.Width(buttons) > inner {
		buttons, hits = "", nil
	}
	space := inner - lipgloss.Width(buttons)

	icon := snapIcon(window)
	iconCells := 0
	if icon != "" {
		iconCells = lipgloss.Width(icon) + 1
	}
	name := ""
	if s.WindowTitlePosition != "hidden" {
		name = windowTitleText(window, m.windowMarkState(window), m.workspacePosition(window), space-iconCells, s)
	}
	if name != "" {
		name = " " + name + " "
	}
	if name == "" || lipgloss.Width(name)+iconCells > space {
		name, icon, iconCells = "", "", 0
	}
	before, after := titleFill(s.WindowTitleAlign, space-lipgloss.Width(name)-iconCells, 0)
	label := bar.Bold(isFocused).Render(name)
	if icon != "" {
		label = bar.Render(" ") + paintSnapIcon(icon) + bar.Bold(isFocused).Render(name)
	}
	title := bar.Render(strings.Repeat(" ", before)) + label + bar.Render(strings.Repeat(" ", after))

	body, start := title+buttons, 1+space
	if s.WindowButtonPosition == config.WindowButtonPositionLeft {
		body, start = buttons+title, 1
	}
	m.recordWindowButtons(window.ID, placeWindowButtons(hits, window, start))
	return sgrFg(col, s.GetWindowPillLeft()) + body + sgrFg(col, s.GetWindowPillRight())
}

func (m *OS) snappedButtons(window *terminal.Window, col color.Color, bar lipgloss.Style) (string, []WindowButtonRect) {
	s := &m.Settings
	if s.HideWindowButtons {
		return "", nil
	}
	dots := s.WindowButtonStyle == config.WindowButtonStyleDots
	marks := []struct {
		action WindowButtonAction
		mark   string
	}{
		{WindowButtonMinimize, s.GetWindowButtonMinimizeMark()},
		{WindowButtonZoom, s.GetWindowButtonMaximizeMark()},
		{WindowButtonClose, s.GetWindowButtonCloseMark()},
	}

	out := bar.Render(" ")
	offset := 1
	var hits []WindowButtonRect
	for _, b := range marks {
		if b.action == WindowButtonZoom && !windowButtonsHaveZoom(false, s) {
			continue
		}
		style, mark := bar, b.mark
		if dots {
			style, mark = bar.Foreground(readableDot(windowDotColor(b.action), col)), s.GetWindowButtonDot()
			if m.windowButtonHover == window.ID {
				mark = windowDotSymbol(b.action, s)
			}
		}
		cell := style.Render(mark + " ")
		w := lipgloss.Width(cell)
		hits = append(hits, WindowButtonRect{Action: b.action, X: offset, W: w})
		out += cell
		offset += w
	}
	return out, hits
}
