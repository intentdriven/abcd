package runner

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
)

// TestAFencedLaunchIsGivenTheAllowedEnvironmentAlone: a fenced launch gets of
// the person's environment what a walled launch carries, and on no profile the
// one key it signs in with; nothing else they set reaches it.
func TestAFencedLaunchIsGivenTheAllowedEnvironmentAlone(t *testing.T) {
	fencedHere(t)
	f := newFake(t, "ok", Claude)
	req, _ := workRequest(t, f, "implementer")
	t.Setenv("ABCD_PERSONS_OWN", "a-value")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "a-token")
	t.Setenv("ANTHROPIC_API_KEY", "a-key")
	t.Setenv("ANTHROPIC_BASE_URL", "")
	t.Setenv("GOFLAGS", "-mod=mod")
	stand := &standFence{}
	cfg := fencedOwn(t).WithFence(stand, fence.Evidence{Version: "test"})
	if out, err := newHarness(t, cfg, true).d.Dispatch(context.Background(), req); err != nil || out.Answer == nil {
		t.Fatalf("the role did not run: %+v %v", out, err)
	}
	env := stand.env[0]
	for name, want := range map[string]string{"ANTHROPIC_API_KEY": "a-key", "GOFLAGS": "-mod=mod"} {
		if got, _ := envValue(env, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	for _, name := range []string{"ABCD_PERSONS_OWN", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_BASE_URL"} {
		if got, ok := envValue(env, name); ok {
			t.Errorf("the launch was given %s=%q", name, got)
		}
	}
}

// TestAFencedLaunchGivesTheKeyToNoOtherAddress: where the person's environment
// names another address for their key, the launch is refused rather than send
// the key to the harness's own.
func TestAFencedLaunchGivesTheKeyToNoOtherAddress(t *testing.T) {
	fencedHere(t)
	f := newFake(t, "ok", Claude)
	req, _ := workRequest(t, f, "implementer")
	t.Setenv("ANTHROPIC_API_KEY", "a-key")
	t.Setenv("ANTHROPIC_BASE_URL", "https://gateway.example.com")
	stand := &standFence{}
	cfg := fencedOwn(t).WithFence(stand, fence.Evidence{Version: "test"})
	_, err := newHarness(t, cfg, true).d.Dispatch(context.Background(), req)
	wantFenced(t, err, "another address for the key")
	if err == nil || !strings.Contains(err.Error(), "ANTHROPIC_BASE_URL") {
		t.Errorf("it does not name the variable: %v", err)
	}
	if f.launched(Claude) || stand.wraps() != 0 {
		t.Error("something was started")
	}
}

// TestTheNamesAFencedLaunchLeavesOut: every variable of the person's that a
// fenced launch is not given is named, once, and no value with it.
func TestTheNamesAFencedLaunchLeavesOut(t *testing.T) {
	environ := []string{"PATH=/bin", "HOME=/h", "ZED=z-value", "ANTHROPIC_API_KEY=a-key", "HTTPS_PROXY=http://proxy:1",
		"ALPHA=a-value", "ZED=again", "LANG=C"}
	for walled, want := range map[bool][]string{
		false: {"ALPHA", "HTTPS_PROXY", "ZED"},
		true:  {"ALPHA", "ANTHROPIC_API_KEY", "HTTPS_PROXY", "ZED"},
	} {
		if got := FenceLeftOut(environ, walled); !slices.Equal(got, want) {
			t.Errorf("walled %v left out %q, want %q", walled, got, want)
		}
	}
}
