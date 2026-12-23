package loop

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/intentdriven/abcd/internal/core"
)

// The records commit's text carries prose a model composed (the receipt's
// resolution note and grounds, the audit's verdict), so it discloses that
// model and is made with the repository's hooks running; these tests hold the
// landing to both (iss-2609301046433372's finding, the review's ll1).

// TestTheRecordsCommitTrailerIsTheReceiptsModel: the trailer is the model the
// lane's receipt reported, in the vendor form the attribution gate takes.
func TestTheRecordsCommitTrailerIsTheReceiptsModel(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	f.model = "claude-mythos-7[1m]"
	f.validatedOnce(t)
	f.step(t)
	f.step(t)
	l := currentLane(t, f.repo, f.runID)
	msg := f.repo.Git("-C", l.Worktree, "log", "-1", "--format=%B", l.HeadSHA)
	if !slices.Contains(strings.Split(msg, "\n"), "Assisted-by: Claude:claude-mythos-7[1m]") || strings.Contains(msg, "Assisted-by: None") {
		t.Fatalf("the records commit discloses the receipt's model, never None:\n%s", msg)
	}
}

// TestALandingWhoseReceiptReportsNoModelIsRefused: with no model to disclose
// (a receipt verified before the model was required, whose file and route
// report none either), the records commit is not made, and nothing is written
// in the lane's worktree; the refusal names the missing value.
func TestALandingWhoseReceiptReportsNoModelIsRefused(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.validatedOnce(t)
	setModel(t, f, "", nil, true)
	head := l.HeadSHA
	f.step(t) // prepare
	_, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
	r := mustRefusal(t, err)
	if r.Stage != string(StageLand) || !strings.Contains(r.Reason, "model") || !strings.Contains(r.Remedy, "model") {
		t.Fatalf("a landing with no reported model is refused naming the model: %+v", r)
	}
	l = currentLane(t, f.repo, f.runID)
	if l.HeadSHA != head {
		t.Fatalf("no records commit is made without a model: head %s, was %s", l.HeadSHA, head)
	}
	if dirty := f.repo.Git("-C", l.Worktree, "status", "--porcelain"); dirty != "" {
		t.Fatalf("the refusal comes before any record is written:\n%s", dirty)
	}
}

// TestAssistedByTrailers: a bare Claude model id takes the vendor prefix, a
// vendor-qualified id is kept, and a missing or unrecognised one is refused.
func TestAssistedByTrailers(t *testing.T) {
	for _, tc := range []struct {
		models []string
		want   string
		gap    bool
	}{
		{[]string{"claude-opus-5-5"}, "Assisted-by: Claude:claude-opus-5-5", false},
		{[]string{"claude-opus-5[1m]"}, "Assisted-by: Claude:claude-opus-5[1m]", false},
		{[]string{"Claude:claude-opus-5-5"}, "Assisted-by: Claude:claude-opus-5-5", false},
		{[]string{"claude-a", "claude-b", "claude-a"}, "Assisted-by: Claude:claude-a\nAssisted-by: Claude:claude-b", false},
		{[]string{"ExampleVendor:model-1"}, "Assisted-by: ExampleVendor:model-1", false},
		{nil, "", true},
		{[]string{""}, "", true},
		{[]string{"claude-a", ""}, "", true},
		{[]string{"a-model"}, "", true},
		{[]string{"claude-a\nAssisted-by: None"}, "", true},
		{[]string{"None"}, "", true},
	} {
		var rs []ReceiptRecord
		for _, m := range tc.models {
			rs = append(rs, ReceiptRecord{Role: RoleImplementer, Receipt: "r.json", Model: m})
		}
		got, gap := assistedByTrailers(rs)
		if (gap != "") != tc.gap || strings.Join(got, "\n") != tc.want {
			t.Errorf("%q: got %q (gap %q), want %q (gap %v)", tc.models, got, gap, tc.want, tc.gap)
		}
	}
}

// installHook writes an executable hook of the repository's, in its common git
// directory, where every worktree's commit runs it, and accepts it for the
// run as the person who installed it would: a hook added mid-run otherwise
// stops the next step at the run tripwire (configwatch.go).
func installHook(t *testing.T, f *landFixture, name, body string) string {
	t.Helper()
	common := strings.TrimSpace(f.repo.Git("rev-parse", "--path-format=absolute", "--git-common-dir"))
	dir := filepath.Join(common, "hooks")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	acceptHook(t, f)
	return p
}

