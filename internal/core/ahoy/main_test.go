package ahoy

import (
	"os"
	"testing"

	"github.com/intentdriven/abcd/internal/core/runstop"
	"github.com/intentdriven/abcd/internal/core/shellpath"
	"github.com/intentdriven/abcd/internal/core/vintage"
)

// TestMain defaults the build-vintage seam to a fresh, determinable, non-dogfood
// value for the whole package. A go-test binary is itself unstamped, so without
// this every install path would hit the itd-111 unknown-vintage refusal; tests
// that exercise the refusal or the notice override the seam per-test.
// stubCopyRelease is the release every fixture copy claims to be.
const stubCopyRelease = "v0.13.4"

func TestMain(m *testing.M) {
	runstop.AccountHome = os.UserHomeDir
	currentVintage = func() vintage.Current {
		return vintage.Current{Revision: "testvintage", Known: true}
	}
	// No test runs the machine's own agent tool to read its version; the
	// version test puts the real reading back over a fake command.
	NoHostVersionForTest()
	// The fixture homes hold no harness folder, many tests narrow PATH past
	// git, and the machine running the tests may have no assistant on PATH;
	// the basics test swaps each check per case (setup_basics_test.go).
	AssumeSetupBasicsForTest()
	// The fixtures standing for a release binary are shell scripts with no Go
	// build metadata; the copy's claimed release is stood in, and the reader's
	// own tests call it directly (cold_cache_adopt_provenance_test.go).
	copyRelease = func([]byte) (string, error) { return stubCopyRelease, nil }
	// For the same reason, every fixture is taken as the build of the release
	// it is promoted as; the binding's own tests put the real check back
	// (release_claim_test.go).
	checkReleaseClaim = func([]byte, string) error { return nil }
	// No test plans against, or edits, the machine's own shell settings: the
	// shell-settings offer sees no shell it edits unless a test names one
	// (shell_path_test.go).
	shellEnv = func() shellpath.Env {
		e := shellpath.CurrentEnv()
		e.Shell, e.ZDotDir = "", ""
		return e
	}
	// The fixtures live in the host's temporary folder, or under GOTMPDIR,
	// whose modes, and those of the directories above them, no test chooses:
	// /tmp on Linux is writable by every account. The status-line trust check
	// takes those folders and those above them as judged and judges every
	// directory a test makes (statusline_trust_walk_test.go holds the shipped
	// value to none). Those it makes come out writable by their owner alone,
	// whatever umask the caller runs the tests under.
	pinTestUmask()
	shippedStatusLineWalkCeilings = statusLineWalkCeilings
	shippedHostReachCeilings = hostReachCeilings
	StatusLineTrustBelowTempForTest()
	defaultInstallSeams = installSeams()
	os.Exit(m.Run())
}
