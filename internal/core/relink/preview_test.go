package relink

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

// treeOf reads every file under root, keyed by its slash path.
func treeOf(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		out[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sortRewrites(rw []Rewrite) []Rewrite {
	out := append([]Rewrite{}, rw...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Line < out[j].Line
	})
	return out
}

// Preview, run before the moves, names exactly the rewrites Repoint makes
// after them and the bytes each rewritten file then holds, and writes
// nothing: the dry run of a record-moving verb (iss-2611281623098395) reports
// its repoint from it. A record about to be written with other bytes than it
// holds now is read from the bytes the caller names.
func TestPreviewIsWhatRepointDoesAfterTheMoves(t *testing.T) {
	root := t.TempDir()
	write(t, root, openA, "[b](b.md) [gone](nope.md)\n")
	write(t, root, "specs/open/b.md", "[a](a.md) [a again](./a.md#part)\n")
	write(t, root, "intents/planned/i.md", "[a](../../specs/open/a.md)\n")
	write(t, root, "docs/guide.md", "See [a](../specs/open/a.md) and [i](../intents/planned/i.md).\n")
	write(t, root, "docs/other.md", "[b](../specs/open/b.md) mentions a.md only in prose\n")
	moves := []Move{
		{From: openA, To: closedA, MovedNow: true},
		{From: "intents/planned/i.md", To: "intents/shipped/i.md", MovedNow: true},
	}
	// The intent is stamped as it moves, so its bytes after the move are not
	// the bytes it holds now.
	stamped := "impact: fix\n\n[a](../../specs/open/a.md)\n"

	before := treeOf(t, root)
	rewrites, content, err := Preview(root, moves, map[string]string{"intents/shipped/i.md": stamped})
	if err != nil {
		t.Fatal(err)
	}
	if after := treeOf(t, root); !reflect.DeepEqual(before, after) {
		t.Fatalf("Preview changed the tree:\nbefore %v\nafter  %v", before, after)
	}

	move(t, root, openA, closedA)
	move(t, root, "intents/planned/i.md", "intents/shipped/i.md")
	write(t, root, "intents/shipped/i.md", stamped)
	got, err := Repoint(root, moves)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(sortRewrites(rewrites), sortRewrites(got)) {
		t.Errorf("Preview named\n %+v\nRepoint made\n %+v", sortRewrites(rewrites), sortRewrites(got))
	}
	for rel, want := range content {
		if g := read(t, root, rel); g != want {
			t.Errorf("Preview said %s would hold %q; Repoint wrote %q", rel, want, g)
		}
	}
	for _, rw := range got {
		if _, ok := content[rw.File]; !ok {
			t.Errorf("Repoint rewrote %s, which Preview did not name", rw.File)
		}
	}
	if len(got) == 0 {
		t.Fatal("the fixture repoints nothing, so the test proves nothing")
	}
}