// acceptHook accepts the run's changed configuration after a hook was written.
func acceptHook(t *testing.T, f *landFixture) {
	t.Helper()
	if _, err := AcceptConfigChange(f.repo.Root(), f.runID, Options{}); err != nil {
		t.Fatal(err)
	}
}

// TestARefusingCommitMsgHookStopsTheLanding: the records commit runs the
// repository's commit-msg hook (the outbound gate); a hook that refuses stops
// the landing loudly with no commit made, and the landing resumes once the
// hook is satisfied.
func TestARefusingCommitMsgHookStopsTheLanding(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.validatedOnce(t)
	head := l.HeadSHA
	seen := filepath.Join(t.TempDir(), "seen")
	hook := installHook(t, f, "commit-msg", "#!/bin/sh\ncat \"$1\" > '"+seen+"'\necho 'commit-msg: refused by the test' >&2\nexit 1\n")
	f.step(t) // prepare
	_, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
	r := mustRefusal(t, err)
	if r.Stage != string(StageLand) || !strings.Contains(r.Reason, "refused by the test") {
		t.Fatalf("a refusing commit-msg hook stops the landing, naming what it said: %+v", r)
	}
	if b, err := os.ReadFile(seen); err != nil || !strings.Contains(string(b), "Assisted-by: Claude:claude-mythos-5") {
		t.Fatalf("the hook judged the records commit's message: %q %v", b, err)
	}
	if got := currentLane(t, f.repo, f.runID); got.HeadSHA != head || got.Landing.RecordsDone {
		t.Fatalf("no records commit is made over a refusing hook: %+v", got.Landing)
	}

	if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	acceptHook(t, f)
	f.step(t)
	l = currentLane(t, f.repo, f.runID)
	if l.HeadSHA == head || !l.Landing.RecordsDone {
		t.Fatalf("the landing resumes once the hook passes: %+v", l.Landing)
	}
	msg := f.repo.Git("-C", l.Worktree, "log", "-1", "--format=%B", l.HeadSHA)
	for _, want := range []string{"Delivers: itd-10", "Resolves: " + f.issue, "Assisted-by: Claude:claude-mythos-5"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("the resumed records commit carries %q:\n%s", want, msg)
		}
	}
}

// checkoutRoot is the checkout this package is tested in, whose gates and hooks
// the tests below run.
func checkoutRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// outboundAbcd is ./cmd/abcd built from this checkout once per test process, for
// the tests that judge a message through the repository's own scripts and hook.
// The link alone takes seconds, and each such test, and the commit-msg hook each
// time it ran, built it afresh (iss-2612031237052170).
var outboundAbcd struct {
	once     sync.Once
	dir, bin string
	out      []byte
	err      error
}

// builtAbcd is that binary, built on first use from root before any fixture moves
// HOME (and the build cache with it). It goes in a directory of this process's own
// beside the test binary, which under go test is the go command's work directory:
// TestMain removes it at a normal exit, and the go command removes the work
// directory however this process ends, a timeout or a crash included, when no Go
// code here runs to do it. Where that directory cannot be written, the system's
// temporary directory takes it, removed by TestMain alone.
func builtAbcd(t *testing.T, root string) string {
	t.Helper()
	outboundAbcd.once.Do(func() {
		var dir string
		var err error
		if exe, xerr := os.Executable(); xerr == nil {
			dir, err = os.MkdirTemp(filepath.Dir(exe), "loop-abcd-")
		}
		if dir == "" {
			if dir, err = os.MkdirTemp("", "loop-abcd-"); err != nil {
				outboundAbcd.err = err
				return
			}
		}
		outboundAbcd.dir, outboundAbcd.bin = dir, filepath.Join(dir, "abcd")
		// -buildvcs=false as the hook builds it: nothing it judges reads the stamp.
		build := exec.Command("go", "build", "-buildvcs=false", "-o", outboundAbcd.bin, "./cmd/abcd")
		build.Dir = root
		outboundAbcd.out, outboundAbcd.err = build.CombinedOutput()
	})
	if outboundAbcd.err != nil {
		t.Fatalf("building abcd from this checkout: %v\n%s", outboundAbcd.err, outboundAbcd.out)
	}
	return outboundAbcd.bin
}

