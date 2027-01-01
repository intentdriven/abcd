package runner

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/codextest"
)

// codex_overlay_test.go is what a Review given a project with files laid over
// the commit holds the folder to (itd-2612090324132384).

// laidFolder is every file below dir, each a plain file, by its path.
func laidFolder(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	if err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
			t.Errorf("%s has mode %v, want a plain file of 0600", p, info.Mode())
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		out[filepath.ToSlash(rel)] = string(data)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

// overlayReview is projectReview over a commit of several files, which keeps
// aside what stood in codex's working folder.
func (r codexRig) overlayReview(t *testing.T, over ProjectOverlay) (CodexReview, string) {
	t.Helper()
	signedInProfile(t, r.home)
	projectGit(t, r.req.Dir, "init", "-q")
	for path, body := range map[string]string{"one": "one\n", "gone": "gone\n", "was/a-file": "inside\n",
		"changed": "as the commit has it\n"} {
		at := filepath.Join(r.req.Dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
			t.Fatal(err)
		}
		put(t, at, body)
	}
	projectGit(t, r.req.Dir, "add", "-A")
	projectGit(t, r.req.Dir, "commit", "-q", "-m", "one")
	seen := filepath.Join(t.TempDir(), "seen")
	codextest.Answered(t, r.record, "read")
	codextest.Put(t, r.record, codextest.During, "/bin/cp -Rp . '"+seen+"'\n")
	return CodexReview{Role: r.req.Role, Dir: r.req.Dir, Prompt: "p", Timeout: time.Minute,
		Project: projectGit(t, r.req.Dir, "rev-parse", "HEAD"), Over: over,
		Compose: func(digest string) string { return "the folder is " + digest },
		Admit:   func([]string) (string, error) { return "listed", nil },
		Still:   func(string) error { return nil },
		Judge:   func(CodexReply) (bool, error) { return false, nil }}, seen
}

func TestACodexProjectHoldsTheOverlayOverTheCommit(t *testing.T) {
	over := ProjectOverlay{Gone: []string{"gone", "was/a-file"}, Files: []ProjectFile{
		{Path: "changed", Content: "as the caller cleared it\n"},
		{Path: "new/deep.txt", Content: "added\n"},
		// A folder of the commit is a file of the overlay.
		{Path: "was", Content: "now a file\n"},
	}}
	rig := newCodexRig(t, codexMachine)
	rv, seen := rig.overlayReview(t, over)
	reply, err := rig.codex.Review(context.Background(), rv)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"one": "one\n", "changed": "as the caller cleared it\n", "new/deep.txt": "added\n",
		"was": "now a file\n"}
	got := laidFolder(t, filepath.Join(seen, CodexProjectFolder))
	if len(got) != len(want) {
		t.Errorf("the folder holds %q, want %q", got, want)
	}
	for path, body := range want {
		if got[path] != body {
			t.Errorf("%s = %q, want %q", path, got[path], body)
		}
	}
	if len(reply.Folder) != 64 {
		t.Fatalf("the reply names the folder %q", reply.Folder)
	}
	if stdin := codextest.Recorded(rig.record, "stdin"); stdin != "the folder is "+reply.Folder {
		t.Errorf("codex was asked %q", stdin)
	}
}

func TestACodexOverlayPathStaysInTheFolder(t *testing.T) {
	for name, path := range map[string]string{"a parent": "../out", "a git folder": "x/.GIT/config",
		"a root": "/tmp/out", "two paths, one file": "one/two"} {
		t.Run(name, func(t *testing.T) {
			rig := newCodexRig(t, codexMachine)
			rv, _ := rig.overlayReview(t, ProjectOverlay{Files: []ProjectFile{{Path: path, Content: "x\n"}}})
			reply, err := rig.codex.Review(context.Background(), rv)
			if err == nil || !strings.Contains(err.Error(), "so the project is not given") {
				t.Errorf("refused with %v", err)
			}
			rig.noReviewAndNoFolder(t, reply)
		})
	}
}

// The overlay's files count towards the folder's bounds.
func TestACodexOverlayCountsTowardsTheBounds(t *testing.T) {
	for name, c := range map[string]struct {
		files int
		bytes int64
		want  string
	}{
		"files": {4, 1 << 20, "more than 4 files"},
		"bytes": {100, 40, "more than 40 bytes"},
	} {
		t.Run(name, func(t *testing.T) {
			rig := newCodexRig(t, codexMachine)
			rv, _ := rig.overlayReview(t, ProjectOverlay{Files: []ProjectFile{{Path: "added", Content: strings.Repeat("x", 30)}}})
			rig.codex.BoundProjectForTest(c.files, c.bytes)
			reply, err := rig.codex.Review(context.Background(), rv)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("refused with %v, want %q", err, c.want)
			}
			rig.noReviewAndNoFolder(t, reply)
		})
	}
}
