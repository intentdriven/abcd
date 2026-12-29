package checklist_test

import (
	"context"
	"errors"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/gittest"
)

// tracked_named_test.go — a write refused because git tracks the checklist
// prints one command that untracks it. Names in git's index are the
// repository's to choose, so the command carries only the path down to a
// checklist file, spelt so that no shell and no git reads more into it than
// the path. What a session's context is given carries no name at all.

// printedCommand is the command between the refusal's backquotes, of which
// there are two.
func printedCommand(t *testing.T, said string) string {
	t.Helper()
	parts := strings.Split(said, "`")
	if len(parts) != 3 {
		t.Fatalf("the refusal does not set off one command: %q", said)
	}
	return parts[1]
}

// runUntrack runs command in dir with shell, in the fixture's git environment.
func runUntrack(t *testing.T, shell, dir, command string) {
	t.Helper()
	cmd := exec.Command(shell, "-c", command)
	cmd.Dir, cmd.Env = dir, gittest.Env(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s\ncommand: %s", shell, err, out, command)
	}
}

// ranNothing fails where a name under repo shows that a shell ran part of a
// path.
func ranNothing(t *testing.T, repo string) {
	t.Helper()
	if err := filepath.WalkDir(repo, func(at string, d fs.DirEntry, err error) error {
		if err == nil && d.Name() == "pwned" {
			t.Errorf("a shell ran part of a path: %q", at)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// oddNames are names a repository may choose that a shell or git would read
// something into, one of many letters and one with an accent.
var oddNames = map[string]string{
	"command substitution": "$(touch pwned)",
	"backquotes":           "`touch pwned`",
	"a dollar sign":        "a$HOME",
	"both quotes":          `it's "q"`,
	"a backslash":          `back\slash\n`,
	"a newline":            "new\ntouch pwned",
	"a leading dash":       "-rf",
	"a leading colon":      ":(top)",
	"a long name":          strings.Repeat("z", 250),
	"outside ASCII":        "caf\u00E9",
	"an escape":            "\x1b]0;odd\x07",
}

type trackedCase struct {
	// sub is the checkout root below git's top, and entries the index entries,
	// from the top. below says they lie under a list not yet moved.
	sub     string
	entries []string
	below   bool
	// part and as, when set, are a name the volume must take for another.
	part, as string
}

func trackedCases() map[string]trackedCase {
	cases := map[string]trackedCase{
		"the file itself":                      {entries: []string{liveRel}},
		"several files":                        {entries: []string{liveRel, mirrorRel, untoldRel, headsRel}},
		"the tips file alone":                  {entries: []string{headsRel}},
		"the tips file alone, below git's top": {sub: "nested", entries: []string{"nested/" + headsRel}},
		"a folder on the way":                  {entries: []string{".abcd/.work.local"}},
		"a respelt name": {entries: []string{".abcd/.work.local/chec\u212Alist.live.json"},
			part: "checklist.live.json", as: "chec\u212Alist.live.json"},
		"a respelt folder": {entries: []string{".abcd/.wor\u212A.local/checklist.live.json"},
			part: ".work.local", as: ".wor\u212A.local"},
	}
	for what, odd := range oddNames {
		cases["an entry below a list, "+what] = trackedCase{entries: []string{oldRel + "/" + odd, oldRel + "/" + odd + "-2"}, below: true}
		cases["a checkout root, "+what] = trackedCase{sub: odd, entries: []string{odd + "/" + liveRel}}
	}
	return cases
}

func TestTheRefusalsCommandUntracksWhatGitTracks(t *testing.T) {
	for name, tc := range trackedCases() {
		for _, shell := range []string{"sh", "bash", "zsh"} {
			t.Run(name+", "+shell, func(t *testing.T) {
				if _, err := exec.LookPath(shell); err != nil {
					t.Skipf("no %s here", shell)
				}
				if tc.as != "" && !volumeOpens(t, tc.part, tc.as) {
					t.Skip("this volume keeps the two spellings apart")
				}
				repo, root := gitCheckout(t, tc.sub)
				if tc.below {
					plant(t, abs(root, oldRel), marshal(t, sample()))
					plant(t, abs(root, mirrorRel), marshal(t, sample()))
				} else if err := checklist.WriteForTest(root, sample()); err != nil {
					t.Fatal(err)
				}
				for _, entry := range tc.entries {
					if tc.below {
						// Git takes no entry below a name that is a file here.
						indexOnlyBelow(t, repo, entry)
					} else {
						indexOnly(t, repo, entry)
					}
				}
				err := addEntry(root, "added")
				if !errors.Is(err, checklist.ErrTracked) {
					t.Fatalf("a write = %v, want ErrTracked", err)
				}
				said := err.Error()
				if i := strings.IndexFunc(said, func(r rune) bool { return unicode.IsControl(r) || r > unicode.MaxASCII }); i >= 0 {
					t.Errorf("the refusal carries a raw byte at %d: %q", i, said)
				}
				if tc.below && strings.Contains(said, "pwned") {
					t.Errorf("the refusal prints what lies below a checklist file: %q", said)
				}
				told := checklist.Read(root).Reason
				if _, err := checklist.Protect(context.Background(), root); err != nil {
					told += err.Error()
				}
				if strings.Contains(told, "pwned") || strings.Contains(told, "zzz") {
					t.Errorf("a reason carries a name: %q", told)
				}
				runUntrack(t, shell, root, printedCommand(t, said))
				ranNothing(t, repo.Root())
				if err := addEntry(root, "added"); err != nil {
					t.Fatalf("the command ran and the next write = %v\nsaid: %s", err, said)
				}
			})
		}
	}
}

// indexOnlyBelow is indexOnly for an entry below a name that is a file in the
// working tree, which git is handed without looking there.
func indexOnlyBelow(t *testing.T, repo *gittest.Repo, name string) {
	t.Helper()
	plant(t, abs(repo.Root(), "content"), []byte("{}"))
	blob := strings.TrimSpace(repo.Git("hash-object", "-w", "content"))
	repo.Git("update-index", "--add", "--replace", "--cacheinfo", "100644,"+blob+","+name)
}

// More names than one refusal prints are counted, and the next write names
// them.
func TestARefusalPrintsABoundedNumberOfNames(t *testing.T) {
	repo, root := gitCheckout(t, "")
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	all := []string{oldRel, liveRel, mirrorRel, untoldRel, headsRel,
		".abcd/.work.local/Checklist.live.json", ".abcd/.work.local/CHECKLIST.live.json"}
	if !volumeOpens(t, "checklist.live.json", "CHECKLIST.live.json") {
		t.Skip("this volume keeps the two spellings apart")
	}
	for _, entry := range all {
		indexOnlyBelow(t, repo, entry)
	}
	for range 2 {
		err := addEntry(root, "added")
		if err == nil {
			return
		}
		if !errors.Is(err, checklist.ErrTracked) {
			t.Fatalf("a write = %v, want ErrTracked", err)
		}
		runUntrack(t, "sh", root, printedCommand(t, err.Error()))
	}
	if err := addEntry(root, "added"); err != nil {
		t.Fatalf("two commands left the checklist tracked: %v", err)
	}
}

// A respelled entry is named by the command, and the reason the session is
// given says where to find that command.
func TestARespelledEntryIsNamed(t *testing.T) {
	const entry = ".abcd/.work.local/chec\u212Alist.live.json"
	if !volumeOpens(t, "checklist.live.json", "chec\u212Alist.live.json") {
		t.Skip("this volume keeps the two spellings apart")
	}
	repo, root := gitCheckout(t, "")
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	indexOnly(t, repo, entry)
	err := addEntry(root, "added")
	if err == nil || !strings.Contains(err.Error(), `chec\342\204\252list.live.json`) {
		t.Errorf("the refusal does not name the entry: %v", err)
	}
	if res := checklist.Read(root); !strings.Contains(res.Reason, "another index entry") || !strings.Contains(res.Reason, "abcd checklist add") {
		t.Errorf("the read does not say where the entry is named: %s", res.Reason)
	}
}
