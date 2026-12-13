package dashboard

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/gittest"
)

// fakeToken is a token in a GitHub token's shape, built so no scanner of
// this repository's files finds one in the source.
var fakeToken = "ghp_" + strings.Repeat("A1", 18)

// fixedNow is the clock every fixture's snapshot is built at.
var fixedNow = time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)

// fixture is a project of two checkouts (the main one and a linked
// worktree), another project's checkout beside it, and the person's home.
type fixture struct {
	home       string
	repo       *gittest.Repo
	worktree   string
	rootCommit string
	other      *gittest.Repo
	otherRoot  string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	repo := gittest.NewRepo(t)
	repo.Write("README.md", "this project\n")
	repo.Commit("this project's first commit")
	wt := filepath.Join(t.TempDir(), "lane-wt")
	repo.Git("worktree", "add", "-q", "-b", "side", wt)
	other := gittest.NewRepo(t)
	other.Write("README.md", "another project\n")
	other.Commit("another project's first commit")
	f := &fixture{home: home, repo: repo, worktree: wt, other: other,
		rootCommit: gittest.RootCommit(t, repo.Root()), otherRoot: gittest.RootCommit(t, other.Root())}
	if f.rootCommit == f.otherRoot {
		t.Fatal("the two projects share a root commit")
	}
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := rules.ResetFill(home, ""); err != nil {
		t.Fatalf("laying the fill directory: %v", err)
	}
	return f
}

func (f *fixture) sources() Sources {
	return Sources{Root: f.repo.Root(), Home: f.home, Now: func() time.Time { return fixedNow }}
}

// fill writes a session's fill record.
func (f *fixture) fill(t *testing.T, session string, rec rules.FillRecord) {
	t.Helper()
	if rec.UsedPercentage == nil {
		pct := 40.0
		rec.UsedPercentage = &pct
	}
	if rec.At == "" {
		rec.At = fixedNow.Add(-time.Minute).Format(time.RFC3339)
	}
	if err := rules.WriteFillRecord(f.home, session, rec); err != nil {
		t.Fatal(err)
	}
}

// launchSeq numbers the fixture's launch entries.
var launchSeq int

// launch writes one launch ledger entry, as the ledger keeps one.
func (f *fixture) launch(t *testing.T, entry map[string]any) {
	t.Helper()
	dir := abcdhome.Path(f.home, "agents")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	launchSeq++
	id := fmt.Sprintf("lch-%018d-%08x", 261205090000000000+launchSeq, launchSeq)
	base := map[string]any{"schema_version": 1, "orchestrator": map[string]any{"kind": "session", "id": "s1"},
		"role": "builder", "runner": "claude", "outcome": "finished", "started_at": fixedNow.Add(-time.Hour).Format(time.RFC3339)}
	for k, v := range entry {
		base[k] = v
	}
	data, err := json.Marshal(base)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, id+".json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// preview writes a dry run's report into checkout root.
func preview(t *testing.T, root string, rep launch.PreflightReport) {
	t.Helper()
	rep.Mode = launch.ModePreview
	if _, err := launch.WritePreflightReport(root, rep); err != nil {
		t.Fatal(err)
	}
}

// tile is the tile key names in b.
func tile(t *testing.T, b Board, key string) Tile {
	t.Helper()
	for _, tl := range b.Status.Tiles {
		if tl.Key == key {
			return tl
		}
	}
	t.Fatalf("no %q tile in the status row", key)
	return Tile{}
}

// figureOf is the figure id names on tl.
func figureOf(t *testing.T, tl Tile, id string) Figure {
	t.Helper()
	for _, f := range tl.Figures {
		if f.ID == id {
			return f
		}
	}
	t.Fatalf("the %q tile names no figure %q", tl.Key, id)
	return Figure{}
}

// decodeBoard is the board a snapshot serves, read back as a page reads it.
func decodeBoard(t *testing.T, s *Snapshot) Board {
	t.Helper()
	var b Board
	if err := json.Unmarshal(s.BoardJSON(), &b); err != nil {
		t.Fatalf("the board model is not JSON: %v", err)
	}
	return b
}
