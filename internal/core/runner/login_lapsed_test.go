package runner

// login_lapsed_test.go is a login the harness refused (iss-2612071552382466): a
// login past its time limit reads as the login on every launch, the live proof
// and a limit probe included, and never as an outage or a launch that came to no
// verdict, which a drive would wait out until its end time.

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// TestALapsedLoginReadsAsTheLoginOnAStage: on either exit, a stage's launch the
// harness answered authentication_failed fails as the login, which is no outage
// and no provider down, in abcd's own words.
func TestALapsedLoginReadsAsTheLoginOnAStage(t *testing.T) {
	for _, mode := range []string{"auth-failed-exit", "auth-failed-zero", "api401-exit"} {
		t.Run(mode, func(t *testing.T) {
			f := newFake(t, mode, Claude)
			_, _, err := unfencedClaude("").Run(context.Background(), f.request("implementer"))
			var fl *Failure
			if !errors.As(err, &fl) || fl.Reason != Reason("login") {
				t.Fatalf("err = %v, want a login failure", err)
			}
			if fl.Outage() || fl.ProviderDown() {
				t.Fatalf("a lapsed login is no outage: %+v", fl)
			}
			if fl.Seen == nil {
				t.Fatal("the failure keeps what the launch showed, for the evidence file")
			}
			if strings.Contains(fl.Detail, "log in again") {
				t.Fatalf("the detail is abcd's own: %q", fl.Detail)
			}
		})
	}
}

// TestAProbeMeetingALapsedLoginSaysSo: a limit probe on a lapsed login is no answer
// of an outage either.
func TestAProbeMeetingALapsedLoginSaysSo(t *testing.T) {
	_, c := walledConfig(t, "auth-failed-exit")
	renewed, fl := c.ProbeLimit(context.Background(), "implementer", "")
	if renewed || fl == nil || fl.Reason != Reason("login") {
		t.Fatalf("the probe names the login: %v %+v", renewed, fl)
	}
}

// TestProveWallReadsALapsedLoginAsTheLoginWall: the drive's live check on a lapsed
// login, on either exit, is a verdict on the login wall, never no verdict.
func TestProveWallReadsALapsedLoginAsTheLoginWall(t *testing.T) {
	for _, mode := range []string{"wall-auth-failed-exit", "wall-auth-failed-zero"} {
		t.Run(mode, func(t *testing.T) {
			newFake(t, mode, Claude)
			err := ProveWall(context.Background(), wallProfile(t), wallBin)
			var nv *NoVerdictError
			if errors.As(err, &nv) {
				t.Fatalf("a lapsed login is a verdict, not none: %v", err)
			}
			var we *WallError
			if !errors.As(err, &we) || we.Wall != WallLogin {
				t.Fatalf("err = %#v, want the login wall", err)
			}
			if !strings.Contains(err.Error(), "CLAUDE_CONFIG_DIR=") {
				t.Fatalf("the wall names the login step: %v", err)
			}
		})
	}
}

// TestAReproofOnALapsedLoginSpendsNoTries: a verdict has the harness file's tries
// before it stands, three minutes apart, but a login refused is no status that reads
// as failed under load, so it stands at once.
func TestAReproofOnALapsedLoginSpendsNoTries(t *testing.T) {
	newFake(t, "wall-auth-failed-exit", Claude)
	p := wallProfile(t)
	first := ProveWall(context.Background(), p, wallBin)
	got := tryAgainOrStop(p, "/a/harness/2.1.337", first)
	var nv *NoVerdictError
	if errors.As(got, &nv) {
		t.Fatalf("a lapsed login is not tried again after a wait: %v", got)
	}
	var we *WallError
	if !errors.As(got, &we) || we.Wall != WallLogin {
		t.Fatalf("got %#v, want the login wall at once", got)
	}
}

// TestProveSessionReadsALapsedLoginAsTheLoginWall: the start of a session on a profile
// whose login has lapsed is refused on the login, not as a launch with no verdict.
func TestProveSessionReadsALapsedLoginAsTheLoginWall(t *testing.T) {
	f, s, harness, ledger := proveWorld(t, "session-auth-failed")
	_, err := ProveSession(context.Background(), s, harness, f.repo, ledger)
	var nv *NoVerdictError
	var we *WallError
	if errors.As(err, &nv) || !errors.As(err, &we) || we.Wall != WallLogin {
		t.Fatalf("got %#v, want the login wall", err)
	}
}

// TestAFailedResultAloneNamesALapsedLogin: the harness's result event carries the
// status the API answered in api_error_status, so a failed result naming 401 is the
// login with no assistant message before it, whether the status is written as a
// number or as a string. Another status, a status of null, or a result that is no
// error is not the login.
func TestAFailedResultAloneNamesALapsedLogin(t *testing.T) {
	for _, c := range []struct {
		line string
		want bool
	}{
		{`{"type":"result","subtype":"success","is_error":true,"api_error_status":401,"result":"x"}`, true},
		{`{"type":"result","subtype":"success","is_error":true,"api_error_status":"401","result":"x"}`, true},
		{`{"type":"result","subtype":"success","is_error":true,"api_error":"authentication_failed","api_error_status":null}`, true},
		{`{"type":"result","subtype":"success","is_error":true,"error":"authentication_failed","api_error_status":null}`, true},
		{`{"type":"result","subtype":"success","is_error":true,"api_error_status":403,"result":"x"}`, false},
		{`{"type":"result","subtype":"success","is_error":true,"api_error_status":null,"result":"x"}`, false},
		{`{"type":"result","subtype":"success","is_error":false,"api_error_status":401,"result":"x"}`, false},
	} {
		if got := claudeAuthFailed([]byte(c.line + "\n")); got != c.want {
			t.Errorf("%s: read as the login %v, want %v", c.line, got, c.want)
		}
	}
}