// removeBuiltAbcd deletes the binary; TestMain calls it once the tests have run.
func removeBuiltAbcd() {
	if outboundAbcd.dir != "" {
		_ = os.RemoveAll(outboundAbcd.dir)
	}
}

// goHandingOver is a directory holding a go that answers the commit-msg hook's
// `go build ... -o <out> ./cmd/abcd` with a copy of bin, and runs the real go for
// everything else, the hook's `go env GOFLAGS` among them. The hook's own build is
// githook_commitmsg_test.go's subject (internal/surface/cli); here it would only
// link the same binary again on every commit the hook judges.
func goHandingOver(t *testing.T, bin string) string {
	t.Helper()
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	if real, err = filepath.Abs(real); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	body := "#!/bin/sh\n" +
		"if [ \"$1\" = build ]; then\n" +
		"  out=; prev=; last=\n" +
		"  for a in \"$@\"; do\n" +
		"    if [ \"$prev\" = -o ]; then out=$a; fi\n" +
		"    prev=$a; last=$a\n" +
		"  done\n" +
		"  if [ -n \"$out\" ] && [ \"$last\" = ./cmd/abcd ]; then\n" +
		"    exec /bin/cp '" + bin + "' \"$out\"\n" +
		"  fi\n" +
		"fi\n" +
		"exec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// passesRS004Message runs RS004's message half, which the commit-msg hook runs,
// over msg.
func passesRS004Message(t *testing.T, root, msg string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "msg")
	if err := os.WriteFile(file, []byte(msg), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", filepath.Join(root, "scripts", "check-issue-resolution.sh"), "message", file)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("RS004's message half passes the records commit's message: %v\n%s\n%s", err, out, msg)
	}
}

// TestTheLandedRangePassesTheAttributionGate runs the repository's own
// attribution gate over the range the landing added to the lane, and RS004's
// message half over the records commit's message, for a build's lane and for a
// drain's (iss-2611121820103102).
func TestTheLandedRangePassesTheAttributionGate(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("the attribution gate is a bash script")
	}
	root := checkoutRoot(t)
	// The gate's session-URL half runs `abcd lint outbound`; the checker is
	// built from this checkout, before a fixture moves HOME (and the build
	// cache with it).
	bin := builtAbcd(t, root)
	gate := func(l Lane, args ...string) ([]byte, error) {
		cmd := exec.Command("bash", append([]string{filepath.Join(root, "scripts", "check-attribution.sh")}, args...)...)
		cmd.Dir = l.Worktree
		cmd.Env = append(os.Environ(), "ABCD_OUTBOUND_BIN="+bin)
		return cmd.CombinedOutput()
	}
	// landed makes the records commit of a lane at its first landing step and
	// passes the range it added through the gate; it returns the commit's message.
	landed := func(t *testing.T, f *landFixture, l Lane) (Lane, string) {
		t.Helper()
		implHead := l.HeadSHA
		f.step(t)
		f.step(t)
		l = currentLane(t, f.repo, f.runID)
		if l.HeadSHA == implHead {
			t.Fatal("the landing made no records commit")
		}
		if out, err := gate(l, "commits", implHead, l.HeadSHA); err != nil {
			t.Fatalf("the attribution gate passes the landed range %s..%s: %v\n%s", shortSHA(implHead), shortSHA(l.HeadSHA), err, out)
		}
		return l, f.repo.Git("-C", l.Worktree, "log", "-1", "--format=%B", l.HeadSHA)
	}
	// pullRequestBody walks the lane to its pull request and passes the body,
	// as the forge received it, through the gate's body check
	// (iss-2610020727177336); it returns the body.
	pullRequestBody := func(t *testing.T, f *landFixture, l Lane) string {
		t.Helper()
		preflighted(t, l, l.HeadSHA)
		f.step(t) // push
		f.step(t) // pull request
		held := filepath.Join(f.gh, "body.md")
		b, _ := os.ReadFile(held)
		if out, err := gate(l, "body", held); err != nil {
			t.Fatalf("the attribution gate passes the pull request's body: %v\n%s\n%s", err, out, b)
		}
		return string(b)
	}

	t.Run("a build's lane", func(t *testing.T) {
		f := newLandFixture(t, queueRuleset("MERGE"))
		l, msg := landed(t, f, f.validatedOnce(t))
		// The records commit carries the run's admission (itd-2610301850454860), and
		// RS004's message half, which the commit-msg hook runs, accepts its message
		// for both an admission naming the spec and one naming an issue it declares.
		if !strings.Contains(msg, "\nAdmitted-by: build spc-1\n") {
			t.Fatalf("the records commit carries the admission:\n%s", msg)
		}
		passesRS004Message(t, root, msg)
		passesRS004Message(t, root, strings.Replace(msg, "Admitted-by: build spc-1", strings.Join(admittedTrailers(Admitted{Kind: "build", Record: "iss-2609300000000999"}, nil), "\n"), 1))

		// A body naming two models passes the body check as well.
		pullRequestBody(t, f, l)
		two := filepath.Join(t.TempDir(), "two.md")
		st, err := ReadState(f.repo.Root(), f.runID)
		if err != nil {
			t.Fatal(err)
		}
		body := prBody(st, currentLane(t, f.repo, f.runID), []string{"Assisted-by: Claude:claude-a", "Assisted-by: ExampleVendor:model-1"})
		if err := os.WriteFile(two, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if out, err := gate(l, "body", two); err != nil {
			t.Fatalf("the attribution gate passes a body naming two models: %v\n%s\n%s", err, out, body)
		}
	})

	// A drain's lane is admitted under the drain's rule record and resolves the
	// issue it fixed: the message both gates read is the one the drain's own
	// landing composed, not a build's with a line swapped.
	t.Run("a drain's lane", func(t *testing.T) {
		f := drainLandFixture(t)
		l, msg := landed(t, f, f.walkIssueLaneToLand(t))
		want := []string{"Resolves: " + f.issue, drainRule.Trailer(), "Assisted-by: Claude:" + issueLaneWriterModel}
		if got := trailerBlock(msg); !slices.Equal(got, want) {
			t.Fatalf("the drain lane's records commit's trailers are %q, want %q:\n%s", got, want, msg)
		}
		passesRS004Message(t, root, msg)
		if body := pullRequestBody(t, f, l); !strings.Contains(body, "\n"+drainRule.Trailer()+"\n") {
			t.Fatalf("the drain lane's pull request's body carries its admission:\n%s", body)
		}
	})
}

