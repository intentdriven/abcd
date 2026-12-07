package loop

// drive_login.go is a drive meeting a login the harness refused
// (iss-2612071552382466): a separate login past its time limit answers every
// launch with authentication_failed, at the live check and at any stage. That is
// the login wall, not an outage: waiting changes nothing and only a person can log
// in again, so the drive ends on one line naming the profile, the login step and
// the command that carries it on, rather than wait with growing pauses until its
// end time.

import (
	"errors"
	"fmt"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// LoginLapsed is the one line a drive ends on when the harness refused the login of
// profile, "" for none named: the profile and its directory, the login step in the
// person's own shell, and resume, the command that carries the drive on
// (DriveResumeCommand).
func LoginLapsed(profile, resume string) string {
	name, dir := "the drive's profile", "<the profile's directory>"
	if profile != "" && runner.PlainProfileName(profile) {
		name, dir = "the profile "+profile, abcdhome.Display("profiles", profile)
	}
	return fmt.Sprintf("the separate login on %s has lapsed: the harness answered authentication_failed, "+
		"which only a person can renew, so the drive does not wait it out; log in again, in your own shell: "+
		"CLAUDE_CONFIG_DIR=%s claude, then the harness's own login step; then type %s to carry on",
		name, dir, resume)
}

// LoginRefused reports whether err is a login the harness refused: a launch's failure
// that names it, or the login wall a live check found. What the launch showed comes
// with it, nil when nothing says.
func LoginRefused(err error) (*runner.HarnessSeen, bool) {
	var login *runner.LoginError
	if errors.As(err, &login) {
		return login.Seen, true
	}
	var fl *runner.Failure
	if errors.As(err, &fl) && fl.Reason == runner.ReasonLogin {
		return fl.Seen, true
	}
	var we *runner.WallError
	if errors.As(err, &we) && we.Wall == runner.WallLogin {
		return nil, true
	}
	return nil, false
}

// loginEnded reports whether a launch of this drive met a login the harness refused,
// saying the line the drive ends on the first time, so every check before a stage
// ends the run there (wallHeld) and no wait is slept for it (failed).
func (t *terminal) loginEnded() bool {
	if !t.loginLapsed {
		return false
	}
	if !t.loginSaid {
		t.loginSaid = true
		t.stopOn(nil, LoginLapsed(t.o.Options.Profile, t.resumeCommand()))
	}
	return true
}

// heardLogin notes a launch's failure that names a login the harness refused.
func (t *terminal) heardLogin(fl *runner.Failure) {
	if fl != nil && fl.Reason == runner.ReasonLogin {
		t.loginLapsed = true
	}
}

// loginRefusedAt reports whether a live check's err is a login the harness refused.
func loginRefusedAt(err error) bool {
	_, ok := LoginRefused(err)
	return ok
}
