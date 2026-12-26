package app

import (
	"strings"

	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/session"
)

// SendsDaemonAction reports whether the key for action goes to the daemon
// as an intent instead of to its handler here.
func (m *OS) SendsDaemonAction(action string) bool {
	if !m.IsDaemonSession || !m.DaemonClient.DaemonActions() {
		return false
	}
	if session.IsDirectionAction(action) || session.IsLayoutAction(action) {
		return false
	}
	if !session.IsDaemonAction(action) {
		return false
	}
	switch action {
	case "move_workspace_left", "move_workspace_right", "close_workspace":
		return false
	}
	return true
}

// SendDaemonAction sends the key for action to the daemon. A focus it moves
// arrives with the push, and enters terminal mode there when the person
// asked for that on a targeted focus (auto_enter_terminal_on_focus).
func (m *OS) SendDaemonAction(action string) {
	if strings.HasPrefix(action, "select_window_") && m.Settings.AutoEnterTerminalOnFocus != config.AutoEnterTerminalOff {
		m.focusEnterPending = true
	}
	m.intentSent = true
	if err := m.DaemonClient.SendIntent("Action", action); err != nil {
		m.focusEnterPending = false
		m.ShowNotification("Could not reach the daemon: "+err.Error(), "error", m.Settings.NotificationDuration)
		return
	}
}

func (m *OS) takeFocusEnter(focusChanged bool) {
	if !m.focusEnterPending || !focusChanged {
		return
	}
	m.focusEnterPending = false
	if m.Mode == WindowManagementMode && m.FocusedWindow >= 0 {
		m.ChooseMode(TerminalMode, ModeCauseKey)
	}
}

// TakeIntentSent reports whether the input just handled sent a daemon action
// and clears the mark. The push that follows every input must not go out
// then: it carries this client's state from before the action, and landing
// after the daemon ran it, it put the panes' rectangles back where they were
// before, so the next sync moved them there (a swap undone on screen at the
// next close).
func (m *OS) TakeIntentSent() bool {
	sent := m.intentSent
	m.intentSent = false
	return sent
}
