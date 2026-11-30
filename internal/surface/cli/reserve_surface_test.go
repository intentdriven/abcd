package cli

import (
	"bytes"
	"cmp"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The `abcd reserve` front door (spc-2610031753359849 step 5,
// itd-2609091034175565): its flags, usage errors and exit codes, its --json for
// each act, and renders that carry no host or home path. The core's push table
// is proved in internal/core/claim; these tests prove the verb drives it and
// says what happened.

// reserveWorld is a bare origin and a seeded main branch, under a temp HOME so
// every path a render could leak is one the home redaction must catch.
type reserveWorld struct {
	home   string
	origin string
	// people is the home each email's clones run under (cloneHome): the
	// first email cloned runs under home itself, every other under one of its
	// own, since a person's abcd home keeps their holder id
	// (iss-2610290809526033) and two people never share one.
	people map[string]string
}

// cloneHomes is the HOME reserveRun runs each clone's directory under, and
// worldHome the world's own, for a directory no clone registered. A test
// that sets HOME (t.Setenv) runs alone, so one world is live at a time.
var (
	cloneHomes = map[string]string{}
	worldHome  string
)

func newReserveWorld(t *testing.T) *reserveWorld {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	t.Setenv("CLAUDE_PLUGIN_ROOT", "")
	w := &reserveWorld{home: home, origin: filepath.Join(home, "origin.git"), people: map[string]string{}}
	worldHome = home
	t.Cleanup(func() { worldHome = ""; clear(cloneHomes) })
	seed := filepath.Join(home, "seed")
	if !templateGit() {
		seedReserveWorld(t, seed, w.origin)
		return w
	}
	// Every world starts from the same seeded history, so the seed and its
	// origin are copied from the first world built (fixture_template_test.go)
	// and the seed's origin set to this world's own.
	tpl := fixtureTemplate(t, "reserve-world", func(dir string) {
		seedReserveWorld(t, filepath.Join(dir, "seed"), filepath.Join(dir, "origin.git"))
	})
	copyFixture(t, tpl, home)
	gitCmd(t, seed, "remote", "set-url", "origin", w.origin)
	return w
}

// seedReserveWorld lays a world out with git: a bare origin, and a seed
// checkout holding one commit pushed to its main.
func seedReserveWorld(t *testing.T, seed, origin string) {
	t.Helper()
	initBare(t, origin)
	gitInitAt(t, seed)
	writeRel(t, seed, "README.md", "seed\n")
	gitCmd(t, seed, "add", "-A")
	gitCommit(t, seed, "commit", "-q", "-m", "seed")
	gitCmd(t, seed, "remote", "add", "origin", origin)
	gitCmd(t, seed, "push", "-q", "origin", "main")
}

// clone is one working copy under HOME, with its git identity, its local tier
// (ignored, as a managed repository's .gitignore has it) and no hooks.
func (w *reserveWorld) clone(t *testing.T, name, email string) string {
	t.Helper()
	dir := filepath.Join(w.home, name)
	// The clone's own config is written by the clone itself (-c), one process
	// where a `git config` apiece cost five more.
	clone := []string{"clone", "-q"}
	for _, kv := range [][2]string{{"user.name", "Pat Example"}, {"user.email", email}, {"gc.auto", "0"},
		{"maintenance.auto", "false"}, {"commit.gpgsign", "false"}} {
		clone = append(clone, "-c", kv[0]+"="+kv[1])
	}
	gitCmd(t, w.home, append(clone, w.origin, dir)...)
	if err := os.MkdirAll(filepath.Join(dir, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "info", "exclude"), []byte(".abcd/.work.local/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cloneHomes[dir] = w.cloneHome(t, email)
	return dir
}

// cloneHome is the home email's clones run under: the world's own for the
// first email cloned, and one of its own, beneath it, for every other.
func (w *reserveWorld) cloneHome(t *testing.T, email string) string {
	t.Helper()
	key := strings.ToLower(email)
	if h, ok := w.people[key]; ok {
		return h
	}
	h := w.home
	if len(w.people) > 0 {
		h = filepath.Join(w.home, "people", strconv.Itoa(len(w.people)))
		if err := os.MkdirAll(h, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	w.people[key] = h
	return h
}

// harnessHome reports whether h is a HOME the world set (its own or a
// clone's), which reserveRun moves to the clone it runs in; a HOME the test
// set itself is left as it is.
func harnessHome(h string) bool {
	if h == worldHome {
		return true
	}
	for _, v := range cloneHomes {
		if v == h {
			return true
		}
	}
	return false
}

// remoteTip is the reservation branch's head on origin, "" when absent.
func (w *reserveWorld) remoteTip(t *testing.T, id string) string {
	t.Helper()
	return gitCmd(t, w.origin, "for-each-ref", "--format=%(objectname)", "refs/heads/abcd-reserved/"+id)
}

// reserveRun runs the CLI in dir and returns its exit code and both streams,
// less the line telling a fresh holder id's mint, which the first act under
// each clone's home prints (claim.MintNoticeLineForTest): the tests of that line
// read it through reserveRunRaw.
func reserveRun(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	code, stdout, stderr := reserveRunRaw(t, dir, args...)
	return code, stdout, withoutMintNotice(stderr)
}

// reserveRunRaw is reserveRun with stderr as the CLI wrote it.
func reserveRunRaw(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	t.Chdir(dir)
	if h := cmp.Or(cloneHomes[dir], worldHome); h != "" && harnessHome(os.Getenv("HOME")) {
		t.Setenv("HOME", h)
	}
	// --sweep --apply stands on its dry run (iss-2611281623098395): run it
	// first, as a person does, so the test reaches the --apply it tests. A
	// test of the gate runs the front door after this harness has set the
	// checkout and home (previewgate_apply_test.go).
	if dry := previewOf(args); dry != nil {
		Run(dry, io.Discard, io.Discard)
	}
	var stdout, stderr bytes.Buffer
	code := Run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// withoutMintNotice is s less each line telling a fresh holder id's mint.
func withoutMintNotice(s string) string {
	lines := strings.SplitAfter(s, "\n")
	out := lines[:0]
	for _, l := range lines {
		if !strings.HasPrefix(l, "abcd: minted a new holder id, ") {
			out = append(out, l)
		}
	}
	return strings.Join(out, "")
}

// reserveJSON is the --json document of one act.
type reserveJSON struct {
	Act             string   `json:"act"`
	Record          string   `json:"record"`
	Holder          string   `json:"holder"`
	Copy            string   `json:"copy"`
	Footprint       []string `json:"footprint"`
	ClaimedAt       string   `json:"claimed_at"`
	EffectiveExpiry string   `json:"effective_expiry"`
	Commit          string   `json:"commit"`
	Replaced        *struct {
		Holder          string `json:"holder"`
		Copy            string `json:"copy"`
		Commit          string `json:"commit"`
		EffectiveExpiry string `json:"effective_expiry"`
		Unreadable      string `json:"unreadable"`
	} `json:"replaced"`
}

func decodeReserve(t *testing.T, out string) reserveJSON {
	t.Helper()
	var got reserveJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("--json is not one JSON document: %v\n%s", err, out)
	}
	return got
}

const (
	octoMail  = "1234+octo@users.noreply.github.com"
	quinnMail = "99+quinn@users.noreply.github.com"
)

// TestReserveWithoutAFootprintIsRefused is C27: a reservation names the files
// the work will change, so one without --footprint is refused at exit 2 and
// nothing reaches origin.
func TestReserveWithoutAFootprintIsRefused(t *testing.T) {
	w := newReserveWorld(t)
	p := w.clone(t, "p", octoMail)
	code, stdout, stderr := reserveRun(t, p, "reserve", "iss-5")
	want := "abcd reserve: a reservation names the files the work will change: pass --footprint <path> once per path, a renewal of one you hold included; nothing was pushed"
	if code != 2 || !strings.Contains(stderr, want) {
		t.Fatalf("exit %d, stderr %q, stdout %q; want exit 2 and %q", code, stderr, stdout, want)
	}
	if tip := w.remoteTip(t, "iss-5"); tip != "" {
		t.Fatalf("a refused reservation reached origin: %s", tip)
	}
}

// TestReserveUsageErrorsAndExitCodes: the verb's operand and flag errors are
// usage errors at exit 2 that push nothing; a record held by another person is
// the back-off exit 3; a reservation that reaches origin exits 0.
func TestReserveUsageErrorsAndExitCodes(t *testing.T) {
	w := newReserveWorld(t)
	p := w.clone(t, "p", octoMail)
	q := w.clone(t, "q", quinnMail)

	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"bare", []string{"reserve"}, "abcd peers"},
		{"bare names the release", []string{"reserve"}, "or the release being cut (abcd reserve rel-vX.Y.Z)"},
		{"two operands", []string{"reserve", "iss-5", "iss-6", "--footprint", "a.go"}, "one record id"},
		{"release with a footprint", []string{"reserve", "iss-5", "--release", "--footprint", "a.go"}, "--release"},
		{"release with take-over", []string{"reserve", "iss-5", "--release", "--take-over"}, "--release"},
		{"release with a lease", []string{"reserve", "iss-5", "--release", "--lease", "1h"}, "--release"},
		{"not a reservable id", []string{"reserve", "spc-5", "--footprint", "a.go"}, "is not an issue or intent id"},
		{"bad footprint", []string{"reserve", "iss-5", "--footprint", "../escape"}, "is not a repository-relative path"},
		{"lease too long", []string{"reserve", "iss-5", "--footprint", "a.go", "--lease", "25h"}, "is outside 1m0s to 24h0m0s"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, _, stderr := reserveRun(t, p, tc.args...)
			if code != 2 || !strings.Contains(stderr, tc.want) {
				t.Fatalf("exit %d, stderr %q; want exit 2 naming %q", code, stderr, tc.want)
			}
			if tip := w.remoteTip(t, "iss-5"); tip != "" {
				t.Fatalf("a refused invocation reached origin: %s", tip)
			}
		})
	}

	code, stdout, stderr := reserveRun(t, p, "reserve", "iss-5", "--footprint", "a.go", "--lease", "90m")
	if code != 0 {
		t.Fatalf("P's reservation: exit %d\n%s%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "reserved iss-5") {
		t.Errorf("the reservation does not say what it did:\n%s", stdout)
	}
	code, _, stderr = reserveRun(t, q, "reserve", "iss-5", "--footprint", "b.go")
	if code != 3 || !strings.Contains(stderr, "iss-5 is reserved by "+heldBy(t, p)+" until") || !strings.Contains(stderr, "back off") {
		t.Fatalf("Q's reservation over P's live one: exit %d, stderr %q; want the back-off exit 3", code, stderr)
	}
	code, _, stderr = reserveRun(t, q, "reserve", "iss-5", "--release")
	if code != 2 || !strings.Contains(stderr, "not by you") {
		t.Fatalf("Q's release of P's reservation: exit %d, stderr %q; want exit 2", code, stderr)
	}
}

// TestReserveJSONForEachAct: --json reports the act, the record, the holder,
// the copy, the footprint and the effective expiry of a reservation, a
// renewal, a release and a release already made.
func TestReserveJSONForEachAct(t *testing.T) {
	w := newReserveWorld(t)
	p := w.clone(t, "p", octoMail)

	for _, step := range []struct {
		args []string
		act  string
	}{
		{[]string{"reserve", "itd-7", "--footprint", "internal/core/claim", "--footprint", "commands/reserve.md", "--json"}, "reserved"},
		{[]string{"reserve", "itd-7", "--footprint", "internal/core/claim", "--json"}, "renewed"},
		{[]string{"reserve", "itd-7", "--release", "--json"}, "released"},
		{[]string{"reserve", "itd-7", "--release", "--json"}, "already_released"},
	} {
		code, stdout, stderr := reserveRun(t, p, step.args...)
		if code != 0 {
			t.Fatalf("%v: exit %d\n%s%s", step.args, code, stdout, stderr)
		}
		got := decodeReserve(t, stdout)
		if got.Act != step.act || got.Record != "itd-7" || got.Holder != heldBy(t, p) || got.Copy != "this" ||
			len(got.Footprint) == 0 || got.EffectiveExpiry == "" || got.ClaimedAt == "" || got.Commit == "" || got.Replaced != nil {
			t.Fatalf("%v: payload %+v; want act %s for itd-7 held by P's holder id from this copy", step.args, got, step.act)
		}
		if got.Commit != w.remoteTip(t, "itd-7") {
			t.Fatalf("%v: payload names commit %s, origin holds %s", step.args, got.Commit, w.remoteTip(t, "itd-7"))
		}
	}
}

// TestReserveTakeOverNamesTheCopyReplaced is C52 at the front door: the same
// person's second copy is refused without --take-over (exit 3), and with it
// takes the reservation over, naming the copy it replaced as another copy and
// never printing either copy's key.
func TestReserveTakeOverNamesTheCopyReplaced(t *testing.T) {
	w := newReserveWorld(t)
	laptop := w.clone(t, "laptop", octoMail)
	cloud := w.clone(t, "cloud", octoMail)

	if code, stdout, stderr := reserveRun(t, laptop, "reserve", "iss-5", "--footprint", "a.go"); code != 0 {
		t.Fatalf("the laptop's reservation: exit %d\n%s%s", code, stdout, stderr)
	}
	code, _, stderr := reserveRun(t, cloud, "reserve", "iss-5", "--footprint", "a.go")
	if code != 3 || !strings.Contains(stderr, "you are already building iss-5 on another computer") || !strings.Contains(stderr, "--take-over") {
		t.Fatalf("the cloud copy without --take-over: exit %d, stderr %q; want the back-off naming --take-over", code, stderr)
	}

	code, text, stderr := reserveRun(t, cloud, "reserve", "iss-5", "--footprint", "a.go", "--take-over")
	if code != 0 || !strings.Contains(text, "took over iss-5") || !strings.Contains(text, "your copy on another computer") {
		t.Fatalf("the take-over: exit %d, stdout %q, stderr %q; want it to name the copy replaced", code, text, stderr)
	}
	code, raw, stderr := reserveRun(t, laptop, "reserve", "iss-5", "--footprint", "a.go", "--take-over", "--json")
	if code != 0 {
		t.Fatalf("taking it back: exit %d\n%s%s", code, raw, stderr)
	}
	got := decodeReserve(t, raw)
	if got.Act != "taken_over" || got.Copy != "this" || got.Replaced == nil || got.Replaced.Copy != "another" ||
		got.Replaced.Holder != heldBy(t, laptop) || got.Replaced.Commit == "" || got.Replaced.EffectiveExpiry == "" {
		t.Fatalf("payload %+v; want a take-over replacing P's other copy", got)
	}
	for _, dir := range []string{laptop, cloud} {
		key, err := os.ReadFile(filepath.Join(dir, ".abcd", ".work.local", "reservation", "copy-key"))
		if err != nil {
			t.Fatal(err)
		}
		k := strings.TrimSpace(string(key))
		if strings.Contains(text, k) || strings.Contains(raw, k) {
			t.Fatalf("a render printed a copy's key %s", k)
		}
	}
}

// TestReserveRendersCarryNoHostOrHomePath is C28 at the front door: the text
// and --json renders of an act, and a refusal quoting git's own reason about a
// remote under HOME, carry no home path and no host name.
func TestReserveRendersCarryNoHostOrHomePath(t *testing.T) {
	w := newReserveWorld(t)
	p := w.clone(t, "p", octoMail)
	host, _ := os.Hostname()

	check := func(label, out string) {
		t.Helper()
		noHomePath(t, w.home, out)
		if len(host) >= 4 && strings.Contains(out, host) {
			t.Fatalf("%s carries the host name %q:\n%s", label, host, out)
		}
	}
	_, text, stderr := reserveRun(t, p, "reserve", "iss-5", "--footprint", "a.go")
	check("the text render", text+stderr)
	_, raw, stderr := reserveRun(t, p, "reserve", "iss-5", "--footprint", "a.go", "--json")
	check("the --json render", raw+stderr)

	// origin moved away: git's reason names the path it could not read.
	if err := os.Rename(w.origin, w.origin+".gone"); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := reserveRun(t, p, "reserve", "iss-6", "--footprint", "a.go")
	if code != 2 || !strings.Contains(stderr, "could not read the reservations from origin") || !strings.Contains(stderr, "no reservation was made") {
		t.Fatalf("a missing origin: exit %d, stderr %q; want exit 2 naming the failed read", code, stderr)
	}
	check("the refusal", stdout+stderr)
	code, stdout, _ = reserveRun(t, p, "reserve", "iss-6", "--footprint", "a.go", "--json")
	if code != 2 {
		t.Fatalf("a missing origin under --json: exit %d", code)
	}
	check("the --json refusal", stdout)
}

// TestTheReservePageHintNamesTheRelease: the command page's argument hint
// names the release subject beside the record id, as the verb's help does.
func TestTheReservePageHintNamesTheRelease(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRootFromTest(t), "commands", "reserve.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if hint, ok := strings.CutPrefix(line, "argument-hint: "); ok {
			if !strings.Contains(hint, "rel-vX.Y.Z") {
				t.Fatalf("argument-hint %s; want it to name rel-vX.Y.Z", hint)
			}
			return
		}
	}
	t.Fatal("commands/reserve.md has no argument-hint")
}
