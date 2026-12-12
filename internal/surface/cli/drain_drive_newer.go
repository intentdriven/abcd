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
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/dogfood"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// driveNewerEvery is how often a drive looks for a newer abcd, at most.
const driveNewerEvery = time.Hour

// driveNewer is the look's state for one drive.
type driveNewer struct {
	// running names the version the drive runs, tag is the release its build
	// claims ("" for none), and runningSum is its copy's digest.
	running, tag, runningSum string
	// resume is the command that starts the drive again.
	resume string
	// candidate is where the abcd a start would run now stands, "" for none,
	// and whether it is the build of the reviewed tip the dogfood store verified.
	candidate func() (path string, tip bool)
	now       func() time.Time
	last      time.Time
	// said is the digest of the build last said.
	said string
	// grey says one line on the screen in grey and in the log.
	grey func(string)
}

// newDriveNewer is the look for a drive that started from started and runs the
// copy at running. version is the release the drive's own build claims, "" for
// none. The first look comes driveNewerEvery after the start.
func newDriveNewer(home, repoRoot, started, running, version, resume string, grey func(string)) *driveNewer {
	sum := driveFileDigest(running)
	name := version
	if name == "" {
		name = driveBuildName(started, sum)
	}
	n := &driveNewer{running: name, tag: version, runningSum: sum, resume: resume, grey: grey, now: time.Now,
		candidate: func() (string, bool) { return driveNewerCandidate(home, repoRoot, started) }}
	n.last = n.now()
	return n
}

// check looks, at most once in driveNewerEvery, and says a changed build once.
// It calls the build newer only where that is known: the dogfood store verified
// it as the reviewed tip, or the release its file claims is later than the one
// the drive runs; a file changed any other way is said to have changed, and no
// more, since what a file claims of itself is not checked here.
func (n *driveNewer) check() {
	if n == nil || n.grey == nil {
		return
	}
	now := n.now()
	if now.Sub(n.last) < driveNewerEvery {
		return
	}
	n.last = now
	path, tip := n.candidate()
	if path == "" || n.runningSum == "" {
		return
	}
	sum := driveFileDigest(path)
	if sum == "" || sum == n.runningSum || sum == n.said {
		return
	}
	n.said = sum
	claims, _ := ahoy.ReleaseOfFile(path)
	newer := tip || (n.tag != "" && claims != "" && !strings.ContainsAny(claims, "-+") && ahoy.ReleaseOlder(n.tag, claims))
	line := fmt.Sprintf("the abcd at %s has changed: this drive runs %s and carries on with it; to run what stands there now, stop the drive and type %s",
		path, n.running, n.resume)
	if newer {
		line = fmt.Sprintf("a newer abcd is ready: this drive runs %s, and %s now stands at %s; the drive carries on with %s, and to move onto the newer one, stop the drive and type %s",
			n.running, driveBuildName(path, sum), path, n.running, n.resume)
	}
	n.grey(driveLine + termsafe.Sanitize(fsutil.RedactHome(line)))
}

// driveNewerCandidate is where the abcd a start in repoRoot would run now
// stands: for a drive started from a dogfood build, the build of the reviewed
// tip the store last verified, tip true, "" while there is none (a commit's
// build never changes, so the file the drive started from says nothing); for
// any other, the file it started from.
func driveNewerCandidate(home, repoRoot, started string) (string, bool) {
	if started == "" {
		return "", false
	}
	if home != "" {
		store := filepath.Join(home, filepath.FromSlash(dogfood.StoreRelPath))
		if strings.HasPrefix(started, store+string(filepath.Separator)) {
			bin := dogfood.Resolve(home, repoRoot).Binary
			return bin, bin != ""
		}
	}
	return started, false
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

// driveRecordRunning puts the drive, d with this process and the file it
// started from filled in, on the account's record of running drives
// (runner.RecordRunningDrive), and answers what takes it off. A record that
// cannot be written, a process table that cannot be read among the causes,
// leaves the drive off the record and running, and says so on errOut: the
// cost is that `abcd update` will not name this drive. A seam.
var driveRecordRunning = func(errOut io.Writer, d runner.RunningDrive) func() {
	d.PID, d.StartedFrom = os.Getpid(), runner.SelfStarted()
	remove, err := runner.RecordRunningDrive(dogfoodHome(), d)
	if err != nil {
		fmt.Fprintln(errOut, wholeField(summaryFrame(errOut, false), fsutil.RedactHome("abcd drain --drive: this drive is not on the account's record of running drives ("+
			err.Error()+"), so `abcd update` will not name it if it replaces the abcd it started from; the drive runs on")))
		return func() {}
	}
	return remove
}
