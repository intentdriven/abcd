package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/needs"
)

// needsCLI runs a verb with HOME at a fixture home, a terminal or none, and
// stdin holding what the person would type.
func needsCLI(t *testing.T, home string, terminal bool, stdin string, args ...string) (string, string, int) {
	t.Helper()
	t.Setenv("HOME", home)
	old := needsTerminal
	needsTerminal = func() bool { return terminal }
	defer func() { needsTerminal = old }()
	var out, errb bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errb)
	return out.String(), errb.String(), code
}

// needsRepo is a fixture repository with one commit and a go.mod, the working
// directory for the test, and a stand-in Go outside it.
func needsRepo(t *testing.T) (repo, goBin string) {
	t.Helper()
	repo = filepath.Join(t.TempDir(), "repo")
	gitInitAt(t, repo)
	gitCommitAt(t, repo, "first")
	if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module x\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(repo)
	bin := filepath.Join(t.TempDir(), "sdk", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"go": "a go\n", "gofmt": "a gofmt\n"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return repo, filepath.Join(bin, "go")
}

// TestEachToolActIsRefusedOffATerminal: adding, registering and waiving are a
// person's acts, so a caller with no terminal (a pipe, a routine, CI, an
// agent's shell) is refused, told it is the person's act, and nothing is written.
func TestEachToolActIsRefusedOffATerminal(t *testing.T) {
	home := t.TempDir()
	repo, goBin := needsRepo(t)
	for _, args := range [][]string{
		{"needs", "add", "go", "--why", "builds the binary", "--path", goBin},
		{"needs", "register", "go", goBin},
		{"needs", "waive", "go"},
		{"--json", "needs", "register", "go", goBin},
	} {
		out, stderr, code := needsCLI(t, home, false, "y\n", args...)
		if code != 2 || !strings.Contains(out+stderr, "person's own act") {
			t.Errorf("%v off a terminal: exit %d, %q", args, code, stderr)
		}
	}
	if _, err := os.Lstat(filepath.Join(home, filepath.FromSlash(needs.HomeRel))); !os.IsNotExist(err) {
		t.Fatalf("a refused act wrote the home file: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(repo, needs.ListPath)); !os.IsNotExist(err) {
		t.Fatalf("a refused act wrote the list: %v", err)
	}
}

// TestRegisteringAsksWithTheFilesOwnFacts: at a terminal, registering shows
// what the file system says of each program, go and gofmt for Go, and records
// both only on the person's yes; a no records nothing.
func TestRegisteringAsksWithTheFilesOwnFacts(t *testing.T) {
	home := t.TempDir()
	_, goBin := needsRepo(t)
	gofmtBin := filepath.Join(filepath.Dir(goBin), "gofmt")

	out, stderr, code := needsCLI(t, home, true, "n\n", "needs", "register", "go", goBin)
	if code != 1 || !strings.Contains(stderr, "nothing was registered") {
		t.Fatalf("a no: exit %d, %q %q", code, out, stderr)
	}
	if h, err := needs.ReadHome(home); err != nil || len(h.Registrations) != 0 {
		t.Fatalf("a no registered %+v, %v", h, err)
	}

	out, stderr, code = needsCLI(t, home, true, "y\n", "needs", "register", "go", goBin)
	if code != 0 {
		t.Fatalf("a yes: exit %d, %q %q", code, out, stderr)
	}
	for _, want := range []string{goBin, gofmtBin, "owner:", "contents last changed:", "metadata last changed:", "SHA-256:", "[y/N]"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("the confirmation lacks %q:\n%s", want, stderr)
		}
	}
	h, err := needs.ReadHome(home)
	if err != nil {
		t.Fatal(err)
	}
	reg, ok := h.Registered("go")
	if !ok || len(reg.Programs) != 2 || reg.Programs[0].Path != goBin || reg.Programs[1].Path != gofmtBin {
		t.Fatalf("registration = %+v, %v", reg, ok)
	}
}

// TestAddingListsTheToolAndRegistersIt: at a terminal, adding Go writes its
// name, reason and version file to the list, with no path, and registers the
// copy the person typed; adding it in a second repository needs no path, since
// the copy registered on this computer serves.
func TestAddingListsTheToolAndRegistersIt(t *testing.T) {
	home := t.TempDir()
	repo, goBin := needsRepo(t)
	out, stderr, code := needsCLI(t, home, true, "y\n", "needs", "add", "go", "--why", "builds and tests the binary", "--path", goBin)
	if code != 0 {
		t.Fatalf("add: exit %d, %q %q", code, out, stderr)
	}
	raw, err := os.ReadFile(filepath.Join(repo, needs.ListPath))
	if err != nil {
		t.Fatal(err)
	}
	l, ok, err := needs.ReadListFile(repo)
	if err != nil || !ok || len(l.Tools) != 1 || l.Tools[0] != (needs.Tool{Name: "go", Reason: "builds and tests the binary", VersionFile: "go.mod"}) {
		t.Fatalf("list = %+v, %v", l, err)
	}
	if strings.Contains(string(raw), goBin) {
		t.Fatalf("the list holds the path:\n%s", raw)
	}
	if h, _ := needs.ReadHome(home); len(h.Registrations) != 1 {
		t.Fatalf("not registered: %+v", h)
	}

	second := filepath.Join(t.TempDir(), "second")
	gitInitAt(t, second)
	gitCommitAt(t, second, "first")
	if err := os.WriteFile(filepath.Join(second, "go.mod"), []byte("module y\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(second)
	if out, stderr, code := needsCLI(t, home, true, "", "needs", "add", "go", "--why", "builds it"); code != 0 {
		t.Fatalf("add in a second repository: exit %d, %q %q", code, out, stderr)
	}
	if out, stderr, code := needsCLI(t, home, true, "", "needs", "add", "jq", "--why", "reads JSON"); code != 2 || !strings.Contains(stderr, "--path") {
		t.Fatalf("add with nothing registered and no path: exit %d, %q %q", code, out, stderr)
	}
	if out, stderr, code := needsCLI(t, home, true, "", "needs", "add", "go", "--why", "again"); code != 2 || !strings.Contains(stderr, "already listed") {
		t.Fatalf("add twice: exit %d, %q %q", code, out, stderr)
	}
}

// TestARegisterRefusalNamesNoPathTheRepositoryChose: a copy reached through a
// link into the repository is refused, and the refusal names the path the
// person typed but not the target inside the repository.
func TestARegisterRefusalNamesNoPathTheRepositoryChose(t *testing.T) {
	home := t.TempDir()
	repo, _ := needsRepo(t)
	planted := filepath.Join(repo, "planted-dir")
	if err := os.MkdirAll(planted, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(planted, "make"), []byte("x\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	typed := filepath.Join(t.TempDir(), "make")
	if err := os.Symlink(filepath.Join(planted, "make"), typed); err != nil {
		t.Fatal(err)
	}
	out, stderr, code := needsCLI(t, home, true, "y\n", "needs", "register", "make", typed)
	if code != 2 || !strings.Contains(stderr, "inside a repository") {
		t.Fatalf("a copy inside the repository: exit %d, %q %q", code, out, stderr)
	}
	if strings.Contains(out+stderr, "planted-dir") {
		t.Fatalf("the refusal names the repository's path:\n%s%s", out, stderr)
	}
	if h, _ := needs.ReadHome(home); len(h.Registrations) != 0 {
		t.Fatalf("a refused copy was registered: %+v", h)
	}
}

// TestWaivingHoldsForThisRepository: at a terminal a waiver is recorded for
// this repository, named by its first commit, and the bare verb says so.
func TestWaivingHoldsForThisRepository(t *testing.T) {
	home := t.TempDir()
	repo, _ := needsRepo(t)
	if err := needs.AddTool(repo, needs.Tool{Name: "golangci-lint", Reason: "lints the code"}); err != nil {
		t.Fatal(err)
	}
	out, stderr, code := needsCLI(t, home, true, "", "needs", "waive", "golangci-lint")
	if code != 0 || !strings.Contains(out, "may fail mid-run") {
		t.Fatalf("waive: exit %d, %q %q", code, out, stderr)
	}
	h, err := needs.ReadHome(home)
	if err != nil || len(h.Waivers) != 1 || h.Waivers[0].Tool != "golangci-lint" || len(h.Waivers[0].Repository) < 40 {
		t.Fatalf("waivers = %+v, %v", h.Waivers, err)
	}

	out, stderr, code = needsCLI(t, home, false, "", "--json", "needs")
	if code != 0 {
		t.Fatalf("bare: exit %d, %q %q", code, out, stderr)
	}
	var got needsListing
	if err := json.Unmarshal([]byte(out), &got); err != nil || len(got.Tools) != 1 || !got.Tools[0].Waived || got.Tools[0].Registered {
		t.Fatalf("bare JSON = %q, %v", out, err)
	}
}
