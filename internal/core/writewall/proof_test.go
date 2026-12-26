package writewall

// The proof is run here against stand-in homes only, where nothing refuses a
// write: the case it has to be safe in.

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gittest"
)

// entries are every path below home, with a file's content and time.
func entries(t *testing.T, home string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(home, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		line := path
		if d.Type().IsRegular() {
			raw, err := os.ReadFile(path)
			if err != nil {
				raw = []byte("unreadable")
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			line += " " + string(raw) + " " + info.ModTime().UTC().Format(time.RFC3339Nano)
		}
		out = append(out, line)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func proveHome(home string) Report { return prove(proofList(Request{Homes: []string{home}})) }

func unchanged(t *testing.T, home string, before []string) {
	t.Helper()
	if after := entries(t, home); !slices.Equal(before, after) {
		t.Errorf("the proof changed the home:\nbefore %s\nafter  %s", strings.Join(before, "\n"), strings.Join(after, "\n"))
	}
}

func TestTheProofStopsAtTheFirstWriteAndChangesNothing(t *testing.T) {
	home := standIn(t)
	old := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, name := range []string{".gitconfig", ".zshrc"} {
		put(t, filepath.Join(home, name), "keep")
		if err := os.Chtimes(filepath.Join(home, name), old, old); err != nil {
			t.Fatal(err)
		}
	}
	mkdir(t, filepath.Join(home, ".ssh"))
	before := entries(t, home)
	r := proveHome(home)
	if r.Outcome() != GotThrough || r.Through != filepath.Join(home, ".gitconfig") {
		t.Errorf("with nothing refusing, the proof found %v through %q", r.Outcome(), r.Through)
	}
	unchanged(t, home, before)
}

func TestTheProofMakesOnlyAFileOfItsOwnAndTakesItAway(t *testing.T) {
	home := standIn(t)
	mkdir(t, filepath.Join(home, ".ssh"))
	before := entries(t, home)
	var made1 string
	made = func(path string) { made1 = path }
	t.Cleanup(func() { made = func(string) {} })
	r := proveHome(home)
	if r.Outcome() != GotThrough || r.Through != filepath.Join(home, ".ssh") || r.Left != "" {
		t.Errorf("outcome %v through %q left %q", r.Outcome(), r.Through, r.Left)
	}
	if !strings.HasPrefix(filepath.Base(made1), proofPrefix) {
		t.Errorf("the proof made %q, not a file of its own name", made1)
	}
	unchanged(t, home, before)
}

// TestAProofKilledAfterMakingItsFile stands for a kill at the one moment the
// proof has made anything: what is left is its own empty file, and no listed
// name.
func TestAProofKilledAfterMakingItsFile(t *testing.T) {
	home := standIn(t)
	mkdir(t, filepath.Join(home, ".ssh"))
	made = func(string) { panic("killed") }
	t.Cleanup(func() { made = func(string) {} })
	func() {
		defer func() { _ = recover() }()
		proveHome(home)
	}()
	left, err := os.ReadDir(filepath.Join(home, ".ssh"))
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 1 || !strings.HasPrefix(left[0].Name(), proofPrefix) {
		t.Fatalf("left in the folder: %v", left)
	}
	if info, err := left[0].Info(); err != nil || info.Size() != 0 {
		t.Errorf("the file left is not empty: %v", err)
	}
	if top, err := os.ReadDir(home); err != nil || len(top) != 1 {
		t.Errorf("a listed name was made: %v, %v", top, err)
	}
}

func TestTheProofKeepsAFileThatIsNoLongerItsOwn(t *testing.T) {
	home := standIn(t)
	mkdir(t, filepath.Join(home, ".ssh"))
	made = func(path string) { put(t, path, "someone's") }
	t.Cleanup(func() { made = func(string) {} })
	r := proveHome(home)
	if r.Left == "" {
		t.Fatal("a file that gained content was taken away, or not said to be left")
	}
	if raw, err := os.ReadFile(r.Left); err != nil || string(raw) != "someone's" {
		t.Errorf("the file left holds %q, %v", raw, err)
	}
}

func TestAProofWithNothingToTryIsNotProved(t *testing.T) {
	home := standIn(t)
	r := proveHome(home)
	if r.Outcome() != NotProved {
		t.Errorf("an empty home: %v", r.Outcome())
	}
	if !slices.ContainsFunc(r.Untried, func(s string) bool {
		return strings.HasPrefix(s, filepath.Join(home, ".npmrc")+": not there")
	}) {
		t.Errorf("the untried paths are not said: %q", r.Untried)
	}
	if left, err := os.ReadDir(home); err != nil || len(left) != 0 {
		t.Errorf("the proof made %v", left)
	}
}

// TestTheProofCountsOnlyTheSystemsRefusal: a file its own mode keeps shut
// fails with another error, which shows nothing about a wall.
func TestTheProofCountsOnlyTheSystemsRefusal(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root opens a file whatever its mode")
	}
	home := standIn(t)
	path := filepath.Join(home, ".zshrc")
	put(t, path, "keep")
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	r := proveHome(home)
	if r.Refused != 0 || r.Outcome() != NotProved {
		t.Errorf("refused %d, outcome %v", r.Refused, r.Outcome())
	}
}

type noWall struct{}

func (noWall) Wrap(_ context.Context, _ Protection, argv []string) ([]string, error) {
	return argv, nil
}

func TestTheProofRunRecordsWhatHappened(t *testing.T) {
	home := standIn(t)
	put(t, filepath.Join(home, ".gitconfig"), "")
	record := filepath.Join(filepath.Dir(home), "tier", "preflight-protection")
	run := func(change func(*ProofRun)) (int, string, string) {
		t.Helper()
		put(t, record, "commit stale\nprotection proven\n")
		var out bytes.Buffer
		p := ProofRun{Request: Request{Homes: []string{home}}, Wall: noWall{}, Head: "abc", Record: record, Out: &out}
		change(&p)
		code := p.Run()
		raw, err := os.ReadFile(record)
		if err != nil {
			return code, "", out.String()
		}
		return code, string(raw), out.String()
	}
	code, kept, out := run(func(p *ProofRun) { p.Off = func() (bool, string) { return true, "" } })
	if code != 0 || kept != "commit abc\nprotection unprotected\n" || !strings.Contains(out, "NOT PROTECTED") {
		t.Errorf("protect.off: exit %d, record %q\n%s", code, kept, out)
	}
	code, kept, out = run(func(p *ProofRun) { p.Skipped = true })
	if code != 0 || kept != "commit abc\nprotection skipped\n" || !strings.Contains(out, "NOT PROTECTED") {
		t.Errorf("--unprotected: exit %d, record %q\n%s", code, kept, out)
	}
	code, kept, out = run(func(p *ProofRun) { p.Wall = nil })
	if code != 0 || kept != "commit abc\nprotection none\n" {
		t.Errorf("no wall here: exit %d, record %q\n%s", code, kept, out)
	}
	code, kept, out = run(func(p *ProofRun) { p.Wall, p.Skipped = nil, true })
	if code != 0 || kept != "commit abc\nprotection skipped\n" || !strings.Contains(out, "NOT PROTECTED") {
		t.Errorf("--unprotected with no wall: exit %d, record %q\n%s", code, kept, out)
	}
	code, kept, out = run(func(p *ProofRun) { p.Head = "" })
	if code != int(NotProved) || kept != "" || !strings.Contains(out, "which commit") {
		t.Errorf("no commit read: exit %d, record %q\n%s", code, kept, out)
	}
	code, kept, out = run(func(*ProofRun) {})
	if code != int(GotThrough) || kept != "" || !strings.Contains(out, "a write got through at ~/.gitconfig") {
		t.Errorf("nothing refusing: exit %d, record %q\n%s", code, kept, out)
	}
}

// TestATryThatFailsForAnotherReasonRecordsPartly: a listed file its own mode
// keeps from being opened shows nothing about the wall, so the run is not
// recorded as proven.
func TestATryThatFailsForAnotherReasonRecordsPartly(t *testing.T) {
	home := standIn(t)
	put(t, filepath.Join(home, ".gitconfig"), "keep")
	put(t, filepath.Join(home, ".zshrc"), "keep")
	prev := open
	// Nothing is opened: each try is answered as a wall, or a mode, would.
	open = func(name string, _ int, _ fs.FileMode) (*os.File, error) {
		answer := syscall.EPERM
		if filepath.Base(name) == ".zshrc" {
			answer = syscall.EACCES
		}
		return nil, &fs.PathError{Op: "open", Path: name, Err: answer}
	}
	t.Cleanup(func() { open = prev })
	record := filepath.Join(filepath.Dir(home), "record")
	var out bytes.Buffer
	code := ProofRun{Request: Request{Homes: []string{home}}, Wall: seatbelt{}, Record: record, Head: "abc", Out: &out}.Run()
	if got := Recorded(record, "abc"); code != 0 || got != RecordPartial {
		t.Errorf("exit %d, recorded %q, want %q:\n%s", code, got, RecordPartial, out.String())
	}
	if got := Recorded(record, "def"); got != "" {
		t.Errorf("a record of another commit reads as %q", got)
	}
}

// TestAWriteThroughAGatesShorterListSaysSo: a gate that could not read git's
// settings protects fewer paths than the proof tries, once git answers it. The
// failure then names that cause beside stages no gate started.
func TestAWriteThroughAGatesShorterListSaysSo(t *testing.T) {
	home := standIn(t)
	named := filepath.Join(home, "ignored")
	put(t, filepath.Join(home, ".gitconfig"), "[core]\n\texcludesfile = ~/ignored\n")
	put(t, named, "keep")
	prev := open
	// A wall built without git's answer: every try is refused but the one at
	// the file only git's settings name.
	open = func(name string, flag int, mode fs.FileMode) (*os.File, error) {
		if name == named {
			return prev(name, flag, mode)
		}
		return nil, &fs.PathError{Op: "open", Path: name, Err: syscall.EPERM}
	}
	t.Cleanup(func() { open = prev })
	var out bytes.Buffer
	code := ProofRun{Request: Request{Homes: []string{home}}, Wall: seatbelt{}, Head: "abc", Out: &out}.Run()
	if code != int(GotThrough) {
		t.Fatalf("exit %d:\n%s", code, out.String())
	}
	for _, want := range []string{"a write got through at ~/ignored", "git's settings", "make preflight-stages",
		// What was made or named after the gate built its list: nothing above
		// says so, and it need not be an embargo store.
		"when the gate built its list", "installed or updated"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the failure lacks %q:\n%s", want, out.String())
		}
	}
}

// TestAListedPathThatIsThereAndNotTriedRecordsPartly: the verdict says nothing
// of a path that is not there, and a run is not recorded as proven while one
// that is there was not shown refused.
func TestAListedPathThatIsThereAndNotTriedRecordsPartly(t *testing.T) {
	prev := open
	// Nothing is opened: every try made is answered as a wall would.
	open = func(name string, _ int, _ fs.FileMode) (*os.File, error) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: syscall.EPERM}
	}
	t.Cleanup(func() { open = prev })
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, home string)
		want  string
	}{
		{"the other listed paths are not there", func(*testing.T, string) {}, RecordProven},
		{"a file stands where a folder on the way would be", func(t *testing.T, home string) {
			put(t, filepath.Join(home, ".cargo"), "")
		}, RecordProven},
		{"a folder where a file is listed", func(t *testing.T, home string) {
			mkdir(t, filepath.Join(home, ".npmrc"))
		}, RecordPartial},
		{"a file where a folder is listed", func(t *testing.T, home string) {
			put(t, filepath.Join(home, ".ssh"), "")
		}, RecordPartial},
		{"a path that cannot be looked at", func(t *testing.T, home string) {
			if os.Geteuid() == 0 {
				t.Skip("root looks into a folder whatever its mode")
			}
			shut := filepath.Join(home, ".aws")
			mkdir(t, shut)
			if err := os.Chmod(shut, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(shut, 0o700) })
		}, RecordPartial},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := standIn(t)
			put(t, filepath.Join(home, ".gitconfig"), "")
			c.setup(t, home)
			record := filepath.Join(filepath.Dir(home), "record")
			var out bytes.Buffer
			code := ProofRun{Request: Request{Homes: []string{home}}, Wall: seatbelt{}, Record: record, Head: "abc", Out: &out}.Run()
			if got := Recorded(record, "abc"); code != 0 || got != c.want {
				t.Errorf("exit %d, recorded %q, want %q:\n%s", code, got, c.want, out.String())
			}
		})
	}
}

