package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/update"
	"github.com/intentdriven/abcd/internal/core/vintage"
)

// iss-2612230109231012: abcd update and its check keep the hold they meet, and
// the one notice every surface draws says what the copies behind wait for
// while it stands.

// earlierHold is a hold on record before the run, of a release no run here
// asks about.
var earlierHold = copies.Held{Release: "v0.17.0", Names: "v0.16.0", ReadAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}

// catalogueAt is the hold an unnamed read finds in a catalogue naming names.
func catalogueAt(names string) *update.Hold {
	h := heldBehind()
	h.Names = names
	return h
}

// wantRecord checks what the run left on record: "written" as release held
// with the catalogue at names and read since started, which the record keeps to
// the second, "kept" as earlierHold, or "none".
func wantRecord(t *testing.T, want, release, names string, started time.Time) {
	t.Helper()
	got, ok := ahoy.ReadReleaseHeld()
	switch want {
	case "written":
		if !ok || got.Release != release || got.Names != names ||
			got.ReadAt.Before(started.Truncate(time.Second)) || got.ReadAt.After(time.Now()) {
			t.Errorf("record = %+v (ok=%v), want %s held since %s, the catalogue at %q", got, ok, release, started, names)
		}
	case "kept":
		if !ok || got != earlierHold {
			t.Errorf("record = %+v (ok=%v), want the earlier one kept", got, ok)
		}
	case "none":
		if ok {
			t.Errorf("record = %+v, want none", got)
		}
	default:
		t.Fatalf("unknown want %q", want)
	}
}

// holdCases are what an unnamed read of the catalogue can find, and what each
// leaves with no record before it (fresh) and with one (earlier).
var holdCases = map[string]struct {
	hold           func() *update.Hold
	names          string
	fresh, earlier string
}{
	"behind":                  {func() *update.Hold { return catalogueAt("v0.16.1") }, "v0.16.1", "written", "written"},
	"behind, naming nothing":  {func() *update.Hold { return catalogueAt("") }, "", "written", "written"},
	"named":                   {func() *update.Hold { return nil }, "", "none", "none"},
	"ahead":                   {func() *update.Hold { return catalogueAt("v0.20.0") }, "", "none", "none"},
	"unreadable":              {heldUnreadable, "", "none", "kept"},
	"named by another digest": {heldMismatch, "", "none", "kept"},
}

// eachHold runs one check for each hold case, with and without an earlier
// record; setup lays the machine before the record is seeded.
func eachHold(t *testing.T, release string, setup func(t *testing.T), run func(t *testing.T, h *update.Hold)) {
	t.Helper()
	for name, tc := range holdCases {
		for _, seeded := range []bool{false, true} {
			sub, want := name+", no record", tc.fresh
			if seeded {
				sub, want = name+", a record", tc.earlier
			}
			t.Run(sub, func(t *testing.T) {
				setup(t)
				if seeded {
					if err := ahoy.RecordReleaseHeld(earlierHold); err != nil {
						t.Fatal(err)
					}
				}
				h := tc.hold()
				standCatalogue(t, h)
				started := time.Now()
				run(t, h)
				wantRecord(t, want, release, tc.names, started)
			})
		}
	}
}

// updateRun drives `abcd update args...` on the machine already laid.
func updateRun(t *testing.T, args ...string) (stdout, stderr string) {
	t.Helper()
	var out, errw bytes.Buffer
	if code := run(append([]string{"update"}, args...), strings.NewReader("n\n"), &out, &errw); code != 0 {
		t.Fatalf("exit = %d; stdout %q stderr %q", code, out.String(), errw.String())
	}
	return out.String(), errw.String()
}

// TestUpdateKeepsTheHoldItMeets: a bare update with the binary behind the
// latest release installs nothing while the catalogue is behind it, which is
// what the notice says of that binary, and records the hold; one that finds
// the release named, or the catalogue past it, drops the record; one that
// could not tell changes nothing.
func TestUpdateKeepsTheHoldItMeets(t *testing.T) {
	var fake *checkingUpdater
	eachHold(t, "v0.19.0", func(t *testing.T) {
		fake = behindFake()
		updateAtTerminal(t, fake)
	}, func(t *testing.T, h *update.Hold) {
		stdout, stderr := updateRun(t)
		if fake.applied {
			t.Error("the update was applied")
		}
		if held := strings.Contains(stdout, "Held: "); held != (h != nil) || strings.Contains(stderr, "[y/N]") == held {
			t.Errorf("held = %v under %+v; stdout %q stderr %q", held, h, stdout, stderr)
		}
	})
}

