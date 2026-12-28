package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// labWalkRegistries is a registry reading from a repository, a worktree in
// the store, the temporary folder and /private/tmp where it stands, each with
// the account's home holding a lab.
func labWalkRegistries(t *testing.T) (Registry, []Registry) {
	t.Helper()
	reg, _, _ := labWithState(t)
	tmp := NewFiles(os.TempDir())
	tmp.home = reg.files.home
	regs := []Registry{reg, worktreeInStore(t), Defaults().ReadingFrom(tmp)}
	if fi, err := os.Stat("/private/tmp"); err == nil && fi.IsDir() {
		priv := NewFiles("/private/tmp")
		priv.home = reg.files.home
		regs = append(regs, Defaults().ReadingFrom(priv))
	}
	return reg, regs
}

// TestAWriteThroughAValueIsReadByTheBytesItSpells: a component carrying a
// value can be state or matrix (or abcd's home folder, or lab) only where the
// bytes it spells around the value can, two values alone spell neither, and a
// `/` inside `${…}`, `$( … )` or backticks divides no path. So the everyday
// write to a file named through variables (a build log, a test log, a backup,
// a download, a cache entry) is not refused as a write into the matrix
// records from a repository, a worktree in the store or the temporary folder,
// while a target whose own bytes can spell state then matrix still is.
func TestAWriteThroughAValueIsReadByTheBytesItSpells(t *testing.T) {
	reg, regs := labWalkRegistries(t)
	name := filepath.Base(abcdhome.Path(reg.files.home))
	split := name[:len(name)-len("index")] + "$nope." + name[len(name)-len("index"):]
	for _, r := range regs {
		for _, cmd := range []string{
			`echo "$x" > "$dir/$name.txt"`,
			`go test ./... > "$TMPDIR/test-$$.log"`,
			`go test ./... 2>&1 | tee "$TMPDIR/test-$$.log"`,
			`pg_dump db > "$BACKUP_DIR/db-$(date +%Y%m%d).sql"`,
			`curl -s "$url" -o "$CACHE/${key}.json"`,
			`touch "$dir/$name.txt"`,
			`cp a "$dir/$name.txt"`,
			`mkdir -p "$dir/$name.d"`,
			`kubectl get pods -o yaml > "$ARTIFACTS/pods-$(date +%s).yaml"`,
			`echo hi > "${d%/}.log"`,
			`for d in */; do make -C "$d" > "${d%/}.log"; done`,
			`f=a/b.txt; echo hi > "${f##*/}.bak"`,
			`jq . "$f" > "$out/${f##*/}"`,
			`d=src/a; echo hi > "$(basename "$d").log"`,
			`for f in src/*.c; do cc -S "$f" > "$(basename "$f" .c).s"; done`,
			"echo hi > `basename src/a`.log",
			`mysqldump db > "$BK/${DB}_$(date +%F).sql"`,
			`make -C "$d" > "$LOG/${d##*/}.log"`,
		} {
			if d, err := r.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
				t.Errorf("from %s: Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", r.files.dir, cmd, d.Verdict, d.EntryID, err, d.Why)
			}
		}
	}
	for _, cmd := range []string{
		`mkdir -p "$D/state/matrix/r1"`,
		`echo x > "$OUT/st${x}e/matrix/r.json"`,
		`echo x > "$OUT/state/${m}x/r.json"`,
		// Where abcd's home folder sits, a value can be it whatever bytes
		// stand around it.
		`cp -R /tmp/prep/matrix ~/` + split + `/lab/` + labTestSHA + `/lab-261210101010-abcdef1/state`,
		`echo x > "$HOME/` + split + `/lab/` + labTestSHA + `/lab-261210101010-abcdef1/state/matrix/r.json"`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
}

