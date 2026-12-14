package loop

// stored_tree_test.go holds the read of what a commit records at a path for
// a hook's proof: every tree on the way is one whose bytes git checked
// against its name, so a loose tree object rewritten in the object store
// (which anyone who can write a hook can write) cannot list a blob of its
// writer's choosing as the commit's.

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// forgeLooseTree rewrites the loose object oid, a tree, as a tree listing
// name as the blob blob, under the same name.
func forgeLooseTree(t *testing.T, repo *gittest.Repo, oid, name, blob string) {
	t.Helper()
	raw, err := hex.DecodeString(blob)
	if err != nil {
		t.Fatal(err)
	}
	body := append([]byte("100644 "+name+"\x00"), raw...)
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	fmt.Fprintf(zw, "tree %d\x00", len(body))
	zw.Write(body)
	zw.Close()
	path := filepath.Join(repo.Root(), ".git", "objects", oid[:2], oid[2:])
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatalf("premise: the tree is a loose object: %v", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestAForgedTreeOnTheWayIsNeverReadAsTheCommits: the loose object of the
// hooks directory's tree is rewritten to list another blob at pre-push;
// the read of what the commit records there fails, where git's path lookup
// under the commit listed the forged blob. Watched failing first: the read
// returned the forged blob.
func TestAForgedTreeOnTheWayIsNeverReadAsTheCommits(t *testing.T) {
	repo := gittest.NewRepo(t)
	repo.Write(".githooks/pre-push", "#!/bin/sh\nexit 0\n")
	repo.Commit("a hook")
	tip := repo.Git("rev-parse", "HEAD")
	sub := repo.Git("rev-parse", "HEAD:.githooks")
	repo.Write("planted", "#!/bin/sh\necho planted\n")
	forged := strings.TrimSpace(repo.Git("hash-object", "-w", "--no-filters", "planted"))
	forgeLooseTree(t, repo, sub, "pre-push", forged)
	if e, ok, err := treeEntryAt(repo.Root(), tip, ".githooks/pre-push"); err == nil && ok && e.oid == forged {
		t.Fatalf("the forged tree was read as the commit's: %+v", e)
	} else if err == nil {
		t.Fatalf("the read of a forged tree fails: %+v %v", e, ok)
	}
	if got, err := hookTreeEntries(repo.Root(), repo.Git("rev-parse", "HEAD^{tree}")); err == nil {
		t.Fatalf("the listing of a forged tree under the root fails: %v", got)
	}
}
