package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/runstop"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/core/update"
	"github.com/intentdriven/abcd/internal/core/vintage"
	"github.com/intentdriven/abcd/internal/core/writewall"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/surface/cli/testdata/interviewstub/stub"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/testshard"
)

// cliTestAsBinaryEnv marks a child process of this test binary that must act
// as the abcd binary rather than run the tests.
const cliTestAsBinaryEnv = "ABCD_CLI_TEST_AS_BINARY"

// shippedAhoyReleaseProvenance is ahoyReleaseProvenance as the binary ships it,
// kept before TestMain stands a stub in.
var shippedAhoyReleaseProvenance ahoy.ProvenanceCheck

// builtAbcd is abcd built from this checkout once for the whole package: the
// pre-push hook's work-in-progress tests run it as the attribution gate's
// outbound half, which the fixture clone cannot `go run`.
var builtAbcd gittest.Abcd

// TestMain defaults the ahoy build-vintage seam to a fresh, determinable,
// non-dogfood value for the whole package. runCLI executes the commands
// in-process through this unstamped go-test binary, so without the override
// every `ahoy install` exercised here would hit the itd-111 unknown-vintage
// refusal. It also keeps the agent tool's version reading off, so no test
// runs a vendor binary of the machine's own.
//
// It also keeps the developer's own ~/.abcd.noindex/rules.json out of every rules load
// a test did not lay a user layer out for: while HOME is still the process's
// own, the user layer reads as absent, and a test that sets HOME to a fixture
// gets that fixture's user layer (spc-23).
func TestMain(m *testing.M) {
	// Every folder a test makes is writable by its owner alone, whatever
	// umask the caller runs the tests under (testtemp_test.go).
	pinTestUmask()
	// A drive's lane runs these tests from a stage whose launch names the lane's
	// base commit, its declared paths and its writable folders, and the hooks
	// read those as the lane's own. No fixture here is that lane, so none of the
	// launch's names reaches a test, nor a child of one acting as the binary; a
	// test of a stage names its own with t.Setenv.
	for _, name := range []string{runner.StageBaseEnv, runner.StageWritesEnv,
		runner.StageDeclaredEnv, runner.StageProtectEnv, runner.StageHarnessEnv} {
		os.Unsetenv(name)
	}
	// Nor is any fixture an agent's session: the record writers refuse an
	// agent's write in a main working tree (iss-2612111035265445), and the
	// fixtures here are main working trees, so a run of these tests from an
	// agent host's shell would otherwise be refused where CI's is not. A test
	// of an agent's session sets its marker with t.Setenv.
	for _, name := range owedSessionMarkers {
		os.Unsetenv(name)
	}
	// Nor does a fixture ask for its runs to be protected, as this
	// repository's Makefile and scripts/abcd.sh do; a test of that says so
	// with t.Setenv.
	os.Unsetenv(writewall.ProtectEnv)
	os.Unsetenv(writewall.SkippedEnv)
	os.Unsetenv(writewall.WorksEnv)
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(k, "ABCD_STAGE_") {
			os.Unsetenv(k)
		}
	}
	// The verbs here read a stop from the fixture home each test names, and the
	// machine's own shared folder stops no test.
	runstop.AccountHome = os.UserHomeDir
	// So is the home the facilitator's mode reads the person's global
	// setting from, which in production is the account database's alone
	// (landing.AccountHome).
	landing.AccountHome = os.UserHomeDir
	// Nor is protect.off read under the account's home: a fixture's is its HOME.
	writewall.AccountHome = os.UserHomeDir
	// No test but one of the review sheet writes under the machine's own home
	// (land_sheet_test.go names its own).
	landing.SheetHome = func() (string, error) { return "", nil }
	runstop.WellKnownFolder = func() string { return "" }
	// No test here, nor a child of one acting as the binary, trims the
	// machine's own Go build cache through `ahoy worktree prune`. The shipping
	// value is kept so the wiring itself stays asserted, against a temporary
	// GOCACHE (ahoy_worktree_test.go).
	shippedWorktreeTrimCache = worktreeTrimCache
	worktreeTrimCache = func([]string, bool, time.Time) worktree.CacheTrim {
		return worktree.CacheTrim{Skipped: "a test stands in for the trim"}
	}
	// Nor does a lane any test makes start a detached trim, or stamp the marker
	// in whatever home the test runs under.
	shippedLaneOpened, loop.LaneOpened = loop.LaneOpened, nil
	// No drive a test starts copies this test binary into its fixture's local
	// tier: the copy's own test puts the shipping value back
	// (drain_drive_copy_test.go).
	shippedDriveRunFromCopy = driveRunFromCopy
	driveRunFromCopy = func(string) (func(), error) { return func() {}, nil }
	// No drive's end sweep here is skipped for the machine's own load: a test of
	// the skip stands its reading in (sweep_drive_end_test.go).
	shippedDriveRecordRunning = driveRecordRunning
	driveRecordRunning = func(io.Writer, runner.RunningDrive) func() { return func() {} }
	shippedSweepTooBusy = sweepTooBusy
	sweepTooBusy = func(context.Context) string { return "" }
	// No `ahoy install` here asks GitHub's attestations API or the Sigstore
	// TUF repository: a cache the fixtures bind is promoted through a
	// stand-in that accepts it, and the provenance tests put the shipping
	// check back over recorded bundles (ahoy_provenance_test.go). The shipping
	// value is kept so the wiring itself stays asserted.
	shippedAhoyReleaseProvenance = ahoyReleaseProvenance
	// No update here reads the plugin catalogue off the default branch: the
	// stand-in holds nothing, and the hold's own tests stand one in
	// (update_catalogue_test.go). The shipping value is kept so the wiring
	// itself stays asserted.
	shippedCatalogueHold = catalogueHold
	catalogueHold = func(string, bool) *update.Hold { return nil }
	// Nor does one here keep a held release in the machine's own home, or read
	// one from it: a test that set no HOME gets no record and writes none.
	machineHome := os.Getenv("HOME")
	readReleaseHeld = func() (copies.Held, bool) {
		if os.Getenv("HOME") == machineHome {
			return copies.Held{}, false
		}
		return ahoy.ReadReleaseHeld()
	}
	recordReleaseHeld = func(h copies.Held) error {
		if os.Getenv("HOME") == machineHome {
			return nil
		}
		return ahoy.RecordReleaseHeld(h)
	}
	removeReleaseHeld = func() error {
		if os.Getenv("HOME") == machineHome {
			return nil
		}
		return ahoy.RemoveReleaseHeld()
	}
	// No install here downloads abcd: the download question is offered only
	// with a downloader wired, and the download's own tests stand one in.
	ahoyDownloadRelease = nil
	ahoyReleaseProvenance = func(string, []byte) (string, error) {
		return "https://github.com/intentdriven/abcd/.github/workflows/release.yml@refs/heads/main", nil
	}
	// The fixtures' cache artefacts carry no Go build metadata, so the claim
	// a promotion holds them to is stood in as well; ahoy's own tests hold
	// the binding itself.
	ahoy.AcceptReleaseClaimsForTest()
	// The deep installability tier re-executes the running binary as its
	// isolated child. Under `go test` that binary is this test binary, so it
	// stands in for abcd when the runner marks it: the real subprocess path runs
	// in every test that reaches it, and no test runs the suite recursively.
	if actAsBinary(os.Getenv(cliTestAsBinaryEnv), os.Args[1:]) {
		os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr))
	}
	// The real spawn of the lane's trim re-executes this binary, which runs the
	// trim's verb, against the stand-in above, under the test's private home
	// (TestSpawnCacheTrimRunsTheVerbDetached).
	if os.Getenv(trimChildEnv) == "1" && len(os.Args) >= 4 && slices.Equal(os.Args[1:4], []string{"ahoy", "worktree", "trim-cache"}) {
		os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr))
	}
	// The AI-written interviews' tests put a stub runner on PATH as claude:
	// one built once from testdata/interviewstub, or, where no go is found
	// to build it, this binary, which plays the same stub instead of the
	// tests when started with the script named and claude's own print flag.
	if dir := os.Getenv(interviewStubScriptEnv); stub.Runs(dir, os.Args) {
		os.Exit(stub.Run(dir, os.Args, os.Stdout))
	}
	// The hidden key read's pseudo-terminal tests run `ahoy connect` as a
	// child on the terminal end (ahoy_connect_pty_test.go), and the
	// experiment's run it so too (experiment_screens_test.go).
	if actAsConnectChild(os.Getenv(connectPtyChildEnv), os.Args[1:]) ||
		actAsExperimentChild(os.Getenv(experimentChildEnv), os.Args[1:]) {
		// Each question says when its ENTER is admitted, so the test waits
		// for that rather than sleeping past the debounce.
		term.EnterReadyHook = func() { _, _ = os.Stderr.WriteString(enterReadyMarker) }
		settleExperimentChild()
		os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr))
	}
	// The package is too long for one test process under the preflight's
	// package budget on a loaded machine (iss-2610251004378066); each shard
	// runs this TestMain again and makes the set-up below for itself.
	if code, ok := testshard.Shard(); ok {
		os.Exit(code)
	}
	pageRunnerExtraEnv = []string{cliTestAsBinaryEnv + "=1"}
	// No test here reaches the machine's own GitHub login: one that did would
	// pass on a developer's machine and fail on CI, which has none.
	showGHLogin, err := gittest.HideGHLogin()
	if err != nil {
		panic(err)
	}
	// The machine's login shell never shapes a setup run here: with no shell
	// named, the shell-settings offer (itd-2610240919030303) is not raised,
	// and a test that wants it names one with t.Setenv.
	os.Setenv("SHELL", "")
	os.Unsetenv("ZDOTDIR")
	clearStageEnv()
	ahoy.SetCurrentVintageForTest(func() vintage.Current {
		return vintage.Current{Revision: "testvintage", Known: true}
	})
	// No install run here starts the machine's own agent tool to read its
	// version; the one test of that warning swaps in a stub reading.
	ahoy.NoHostVersionForTest()
	// No test runs the machine's own host to read its plugin help: the
	// copies' steps read this stand-in, the installed host's of 4 Dec 2026.
	ahoy.SetHostHelpForTest(copies.HostHelp{Found: true, Scoped: true})
	// No test runs the machine's own host: a test of the leveling stands a fake
	// host on PATH and puts hostStep back itself.
	runHostStep = refuseHost
	// No test sees the machine's own abcd on PATH: the copies reader takes the
	// first abcd there as the binary on the command path, which on a
	// developer's machine is a real release and on CI is none. A test that
	// wants one puts its own first on PATH.
	os.Setenv("PATH", pathWithoutAbcd(os.Getenv("PATH")))
	// Every install here runs under a fixture home with no harness folder,
	// some with PATH narrowed past git.
	ahoy.AssumeSetupBasicsForTest()
	// The hook shims run a PATH abcd only through directories owned by this
	// account or root and writable by no one else, every one up to the
	// filesystem root, and the fixtures put the binaries they run in the
	// temporary folder. Where the host's does not read so (/tmp on Linux is
	// writable by every account), the suite's temporary files go in a folder
	// of its own that does, removed when the suite ends.
	heldTemp, err := useHeldTempBase()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	// The fixture homes live in the temporary folder: the status-line trust
	// check takes that folder and those above it as judged, so an install
	// here can wire the status line, and judges every directory a test makes.
	ahoy.StatusLineTrustBelowTempForTest()
	// Nor does the walk above a project look past that folder: what lies above
	// it is the machine's, and in a folder moved into the home it holds the
	// person's own CLAUDE.md files, which an install here would name.
	ahoy.HostReachBelowTempForTest()
	// No hook run here names a session unless its test asks: naming reads
	// the machine's process table and writes a register into the home, and a
	// test that did not ask for either must see stdout exactly as before.
	// The naming tests swap in a fixture machine (hook_session_name_test.go).
	sessionNameMachine = func() (sessionname.Machine, bool) { return sessionname.Machine{}, false }
	// No waiter or implement status run here renews a run's reservation:
	// either would renew the runs of the checkout it runs in, and push their
	// renewals to its origin. The waiter's own tests swap in a fixture
	// (runsFixture), status's renewal test its own, and the loop's tests renew
	// runs of fixture repositories.
	loadRenewRuns = func(string) []loop.RunRenewal { return nil }
	statusRenewRuns = func(string, string) []loop.RunRenewal { return nil }
	real := os.Getenv("HOME")
	// The machine's own home is out of reach of every test that did not set
	// HOME itself: its rules.json (the rules loader) and its layered files,
	// an accepted oracle-routing.json among them, which would otherwise add a
	// routing line to a delegated verb's output on one machine and not another.
	testHome := func() (string, error) {
		if home := os.Getenv("HOME"); home != real {
			return home, nil
		}
		return "", nil
	}
	rules.SwapUserHomeForTest(testHome)
	// The layered loader needs a home to resolve the machine layer against,
	// and refuses loudly without one, so a test that set no HOME gets an empty
	// home of the suite's own.
	emptyHome, err := os.MkdirTemp("", "abcd-cli-test-home-")
	if err != nil {
		panic(err)
	}
	layered.SwapUserHomeForTest(func() (string, error) {
		if home := os.Getenv("HOME"); home != real {
			return home, nil
		}
		return emptyHome, nil
	})
	// The checkout the suite runs in is out of reach of the routing table
	// too (iss-2610311710599351). A verb resolves its roots from the working
	// directory, which for a test that never changed it is this package's
	// directory inside that checkout, so a table committed there (abcd's own
	// .abcd/config/oracle-routing.json) would put a routing notice in front of
	// a delegated verb's --json document. A test that lays out a table of its
	// own does it in a temporary repository it changes into, and keeps it.
	if cwd, err := os.Getwd(); err == nil {
		pinEnclosingRoutingLayer(cwd)
	}
	// Every refusal a test runs through Run is held to the refusal registry
	// (spc-2610301431108175 approach 5): one leaving with a code no reader
	// can resolve fails the binary (refusal_codes_test.go).
	refusalCodesBroken := installRefusalCodeCheck()
	// Every --json document a visible command renders is held to the next
	// steps' splice (spc-2610301431108175 step 6): one already carrying a
	// top-level next_steps, or one that is not an object from a command the
	// exemption list does not name, fails the binary (next_steps_test.go).
	nextStepsBroken := installNextStepsCheck()
	code := m.Run()
	if refusalCodesBroken() && code == 0 {
		code = 1
	}
	if nextStepsBroken() && code == 0 {
		code = 1
	}
	_ = os.RemoveAll(emptyHome)
	showGHLogin()
	builtAbcd.Remove()
	removeFixtureTemplates()
	removeInterviewStub()
	if heldTemp != "" {
		_ = os.RemoveAll(heldTemp)
	}
	os.Exit(code)
}