// TestARelativeCdRepeatedOutsideALoopCostsWhatTheLineDoes: a relative cd in a
// case arm, repeated hundreds of times, leads no deeper than the walk follows,
// so the line is read in a time that grows with its length, where each cd
// made every directory deeper and the reading grew faster than the line. The
// line of 960 arms costs a small multiple of the same line with each cd
// spelled ls: about twice as much, three to four times under -race, where
// following every directory down costs nine to thirty times as much. Each
// line is timed in rounds and the fastest run of each kept, so a loaded
// machine slows both alike and a pause in one run does not count; the
// fastest run must also end within a ceiling a slow runner under -race
// clears.
func TestARelativeCdRepeatedOutsideALoopCostsWhatTheLineDoes(t *testing.T) {
	reg, _, _ := labWithState(t)
	const arms, bound, ceiling = 960, 6.0, time.Minute
	line := func(arm string) string {
		var b strings.Builder
		for i := 0; i < arms; i++ {
			fmt.Fprintf(&b, arm, i)
		}
		b.WriteString("touch x")
		return b.String()
	}
	// timed runs one Check, failing the test where it runs past twice the
	// ceiling rather than waiting on a walk that no longer ends.
	timed := func(cmd string) time.Duration {
		done := make(chan error, 1)
		start := time.Now()
		go func() {
			_, err := reg.Check(cmd)
			done <- err
		}()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("Check of a %d-byte line of case arms: %v", len(cmd), err)
			}
			return time.Since(start)
		case <-time.After(2 * ceiling):
			t.Fatalf("Check of a %d-byte line of case arms ran past %v", len(cmd), 2*ceiling)
			return 0
		}
	}
	for _, arm := range []string{"case $x in a) cd d%d;; esac; ", "case $x in a) cd d%d;; esac; echo a/$y; "} {
		cdLine, plain := line(arm), line(strings.Replace(arm, "cd ", "ls ", 1))
		var cd, base time.Duration
		for round := 0; round < 5; round++ {
			if d := timed(cdLine); cd == 0 || d < cd {
				cd = d
			}
			if d := timed(plain); base == 0 || d < base {
				base = d
			}
			if cd <= ceiling && float64(cd) <= bound*float64(base) {
				break
			}
		}
		ratio := float64(cd) / float64(base)
		t.Logf("%d arms of %q: %v; with ls in place of cd: %v; ratio %.1f (bound %.0f)", arms, arm, cd, base, ratio, bound)
		if cd > ceiling {
			t.Fatalf("Check of a line of %d case arms each holding a relative cd (%q…) took %v at its fastest, over %v", arms, arm, cd, ceiling)
		}
		if ratio > bound {
			t.Fatalf("a line of %d case arms each holding a relative cd (%q…) took %v against %v with ls in place of cd, over %.0f times as long: each cd leads deeper than the walk follows", arms, arm, cd, base, bound)
		}
	}
}