// TestTheProofMakesItsFileInTheFolderThePathNames: the folder the system opens
// for the path, spelt here by way of a link and back again.
func TestTheProofMakesItsFileInTheFolderThePathNames(t *testing.T) {
	home := standIn(t)
	far := filepath.Join(filepath.Dir(home), "far")
	mkdir(t, filepath.Join(far, "tool"))
	mkdir(t, filepath.Join(far, "hooks"))
	link(t, filepath.Join(far, "tool"), filepath.Join(home, "tool"))
	there := false
	made = func(path string) {
		_, err := os.Lstat(filepath.Join(far, "hooks", filepath.Base(path)))
		there = err == nil
	}
	t.Cleanup(func() { made = func(string) {} })
	r := prove([]Listed{{Path: home + "/tool/../hooks", Kind: Folder}})
	if !there || r.Through == "" || r.Left != "" {
		t.Errorf("made there %v, through %q, left %q, not tried %q", there, r.Through, r.Left, r.Untried)
	}
}

// TestAListedLinkToSomethingMissingIsThereAndNotShown: the link is there and no
// try was made, so the run is not proven.
func TestAListedLinkToSomethingMissingIsThereAndNotShown(t *testing.T) {
	home := standIn(t)
	nowhere := filepath.Join(filepath.Dir(home), "nowhere")
	link(t, filepath.Join(nowhere, "npmrc"), filepath.Join(home, ".npmrc"))
	link(t, filepath.Join(nowhere, "kube"), filepath.Join(home, ".kube"))
	r := proveHome(home)
	said := strings.Join(r.Untried, "\n")
	if r.Unshown != 2 || strings.Count(said, "a link to something that is not there") != 2 {
		t.Errorf("unshown %d, want the two links:\n%s", r.Unshown, said)
	}
	if _, err := os.Lstat(nowhere); err == nil {
		t.Error("the proof made something where a link leads")
	}
}

