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
	if fit || raw != nil || len(f.FilesRead()) != 0 || f.Bytes() != 0 {
		t.Fatalf("fit %v, read %q: %.200s", fit, f.FilesRead(), raw)
	}
}
