package landreview

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/codextest"
)

// unshown_test.go is the text of a touched file of which the diff shows no line
// as the head has it: it goes into the request itself, whoever reads it
// (itd-2612090324132384).

// unshownHeading opens the section that holds those texts.
const unshownHeading = "FILES THE DIFF SHOWS NO LINE OF"

// unshownCase is one change whose diff shows nothing of a file's head text.
type unshownCase struct {
	before map[string]string
	change func(t *testing.T, root string)
	// marker is a string only that file's head text holds.
	marker string
}

// diffBinary is a text the diff treats as binary.
const diffBinary = "a\x00b\n"

func unshownCases() map[string]unshownCase {
	toText := func(path, text string) unshownCase {
		return unshownCase{before: map[string]string{path: diffBinary}, marker: "MARK-" + path[len(path)-3:],
			change: func(t *testing.T, root string) { writeFiles(t, root, map[string]string{path: text}) }}
	}
	long := toText("notes/long.dat", strings.Repeat("x", 100<<10)+" MARK-dat\n")
	return map[string]unshownCase{
		"a name with a backslash, binary moved and made text": {
			before: map[string]string{"seed.dat": diffBinary + strings.Repeat("a line of it\n", 20)}, marker: "MARK-back",
			change: func(t *testing.T, root string) {
				removeFile(t, root, "seed.dat")
				writeFiles(t, root, map[string]string{`tools\setup.sh`: strings.Repeat("a line of it\n", 20) + "MARK-back\n"})
			}},
		"a name with a control character":    toText("odd\x01name.dat", "MARK-dat\n"),
		"one line longer than an answer":     long,
		"a path that holds the project's id": toText("services/my-proj/run.bin", "MARK-bin\n"),
		"a move alone": {before: map[string]string{"plain.sh": "#!/bin/sh\necho MARK-move\n"}, marker: "MARK-move",
			change: func(t *testing.T, root string) { moveFile(t, root, "plain.sh", "moved/plain.sh") }},
		"a mode alone": {before: map[string]string{"run.sh": "#!/bin/sh\necho MARK-mode\n"}, marker: "MARK-mode",
			change: func(t *testing.T, root string) {
				if err := os.Chmod(filepath.Join(root, "run.sh"), 0o700); err != nil {
					t.Fatal(err)
				}
			}},
	}
}

// heldText reports what a request lacks of the file: the section, and the
// marker in it.
func heldText(t *testing.T, route, request, marker string) {
	t.Helper()
	_, section, ok := strings.Cut(request, " "+unshownHeading+" ===\n")
	if !ok || !strings.Contains(section, marker) {
		t.Errorf("%s: the request does not hold %q under %s", route, marker, unshownHeading)
	}
}

// Every reader is given the text in the request: the folder's task files,
// Codex's request and a Vertex block's first request, whether or not that one
// offers a tool.
func TestTextTheDiffShowsNoLineOfGoesInTheRequest(t *testing.T) {
	for name, c := range unshownCases() {
		t.Run(name, func(t *testing.T) {
			change := func(root string) { c.change(t, root) }
			s := folderSetup(t, c.before, func(root string) {
				change(root)
				writeFiles(t, root, map[string]string{"b.txt": "the change's line\n"})
			})
			dir, _ := s.folder(t)
			heldText(t, "folder", mustRead(t, filepath.Join(dir, "task-code.md")), c.marker)
			if _, err := s.run(Options{Project: true}); err != nil {
				t.Fatalf("codex: %v", err)
			}
			heldText(t, "codex", codextest.Recorded(s.record, "stdin"), c.marker)
			p := newProviderSetupOn(t, c.before, change)
			// The model is offered no tool, so the request is all it has.
			lower(t, &wrapAfter, time.Duration(0))
			p.turns(p.passes("SHIP"))
			if _, err := Run(context.Background(), p.options(t, RoleCode)); err != nil {
				t.Fatalf("vertex: %v", err)
			}
			if len(p.sent(t, 0).toolNames()) != 0 {
				t.Fatal("the model was offered a tool")
			}
			heldText(t, "vertex", p.sent(t, 0).material(t), c.marker)
		})
	}
}

// An empty file has no text, and is only named.
func TestAnEmptyFileTheDiffShowsNothingOfIsNamed(t *testing.T) {
	p := newProviderSetupOn(t, map[string]string{"empty.txt": ""}, func(root string) {
		moveFile(t, root, "empty.txt", "moved/empty.txt")
	})
	p.turns(p.passes("SHIP"))
	if _, err := Run(context.Background(), p.options(t, RoleCode)); err != nil {
		t.Fatal(err)
	}
	holds(t, p.sent(t, 0).material(t), unshownHeading, "EMPTY FILE moved/empty.txt ===\n")
}

// A value the scanner finds in such a text is masked as everywhere else.
func TestTextTheDiffShowsNoLineOfIsScreened(t *testing.T) {
	key := masking()
	p := newProviderSetupOn(t, map[string]string{"conf.dat": "MARK " + key + "\n"}, func(root string) {
		moveFile(t, root, "conf.dat", "conf/moved.dat")
	})
	p.turns(p.passes("SHIP"))
	res, err := Run(context.Background(), p.options(t, RoleCode))
	if err != nil {
		t.Fatal(err)
	}
	material := p.sent(t, 0).material(t)
	heldText(t, "vertex", material, "MARK ")
	if strings.Contains(material, key) || res.Redacted == 0 {
		t.Errorf("the value was sent, %d span(s) masked", res.Redacted)
	}
	holds(t, mustRead(t, res.Path), "Masked before sending, by place:", `"conf/moved.dat"`)
}

// A hunk that only takes lines out shows no line of the file as it now reads.
func TestAHunkThatOnlyTakesLinesOutShowsNoLineOfTheHead(t *testing.T) {
	const section = "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -2 +1,0 @@\n-gone\n"
	c := &change{diff: section}
	if err := c.readHunks(section); err != nil {
		t.Fatal(err)
	}
	if c.headShown() {
		t.Error("the diff is said to show a line of the file")
	}
}

// A repository's own settings do not narrow the diff a reviewer is given.
func TestTheRepositorysContextSettingDoesNotNarrowTheDiff(t *testing.T) {
	p := newProviderSetupOn(t, map[string]string{"notes.txt": "kept-before\ngone\nkept-after\n"}, func(root string) {
		writeFiles(t, root, map[string]string{"notes.txt": "kept-before\nkept-after\n"})
	})
	gitAt(t, p.root, "config", "diff.context", "0")
	gitAt(t, p.root, "config", "diff.interHunkContext", "0")
	p.turns(p.passes("SHIP"))
	if _, err := Run(context.Background(), p.options(t, RoleCode)); err != nil {
		t.Fatal(err)
	}
	holds(t, p.sent(t, 0).material(t), " kept-before\n-gone\n kept-after\n")
}

// The text counts towards the size limit of the material.
func TestTextTheDiffShowsNoLineOfCountsToTheLimit(t *testing.T) {
	c := unshownCases()["one line longer than an answer"]
	p := newProviderSetupOn(t, c.before, func(root string) { c.change(t, root) })
	lower(t, &materialLimit, 60<<10)
	p.turns(p.passes("SHIP"))
	_, err := Run(context.Background(), p.options(t, RoleCode))
	if err == nil {
		t.Fatal("the run went on")
	}
	holds(t, err.Error(), "over the cap", "nothing was sent")
	if n := len(p.s.requests()); n != 0 {
		t.Errorf("%d requests were sent", n)
	}
}