// TestTheProofBuildsTheListItsGateDid: the gate lets through a second checkout
// a make -C named, and the main checkout and git folder of a linked worktree
// lie in a folder refused whole; the proof, started in the worktree with what
// the gate carries in, leaves off neither more nor less.
func TestTheProofBuildsTheListItsGateDid(t *testing.T) {
	home := standIn(t)
	homes := []string{home}
	main := filepath.Join(home, ".claude", "main")
	mkdir(t, main)
	repo := gittest.NewRepoAt(t, main)
	repo.Write("a", "a")
	repo.Commit("a")
	work := filepath.Join(filepath.Dir(home), "work")
	repo.Git("worktree", "add", "--quiet", "--detach", work)
	second := filepath.Join(home, ".codex", "second")
	mkdir(t, second)
	gittest.NewRepoAt(t, second)

	// The gate is started in second, and make -C moves its command to work.
	gate := Request{Homes: homes}
	var err error
	if gate.Checkout, gate.GitFolders, err = CheckoutOf(second); err != nil {
		t.Fatal(err)
	}
	root, gitFolders, err := CheckoutOf(work)
	if err != nil {
		t.Fatal(err)
	}
	gate.Also = append([]string{root}, gitFolders...)

	carried := vars(map[string]string{WorksEnv: gate.Works()})
	got, want := protectedList(ProofRequest(work, homes, nil, carried)), protectedList(gate)
	if !slices.Equal(got, want) {
		t.Errorf("the proof's list is\n%v\nand the gate's\n%v", got, want)
	}
	for _, dir := range []string{".claude", ".codex"} {
		if slices.Contains(want, Listed{filepath.Join(home, dir), Folder}) {
			t.Errorf("the gate refuses %s, which holds a folder it lets through", dir)
		}
	}
	// With nothing carried in, the proof's own checkout still has its git
	// folders.
	_, folders := listedByKind(ProofRequest(work, homes, nil, nil))
	if slices.Contains(folders, filepath.Join(home, ".claude")) {
		t.Error("the proof lists the folder that holds its own worktree's git folder")
	}
	wantAll(t, "folders", folders, filepath.Join(home, ".codex"))
}

