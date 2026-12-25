package guard

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
)

// linearWorkBar is the most the guard's counted work may grow when its input
// grows fourfold. Linear work grows 4x; the bar leaves 1.5x of room over that,
// and each regression the bounds exist for grew 16x or more (a per-start walk
// of the whole line, a per-start re-tokenize of a payload, a per-segment budget
// over an unbounded segment count, a per-brace look-ahead to the end of the
// line), so the bar separates the two classes with room on both sides.
const linearWorkBar = 6.0

// workPerByteBar is the absolute bound beside the growth bar: at most this many
// units of work per byte of input. A ratio sees a cost CLASS but not a
// constant, and the speculation bounds overlap, so dropping any one of them
// leaves the cost linear with a constant tens of times larger — the 14.2s
// regression was exactly that, 64 starts each walking the whole line. The
// shapes the cost tests assert measure one to about fourteen units per byte.
// The bar is not a bound on every line: the costliest linear shape found so
// far, unknown dash-words between unknown program names (`$(a) -$(b) c;`
// repeated), measures about 27 units per byte at every length, and dash-words
// glued to double-quoted substitutions (`"$(a)"-x ` repeated) pay a constant
// floor of well over a million units to the bounded operand enumeration
// (maxOperandStates), so their per-byte figure falls as the line grows — about
// 89 at 18 KB and 28 at the 64 KB cap (review4-guard). Dropping one bound
// measures well over a hundred on a line of any length. The operand walk reads
// every token once per entry whose command the name can be, so the constant
// grows with the registry: an unknown program name followed by unknown
// dash-words (`$(a) -$(b) x` repeated) measured about 18 units per byte with
// fourteen bundled entries and about 20 with sixteen, the two rm-target
// entries of iss-2609282105242542, and about 24.7 once the retired spelling of
// the ledger flip took an entry of its own beside the library one
// (spc-2610100613109045, step 5), about 27.6 with the two stop-by-holder
// entries of ruling AS, about 28.6 once kill-port took one
// (iss-2610112232319827), and about 35 once the seven entries for starting
// another agent harness with its permission checks off took theirs. A line of
// substitutions at the walk's bound followed by plain words measured 40.0
// once the five branch- and worktree-deletion entries of iss-2610241239492159
// took theirs, about 62 once the twenty history-rewrite entries took theirs, and
// about 64 once the two entries of the stop took theirs, about 70 once the
// update with a tag took one, 72.0 once the two entries for setting the
// facilitator's mode took theirs (itd-2611252049031692), and 76.0 once the
// four entries refusing a workflow run's cancel took theirs
// (iss-2612022221042267). Unknown dash-words after an unknown program name
// measured 80.3, and the substitutions at the bound 80.0, once the entries
// for adding, registering and waiving a needed tool (itd-2611041815429986)
// stood beside those for approving a lab matrix plan and for a runner's XDG
// homes. The bar sits at 88, which keeps those shapes under it with room for
// a few more entries and stays below the hundred a dropped bound costs.
const workPerByteBar = 88.0

// checkWork runs one check over line against the bundled registry and returns
// the work the guard counted doing it (tally in work.go): bytes tokenized, bytes
// the brace look-ahead and the closing scans read, and tokens each pattern match
// walked. It reads past Check's length cap (maxCommandBytes), because the cost
// CLASS is a property of the reading, and a cap in front of a quadratic reading
// only hides it until the cap moves.
func checkWork(t *testing.T, line string) (Decision, int) {
	t.Helper()
	return checkWorkOn(t, Defaults(), line)
}

// checkWorkOn is checkWork against r, for a reading only a loaded registry
// makes (the forge-text check).
func checkWorkOn(t *testing.T, r Registry, line string) (Decision, int) {
	t.Helper()
	n := 0
	workTally = &n
	defer func() { workTally = nil }()
	d, err := r.check(line)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return d, n
}

// assertWorkGrowth is the cost guard's shape in place of a stopwatch
// (iss-2609240046582859): build the shape at base and at four times it, count
// the guard's work at each size, and fail when it grows faster than linear. A
// wall-clock ceiling measures the machine running the test, and a loaded gate
// run trips it with nothing wrong; what the bound protects is a cost CLASS, and
// a class is a count, the same on an idle machine and a loaded one.
func assertWorkGrowth(t *testing.T, build func(int) string, base int, why string) (small, large Decision) {
	t.Helper()
	return assertWorkGrowthOn(t, Defaults(), build, base, why)
}

// assertWorkGrowthOn is assertWorkGrowth against r.
func assertWorkGrowthOn(t *testing.T, r Registry, build func(int) string, base int, why string) (small, large Decision) {
	t.Helper()
	if raceEnabled {
		t.Skip("a deterministic count gains nothing under -race; the uninstrumented run asserts it")
	}
	sLine, lLine := build(base), build(4*base)
	if len(lLine) < 3*len(sLine) {
		t.Fatalf("the shape does not scale with its parameter: %d bytes at base, %d at four times it", len(sLine), len(lLine))
	}
	small, lo := checkWorkOn(t, r, sLine)
	large, hi := checkWorkOn(t, r, lLine)
	if lo == 0 {
		t.Fatalf("the %d-byte shape counted no work; it pins nothing", len(sLine))
	}
	growth := float64(hi) / float64(lo)
	t.Logf("%d -> %d bytes of input; %d -> %d units of work; growth %.2fx (bar %.1fx)", len(sLine), len(lLine), lo, hi, growth, linearWorkBar)
	if perByte := float64(hi) / float64(len(lLine)); perByte > workPerByteBar {
		t.Errorf("the guard did %.1f units of work per byte of a %d-byte input, want at most %.0f: %s",
			perByte, len(lLine), workPerByteBar, why)
	}
	if growth > linearWorkBar {
		t.Errorf("quadrupling the input multiplied the guard's work by %.2fx (%d -> %d), want at most %.1fx: %s",
			growth, lo, hi, linearWorkBar, why)
	}
	return small, large
}