// TestUpdateOfACurrentBinaryKeepsTheHoldItMeets: with the binary at the
// release and a plugin copy behind it, the read made before levelling keeps
// the record the same way.
func TestUpdateOfACurrentBinaryKeepsTheHoldItMeets(t *testing.T) {
	eachHold(t, "v0.18.1", func(t *testing.T) {
		updateWithCopies(t, "0.17.1", false, false)
	}, func(t *testing.T, _ *update.Hold) { updateRun(t) })
}

// TestUpdateOfANamedReleaseKeepsNoHold: a tag the person names, held, not
// held, already installed or a way back, neither records a hold nor drops one.
func TestUpdateOfANamedReleaseKeepsNoHold(t *testing.T) {
	for name, tc := range map[string]struct {
		setup func(t *testing.T)
		hold  *update.Hold
		tag   string
	}{
		"held":              {func(t *testing.T) { updateAtTerminal(t, behindFake()) }, heldBehind(), "v0.19.0"},
		"not held":          {func(t *testing.T) { updateAtTerminal(t, behindFake()) }, nil, "v0.19.0"},
		"a way back":        {func(t *testing.T) { updateAtTerminal(t, behindFake()) }, heldBehind(), "v0.18.0"},
		"installed, held":   {func(t *testing.T) { updateWithCopies(t, "0.17.1", false, false) }, catalogueAt("v0.18.0"), "v0.18.1"},
		"installed, listed": {func(t *testing.T) { updateWithCopies(t, "0.17.1", false, false) }, nil, "v0.18.1"},
	} {
		for _, seeded := range []bool{false, true} {
			sub, want := name+", no record", "none"
			if seeded {
				sub, want = name+", a record", "kept"
			}
			t.Run(sub, func(t *testing.T) {
				tc.setup(t)
				if seeded {
					if err := ahoy.RecordReleaseHeld(earlierHold); err != nil {
						t.Fatal(err)
					}
				}
				standCatalogue(t, tc.hold)
				started := time.Now()
				updateRun(t, tc.tag)
				wantRecord(t, want, "", "", started)
			})
		}
	}
}

// checkMachine is a machine whose latest release is v0.19.0 and whose running
// abcd is version, with the user-scope plugin behind the project-scope one.
func checkMachine(t *testing.T, version string) {
	t.Helper()
	repo := hermeticRepo(t)
	t.Setenv("ABCD_PLUGIN_ROOT", copiesFixture(t, repo, "0.18.3", "0.19.0"))
	var fetches int32
	origFetcher, origVersion := newReleaseFetcher, core.Version
	newReleaseFetcher = func() vintage.ReleaseFetcher { return tagFetcher{&fetches, "v0.19.0"} }
	core.Version = version
	t.Cleanup(func() { newReleaseFetcher, core.Version = origFetcher, origVersion })
}

// TestUpdateCheckKeepsTheHoldItMeets: --check keeps the record as the update
// does, in both forms, for a binary behind, one at the release and a build
// from source; its --json then says of the copies what the record it left says.
func TestUpdateCheckKeepsTheHoldItMeets(t *testing.T) {
	for _, version := range []string{"v0.18.3", "v0.19.0", "dev"} {
		for _, args := range [][]string{{"update", "--check"}, {"update", "--check", "--json"}} {
			t.Run(version+" "+strings.Join(args[1:], " "), func(t *testing.T) {
				if version == "dev" && len(args) == 2 {
					t.Skip("the plain check of a build from source levels nothing and reads no catalogue")
				}
				eachHold(t, "v0.19.0", func(t *testing.T) { checkMachine(t, version) }, func(t *testing.T, h *update.Hold) {
					out := runCLI(t, args...)
					if len(args) == 2 {
						return
					}
					var doc struct {
						Copies struct {
							Held *copies.Held `json:"held"`
						} `json:"copies"`
					}
					if err := json.Unmarshal(out, &doc); err != nil {
						t.Fatal(err)
					}
					if want := h != nil && h.Shape == update.HoldCatalogueBehind && !catalogueAhead(h, "v0.19.0"); (doc.Copies.Held != nil) != want {
						t.Errorf("copies.held = %+v under %+v", doc.Copies.Held, h)
					}
				})
			})
		}
	}
}