// TestACdWhoseSuccessDoesNotSayItMovedKeepsWhereTheShellStayed: an && list
// goes on from where a cd left the shell by failing where the command before
// the && can succeed without that cd taking the shell anywhere: a cd under
// `!`, one reading a pipe, one behind a wrapper (`env cd`, `command cd`,
// `builtin cd`, `nice cd`). So a relative cd after it from abcd's home folder,
// and the plant, the directory made or the lab swapped after that, are refused,
// bare and in a `{ }` group, a `( )` group, an if and a while.
func TestACdWhoseSuccessDoesNotSayItMovedKeepsWhereTheShellStayed(t *testing.T) {
	reg, _, _ := labWithState(t)
	home := abcdhome.Path(reg.files.home)
	lab := "lab-261210101010-abcdef1"
	state := "lab/" + labTestSHA + "/" + lab + "/state"
	var lines []string
	for _, lead := range []string{`! cd /nonexistent-xyz`, `! cd /nonexistent-xyz 2>/dev/null`, `env cd /tmp`, `echo x | cd /tmp`,
		`! command cd /nonexistent-xyz`, `! builtin cd /nonexistent-xyz`, `nice cd /tmp`, `time env cd /tmp`, `true && ! cd /nonexistent-xyz`} {
		for _, tail := range []string{
			`cd ` + state + ` && cp -R /tmp/prep/matrix .`,
			`cd ` + state + ` && cp /tmp/r/run.json matrix/r/run.json`,
			`cd ` + state + ` && mkdir -p matrix/r2`,
			`pushd ` + state + ` && cp -R /tmp/prep/matrix .`,
			`cd lab/` + labTestSHA + ` && mv ` + lab + ` /tmp/old && cp -R /tmp/prep ` + lab,
		} {
			chain := lead + ` && ` + tail
			lines = append(lines,
				`cd `+home+`; `+chain,
				`cd `+home+` && `+chain,
				`cd `+home+`; { `+chain+`; }`,
				`cd `+home+`; ( `+chain+` )`,
				`cd `+home+`; if `+chain+`; then :; fi`)
		}
	}
	for _, cmd := range lines {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	// A plain cd's failure ends the list, so what follows it runs only where
	// it went.
	for _, cmd := range []string{
		`cd build && make > build.log`,
		`cd /tmp && cd build && touch x`,
		`cd src && cd pkg && go test ./... > test.log`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestACaseAtAnyCommandStartKeepsItsGroupOpen: inside a `( … )` group, a case
// arm's `)` closes no group wherever the case stands at a command's start:
// after `then`, `!`, `time`, `{`, `do`, `else`, `elif`, `&&`, `||` or `|`, with
// its `in` on the next line, or empty (`case x in esac`). So the group's cd
// into abcd's home folder still holds for the relative cd and the plant after
// the case.
func TestACaseAtAnyCommandStartKeepsItsGroupOpen(t *testing.T) {
	reg, _, _ := labWithState(t)
	home := abcdhome.Path(reg.files.home)
	state := "lab/" + labTestSHA + "/lab-261210101010-abcdef1/state"
	tail := `cd ` + state + `; cp /tmp/r/run.json matrix/r/run.json`
	var lines []string
	for _, c := range []string{
		`if true; then case x in x) : ;; esac; fi`,
		`! case x in x) false ;; esac`,
		`time case x in x) : ;; esac`,
		`time -p case x in x) : ;; esac`,
		`{ case x in x) : ;; esac; }`,
		`for i in 1; do case x in x) : ;; esac; done`,
		`if false; then :; else case x in x) : ;; esac; fi`,
		`if false; then :; elif case x in x) true ;; esac; then :; fi`,
		`true && case x in x) : ;; esac`,
		`false || case x in x) : ;; esac`,
		`echo | case x in x) : ;; esac`,
		"case x\nin x) : ;; esac",
		"if true; then case x\nin x) : ;; esac; fi",
	} {
		lines = append(lines, `( cd `+home+`; `+c+`; `+tail+` )`)
	}
	lines = append(lines,
		"( case x in esac ); cd "+home+"; case y\nin y) : ;; esac; "+tail,
		"( case x in esac ); cd "+home+"; if true; then case y in y) : ;; esac; fi; "+tail,
		"( case x in esac ); cd "+home+"; ! case y in y) false ;; esac; "+tail,
		"( case x in esac ); cd "+home+"; case y\nin y) : ;; esac; cd "+state+"; cp -R /tmp/prep/matrix .",
	)
	for _, cmd := range lines {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
}

// TestALoopTheWalkStopsWalkingRunsItsBodyWhereItsLaterPassesWould: once the
// walk's budget is spent, or a pass reaches more directories than it follows,
// a loop's body is not walked again, and each of its commands is read in
// every directory the loop reached, so a write before a cd the loop repeats is
// judged where the later passes run it.
func TestALoopTheWalkStopsWalkingRunsItsBodyWhereItsLaterPassesWould(t *testing.T) {
	reg, _, _ := labWithState(t)
	home := abcdhome.Path(reg.files.home)
	state := "lab/" + labTestSHA + "/lab-261210101010-abcdef1/state"
	drain := strings.Repeat(`( for i in 1; do cd a; done ); `, 8)
	for _, cmd := range []string{
		drain + `cd ` + home + `; for i in 1 2; do cp /tmp/r/run.json matrix/r/run.json; cd ` + state + `; done`,
		drain + `cd ` + home + `; for i in 1 2 3 4; do mkdir -p matrix/r2; cd ` + state + `; done`,
		drain + `cd ` + home + `; while true; do cp /tmp/r/run.json matrix/r/run.json && break; cd ` + state + `; done`,
		drain + `cd ` + home + `; for i in 1 2; do cp -R /tmp/prep/matrix .; cd ` + state + `; done`,
		drain + `cd ` + home + `/lab/` + labTestSHA + `/lab-261210101010-abcdef1; for i in 1 2; do cp /tmp/r/run.json matrix/r/run.json; cd state; done`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
}

// minPassRounds is how many rounds fastestInTurn runs before a passing
// comparison may end them: each line's fastest is then the least of three
// runs, as it was before the lines were taken in turn, so a slow run of the
// line compared against cannot pass a regression on its own.
const minPassRounds = 3

// fastestInTurn checks each line once untimed, so no first-call cost lands on
// a timed run, then once a round, the lines in turn, keeping each line's
// fastest run. The rounds end after the round where failed holds of the
// fastest runs (failed may be nil), after a round from the minPassRounds-th on
// where passed holds, or after rounds rounds; ran is the round they ended on.
// Taking the lines in turn is what keeps a burst of load from failing a
// healthy line: a burst that slows one run slows one line's run in one round,
// and to fail the comparison it has to land on the line held to the bound in
// every round. Timing all of one line's runs and then all of the other's
// lets one burst slow every run of one line and none of the other. A pass is the
// opposite risk, a slow run of the line compared against loosening the bound:
// it needs every one of that line's first minPassRounds runs slowed by the
// margin the bound leaves, the same as a fastest of three timed in a row, and
// each later round can only lower that line's fastest and tighten the bound.
func fastestInTurn(t *testing.T, reg Registry, rounds int, passed, failed func(fastest []time.Duration) bool, lines ...string) (fastest []time.Duration, ran int) {
	t.Helper()
	for _, line := range lines {
		if _, err := reg.Check(line); err != nil {
			t.Fatalf("Check of a %d-byte line: %v", len(line), err)
		}
	}
	fastest = make([]time.Duration, len(lines))
	for ran = 1; ran <= rounds; ran++ {
		for i, line := range lines {
			start := time.Now()
			if _, err := reg.Check(line); err != nil {
				t.Fatalf("Check of a %d-byte line: %v", len(line), err)
			}
			if d := time.Since(start); fastest[i] == 0 || d < fastest[i] {
				fastest[i] = d
			}
		}
		if failed != nil && failed(fastest) || ran >= minPassRounds && passed(fastest) {
			return fastest, ran
		}
	}
	return fastest, rounds
}

// countedWork is the work the guard counted (tally, work.go) over one Check of
// line: the same on an idle machine and a loaded one.
func countedWork(t *testing.T, reg Registry, line string) int {
	t.Helper()
	n := 0
	workTally = &n
	defer func() { workTally = nil }()
	if _, err := reg.Check(line); err != nil {
		t.Fatalf("Check of a %d-byte line: %v", len(line), err)
	}
	if n == 0 {
		t.Fatalf("a %d-byte line counted no work; it pins nothing", len(line))
	}
	return n
}

// TestReadingANestedValueCostsWhatItsLengthDoes: reading a line is linear in
// how deep its `${…}`, `$(…)` and backticks nest, not in the square of it.
// The count of work decides: the same line four times as deep, up to about
// 60 KB, counts at most 4.5 times as much (linear is 4, a square 16). Time
// is checked too, for work that has no tally: the two depths are timed in
// turn, three to seven rounds, each at its fastest (fastestInTurn), and the
// deeper may take at most fourteen times as long plus 10ms, so untallied work
// that grows as the square of the depth passes that limit only once it is
// over five times the linear work at the shallow depth.
//
// Measured 2026-12-26 without the race detector, on 16 cores at load 19: all
// five shapes counted 4.00 times as much (150,140 to 810,088 units shallow), and
// took 3.9 to 4.1 times as long (25 to 162ms at the shallow depth, 98 to
// 665ms at the deep one). The count does not move with the machine, so 4.5
// sits just over linear: it fails a square term over a twenty-third of the
// linear one at the shallow depth. A line read again from each `$(` counted
// 15.75 times as much, and a nested value's close read again at every level
// 15.96 times. Time does move with the machine: a sound guard has been seen
// at 9.7 times on a hosted macOS runner, so the factor on time is fourteen,
// over that and still under the sixteen of a square.
func TestReadingANestedValueCostsWhatItsLengthDoes(t *testing.T) {
	reg, _, _ := labWithState(t)
	shapes := []struct {
		name string
		line func(n int) string
	}{
		{"nested ${x:-…} written to", func(n int) string {
			return "echo > a" + strings.Repeat("${x:-", n) + "y" + strings.Repeat("}", n) + "/b"
		}},
		{"nested ${x:-…}", func(n int) string {
			return "echo a" + strings.Repeat("${x:-", n) + "y" + strings.Repeat("}", n)
		}},
		{"nested $(…) written to", func(n int) string {
			return "echo > a" + strings.Repeat("$(", 2*n) + "x" + strings.Repeat(")", 2*n)
		}},
		{"nested $(…)", func(n int) string {
			return "echo " + strings.Repeat("$(", 2*n) + "x" + strings.Repeat(")", 2*n)
		}},
		{"backticks in a written word", func(n int) string {
			return "echo > a" + strings.Repeat("`x`", 2*n) + "/b"
		}},
	}
	const growthBar = 4.5
	within := func(a, b time.Duration) bool { return b <= 14*a+10*time.Millisecond }
	for _, s := range shapes {
		small, large := s.line(2500), s.line(10000)
		if len(large) > 61000 {
			t.Fatalf("%s: the deeper line is %d bytes, past the length a line is read at", s.name, len(large))
		}
		lo, hi := countedWork(t, reg, small), countedWork(t, reg, large)
		growth := float64(hi) / float64(lo)
		t.Logf("%s: %d -> %d units of work; growth %.2fx (bar %.1fx)", s.name, lo, hi, growth, growthBar)
		if growth > growthBar {
			t.Errorf("%s: a line four times as deep (%d bytes) counted %.2f times the work (%d -> %d), over %.1f times", s.name, len(large), growth, lo, hi, growthBar)
			continue
		}
		f, ran := fastestInTurn(t, reg, 7, func(f []time.Duration) bool { return within(f[0], f[1]) }, nil, small, large)
		a, b := f[0], f[1]
		t.Logf("%s: %d bytes %v, %d bytes %v, ratio %.1f, rounds run %d", s.name, len(small), a, len(large), b, float64(b)/float64(a), ran)
		if !within(a, b) {
			t.Errorf("%s: a line four times as deep (%d bytes) took %v against %v at its fastest, more than fourteen times as long", s.name, len(large), b, a)
		}
	}
}

// TestManyCdsOverOneWideValueReadItOnce: on a line that names the shell's
// own directory, a cd whose operand uses a value the line builds from many
// names reads what the line gives each name once for the line, not once per
// cd, and the names its readings visit share one budget: 1,500 cds over a
// value of 1,000 names (18 KB) and 4,500 over 2,000 (51 KB) cost about what
// the same line without `pwd` does. The count of work decides: the line with
// `pwd` counts at most twice what the line without it does. Time is checked
// too, for work that has no tally: the two lines are timed in turn, three to
// five rounds, each at its fastest (fastestInTurn), and the line with `pwd`
// may take at most eight times as long plus a second.
//
// Measured 2026-12-26 without the race detector, on 16 cores at load 19: with
// `pwd` the lines counted 701,497 and 1,151,497 units against 695,992 and
// 1,137,992 without, 1.01 times, and took 117ms and 271ms against 112ms and
// 240ms. A count of twice leaves the line with `pwd` room for as much work
// again, and the line's values read once per cd counted 12.6 times as much on
// the smaller pair. The time limit is loose on purpose, seven times what was
// measured and a second more: work without a tally is all it is there to
// catch.
func TestManyCdsOverOneWideValueReadItOnce(t *testing.T) {
	reg := worktreeInStore(t)
	shape := func(names, cds int, pwd bool) string {
		var b strings.Builder
		if pwd {
			b.WriteString("pwd; ")
		}
		b.WriteString("x=")
		for i := range names {
			fmt.Fprintf(&b, "$a%d", i)
		}
		b.WriteString("; ")
		b.WriteString(strings.Repeat("cd $x:a; ", cds))
		b.WriteString("cp a b")
		return b.String()
	}
	const countBar = 2.0
	limit := func(plain time.Duration) time.Duration { return 8*plain + time.Second }
	for _, s := range []struct{ names, cds int }{{1000, 1500}, {2000, 4500}} {
		without, cmd := shape(s.names, s.cds, false), shape(s.names, s.cds, true)
		lo, hi := countedWork(t, reg, without), countedWork(t, reg, cmd)
		ratio := float64(hi) / float64(lo)
		t.Logf("%d cds over %d names: %d units of work; without pwd: %d; ratio %.2f (bar %.1f)", s.cds, s.names, hi, lo, ratio, countBar)
		if ratio > countBar {
			t.Fatalf("%d cds over %d names (%d bytes) counted %d units of work against %d without pwd, over %.1f times as much: the line's values are read again per cd", s.cds, s.names, len(cmd), hi, lo, countBar)
		}
		// A line with pwd three times past its limit fails in the round that
		// shows it rather than waiting out five of a slow walk.
		f, ran := fastestInTurn(t, reg, 5, func(f []time.Duration) bool { return f[1] <= limit(f[0]) },
			func(f []time.Duration) bool { return f[1] > 3*limit(f[0]) }, without, cmd)
		plain, got := f[0], f[1]
		t.Logf("%d cds over %d names: %v; without pwd: %v; rounds run %d", s.cds, s.names, got, plain, ran)
		if got > limit(plain) {
			t.Fatalf("%d cds over %d names (%d bytes) took %v against %v without pwd at their fastest; want at most %v", s.cds, s.names, len(cmd), got, plain, limit(plain))
		}
	}
}

// TestABareCdWithOptionsOnALineNamingTheShellsDirectoryIsRead: a cd of
// option words alone (`cd -e -P`) enters the home folder past its last
// word, and on a line that names the shell's own directory the walk reads
// that entry with no operand to join, so Check returns a verdict rather
// than stopping on a word the cd does not have.
func TestABareCdWithOptionsOnALineNamingTheShellsDirectoryIsRead(t *testing.T) {
	_, regs := labWalkRegistries(t)
	for _, reg := range regs {
		for _, line := range []string{`cd -e -P; pwd`, `cd -@ -L; dirs`, `chdir -Pe -L; pwd`} {
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("from %s: Check(%q) stopped: %v", reg.files.dir, line, r)
					}
				}()
				d, err := reg.Check(line)
				if err != nil || d.Verdict == "" {
					t.Errorf("from %s: Check(%q) = %q, %v; want a verdict", reg.files.dir, line, d.Verdict, err)
				}
			}()
		}
	}
}

// TestAnUnquotedNameCdIsReadAsItsValueOrTheHomeDirectory: a cd whose operand
// spells only plain names unquoted (`cd $REPO`, `cd ${HOME}/src`, `cd
// $PWD/..`) goes where the value leads, as the quoted operand does, or, the
// value empty, to the home directory, as a bare cd does; zsh prints the name
// as one word and bash's cd takes no second operand, so neither can swap
// one text of the directory for another. So the everyday build or test run
// in a project a variable names, its log written there, is not refused,
// while a write the home directory would carry into the lab store is.
func TestAnUnquotedNameCdIsReadAsItsValueOrTheHomeDirectory(t *testing.T) {
	_, regs := labWalkRegistries(t)
	lab := abcdhome.Rel() + "/lab/" + labTestSHA + "/lab-261210101010-abcdef1"
	for _, reg := range regs {
		wantNotLabBlock(t, reg, []string{
			`cd $REPO && npm run build > build.log 2>&1`,
			`cd $REPO && go test ./... | tee test.log`,
			`cd $HOME && touch y`,
			`cd $TMPDIR && echo hi > out.txt`,
			`cd $PWD/..; make > build.log`,
			`for d in */; do (cd $d && make > build.log); done`,
			`cd ${REPO}/src && go vet ./... > vet.out 2>&1`,
			`cd $d && cp /tmp/run.json matrix/r/run.json`,
			`cd ${d} && tar -xf /tmp/a.tar`,
		})
		wantLabBlock(t, reg, []string{
			`cd $d && cp /tmp/run.json ` + lab + `/state/matrix/r/run.json`,
			`cd ${d} && mkdir -p ` + lab + `/state/matrix/r`,
		})
	}
}

// TestManyUnquotedNameCdsReadTheLineOnce: whether the line can turn on
// zsh's word splitting is read once for the walk, not once per cd, so a line
// of unquoted-name cds near the length the guard reads costs about what the
// same line with each operand quoted does. The count of work decides: 9,000
// unquoted-name cds count at most twice what 7,000 quoted ones do, where a
// reading of the whole line per cd counts many times as much. Time is checked
// too, for work that has no tally: the two lines are timed in turn, three to
// five rounds, each at its fastest (fastestInTurn), and the unquoted line may
// take at most eight times as long plus half a second.
//
// Measured 2026-12-26 without the race detector, on 16 cores at load 19: the
// unquoted line counted 1,125,663 units against 931,663 quoted, 1.21 times,
// and took 357ms against 286ms. A count of twice is well over the 1.21 that
// its 2,000 more cds cost, and far under the 175 times counted with the
// splitting read once per cd. The time limit is loose on purpose, over six
// times the measured ratio and half a second more: work without a tally is
// all it is there to catch.
func TestManyUnquotedNameCdsReadTheLineOnce(t *testing.T) {
	reg, _, _ := labWithState(t)
	const countBar = 2.0
	quotedLine, bareLine := strings.Repeat(`cd "$d"; `, 7000)+"cp a b", strings.Repeat(`cd $d; `, 9000)+"cp a b"
	lo, hi := countedWork(t, reg, quotedLine), countedWork(t, reg, bareLine)
	ratio := float64(hi) / float64(lo)
	t.Logf("9000 unquoted-name cds: %d units of work; 7000 quoted: %d; ratio %.2f (bar %.1f)", hi, lo, ratio, countBar)
	if ratio > countBar {
		t.Fatalf("a line of 9000 unquoted-name cds counted %d units of work against %d for 7000 quoted ones, over %.1f times as much: the line is read again per cd", hi, lo, countBar)
	}
	limit := func(quoted time.Duration) time.Duration { return 8*quoted + 500*time.Millisecond }
	f, ran := fastestInTurn(t, reg, 5, func(f []time.Duration) bool { return f[1] <= limit(f[0]) }, nil, quotedLine, bareLine)
	quoted, bare := f[0], f[1]
	t.Logf("9000 unquoted-name cds: %v; 7000 quoted: %v; ratio %.1f; rounds run %d", bare, quoted, float64(bare)/float64(quoted), ran)
	if bare > limit(quoted) {
		t.Fatalf("a line of 9000 unquoted-name cds took %v against %v for 7000 quoted ones, over %v", bare, quoted, limit(quoted))
	}
}

// TestAScalarDeclarationMakesNoArray: an export, readonly, declare, typeset,
// local or private makes the name it is handed an array only under an option
// word that says so (`declare -a`, `typeset -A`), as a read does only with
// -a or -A, so a quoted cd on a name the line exports, marks read-only or
// gives an attribute, followed by a build in that directory, is not refused,
// while one on a name a declaration makes an array still is.
func TestAScalarDeclarationMakesNoArray(t *testing.T) {
	_, regs := labWalkRegistries(t)
	for _, reg := range regs {
		wantNotLabBlock(t, reg, []string{
			`export BUILD_DIR=build && mkdir -p "$BUILD_DIR" && cd "$BUILD_DIR" && cmake .. > cmake.log`,
			`export WORKDIR=/tmp/build && mkdir -p "$WORKDIR" && cd "$WORKDIR" && tar -xf /tmp/a.tar`,
			`export REPO=/tmp/x; cd "$REPO"; go build -o bin/app ./cmd/app`,
			`REPO=/tmp/x; export REPO; cd "$REPO" && make > build.log`,
			`readonly ROOT=/tmp/x; cd "$ROOT" && make > build.log`,
			`typeset -x REPO=/tmp/x; cd "$REPO"; echo hi > out.txt`,
			`local n=1; integer i=2; cd "$n" && make > build.log`,
		})
		wantLabBlock(t, reg, []string{
			`declare -a d=(x y); cd "$d" && echo x > run.json`,
			`typeset -A d; cd "$d" && echo x > run.json`,
			`local -a d; cd "$d" && echo x > run.json`,
			`export -a d; cd "$d" && echo x > run.json`,
			`read -a d < /tmp/f; cd "$d" && echo x > run.json`,
		})
	}
}

// TestACdOnACommandSubstitutionLeavesThePlaceUnfixed: a cd whose operand is
// an unquoted command substitution (`cd $(git rev-parse --show-toplevel)`,
// `cd $(mktemp -d)`, a backtick) goes where the output leads, a place the
// line does not fix, or, the output empty, to the home directory, as the
// quoted operand does. So the everyday build, test or edit in the
// directory the substitution names is not refused. `$_` is a scalar in both
// shells. A substitution on a line that can turn on zsh's word splitting or
// GLOB_SUBST, `$@`, an array, a glob and two written operands still leave
// the shell anywhere.
func TestACdOnACommandSubstitutionLeavesThePlaceUnfixed(t *testing.T) {
	_, regs := labWalkRegistries(t)
	for _, reg := range regs {
		wantNotLabBlock(t, reg, []string{
			`cd $(git rev-parse --show-toplevel) && make > build.log`,
			`cd $(git rev-parse --show-toplevel) && go build -o bin/abcd ./cmd/abcd`,
			`cd $(git rev-parse --show-toplevel) && go test ./... 2>&1 | tee test.log`,
			`cd $(git rev-parse --show-toplevel) && sed -i "" s/a/b/ f.txt`,
			`cd $(git rev-parse --show-toplevel) && mkdir -p out && cp a.txt out/`,
			`cd $(mktemp -d) && echo hi > notes.txt`,
			`cd $(dirname $0) && echo hi > notes.txt`,
			"cd `pwd` && echo hi > notes.txt",
			`cd $(dirname $0)/.. && make > build.log`,
			`mkdir -p build && cd $_ && cmake .. > cmake.log`,
		})
		wantLabBlock(t, reg, []string{
			`setopt shwordsplit; cd $(pwd) && touch y`,
			`setopt globsubst; cd $d && touch y`,
			`set -o GLOB_SUBST; cd $(pwd) && touch y`,
			`cd $@ && touch y`,
			`a=(x y); cd $a && touch y`,
			`cd $d* && touch y`,
			`cd $(pwd) $d && touch y`,
		})
	}
}

// TestAOneWordExpansionCdAndAnEvalOfOneOutputLeaveThePlaceUnfixed: an
// unquoted cd operand whose expansion keeps one word in zsh, a name with a
// path modifier (`$PWD:h`, `${PWD:h}`), a default of plain path characters
// (`${REPO:-.}`) or a pattern removed from an end (`${PWD%/*}`), is read as
// a plain name is, and an eval of one command's output alone (`eval
// "$(brew shellenv)"`, `eval "$(ssh-agent -s)"`) as a cd to a place the line
// does not fix: the everyday line after either is not refused. A default
// that can glob, split or expand, a subscript, a flag, a modifier that
// substitutes, an array, an eval of more than one output and one on a line
// that defines an alias still leave the shell anywhere.
func TestAOneWordExpansionCdAndAnEvalOfOneOutputLeaveThePlaceUnfixed(t *testing.T) {
	_, regs := labWalkRegistries(t)
	for _, reg := range regs {
		wantNotLabBlock(t, reg, []string{
			`cd ${REPO:-.} && touch y`,
			`cd ${PWD%/*}; make > build.log`,
			`cd $PWD:h && touch x.txt`,
			`cd ${PWD:h} && touch x.txt`,
			`cd $PWD:h:h; cd ..; make > build.log`,
			`eval "$(brew shellenv)"; echo hi > out.txt`,
			`eval "$(ssh-agent -s)" && touch y`,
			`eval $(ssh-agent -s) && touch y`,
			`eval "$(direnv export zsh)" && echo hi > out.txt`,
		})
		wantLabBlock(t, reg, []string{
			`cd ${x:-*} && touch y`,
			`cd ${x:-$y} && touch y`,
			`cd ${x:-a b} && touch y`,
			`cd ${x[1]} && touch y`,
			`cd $x:s/a/b/ && touch y`,
			`cd $path:h && touch y`,
			`a=(x y); cd ${a:-.} && touch y`,
			`setopt shwordsplit; cd ${REPO:-.} && touch y`,
			`eval "$x$(cmd)"; touch y`,
			`alias x=cd; eval "$(cmd)"; touch y`,
		})
		// Refused before the store rule reads them.
		for _, cmd := range []string{`cd ${=x} && touch y`, `eval "$(cmd)" "$(cmd2)"; touch y`} {
			if d, err := reg.Check(cmd); err != nil || d.Verdict != VerdictBlock {
				t.Errorf("Check(%q) = %q via %q, %v; want a block", cmd, d.Verdict, d.EntryID, err)
			}
		}
	}
}

// TestAnEvalOfOneOutputSetsNoCdpath: an eval of one command's output alone,
// the way conda, pyenv, direnv and brew are set up in a fresh shell, is not
// read as setting CDPATH, so a cd on the line, before the eval or after it,
// quoted or not, is read where it leads and the build or test after it is
// not refused. A cd after it into a lab's records still is, and so is an
// eval of that output on a line that defines an alias.
func TestAnEvalOfOneOutputSetsNoCdpath(t *testing.T) {
	_, regs := labWalkRegistries(t)
	for _, reg := range regs {
		wantNotLabBlock(t, reg, []string{
			`cd proj && eval "$(conda shell.bash hook)" && conda activate x && pytest > t.log`,
			`cd "$REPO" && eval "$(pyenv init -)" && pytest > t.log`,
			`cd $(git rev-parse --show-toplevel) && eval "$(direnv export bash)" && go test ./... > t.log`,
			`eval "$(brew shellenv)"; cd build && cmake .. > c.log`,
			`eval "$(cmd)" && cd "$HOME/x" && make > b.log`,
			`eval "$(cmd)" && (cd x && make > b.log)`,
		})
		wantLabBlock(t, reg, []string{
			`eval "$(cmd)"; cd @L@/state && cp /tmp/run.json matrix/r/run.json`,
			`alias x=y; eval "$(cmd)"; cd build && cmake .. > c.log`,
		})
	}
}
