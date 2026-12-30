package session

import "time"

const programLookDelay = 150 * time.Millisecond

func (p *PTY) armProgramLook(look func()) {
	p.screenSettleMu.Lock()
	defer p.screenSettleMu.Unlock()
	if p.programLook != nil {
		return
	}
	p.programLook = time.AfterFunc(programLookDelay, func() {
		p.screenSettleMu.Lock()
		p.programLook = nil
		p.screenSettleMu.Unlock()
		look()
	})
}

func applyForegroundNames(w *WindowState, info foregroundInfo, running bool, shell string, titledBy int, write bool) (changed int) {
	if cmd := ClampDisplayText(foregroundCommand(info, running, shell)); cmd != w.ForegroundCmd {
		if write {
			w.ForegroundCmd = cmd
		}
		changed++
	}
	name := ClampDisplayText(untitledProgram(info, running, titledBy))
	command := ClampDisplayText(programCommand(name, info.argv))
	if name != w.ProgramName || command != w.ProgramCommand {
		if write {
			w.ProgramName, w.ProgramCommand = name, command
		}
		changed++
	}
	return changed
}

func (s *Session) refreshProgramName(ptyID string, resolve func(string) (foregroundInfo, bool)) {
	pty := s.GetPTY(ptyID)
	if pty == nil || pty.IsExited() {
		return
	}
	info, running := resolve(ptyID)
	shell := agentBaseName(s.getShell())
	titledBy := int(pty.titledBy.Load())
	retitles := func(st *SessionState) bool {
		for i := range st.Windows {
			if w := &st.Windows[i]; w.PTYID == ptyID && ClampDisplayText(untitledProgram(info, running, titledBy)) != w.ProgramName {
				return true
			}
		}
		return false
	}
	s.stateMu.RLock()
	stale := retitles(s.state)
	s.stateMu.RUnlock()
	if !stale {
		return
	}
	_ = s.mutateState(func(st *SessionState) error {
		if !retitles(st) {
			return errNoAgentDetectChange
		}
		for i := range st.Windows {
			if w := &st.Windows[i]; w.PTYID == ptyID {
				applyForegroundNames(w, info, running, shell, titledBy, true)
			}
		}
		return nil
	})
}
