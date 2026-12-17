package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/decide"
)

// decideRepo lays out an ADR store already holding the hand-numbered ordinals,
// so the surface test proves the WIRING end to end against the shape a real
// checkout has.
//
// It is a git working tree, not a bare temporary directory: a directory outside
// every repository is no longer a place a decision is minted, because the front
// door resolves the checkout root and refuses when there is none
// (iss-2609091707224329).
func decideRepo(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	root := t.TempDir()
	gitInitAt(t, root)
	root = realPath(t, root)
	abs := filepath.Join(root, filepath.FromSlash(decide.ADRsRelDir), "0058-a-reading-is-commissioned.md")
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "---\nid: adr-58\nslug: a-reading-is-commissioned\nstatus: accepted\n---\n\n# ADR-58: A reading is commissioned\n"
	if err := os.WriteFile(abs, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// TestDecideWiredFromTheCLI is the wiring proof: the verb reaches decide.Create
// from the front door, mints a timestamp id rather than the next ordinal, and
// reports the id and the path in both renders.
func TestDecideWiredFromTheCLI(t *testing.T) {
	repo := decideRepo(t)
	t.Chdir(repo)

	out := runCLI(t, "decide", "--adr", "Decision records mint through the timestamp seam", "--json")
	var res decide.Decision
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("decode result: %v\n%s", err, out)
	}
	if !regexp.MustCompile(`^adr-[0-9]{16}$`).MatchString(res.ID) {
		t.Fatalf("minted id %q is not the timestamp shape", res.ID)
	}
	if res.ID == "adr-59" {
		t.Fatal("the verb allocated the next ordinal instead of stamping the clock")
	}
	// The literal directory, not decide.ADRsRelDir: a check written against the
	// constant follows the constant wherever it moves, so it could never notice
	// the record landing outside the decisions store.
	const wantDir = ".abcd/development/decisions/adrs/"
	if !strings.HasPrefix(res.Path, wantDir) {
		t.Errorf("path = %q, want a record under %s", res.Path, wantDir)
	}
	if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(res.Path))); err != nil {
		t.Errorf("the reported record is not on disk: %v", err)
	}

	// The text render is what a human sees; it must name the id and the path.
	text := string(runCLI(t, "decide", "--adr", "A second decision on the same day"))
	if !strings.Contains(text, "adr-") || !strings.Contains(text, ".abcd/development/decisions/adrs/") {
		t.Errorf("text render is missing the id or the path:\n%s", text)
	}
}

// TestDecideRefusalsExitTwo proves the operand faults reach the operator as a
// diagnostic rather than a written record: no title, and a title with nothing
// slug-able in it.
func TestDecideRefusalsExitTwo(t *testing.T) {
	repo := decideRepo(t)
	t.Chdir(repo)

	for _, tc := range []struct{ name, arg string }{
		{"empty", ""},
		{"no-slugable-characters", "///"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if out, err := runCLIErr(t, "decide", "--adr", tc.arg); err == nil {
				t.Fatalf("decide %q must refuse, got: %s", tc.arg, out)
			}
		})
	}
	entries, err := os.ReadDir(filepath.Join(repo, filepath.FromSlash(decide.ADRsRelDir)))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("a refused decide wrote a record: %d entries in the store", len(entries))
	}
}

// TestDecideAcceptWiredFromTheCLI is iss-2610040758569116 at the front door:
// `abcd decide accept <adr-id>` flips a proposed record to accepted and stamps
// the fixed words the person and the instant, and a second accept is refused at
// exit 2 with nothing written.
func TestDecideAcceptWiredFromTheCLI(t *testing.T) {
	repo := decideRepo(t)
	t.Chdir(repo)
	t.Setenv("GIT_AUTHOR_NAME", "Ada Example")

	var minted decide.Decision
	if err := json.Unmarshal(runCLI(t, "decide", "--adr", "Decisions are accepted through the binary", "--json"), &minted); err != nil {
		t.Fatal(err)
	}
	out := runCLI(t, "decide", "accept", minted.ID, "--json")
	var res decide.Acceptance
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("decode result: %v\n%s", err, out)
	}
	if res.ID != minted.ID || res.Status != "accepted" || res.AcceptedBy != "the person" || res.AcceptedAt == "" {
		t.Fatalf("accept result = %+v", res)
	}
	body, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(minted.Path)))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"\nstatus: accepted\n", "\naccepted_by: \"the person\"\n", "\naccepted_at: " + res.AcceptedAt + "\n"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("record is missing %q:\n%s", want, body)
		}
	}

	var stdout, stderr strings.Builder
	if code := Run([]string{"decide", "accept", minted.ID}, &stdout, &stderr); code != 2 {
		t.Fatalf("a second accept exited %d, want 2\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "accepted") {
		t.Errorf("the refusal does not name the status it found:\n%s", stderr.String())
	}
	again, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(minted.Path)))
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(body) {
		t.Errorf("a refused accept rewrote the record:\nbefore:\n%s\nafter:\n%s", body, again)
	}
}

// TestDecideAcceptNeedsNoAuthorName: accept records the fixed words the person,
// never a git author name, so a checkout with no author name accepts too.
func TestDecideAcceptNeedsNoAuthorName(t *testing.T) {
	repo := decideRepo(t)
	t.Chdir(repo)
	t.Setenv("GIT_AUTHOR_NAME", "")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "absent-gitconfig"))

	var minted decide.Decision
	if err := json.Unmarshal(runCLI(t, "decide", "--adr", "A decision anyone can accept", "--json"), &minted); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	if code := Run([]string{"decide", "accept", minted.ID}, &stdout, &stderr); code != 0 {
		t.Fatalf("accept with no author name exited %d, want 0\nstderr:\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(minted.Path)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "\nstatus: accepted\n") || !strings.Contains(string(body), "\naccepted_by: \"the person\"\n") {
		t.Errorf("the accept did not stamp the fixed words:\n%s", body)
	}
}

// TestDecideNearMissSubverbMintsNothing: once decide has a sub-verb, a typo of
// it must not be filed as a one-word decision title, and the refusal names the
// sub-verb it was near, alone or before an adr id.
func TestDecideNearMissSubverbMintsNothing(t *testing.T) {
	repo := decideRepo(t)
	t.Chdir(repo)
	for _, args := range [][]string{{"decide", "acept"}, {"decide", "acept", "adr-58"}, {"decide", "--adr", "acept", "adr-58"}} {
		var stdout, stderr strings.Builder
		if code := Run(args, &stdout, &stderr); code != 2 {
			t.Fatalf("abcd %s exited %d, want 2\nstdout:\n%s", strings.Join(args, " "), code, stdout.String())
		}
		if args[1] != "--adr" && !strings.Contains(stderr.String(), `did you mean "accept"`) {
			t.Errorf("abcd %s did not name the sub-verb it was near:\n%s", strings.Join(args, " "), stderr.String())
		}
	}
	entries, err := os.ReadDir(filepath.Join(repo, filepath.FromSlash(decide.ADRsRelDir)))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("a mistyped sub-verb minted a record: %d entries in the store", len(entries))
	}
}
