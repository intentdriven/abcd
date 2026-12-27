package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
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

// layCopies lays the computer's copies for the checkout at root and returns
// the user-scope plugin's folder: that plugin at user, a project-scope one at
// project and the binary on the command path at binary, "" for a copy that is
// not there. The plugin copies are from abcd's marketplace, and the binary is
// dated by the download record in the user-scope plugin's folder.
func layCopies(t *testing.T, root, user, project, binary string) string {
	t.Helper()
	other := project
	if other == "" {
		other = user
	}
	userRoot := copiesFixture(t, root, user, other)
	if project == "" {
		rec := `{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + userRoot + `", "version": "` + user + `"}]}}`
		if err := os.WriteFile(filepath.Join(os.Getenv("HOME"), ".claude", "plugins", "installed_plugins.json"), []byte(rec), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if binary != "" {
		layPathBinary(t, userRoot, binary)
	}
	return userRoot
}

// layPathBinary puts an abcd at binary first on PATH, dated by the download
// record in the plugin root at root.
func layPathBinary(t *testing.T, root, binary string) {
	t.Helper()
	binDir := t.TempDir()
	body := []byte("\x7fELFfake " + binary)
	if err := os.WriteFile(filepath.Join(binDir, "abcd"), body, 0o755); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	meta := "release_tag=v" + binary + "\nbinary_sha256=" + hex.EncodeToString(sum[:]) + "\n"
	if err := os.WriteFile(filepath.Join(root, ".binary-meta"), []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+pathWithoutAbcd(os.Getenv("PATH")))
}

// latestRelease stands latest in as the latest release and version as the
// running abcd's own.
func latestRelease(t *testing.T, latest, version string) {
	t.Helper()
	var fetches int32
	origFetcher, origVersion := newReleaseFetcher, core.Version
	newReleaseFetcher = func() vintage.ReleaseFetcher { return tagFetcher{&fetches, latest} }
	core.Version = version
	t.Cleanup(func() { newReleaseFetcher, core.Version = origFetcher, origVersion })
}

// checkMachine is a machine whose latest release is v0.19.0 and whose running
// abcd is version, with the binary on the command path at that release and
// both plugin copies behind it.
func checkMachine(t *testing.T, version string) {
	t.Helper()
	repo := hermeticRepo(t)
	t.Setenv("ABCD_PLUGIN_ROOT", layCopies(t, repo, "0.18.3", "0.18.3", "0.19.0"))
	latestRelease(t, "v0.19.0", version)
}

// TestUpdateCheckKeepsTheHoldItMeets: --check keeps the record as the update
// does, in both forms, for a binary behind, one at the release and a build
// from source; its --json then says of the copies what the record it left says.
func TestUpdateCheckKeepsTheHoldItMeets(t *testing.T) {
	for _, version := range []string{"v0.18.3", "v0.19.0", "dev"} {
		for _, args := range [][]string{{"update", "--check"}, {"update", "--check", "--json"}} {
			t.Run(version+" "+strings.Join(args[1:], " "), func(t *testing.T) {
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

// TestTheHoldASourceBuildMeetsIsDrawnAsItsJSONCarriesIt: the plain check of a
// build from source draws the plugin copies --json levels, gives no command
// under a hold, and offers no removal of a second copy, which --json does not
// carry.
func TestTheHoldASourceBuildMeetsIsDrawnAsItsJSONCarriesIt(t *testing.T) {
	const removal = "plugin uninstall"
	flat := func(b []byte) string { return strings.Join(strings.Fields(string(b)), " ") }
	t.Run("a release build of this machine is offered the removal", func(t *testing.T) {
		checkMachine(t, "v0.19.0")
		standCatalogue(t, nil)
		if got := flat(runCLI(t, "update", "--check")); !strings.Contains(got, removal) {
			t.Fatalf("the machine has no second copy to remove:\n%s", got)
		}
	})
	t.Run("nothing held", func(t *testing.T) {
		checkMachine(t, "dev")
		standCatalogue(t, nil)
		var doc struct {
			Level []copies.Step `json:"level"`
		}
		if err := json.Unmarshal(runCLI(t, "update", "--check", "--json"), &doc); err != nil {
			t.Fatal(err)
		}
		got := flat(runCLI(t, "update", "--check"))
		if len(doc.Level) == 0 || strings.Count(got, "Plugin, ") != len(doc.Level) {
			t.Errorf("--json levels %d copies, the plain check draws:\n%s", len(doc.Level), got)
		}
		if strings.Contains(got, removal) {
			t.Errorf("a command --json does not carry:\n%s", got)
		}
	})
	t.Run("held", func(t *testing.T) {
		checkMachine(t, "dev")
		standCatalogue(t, heldBehind())
		got := flat(runCLI(t, "update", "--check"))
		if !strings.Contains(got, "waits for its plugin catalogue to name v0.19.0") {
			t.Errorf("the hold is not drawn:\n%s", got)
		}
		if strings.Contains(got, "to take v0.19.0") || strings.Contains(got, removal) {
			t.Errorf("a step under the hold:\n%s", got)
		}
	})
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
// plugin at user, with the project-scope plugin and the binary on the command
// path as layCopies lays them.
func surfaceMachine(t *testing.T, user, project, binary string) {
	t.Helper()
	root := managedCheckout(t)
	statusRecord(t, root)
	t.Setenv("ABCD_PLUGIN_ROOT", layCopies(t, root, user, project, binary))
	setBoardWidth(t, 80)
	t.Setenv("NO_COLOR", "1")
}

// heldSurfaces are the surfaces that draw the notice, with what each prints of
// a plugin copy behind a held v0.19.1.
var heldSurfaces = []struct {
	args []string
	says string
}{
	{nil, "\n  ! This session's plugin behind: v0.19.0\n" +
		"    v0.19.1 waits for its plugin catalogue\n" +
		"    read 1 h ago; abcd update --check looks again\n" +
		"    abcd update levels the copy once it is out\n"},
	{[]string{"--view", "facilitator", "--format", "text"}, "\n  ! This session's plugin behind: v0.19.0\n" +
		"    v0.19.1 waits for its plugin catalogue\n" +
		"    read 1 h ago; abcd update --check looks again\n" +
		"    abcd update levels the copy once it is out\n"},
	{[]string{"--format", "markdown"}, "- ! This session's plugin behind: v0.19.0\n" +
		"  - v0.19.1 waits for its plugin catalogue\n" +
		"  - read 1 h ago; abcd update --check looks again\n" +
		"  - abcd update levels the copy once it is out\n"},
	{[]string{"ahoy"}, "\n! This session's plugin behind: v0.19.0\n" +
		"  v0.19.1 waits for its plugin catalogue\n" +
		"  read 1 h ago; abcd update --check looks again\n" +
		"  abcd update levels the copy once it is out\n"},
	{[]string{"--version"}, "\n  next:      v0.19.1 waits for its plugin catalogue; read 1 h ago; abcd update --check looks again; abcd update levels the copy once it is out\n"},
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

// heldRead is the record's body for v0.19.1 read at at.
func heldRead(at time.Time) string {
	return "release_tag=v0.19.1\ncatalogue_names=v0.19.0\nread_at=" + at.UTC().Format(time.RFC3339) + "\n"
}

// otherRecords are the records that change no surface, dated from the moment of
// the call. Dated once as the package loaded, the future one was in the past for
// a test that ran more than an hour later.
func otherRecords() map[string]string {
	return map[string]string{
		"stale":      heldRead(time.Now().Add(-25 * time.Hour)),
		"future":     heldRead(time.Now().Add(time.Hour)),
		"unreadable": "release_tag=v0.19.1\nread_at=yesterday\n",
	}
}

// TestEverySurfaceSaysWhatTheCopiesWaitFor: while the hold stands each surface
// says the release waits for its catalogue and names no step; a cleared, stale,
// future-dated or unreadable record leaves each as it reads with none.
func TestEverySurfaceSaysWhatTheCopiesWaitFor(t *testing.T) {
	for _, s := range heldSurfaces {
		t.Run(strings.Join(append([]string{"abcd"}, s.args...), " "), func(t *testing.T) {
			surfaceMachine(t, "0.19.0", "", "0.19.1")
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
			for name, body := range otherRecords() {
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
	const plain = "abcd: this session's plugin is v0.19.0, behind v0.19.1. Run `abcd update`, which levels every copy. Then start a new session."
	const held = "abcd: this session's plugin is v0.19.0, behind v0.19.1, which is waiting for its plugin catalogue. `abcd update` will level it once that is out. The catalogue was read 1 h ago; `abcd update --check` looks again."
	repo, _ := sessionEndRepo(t)
	noAmbientPluginRoot(t)
	user := layCopies(t, repo, "0.19.0", "", "0.19.1")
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
	for name, body := range otherRecords() {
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

// TestAPluginCopyAtTheHeldReleaseEndsTheHold: every copy is at v0.18.3 and
// v0.19.0 is recorded as held; then the catalogue names it and the person's
// host updates one plugin copy, leaving another copy behind. The host installs
// only what the catalogue names, so each surface gives the plain step again,
// whatever the record still says.
func TestAPluginCopyAtTheHeldReleaseEndsTheHold(t *testing.T) {
	recordHeld := func(t *testing.T) {
		t.Helper()
		if err := ahoy.RecordReleaseHeld(copies.Held{Release: "v0.19.0", Names: "v0.18.3", ReadAt: time.Now().Add(-time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	for name, tc := range map[string]struct{ user, project, binary string }{
		"the project-scope plugin left behind":       {"0.19.0", "0.18.3", ""},
		"the binary on the command path left behind": {"0.19.0", "", "0.18.3"},
		"the session's plugin left behind":           {"0.18.3", "0.19.0", ""},
	} {
		for _, s := range heldSurfaces {
			t.Run(name+"/"+strings.Join(append([]string{"abcd"}, s.args...), " "), func(t *testing.T) {
				surfaceMachine(t, tc.user, tc.project, tc.binary)
				plain := string(runCLI(t, s.args...))
				recordHeld(t)
				if got := string(runCLI(t, s.args...)); got != plain {
					t.Errorf("the record still holds:\n%s\nwant\n%s", got, plain)
				}
			})
		}
		t.Run(name+"/session start", func(t *testing.T) {
			repo, _ := sessionEndRepo(t)
			noAmbientPluginRoot(t)
			t.Setenv("CLAUDE_PLUGIN_ROOT", layCopies(t, repo, tc.user, tc.project, tc.binary))
			t.Setenv("ABCD_PLUGIN_ROOT", "")
			recordHeld(t)
			stdout, stderr, code := runSessionStart(startPayload("s1", repo), "hook", "session-start")
			if code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}
			var obj sessionStartObject
			if err := json.Unmarshal([]byte(stdout), &obj); err != nil {
				t.Fatalf("%v:\n%s", err, stdout)
			}
			if !strings.Contains(obj.SystemMessage, "Run `abcd update`, which levels every copy") || strings.Contains(obj.SystemMessage, "plugin catalogue") {
				t.Errorf("the line = %q, want the plain step", obj.SystemMessage)
			}
		})
	}
}

// TestARefusedWithdrawalDropsItsHold: a bare update refused because the latest
// release is older than the newest one this machine has had drops a record of
// a release newer than the latest, since nothing waits for a withdrawn
// release; a record of the latest stays, and a named tag touches neither.
func TestARefusedWithdrawalDropsItsHold(t *testing.T) {
	for name, tc := range map[string]struct {
		release string
		args    []string
		kept    bool
	}{
		"a hold of the withdrawn release": {release: "v0.19.1"},
		"a hold of the latest":            {release: "v0.19.0", kept: true},
		"a named tag":                     {release: "v0.19.1", args: []string{"v0.19.0"}, kept: true},
	} {
		t.Run(name, func(t *testing.T) {
			updateAtTerminal(t, behindFake())
			if err := ahoy.RecordReleaseMark("v0.19.1", true); err != nil {
				t.Fatal(err)
			}
			if err := ahoy.RecordReleaseHeld(copies.Held{Release: tc.release, Names: "v0.18.3", ReadAt: time.Now()}); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			run(append([]string{"update"}, tc.args...), strings.NewReader("n\n"), &out, &out)
			if refused := strings.Contains(out.String(), "may have withdrawn"); refused != (tc.args == nil) {
				t.Fatalf("refused = %v:\n%s", refused, out.String())
			}
			if got, ok := ahoy.ReadReleaseHeld(); ok != tc.kept {
				t.Errorf("record = %+v (ok=%v), want kept = %v", got, ok, tc.kept)
			}
		})
	}
}

// TestAReleaseLaterThanEveryCopyIsWaitedFor: the binary is at v0.19.1, the
// plugin at v0.19.0, and abcd update is held on v0.19.2, so it would level
// nothing: each surface says what the copies wait for, not to run it.
func TestAReleaseLaterThanEveryCopyIsWaitedFor(t *testing.T) {
	record := func(t *testing.T) {
		t.Helper()
		if err := ahoy.RecordReleaseHeld(copies.Held{Release: "v0.19.2", Names: "v0.19.1", ReadAt: time.Now().Add(-time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range heldSurfaces {
		t.Run(strings.Join(append([]string{"abcd"}, s.args...), " "), func(t *testing.T) {
			surfaceMachine(t, "0.19.0", "", "0.19.1")
			record(t)
			says := strings.ReplaceAll(s.says, "v0.19.1 waits", "v0.19.2 waits")
			got := string(runCLI(t, s.args...))
			if !strings.Contains(got, says) || strings.Contains(got, `"step":`) {
				t.Errorf("the surface does not say\n%s\nin\n%s", says, got)
			}
		})
	}
	t.Run("session start", func(t *testing.T) {
		repo, _ := sessionEndRepo(t)
		noAmbientPluginRoot(t)
		t.Setenv("CLAUDE_PLUGIN_ROOT", layCopies(t, repo, "0.19.0", "", "0.19.1"))
		t.Setenv("ABCD_PLUGIN_ROOT", "")
		record(t)
		stdout, stderr, code := runSessionStart(startPayload("s1", repo), "hook", "session-start")
		if code != 0 {
			t.Fatalf("exit %d: %s", code, stderr)
		}
		var obj sessionStartObject
		if err := json.Unmarshal([]byte(stdout), &obj); err != nil {
			t.Fatalf("%v:\n%s", err, stdout)
		}
		const want = "abcd: this session's plugin is v0.19.0, behind v0.19.1. v0.19.2 is waiting for its plugin catalogue. `abcd update` will level it once that is out. The catalogue was read 1 h ago; `abcd update --check` looks again."
		if obj.SystemMessage != want {
			t.Errorf("the line = %q\nwant %q", obj.SystemMessage, want)
		}
	})
}

// folderMachine is a machine whose session runs a plugin loaded from its
// folder at the latest release, v0.19.0, with no plugin copy the host
// recorded and the binary on the command path behind.
func folderMachine(t *testing.T) {
	t.Helper()
	hermeticRepo(t)
	root := t.TempDir()
	for _, d := range []string{".claude-plugin", "hooks"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	record := filepath.Join(os.Getenv("HOME"), ".claude", "plugins", "installed_plugins.json")
	if err := os.MkdirAll(filepath.Dir(record), 0o755); err != nil {
		t.Fatal(err)
	}
	for file, body := range map[string]string{
		filepath.Join(root, ".claude-plugin", "plugin.json"): `{"name":"abcd","version":"0.19.0"}`,
		record: `{"version": 2, "plugins": {}}`,
	} {
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	layPathBinary(t, root, "0.18.3")
	t.Setenv("ABCD_PLUGIN_ROOT", root)
	latestRelease(t, "v0.19.0", "v0.19.0")
}

// TestUpdateCheckLooksAgainForAHeldCommandPathBinary: the notice sends the
// person to update --check, so a check that plans no plugin step still reads
// the catalogue, once, where the command-path binary is behind and a hold is
// on record; with none on record it reads nothing. A check that does plan a
// step reads once for both. The plain form of the extra read says on one line
// that the release still waits where it finds the catalogue behind, or why it
// could not tell, and nothing where the record was dropped.
func TestUpdateCheckLooksAgainForAHeldCommandPathBinary(t *testing.T) {
	withStep := func(t *testing.T) {
		repo := hermeticRepo(t)
		t.Setenv("ABCD_PLUGIN_ROOT", layCopies(t, repo, "0.18.3", "", "0.18.3"))
		latestRelease(t, "v0.19.0", "v0.19.0")
	}
	const waits = "v0.19.0 waits for its plugin catalogue"
	said := []string{waits, heldUnreadable().Summary, heldMismatch().Summary}
	for name, tc := range map[string]struct {
		setup       func(t *testing.T)
		hold        *update.Hold
		seeded      bool
		reads       int
		want, names string
		says        string
	}{
		"the catalogue has moved":      {setup: folderMachine, seeded: true, reads: 1, want: "none"},
		"the catalogue is behind":      {setup: folderMachine, hold: catalogueAt("v0.18.3"), seeded: true, reads: 1, want: "written", names: "v0.18.3", says: waits},
		"the catalogue cannot be read": {setup: folderMachine, hold: heldUnreadable(), seeded: true, reads: 1, want: "kept", says: heldUnreadable().Summary},
		"another digest":               {setup: folderMachine, hold: heldMismatch(), seeded: true, reads: 1, want: "kept", says: heldMismatch().Summary},
		"the catalogue is ahead":       {setup: folderMachine, hold: catalogueAt("v0.20.0"), seeded: true, reads: 1, want: "none"},
		"nothing held":                 {setup: folderMachine, want: "none"},
		"a plugin step reads for both": {setup: withStep, hold: catalogueAt("v0.18.3"), seeded: true, reads: 1, want: "written", names: "v0.18.3"},
	} {
		for _, args := range [][]string{{"update", "--check"}, {"update", "--check", "--json"}} {
			t.Run(name+" "+strings.Join(args[1:], " "), func(t *testing.T) {
				tc.setup(t)
				if tc.seeded {
					seed := copies.Held{Release: "v0.19.0", Names: "v0.18.1", ReadAt: time.Now().Add(-time.Hour)}
					if tc.want == "kept" {
						seed = earlierHold
					}
					if err := ahoy.RecordReleaseHeld(seed); err != nil {
						t.Fatal(err)
					}
				}
				calls := standCatalogue(t, tc.hold)
				started := time.Now()
				out := string(runCLI(t, args...))
				if len(args) == 2 {
					var lines []string
					for _, l := range strings.Split(out, "\n") {
						if l = strings.TrimSpace(l); slices.Contains(said, l) {
							lines = append(lines, l)
						}
					}
					if got := strings.Join(lines, "|"); got != tc.says {
						t.Errorf("says %q, want %q:\n%s", got, tc.says, out)
					}
				}
				if len(*calls) != tc.reads {
					t.Errorf("catalogue reads = %v, want %d", *calls, tc.reads)
				}
				wantRecord(t, tc.want, "v0.19.0", tc.names, started)
			})
		}
	}
}
