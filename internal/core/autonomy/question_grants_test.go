package autonomy

import (
	"slices"
	"strings"
	"testing"
)

// routeGrantsAndException are the three things the route under auto says
// together: the grant of two advisory acts (dcn-2612251306097571), the grant
// to tighten GitHub settings (dcn-2612251508296335), and the report from
// outside the project, which neither a verdict nor a digest reaches
// (adr-2612241302351648). Each is told by words only it holds.
var routeGrantsAndException = []struct {
	name  string
	words []string
}{
	{"the advisory grant", []string{
		"Auto also grants publishing an advisory once a published release holds its fix",
		"closing one triaged `not-a-vulnerability`",
	}},
	{"the GitHub settings grant", []string{
		"carry the person's grant, a session may make changes that only tighten them",
	}},
	{"the outsider's report", []string{
		"never on a report from outside the project (or one whose writer you cannot name), the person's on auto too (adr-2612241302351648)",
		"leave it unopened",
		"give no digest where a step needs it read",
	}},
}

// routeUnsaid names those of the three that route does not say whole.
func routeUnsaid(route string) []string {
	var unsaid []string
	for _, g := range routeGrantsAndException {
		for _, w := range g.words {
			if !strings.Contains(route, w) {
				unsaid = append(unsaid, g.name)
				break
			}
		}
	}
	return unsaid
}

// TestAwayRouteUnderAutoHoldsBothGrantsAndTheOutsidersException: the line an
// unattended agent acts on says both grants and the exception that limits one
// of them, and the check notices each one going, so none is lost unseen.
func TestAwayRouteUnderAutoHoldsBothGrantsAndTheOutsidersException(t *testing.T) {
	auto := QuestionRoute(true)
	if unsaid := routeUnsaid(auto); len(unsaid) != 0 {
		t.Fatalf("the route under auto does not say %v:\n%s", unsaid, auto)
	}
	for _, g := range routeGrantsAndException {
		for _, w := range g.words {
			without := strings.ReplaceAll(auto, w, "")
			if got := routeUnsaid(without); !slices.Equal(got, []string{g.name}) {
				t.Errorf("with %q taken out the check names %v, want only %s", w, got, g.name)
			}
		}
	}
	if off := routeUnsaid(QuestionRoute(false)); len(off) != len(routeGrantsAndException) {
		t.Errorf("off auto the route says a grant or the exception; unsaid are only %v", off)
	}
}
