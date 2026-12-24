package loop

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/runner"
)

const (
	// maskChildEnv makes TestAStateMaskReadsTheHomeOnce the child that masks a
	// state under go test's log, with that many entries in every list.
	maskChildEnv = "ABCD_MASK_CHILD_ENTRIES"
	// maskBegins and maskEnds are read on either side of the mask, so the
	// child's test log marks which lookups are the mask's own.
	maskBegins = "ABCD_MASK_BEGINS"
	maskEnds   = "ABCD_MASK_ENDS"
)

// widenSlices gives every slice v reaches n elements, each a copy of its first.
func widenSlices(v reflect.Value, n int) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			widenSlices(v.Elem(), n)
		}
	case reflect.Slice:
		for i := range v.Len() {
			widenSlices(v.Index(i), n)
		}
		for v.Len() > 0 && v.Len() < n {
			v.Set(reflect.Append(v, v.Index(0)))
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type() != timeType && v.Type().Field(i).IsExported() {
				widenSlices(v.Field(i), n)
			}
		}
	}
}

// lookupsOfAMask runs this test binary to mask one state with entries elements
// in every list (none: a state with ids and no free text), and returns what go
// test's log records between the mask's start and end.
func lookupsOfAMask(t *testing.T, home string, entries int) []string {
	t.Helper()
	logfile := filepath.Join(t.TempDir(), "testlog.txt")
	cmd := exec.Command(os.Args[0], "-test.run=^TestAStateMaskReadsTheHomeOnce$", "-test.timeout=2m0s", "-test.testlogfile="+logfile)
	cmd.Env = append(os.Environ(), maskChildEnv+"="+strconv.Itoa(entries), "HOME="+home,
		abcdhome.StageHomeEnv+"=", abcdhome.PersonHomeEnv+"=", "ABCD_TEST_SHARDS=", "ABCD_TEST_PART=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the child: %v\n%s", err, out)
	}
	data, err := os.ReadFile(logfile)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	from, to := slices.Index(lines, "getenv "+maskBegins), slices.Index(lines, "getenv "+maskEnds)
	if from < 0 || to < from {
		t.Fatalf("the child's test log does not mark the mask (%d, %d of %d lines)", from, to, len(lines))
	}
	return lines[from+1 : to]
}

// One state mask reads the home once, however many strings of free text the
// state holds (iss-2611070737220024): a state is masked on every read and every
// save, and each lookup is a line of go test's log.
//
// The count is held as one that does not grow with the entries, since how many
// parts a temporary directory has, and so how many lookups resolving it takes,
// differs between hosts. The one exact figure, a single read of
// ABCD_PERSON_HOME, is what one redaction of the home reads on every platform.
func TestAStateMaskReadsTheHomeOnce(t *testing.T) {
	if n := os.Getenv(maskChildEnv); n != "" {
		entries, err := strconv.Atoi(n)
		if err != nil {
			t.Fatal(err)
		}
		st := State{RunID: "run-2610100000000001", Record: []Entry{{Lane: "lane-1"}}}
		if entries > 0 {
			st = State{}
			plantEveryString(t, reflect.ValueOf(&st).Elem(), "State")
			widenSlices(reflect.ValueOf(&st).Elem(), entries)
		}
		os.Getenv(maskBegins)
		st.masked()
		os.Getenv(maskEnds)
		return
	}
	home := t.TempDir()
	personReads := func(lines []string) int {
		n := 0
		for _, l := range lines {
			if l == "getenv "+abcdhome.PersonHomeEnv {
				n++
			}
		}
		return n
	}
	if none := lookupsOfAMask(t, home, 0); len(none) != 0 {
		t.Errorf("a state with no free text made %d lookups, want none:\n%s", len(none), strings.Join(none, "\n"))
	}
	one, many := lookupsOfAMask(t, home, 1), lookupsOfAMask(t, home, 6)
	if len(one) != len(many) {
		t.Errorf("the mask's lookups grow with the state: %d with one entry in each list, %d with six", len(one), len(many))
	}
	if personReads(one) != 1 || personReads(many) != 1 {
		t.Errorf("the mask read %s %d times with one entry and %d with six, want once", abcdhome.PersonHomeEnv, personReads(one), personReads(many))
	}
}

// stateOfFreeText is a state holding text in every field State.masked redacts
// the home from.
func stateOfFreeText(text string) State {
	return State{
		Record:      []Entry{{Note: text}},
		Fallbacks:   []runner.FallbackReceipt{{Detail: text}},
		Transcripts: []Transcript{{Path: text, Stored: text, ScanGap: text}},
		Pick:        &RunPick{Excluded: []Excluded{{Reason: text}}},
		Lanes: []Lane{{
			Awaits:     []Await{{Kept: text, Paused: &RunnerPause{Detail: text, Stderr: text}}},
			Validation: []ValidationRound{{Routes: []Round{{Note: text, GateOutput: text}}}},
			Refused:    &LaneRefused{Reason: text, Final: text},
		}},
	}
}