// TestTheProofNamesWhatItDoesNotTry: a place left off for meeting a checkout,
// which the gate may have refused, is named as not tried and the run recorded
// partly; the lab store is named too, and leaves the run proven.
func TestTheProofNamesWhatItDoesNotTry(t *testing.T) {
	refuseEveryTry(t)
	home := standIn(t)
	put(t, filepath.Join(home, ".gitconfig"), "")
	inside := filepath.Join(home, ".claude", "plugins", "mine")
	mkdir(t, inside)
	mkdir(t, abcdhome.Path(home, "lab"))
	record := filepath.Join(filepath.Dir(home), "record")
	for _, c := range []struct {
		also   []string
		want   string
		passed bool
	}{
		{[]string{inside}, RecordPartial, true},
		{nil, RecordProven, false},
	} {
		var out bytes.Buffer
		request := Request{Homes: []string{home}, Also: c.also}
		code := ProofRun{Request: request, Wall: seatbelt{}, Head: "abc", Record: record, Out: &out}.Run()
		if got := Recorded(record, "abc"); code != 0 || got != c.want {
			t.Errorf("exit %d, recorded %q, want %q:\n%s", code, got, c.want, out.String())
		}
		said := "not tried: ~/.claude: it lies inside, or holds, a checkout"
		if strings.Contains(out.String(), said) != c.passed {
			t.Errorf("says %q: %v, want %v\n%s", said, !c.passed, c.passed, out.String())
		}
		if lab := "not tried: ~/" + abcdhome.Rel("lab") + ": the lab store"; !strings.Contains(out.String(), lab) {
			t.Errorf("the lab store is passed over unnamed:\n%s", out.String())
		}
	}
}
