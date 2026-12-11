package cli

// drain_drive_newer.go is how a drive running from its private copy says that a
// newer abcd has arrived (iss-2612111527027414). A long-running command keeps
// running on the version it started on: an update of the installed file, a
// relink of a checkout's build or the build of a newer reviewed tip changes
// nothing the drive runs (runner.RunFromCopy). So that the person still learns
// of it, the drive compares, after a move and about hourly, the abcd it would
// start on now with the copy it runs, and says one grey line, on its screen and
// in its log, naming the version it runs, the newer one and the command that
// starts the drive again on it. Each newer build is said once.

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/dogfood"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// driveNewerEvery is how often a drive looks for a newer abcd, at most.
const driveNewerEvery = time.Hour

// driveNewer is the look's state for one drive.
type driveNewer struct {
	// running names the version the drive runs, and runningSum is its copy's digest.
	running, runningSum string
	// resume is the command that starts the drive again.
	resume string
	// candidate is where the abcd a start would run now stands, "" for none.
	candidate func() string
	now       func() time.Time
	last      time.Time
	// said is the digest of the newer build last said.
	said string
	// grey says one line on the screen in grey and in the log.
	grey func(string)
}

// newDriveNewer is the look for a drive that started from started and runs the
// copy at running. version is the release the drive's own build claims, "" for
// none. The first look comes driveNewerEvery after the start.
func newDriveNewer(home, repoRoot, started, running, version, resume string, grey func(string)) *driveNewer {
	sum := driveFileDigest(running)
	if version == "" {
		version = driveBuildName(started, sum)
	}
	n := &driveNewer{running: version, runningSum: sum, resume: resume, grey: grey, now: time.Now,
		candidate: func() string { return driveNewerCandidate(home, repoRoot, started) }}
	n.last = n.now()
	return n
}

// check looks, at most once in driveNewerEvery, and says a newer build once.
func (n *driveNewer) check() {
	if n == nil || n.grey == nil {
		return
	}
	now := n.now()
	if now.Sub(n.last) < driveNewerEvery {
		return
	}
	n.last = now
	path := n.candidate()
	if path == "" || n.runningSum == "" {
		return
	}
	sum := driveFileDigest(path)
	if sum == "" || sum == n.runningSum || sum == n.said {
		return
	}
	n.said = sum
	n.grey(driveLine + termsafe.Sanitize(fsutil.RedactHome(fmt.Sprintf(
		"a newer abcd is ready: this drive runs %s, and %s now stands at %s; the drive carries on with %s, and to move onto the newer one, stop the drive and type %s",
		n.running, driveBuildName(path, sum), path, n.running, n.resume))))
}

// driveNewerCandidate is where the abcd a start in repoRoot would run now
// stands: for a drive started from a dogfood build, the build of the reviewed
// tip the store last verified, "" while there is none (a commit's build never
// changes, so the file the drive started from says nothing); for any other, the
// file it started from.
func driveNewerCandidate(home, repoRoot, started string) string {
	if started == "" {
		return ""
	}
	if home != "" {
		store := filepath.Join(home, filepath.FromSlash(dogfood.StoreRelPath))
		if strings.HasPrefix(started, store+string(filepath.Separator)) {
			return dogfood.Resolve(home, repoRoot).Binary
		}
	}
	return started
}

// driveBuildName names the abcd build at path whose digest is sum: the release
// it claims, the commit of a dogfood build, or else its digest.
func driveBuildName(path, sum string) string {
	if tag, err := ahoy.ReleaseOfFile(path); err == nil {
		return tag
	}
	if commit := filepath.Base(filepath.Dir(path)); gitutil.IsFullSHA(commit) {
		return "the build of " + commit[:12]
	}
	if len(sum) >= 12 {
		return "the build " + sum[:12]
	}
	return "an abcd whose file cannot be read"
}

// driveRunningRelease is the release the drive's own build claims, "" for a
// source build.
func driveRunningRelease(f driveFlags) string {
	if f.self.Refusal != nil {
		return ""
	}
	return f.self.Version
}
