package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	if code != 0 || !strings.Contains(out, "freeze: "+main[:12]+", origin/main, kept, noted at ") || !strings.Contains(out, "--refreeze <reason>") {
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

// TestReserveReleaseSaysWhetherItsFreezeWasNotedNowOrKept: a freeze the
// reservation takes reads as noted now; one already in this copy, left by an
// earlier act, reads as kept with the time it was noted, in the render and in
// --json, whether the act is a fresh reservation or a renewal.
func TestReserveReleaseSaysWhetherItsFreezeWasNotedNowOrKept(t *testing.T) {
	w := newReserveWorld(t)
	p := w.clone(t, "p", octoMail)
	main := gitCmd(t, p, "rev-parse", "refs/remotes/origin/main")

	code, out, errOut := reserveRun(t, p, "reserve", "rel-v0.16.0")
	if code != 0 || !strings.Contains(out, "freeze: "+main[:12]+", origin/main, noted now, at ") {
		t.Fatalf("a freeze taken by this reservation reads as noted now: exit %d\n%s%s", code, out, errOut)
	}
	if code, out, errOut := reserveRun(t, p, "reserve", "rel-v0.16.0", "--release"); code != 0 {
		t.Fatalf("releasing the release: exit %d\n%s%s", code, out, errOut)
	}

	// A note an earlier act left in this copy stands through a fresh
	// reservation, which says it kept it.
	const at = "2026-12-01T01:00:00Z"
	note := filepath.Join(p, filepath.FromSlash(release.FreezeNotePath("v0.16.0")))
	if err := os.MkdirAll(filepath.Dir(note), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(note, []byte(`{"release":"v0.16.0","commit":"`+main+`","branch":"refs/remotes/origin/main","at":"`+at+`"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, raw, errOut := reserveRun(t, p, "reserve", "rel-v0.16.0", "--json")
	if code != 0 {
		t.Fatalf("reserving the release again: exit %d\n%s%s", code, raw, errOut)
	}
	var got struct {
		Act    string          `json:"act"`
		Freeze *release.Freeze `json:"freeze"`
		Kept   bool            `json:"freeze_kept"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("--json: %v\n%s", err, raw)
	}
	if got.Act != "reserved" || got.Freeze == nil || got.Freeze.At.Format(time.RFC3339) != at || !got.Kept {
		t.Fatalf("a fresh reservation over a note this copy holds keeps it and says so; got %+v\n%s", got, raw)
	}
	code, out, errOut = reserveRun(t, p, "reserve", "rel-v0.16.0")
	if code != 0 || !strings.Contains(out, "freeze: "+main[:12]+", origin/main, kept, noted at "+at) {
		t.Fatalf("a renewal names the freeze it keeps and when it was noted: exit %d\n%s%s", code, out, errOut)
	}
}

// TestReserveReleaseRenewalWithNoNoteNamesTheWayToAFreshFreeze: a renewal in
// a copy that holds no note cannot tell whether this copy reserved the
// release or took it over, since a take-over stamps the copy too, so it names
// both ways on: the note of the copy that first reserved it, copied here, and
// a release and a new reservation, which takes a new freeze and drops the old.
func TestReserveReleaseRenewalWithNoNoteNamesTheWayToAFreshFreeze(t *testing.T) {
	w := newReserveWorld(t)
	p := w.clone(t, "p", octoMail)
	if code, out, errOut := reserveRun(t, p, "reserve", "rel-v0.16.0"); code != 0 {
		t.Fatalf("reserving the release: exit %d\n%s%s", code, out, errOut)
	}
	if err := release.ForgetFreeze(p, "v0.16.0"); err != nil {
		t.Fatal(err)
	}

	code, raw, errOut := reserveRun(t, p, "reserve", "rel-v0.16.0", "--json")
	if code != 0 {
		t.Fatalf("the renewal: exit %d\n%s%s", code, raw, errOut)
	}
	var got struct {
		Act     string          `json:"act"`
		Freeze  *release.Freeze `json:"freeze"`
		Unnoted string          `json:"freeze_unnoted"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("--json: %v\n%s", err, raw)
	}
	if got.Act != "renewed" || got.Freeze != nil {
		t.Fatalf("a renewal in a copy with no note keeps no freeze; got %+v", got)
	}
	for _, want := range []string{"abcd reserve rel-v0.16.0 --release", "reserving it again", "takes a new freeze", "drops the old one"} {
		if !strings.Contains(got.Unnoted, want) {
			t.Errorf("the renewal does not name %q as the way to a fresh freeze and what it costs: %q", want, got.Unnoted)
		}
	}
}

// TestReserveReleaseSaysTheRollRefusesANoteItCannotRead: a renewal that finds
// a note it cannot read warns that `abcd launch ship` refuses to roll the cut
// until --refreeze says why, which is what the roll does with a freeze it
// cannot judge, and never that the cut is judged against no freeze.
func TestReserveReleaseSaysTheRollRefusesANoteItCannotRead(t *testing.T) {
	w := newReserveWorld(t)
	p := w.clone(t, "p", octoMail)
	if code, out, errOut := reserveRun(t, p, "reserve", "rel-v0.16.0"); code != 0 {
		t.Fatalf("reserving the release: exit %d\n%s%s", code, out, errOut)
	}
	note := filepath.Join(p, filepath.FromSlash(release.FreezeNotePath("v0.16.0")))
	if err := os.WriteFile(note, []byte("not a freeze\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	code, out, errOut := reserveRun(t, p, "reserve", "rel-v0.16.0")
	if code != 0 {
		t.Fatalf("the renewal: exit %d\n%s%s", code, out, errOut)
	}
	for _, want := range []string{"cannot be read", "refuses to roll the cut (exit 2, nothing written) until --refreeze <reason>"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("the renewal's warning does not say %q:\n%s", want, errOut)
		}
	}
	if strings.Contains(errOut, "judges the cut against none") {
		t.Errorf("the renewal's warning says the cut is judged against no freeze, but the roll refuses a note it cannot read:\n%s", errOut)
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

	// The take-over stamped the cloud copy on the reservation, so its next
	// reservation is a renewal. The freeze is still in the laptop: the
	// renewal says where it may be, and never that this copy reserved the
	// release or that a release and a new reservation keep the freeze.
	code, raw, errOut = reserveRun(t, cloud, "reserve", "rel-v0.16.0", "--json")
	if code != 0 {
		t.Fatalf("the cloud copy's renewal: exit %d\n%s%s", code, raw, errOut)
	}
	got.Act, got.Freeze, got.Unnoted = "", nil, ""
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("--json: %v\n%s", err, raw)
	}
	if got.Act != "renewed" || got.Freeze != nil {
		t.Fatalf("a renewal after a take-over keeps no freeze of its own; got %+v", got)
	}
	for _, refused := range []string{"which reserved it", "to take a freeze now"} {
		if strings.Contains(got.Unnoted, refused) {
			t.Errorf("a renewal after a take-over says %q, which is not true of this copy: %q", refused, got.Unnoted)
		}
	}
	for _, want := range []string{"first reserved the release", "copy that note here", "drops the old one"} {
		if !strings.Contains(got.Unnoted, want) {
			t.Errorf("a renewal after a take-over does not say %q: %q", want, got.Unnoted)
		}
	}
	if f, ok, err := release.ReadFreeze(laptop, "v0.16.0"); err != nil || !ok || f != frozen {
		t.Fatalf("the laptop's freeze stands through the renewal: %+v, %v, %v; want %+v", f, ok, err, frozen)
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
