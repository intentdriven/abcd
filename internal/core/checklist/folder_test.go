package checklist_test

import (
	"context"
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// folder_test.go — a folder where the list or its last good copy goes stops a
// write before it writes anything, and every answer about it says what clears
// it (iss-2612241040232726).

// folderAt puts a folder holding one file where rel was.
func folderAt(t *testing.T, root, rel string) {
	t.Helper()
	if err := os.RemoveAll(abs(root, rel)); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(abs(root, rel), 0o700); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, rel)+"/inside", []byte("theirs"))
}

func clears(t *testing.T, what, said, rel string) {
	t.Helper()
	name := rel[strings.LastIndex(rel, "/")+1:]
	for _, want := range []string{name, "is a folder", "move that folder"} {
		if !strings.Contains(said, want) {
			t.Errorf("%s does not say %q: %s", what, want, said)
		}
	}
}

func TestAFolderWhereAListFileGoesIsRefusedBeforeAnyWrite(t *testing.T) {
	for name, lay := range map[string]func(t *testing.T) string{
		"moved": func(t *testing.T) string {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, sample()); err != nil {
				t.Fatal(err)
			}
			return root
		},
		"not yet moved": func(t *testing.T) string { return unmoved(t, sample()) },
	} {
		for _, rel := range []string{liveRel, mirrorRel} {
			t.Run(name+", "+rel[strings.LastIndex(rel, "/")+1:], func(t *testing.T) {
				root := lay(t)
				folderAt(t, root, rel)
				before := tierFiles(t, root)
				for range 2 {
					err := addEntry(root, "added")
					if err == nil {
						t.Fatal("the write went through")
					}
					if checklist.Wrote(err) {
						t.Errorf("the refusal says something was written: %v", err)
					}
					clears(t, "the refusal", err.Error(), rel)
				}
				if after := tierFiles(t, root); !maps.Equal(before, after) {
					t.Errorf("files changed\nbefore: %q\nafter:  %q", before, after)
				}
				clears(t, "the read", checklist.Read(root).Reason, rel)
				var open *checklist.OpenError
				if _, err := checklist.Protect(context.Background(), root); errors.As(err, &open) {
					clears(t, "a session start", open.Sentence(), rel)
				}
				// Moved away, the same change goes through once.
				if err := os.Rename(abs(root, rel), abs(root, rel)+".aside"); err != nil {
					t.Fatal(err)
				}
				if err := addEntry(root, "added"); err != nil {
					t.Fatal(err)
				}
				ids := idsOf(checklist.Read(root).Checklist)
				if n := len(ids) - len(slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return id == "added" })); n != 1 {
					t.Errorf("the entry is listed %d times: %v", n, ids)
				}
			})
		}
	}
}

// With no list and no copy to read, the reader's reason is the whole answer.
func TestFoldersAtBothListFilesSayWhatClearsThem(t *testing.T) {
	root := newRepo(t)
	folderAt(t, root, liveRel)
	folderAt(t, root, mirrorRel)
	res := checklist.Read(root)
	clears(t, "the read", res.Reason, liveRel)
	err := addEntry(root, "added")
	if err == nil {
		t.Fatal("the write went through")
	}
	clears(t, "the refusal", err.Error(), liveRel)
}
