package runner

import (
	"context"
	"slices"
	"testing"
	"time"
)

// What a build asks of the adapter without starting a review: the listed
// repositories, a configuration that leaves codex's roles to the host, and
// whether a launch could be made as things stand.
func TestWhatABuildAsksOfTheCodexAdapter(t *testing.T) {
	rig := newCodexRig(t, `{"roles":{"ruthless-reviewer":{"runner":"codex"}},`+
		`"runner":{"codex":{"profile":"reviewer","model":"openai/gpt-5.1-codex","repositories":["https://example.invalid/a.git"]}}}`)
	if got := rig.codex.Repositories(); !slices.Equal(got, []string{"https://example.invalid/a.git"}) {
		t.Fatalf("Repositories() = %q", got)
	}
	left := rig.codex.config.Unrouted(Codex)
	if left.RouteFor("ruthless-reviewer").Runner != Host || rig.codex.config.RouteFor("ruthless-reviewer").Runner != Codex {
		t.Fatalf("unrouted %q, as loaded %q", left.RouteFor("ruthless-reviewer").Runner,
			rig.codex.config.RouteFor("ruthless-reviewer").Runner)
	}
	usable := func() error { return rig.codex.Usable(context.Background(), "ruthless-reviewer", rig.req.Dir) }
	if err := usable(); err == nil {
		t.Fatal("a profile nobody made reads as usable")
	}
	signedInProfile(t, rig.home)
	if err := usable(); err != nil {
		t.Fatalf("a signed-in profile reads as unusable: %v", err)
	}
	if err := rig.codex.onProfile(context.Background(), "reviewer", rig.req, time.Minute, time.Minute, func(time.Time) error { return usable() }); err != nil {
		t.Fatalf("a profile in use reads as unusable: %v", err)
	}
	for _, call := range calls(rig.record) {
		if call != "--version" {
			t.Fatalf("codex was started with %q", call)
		}
	}
}
