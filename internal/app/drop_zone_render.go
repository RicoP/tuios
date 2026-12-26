package app

import (
	"image"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/Gaurav-Gosain/tuios/internal/theme"
)

func dropRingGlyph(b *lipgloss.Border, rect image.Rectangle, x, y int) string {
	left, right := x == rect.Min.X, x == rect.Max.X-1
	top, bottom := y == rect.Min.Y, y == rect.Max.Y-1
	switch {
	case !left && !right && !top && !bottom:
		return ""
	case rect.Dx() == 1:
		return b.Left
	case rect.Dy() == 1:
		return b.Top
	case top && left:
		return b.TopLeft
	case top && right:
		return b.TopRight
	case bottom && left:
		return b.BottomLeft
	case bottom && right:
		return b.BottomRight
	case top:
		return b.Top
	case bottom:
		return b.Bottom
	}
	if left {
		return b.Left
	}
	return b.Right
}

type dropLook struct {
	key                     [6]uint32
	tint, ink, ring, ringBg color.Color
	fg, bg                  color.Color
	wash                    [dropWashSize]dropWashEntry
}

type dropWashEntry struct {
	key uint64
	out color.Color
}

const (
	dropWashBits   = 6
	dropWashSize   = 1 << dropWashBits
	dropWashProbes = 4
)

const dropWashMix = 0.85

func (m *OS) dropZoneLook() *dropLook {
	pal := theme.UIPtr()
	fg, bg := pal.Fg, pal.Surface
	if theme.CurrentThemeID() != "" {
		if f, b := theme.TerminalFg(), theme.TerminalBg(); !isNilColor(f) && !isNilColor(b) {
			fg, bg = f, b
		}
	}
	var ground color.Color
	if g := m.paneGround(); g.on() {
		ground, bg = g.bg, g.bg
		if !isNilColor(g.fg) {
			fg = g.fg
		}
	}
	key := [6]uint32{
		1<<31 | packColor8(pal.AccentTint), packColor8(pal.Accent),
		packColor8(fg), packColor8(bg), packColor8(ground), packColor8(pal.FgMute),
	}
	if l := &m.dropLook; l.key != key || isNilColor(l.tint) {
		*l = dropLook{key: key, tint: pal.AccentTint, fg: fg, bg: bg, ringBg: ground}
		l.ink = theme.ReadableAt(pal.FgMute, pal.AccentTint, theme.MarkFloor)
		ink := theme.ReadableAt(pal.Accent, pal.AccentTint, theme.MarkFloor)
		l.ring = theme.ReadableAt(ink, bg, theme.MarkFloor)
	}
	return &m.dropLook
}