// pinEnclosingRoutingLayer drops the routing table's repository layer
// wherever it would be read at the repository root the layered resolver names
// for cwd, the checkout the suite runs in; every other root is read as it is.
// The root is judged by file identity, so a spelling of it through a symlink
// is dropped too. It returns the restore; with no root to name it pins
// nothing.
func pinEnclosingRoutingLayer(cwd string) (restore func()) {
	root := rules.Resolve(cwd).Root
	if root == "" {
		return func() {}
	}
	enclosing, err := os.Stat(root)
	if err != nil {
		return func() {}
	}
	return oracle.SwapRepoLayerRootForTest(func(repo string) string {
		if repo == "" {
			return ""
		}
		if fi, err := os.Stat(repo); err == nil && os.SameFile(fi, enclosing) {
			return ""
		}
		return repo
	})
}

// actAsBinary reports whether this test binary was started as the deep tier's
// child and must act as abcd rather than run the tests: the marker AND exactly
// the child's arguments (subprocessPageRunner runs `launch smoke-pages`), so a
// marker left in the environment of a test run never stands the suite down.
func actAsBinary(marker string, args []string) bool {
	return marker == "1" && len(args) == 2 && args[0] == "launch" && args[1] == "smoke-pages"
}

// TestActAsBinaryOnlyForTheSmokePagesChild: the marker alone never turns the
// test binary into abcd. An ambient marker in the environment of a `go test`
// run would otherwise run zero tests, print the status board and pass
// (iss-2609251902439148); only the deep tier's child invocation re-enters.
func TestActAsBinaryOnlyForTheSmokePagesChild(t *testing.T) {
	if !actAsBinary("1", []string{"launch", "smoke-pages"}) {
		t.Error("the deep tier's child must act as the abcd binary")
	}
	for _, args := range [][]string{
		{"-test.run=TestX", "-test.v"},
		{"-test.paniconexit0", "-test.timeout=10m0s"},
		{},
		{"launch", "smoke-pages", "extra"},
		{"launch"},
	} {
		if actAsBinary("1", args) {
			t.Errorf("the marker with %q must run the tests, not act as abcd", args)
		}
	}
	if actAsBinary("", []string{"launch", "smoke-pages"}) {
		t.Error("without the marker the binary always runs the tests")
	}
}

// pathWithoutAbcd is path less every folder holding an abcd.
func pathWithoutAbcd(path string) string {
	var keep []string
	for _, dir := range filepath.SplitList(path) {
		if _, err := os.Stat(filepath.Join(dir, "abcd")); err == nil {
			continue
		}
		keep = append(keep, dir)
	}
	return strings.Join(keep, string(os.PathListSeparator))
}
