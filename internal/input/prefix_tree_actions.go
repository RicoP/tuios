package input

import (
	"strconv"

	tea "charm.land/bubbletea/v2"
	"github.com/Gaurav-Gosain/tuios/internal/app"
	"github.com/Gaurav-Gosain/tuios/internal/config"
	"github.com/Gaurav-Gosain/tuios/internal/rexclient"
)

func (d *ActionDispatcher) registerPrefixTreeHandlers() {

	d.Register("new_workspace", handleNewWorkspace)
	d.Register("last_workspace", func(_ tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
		o.LastWorkspace()
		return o, nil
	})
	d.Register("break_pane", func(_ tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
		o.BreakPane()
		return o, nil
	})
	d.Register("last_session", func(_ tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
		o.LastSession()
		return o, nil
	})
	d.Register("send_prefix", func(_ tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
		forwardKeyToFocusedWindow(o.LeaderKeyPress(), o)
		return o, nil
	})
	d.Register("rex_detach", func(_ tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
		focused := o.GetFocusedWindow()
		if focused == nil || focused.ForegroundCmd != "tuios" {
			o.ShowNotification("The focused pane does not run a Rex shell.", "info", o.Settings.NotificationDuration)
			return o, nil
		}
		_ = focused.SendInput([]byte(rexclient.DetachSequence))
		return o, nil
	})
	d.Register("nest", func(_ tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
		if o.EnterNest() {
			o.ShowNotification("Nest mode is on. Press "+config.KeyLabel(o.Settings.GetNestExitKey())+" to leave it.", "info", o.Settings.NotificationDuration)
		} else {
			o.ShowNotification("Nest mode needs a focused pane.", "info", o.Settings.NotificationDuration)
		}
		return o, nil
	})
	d.Register("move_workspace_left", func(_ tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
		return o, o.MoveWorkspaceBy(-1)
	})
	d.Register("move_workspace_right", func(_ tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
		return o, o.MoveWorkspaceBy(1)
	})
	for i := 1; i <= 9; i++ {
		d.Register("send_to_workspace_"+strconv.Itoa(i), func(_ tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
			if o.FocusedWindow >= 0 && o.FocusedWindow < len(o.Windows) {
				o.MoveWindowToWorkspace(o.FocusedWindow, i)
			}
			return o, nil
		})
	}

	d.Register("reload_config", func(_ tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
		return o, o.ReloadConfigAsked()
	})
	d.Register("toggle_mouse", func(_ tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
		o.ToggleMouse()
		return o, nil
	})

}

func handleNewWorkspace(msg tea.KeyPressMsg, o *app.OS) (*app.OS, tea.Cmd) {
	ws := o.NewWorkspaceTarget()
	if ws == 0 {
		o.ShowNotification("Every workspace has a pane", "info", o.Settings.NotificationDuration)
		return o, nil
	}
	o.SwitchToWorkspace(ws)
	if o.GetWorkspaceWindowCount(o.CurrentWorkspace) > 0 || (o.UserConfig != nil && o.UserConfig.Workspaces.NewWindowWhenEmpty) {
		return o, nil
	}
	return handleNewWindow(msg, o)
}
