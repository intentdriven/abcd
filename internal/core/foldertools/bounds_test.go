package foldertools

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// The bound on listed files counts files alone, as the bound of the folder that
// was laid does, and a folder past it says so.
func TestTheListingBoundCountsFiles(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a/b/c/one", "d/two", "three"} {
		write(t, filepath.Join(dir, n), "line\n")
	}
	if f := open(t, dir, Limits{Files: 3}); f.Partial() || len(f.Files()) != 3 {
		t.Errorf("3 files in folders: partial %v, %q", f.Partial(), f.Files())
	}
	if f := open(t, dir, Limits{Files: 2}); !f.Partial() {
		t.Errorf("3 files over a bound of 2: not partial, %q", f.Files())
	}
}

// The files the tools cannot open are counted.
func TestTheFilesTheToolsCannotOpenAreCounted(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.txt"), "line\n")
	write(t, filepath.Join(dir, "bin.dat"), "a\x00b\n")
	write(t, filepath.Join(dir, "latin.txt"), "caf\xe9\n")
	write(t, filepath.Join(dir, "huge.txt"), strings.Repeat("x", 500))
	f := open(t, dir, Limits{File: 100})
	n, err := f.Unopenable(context.Background())
	if err != nil || n != 3 {
		t.Fatalf("%d, %v", n, err)
	}
}

// A listing cut at its bound is counted as a cut answer, which a return states.
func TestAListingCutAtItsBoundIsCounted(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		write(t, filepath.Join(dir, name), "x\n")
	}
	f := open(t, dir, Limits{Entries: 2})
	raw := f.Answer(context.Background(), ToolList, nil)
	var a answer
	if err := json.Unmarshal(raw, &a); err != nil || !a.Cut || f.CutAnswers() != 1 {
		t.Fatalf("%v, cut answers %d: %s", err, f.CutAnswers(), raw)
	}
}

// A result that a caller's measure turns down is cut until it fits, and refused
// where no cut does; a file no text of which was handed over is not named as
// read.
func TestAnAnswerIsCutUntilItFitsOrIsRefused(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "long.txt"), strings.Repeat("a line of text\n", 4000))
	f := open(t, dir, Limits{})
	raw, fit := f.AnswerWithin(context.Background(), ToolRead, json.RawMessage(`{"path":"long.txt"}`),
		func(out json.RawMessage) bool { return len(out) < 2000 })
	var a answer
	if err := json.Unmarshal(raw, &a); err != nil {
		t.Fatal(err)
	}
	if !fit || !a.Cut || a.Content == "" || len(raw) >= 2000 || f.CutAnswers() != 1 || f.Bytes() != len(raw) {
		t.Fatalf("fit %v, cut answers %d: %.200s", fit, f.CutAnswers(), raw)
	}
	f = open(t, dir, Limits{})
	raw, fit = f.AnswerWithin(context.Background(), ToolRead, json.RawMessage(`{"path":"long.txt"}`),
		func(json.RawMessage) bool { return false })
	// A refused answer is one cut at a bound, as a shortened one is, and so is
	// an answer the spent total refuses.
	if f.CutAnswers() != 1 {
		t.Errorf("a refused answer counted %d", f.CutAnswers())
	}
	spent := open(t, dir, Limits{Total: 10})
	spent.Answer(context.Background(), ToolRead, json.RawMessage(`{"path":"long.txt"}`))
	spent.Answer(context.Background(), ToolRead, json.RawMessage(`{"path":"long.txt"}`))
	if spent.CutAnswers() != 2 {
		t.Errorf("two answers over the total counted %d", spent.CutAnswers())
	}
	if fit || raw != nil || len(f.FilesRead()) != 0 || f.Bytes() != 0 {
		t.Fatalf("fit %v, read %q: %.200s", fit, f.FilesRead(), raw)
	}
}

// endsAfter is a context that is stopped from its n+1-th look on, so a stop
// falls in the middle of a call with no clock.
type endsAfter struct {
	context.Context
	n *int
}

func (e endsAfter) Err() error {
	if *e.n--; *e.n < 0 {
		return context.Canceled
	}
	return nil
}

// A search ends soon after a stop, inside one long line and over many short
// ones: nothing it matched by then is handed over.
func TestASearchEndsAtAStopWhateverTheLine(t *testing.T) {
	dir := t.TempDir()
	// One line, a pattern of many states, and a match only at its end.
	write(t, filepath.Join(dir, "long.txt"), strings.Repeat("x", 64<<10)+"y\n")
	write(t, filepath.Join(dir, "many.txt"), strings.Repeat("y\n", 100))
	for _, path := range []string{"long.txt", "many.txt"} {
		f := open(t, dir, Limits{})
		looks := 2
		raw := f.Answer(endsAfter{context.Background(), &looks}, ToolSearch,
			json.RawMessage(`{"pattern":"x{0,100}y","path":"`+path+`"}`))
		var a answer
		if err := json.Unmarshal(raw, &a); err != nil || !strings.Contains(a.Error, "stopped") || len(a.Matches) != 0 {
			t.Errorf("%s: %v %.200s", path, err, raw)
		}
		if len(f.FilesRead()) != 0 {
			t.Errorf("%s: read %q", path, f.FilesRead())
		}
	}
	// With no stop the long line is matched all the same.
	f := open(t, dir, Limits{})
	if a, raw := ask(t, f, ToolSearch, `{"pattern":"x{0,100}y$","path":"long.txt"}`); len(a.Matches) != 1 || !strings.HasSuffix(a.Matches[0].Text, "xy") {
		t.Errorf("the long line: %.200s", raw)
	}
}
