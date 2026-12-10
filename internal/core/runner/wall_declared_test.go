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
"land": {"enqueue": true, "push": true}, "facilitator": {"mode": "human"},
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

// TestAnEditOfWhatADriveHoldsStopsItNamingTheKey: a held member that changes, is added
// or goes stops the drive, at the check before a stage and at a start tried again, and
// each stop names the deepest key that changed; a config.json that can no longer be
// read, and every other declaration, are named by the file.
func TestAnEditOfWhatADriveHoldsStopsItNamingTheKey(t *testing.T) {
	w := newReproveWorld(t, "")
	// key is the key the stop names in the file, "" where it names the file alone.
	for _, tc := range []struct {
		name, file, edited, key string
	}{
		{"the runner's model", "config.json", editedBase(t, func(doc map[string]any) {
			member(doc, "runner")["claude"] = map[string]any{"model": "anthropic/claude-fable-1"}
		}), "runner.claude.model"},
		{"a role's timeout", "config.json", editedBase(t, func(doc map[string]any) {
			member(doc, "roles")["implementer"] = map[string]any{"runner": "claude", "timeout": "3h"}
		}), "roles.implementer.timeout"},
		{"the denylist", "config.json", editedBase(t, func(doc map[string]any) {
			member(doc, "oracle")["denylist"] = []any{"othervendor/*", "anthropic/claude-fable-1"}
		}), "oracle.denylist"},
		{"a provider block's models", "config.json", editedBase(t, func(doc map[string]any) {
			member(doc, "oracle")["api"] = map[string]any{"local": map[string]any{"base_url": "http://127.0.0.1:8080/v1", "models": []any{"m1", "m2"}}}
		}), "oracle.api.local.models"},
		{"the review route", "config.json", editedBase(t, func(doc map[string]any) {
			member(doc, "oracle")["review"] = "rp"
		}), "oracle.review"},
		{"the runner settings removed", "config.json", editedBase(t, func(doc map[string]any) {
			delete(doc, "runner")
		}), "runner"},
		{"the ledger added", "config.json", editedBase(t, func(doc map[string]any) {
			doc["ledger"] = map[string]any{"retention_days": 120}
		}), "ledger"},
		{"the facilitator's mode", "config.json", editedBase(t, func(doc map[string]any) {
			member(doc, "facilitator")["mode"] = "auto"
		}), "facilitator.mode"},
		{"the landing's push", "config.json", editedBase(t, func(doc map[string]any) {
			member(doc, "land")["push"] = false
		}), "land.push"},
		{"a held object turned to a value", "config.json", editedBase(t, func(doc map[string]any) {
			doc["land"] = true
		}), "land"},
		{"a member no list names added", "config.json", editedBase(t, func(doc map[string]any) {
			doc["load"] = map[string]any{"preflights": 2}
		}), "load"},
		{"an absent member set to null", "config.json", editedBase(t, func(doc map[string]any) {
			doc["pace"] = nil
		}), "pace"},
		{"a file that no longer reads", "config.json", `{"runner": `, ""},
		{"a held key written twice", "config.json", declaredBase[:len(declaredBase)-1] + `,"runner": {"claude": {"model": "anthropic/claude-opus-5-5"}}}`, ""},
		{"a file that reads as no object", "config.json", `["runner"]`, ""},
		{"another declaration", "rules.json", `{"schema_version": 1, "disabled": true, "domains": {}}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeDeclaration(t, w.p, "config.json", declaredBase)
			writeDeclaration(t, w.p, "rules.json", `{"schema_version": 1, "disabled": false, "domains": {}}`)
			if _, err := WriteWallSettings(w.p, w.c.approver); err != nil {
				t.Fatal(err)
			}
			pins := PinStart(w.p.PersonHome)
			writeDeclaration(t, w.p, tc.file, tc.edited)
			named := abcdhome.Display(tc.file)
			if tc.key != "" {
				named = tc.key + " in " + named
			}
			var we *WallError
			err := CheckWallSettingsBesideHarness(w.p, w.c.approver)
			if !errors.As(err, &we) || we.Wall != WallSettingsFile {
				t.Fatalf("an edit of a held part does not stop the drive: %v", err)
			}
			if want := named + " changed while the drive ran"; we.Detail != want {
				t.Fatalf("the stop does not name what changed:\n got %q\nwant %q", we.Detail, want)
			}
			if err := pins.Check(); !errors.As(err, &we) || we.Wall != WallSettingsFile {
				t.Fatalf("an edit of a held part does not stop a start tried again: %v", err)
			}
			if want := named + " changed while the start waited to try again"; we.Detail != want {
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
		if got, want := declaredChange(tc.was, tc.now), "pace in "+abcdhome.Display(configDeclaration); got != want {
			t.Fatalf("absent and null are held as one: got %q, want %q", got, want)
		}
	}
}