// TestAHoldThatCannotBeKeptIsOneNote: a home that refuses the record gets one
// note on stderr, the run ends as it would have, and nothing behind the link
// is written.
func TestAHoldThatCannotBeKeptIsOneNote(t *testing.T) {
	updateAtTerminal(t, behindFake())
	target := t.TempDir()
	if err := os.Symlink(target, abcdhome.Path(os.Getenv("HOME"))); err != nil {
		t.Fatal(err)
	}
	standCatalogue(t, heldBehind())
	stdout, stderr := updateRun(t)
	if !strings.Contains(stdout, "Held: v0.19.0 is out") {
		t.Errorf("the hold was not drawn:\n%s", stdout)
	}
	if strings.Count(stderr, "note: whether v0.19.0 waits for its plugin catalogue could not be recorded (") != 1 {
		t.Errorf("stderr = %q, want one note", stderr)
	}
	if left, _ := os.ReadDir(target); len(left) != 0 {
		t.Errorf("something was written behind the link: %v", left)
	}
}

// surfaceMachine is a managed checkout whose session runs the user-scope
// plugin at v0.17.1, behind the project-scope one at v0.18.1.
func surfaceMachine(t *testing.T) string {
	t.Helper()
	root := managedCheckout(t)
	statusRecord(t, root)
	user := copiesFixture(t, root, "0.17.1", "0.18.1")
	t.Setenv("ABCD_PLUGIN_ROOT", user)
	setBoardWidth(t, 80)
	t.Setenv("NO_COLOR", "1")
	return root
}

// heldSurfaces are the surfaces that draw the notice, with what each prints of
// copies behind a held v0.18.1.
var heldSurfaces = []struct {
	args []string
	says string
}{
	{nil, "\n  ! This session's plugin behind: v0.17.1\n" +
		"    v0.18.1 waits for its plugin catalogue\n" +
		"    abcd update levels the copy once it is out\n"},
	{[]string{"--view", "facilitator", "--format", "text"}, "\n  ! This session's plugin behind: v0.17.1\n" +
		"    v0.18.1 waits for its plugin catalogue\n" +
		"    abcd update levels the copy once it is out\n"},
	{[]string{"--format", "markdown"}, "- ! This session's plugin behind: v0.17.1\n" +
		"  - v0.18.1 waits for its plugin catalogue\n" +
		"  - abcd update levels the copy once it is out\n"},
	{[]string{"ahoy"}, "\n! This session's plugin behind: v0.17.1\n" +
		"  v0.18.1 waits for its plugin catalogue\n" +
		"  abcd update levels the copy once it is out\n"},
	{[]string{"--version"}, "\n  next:      v0.18.1 waits for its plugin catalogue; abcd update levels the copy once it is out\n"},
	{[]string{"--json"}, `"held": {`},
	{[]string{"ahoy", "--json"}, `"held": {`},
	{[]string{"--version", "--json"}, `"held": {`},
}

