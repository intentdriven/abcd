package writewall

// A listed folder the wall leaves off, and what the proof and its record say of
// it. Every home is a stand-in under the test's own temporary folder, and the
// refusals are the test's own answer to each try: no sandbox is started.

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// refuseEveryTry answers each of the proof's tries as a wall would.
func refuseEveryTry(t *testing.T) {
	t.Helper()
	prev := open
	open = func(path string, _ int, _ os.FileMode) (*os.File, error) {
		return nil, &fs.PathError{Op: "open", Path: path, Err: syscall.EPERM}
	}
	t.Cleanup(func() { open = prev })
}

// TestTheProofDoesNotFollowAListedLinkToTheHome: the wall leaves such a folder
// off, so the proof must not make its file through the link, in the home.
func TestTheProofDoesNotFollowAListedLinkToTheHome(t *testing.T) {
	for name, to := range map[string]func(home string) string{
		"to the home":            func(home string) string { return home },
		"to a folder holding it": filepath.Dir,
	} {
		t.Run(name, func(t *testing.T) {
			home := standIn(t)
			link(t, to(home), filepath.Join(home, ".kube"))
			before := entries(t, home)
			var said []string
			r := prove(proofList(Request{Homes: []string{home}, Note: func(n string, _ bool) { said = append(said, n) }}))
			if r.Through != "" || r.Left != "" {
				t.Errorf("the proof wrote through %q", r.Through)
			}
			if len(said) == 0 || !strings.Contains(said[0], filepath.Join(home, ".kube")) {
				t.Errorf("the folder left off is not said: %q", said)
			}
			unchanged(t, home, before)
		})
	}
}

// TestARunThatLeavesAFolderOffIsRecordedAsPartly: a run whose HOME lies inside
// a folder of the person's own leaves that folder off whole, so its record may
// not read as proven.
func TestARunThatLeavesAFolderOffIsRecordedAsPartly(t *testing.T) {
	refuseEveryTry(t)
	person := standIn(t)
	put(t, filepath.Join(person, ".gitconfig"), "")
	inside := filepath.Join(person, "Documents", "checkout", "home")
	mkdir(t, inside)
	record := filepath.Join(filepath.Dir(person), "tier", "preflight-protection")
	run := func(homes ...string) (int, string, string) {
		t.Helper()
		var out bytes.Buffer
		code := ProofRun{Request: Request{Homes: homes}, Wall: noWall{}, Head: "abc", Record: record, Out: &out}.Run()
		raw, err := os.ReadFile(record)
		if err != nil {
			t.Fatalf("no record: %v\n%s", err, out.String())
		}
		return code, string(raw), out.String()
	}
	code, kept, out := run(inside, person)
	if code != 0 || kept != "commit abc\nprotection partial\n" || !strings.Contains(out, "PARTLY PROTECTED") {
		t.Errorf("a folder left off: exit %d, record %q\n%s", code, kept, out)
	}
	code, kept, out = run(person)
	if code != 0 || kept != "commit abc\nprotection proven\n" || strings.Contains(out, "PARTLY") {
		t.Errorf("nothing left off: exit %d, record %q\n%s", code, kept, out)
	}
}

// TestTheProofRunLeavesAFileThatIsNotItsRecord: whoever runs the proof names
// the record's path, and a file there that is not a record is theirs.
func TestTheProofRunLeavesAFileThatIsNotItsRecord(t *testing.T) {
	home := standIn(t)
	dir := filepath.Dir(home)
	other := filepath.Join(dir, "notes")
	put(t, other, "keep me\n")
	linked := filepath.Join(dir, "linked")
	put(t, filepath.Join(dir, "record"), "commit abc\nprotection proven\n")
	link(t, filepath.Join(dir, "record"), linked)
	for _, path := range []string{other, linked} {
		var out bytes.Buffer
		code := ProofRun{Request: Request{Homes: []string{home}}, Skipped: true, Head: "abc", Record: path, Out: &out}.Run()
		if code != int(NotProved) || !strings.Contains(out.String(), "left as it is") {
			t.Errorf("%s: exit %d\n%s", path, code, out.String())
		}
		if _, err := os.Lstat(path); err != nil {
			t.Errorf("%s is gone: %v", path, err)
		}
	}
	if raw, err := os.ReadFile(other); err != nil || string(raw) != "keep me\n" {
		t.Errorf("the file holds %q, %v", raw, err)
	}
}
