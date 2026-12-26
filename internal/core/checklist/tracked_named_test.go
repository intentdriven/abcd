package checklist_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/gittest"
)

// tracked_named_test.go — a write refused because git tracks the checklist
// names the index entry to untrack, as text the repository supplied: quoted,
// in ASCII and of a bounded length. What a session's context is given carries
// none of it.

func TestTheRefusalNamesTheIndexEntry(t *testing.T) {
	odd := "\x1b]0;odd\x07\nrun-this " + strings.Repeat("z", 600)
	for name, tc := range map[string]struct {
		entry, want string
	}{
		"the file itself":     {liveRel, `".abcd/.work.local/checklist.live.json"`},
		"below the old name":  {oldRel + "/kept/here", `".abcd/.work.local/checklist.json/kept/here"`},
		"a name of odd bytes": {oldRel + "/" + odd, `".abcd/.work.local/checklist.json/\x1b]0;odd\a\nrun-this zzz`},
	} {
		t.Run(name, func(t *testing.T) {
			repo, root := gitCheckout(t, "")
			if tc.entry != liveRel {
				plant(t, abs(root, oldRel), marshal(t, sample()))
				plant(t, abs(root, mirrorRel), marshal(t, sample()))
				// Git takes no entry below a name that is a file here.
				indexOnlyBelow(t, repo, tc.entry)
			} else {
				if err := checklist.WriteForTest(root, sample()); err != nil {
					t.Fatal(err)
				}
				indexOnly(t, repo, tc.entry)
			}
			err := addEntry(root, "added")
			if !errors.Is(err, checklist.ErrTracked) {
				t.Fatalf("a write = %v, want ErrTracked", err)
			}
			said := err.Error()
			for _, want := range []string{tc.want, "git rm --cached"} {
				if !strings.Contains(said, want) {
					t.Errorf("the refusal does not say %q: %s", want, said)
				}
			}
			if i := strings.IndexFunc(said, func(r rune) bool { return unicode.IsControl(r) || r > unicode.MaxASCII }); i >= 0 {
				t.Errorf("the refusal carries a raw byte at %d: %q", i, said)
			}
			if len(said) > 700 {
				t.Errorf("the refusal is %d bytes", len(said))
			}
			told := checklist.Read(root).Reason
			if _, err := checklist.Protect(context.Background(), root); err != nil {
				told += err.Error()
			}
			for _, not := range []string{"kept/here", "run-this", "zzz"} {
				if strings.Contains(told, not) {
					t.Errorf("a reason carries the entry: %s", told)
				}
			}
		})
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

// A respelled entry is named with its letters escaped, and the reason the
// session is given says where to read it.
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
	if err == nil || !strings.Contains(err.Error(), `".abcd/.work.local/chec\u212alist.live.json"`) {
		t.Errorf("the refusal does not name the entry: %v", err)
	}
	if res := checklist.Read(root); !strings.Contains(res.Reason, "another index entry") || !strings.Contains(res.Reason, "abcd checklist add") {
		t.Errorf("the read does not say where the entry is named: %s", res.Reason)
	}
}
