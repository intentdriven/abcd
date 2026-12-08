package scaffold

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

var (
	verifyJobLimit = regexp.MustCompile(`(?m)^\s*timeout-minutes: (\d+)\s*$`)
	testStepLimit  = regexp.MustCompile(`go test[^\n]*-timeout (\S+)`)
)

// A hang must fail on go test's own limit, which prints a goroutine dump, not on
// the job's, which cancels with none. The eval and race lane budget tests read
// abcd's own release.yml, so a scaffolded repository's render is held here. Go's
// default limit counts when a step sets none. abcd's own render runs no test in
// verify: it reads its merge queue's check on the released commit instead
// (iss-2612031238180751), so its absence here is the property.
func TestEveryRenderedTestStepLimitFitsUnderTheVerifyJob(t *testing.T) {
	const goDefault = 10 * time.Minute
	for name, subs := range map[string]Substitutions{
		"abcd": AbcdSubstitutions(), "bare": BareSubstitutions("main"), "gate": GateSubstitutions("main", ""),
	} {
		rendered, err := Render(subs)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		verify := jobSection(t, string(rendered.ReleaseYML), "verify")
		jm := verifyJobLimit.FindStringSubmatch(verify)
		if jm == nil {
			t.Fatalf("%s: the verify job declares no timeout-minutes", name)
		}
		mins, _ := strconv.Atoi(jm[1])
		job := time.Duration(mins) * time.Minute
		steps := 0
		for _, line := range strings.Split(verify, "\n") {
			if !strings.Contains(line, "run: go test") {
				continue
			}
			steps++
			limit := goDefault
			if m := testStepLimit.FindStringSubmatch(line); m != nil {
				if limit, err = time.ParseDuration(m[1]); err != nil {
					t.Errorf("%s: %q: %v", name, line, err)
					continue
				}
			}
			if limit >= job {
				t.Errorf("%s: %q has a %s limit, not under the job's %s; a hang would be cancelled with no goroutine dump", name, strings.TrimSpace(line), limit, job)
			}
		}
		if name == "abcd" && steps != 0 {
			t.Errorf("abcd: the verify job runs %d go test step(s); the merge queue's check already ran them on the released commit", steps)
		}
		if name != "abcd" && steps == 0 {
			t.Errorf("%s: the verify job runs no go test; the render or this test changed shape", name)
		}
	}
}

// abcd's test switches (internal/testshard) mean nothing to a managed
// repository's tests, so no render's verify job carries them: a managed
// repository's would ignore them, and abcd's own runs no test there.
func TestNoRenderedVerifyJobSetsAbcdsTestSwitches(t *testing.T) {
	for name, subs := range map[string]Substitutions{
		"abcd": AbcdSubstitutions(), "bare": BareSubstitutions("main"), "gate": GateSubstitutions("main", ""),
	} {
		rendered, err := Render(subs)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		verify := jobSection(t, string(rendered.ReleaseYML), "verify")
		for _, word := range []string{`ABCD_TEST_SHARDS: "3"`, `ABCD_TEST_SKIP_FLUSH: "1"`} {
			if got, want := strings.Count(verify, word), 0; got != want {
				t.Errorf("%s: the verify job sets %s %d times; want %d", name, word, got, want)
			}
		}
	}
}