// TestADrainLanesRecordsCommitPassesTheRepositorysCommitMsgHook makes a drain
// lane's records commit through this repository's own commit-msg hook
// (.githooks/commit-msg), installed in the fixture the way a hooks dispatcher
// installs it: a hook of the fixture's that runs the committed one by its path
// in this checkout, so the hook finds the abcd source beside itself. The
// commit is made, so the hook passed the message with its drain admission
// trailer; the same hook then refuses that message with a tool's footer added,
// so the pass was a judgement and not a hook that judged nothing
// (iss-2611121820103102). The fixture's repository is not this one, so the hook
// runs its outbound half and leaves RS004's message half, which it runs for
// this repository alone, to the test above.
func TestADrainLanesRecordsCommitPassesTheRepositorysCommitMsgHook(t *testing.T) {
	for _, tool := range []string{"bash", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("the commit-msg hook is a bash script that builds abcd: no %s", tool)
		}
	}
	root := checkoutRoot(t)
	committed := filepath.Join(root, ".githooks", "commit-msg")
	if st, err := os.Stat(committed); err != nil || st.Mode()&0o111 == 0 {
		t.Fatalf("the repository's commit-msg hook is an executable file: %v", err)
	}
	// The hook builds ./cmd/abcd with the committer's go, which here hands it the
	// binary this process built once. The caches are named before the fixture
	// moves HOME, so the go the hook still runs for its GOFLAGS neither reads a
	// cache afresh nor fetches a module.
	shim := goHandingOver(t, builtAbcd(t, root))
	out, err := exec.Command("go", "env", "GOCACHE", "GOMODCACHE").Output()
	caches := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil || len(caches) != 2 || caches[0] == "" || caches[1] == "" {
		t.Fatalf("reading go's caches: %v %q", err, out)
	}
	t.Setenv("GOCACHE", caches[0])
	t.Setenv("GOMODCACHE", caches[1])

	f := drainLandFixture(t)
	l := f.walkIssueLaneToLand(t)
	head := l.HeadSHA
	log := t.TempDir()
	seen, said, exit := filepath.Join(log, "seen"), filepath.Join(log, "said"), filepath.Join(log, "exit")
	hook := installHook(t, f, "commit-msg", "#!/bin/sh\ncat \"$1\" > '"+seen+"'\nPATH='"+shim+"':\"$PATH\" '"+committed+"' \"$@\" 2> '"+said+"'\nrc=$?\necho \"$rc\" > '"+exit+"'\ncat '"+said+"' >&2\nexit \"$rc\"\n")
	f.step(t) // prepare
	if _, err := advance(f.repo.Root(), f.runID, f.stages, Options{}); err != nil {
		b, _ := os.ReadFile(said)
		t.Fatalf("the records commit passes the repository's commit-msg hook: %v\n%s", err, b)
	}
	l = currentLane(t, f.repo, f.runID)
	if l.HeadSHA == head || !l.Landing.RecordsDone {
		t.Fatalf("the records commit is made through the hook: %+v", l.Landing)
	}
	msg := f.repo.Git("-C", l.Worktree, "log", "-1", "--format=%B", l.HeadSHA)
	want := []string{"Resolves: " + f.issue, drainRule.Trailer(), "Assisted-by: Claude:" + issueLaneWriterModel}
	if got := trailerBlock(msg); !slices.Equal(got, want) {
		t.Fatalf("the records commit's trailers are %q, want %q:\n%s", got, want, msg)
	}
	judged, err := os.ReadFile(seen)
	if err != nil || strings.TrimRight(string(judged), "\n") != strings.TrimRight(msg, "\n") {
		t.Fatalf("the hook judged the message the commit records: %v\n%s", err, judged)
	}
	if rc, err := os.ReadFile(exit); err != nil || strings.TrimSpace(string(rc)) != "0" {
		b, _ := os.ReadFile(said)
		t.Fatalf("the repository's hook ran to a pass: exit %q %v\n%s", rc, err, b)
	}

	// The same hook, in the same worktree and environment, refuses the message
	// once it carries a tool's footer.
	bad := filepath.Join(log, "bad")
	footer := "🤖 Generated with [Some Tool](https://sometool.dev)" // abcd-lint:allow
	if err := os.WriteFile(bad, []byte(strings.TrimRight(msg, "\n")+"\n\n"+footer+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(hook, bad)
	cmd.Dir = l.Worktree
	if refused, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(refused), "breaks the outbound policy") {
		t.Fatalf("the installed hook refuses the message with a tool's footer: %v\n%s", err, refused)
	}
}