// layHeld writes body as this account's record.
func layHeld(t *testing.T, body string) {
	t.Helper()
	file := abcdhome.Path(os.Getenv("HOME"), "release-held")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// heldRead is the record's body for v0.18.1 read at at.
func heldRead(at time.Time) string {
	return "release_tag=v0.18.1\ncatalogue_names=v0.18.0\nread_at=" + at.UTC().Format(time.RFC3339) + "\n"
}

// otherRecords are the records that change no surface.
var otherRecords = map[string]string{
	"stale":      heldRead(time.Now().Add(-25 * time.Hour)),
	"future":     heldRead(time.Now().Add(time.Hour)),
	"unreadable": "release_tag=v0.18.1\nread_at=yesterday\n",
}

// TestEverySurfaceSaysWhatTheCopiesWaitFor: while the hold stands each surface
// says the release waits for its catalogue and names no step; a cleared, stale,
// future-dated or unreadable record leaves each as it reads with none.
func TestEverySurfaceSaysWhatTheCopiesWaitFor(t *testing.T) {
	for _, s := range heldSurfaces {
		t.Run(strings.Join(append([]string{"abcd"}, s.args...), " "), func(t *testing.T) {
			surfaceMachine(t)
			plain := string(runCLI(t, s.args...))
			if strings.Contains(plain, s.says) || strings.Contains(plain, "waits for its plugin catalogue") {
				t.Fatalf("with no record:\n%s", plain)
			}
			layHeld(t, heldRead(time.Now().Add(-time.Hour)))
			held := string(runCLI(t, s.args...))
			if !strings.Contains(held, s.says) {
				t.Errorf("held, the surface does not say\n%s\nin\n%s", s.says, held)
			}
			for _, not := range []string{"`abcd update`", "abcd update, then start", "start a new session", `"step":`} {
				if strings.Contains(held, not) {
					t.Errorf("held, the surface still says %q:\n%s", not, held)
				}
			}
			for _, l := range strings.Split(held, "\n") {
				if strings.TrimSpace(l) == "abcd update" {
					t.Errorf("held, the surface still gives the step alone:\n%s", held)
				}
			}
			for name, body := range otherRecords {
				layHeld(t, body)
				if got := string(runCLI(t, s.args...)); got != plain {
					t.Errorf("a %s record changed the surface:\n%s\nwant\n%s", name, got, plain)
				}
			}
			if err := ahoy.RemoveReleaseHeld(); err != nil {
				t.Fatal(err)
			}
			if got := string(runCLI(t, s.args...)); got != plain {
				t.Errorf("a cleared record changed the surface:\n%s\nwant\n%s", got, plain)
			}
		})
	}
}

// TestSessionStartSaysWhatTheCopiesWaitFor: the person's line at a session's
// start, held, cleared, stale and unreadable; the hook reads no release and no
// catalogue, and leaves the record as it was.
func TestSessionStartSaysWhatTheCopiesWaitFor(t *testing.T) {
	const plain = "abcd: this session's plugin is v0.17.1, behind v0.18.1. Run `abcd update`, which levels every copy; /plugin updates one scope. Then start a new session."
	const held = "abcd: this session's plugin is v0.17.1, behind v0.18.1, which is waiting for its plugin catalogue. `abcd update` will level it once that is out."
	repo, _ := sessionEndRepo(t)
	noAmbientPluginRoot(t)
	user := copiesFixture(t, repo, "0.17.1", "0.18.1")
	t.Setenv("CLAUDE_PLUGIN_ROOT", user)
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	calls := standCatalogue(t, heldBehind())
	origFetcher, origUpdater := newReleaseFetcher, newUpdater
	newReleaseFetcher = func() vintage.ReleaseFetcher { t.Error("the hook asked for the latest release"); return nil }
	newUpdater = func() updater { t.Error("the hook built the updater"); return nil }
	t.Cleanup(func() { newReleaseFetcher, newUpdater = origFetcher, origUpdater })

	line := func() string {
		t.Helper()
		stdout, stderr, code := runSessionStart(startPayload("s1", repo), "hook", "session-start")
		if code != 0 {
			t.Fatalf("exit %d: %s", code, stderr)
		}
		var obj sessionStartObject
		if err := json.Unmarshal([]byte(stdout), &obj); err != nil {
			t.Fatalf("%v:\n%s", err, stdout)
		}
		if strings.Contains(obj.HookSpecificOutput.AdditionalContext, "plugin catalogue") {
			t.Errorf("the model's context carries the notice: %q", obj.HookSpecificOutput.AdditionalContext)
		}
		return obj.SystemMessage
	}
	if got := line(); got != plain {
		t.Fatalf("with no record the line = %q", got)
	}
	body := heldRead(time.Now().Add(-time.Hour))
	layHeld(t, body)
	if got := line(); got != held {
		t.Errorf("held, the line = %q\nwant %q", got, held)
	}
	if raw, err := os.ReadFile(abcdhome.Path(os.Getenv("HOME"), "release-held")); err != nil || string(raw) != body {
		t.Errorf("the hook changed the record: %q (%v)", raw, err)
	}
	for name, body := range otherRecords {
		layHeld(t, body)
		if got := line(); got != plain {
			t.Errorf("a %s record changed the line: %q", name, got)
		}
	}
	if err := ahoy.RemoveReleaseHeld(); err != nil {
		t.Fatal(err)
	}
	if got := line(); got != plain {
		t.Errorf("a cleared record changed the line: %q", got)
	}
	if len(*calls) != 0 {
		t.Errorf("the hook read the catalogue: %v", *calls)
	}
}
