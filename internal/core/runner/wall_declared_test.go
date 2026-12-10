package runner

// wall_declared_test.go holds what the check before a stage compares in the person's
// machine declarations: config.json member by member, all but the members a recorded
// decision names as taken at the next run start (models and review), every other
// declaration whole (iss-2612092119094959, dcn-2612092123283539 as revised by
// dcn-2612100004130262).

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// declaredBase is a machine config.json holding a member of every kind: the runner
// settings, roles, provider block, denylist and review route a drive reads once, the
// facilitator's mode and the landing's switches it reads where they are used, and the
// class map, the effort and the review set it reads again as each run starts.
const declaredBase = `{
  "runner": {"claude": {"model": "anthropic/claude-opus-5-5"}},
  "roles": {"implementer": {"runner": "claude", "timeout": "2h"}},
  "oracle": {
    "denylist": ["othervendor/*"],
    "api": {"local": {"base_url": "http://127.0.0.1:8080/v1", "models": ["m1"]}},
    "review": "host"
  },
  "facilitator": {"mode": "human"},
  "land": {"push": true, "enqueue": true},
  "drain": {"bundle_max": 3},
  "models": {"classes": {"research": "claude-opus-5-5"}, "effort": {"research": "high"}},
  "review": {"reviewers": 1}
}`

