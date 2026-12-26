package config

// DefaultPrefixRepeat is the prefix commands that stay armed when
// keybindings.repeat is unset, so the same key pressed again continues rather
// than being typed into a pane.
//
// They are the ones with a direction or a size: walking panes, moving one,
// resizing one, cycling a width, stepping through workspaces. What they have
// in common is that one press is rarely the whole intention. tmux marks the
// same kind of binding with -r, and all seventeen of its repeatable defaults
// are of this shape.
//
// Nothing destructive is here, and nothing that opens a panel. A second press
// of those is either a mistake or a dismissal, and neither should be made
// easier to do by accident.
var DefaultPrefixRepeat = []string{
	"nudge_window_left",
	"nudge_window_right",
	"nudge_window_up",
	"nudge_window_down",
	"resize_master_shrink",
	"resize_master_grow",
	"resize_height_shrink",
	"resize_height_grow",
	"next_window",
	"prev_window",
	"next_workspace",
	"prev_workspace",
	"focus_up",
	"focus_down",

	"prefix_next_attention",
	"prefix_next_finished",
	"terminal_next_window",
	"terminal_prev_window",
	"terminal_focus_left",
	"terminal_focus_right",
}
