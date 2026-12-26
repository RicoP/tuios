package app

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

func separatorSnapshot(layers []*lipgloss.Layer) string {
	var sb strings.Builder
	for _, l := range layers {
		fmt.Fprintf(&sb, "%d,%d,%d:%q\n", l.GetX(), l.GetY(), l.GetZ(), l.GetContent())
	}
	return sb.String()
}
