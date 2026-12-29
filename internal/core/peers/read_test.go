package peers

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// draftsTree writes a tree holding one draft intent file per name, without
// putting a file on disk, and returns the repository, the tree's object name
// and the length of the record listing git gives for it.
func draftsTree(t *testing.T, names []string) (repo *gittest.Repo, tree string, listing int) {
	t.Helper()
	repo = gittest.NewRepo(t)
	empty := repo.Git("hash-object", "-w", "/dev/null")
	var b strings.Builder
	for _, n := range names {
		file := ".abcd/development/intents/drafts/" + n
		fmt.Fprintf(&b, "100644 %s\t%s\n", empty, file)
		listing += len("100644 blob ") + len(empty) + len("\t") + len(file) + len("\x00")
	}
	cmd := exec.Command("git", "-C", repo.Root(), "update-index", "--index-info")
	cmd.Env = repo.Env()
	cmd.Stdin = strings.NewReader(b.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git update-index: %v\n%s", err, out)
	}
	return repo, repo.Git("write-tree"), listing
}

// TestATreeListingOfMoreThanTwentyThousandRecordsIsRead: reserve, build and
// drain read a tree holding 20,001 record files, the last of them included.
func TestATreeListingOfMoreThanTwentyThousandRecordsIsRead(t *testing.T) {
	const n = 20001
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("itd-%d-a-record.md", 100001+i)
	}
	repo, tree, _ := draftsTree(t, names)

	recs, err := RecordsAt(repo.Root(), tree)
	if err != nil {
		t.Fatalf("a tree of %d record files is not read: %v", n, err)
	}
	if last := recs["itd-120001"]; len(recs) != n || len(last) != 1 || last[0].Folder != "drafts" {
		t.Fatalf("read %d records, the last as %+v; want %d and one draft", len(recs), last, n)
	}
}

// TestATreeListingPastSixteenMiBIsRead: the cap on git's listing is past 16
// MiB, so it does not end a read well short of the record limit.
func TestATreeListingPastSixteenMiBIsRead(t *testing.T) {
	const n = 60000
	slug := strings.Repeat("s", 200)
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("itd-%d-%s.md", 100001+i, slug)
	}
	repo, tree, listing := draftsTree(t, names)
	if listing <= 16<<20 {
		t.Fatalf("the fixture's listing is %d bytes, not past 16 MiB", listing)
	}

	recs, err := RecordsAt(repo.Root(), tree)
	if err != nil {
		t.Fatalf("a listing of %d bytes is not read: %v", listing, err)
	}
	if len(recs) != n || len(recs["itd-160000"]) != 1 {
		t.Fatalf("read %d records, want %d with the last among them", len(recs), n)
	}
}

// TestPastTheLimitBothReadsRefuseAndSayTheLimitIsAbcds: a listing and a disk
// read each take as many record files as the limit, and refuse one more in
// words that say the limit is abcd's own and not a fault in a record.
func TestPastTheLimitBothReadsRefuseAndSayTheLimitIsAbcds(t *testing.T) {
	t.Parallel()
	var listing strings.Builder
	root := t.TempDir()
	dir := filepath.Join(root, ".abcd", "work", "issues", "open")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 3; i++ {
		name := fmt.Sprintf("iss-%d-a-record.md", i)
		fmt.Fprintf(&listing, "100644 blob %040d\t.abcd/work/issues/open/%s\x00", i, name)
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	reads := map[string]func(limit int) (holdings, bool, error){
		"listing": func(limit int) (holdings, bool, error) { return holdingsWithin(listing.String(), nil, limit) },
		"disk":    func(limit int) (holdings, bool, error) { return scanDiskWithin(root, limit) },
	}
	for what, read := range reads {
		if h, _, err := read(3); err != nil || len(h) != 3 {
			t.Errorf("%s: at the limit, read %d records, %v; want 3", what, len(h), err)
		}
		h, _, err := read(2)
		if err == nil || h != nil {
			t.Errorf("%s: past the limit, read %d records, %v; want a refusal and none", what, len(h), err)
			continue
		}
		for _, want := range []string{"more than 2 record files", "abcd's own limit", "not a fault in a record"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: the refusal %q does not say %q", what, err, want)
			}
		}
	}
}
