package needs

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/guard"
)

// homeFile is the home file's place under a fixture home.
func homeFile(home string) string { return filepath.Join(home, filepath.FromSlash(HomeRel)) }

// sum is the SHA-256 of a file's bytes, in hex.
func sum(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// goSDK writes a stand-in Go at root/sdk/bin, gofmt beside it with other bytes.
func goSDK(t *testing.T, root string) (goBin, gofmtBin string) {
	t.Helper()
	bin := tree(t, root, "sdk", "bin")
	goBin = program(t, bin, "go")
	gofmtBin = filepath.Join(bin, "gofmt")
	if err := os.WriteFile(gofmtBin, []byte("not run either\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return goBin, gofmtBin
}

// TestRegisteringGoRecordsGofmtBesideIt: a registration of Go records go and
// the gofmt beside it, each with its own fingerprint; any other tool records
// its one file. What is recorded lives in the person's home and is read back.
func TestRegisteringGoRecordsGofmtBesideIt(t *testing.T) {
	home, root := t.TempDir(), t.TempDir()
	goBin, gofmtBin := goSDK(t, root)
	facts, err := Examine(Rule{}, "go", goBin)
	if err != nil {
		t.Fatalf("examine go: %v", err)
	}
	if len(facts) != 2 || facts[0].Name != "go" || facts[1].Name != "gofmt" {
		t.Fatalf("facts = %+v, want go and gofmt", facts)
	}
	if facts[0].SHA256 != sum(t, goBin) || facts[1].SHA256 != sum(t, gofmtBin) || facts[0].SHA256 == facts[1].SHA256 {
		t.Fatalf("fingerprints = %s, %s; want each file's own", facts[0].SHA256, facts[1].SHA256)
	}
	at := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	if err := Register(home, Rule{}, "go", facts, at); err != nil {
		t.Fatalf("register: %v", err)
	}
	h, err := ReadHome(home)
	if err != nil {
		t.Fatalf("read the home file: %v", err)
	}
	reg, ok := h.Registered("go")
	if !ok || len(reg.Programs) != 2 || reg.Programs[1].Path != gofmtBin || reg.Programs[1].SHA256 != sum(t, gofmtBin) || !reg.RegisteredAt.Equal(at) {
		t.Fatalf("registration = %+v, %v", reg, ok)
	}

	makeBin := program(t, tree(t, root, "tools"), "make")
	facts, err = Examine(Rule{}, "make", makeBin)
	if err != nil || len(facts) != 1 || facts[0].Path != makeBin {
		t.Fatalf("examine make: %+v, %v", facts, err)
	}
	if err := Register(home, Rule{}, "make", facts, at); err != nil {
		t.Fatalf("register make: %v", err)
	}
	h, _ = ReadHome(home)
	if _, ok := h.Registered("go"); !ok {
		t.Fatalf("registering make lost go: %+v", h)
	}
	if fi, err := os.Stat(homeFile(home)); err != nil || fi.Mode().Perm() != abcdhome.FileMode {
		t.Fatalf("the home file: %v, %v", fi, err)
	}
}

// TestGoWithNoGofmtBesideItIsRefused: both programs are judged, so a Go whose
// gofmt is missing or refused is not registered by half.
func TestGoWithNoGofmtBesideItIsRefused(t *testing.T) {
	bin := tree(t, t.TempDir(), "bin")
	goBin := program(t, bin, "go")
	_, err := Examine(Rule{}, "go", goBin)
	refusedAs(t, err, Unresolved, "")
	var r *Refusal
	if errors.As(err, &r) && !strings.Contains(r.Said(goBin), "gofmt") {
		t.Errorf("Said(%q) = %q; it does not name gofmt, the program refused", goBin, r.Said(goBin))
	}
}

// TestAChangedFileIsNotRegistered: what is recorded is what the person was
// shown; a file that changed after it was shown is refused and nothing is
// written.
func TestAChangedFileIsNotRegistered(t *testing.T) {
	home := t.TempDir()
	makeBin := program(t, tree(t, t.TempDir(), "bin"), "make")
	facts, err := Examine(Rule{}, "make", makeBin)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(makeBin, []byte("other bytes\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Register(home, Rule{}, "make", facts, time.Now()); !errors.Is(err, ErrChanged) {
		t.Fatalf("register a changed file: %v, want ErrChanged", err)
	}
	if _, err := os.Lstat(homeFile(home)); !os.IsNotExist(err) {
		t.Fatalf("a refused registration wrote the home file: %v", err)
	}
}

// TestTheConfirmationCarriesTheFilesOwnFacts: what a person is asked to
// confirm is read from the file: its path, its owner, when its contents and
// when its metadata last changed, and where each link on its way points.
func TestTheConfirmationCarriesTheFilesOwnFacts(t *testing.T) {
	root := t.TempDir()
	target := program(t, tree(t, root, "sdk"), "make")
	modified := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(target, modified, modified); err != nil {
		t.Fatal(err)
	}
	p := link(t, target, filepath.Join(tree(t, root, "bin"), "make"))
	facts, err := Examine(Rule{}, "make", p)
	if err != nil {
		t.Fatal(err)
	}
	f := facts[0]
	real, _ := filepath.EvalSymlinks(target)
	if f.Path != p || f.Target != real || len(f.Links) != 1 || !sameEntry(f.Links[0], target) {
		t.Fatalf("fact = %+v, want %q pointing at %q", f, p, target)
	}
	if f.Owner == "" || !f.Modified.Equal(modified) || f.Changed.IsZero() {
		t.Fatalf("fact = %+v; want an owner, the contents' time %v and the metadata's", f, modified)
	}
	lines := strings.Join(f.Lines(), "\n")
	for _, want := range []string{p, target, f.Owner, "2026-01-02"} {
		if !strings.Contains(lines, want) {
			t.Fatalf("the confirmation %q lacks %q", lines, want)
		}
	}
}

// TestTheHomeFileIsReadOnlyAsThisAccountsOwn: the home file is read under the
// ownership test rules.json is: absent reads as nothing registered; a file
// others can write, a link or a directory fails loudly.
func TestTheHomeFileIsReadOnlyAsThisAccountsOwn(t *testing.T) {
	home := t.TempDir()
	if h, err := ReadHome(home); err != nil || len(h.Registrations) != 0 || len(h.Waivers) != 0 {
		t.Fatalf("no home file: %+v, %v", h, err)
	}
	if err := os.MkdirAll(filepath.Dir(homeFile(home)), abcdhome.DirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(homeFile(home), []byte(`{"schema_version":1,"registrations":[],"waivers":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadHome(home); err != nil {
		t.Fatalf("this account's own file: %v", err)
	}
	chmod(t, homeFile(home), 0o666)
	if _, err := ReadHome(home); err == nil {
		t.Fatal("a home file others can write was read")
	}
	chmod(t, homeFile(home), 0o600)

	elsewhere := filepath.Join(t.TempDir(), "needs.json")
	if err := os.Rename(homeFile(home), elsewhere); err != nil {
		t.Fatal(err)
	}
	link(t, elsewhere, homeFile(home))
	if _, err := ReadHome(home); err == nil {
		t.Fatal("a home file that is a link was read")
	}

	for name, doc := range map[string]string{
		"an unknown field":    `{"schema_version":1,"registrations":[],"waivers":[],"search":["/opt"]}`,
		"a relative path":     `{"schema_version":1,"registrations":[{"tool":"make","programs":[{"name":"make","path":"bin/make","target":"/x/make","sha256":"` + strings.Repeat("0", 64) + `"}],"registered_at":"2026-12-11T00:00:00Z"}],"waivers":[]}`,
		"a reserved tool":     `{"schema_version":1,"registrations":[{"tool":"bash","programs":[{"name":"bash","path":"/bin/bash","target":"/bin/bash","sha256":"` + strings.Repeat("0", 64) + `"}],"registered_at":"2026-12-11T00:00:00Z"}],"waivers":[]}`,
		"a short fingerprint": `{"schema_version":1,"registrations":[{"tool":"make","programs":[{"name":"make","path":"/x/make","target":"/x/make","sha256":"00"}],"registered_at":"2026-12-11T00:00:00Z"}],"waivers":[]}`,
		"a stray program":     `{"schema_version":1,"registrations":[{"tool":"make","programs":[{"name":"sh","path":"/x/sh","target":"/x/sh","sha256":"` + strings.Repeat("0", 64) + `"}],"registered_at":"2026-12-11T00:00:00Z"}],"waivers":[]}`,
		"a bad repository":    `{"schema_version":1,"registrations":[],"waivers":[{"tool":"make","repository":"main","waived_at":"2026-12-11T00:00:00Z"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			_ = os.Remove(homeFile(home))
			if err := os.WriteFile(homeFile(home), []byte(doc), 0o600); err != nil {
				t.Fatal(err)
			}
			if h, err := ReadHome(home); err == nil {
				t.Fatalf("read as %+v; want it refused", h)
			}
		})
	}
}

// TestAWaiverHoldsForOneToolAndOneRepository: a waiver is recorded in the
// person's home for one tool and one repository, named by its first commit.
func TestAWaiverHoldsForOneToolAndOneRepository(t *testing.T) {
	home := t.TempDir()
	repo, other := strings.Repeat("a", 40), strings.Repeat("b", 40)
	if err := Waive(home, "golangci-lint", repo, time.Now()); err != nil {
		t.Fatalf("waive: %v", err)
	}
	if err := Waive(home, "golangci-lint", repo, time.Now()); err != nil {
		t.Fatalf("waive again: %v", err)
	}
	h, err := ReadHome(home)
	if err != nil {
		t.Fatal(err)
	}
	if !h.Waived("golangci-lint", repo) || h.Waived("golangci-lint", other) || h.Waived("make", repo) || len(h.Waivers) != 1 {
		t.Fatalf("waivers = %+v", h.Waivers)
	}
	if err := Waive(home, "bash", repo, time.Now()); !errors.Is(err, ErrReserved) {
		t.Fatalf("waive a reserved name: %v", err)
	}
	if err := Waive(home, "make", "", time.Now()); err == nil {
		t.Fatal("a waiver with no repository was recorded")
	}
}

// TestAddingWritesTheNameAndReasonAndNoPath: adding a tool writes the
// committed list's three fields and nothing that says where a copy lives; a
// tool already listed is refused.
func TestAddingWritesTheNameAndReasonAndNoPath(t *testing.T) {
	repo := t.TempDir()
	if err := AddTool(repo, Tool{Name: "go", Reason: "builds the binary", VersionFile: "go.mod"}); err != nil {
		t.Fatalf("add go: %v", err)
	}
	if err := AddTool(repo, Tool{Name: "make", Reason: "runs the gates"}); err != nil {
		t.Fatalf("add make: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(repo, ListPath))
	if err != nil {
		t.Fatal(err)
	}
	l, err := parseList(raw)
	if err != nil || len(l.Tools) != 2 || l.Tools[0] != (Tool{Name: "go", Reason: "builds the binary", VersionFile: "go.mod"}) || l.Tools[1].Name != "make" {
		t.Fatalf("list = %+v, %v\n%s", l, err, raw)
	}
	if strings.Contains(string(raw), "/") {
		t.Fatalf("the list holds a path:\n%s", raw)
	}
	if err := AddTool(repo, Tool{Name: "make", Reason: "again"}); !errors.Is(err, ErrListed) {
		t.Fatalf("add make twice: %v, want ErrListed", err)
	}
	for name, tool := range map[string]Tool{
		"a reserved name":    {Name: "node", Reason: "runs the harness"},
		"a path in a reason": {Name: "jq", Reason: "found at /opt/jq"},
		"a wrong file":       {Name: "jq", Reason: "reads JSON", VersionFile: "go.mod"},
	} {
		if err := AddTool(repo, tool); err == nil {
			t.Errorf("%s: added", name)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(repo, ListPath)); string(got) != string(raw) {
		t.Fatalf("a refused add changed the list:\n%s", got)
	}
}

// TestTheTreesAreTheCheckoutsAndTheStore: a registered copy may lie in none
// of the repository the act runs from, its main checkout, any linked worktree
// (read from the files git keeps, without running git) and the worktree store.
func TestTheTreesAreTheCheckoutsAndTheStore(t *testing.T) {
	home, base := t.TempDir(), t.TempDir()
	main := tree(t, base, "main")
	common := tree(t, main, ".git")
	linked := tree(t, base, "linked")
	admin := tree(t, common, "worktrees", "linked")
	if err := os.WriteFile(filepath.Join(admin, "gitdir"), []byte(filepath.Join(linked, ".git")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(admin, "commondir"), []byte("../..\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(linked, ".git"), []byte("gitdir: "+admin+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, from := range []string{main, linked} {
		got := Trees(from, home)
		for _, want := range []string{main, linked, abcdhome.Path(home, "worktrees")} {
			found := false
			for _, g := range got {
				found = found || g == want
			}
			if !found {
				t.Errorf("Trees(%q) = %v, lacks %q", from, got, want)
			}
		}
	}
	if got := Trees("", home); len(got) != 1 || got[0] != abcdhome.Path(home, "worktrees") {
		t.Errorf("Trees outside a repository = %v, want the store alone", got)
	}
}

// TestARefusalIsSaidWithoutAPathThePersonDidNotType: a refusal names the path
// the person typed, or a directory above it, and never a link's target or
// another path on the way, which may be one a repository chose.
func TestARefusalIsSaidWithoutAPathThePersonDidNotType(t *testing.T) {
	typed := "/home/x/bin/go"
	for _, c := range []struct {
		r     Refusal
		named bool
	}{
		{Refusal{Kind: Writable, Path: typed}, true},
		{Refusal{Kind: Writable, Path: "/home/x/bin"}, true},
		{Refusal{Kind: Inside, Path: "/home/x/repo/evil/go"}, false},
		{Refusal{Kind: ForeignOwner, Path: "/opt/planted ~ $HOME/go"}, false},
	} {
		got := c.r.Said(typed)
		if strings.Contains(got, c.r.Path) != c.named {
			t.Errorf("Said(%+v) = %q; naming the path: want %v", c.r, got, c.named)
		}
		if !strings.Contains(got, c.r.Kind.String()) {
			t.Errorf("Said(%+v) = %q; it names no kind of refusal", c.r, got)
		}
	}
}

// TestTheGuardHoldsTheHomeFile: the guard refuses a file tool's write of the
// file this package reads as the person's registrations and waivers, by name;
// it cannot import this package, so this holds the two names together.
func TestTheGuardHoldsTheHomeFile(t *testing.T) {
	if p := homeFile("/home/x"); !guard.NeedsStorePath(p) {
		t.Errorf("guard.NeedsStorePath(%q) = false; ReadHome reads that file", p)
	}
}
