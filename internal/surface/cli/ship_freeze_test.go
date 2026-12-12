package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/release"
	"github.com/intentdriven/abcd/internal/gittest"
)

// The cut's freeze (iss-2612022218224985): the v0.18.0 cut set for 01:00
// waited until 04:07 for two pull requests. `abcd reserve rel-<tag>` notes
// origin's default branch as the freeze, and `abcd launch ship` cuts from it.

// frozenShipRepo is a ship-ready clone whose origin's default branch, as last
// fetched, is its HEAD, with the freeze of v0.4.1 noted there three hours
// ago, as `abcd reserve rel-v0.4.1` notes it. It returns the freeze commit.
func frozenShipRepo(t *testing.T) (*gittest.Repo, string) {
	t.Helper()
	r := shipReadyRepo(t)
	frozen := r.Git("rev-parse", "HEAD")
	r.Git("update-ref", "refs/remotes/origin/main", frozen)
	r.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	if err := os.WriteFile(filepath.Join(r.Root(), ".git", "info", "exclude"), []byte(".abcd/.work.local/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := release.NoteFreeze(r.Root(), "v0.4.1", time.Now().Add(-3*time.Hour)); err != nil {
		t.Fatal(err)
	}
	return r, frozen
}

// shipOutput is a run's stdout and its error's message.
func shipOutput(out []byte, err error) string {
	if err != nil {
		return string(out) + err.Error()
	}
	return string(out)
}

func TestLaunchShipRefusesACutPastItsFreeze(t *testing.T) {
	r, frozen := frozenShipRepo(t)
	// A docs pull request merges after the freeze, and the cut takes it.
	r.Write("docs/late.md", "late\n")
	r.Commit("a docs pull request merged after the freeze")
	later := r.Git("rev-parse", "HEAD")
	r.Git("update-ref", "refs/remotes/origin/main", later)
	before, err := os.ReadFile(filepath.Join(r.Root(), "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")

	for _, args := range [][]string{
		{"launch", "ship", "--changelog-json", payload},
		{"launch", "ship", "--changelog-json", payload, "--dry-run"},
	} {
		out, err := shipIn(t, r, args...)
		text := shipOutput(out, err)
		if code := exitCodeOf(err); code != 2 {
			t.Fatalf("%v: exit = %d, want 2 for a cut past its freeze\n%s", args, code, text)
		}
		for _, want := range []string{"not on its freeze", frozen[:12], later[:12], "--refreeze <reason>", "nothing was written"} {
			if !strings.Contains(text, want) {
				t.Errorf("%v: the refusal does not name %q:\n%s", args, want, text)
			}
		}
		if after, _ := os.ReadFile(filepath.Join(r.Root(), "CHANGELOG.md")); string(after) != string(before) {
			t.Fatalf("%v: a refused cut wrote the changelog", args)
		}
	}

	reason := "the two docs fixes the cut must carry"
	out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload, "--refreeze", reason, "--json")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("--refreeze: exit = %d, want 0\n%s", code, shipOutput(out, err))
	}
	var got struct {
		Written bool                 `json:"written"`
		Freeze  *release.FreezeCheck `json:"freeze"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("--json: %v\n%s", err, out)
	}
	if !got.Written || got.Freeze == nil || got.Freeze.Held || got.Freeze.Refreeze != reason ||
		got.Freeze.Base != later || got.Freeze.Later != 1 || got.Freeze.Freeze.Commit != frozen || got.Freeze.WaitedSeconds < 3*3600 {
		t.Errorf("a refrozen cut reports its freeze, its later base and the reason; got %+v", got.Freeze)
	}
}

// TestLaunchShipJudgesTheFreezeOfTheTagTheCutDerives: the freeze is judged
// for the release the cut derives, whatever the payload's bytes look like.
// A payload with a stray `}` after its document is refused at the freeze,
// with nothing written, as a clean one is.
func TestLaunchShipJudgesTheFreezeOfTheTagTheCutDerives(t *testing.T) {
	r, frozen := frozenShipRepo(t)
	r.Write("docs/late.md", "late\n")
	r.Commit("a docs pull request merged after the freeze")
	later := r.Git("rev-parse", "HEAD")
	r.Git("update-ref", "refs/remotes/origin/main", later)
	before, err := os.ReadFile(filepath.Join(r.Root(), "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	clean, err := os.ReadFile(composedPayload(t, t.TempDir(), "v0.4.1", "itd-73"))
	if err != nil {
		t.Fatal(err)
	}
	payload := filepath.Join(t.TempDir(), "payload.json")
	if err := os.WriteFile(payload, append(clean, '}'), 0o600); err != nil {
		t.Fatal(err)
	}

	out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload)
	text := shipOutput(out, err)
	if code := exitCodeOf(err); code != 2 {
		t.Fatalf("exit = %d, want 2 for a cut past its freeze\n%s", code, text)
	}
	for _, want := range []string{"not on its freeze", frozen[:12], later[:12], "nothing was written"} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal does not name %q:\n%s", want, text)
		}
	}
	if after, _ := os.ReadFile(filepath.Join(r.Root(), "CHANGELOG.md")); string(after) != string(before) {
		t.Fatalf("a refused cut wrote the changelog")
	}
}

func TestLaunchShipNamesTheFreezeItCutsFrom(t *testing.T) {
	r, frozen := frozenShipRepo(t)
	// A fix on the release branch moves no base.
	r.Git("switch", "-q", "-c", "release")
	r.Write("docs/fix.md", "a fix\n")
	r.Commit("a fix on the release branch")

	out, err := shipIn(t, r, "launch", "ship")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("emit: exit = %d\n%s", code, shipOutput(out, err))
	}
	if want := "freeze:     " + frozen[:12] + ", origin/main when rel-v0.4.1 was reserved at "; !strings.Contains(string(out), want) ||
		!strings.Contains(string(out), "Z, 3h") || !strings.Contains(string(out), "the cut's base is the freeze") {
		t.Errorf("the emit step names the freeze, the wait since it and that the cut holds it:\n%s", out)
	}

	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
	out, err = shipIn(t, r, "launch", "ship", "--changelog-json", payload)
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("ingest: exit = %d\n%s", code, shipOutput(out, err))
	}
	if !strings.Contains(string(out), "freeze:     "+frozen[:12]) {
		t.Errorf("the roll names the freeze it cut from:\n%s", out)
	}
}

// TestLaunchShipNamesTheBranchsCommitItJudgedAgainst: nothing in the cut
// fetches, so the emit and the roll's refusal name the commit the freeze's
// branch held as this copy last fetched it (`tip` in --json), and the refusal
// names a fetch as a way past a stale read (dcn-2612030049145636).
func TestLaunchShipNamesTheBranchsCommitItJudgedAgainst(t *testing.T) {
	r, frozen := frozenShipRepo(t)
	r.Git("switch", "-q", "-c", "release")
	r.Write("docs/fix.md", "a fix\n")
	r.Commit("a fix on the release branch")

	out, err := shipIn(t, r, "launch", "ship")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("emit: exit = %d\n%s", code, shipOutput(out, err))
	}
	if want := "judged against origin/main at " + frozen[:12] + ", as this copy last fetched it"; !strings.Contains(string(out), want) {
		t.Errorf("the emit does not name the commit it judged against (%q):\n%s", want, out)
	}
	out, err = shipIn(t, r, "launch", "ship", "--json")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("emit --json: exit = %d\n%s", code, shipOutput(out, err))
	}
	var got struct {
		Freeze *release.FreezeCheck `json:"freeze"`
	}
	if err := json.Unmarshal(out, &got); err != nil || got.Freeze == nil || got.Freeze.Tip != frozen {
		t.Errorf("--json carries the commit judged against as tip %s; got %+v, %v\n%s", frozen, got.Freeze, err, out)
	}

	// The default branch moves, the cut takes it, and the refusal names the
	// commit it judged against and a fetch.
	r.Git("switch", "-q", "-")
	r.Write("docs/late.md", "late\n")
	r.Commit("a docs pull request merged after the freeze")
	later := r.Git("rev-parse", "HEAD")
	r.Git("update-ref", "refs/remotes/origin/main", later)
	r.Git("switch", "-q", "release")
	r.Git("merge", "--no-edit", "-q", later)
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
	out, err = shipIn(t, r, "launch", "ship", "--changelog-json", payload)
	text := shipOutput(out, err)
	if code := exitCodeOf(err); code != 2 {
		t.Fatalf("exit = %d, want 2 for a cut past its freeze\n%s", code, text)
	}
	for _, want := range []string{"judged against origin/main at " + later[:12], "fetch origin first"} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal does not name %q:\n%s", want, text)
		}
	}
}

// A copy that holds no freeze for the release says so, in the render and in
// --json, at the emit and at the roll, and judges the cut against none.
func TestLaunchShipSaysWhenNoFreezeIsRecorded(t *testing.T) {
	r := shipReadyRepo(t)
	const want = "no freeze is recorded in this copy for rel-v0.4.1"

	out, err := shipIn(t, r, "launch", "ship")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("emit: exit = %d\n%s", code, shipOutput(out, err))
	}
	if !strings.Contains(string(out), "freeze:     NONE RECORDED: "+want) {
		t.Errorf("the emit says no freeze is recorded in this copy:\n%s", out)
	}

	var got struct {
		Written    bool   `json:"written"`
		Unrecorded string `json:"freeze_unrecorded"`
	}
	out, err = shipIn(t, r, "launch", "ship", "--json")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("emit --json: exit = %d\n%s", code, shipOutput(out, err))
	}
	if err := json.Unmarshal(out, &got); err != nil || !strings.Contains(got.Unrecorded, want) {
		t.Errorf("the emit's --json says no freeze is recorded (freeze_unrecorded), got %+v, %v\n%s", got, err, out)
	}

	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
	out, err = shipIn(t, r, "launch", "ship", "--changelog-json", payload, "--json")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("roll: exit = %d, want 0: a copy with no freeze cuts\n%s", code, shipOutput(out, err))
	}
	got.Unrecorded = ""
	if err := json.Unmarshal(out, &got); err != nil || !got.Written || !strings.Contains(got.Unrecorded, want) {
		t.Errorf("the roll's --json says no freeze is recorded (freeze_unrecorded), got %+v, %v\n%s", got, err, out)
	}
}

// A noted freeze that cannot be judged refuses the roll, naming the way past
// it, and --refreeze <reason> is that way: the report carries the reason
// beside why the freeze was not judged (dcn-2612030049215303).
func TestLaunchShipNamesTheWayPastAFreezeItCannotJudge(t *testing.T) {
	r, _ := frozenShipRepo(t)
	// The branch the freeze names no longer resolves in this clone.
	r.Git("symbolic-ref", "--delete", "refs/remotes/origin/HEAD")
	r.Git("update-ref", "-d", "refs/remotes/origin/main")
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")

	out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload)
	text := shipOutput(out, err)
	if code := exitCodeOf(err); code != 2 {
		t.Fatalf("exit = %d, want 2 for a freeze that cannot be judged\n%s", code, text)
	}
	for _, want := range []string{"cannot be judged", "--refreeze <reason>", "fetch origin", "nothing was written",
		"takes a new freeze at the default branch as it stands then", "drops the old one with no reason recorded"} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal does not name %q:\n%s", want, text)
		}
	}

	reason := "origin's tracking ref was pruned; the cut is on the freeze"
	out, err = shipIn(t, r, "launch", "ship", "--changelog-json", payload, "--refreeze", reason, "--json")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("--refreeze past a freeze that cannot be judged: exit = %d, want 0\n%s", code, shipOutput(out, err))
	}
	var got struct {
		Written  bool   `json:"written"`
		Unjudged string `json:"freeze_unjudged"`
		Refreeze string `json:"refreeze"`
	}
	if err := json.Unmarshal(out, &got); err != nil || !got.Written || got.Unjudged == "" || got.Refreeze != reason {
		t.Errorf("the report carries why the freeze was not judged and the reason, got %+v, %v\n%s", got, err, out)
	}
}

// The flag's usage names its value as a string: a backquoted word in it would
// stand in for the value's name and drop out of the prose.
func TestLaunchShipRefreezeUsageRendersAStringPlaceholder(t *testing.T) {
	out, err := runCLIErr(t, "explain", "launch", "ship")
	if err != nil {
		t.Fatalf("explain launch ship: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "--refreeze <string>") {
		t.Errorf("explain launch ship renders no `--refreeze <string>` placeholder:\n%s", out)
	}
}

func TestLaunchShipRefreezeNeedsAPayloadAndAReason(t *testing.T) {
	r, _ := frozenShipRepo(t)
	for _, args := range [][]string{
		{"launch", "ship", "--refreeze", "a reason"},
		{"launch", "ship", "--changelog-json", composedPayload(t, t.TempDir(), "v0.4.1", "itd-73"), "--refreeze", " "},
	} {
		out, err := shipIn(t, r, args...)
		if code := exitCodeOf(err); code != 2 || !strings.Contains(shipOutput(out, err), "--refreeze") {
			t.Errorf("%v: exit = %d, want 2 naming --refreeze\n%s", args, code, shipOutput(out, err))
		}
	}
}