// writeDeclaration writes name under the person's abcd home.
func writeDeclaration(t *testing.T, p Profile, name, body string) {
	t.Helper()
	path := abcdhome.Path(p.PersonHome, name)
	if err := os.MkdirAll(abcdhome.Path(p.PersonHome), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// editedBase is declaredBase with edit applied to its decoded members.
func editedBase(t *testing.T, edit func(doc map[string]any)) string {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal([]byte(declaredBase), &doc); err != nil {
		t.Fatal(err)
	}
	edit(doc)
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// member is the object doc holds at name, which the test's base always has.
func member(doc map[string]any, name string) map[string]any {
	return doc[name].(map[string]any)
}

// TestAnEditOfWhatADriveReadsAgainLeavesTheWallStanding: the class map, the effort, the
// review set and a rewrite of the file that keeps every held member as it was stop
// nothing, at the check before a stage or at a start tried again.
func TestAnEditOfWhatADriveReadsAgainLeavesTheWallStanding(t *testing.T) {
	w := newReproveWorld(t, "")
	for name, edited := range map[string]string{
		"the class map": editedBase(t, func(doc map[string]any) {
			member(doc, "models")["classes"] = map[string]any{"research": "claude-fable-1", "build": "claude-opus-5-5"}
		}),
		"the effort": editedBase(t, func(doc map[string]any) {
			member(doc, "models")["effort"] = map[string]any{"research": "max"}
		}),
		"the review set": editedBase(t, func(doc map[string]any) {
			doc["review"] = map[string]any{"reviewers": 2, "max_reviewers": 2, "judge": "top"}
		}),
		"the class map and the review set removed": editedBase(t, func(doc map[string]any) {
			delete(doc, "models")
			delete(doc, "review")
		}),
		"the held members rewritten in another order": `{"review": {"reviewers": 1},
"land": {"enqueue": true, "push": true}, "facilitator": {"mode": "human"}, "drain": {"bundle_max": 3},
"models": {"effort": {"research": "high"}, "classes": {"research": "claude-opus-5-5"}},
"oracle": {"review": "host", "api": {"local": {"models": ["m1"], "base_url": "http://127.0.0.1:8080/v1"}}, "denylist": ["othervendor/*"]},
"roles": {"implementer": {"timeout": "2h", "runner": "claude"}},
"runner": {"claude": {"model": "anthropic/claude-opus-5-5"}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			writeDeclaration(t, w.p, "config.json", declaredBase)
			if _, err := WriteWallSettings(w.p, w.c.approver); err != nil {
				t.Fatal(err)
			}
			pins := PinStart(w.p.PersonHome)
			writeDeclaration(t, w.p, "config.json", edited)
			if err := CheckWallSettingsBesideHarness(w.p, w.c.approver); err != nil {
				t.Fatalf("an edit of what each run reads again stops the drive: %v", err)
			}
			if err := pins.Check(); err != nil {
				t.Fatalf("an edit of what each run reads again stops a start tried again: %v", err)
			}
		})
	}
}

// inConfig is how a stop line names keys of config.json: the file, then each key quoted.
func inConfig(keys ...string) string {
	quoted := make([]string, len(keys))
	for i, k := range keys {
		quoted[i] = `"` + k + `"`
	}
	return abcdhome.Display("config.json") + " (" + strings.Join(quoted, ", ") + ")"
}

// TestAnEditOfWhatADriveHoldsStopsItNamingTheKey: a held member that changes, is added
// or goes stops the drive, at the check before a stage and at a start tried again, and
// each stop names every key that changed, the deepest whose value changed, up to five
// and then how many more, so one edit never hides another made with it; a config.json
// that can no longer be read, and every other declaration, are named by the file.
func TestAnEditOfWhatADriveHoldsStopsItNamingTheKey(t *testing.T) {
	w := newReproveWorld(t, "")
	edit := func(f func(doc map[string]any)) map[string]string {
		return map[string]string{"config.json": editedBase(t, f)}
	}
	for _, tc := range []struct {
		name   string
		edited map[string]string
		// named is what the stop names before "changed while ...".
		named string
	}{
		{"the runner's model", edit(func(doc map[string]any) {
			member(doc, "runner")["claude"] = map[string]any{"model": "anthropic/claude-fable-1"}
		}), inConfig("runner.claude.model")},
		{"a role's timeout", edit(func(doc map[string]any) {
			member(doc, "roles")["implementer"] = map[string]any{"runner": "claude", "timeout": "3h"}
		}), inConfig("roles.implementer.timeout")},
		{"the denylist", edit(func(doc map[string]any) {
			member(doc, "oracle")["denylist"] = []any{"othervendor/*", "anthropic/claude-fable-1"}
		}), inConfig("oracle.denylist")},
		{"a provider block's models", edit(func(doc map[string]any) {
			member(doc, "oracle")["api"] = map[string]any{"local": map[string]any{"base_url": "http://127.0.0.1:8080/v1", "models": []any{"m1", "m2"}}}
		}), inConfig("oracle.api.local.models")},
		{"the review route", edit(func(doc map[string]any) {
			member(doc, "oracle")["review"] = "rp"
		}), inConfig("oracle.review")},
		{"the runner settings removed", edit(func(doc map[string]any) {
			delete(doc, "runner")
		}), inConfig("runner")},
		{"the ledger added", edit(func(doc map[string]any) {
			doc["ledger"] = map[string]any{"retention_days": 120}
		}), inConfig("ledger")},
		{"the facilitator's mode", edit(func(doc map[string]any) {
			member(doc, "facilitator")["mode"] = "auto"
		}), inConfig("facilitator.mode")},
		{"the landing's push", edit(func(doc map[string]any) {
			member(doc, "land")["push"] = false
		}), inConfig("land.push")},
		{"a held object turned to a value", edit(func(doc map[string]any) {
			doc["land"] = true
		}), inConfig("land")},
		{"a member no list names added", edit(func(doc map[string]any) {
			doc["load"] = map[string]any{"preflights": 2}
		}), inConfig("load")},
		{"an absent member set to null", edit(func(doc map[string]any) {
			doc["pace"] = nil
		}), inConfig("pace")},
		{"the drain's settings and the facilitator's mode together", edit(func(doc map[string]any) {
			member(doc, "drain")["bundle_max"] = 4
			member(doc, "facilitator")["mode"] = "auto"
		}), inConfig("drain.bundle_max", "facilitator.mode")},
		{"a provider block and the denylist together", edit(func(doc map[string]any) {
			member(doc, "oracle")["api"] = map[string]any{"local": map[string]any{"base_url": "http://127.0.0.1:9090/v1", "models": []any{"m1"}}}
			member(doc, "oracle")["denylist"] = []any{}
		}), inConfig("oracle.api.local.base_url", "oracle.denylist")},
		{"a config.json key and another declaration together", map[string]string{
			"config.json":   editedBase(t, func(doc map[string]any) { member(doc, "facilitator")["mode"] = "auto" }),
			"dogfood-roots": "/elsewhere\thttps://example.invalid/x.git\n",
		}, inConfig("facilitator.mode") + " and " + abcdhome.Display("dogfood-roots")},
		{"more than five", edit(func(doc map[string]any) {
			for _, k := range []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7"} {
				doc[k] = 1
			}
		}), inConfig("a1", "a2", "a3", "a4", "a5") + " and 2 more"},
		{"five config.json keys and another declaration together", map[string]string{
			"config.json": editedBase(t, func(doc map[string]any) {
				for _, k := range []string{"a1", "a2", "a3", "a4", "a5"} {
					doc[k] = 1
				}
			}),
			"dogfood-roots": "/elsewhere\thttps://example.invalid/x.git\n",
		}, inConfig("a1", "a2", "a3", "a4", "a5") + " and 1 more"},
		{"a key that would split the line", edit(func(doc map[string]any) {
			doc["a\u2028b"] = 1
		}), inConfig("a?b")},
		{"a file that no longer reads", map[string]string{"config.json": `{"runner": `}, abcdhome.Display("config.json")},
		{"a held key written twice", map[string]string{"config.json": declaredBase[:len(declaredBase)-1] + `,"runner": {"claude": {"model": "anthropic/claude-opus-5-5"}}}`},
			abcdhome.Display("config.json")},
		{"a file that reads as no object", map[string]string{"config.json": `["runner"]`}, abcdhome.Display("config.json")},
		{"another declaration", map[string]string{"rules.json": `{"schema_version": 1, "disabled": true, "domains": {}}`}, abcdhome.Display("rules.json")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeDeclaration(t, w.p, "config.json", declaredBase)
			writeDeclaration(t, w.p, "rules.json", `{"schema_version": 1, "disabled": false, "domains": {}}`)
			writeDeclaration(t, w.p, "dogfood-roots", "")
			if _, err := WriteWallSettings(w.p, w.c.approver); err != nil {
				t.Fatal(err)
			}
			pins := PinStart(w.p.PersonHome)
			for file, body := range tc.edited {
				writeDeclaration(t, w.p, file, body)
			}
			var we *WallError
			err := CheckWallSettingsBesideHarness(w.p, w.c.approver)
			if !errors.As(err, &we) || we.Wall != WallSettingsFile {
				t.Fatalf("an edit of a held part does not stop the drive: %v", err)
			}
			if want := tc.named + " changed while the drive ran"; we.Detail != want {
				t.Fatalf("the stop does not name what changed:\n got %q\nwant %q", we.Detail, want)
			}
			if err := pins.Check(); !errors.As(err, &we) || we.Wall != WallSettingsFile {
				t.Fatalf("an edit of a held part does not stop a start tried again: %v", err)
			}
			if want := tc.named + " changed while the start waited to try again"; we.Detail != want {
				t.Fatalf("the retried start's stop does not name what changed:\n got %q\nwant %q", we.Detail, want)
			}
		})
	}
}

// TestAnAbsentMemberAndANullOneAreHeldApart: a member going from absent to null, or
// from null to absent, is a change, since a reader can tell the two apart.
func TestAnAbsentMemberAndANullOneAreHeldApart(t *testing.T) {
	absent := map[declaredPart]string{}
	null, ok := heldConfigParts([]byte(`{"pace": null}`))
	if !ok {
		t.Fatal("a member set to null does not read")
	}
	withNull := map[declaredPart]string{}
	for k, v := range null {
		withNull[declaredPart{file: configDeclaration, key: k}] = v
	}
	for _, tc := range []struct{ was, now map[declaredPart]string }{{absent, withNull}, {withNull, absent}} {
		if got, want := declaredChange(tc.was, tc.now), inConfig("pace"); got != want {
			t.Fatalf("absent and null are held as one: got %q, want %q", got, want)
		}
	}
}
