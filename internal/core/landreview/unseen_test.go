package landreview

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// unseen_test.go is what a folder's reader has of a touched file the folder
// cannot hold because masking would change its path (itd-2612090324132384): the
// diff has to show the file as the head has it, or the run ends.

// masking is a file name the scanner masks.
func masking() string { return "sk-or-v1-" + testsecret.SyntheticHex(2701010200, 64) }

// moveFile renames a file of root, making the new path's folders.
func moveFile(t *testing.T, root, from, to string) {
	t.Helper()
	to = filepath.Join(root, filepath.FromSlash(to))
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(root, filepath.FromSlash(from)), to); err != nil {
		t.Fatal(err)
	}
}

// removeFile removes one file, or one empty folder, of root.
func removeFile(t *testing.T, root, path string) {
	t.Helper()
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(path))); err != nil {
		t.Fatal(err)
	}
}

// submoduleAt records a submodule at path of root, not checked out: an empty
// folder and its entry in the index.
func submoduleAt(t *testing.T, root, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(path)), 0o700); err != nil {
		t.Fatal(err)
	}
	gitAt(t, root, "update-index", "--add", "--cacheinfo", "160000,"+gitAt(t, root, "rev-parse", "HEAD")+","+path)
}

// leftOutCase is one change to a file whose path masking would change.
type leftOutCase struct {
	// before is what the base holds, base what more is done to it, and change
	// what the branch makes of it.
	before map[string]string
	base   func(t *testing.T, root string)
	change func(t *testing.T, root string)
}

func (c leftOutCase) setup(t *testing.T) *codexSetup {
	t.Helper()
	var base func(string)
	if c.base != nil {
		base = func(root string) { c.base(t, root) }
	}
	return folderSetupOn(t, c.before, base, func(root string) {
		c.change(t, root)
		writeFiles(t, root, map[string]string{"b.txt": "the change's line\n"})
	})
}

// Neither the folder command nor Codex's project route goes on where the text a
// touched file has at the head would be in neither the diff nor the folder.
func TestNoRunWhereATouchedFileIsInNeitherPlace(t *testing.T) {
	name := masking()
	path, plain := "notes/"+name+".dat", "plain/file.dat"
	lines := text(numberedLines(40))
	held := map[string]string{path: "a\x00b\n"}
	for title, c := range map[string]leftOutCase{
		"text where a binary file stood": {before: held, change: func(t *testing.T, root string) {
			writeFiles(t, root, map[string]string{path: "the new text\n"})
		}},
		"a binary file moved and made text": {before: map[string]string{plain: lines + "\x00\n"},
			change: func(t *testing.T, root string) {
				removeFile(t, root, plain)
				writeFiles(t, root, map[string]string{path: lines})
			}},
		"a move alone": {before: map[string]string{plain: lines}, change: func(t *testing.T, root string) {
			moveFile(t, root, plain, path)
		}},
		"a mode alone": {before: map[string]string{path: "#!/bin/sh\ntrue\n"}, change: func(t *testing.T, root string) {
			if err := os.Chmod(filepath.Join(root, filepath.FromSlash(path)), 0o700); err != nil {
				t.Fatal(err)
			}
		}},
		"a file where a submodule stood, its diff turned off": {
			before: map[string]string{".gitattributes": "*.dat -diff\n"},
			base:   func(t *testing.T, root string) { submoduleAt(t, root, path) },
			change: func(t *testing.T, root string) {
				removeFile(t, root, path)
				writeFiles(t, root, map[string]string{path: "the new text\n"})
			}},
	} {
		t.Run(title, func(t *testing.T) {
			s := c.setup(t)
			dir, _, ferr := s.folderAt(t)
			_, cerr := s.run(Options{Project: true})
			for route, err := range map[string]error{"folder": ferr, "codex": cerr} {
				if err == nil {
					t.Errorf("%s: the run went on", route)
					continue
				}
				r := codexRefused(t, err)
				if r.Code != 1 || !r.InChange {
					t.Errorf("%s: refusal = %d in change=%v %q", route, r.Code, r.InChange, r.Msg)
				}
				holds(t, r.Msg, `"notes/`, "nothing was sent or written")
				if strings.Contains(r.Msg, name) {
					t.Errorf("%s: the refusal shows what masking takes out of the name", route)
				}
			}
			if _, err := os.Lstat(dir); !os.IsNotExist(err) {
				t.Errorf("the folder was made: %v", err)
			}
			if n := s.launches(); n != 0 {
				t.Errorf("codex was started %d times", n)
			}
		})
	}
}

