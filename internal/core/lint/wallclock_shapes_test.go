package lint_test

import (
	"os"
	"path/filepath"
	"testing"
)

// wallClockFixtureDir writes wallClockFixture into a directory of its own, one
// package with an external test package beside it, and returns the directory.
func wallClockFixtureDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, src := range wallClockFixture {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// wallClockFixtureWant is what the audit finds in wallClockFixture: each
// TestFlagged function's bounds, and nothing in a TestPassed one.
var wallClockFixtureWant = map[string]int{
	"x/x_test.go TestFlagged":            4,
	"x/x_test.go TestFlaggedLocally":     4,
	"x/x_test.go TestFlaggedStepped":     3,
	"x/x_test.go TestFlaggedLater":       1,
	"x/x_ext_test.go TestFlaggedOutside": 2,
}

// wallClockFixture is TestTheWallClockAuditReadsEachShape's package, by file:
// each shape the audit flags, and each it passes.
var wallClockFixture = map[string]string{
	"x.go": `package x

import "time"

// Grace is a constant an external test reads through the package's name.
const Grace = 5 * time.Second

// Wait is a variable declared with a constant duration, which a test may set
// to another and put back.
var Wait = 2 * time.Second

// Measured is a variable whose value no syntax shows constant.
var Measured = measure()

// Held is declared from a variable a file that sorts after this one declares.
var Held = Ask

func measure() time.Duration { return 0 }
`,
	"y.go": `package x

import "time"

// Ask is a variable declared with a constant duration, after Held's file.
var Ask = time.Minute
`,
	"x_test.go": `package x

import (
	"testing"
	"time"
)

const budget = 2 * time.Second

func TestFlagged(t *testing.T) {
	start := time.Now()
	if time.Since(start) > 5*time.Second {
	}
	took := time.Since(start)
	if took > budget {
	}
	if time.Now().Sub(start) >= time.Duration(3)*time.Second {
	}
	if 300*time.Millisecond < took {
	}
}

func TestFlaggedLocally(t *testing.T) {
	const ceiling = time.Second
	twice := 2 * ceiling
	var stall = time.Minute
	start := time.Now()
	took := time.Since(start)
	if took >= ceiling {
	}
	if took > twice {
	}
	if stall/2 < time.Since(start) {
	}
	var cfg struct{ Timeout time.Duration }
	cfg.Timeout = 2 * time.Second
	if took > cfg.Timeout {
	}
}

func TestFlaggedLater(t *testing.T) {
	start := time.Now()
	took := time.Since(start)
	if took >= Held/2 {
	}
}

func TestFlaggedStepped(t *testing.T) {
	limit := time.Second
	limit *= 5
	var later time.Duration
	later = 3 * time.Second
	saved := Wait
	t.Cleanup(func() { Wait = saved })
	Wait = time.Second
	start := time.Now()
	var took = time.Since(start)
	if took > limit {
	}
	if took > later {
	}
	if took > Wait {
	}
}

func TestPassed(t *testing.T) {
	start := time.Now()
	took := time.Since(start)
	reference := time.Since(start)
	if took > 2*reference {
	}
	cpu := clock() - 0
	if cpu > 5*time.Second {
	}
	if took > limit(reference) {
	}
	if took < 5*time.Second {
	}
	if 300*time.Millisecond > time.Since(start) {
	}
	allowed := 2 * time.Second
	if reference > allowed {
		allowed = 2 * reference
	}
	if took > allowed {
	}
	defer func(d time.Duration) { Wait = d }(Wait)
	Wait = time.Second
	if took > Wait {
	}
	if took > Measured {
	}
	c := config()
	if took > c.Timeout {
	}
}

func clock() time.Duration { return 0 }
func limit(d time.Duration) time.Duration { return d }
func config() struct{ Timeout time.Duration } {
	return struct{ Timeout time.Duration }{2 * time.Second}
}
`,
	"x_ext_test.go": `package x_test

import (
	"testing"
	"time"

	"example.com/other"
	"example.com/x"
)

func TestFlaggedOutside(t *testing.T) {
	start := time.Now()
	if time.Since(start) >= x.Grace {
	}
	if 2*x.Wait < time.Since(start) {
	}
}

func TestPassedOutside(t *testing.T) {
	start := time.Now()
	x.Wait = time.Since(start)
	if time.Since(start) > x.Wait {
	}
	if time.Since(start) > x.Measured {
	}
	if time.Since(start) > other.Grace {
	}
}
`,
}
