package runner

// wall_declared_test.go holds what the check before a stage compares in the person's
// machine declarations: config.json by the parts a drive reads once and holds for its
// whole length, every other declaration whole (iss-2612092119094959,
// dcn-2612092123283539).

import (
	"errors"
	"os"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// declaredBase is a machine config.json holding a part of every kind: the held runner
// settings, roles, provider block, denylist and review route, and the class map, the
// effort and the review set a drive reads again as each run starts.
const declaredBase = `{
  "runner": {"claude": {"model": "anthropic/claude-opus-5-5"}},
  "roles": {"implementer": {"runner": "claude", "timeout": "2h"}},
  "oracle": {
    "denylist": ["othervendor/*"],
    "api": {"local": {"base_url": "http://127.0.0.1:8080/v1", "models": ["m1"]}},
    "review": "host"
  },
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

// TestAnEditOfWhatADriveReadsAgainLeavesTheWallStanding: the class map, the effort, the
// review set, a key no drive reads and a rewrite of the file that keeps every held part
// as it was stop nothing, at the check before a stage or at a start tried again.
func TestAnEditOfWhatADriveReadsAgainLeavesTheWallStanding(t *testing.T) {
	w := newReproveWorld(t, "")
	for name, edited := range map[string]string{
		"the class map": `{
  "runner": {"claude": {"model": "anthropic/claude-opus-5-5"}},
  "roles": {"implementer": {"runner": "claude", "timeout": "2h"}},
  "oracle": {"denylist": ["othervendor/*"], "api": {"local": {"base_url": "http://127.0.0.1:8080/v1", "models": ["m1"]}}, "review": "host"},
  "models": {"classes": {"research": "claude-fable-1", "build": "claude-opus-5-5"}, "effort": {"research": "high"}},
  "review": {"reviewers": 1}
}`,
		"the effort and the review set": `{
  "runner": {"claude": {"model": "anthropic/claude-opus-5-5"}},
  "roles": {"implementer": {"runner": "claude", "timeout": "2h"}},
  "oracle": {"denylist": ["othervendor/*"], "api": {"local": {"base_url": "http://127.0.0.1:8080/v1", "models": ["m1"]}}, "review": "host"},
  "models": {"classes": {"research": "claude-opus-5-5"}, "effort": {"research": "max"}},
  "review": {"reviewers": 2, "max_reviewers": 2}
}`,
		"a key no drive holds, the held parts rewritten in another order": `{"load": {"preflights": 2},
"review": {"reviewers": 1}, "models": {"effort": {"research": "high"}, "classes": {"research": "claude-opus-5-5"}},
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

// TestAnEditOfWhatADriveHoldsStopsItNamingTheKey: a held part that changes, is added or
// goes stops the drive, and the stop names the key; a config.json that can no longer be
// read, and every other declaration, are named by the file.
func TestAnEditOfWhatADriveHoldsStopsItNamingTheKey(t *testing.T) {
	w := newReproveWorld(t, "")
	// key is the key the stop names in the file, "" where it names the file alone.
	for _, tc := range []struct {
		name, file, edited, key string
	}{
		{"the runner's model", "config.json", `{
  "runner": {"claude": {"model": "anthropic/claude-fable-1"}},
  "roles": {"implementer": {"runner": "claude", "timeout": "2h"}},
  "oracle": {"denylist": ["othervendor/*"], "api": {"local": {"base_url": "http://127.0.0.1:8080/v1", "models": ["m1"]}}, "review": "host"},
  "models": {"classes": {"research": "claude-opus-5-5"}, "effort": {"research": "high"}},
  "review": {"reviewers": 1}
}`, "runner.claude.model"},
		{"a role's timeout", "config.json", `{
  "runner": {"claude": {"model": "anthropic/claude-opus-5-5"}},
  "roles": {"implementer": {"runner": "claude", "timeout": "3h"}},
  "oracle": {"denylist": ["othervendor/*"], "api": {"local": {"base_url": "http://127.0.0.1:8080/v1", "models": ["m1"]}}, "review": "host"},
  "models": {"classes": {"research": "claude-opus-5-5"}, "effort": {"research": "high"}},
  "review": {"reviewers": 1}
}`, "roles.implementer.timeout"},
		{"the denylist", "config.json", `{
  "runner": {"claude": {"model": "anthropic/claude-opus-5-5"}},
  "roles": {"implementer": {"runner": "claude", "timeout": "2h"}},
  "oracle": {"denylist": ["othervendor/*", "anthropic/claude-fable-1"], "api": {"local": {"base_url": "http://127.0.0.1:8080/v1", "models": ["m1"]}}, "review": "host"},
  "models": {"classes": {"research": "claude-opus-5-5"}, "effort": {"research": "high"}},
  "review": {"reviewers": 1}
}`, "oracle.denylist"},
		{"a provider block's models", "config.json", `{
  "runner": {"claude": {"model": "anthropic/claude-opus-5-5"}},
  "roles": {"implementer": {"runner": "claude", "timeout": "2h"}},
  "oracle": {"denylist": ["othervendor/*"], "api": {"local": {"base_url": "http://127.0.0.1:8080/v1", "models": ["m1", "m2"]}}, "review": "host"},
  "models": {"classes": {"research": "claude-opus-5-5"}, "effort": {"research": "high"}},
  "review": {"reviewers": 1}
}`, "oracle.api.local.models"},
		{"the review route", "config.json", `{
  "runner": {"claude": {"model": "anthropic/claude-opus-5-5"}},
  "roles": {"implementer": {"runner": "claude", "timeout": "2h"}},
  "oracle": {"denylist": ["othervendor/*"], "api": {"local": {"base_url": "http://127.0.0.1:8080/v1", "models": ["m1"]}}, "review": "rp"},
  "models": {"classes": {"research": "claude-opus-5-5"}, "effort": {"research": "high"}},
  "review": {"reviewers": 1}
}`, "oracle.review"},
		{"the runner settings removed", "config.json", `{
  "roles": {"implementer": {"runner": "claude", "timeout": "2h"}},
  "oracle": {"denylist": ["othervendor/*"], "api": {"local": {"base_url": "http://127.0.0.1:8080/v1", "models": ["m1"]}}, "review": "host"},
  "models": {"classes": {"research": "claude-opus-5-5"}, "effort": {"research": "high"}},
  "review": {"reviewers": 1}
}`, "runner"},
		{"the ledger added", "config.json", `{
  "runner": {"claude": {"model": "anthropic/claude-opus-5-5"}},
  "roles": {"implementer": {"runner": "claude", "timeout": "2h"}},
  "oracle": {"denylist": ["othervendor/*"], "api": {"local": {"base_url": "http://127.0.0.1:8080/v1", "models": ["m1"]}}, "review": "host"},
  "models": {"classes": {"research": "claude-opus-5-5"}, "effort": {"research": "high"}},
  "review": {"reviewers": 1},
  "ledger": {"retention_days": 120}
}`, "ledger"},
		{"a file that no longer reads", "config.json", `{"runner": `, ""},
		{"a held key written twice", "config.json", declaredBase[:len(declaredBase)-1] + `,"runner": {"claude": {"model": "anthropic/claude-opus-5-5"}}}`, ""},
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
			var we *WallError
			err := CheckWallSettingsBesideHarness(w.p, w.c.approver)
			if !errors.As(err, &we) || we.Wall != WallSettingsFile {
				t.Fatalf("an edit of a held part does not stop the drive: %v", err)
			}
			named := abcdhome.Display(tc.file) + " changed while the drive ran"
			if tc.key != "" {
				named = tc.key + " in " + named
			}
			if we.Detail != named {
				t.Fatalf("the stop does not name what changed:\n got %q\nwant %q", we.Detail, named)
			}
			if err := pins.Check(); err == nil {
				t.Fatal("an edit of a held part does not stop a start tried again")
			}
		})
	}
}