// freeTextOf is each of those fields as st holds it, by name.
func freeTextOf(st State) map[string]string {
	l := st.Lanes[0]
	return map[string]string{
		"record note": st.Record[0].Note, "fallback detail": st.Fallbacks[0].Detail,
		"transcript path": st.Transcripts[0].Path, "transcript stored": st.Transcripts[0].Stored,
		"transcript scan gap": st.Transcripts[0].ScanGap, "excluded reason": st.Pick.Excluded[0].Reason,
		"await kept": l.Awaits[0].Kept, "pause detail": l.Awaits[0].Paused.Detail, "pause stderr": l.Awaits[0].Paused.Stderr,
		"round note": l.Validation[0].Routes[0].Note, "gate output": l.Validation[0].Routes[0].GateOutput,
		"refused reason": l.Refused.Reason, "refused final": l.Refused.Final,
	}
}

func checkMasked(t *testing.T, in, want string) {
	t.Helper()
	for field, got := range freeTextOf(stateOfFreeText(in).masked()) {
		if got != want {
			t.Errorf("%s: %q masked to %q, want %q", field, in, got, want)
		}
	}
}

// Every free text of a state is redacted as RedactHome redacts it, whatever
// shape HOME has (fsutil's redacthome_*_test.go and redactroot_boundary_test.go
// hold RedactHome itself to these shapes).
func TestAStateMaskRedactsTheHomeInEveryShape(t *testing.T) {
	mkdir := func(t *testing.T, dirs ...string) string {
		t.Helper()
		base := t.TempDir()
		for _, d := range dirs {
			if err := os.MkdirAll(filepath.Join(base, d), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		return base
	}
	at := func(path string) string { return "open " + path + "/wt/a: denied" }
	const short = "open ~/wt/a: denied"
	homeIs := func(t *testing.T, home string) {
		t.Setenv("HOME", home)
		t.Setenv(abcdhome.StageHomeEnv, "")
	}
	t.Run("plain", func(t *testing.T) {
		home := mkdir(t, "alex") + "/alex"
		homeIs(t, home)
		checkMasked(t, at(home), short)
	})
	t.Run("behind a symlink", func(t *testing.T) {
		base := mkdir(t, "real/alex")
		if err := os.Symlink(filepath.Join(base, "real"), filepath.Join(base, "link")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		resolved, err := filepath.EvalSymlinks(filepath.Join(base, "real", "alex"))
		if err != nil {
			t.Fatal(err)
		}
		homeIs(t, base+"/link/alex")
		checkMasked(t, at(base+"/link/alex"), short)
		checkMasked(t, at(resolved), short)
	})
	for name, spell := range map[string]string{"doubled slash": "//alex", "dot segment": "/./alex"} {
		t.Run(name, func(t *testing.T) {
			base := mkdir(t, "alex")
			homeIs(t, base+spell)
			checkMasked(t, at(base+spell), short)
			checkMasked(t, at(base+"/alex"), short)
		})
	}
	const nfc, nfd = "caf\u00e9", "cafe\u0301"
	for name, pair := range map[string][2]string{"NFC home, NFD text": {nfc, nfd}, "NFD home, NFC text": {nfd, nfc}} {
		t.Run(name, func(t *testing.T) {
			base := mkdir(t)
			homeIs(t, filepath.Join(base, pair[0]))
			checkMasked(t, at(filepath.Join(base, pair[1])), short)
		})
	}
	t.Run("a person's home beside a walled stage's", func(t *testing.T) {
		base := mkdir(t, "stage", "person")
		stage := filepath.Join(base, "stage")
		t.Setenv("HOME", stage)
		t.Setenv(abcdhome.StageHomeEnv, stage)
		t.Setenv(abcdhome.PersonHomeEnv, base+"//person")
		checkMasked(t, at(stage), short)
		checkMasked(t, at(base+"/person"), short)
		checkMasked(t, at(base+"//person"), short)
	})
	t.Run("no HOME", func(t *testing.T) {
		homeIs(t, "")
		checkMasked(t, at("/srv/alex"), at("/srv/alex"))
	})
}

// The home one mask read serves that mask alone: a mask made after HOME moved
// redacts the home of its own time.
func TestEachStateMaskReadsItsOwnHome(t *testing.T) {
	base := t.TempDir()
	first, second := filepath.Join(base, "first"), filepath.Join(base, "second")
	t.Setenv(abcdhome.StageHomeEnv, "")
	in := "from " + first + "/a to " + second + "/b"
	for _, tc := range []struct{ home, want string }{
		{first, "from ~/a to " + second + "/b"},
		{second, "from " + first + "/a to ~/b"},
		{first, "from ~/a to " + second + "/b"},
	} {
		t.Setenv("HOME", tc.home)
		checkMasked(t, in, tc.want)
	}
}