// TestThePullRequestBodyEndsWithTheLabelAndTheModels is ruling R4 (the
// technical facilitator, 2026-10-02): the pull request's description ends with
// the abcd label, abcd having composed it from the run's records, and then one
// Assisted-by: line per distinct model the lane's receipts name, in the order
// first reported, since the change it describes carries those models' work and
// a squash merge may adopt the body as its message.
func TestThePullRequestBodyEndsWithTheLabelAndTheModels(t *testing.T) {
	st := State{RunID: "run-1", Intent: "itd-10", Spec: "spc-1"}
	lane := Lane{ID: "lane-1", SpecStep: 1, StepTitle: "The widget", Branch: "abcd/lane-1",
		Landing:  &Landing{Closes: true},
		Resolves: []Resolution{{Issue: "iss-1", Commit: strings.Repeat("a", 40)}}}
	label := "Assisted-by: abcd:" + core.Version
	if core.Version != "dev" || composedAssistedBy() != label {
		t.Fatalf("the test binary is a development build whose label is %q, got %q (version %q)", label, composedAssistedBy(), core.Version)
	}
	for _, tc := range []struct {
		name   string
		models []string
		want   []string
	}{
		{"zero models", nil, []string{"", "Delivers: itd-10", "Resolves: iss-1", label}},
		{"one model", []string{"Assisted-by: Claude:claude-a"},
			[]string{"", "Delivers: itd-10", "Resolves: iss-1", label, "Assisted-by: Claude:claude-a"}},
		{"two models", []string{"Assisted-by: Claude:claude-a", "Assisted-by: ExampleVendor:model-1"},
			[]string{"", "Delivers: itd-10", "Resolves: iss-1", label, "Assisted-by: Claude:claude-a", "Assisted-by: ExampleVendor:model-1"}},
	} {
		body := prBody(st, lane, tc.models)
		if !strings.HasSuffix(body, "\n") {
			t.Errorf("%s: the body ends with a newline: %q", tc.name, body)
		}
		lines := strings.Split(strings.TrimSuffix(body, "\n"), "\n")
		if len(lines) < len(tc.want) || !slices.Equal(lines[len(lines)-len(tc.want):], tc.want) {
			t.Errorf("%s: the body's trailing lines are %q, want %q:\n%s", tc.name, lines[max(0, len(lines)-len(tc.want)):], tc.want, body)
		}
	}
	// An issue lane, which delivers nothing, still ends with the disclosure.
	issue := prBody(State{RunID: "run-1", Key: eligibleIssue}, Lane{ID: "lane-1", StepTitle: "The renderer panics",
		Resolves: []Resolution{{Issue: eligibleIssue, Commit: strings.Repeat("a", 40)}}}, []string{"Assisted-by: Claude:claude-a"})
	if !strings.HasSuffix(issue, "\n\nResolves: "+eligibleIssue+"\n"+label+"\nAssisted-by: Claude:claude-a\n") {
		t.Errorf("an issue lane's body ends with the label and the model:\n%s", issue)
	}
}

