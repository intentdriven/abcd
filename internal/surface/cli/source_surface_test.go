package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/spf13/cobra"
)

// sourceCheckout stands the process in a fresh repository under a temp HOME, so
// the default corpus (~/.abcd.noindex/sources) is a temp path and never the real one, and
// gives corpus commits a fixture identity.
func sourceCheckout(t *testing.T) (home, repo string) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GIT_AUTHOR_NAME", "Alice Example")
	t.Setenv("GIT_AUTHOR_EMAIL", "alice@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Alice Example")
	t.Setenv("GIT_COMMITTER_EMAIL", "alice@example.com")
	repo = filepath.Join(home, "repo")
	gitInitAt(t, repo)
	writeRel(t, repo, ".gitignore", ".abcd/.work.local/\n")
	gitCmd(t, repo, "add", "-A")
	gitCommit(t, repo, "commit", "-q", "-m", "base")
	t.Chdir(repo)
	return home, repo
}

func runLibrary(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = Run(append([]string{"library"}, args...), &out, &errb)
	return code, out.String(), errb.String()
}

// TestSourceNoCorpusSaysSoOnEveryVerb is AC6 at the front door: with no corpus,
// every corpus verb says so on one line and exits with the distinct no-corpus
// code, and the guard's refresh mode says so and exits 0. Nothing creates the
// corpus. Bare library renders the memory store beside a line about the corpus
// instead (TestBareLibraryRendersBothHalves).
func TestSourceNoCorpusSaysSoOnEveryVerb(t *testing.T) {
	home, _ := sourceCheckout(t)
	for _, args := range [][]string{
		{"ledger", "--list"},
		{"ledger"},
		{"sync-banlist"},
		{"cite-check", "-"},
		{"declassify", "conf2026a"},
		{"add", "--key", "k2026x", "--title", "Some Title", "--public", "--url", "https://example.com/x"},
	} {
		code, stdout, stderr := runLibrary(t, args...)
		if code != 3 {
			t.Errorf("%v: exit %d, want 3\n%s%s", args, code, stdout, stderr)
		}
		if !strings.Contains(stdout+stderr, "no sources corpus") {
			t.Errorf("%v: does not say the corpus is absent\n%s%s", args, stdout, stderr)
		}
		noHomePath(t, home, stdout+stderr)
	}
	code, stdout, stderr := runLibrary(t, "sync-banlist", "--refresh")
	if code != 0 || strings.Count(stdout+stderr, "\n") != 1 || !strings.Contains(stderr, "no sources corpus") {
		t.Fatalf("refresh with no corpus: exit %d\n%s%s", code, stdout, stderr)
	}
	if _, err := os.Stat(abcdhome.Path(home, "sources")); !os.IsNotExist(err) {
		t.Fatal("a verb created the corpus")
	}
}

