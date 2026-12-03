package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/release"
)

// TestReserveReleaseNotesTheFreeze is iss-2612022218224985 at the reservation:
// reserving a release notes origin's default branch as the cut's freeze,
// which a renewal keeps and names, and releasing it clears the note.
func TestReserveReleaseNotesTheFreeze(t *testing.T) {
	w := newReserveWorld(t)
	p := w.clone(t, "p", octoMail)
	main := gitCmd(t, p, "rev-parse", "refs/remotes/origin/main")

	code, raw, errOut := reserveRun(t, p, "reserve", "rel-v0.16.0", "--json")
	if code != 0 {
		t.Fatalf("reserving the release: exit %d\n%s%s", code, raw, errOut)
	}
	var got struct {
		Freeze *release.Freeze `json:"freeze"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("--json: %v\n%s", err, raw)
	}
	if got.Freeze == nil || got.Freeze.Release != "v0.16.0" || got.Freeze.Commit != main || got.Freeze.Branch != "refs/remotes/origin/main" {
		t.Fatalf("a release reserved afresh freezes origin/main at %s; got %+v", main, got.Freeze)
	}

	code, out, errOut := reserveRun(t, p, "reserve", "rel-v0.16.0")
	if code != 0 || !strings.Contains(out, "freeze: "+main[:12]+", origin/main as of ") || !strings.Contains(out, "--refreeze <reason>") {
		t.Fatalf("a renewal names the freeze it keeps: exit %d\n%s%s", code, out, errOut)
	}
	if f, ok, err := release.ReadFreeze(p, "v0.16.0"); err != nil || !ok || f.Commit != main {
		t.Fatalf("the freeze is noted in the cutting copy: %+v, %v, %v", f, ok, err)
	}

	// An issue's reservation notes no freeze.
	code, raw, errOut = reserveRun(t, p, "reserve", "iss-5", "--footprint", "a.go", "--json")
	if code != 0 || strings.Contains(raw, `"freeze"`) {
		t.Fatalf("an issue's reservation notes no freeze: exit %d\n%s%s", code, raw, errOut)
	}

	// Releasing the reservation ends the cut and clears its freeze.
	if code, out, errOut := reserveRun(t, p, "reserve", "rel-v0.16.0", "--release"); code != 0 {
		t.Fatalf("releasing the release: exit %d\n%s%s", code, out, errOut)
	}
	if _, ok, err := release.ReadFreeze(p, "v0.16.0"); ok || err != nil {
		t.Fatalf("a released cut keeps no freeze: %v, %v", ok, err)
	}
}

// TestReserveReleaseTakeOverKeepsTheFreezeInItsCopy: a take-over into another
// copy keeps the freeze in the copy that reserved the release and takes none
// of its own, so the cut resumed there is never judged against a later
// default branch than the one it was cut from (dcn-2612030049145636). A
// release that copy then finds already released clears the note it kept.
func TestReserveReleaseTakeOverKeepsTheFreezeInItsCopy(t *testing.T) {
	w := newReserveWorld(t)
	laptop := w.clone(t, "laptop", octoMail)
	cloud := w.clone(t, "cloud", octoMail)

	if code, out, errOut := reserveRun(t, laptop, "reserve", "rel-v0.16.0"); code != 0 {
		t.Fatalf("the laptop's reservation: exit %d\n%s%s", code, out, errOut)
	}
	frozen, ok, err := release.ReadFreeze(laptop, "v0.16.0")
	if err != nil || !ok {
		t.Fatalf("the laptop notes the freeze: %v, %v", ok, err)
	}

	code, raw, errOut := reserveRun(t, cloud, "reserve", "rel-v0.16.0", "--take-over", "--json")
	if code != 0 {
		t.Fatalf("the cloud copy's take-over: exit %d\n%s%s", code, raw, errOut)
	}
	var got struct {
		Act     string          `json:"act"`
		Freeze  *release.Freeze `json:"freeze"`
		Unnoted string          `json:"freeze_unnoted"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("--json: %v\n%s", err, raw)
	}
	if got.Act != "taken_over" || got.Freeze != nil || !strings.Contains(got.Unnoted, "takes none of its own") {
		t.Fatalf("a take-over into another copy takes no freeze of its own and says why; got %+v", got)
	}
	if f, ok, err := release.ReadFreeze(cloud, "v0.16.0"); ok || err != nil {
		t.Fatalf("the cloud copy holds no note after the take-over, got %+v, %v, %v", f, ok, err)
	}
	if f, ok, err := release.ReadFreeze(laptop, "v0.16.0"); err != nil || !ok || f != frozen {
		t.Fatalf("the laptop's freeze stands through the take-over: %+v, %v, %v; want %+v", f, ok, err, frozen)
	}

	if code, out, errOut := reserveRun(t, cloud, "reserve", "rel-v0.16.0", "--release"); code != 0 {
		t.Fatalf("the cloud copy's release: exit %d\n%s%s", code, out, errOut)
	}
	code, raw, errOut = reserveRun(t, laptop, "reserve", "rel-v0.16.0", "--release", "--json")
	if code != 0 || !strings.Contains(raw, "already_released") {
		t.Fatalf("the laptop finds the release already released: exit %d\n%s%s", code, raw, errOut)
	}
	if f, ok, err := release.ReadFreeze(laptop, "v0.16.0"); ok || err != nil {
		t.Fatalf("a release found already released clears the note this copy kept, got %+v, %v, %v", f, ok, err)
	}
}
