package input

import (
	"image/color"
	"sort"
	"strconv"
	"strings"
)

type rgb struct {
	r, g, b uint8
	ok      bool
}

func rgbOf(c color.Color) rgb {
	r, g, b, _ := c.RGBA()
	return rgb{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), true}
}

func frameFG(frame string) []map[int]rgb {
	var rows []map[int]rgb
	for line := range strings.SplitSeq(frame, "\n") {
		cells := map[int]rgb{}
		var fg rgb
		col := 0
		runes := []rune(line)
		for i := 0; i < len(runes); {
			if runes[i] == 0x1b && i+1 < len(runes) && runes[i+1] == '[' {
				j := i + 2
				for j < len(runes) && runes[j] != 'm' && (runes[j] == ';' || (runes[j] >= '0' && runes[j] <= '9')) {
					j++
				}
				if j < len(runes) && runes[j] == 'm' {
					fg = applySGR(fg, string(runes[i+2:j]))
					i = j + 1
					continue
				}
				i = j + 1
				continue
			}
			if fg.ok {
				cells[col] = fg
			}
			col++
			i++
		}
		rows = append(rows, cells)
	}
	return rows
}

func applySGR(fg rgb, params string) rgb {
	if params == "" {
		return rgb{}
	}
	fields := strings.Split(params, ";")
	for i := 0; i < len(fields); i++ {
		n, err := strconv.Atoi(fields[i])
		if err != nil {
			continue
		}
		switch {
		case n == 0 || n == 39:
			fg = rgb{}
		case n == 38 && i+4 < len(fields) && fields[i+1] == "2":
			r, _ := strconv.Atoi(fields[i+2])
			g, _ := strconv.Atoi(fields[i+3])
			b, _ := strconv.Atoi(fields[i+4])
			fg = rgb{uint8(r), uint8(g), uint8(b), true}
			i += 4
		case n == 38 && i+2 < len(fields) && fields[i+1] == "5":
			fg = rgb{}
			i += 2
		case n == 38:
			fg = rgb{}
		}
	}
	return fg
}

func unfocusedColumns(rows []map[int]rgb, y int, unfocused rgb) []int {
	if y < 0 || y >= len(rows) {
		return nil
	}
	var cols []int
	for x, c := range rows[y] {
		if c == unfocused {
			cols = append(cols, x)
		}
	}
	sort.Ints(cols)
	return cols
}
