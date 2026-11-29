package cli

import (
	"strings"
	"testing"
)

// TestImplementLoadWithNoSiteSaysTheSiteIsMissing: the bare load check names
// no site, so its refusal says a site is needed and names both, and never
// claims a value was given and withheld (iss-2611040712378570). A value
// outside the set keeps the wording that withholds it.
func TestImplementLoadWithNoSiteSaysTheSiteIsMissing(t *testing.T) {
	loadFixture(t, machine(3, 3, 3), nil)

	code, _, errOut := implementCLI(t, "implement", "load")
	if code != 2 {
		t.Fatalf("bare implement load exited %d, want 2\nstderr: %s", code, errOut)
	}
	if strings.Contains(errOut, "value given") {
		t.Errorf("bare implement load speaks of a value given when none was:\n%s", errOut)
	}
	for _, want := range []string{"--site", "preflight", "eval-harness", "nothing checked"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("bare implement load refusal lacks %q:\n%s", want, errOut)
		}
	}

	code, _, errOut = implementCLI(t, "implement", "load", "--site", "ci")
	if code != 2 {
		t.Fatalf("implement load --site ci exited %d, want 2\nstderr: %s", code, errOut)
	}
	if !strings.Contains(errOut, "the value given is not repeated here") {
		t.Errorf("an unknown site's refusal lost its wording:\n%s", errOut)
	}
}
