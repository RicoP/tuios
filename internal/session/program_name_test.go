package session

import "testing"

// A window is named after its foreground binary until that process group sets
// a title of its own. A shell's prompt title does not name the program run
// from it.
func TestUntitledProgramName(t *testing.T) {
	for _, c := range []struct {
		name     string
		info     foregroundInfo
		titledBy int
		want     string
	}{
		{"program under a titled shell", foregroundInfo{pid: 20, comm: "htop"}, 10, "htop"},
		{"program with its own title", foregroundInfo{pid: 20, comm: "vim"}, 20, ""},
		{"titled shell at its prompt", foregroundInfo{pid: 10, comm: "bash"}, 10, ""},
		{"untitled login shell", foregroundInfo{pid: 10, argv: []string{"-bash"}}, 0, "bash"},
	} {
		if got := untitledProgram(c.info, true, c.titledBy); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// The title bar gets the program with its arguments, named by the binary
// rather than the path it was run from.
func TestProgramCommandKeepsArguments(t *testing.T) {
	got := programCommand("htop", []string{"/usr/bin/htop", "-d", "5"})
	if want := "htop -d 5"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