// TestAPullRequestWhoseReceiptsNameNoModelIsNotOpened: the body's disclosure is
// settled from the lane's receipts before the forge is called, as the records
// commit's is, so a receipt that names no model, or names abcd, refuses the step
// and no pull request is opened. The records commit settles this first on a
// lane that records something; the pull request settles it for itself, because
// a lane that moves no record makes a records commit under abcd's label alone.
func TestAPullRequestWhoseReceiptsNameNoModelIsNotOpened(t *testing.T) {
	for _, model := range []string{"", "abcd:dev"} {
		f := newLandFixture(t, queueRuleset("MERGE"))
		f.validatedOnce(t)
		f.step(t)
		f.step(t)
		l := currentLane(t, f.repo, f.runID)
		preflighted(t, l, l.HeadSHA)
		f.step(t) // push
		// The receipt's file reports the same, so reading it again mends
		// nothing.
		setModel(t, f, model, nil, true)
		_, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
		r := mustRefusal(t, err)
		if r.Stage != string(StageLand) || !strings.Contains(r.Reason, "model") || !strings.Contains(r.Remedy, "model") {
			t.Fatalf("model %q: the pull request's step is refused naming the model: %+v", model, r)
		}
		if strings.Contains(f.ghLog(t), "pr create") {
			t.Fatalf("model %q: no pull request is opened without a model to disclose:\n%s", model, f.ghLog(t))
		}
	}
}

// TestTheRecordsCommitRunsHooksUnderTheRepositorysOwnSettings: the records
// commit is a local command, so a hook of the repository's runs under the
// settings the person's own git gives it: none of the networked runner's
// low-speed bounds reach it through GIT_CONFIG_PARAMETERS, and no ssh command
// is injected (abcd never changes how a repository works).
func TestTheRecordsCommitRunsHooksUnderTheRepositorysOwnSettings(t *testing.T) {
	t.Setenv("GIT_SSH_COMMAND", "")
	os.Unsetenv("GIT_SSH_COMMAND")
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.validatedOnce(t)
	head := l.HeadSHA
	env := filepath.Join(t.TempDir(), "env")
	installHook(t, f, "post-commit", "#!/bin/sh\n{ printf 'ssh=%s\\n' \"$GIT_SSH_COMMAND\"; printf 'params=%s\\n' \"$GIT_CONFIG_PARAMETERS\"; } > '"+env+"'\n")
	f.step(t) // prepare
	f.step(t) // records
	if l = currentLane(t, f.repo, f.runID); l.HeadSHA == head || !l.Landing.RecordsDone {
		t.Fatalf("no records commit was made: %+v", l.Landing)
	}
	b, err := os.ReadFile(env)
	if err != nil {
		t.Fatalf("the post-commit hook did not run for the records commit: %v", err)
	}
	if got := string(b); !strings.Contains(got, "ssh=\n") || strings.Contains(strings.ToLower(got), "lowspeed") {
		t.Fatalf("the records commit's hook saw %q; want no ssh command and no low-speed bounds", got)
	}
}
