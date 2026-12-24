package checklist_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// not_kept_test.go — the refusal for a checklist.json the reader refuses for
// its mode, its owner or a second name names that cause and the one step
// that clears it, and never says to delete the list (iss-2612210147010741).

func TestTheNotKeptRefusalNamesItsCauseAndRemedy(t *testing.T) {
	for _, tc := range []struct {
		name       string
		arrange    func(t *testing.T, root, p string)
		want, deny []string
	}{
		{
			name: "a mode others can read",
			arrange: func(t *testing.T, root, p string) {
				if err := os.Chmod(p, 0o644); err != nil {
					t.Fatal(err)
				}
			},
			want: []string{"readable by others than its owner", "chmod 600"},
			deny: []string{"chown", "another name"},
		},
		{
			name: "another account's file",
			arrange: func(t *testing.T, root, p string) {
				t.Cleanup(checklist.SwapOwnerForTest(func(os.FileInfo) (uint32, error) { return uint32(os.Getuid()) + 1, nil }))
			},
			want: []string{"owned by another account", "chmod from this account changes nothing", "the account that owns it", "chown"},
			deny: []string{"chmod 600"},
		},
		{
			name: "a second name",
			arrange: func(t *testing.T, root, p string) {
				other := filepath.Join(root, "notes.json")
				if err := os.Link(p, other); err != nil {
					t.Skipf("no hard link here: %v", err)
				}
			},
			want: []string{"has another name as well", "chmod changes nothing", "rename that over checklist.json", "remove the other name"},
			deny: []string{"chmod 600", "chown"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRepo(t)
			p := abs(root, checklist.FileRelPath)
			plant(t, p, marshal(t, sample()))
			tc.arrange(t, root, p)
			before := readFile(t, p)
			err := checklist.Update(root, func(checklist.Result) (checklist.Checklist, error) { return sample(), nil })
			if !errors.Is(err, checklist.ErrNotKept) {
				t.Fatalf("Update = %v, want ErrNotKept", err)
			}
			msg := err.Error()
			for _, w := range append(tc.want, "do not delete it") {
				if !strings.Contains(msg, w) {
					t.Errorf("the refusal does not say %q:\n%s", w, msg)
				}
			}
			for _, d := range tc.deny {
				if strings.Contains(msg, d) {
					t.Errorf("the refusal says %q, a remedy for another cause:\n%s", d, msg)
				}
			}
			if strings.Contains(msg, "remove checklist.json") {
				t.Errorf("the refusal says to remove the list:\n%s", msg)
			}
			if got := readFile(t, p); string(got) != string(before) {
				t.Errorf("a refused write changed checklist.json")
			}
		})
	}
}

// TestTheNotKeptRefusalAfterAWriteSaysTheFilesWereWritten: on a filesystem
// that does not keep the owner the gate fires only after both renames, and
// the refusal says the files were written rather than that nothing was.
func TestTheNotKeptRefusalAfterAWriteSaysTheFilesWereWritten(t *testing.T) {
	root := newRepo(t)
	defer checklist.SwapOwnerForTest(func(os.FileInfo) (uint32, error) { return uint32(os.Getuid()) + 1, nil })()
	err := checklist.WriteForTest(root, sample())
	if !errors.Is(err, checklist.ErrNotKept) {
		t.Fatalf("Write where the owner is not kept = %v, want ErrNotKept", err)
	}
	for _, w := range []string{"were written", "owned by another account", "chown"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("the refusal does not say %q:\n%v", w, err)
		}
	}
}