// TestSourceEndToEnd drives the whole personal cycle through the CLI: init, a
// confidential and a public add, a ledger line, a refused flip, the banlist sync,
// a cite-check that names the key only, declassification, and the flip it opens.
func TestSourceEndToEnd(t *testing.T) {
	home, repo := sourceCheckout(t)
	src := t.TempDir()
	notes := filepath.Join(src, "notes.md")
	if err := os.WriteFile(notes, []byte("the body\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	meta := filepath.Join(src, "meta.json")
	if err := os.WriteFile(meta, []byte(`{"title":"Quiet Harbour Working Notes","aliases":["harbourwatch"]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if code, out, errs := runLibrary(t, "init"); code != 0 {
		t.Fatalf("init: %d %s%s", code, out, errs)
	}
	code, out, errs := runLibrary(t, "add", notes, "--key", "conf2026a", "--meta", meta, "--private", "--json")
	if code != 0 {
		t.Fatalf("add confidential: %d %s%s", code, out, errs)
	}
	if strings.Contains(out+errs, "Harbour") {
		t.Fatalf("add echoes the confidential title:\n%s%s", out, errs)
	}
	if code, out, errs := runLibrary(t, "add", "--key", "survey2026", "--title", "An Open Survey", "--public", "--url", "https://example.com/survey"); code != 0 {
		t.Fatalf("add public: %d %s%s", code, out, errs)
	}
	if code, _, errs := runLibrary(t, "add", notes, "--key", "x2026", "--title", "No Class Given"); code != 2 || !strings.Contains(errs, "class") {
		t.Fatalf("add with no class: %d %s", code, errs)
	}

	code, out, errs = runLibrary(t, "ledger", "--decision", "adr-41", "--claim", "append-only", "--source", "conf2026a", "--influence", "supports", "--json")
	if code != 0 {
		t.Fatalf("ledger: %d %s%s", code, out, errs)
	}
	var line struct {
		Line   int `json:"line"`
		Record struct {
			Repo          string `json:"repo"`
			CitedPublicly bool   `json:"cited_publicly"`
		} `json:"record"`
	}
	if err := json.Unmarshal([]byte(out), &line); err != nil || line.Line != 1 || line.Record.CitedPublicly || len(line.Record.Repo) != 12 {
		t.Fatalf("ledger output: %v %s", err, out)
	}
	if code, out, errs := runLibrary(t, "ledger", "--flip", "1"); code != 2 || !strings.Contains(out+errs, "gate 1") {
		t.Fatalf("flip of an unpermitted line: %d %s%s", code, out, errs)
	}

	if code, out, errs := runLibrary(t, "sync-banlist"); code != 0 || !strings.Contains(out, "1 confidential source") {
		t.Fatalf("sync-banlist: %d %s%s", code, out, errs)
	}
	store, err := os.ReadFile(filepath.Join(repo, ".abcd", ".work.local", "private-names.txt"))
	if err != nil || !strings.Contains(string(store), "sources/conf2026a/title") {
		t.Fatalf("store: %v\n%s", err, store)
	}

	doc := filepath.Join(src, "draft.md")
	if err := os.WriteFile(doc, []byte("We follow the quiet harbour working notes here.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errs = runLibrary(t, "cite-check", doc)
	if code != 1 || !strings.Contains(out, "conf2026a") || strings.Contains(strings.ToLower(out+errs), "harbour") {
		t.Fatalf("cite-check: %d\n%s%s", code, out, errs)
	}
	var stdin bytes.Buffer
	stdin.WriteString("an unrelated sentence\n")
	if code, out, errs := runSourceStdin(t, &stdin, "cite-check", "-"); code != 0 || !strings.Contains(out, "clean") {
		t.Fatalf("cite-check clean: %d %s%s", code, out, errs)
	}

	if code, out, errs := runLibrary(t, "declassify", "conf2026a"); code != 0 {
		t.Fatalf("declassify: %d %s%s", code, out, errs)
	}
	if code, out, errs := runLibrary(t, "sync-banlist", "--refresh"); code != 0 {
		t.Fatalf("refresh: %d %s%s", code, out, errs)
	}
	store, _ = os.ReadFile(filepath.Join(repo, ".abcd", ".work.local", "private-names.txt"))
	if strings.Contains(string(store), "sources/conf2026a") {
		t.Fatalf("declassified key survived the refresh:\n%s", store)
	}
	if code, out, errs := runLibrary(t, "ledger", "--flip", "1"); code != 0 {
		t.Fatalf("flip after declassification: %d %s%s", code, out, errs)
	}
	code, out, errs = runLibrary(t, "--json")
	if code != 0 || !strings.Contains(out, `"present": true`) {
		t.Fatalf("status: %d %s%s", code, out, errs)
	}
	noHomePath(t, home, out+errs)
}

func runSourceStdin(t *testing.T, stdin *bytes.Buffer, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	root := NewRootCommand()
	root.SetArgs(append([]string{"library"}, args...))
	root.SetOut(&out)
	root.SetErr(&errb)
	root.SetIn(stdin)
	err := root.Execute()
	code := 0
	if err != nil {
		code = 1
		if c, ok := err.(interface{ ExitCode() int }); ok {
			code = c.ExitCode()
		}
		errb.WriteString(err.Error())
	}
	return code, out.String(), errb.String()
}

// confidentialCorpus makes the default corpus under the temp HOME and adds one
// confidential source, so a sync has something to project.
func confidentialCorpus(t *testing.T) {
	t.Helper()
	src := t.TempDir()
	notes := filepath.Join(src, "notes.md")
	if err := os.WriteFile(notes, []byte("the body\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	meta := filepath.Join(src, "meta.json")
	if err := os.WriteFile(meta, []byte(`{"title":"Quiet Harbour Working Notes","aliases":["harbourwatch"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := runLibrary(t, "init"); code != 0 {
		t.Fatalf("init: %d %s%s", code, out, errs)
	}
	if code, out, errs := runLibrary(t, "add", notes, "--key", "conf2026a", "--meta", meta, "--private"); code != 0 {
		t.Fatalf("add confidential: %d %s%s", code, out, errs)
	}
}

// TestSourceRefreshNeverCreatesTheStore: the guard's refresh updates a private store
// that already exists and never creates one (iss-2609252007426016). Creating the
// store writes every confidential title into the repository's local tier, which is
// the by-hand sync's act, not a side effect of a commit. The refresh says so on one
// line, exits 0, and leaves no tier behind.
func TestSourceRefreshNeverCreatesTheStore(t *testing.T) {
	home, repo := sourceCheckout(t)
	confidentialCorpus(t)
	code, stdout, stderr := runLibrary(t, "sync-banlist", "--refresh")
	if code != 0 {
		t.Fatalf("refresh with no store: exit %d\n%s%s", code, stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(repo, ".abcd", ".work.local")); !os.IsNotExist(err) {
		t.Fatalf("the refresh created the local tier or the store (%v)", err)
	}
	if strings.Count(stdout+stderr, "\n") != 1 || !strings.Contains(stderr, "abcd library sync-banlist") {
		t.Fatalf("the refresh does not say, on one line, that it created nothing\n%s%s", stdout, stderr)
	}
	noHomePath(t, home, stdout+stderr)

	// The by-hand sync is what creates it, and a refresh then updates it.
	if code, out, errs := runLibrary(t, "sync-banlist"); code != 0 {
		t.Fatalf("by-hand sync: %d %s%s", code, out, errs)
	}
	if code, out, errs := runLibrary(t, "sync-banlist", "--refresh"); code != 0 || !strings.Contains(out, "1 confidential source") {
		t.Fatalf("refresh of an existing store: %d %s%s", code, out, errs)
	}
}

// TestSourceRefreshNamesTheMigrationForALegacyStore: a legacy store is not refreshed,
// and the refresh says so on one line naming the command that migrates it, with exit
// 0 so the guard can relay it without calling it a failure. The by-hand sync refuses
// and names the same command. Neither writes the store.
func TestSourceRefreshNamesTheMigrationForALegacyStore(t *testing.T) {
	_, repo := sourceCheckout(t)
	confidentialCorpus(t)
	legacy := "# notes\nwidgetworks\n"
	writeRel(t, repo, ".abcd/.work.local/private-names.txt", legacy)
	code, stdout, stderr := runLibrary(t, "sync-banlist", "--refresh")
	if code != 0 || strings.Count(stdout+stderr, "\n") != 1 || !strings.Contains(stderr, "abcd banlist migrate") {
		t.Fatalf("refresh over a legacy store: exit %d\n%s%s", code, stdout, stderr)
	}
	code, stdout, stderr = runLibrary(t, "sync-banlist")
	if code != 2 || !strings.Contains(stdout+stderr, "abcd banlist migrate") {
		t.Fatalf("by-hand sync over a legacy store: exit %d\n%s%s", code, stdout, stderr)
	}
	if body, _ := os.ReadFile(filepath.Join(repo, ".abcd", ".work.local", "private-names.txt")); string(body) != legacy {
		t.Fatalf("a legacy store was written:\n%s", body)
	}
}

// TestSourceCiteCheckStatesTheOffsetAsATextOffset (iss-2609252007434356): the
// offset is grep -b's, counted from the start of the scanned text and taken at the
// start of the matched span, which can be the boundary byte before the phrase. A
// finding on line 2 must not read as a column in line 2: the human line says what
// the number counts from, and the JSON carries the same number.
func TestSourceCiteCheckStatesTheOffsetAsATextOffset(t *testing.T) {
	sourceCheckout(t)
	confidentialCorpus(t)
	text := "line one\nsee Quiet Harbour Working Notes\n"
	var stdin bytes.Buffer
	stdin.WriteString(text)
	code, out, errs := runSourceStdin(t, &stdin, "cite-check", "-")
	if code != 1 || !strings.Contains(out, "line 2, at byte 12 of the text") {
		t.Fatalf("cite-check: exit %d\n%s%s", code, out, errs)
	}
	stdin.Reset()
	stdin.WriteString(text)
	code, out, errs = runSourceStdin(t, &stdin, "cite-check", "-", "--json")
	if code != 1 || !strings.Contains(out, `"offset": 12`) {
		t.Fatalf("cite-check --json: exit %d\n%s%s", code, out, errs)
	}
}

// TestReadSourceMetaRefusesContentAfterTheObject: a --meta object followed by
// a stray '}' is refused with the command's own message, its content withheld;
// followed by whitespace it is read.
func TestReadSourceMetaRefusesContentAfterTheObject(t *testing.T) {
	const doc = `{"title":"A paper","keywords":["k"]}`
	read := func(stdin string) (sourceMeta, error) {
		cmd := &cobra.Command{}
		cmd.SetIn(strings.NewReader(stdin))
		return readSourceMeta(cmd, "-")
	}
	if m, err := read(doc + "\n\t "); err != nil || m.Title != "A paper" {
		t.Fatalf("--meta followed by whitespace: %+v, %v; want it read", m, err)
	}
	_, err := read(doc + "}")
	if err == nil || !strings.Contains(err.Error(), "--meta is not a JSON object of") || strings.Contains(err.Error(), "A paper") {
		t.Fatalf("--meta followed by a stray '}': err = %v, want the command's refusal with the content withheld", err)
	}
}