// A file over the size that is read ends the run whatever its path.
func TestNoRunWhereAFileUnderAMaskedNameIsOverTheLimit(t *testing.T) {
	path := "notes/" + masking() + ".dat"
	// Large already in the base, so the diff of the change is a small one.
	large := strings.Repeat("a line of it\n", textLimit/13+1)
	s := leftOutCase{before: map[string]string{path: large}, change: func(t *testing.T, root string) {
		writeFiles(t, root, map[string]string{path: large + "one more\n"})
	}}.setup(t)
	dir, _, ferr := s.folderAt(t)
	_, cerr := s.run(Options{Project: true})
	for route, err := range map[string]error{"folder": ferr, "codex": cerr} {
		if err == nil {
			t.Errorf("%s: the run went on", route)
			continue
		}
		holds(t, codexRefused(t, err).Msg, "too large to check", "nothing was sent")
	}
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Errorf("the folder was made: %v", err)
	}
}

// A file the diff does show is left out of the folder and named, and the run
// goes on.
func TestAFileTheDiffShowsIsLeftOutAndNamed(t *testing.T) {
	path := "notes/" + masking() + ".dat"
	lines := numberedLines(40)
	for title, c := range map[string]leftOutCase{
		"added": {change: func(t *testing.T, root string) {
			writeFiles(t, root, map[string]string{path: "the new text\n"})
		}},
		"added empty": {change: func(t *testing.T, root string) {
			writeFiles(t, root, map[string]string{path: ""})
		}},
		"moved and edited": {before: map[string]string{"plain.dat": text(lines)}, change: func(t *testing.T, root string) {
			removeFile(t, root, "plain.dat")
			writeFiles(t, root, map[string]string{path: text(withLine(lines, 20, "the new text"))})
		}},
		"edited, its diff turned off for a text file": {
			before: map[string]string{".gitattributes": "*.dat -diff\n", path: "the old text\n"},
			change: func(t *testing.T, root string) {
				writeFiles(t, root, map[string]string{path: "the new text\n"})
			}},
		"a file where a submodule stood": {
			base: func(t *testing.T, root string) { submoduleAt(t, root, path) },
			change: func(t *testing.T, root string) {
				removeFile(t, root, path)
				writeFiles(t, root, map[string]string{path: "the new text\n"})
			}},
	} {
		t.Run(title, func(t *testing.T) {
			s := c.setup(t)
			dir, res := s.folder(t)
			if len(res.LeftOut) != 1 || !strings.HasPrefix(res.LeftOut[0], "notes/") {
				t.Fatalf("left out %q", res.LeftOut)
			}
			for laidPath := range laid(t, filepath.Join(dir, "project")) {
				if strings.HasPrefix(laidPath, "notes/") {
					t.Errorf("the folder holds %s", laidPath)
				}
			}
			task := mustRead(t, filepath.Join(dir, "task-code.md"))
			holds(t, task, "LEFT OUT OF THE PROJECT FOLDER", res.LeftOut[0])
			if title != "added empty" {
				holds(t, task, "the new text")
			}
			if _, err := s.run(Options{Project: true}); err != nil {
				t.Errorf("codex: %v", err)
			}
		})
	}
}

