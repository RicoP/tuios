package app_test

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/app"
	"github.com/Gaurav-Gosain/tuios/internal/apptest"
	"github.com/Gaurav-Gosain/tuios/internal/config"
)

type tilingDoor struct {
	name string
	run  func(f *apptest.Fixture)
}

func tilingDoors(t *testing.T) []tilingDoor {
	t.Helper()
	doors := []tilingDoor{
		{"key ctrl+b space", func(f *apptest.Fixture) { f.Keys("ctrl+b", "space") }},
		{"key t", func(f *apptest.Fixture) { windowMode(f); f.Keys("t") }},
	}
	tapeDoors := 0
	for method := range reflect.TypeFor[*app.OS]().Methods() {
		if !strings.HasSuffix(method.Name, "Tiling") || method.Type.NumIn() != 1 || method.Type.NumOut() != 1 ||
			method.Type.Out(0) != reflect.TypeFor[error]() {
			continue
		}
		tapeDoors++
		doors = append(doors, tilingDoor{"tape " + method.Name, func(f *apptest.Fixture) {
			out := method.Func.Call([]reflect.Value{reflect.ValueOf(f.M)})
			if err, _ := out[0].Interface().(error); err != nil {
				t.Errorf("%s: %v", method.Name, err)
			}
		}})
	}
	if tapeDoors < 3 {
		t.Fatalf("reflection found %d tape tiling commands, the tree has at least ToggleTiling, EnableTiling and DisableTiling", tapeDoors)
	}
	layoutModeRows := map[string]bool{
		"toggle_tiling": true, "toggle_shared_borders": true, "snap_fullscreen": true,
		"layout_prefix_load": true, "next_saved_layout": true, "prev_saved_layout": true,
		"layout_bsp": true, "layout_master_stack": true, "layout_scrolling": true, "layout_off": true,
	}
	paletteDoors := 0
	for _, item := range app.GetCommandPaletteItems() {
		if item.Category != "Layout" || !(layoutModeRows[item.Bind] || strings.HasPrefix(item.Bind, "set_master_position_")) {
			continue
		}
		paletteDoors++
		doors = append(doors, tilingDoor{"palette " + item.Name, palette(item.Name)})
	}
	if paletteDoors == 0 {
		t.Fatal("no palette rows in the Layout category, the palette has several")
	}
	return doors
}

func windowMode(f *apptest.Fixture) { f.Keys("ctrl+b", "esc") }

var sharedBorders = apptest.Settings(func(s *config.Settings) { s.SharedBorders = true })

func panesArea(f *apptest.Fixture) string {
	return strings.Join(f.Screen()[2:], "\n")
}

func visiblePanes(f *apptest.Fixture) int {
	n := 0
	for _, w := range f.M.Windows {
		if w.Workspace == f.M.CurrentWorkspace && !w.Minimized {
			n++
		}
	}
	return n
}

func checkEveryPaneWhole(t *testing.T, f *apptest.Fixture) {
	t.Helper()
	seen := map[string]bool{}
	for range visiblePanes(f) {
		f.Keys("tab")
		whole, cut := f.PaneFrames()
		for _, why := range cut {
			t.Errorf("a pane is cut by the screen with tiling off: %s\n%s", why, f.Text())
		}
		for _, b := range whole {
			seen[b.Title] = true
		}
	}
	for _, w := range f.M.Windows {
		if w.Workspace == f.M.CurrentWorkspace && !w.Minimized && !seen[w.Title()] {
			t.Errorf("%q never showed a whole frame of its own with tiling off (seen %q)\n%s", w.Title(), slices.Sorted(maps.Keys(seen)), f.Text())
		}
	}
}

func frameWidthAt(frames []apptest.Box, x int) int {
	i := slices.IndexFunc(frames, func(b apptest.Box) bool { return b.X0 == x })
	if i < 0 {
		return -1
	}
	return frames[i].X1 - frames[i].X0 + 1
}
