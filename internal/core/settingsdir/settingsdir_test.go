package settingsdir

import (
	"strings"
	"testing"
)

// TestCompareTellsStricterFromLooser (iss-2612111730242945,
// dcn-2612111730178396): a committed .abcd/config.json change is stricter only
// when every change is: a check turned on, a reviewer added, a limit lowered.
// A change that loosens anything, touches a choice, or whose direction cannot
// be told is not, and each is named with why.
func TestCompareTellsStricterFromLooser(t *testing.T) {
	const base = `{"facilitator": {"mode": "auto"}, "outbound": {"forge": false, "hook": true}, "review": {"reviewers": ["default"]}, "load": {"preflights": 3, "memory_floor_macos": "critical"}, "consistency": {"max_request_bytes": 4000}, "meta": {"project_name": "x"}}`
	for _, c := range []struct {
		name, after string
		stricter    bool
		names       []string
	}{
		{"no change", base, true, nil},
		{"a check on, a reviewer added, limits lowered",
			`{"facilitator": {"mode": "auto"}, "outbound": {"forge": true, "hook": true}, "review": {"reviewers": ["default", "research"]}, "load": {"preflights": 2, "memory_floor_macos": "warn"}, "consistency": {"max_request_bytes": 2000}, "meta": {"project_name": "x"}}`,
			true, nil},
		{"a check off", strings.Replace(base, `"hook": true`, `"hook": false`, 1), false, []string{"outbound.hook"}},
		{"a reviewer removed", strings.Replace(base, `["default"]`, `[]`, 1), false, []string{"review.reviewers"}},
		{"a limit raised", strings.Replace(base, `"preflights": 3`, `"preflights": 4`, 1), false, []string{"load.preflights"}},
		{"a choice", strings.Replace(base, `"mode": "auto"`, `"mode": "human"`, 1), false, []string{"facilitator.mode"}},
		{"unknown direction", strings.Replace(base, `"project_name": "x"`, `"project_name": "y"`, 1), false, []string{"meta.project_name"}},
		{"a limit removed", strings.Replace(base, `"preflights": 3, `, ``, 1), false, []string{"load.preflights"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			res, err := Compare([]byte(base), []byte(c.after))
			if err != nil {
				t.Fatal(err)
			}
			if res.Stricter != c.stricter {
				t.Errorf("stricter = %v, want %v: %+v", res.Stricter, c.stricter, res.Changes)
			}
			for _, k := range c.names {
				found := false
				for _, ch := range res.Changes {
					if ch.Key == k && ch.Direction != Stricter && ch.Why != "" {
						found = true
					}
				}
				if !found {
					t.Errorf("the change to %s is not named as the person's: %+v", k, res.Changes)
				}
			}
		})
	}
	if _, err := Compare([]byte(base), []byte(`{"load": `)); err == nil {
		t.Error("a file that does not parse is not refused")
	}
	// A file that does not exist on one side is an empty object.
	if res, err := Compare(nil, []byte(`{"outbound": {"forge": true}}`)); err != nil || !res.Stricter {
		t.Errorf("a new file turning a check on: %+v, %v; want stricter", res, err)
	}
}
