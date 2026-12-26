package app

import (
	"flag"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/adrg/xdg"
)

const fuzzSteps = 300

const (
	fuzzFloorW     = 60
	fuzzFloorH     = 20
	fuzzShrinkTime = 15 * time.Second
)

func fuzzBudget(t *testing.T) time.Duration {
	if d, ok := t.Deadline(); ok {
		if left := time.Until(d) - 90*time.Second; left > 0 {
			return left
		}
	}
	return 8 * time.Minute
}

func inFuzzWorker() bool {
	f := flag.Lookup("test.fuzzworker")
	return f != nil && f.Value.String() == "true"
}

func fuzzScratch(t testing.TB) string {
	t.Helper()
	dir := t.TempDir()
	t.Cleanup(xdg.Reload)
	t.Setenv("XDG_STATE_HOME", dir)
	xdg.Reload()
	return dir
}

func envInt(t *testing.T, name string, def int) int {
	t.Helper()
	v := os.Getenv(name)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		t.Fatalf("%s=%q: %v", name, v, err)
	}
	return n
}