// TestClosedOverDocumentsStayLinear — iss-2609290625381759. A document a
// substitution opens and never reads stays pending after the close, behind
// the documents pending around it; carrying it must not copy what is already
// pending at every close, which a document opened at every depth of a deep
// nest would make quadratic. The copies are not counted work, so the bytes
// the check allocates are held to the growth bar instead.
func TestClosedOverDocumentsStayLinear(t *testing.T) {
	if raceEnabled {
		t.Skip("allocation counts under -race measure the instrumentation")
	}
	build := func(n int) string {
		return strings.Repeat("cat <<E $(", n) + strings.Repeat(")", n)
	}
	allocated := func(line string) uint64 {
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		if _, err := Defaults().Check(line); err != nil {
			t.Fatalf("Check: %v", err)
		}
		runtime.ReadMemStats(&after)
		return after.TotalAlloc - before.TotalAlloc
	}
	small, large := allocated(build(1000)), allocated(build(4000))
	growth := float64(large) / float64(small)
	t.Logf("%d -> %d bytes allocated; growth %.2fx (bar %.1fx)", small, large, growth, linearWorkBar)
	if growth > linearWorkBar {
		t.Errorf("quadrupling the nest multiplied the bytes allocated by %.2fx, want at most %.1fx", growth, linearWorkBar)
	}
}

// TestLongScriptsOfFetchesStayLinear: a script's downloads and process
// listings are each noted once, however many commands could read them.
func TestLongScriptsOfFetchesStayLinear(t *testing.T) {
	if raceEnabled {
		t.Skip("a deterministic count gains nothing under -race; the uninstrumented run asserts it")
	}
	lines := func(n int, line func(int) string) string {
		var b strings.Builder
		for i := range n {
			b.WriteString(line(i) + "\n")
		}
		return b.String()
	}
	for name, build := range map[string]func(int) string{
		"downloads": func(n int) string {
			return lines(n, func(i int) string { return fmt.Sprintf(`curl u >"$f%d"`, i) })
		},
		"downloads, each read back": func(n int) string {
			return lines(n, func(i int) string { return fmt.Sprintf("curl u >\"$f%d\"\n\"$P\" \"$(cat a)\"", i) })
		},
		"process listings, each searched": func(n int) string {
			return lines(n, func(int) string { return "\"$Q\" aux > \"$f\"\ngrep x \"$f\" | xargs \"$K\"" })
		},
	} {
		t.Run(name, func(t *testing.T) {
			work := func(n int) (size, units int) {
				script := build(n)
				r := readingRegistry(scriptTree(t, map[string]string{"s.sh": script}), "")
				_, units = checkWorkOn(t, r, "bash s.sh")
				return len(script), units
			}
			sLen, lo := work(1 << 8)
			lLen, hi := work(1 << 10)
			if lo == 0 {
				t.Fatalf("the %d-byte script counted no work; it pins nothing", sLen)
			}
			growth := float64(hi) / float64(lo)
			t.Logf("%d -> %d bytes of script; %d -> %d units of work; growth %.2fx (bar %.1fx)", sLen, lLen, lo, hi, growth, linearWorkBar)
			if growth > linearWorkBar {
				t.Errorf("quadrupling the script multiplied the guard's work by %.2fx (%d -> %d), want at most %.1fx", growth, lo, hi, linearWorkBar)
			}
		})
	}
}

// growingCopies is a script of rounds that add a line to a file and copy it,
// each followed by then, and ending by last.
func growingCopies(rounds int, then, last string) string {
	var b strings.Builder
	for i := range rounds {
		fmt.Fprintf(&b, "echo line%d >> a\ncp a ./b\n%s", i, then)
	}
	return b.String() + last
}

// TestAScriptThatCopiesAGrowingFile: twice the rounds of copies cost at most
// about four times the steps; where each copy is also started, the text judged
// stops at what one command's scripts may hold.
func TestAScriptThatCopiesAGrowingFile(t *testing.T) {
	if raceEnabled {
		t.Skip("a deterministic count gains nothing under -race; the uninstrumented run asserts it")
	}
	for name, c := range map[string]struct {
		rounds     int
		then, last string
		bar        float64
	}{
		"the copies":        {rounds: 1 << 9, last: "\"$X\" ./b\n", bar: 4.5},
		"each copy started": {rounds: 500, then: "\"$X\" ./b\n", bar: 2.5},
	} {
		t.Run(name, func(t *testing.T) {
			work := func(rounds int) int {
				dir := scriptTree(t, map[string]string{"s.sh": growingCopies(rounds, c.then, c.last)})
				_, units := checkWorkOn(t, readingRegistry(dir, ""), "bash s.sh")
				return units
			}
			lo, hi := work(c.rounds), work(2*c.rounds)
			t.Logf("%d -> %d steps", lo, hi)
			if lo == 0 || float64(hi) > c.bar*float64(lo) {
				t.Errorf("twice the rounds took the guard from %d steps to %d, want at most %.1f times", lo, hi, c.bar)
			}
		})
	}
}
