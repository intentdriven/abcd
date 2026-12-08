package runner

// login_steps_test.go holds what a drive tells a person whose separate login is
// missing (iss-2612071554421797, iss-2612071555493218) and how a wait line names
// a harness installed under its version number (iss-2612071554233459).

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// harnessNote is a launch's failure detail with the harness file named.
func harnessNote(detail, harness string, out []byte) string {
	return onHarnessFile(detail, harness, out)
}

// TestTheNoLoginRefusalNamesTheProfileAndHowToLogIn: a profile with no login is
// refused with its own directory, never a placeholder, and with the steps that
// log it in: the harness's /login on the subscription account, and the sign that
// a session showing API Usage Billing is not that login.
func TestTheNoLoginRefusalNamesTheProfileAndHowToLogIn(t *testing.T) {
	newFake(t, "wall-ok", Claude)
	p := wallProfile(t)
	t.Setenv(fakeModeEnv, "wall-login")
	err := CheckLogin(context.Background(), p)
	var we *WallError
	if !errors.As(err, &we) || we.Wall != WallLogin {
		t.Fatalf("no login is the login wall: %v", err)
	}
	for _, want := range []string{"CLAUDE_CONFIG_DIR=" + fsutil.RedactHome(p.Dir) + " claude", "/login",
		"the subscription account", "API Usage Billing", "/exit"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not name %q: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "<the directory>") {
		t.Errorf("the refusal names a placeholder for a directory it knows: %v", err)
	}
}

// TestAHarnessNamedByItsVersionReadsAsTheHarness: a harness installed under its
// version number, a name holding dots, is named as it is, once, and never as
// "an error".
func TestAHarnessNamedByItsVersionReadsAsTheHarness(t *testing.T) {
	init := []byte(`{"type":"system","subtype":"init","session_id":"s","claude_code_version":"2.1.337"}` + "\n")
	for _, c := range []struct {
		name, detail, harness string
		out                   []byte
		want                  string
	}{
		{"the version shown", "2.1.337 exited with status 1", "/v/2.1.337", init, "harness 2.1.337 exited with status 1"},
		{"no version shown", "2.1.337 exited with status 1", "/v/2.1.337", nil, "harness 2.1.337 exited with status 1"},
		{"another version shown", "2.1.336 exited with status 1", "/v/2.1.336", init, "harness 2.1.336 exited with status 1 (version 2.1.337)"},
		{"a detail of its own", "its result reports an error", "/v/2.1.337", init, "its result reports an error (harness file 2.1.337)"},
		{"a plain name", "claude exited with status 1", "/v/claude", init, "claude exited with status 1 (harness file claude, version 2.1.337)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := harnessNote(c.detail, c.harness, c.out)
			if got != c.want {
				t.Errorf("the line reads %q, want %q", got, c.want)
			}
			if strings.Contains(got, "an error,") || strings.Contains(got, "file an error") {
				t.Errorf("the line names the file as an error: %q", got)
			}
		})
	}
}
