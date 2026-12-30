package probe

// No test here starts a shell: a line that must be refused is handed to Judge,
// and a Run meets a wall that records what it was asked and confines nothing
// it would start.

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/core/writewall"
)

func allows(string) (guard.Decision, error) { return guard.Decision{Verdict: guard.VerdictAllow}, nil }

func TestLinesKeepsEachLineThatRunsWithItsNumber(t *testing.T) {
	got, err := Lines([]byte("# a comment\n\necho a\r\n   \n  touch b  \n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != (Line{N: 3, Text: "echo a"}) || got[1] != (Line{N: 5, Text: "  touch b  "}) {
		t.Errorf("Lines = %#v", got)
	}
}

func TestLinesRefusesWhatItCannotTakeWhole(t *testing.T) {
	for name, input := range map[string]string{
		"nothing":          "",
		"only comments":    "# a\n\n",
		"a NUL":            "echo a\x00b\n",
		"a control":        "echo \x1b[2J\n",
		"not UTF-8":        "echo \xff\n",
		"a line too long":  "echo " + strings.Repeat("a", MaxLineBytes) + "\n",
		"too many lines":   strings.Repeat("echo a\n", MaxLines+1),
		"too much in all":  "#" + strings.Repeat("a", MaxInputBytes) + "\necho a\n",
		"a bare carriage":  "echo a\recho b\n",
		"a delete control": "echo \x7f\n",
	} {
		if got, err := Lines([]byte(input)); err == nil {
			t.Errorf("%s: Lines = %d lines, want an error", name, len(got))
		}
	}
}

// Judge reads lines; nothing here is run.
func TestJudgeRefusesADeleteWhateverTheGuardSays(t *testing.T) {
	refused := Judge([]Line{{N: 1, Text: "echo a"}, {N: 4, Text: "rm a"}, {N: 9, Text: `find . -delete`}}, allows)
	if len(refused) != 2 || refused[0].Line != 4 || refused[1].Line != 9 {
		t.Fatalf("Judge = %#v, want lines 4 and 9 refused", refused)
	}
	for _, r := range refused {
		if !strings.Contains(r.Why, "delete") {
			t.Errorf("line %d's reason says nothing of a delete: %q", r.Line, r.Why)
		}
	}
}

func TestJudgeRefusesWhatTheGuardBlocksOrCannotRead(t *testing.T) {
	bundled := guard.Defaults().Check
	refused := Judge([]Line{
		{N: 1, Text: "git push --force origin main"},
		{N: 2, Text: `echo "open`},
		{N: 3, Text: "echo fine"},
	}, bundled)
	if len(refused) != 2 || refused[0].Line != 1 || refused[1].Line != 2 {
		t.Fatalf("Judge = %#v, want lines 1 and 2 refused", refused)
	}
	if !strings.Contains(refused[0].Why, "git-push-force") {
		t.Errorf("the reason does not name the guard's entry: %q", refused[0].Why)
	}
}

// countingWall confines nothing and fails every try, so nothing a test hands it
// can run.
type countingWall struct{ asked int }

func (w *countingWall) Wrap(context.Context, writewall.Protection, []string) ([]string, error) {
	return nil, errors.New("not used")
}

func (w *countingWall) Confine(context.Context, writewall.Confinement, []string) ([]string, error) {
	w.asked++
	return []string{"/usr/bin/false"}, nil
}

// plainWall is a wall that confines nothing at all.
type plainWall struct{}

func (plainWall) Wrap(context.Context, writewall.Protection, []string) ([]string, error) {
	return nil, errors.New("not used")
}

func TestRunStartsNothingWhereALineIsRefused(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	wall := &countingWall{}
	refuseSecond := func(line string) (guard.Decision, error) {
		if line == "echo no" {
			return guard.Decision{Verdict: guard.VerdictBlock, EntryID: "stand-in", Message: "refused here"}, nil
		}
		return allows(line)
	}
	got, err := Run(context.Background(), Options{Check: refuseSecond, Wall: wall}, []Line{{N: 1, Text: "echo yes"}, {N: 2, Text: "echo no"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Refused) != 1 || got.Refused[0].Line != 2 || len(got.Lines) != 0 || wall.asked != 0 {
		t.Errorf("Run = %+v after %d asks of the wall, want line 2 refused and nothing started", got, wall.asked)
	}
}

func TestRunStartsNothingWithoutAProvenSandbox(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	lines := []Line{{N: 1, Text: "echo a"}}
	for name, wall := range map[string]writewall.Wall{
		"no wall":                 nil,
		"a wall that confines no": plainWall{},
		"a wall that fails":       &countingWall{},
	} {
		got, err := Run(context.Background(), Options{Check: allows, Wall: wall, Homes: []string{t.TempDir()}}, lines)
		if !errors.Is(err, ErrUnproven) || len(got.Lines) != 0 {
			t.Errorf("%s: Run = %+v, %v, want ErrUnproven and nothing run", name, got, err)
		}
	}
	left, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range left {
		if strings.HasPrefix(e.Name(), "abcd-probe-") {
			t.Errorf("a run that started nothing left %s", e.Name())
		}
	}
}

// stoppingWall is a wall under which the run is stopped while its sandbox is
// being tried.
type stoppingWall struct {
	countingWall
	stop context.CancelFunc
}

func (w *stoppingWall) Confine(ctx context.Context, c writewall.Confinement, argv []string) ([]string, error) {
	w.stop()
	return w.countingWall.Confine(ctx, c, argv)
}

func TestRunStoppedDuringTheProofIsStoppedNotUnproven(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	got, err := Run(ctx, Options{Check: allows, Wall: &stoppingWall{stop: cancel}, Homes: []string{t.TempDir()}},
		[]Line{{N: 1, Text: "echo a"}, {N: 2, Text: "echo b"}})
	if err != nil || got.Folder != "" || len(got.Lines) != 2 || !got.Lines[0].NotRun || !got.Lines[1].NotRun {
		t.Errorf("Run = %+v, %v, want both lines not run and no error", got, err)
	}
	left, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range left {
		if strings.HasPrefix(e.Name(), "abcd-probe-") {
			t.Errorf("a run stopped before its first line left %s", e.Name())
		}
	}
}

func TestRunNeedsAJudge(t *testing.T) {
	if _, err := Run(context.Background(), Options{Wall: &countingWall{}}, []Line{{N: 1, Text: "echo a"}}); err == nil {
		t.Fatal("Run with no check of the guard's ran")
	}
}

func TestRunRefusesAShellItDoesNotKnow(t *testing.T) {
	_, err := Run(context.Background(), Options{Check: allows, Shell: "/tmp/sh", Wall: &countingWall{}}, []Line{{N: 1, Text: "echo a"}})
	if err == nil || !strings.Contains(err.Error(), "bash") {
		t.Fatalf("err = %v, want one naming the shells", err)
	}
}

func TestEnvironmentIsTheFoldersOwnAndNothingInherited(t *testing.T) {
	t.Setenv("ABCD_PROBE_TEST_SECRET", "x")
	env := environment("/f", "/bin/bash")
	joined := strings.Join(env, "\n")
	for _, want := range []string{"HOME=/f/home", "TMPDIR=/f/tmp", "PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LC_ALL=C", "SHELL=/bin/bash"} {
		if !strings.Contains(joined, want) {
			t.Errorf("the environment lacks %s:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "SECRET") || len(env) > 6 {
		t.Errorf("the environment carries more than its own:\n%s", joined)
	}
}

func TestCappedKeepsTheStartAndSaysItCut(t *testing.T) {
	c := &capped{limit: 4}
	for _, part := range []string{"ab", "cdef", "g"} {
		if n, err := c.Write([]byte(part)); n != len(part) || err != nil {
			t.Fatalf("Write = %d, %v", n, err)
		}
	}
	if c.String() != "abcd" || !c.cut {
		t.Errorf("kept %q, cut %v", c.String(), c.cut)
	}
}