// A Codex return says nowhere that no file was withheld or sent in part where
// one was left out of the folder.
func TestACodexReturnDeniesNoLeftOutFile(t *testing.T) {
	s := leftOutCase{change: func(t *testing.T, root string) {
		writeFiles(t, root, map[string]string{"notes/" + masking() + ".dat": "the new text\n"})
	}}.setup(t)
	res, err := s.run(Options{Project: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.LeftOut) != 1 {
		t.Fatalf("left out %q", res.LeftOut)
	}
	header := s.header(t, res.Path)
	var notSent, inPart, leftOut, given string
	for _, line := range header {
		switch {
		case strings.HasPrefix(line, "Files not sent as text:"):
			notSent = line
		case strings.HasPrefix(line, "Files sent to the reviewer in part:"):
			inPart = line
		case strings.HasPrefix(line, "Left out of the folder:"):
			leftOut = line
		case strings.HasPrefix(line, "Codex was sent the change"):
			given = line
		}
	}
	holds(t, leftOut, res.LeftOut[0])
	if notSent == "" || strings.Contains(notSent, "none") {
		t.Errorf("the line on files not sent reads %q", notSent)
	}
	if inPart+"\n" != landing.InPartLine(res.LeftOut) || !strings.Contains(inPart, strconv.Quote(res.LeftOut[0])) {
		t.Errorf("the line on files in part reads %q", inPart)
	}
	holds(t, given, "save any named as left out")
}

// A stop while git is asked whether origin holds the base ends that question,
// on both routes, and is told as a stop.
func TestTheFolderAndCodexStopWhileTheBaseIsAsked(t *testing.T) {
	for _, route := range []string{"folder", "codex"} {
		t.Run(route, func(t *testing.T) {
			s := newCodexSetup(t, nil)
			git, err := exec.LookPath("git")
			if err != nil {
				t.Fatal(err)
			}
			bin := t.TempDir()
			reached, outlived := filepath.Join(bin, "reached"), filepath.Join(bin, "outlived")
			if err := syscall.Mkfifo(reached, 0o600); err != nil {
				t.Fatal(err)
			}
			// A git that is not ended goes on after three seconds and leaves
			// a mark.
			script := "#!/bin/sh\nfor a in \"$@\"; do if [ \"$a\" = --contains ]; then echo > '" + reached +
				"'; /bin/sleep 3; echo > '" + outlived + "'; fi; done\nexec '" + git + "' \"$@\"\n"
			if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan struct{})
			go func() {
				defer close(done)
				if said, err := os.ReadFile(reached); err == nil && len(said) > 0 {
					cancel()
				}
			}()
			t.Cleanup(func() {
				// Where git was never asked, the reader still waits for a writer.
				if f, err := os.OpenFile(reached, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
					_ = f.Close()
				}
				<-done
			})
			o := s.options(Options{Project: true})
			if route == "folder" {
				o = Options{Cwd: s.root, Provider: "folder", Out: filepath.Join(t.TempDir(), "review"),
					FirstByteWait: DefaultFirstByteWait}
			}
			_, err = Run(ctx, o)
			r := codexRefused(t, err)
			holds(t, r.Msg, "stopped while git was asked", "the change's base", "nothing was sent")
			if strings.Contains(r.Msg, "no branch of origin holds") {
				t.Errorf("a stop is told as a base origin does not hold: %q", r.Msg)
			}
			if _, err := os.Lstat(outlived); !os.IsNotExist(err) {
				t.Errorf("git went on past the stop: %v", err)
			}
			if n := s.launches(); n != 0 {
				t.Errorf("codex was started %d times", n)
			}
		})
	}
}

// A deadline that has passed is told as that, never as a base that origin does
// not hold.
func TestATimeoutIsNotToldAsABaseOriginDoesNotHold(t *testing.T) {
	s := newCodexSetup(t, nil)
	ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer cancel()
	r := codexRefused(t, publishedBase(ctx, s.root, s.base, "the project folder takes"))
	holds(t, r.Msg, "before git said", "the change's base", "nothing was sent")
	if strings.Contains(r.Msg, "no branch of origin holds") {
		t.Errorf("a timeout is told as a base origin does not hold: %q", r.Msg)
	}
}

// With nothing left out, the two lines say so as before.
func TestACodexReturnWithNothingLeftOutSaysNone(t *testing.T) {
	s := newCodexSetup(t, nil)
	codextest.Answered(t, s.record, s.ship())
	res, err := s.run(Options{Project: true})
	if err != nil {
		t.Fatal(err)
	}
	header := strings.Join(s.header(t, res.Path), "\n") + "\n"
	holds(t, header, "Files not sent as text: none (", landing.InPartLine(nil))
}
