package settingsdir

import (
	"strings"
	"testing"
)

// TestCompareTellsStricterFromLooser (iss-2612111730242945,
// dcn-2612111730178396): a committed .abcd/config.json change is stricter only
// when every change is: a check turned on or a load limit lowered.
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
		{"a check on, limits lowered",
			`{"facilitator": {"mode": "auto"}, "outbound": {"forge": true, "hook": true}, "review": {"reviewers": ["default"]}, "load": {"preflights": 2, "memory_floor_macos": "warn"}, "consistency": {"max_request_bytes": 4000}, "meta": {"project_name": "x"}}`,
			true, nil},
		// The reviewers are model classes, a route choice: no list of them is
		// the stricter, added to, cut down or set where none was.
		{"a reviewer added", strings.Replace(base, `["default"]`, `["default", "small"]`, 1), false, []string{"review.reviewers"}},
		{"reviewers set where none were", strings.Replace(base, `"review": {"reviewers": ["default"]}, `, ``, 1), false, []string{"review.reviewers"}},
		// Lowering the consistency audit's request size sends more of a
		// document to unreviewed, so its direction is not known.
		{"the consistency request size lowered", strings.Replace(base, `4000`, `2000`, 1), false, []string{"consistency.max_request_bytes"}},
		{"a memory floor that is no level", strings.Replace(base, `"memory_floor_macos": "critical"`, `"memory_floor_macos": ["warn"]`, 1), false, []string{"load.memory_floor_macos"}},
		{"a memory floor that is an object", strings.Replace(base, `"memory_floor_macos": "critical"`, `"memory_floor_macos": {}`, 1), false, []string{"load.memory_floor_macos"}},
		{"a check off", strings.Replace(base, `"hook": true`, `"hook": false`, 1), false, []string{"outbound.hook"}},
		{"a reviewer removed", strings.Replace(base, `["default"]`, `[]`, 1), false, []string{"review.reviewers"}},
		{"a limit raised", strings.Replace(base, `"preflights": 3`, `"preflights": 4`, 1), false, []string{"load.preflights"}},
		// No ceiling takes a zero, a negative or a fraction: none is lower.
		{"a limit set to zero", strings.Replace(base, `"preflights": 3`, `"preflights": 0`, 1), false, []string{"load.preflights"}},
		{"a limit set negative", strings.Replace(base, `"preflights": 3`, `"preflights": -3`, 1), false, []string{"load.preflights"}},
		{"a limit set to a fraction", strings.Replace(base, `"preflights": 3`, `"preflights": 0.5`, 1), false, []string{"load.preflights"}},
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
	// A key holding a dot would read as another key's path, so a check
	// turned off beside it could read as no change: refused, on either side
	// and at any depth.
	for _, body := range []string{
		`{"outbound": {"forge": false}, "outbound.forge": true}`,
		`{"outbound": {"forge.x": true}}`,
		`{"": {"forge": true}}`,
		// A key named twice: encoding/json keeps the last, the loader refuses
		// the file, so it cannot be judged.
		`{"outbound": {"forge": true}, "outbound": {"forge": false}}`,
		`{"outbound": {"forge": true, "forge": false}}`,
	} {
		if _, err := Compare([]byte(base), []byte(body)); err == nil {
			t.Errorf("%s after: a dotted, empty or doubled key is not refused", body)
		}
		if _, err := Compare([]byte(body), []byte(base)); err == nil {
			t.Errorf("%s before: a dotted, empty or doubled key is not refused", body)
		}
	}
	// A file that does not exist on one side is an empty object.
	if res, err := Compare(nil, []byte(`{"outbound": {"forge": true}}`)); err != nil || !res.Stricter {
		t.Errorf("a new file turning a check on: %+v, %v; want stricter", res, err)
	}
}
