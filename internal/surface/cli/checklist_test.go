package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// checklist_test.go — the `abcd checklist` verbs end to end through the front
// door (spc-2610230805429429 step 2): each verb and its --json, a refused write
// exiting 2 without the value, and ids that stay put across add, set and the
// render.

// testSessionID is the host session id the tests hand the verbs.
const testSessionID = "6f1c2a9e-3b4d-4e5f-8a7b-0c1d2e3f4a5b"

// checklistCheckout is a managed checkout with the local tier, standing in it,
// with the host's session id pinned so updated_by is known.
func checklistCheckout(t *testing.T) string {
	t.Helper()
	root := managedCheckout(t)
	t.Setenv(hostSessionIDEnv, testSessionID)
	return root
}

// runChecklist runs the binary's front door and returns both streams and the
// exit code.
func runChecklist(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var so, se bytes.Buffer
	code = Run(append([]string{"checklist"}, args...), &so, &se)
	return so.String(), se.String(), code
}

// mustChecklist runs a verb that must succeed.
func mustChecklist(t *testing.T, args ...string) string {
	t.Helper()
	out, errOut, code := runChecklist(t, args...)
	if code != 0 {
		t.Fatalf("checklist %v: exit %d\nstdout: %s\nstderr: %s", args, code, out, errOut)
	}
	return out
}

func decodeJSON[T any](t *testing.T, raw string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, raw)
	}
	return v
}

// onDisk is the checklist the verbs wrote, read through the core's reader.
func onDisk(t *testing.T, root string) checklist.Checklist {
	t.Helper()
	res := checklist.Read(root)
	if res.Source != checklist.FromFile {
		t.Fatalf("the checklist on disk did not read clean: %s (%s)", res.Source, res.Reason)
	}
	return res.Checklist
}

func TestChecklistAddMintsAStableSlugAndWritesTheFile(t *testing.T) {
	root := checklistCheckout(t)

	got := decodeJSON[checklistItemOutput](t, mustChecklist(t, "add", "Fix the parser's error path", "--json"))
	if got.ID != "fix-the-parser-s-error-path" {
		t.Errorf("id = %q, want the title's slug", got.ID)
	}
	if got.Item.State != checklist.Working || got.Item.Title != "Fix the parser's error path" {
		t.Errorf("item = %+v, want a working item with the title as given", got.Item)
	}

	// The same title again is a second item under its own id.
	again := decodeJSON[checklistItemOutput](t, mustChecklist(t, "add", "Fix the parser's error path", "--json"))
	if again.ID != "fix-the-parser-s-error-path-2" {
		t.Errorf("second id = %q, want the slug with -2", again.ID)
	}

	// A wait and a promise: the item waits, and the promise splits at "=>".
	wait := decodeJSON[checklistItemOutput](t, mustChecklist(t, "add", "Wait for the review",
		"--waits-on", "pr:42", "--next-look", "2026-10-24T09:00:00Z",
		"--promise", "pr:42 merged => add the wrapper", "--json"))
	if wait.Item.State != checklist.Waiting || wait.Item.WaitsOn != "pr:42" || wait.Item.NextLook != "2026-10-24T09:00:00Z" {
		t.Errorf("waiting item = %+v", wait.Item)
	}
	if p := wait.Item.Promise; p == nil || p.Trigger != "pr:42 merged" || p.Act != "add the wrapper" {
		t.Errorf("promise = %+v, want trigger %q and act %q", p, "pr:42 merged", "add the wrapper")
	}

	c := onDisk(t, root)
	if len(c.Items) != 3 || c.Items[0].ID != got.ID || c.Items[1].ID != again.ID || c.Items[2].ID != wait.ID {
		t.Fatalf("items on disk = %+v", c.Items)
	}
	if c.UpdatedBy != testSessionID {
		t.Errorf("updated_by = %q, want the host's session id", c.UpdatedBy)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(checklist.LastGoodRelPath))); err != nil {
		t.Errorf("the write produced no last-good copy: %v", err)
	}

	// The text form names the id it minted.
	if out := mustChecklist(t, "add", "Write the command page"); !strings.Contains(out, "write-the-command-page") {
		t.Errorf("add printed %q, want the minted id", out)
	}
}

func TestChecklistSetChangesTheStateAndKeepsEveryID(t *testing.T) {
	root := checklistCheckout(t)
	first := decodeJSON[checklistItemOutput](t, mustChecklist(t, "add", "Build the verbs", "--json")).ID
	second := decodeJSON[checklistItemOutput](t, mustChecklist(t, "add", "Regenerate the reference", "--json")).ID

	set := decodeJSON[checklistItemOutput](t, mustChecklist(t, "set", first, "--state", "done", "--json"))
	if set.ID != first || set.Item.State != checklist.Done {
		t.Errorf("set = %+v, want %s done", set, first)
	}
	if out := mustChecklist(t, "set", second, "--state", "dropped"); !strings.Contains(out, second) || !strings.Contains(out, "dropped") {
		t.Errorf("set printed %q, want the id and the state", out)
	}

	c := onDisk(t, root)
	if len(c.Items) != 2 || c.Items[0].ID != first || c.Items[1].ID != second ||
		c.Items[0].State != checklist.Done || c.Items[1].State != checklist.Dropped {
		t.Fatalf("items on disk = %+v", c.Items)
	}

	// The list and one item's view carry the same ids.
	list := decodeJSON[checklistListOutput](t, mustChecklist(t, "--json"))
	if list.Checklist == nil || len(list.Checklist.Items) != 2 ||
		list.Checklist.Items[0].ID != first || list.Checklist.Items[1].ID != second {
		t.Fatalf("bare list = %+v", list)
	}
	one := decodeJSON[checklistItemOutput](t, mustChecklist(t, "show", second, "--json"))
	if one.ID != second || one.Item.Title != "Regenerate the reference" {
		t.Errorf("show = %+v", one)
	}
}

func TestChecklistBareListsEveryItemAndWritesNothing(t *testing.T) {
	root := checklistCheckout(t)

	// Nothing written yet: bare says so, and creates nothing.
	empty := decodeJSON[checklistListOutput](t, mustChecklist(t, "--json"))
	if empty.Source != checklist.FromNothing || empty.Checklist != nil || empty.Reason == "" {
		t.Errorf("bare on an empty tier = %+v", empty)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(checklist.FileRelPath))); !os.IsNotExist(err) {
		t.Fatalf("bare wrote the checklist: %v", err)
	}

	mustChecklist(t, "add", "Wait for the review", "--waits-on", "pr:42", "--promise", "pr:42 merged => add the wrapper")
	// Bare counts the item by its state, --list names it by id, and show
	// prints its every field.
	if out := mustChecklist(t); !strings.Contains(out, "1 open item") || !strings.Contains(out, "Waiting") {
		t.Errorf("bare lacks the waiting item's count:\n%s", out)
	}
	if out := mustChecklist(t, "--list"); !strings.Contains(out, "wait-for-the-review  waiting") {
		t.Errorf("--list lacks the item:\n%s", out)
	}
	out := mustChecklist(t, "show", "wait-for-the-review")
	for _, want := range []string{"wait-for-the-review", "waiting", "Wait for the review", "pr:42", "pr:42 merged => add the wrapper"} {
		if !strings.Contains(out, want) {
			t.Errorf("show lacks %q:\n%s", want, out)
		}
	}
	list := decodeJSON[checklistListOutput](t, mustChecklist(t, "--json"))
	if list.Source != checklist.FromFile || list.Checklist == nil || list.Checklist.UpdatedBy != testSessionID {
		t.Errorf("bare --json = %+v", list)
	}
}

func TestChecklistRenderPrintsOpenItemsThenClosedOnes(t *testing.T) {
	checklistCheckout(t)
	done := decodeJSON[checklistItemOutput](t, mustChecklist(t, "add", "Land step one", "--json")).ID
	mustChecklist(t, "add", "Build step two")
	mustChecklist(t, "add", "Wait for the review", "--waits-on", "pr:42")
	mustChecklist(t, "set", done, "--state", "done")

	out := mustChecklist(t, "render")
	open, closed := strings.Index(out, "Build step two"), strings.Index(out, "Land step one")
	waiting := strings.Index(out, "Wait for the review")
	if open < 0 || closed < 0 || waiting < 0 {
		t.Fatalf("render lacks an item:\n%s", out)
	}
	if open > closed || waiting > closed {
		t.Errorf("render put a closed item before an open one:\n%s", out)
	}
	if !strings.Contains(out, "pr:42") {
		t.Errorf("render lacks the wait:\n%s", out)
	}

	r := decodeJSON[checklistRenderOutput](t, mustChecklist(t, "render", "--json"))
	if r.Source != checklist.FromFile || r.Text != out {
		t.Errorf("render --json = %+v, want the text form's text", r)
	}
}

// secretToken is a GitHub-PAT-shaped string built at run time, so no
// secret-shaped literal is committed.
func secretToken() string { return "ghp_" + testsecret.Synthetic(2610230806, 36) }

// assertNoSecretEcho fails when text carries the token's prefix or any run of
// four of its characters: a redaction fingerprint is a part of the secret too.
func assertNoSecretEcho(t *testing.T, what, text, tok string) {
	t.Helper()
	if strings.Contains(text, tok[:4]) {
		t.Errorf("%s repeats the secret's prefix: %s", what, text)
	}
	for i := 4; i+4 <= len(tok); i++ {
		if strings.Contains(text, tok[i:i+4]) {
			t.Errorf("%s repeats part of the secret: %s", what, text)
			return
		}
	}
}

func TestChecklistRefusesASecretWithoutEchoingIt(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Build the verbs")
	before, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(checklist.FileRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	tok := secretToken()

	for _, tc := range []struct {
		name  string
		args  []string
		field string
	}{
		{"title", []string{"add", "Rotate " + tok + " today"}, ".title"},
		{"promise act", []string{"add", "Ship it", "--promise", "pr:7 merged => paste " + tok}, ".promise.act"},
	} {
		for _, asJSON := range []bool{false, true} {
			args := tc.args
			if asJSON {
				args = append(append([]string{}, args...), "--json")
			}
			out, errOut, code := runChecklist(t, args...)
			if code != 2 {
				t.Errorf("%s (json=%v): exit %d, want 2\n%s%s", tc.name, asJSON, code, out, errOut)
			}
			assertNoSecretEcho(t, tc.name, out+errOut, tok)
			if !strings.Contains(out+errOut, tc.field) || !strings.Contains(out+errOut, "github") {
				t.Errorf("%s (json=%v): the refusal does not name the field and the pattern kind:\n%s%s", tc.name, asJSON, out, errOut)
			}
		}
	}
	after, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(checklist.FileRelPath)))
	if err != nil || !bytes.Equal(before, after) {
		t.Errorf("a refused write changed the file (%v)", err)
	}
}

func TestChecklistRefusesASchemaViolationWithExit2(t *testing.T) {
	root := checklistCheckout(t)
	id := decodeJSON[checklistItemOutput](t, mustChecklist(t, "add", "Build the verbs", "--json")).ID
	before, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(checklist.FileRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	// marker is a value no refusal may repeat.
	const marker = "zq-unrepeated-value"
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"long title", []string{"add", strings.Repeat("x", checklist.MaxTitleRunes+1)}, "title"},
		{"bad waits-on", []string{"add", "Wait", "--waits-on", marker}, "waits_on"},
		{"bad next-look", []string{"add", "Wait", "--next-look", marker}, "next_look"},
		{"promise without =>", []string{"add", "Ship it", "--promise", marker}, "--promise"},
		{"unknown state", []string{"set", id, "--state", marker}, "state"},
		{"set without --state", []string{"set", id}, "--state"},
		{"unknown id", []string{"set", marker, "--state", "done"}, "id"},
		{"show unknown id", []string{"show", marker}, "id"},
	} {
		for _, asJSON := range []bool{false, true} {
			args := tc.args
			if asJSON {
				args = append(append([]string{}, args...), "--json")
			}
			out, errOut, code := runChecklist(t, args...)
			if code != 2 {
				t.Errorf("%s (json=%v): exit %d, want 2\n%s%s", tc.name, asJSON, code, out, errOut)
			}
			if strings.Contains(out+errOut, marker) {
				t.Errorf("%s (json=%v): the refusal repeats the value:\n%s%s", tc.name, asJSON, out, errOut)
			}
			if !strings.Contains(out+errOut, tc.want) {
				t.Errorf("%s (json=%v): the refusal does not name %q:\n%s%s", tc.name, asJSON, tc.want, out, errOut)
			}
			if asJSON {
				env := decodeJSON[errorEnvelope](t, out)
				if env.Abcd != "error" || env.ExitCode != 2 {
					t.Errorf("%s: --json refusal = %+v", tc.name, env)
				}
			}
		}
	}
	after, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(checklist.FileRelPath)))
	if err != nil || !bytes.Equal(before, after) {
		t.Errorf("a refused write changed the file (%v)", err)
	}
}

func TestChecklistWriteRefusesWithoutTheLocalTier(t *testing.T) {
	root := checklistCheckout(t)
	if err := os.RemoveAll(filepath.Join(root, filepath.FromSlash(checklist.TierRelPath))); err != nil {
		t.Fatal(err)
	}
	if out, errOut, code := runChecklist(t, "add", "Build the verbs"); code != 2 || !strings.Contains(out+errOut, checklist.TierRelPath) {
		t.Errorf("add with no local tier: exit %d, want 2 naming the tier\n%s%s", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(checklist.TierRelPath))); !os.IsNotExist(err) {
		t.Errorf("the refused add created the tier: %v", err)
	}
}

func TestChecklistUpdatedByFallsBackWithoutAHostSessionID(t *testing.T) {
	root := checklistCheckout(t)
	t.Setenv(hostSessionIDEnv, "")
	mustChecklist(t, "add", "Build the verbs")
	if c := onDisk(t, root); c.UpdatedBy == "" || c.UpdatedBy == testSessionID {
		t.Errorf("updated_by = %q, want the fallback writer's name", c.UpdatedBy)
	}
	// A value that is not a session id's shape is not taken as one.
	t.Setenv(hostSessionIDEnv, "not a session id")
	mustChecklist(t, "add", "Regenerate the reference")
	if c := onDisk(t, root); c.UpdatedBy == "not a session id" {
		t.Errorf("updated_by took a malformed session id")
	}
}

// TestChecklistAddRefusesATrackedChecklist: once git tracks the checklist, a
// change would rewrite the committed file and the next read would refuse it,
// losing the item, so add refuses with exit 2, names how to untrack it, and
// leaves the file as it was.
func TestChecklistAddRefusesATrackedChecklist(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Build the verbs")
	p := filepath.Join(root, filepath.FromSlash(checklist.FileRelPath))
	gitCmd(t, root, "add", "-f", checklist.FileRelPath)
	before, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if out, errOut, code := runChecklist(t, "add", "Lose this"); code != 2 || !strings.Contains(out+errOut, "git rm --cached") {
		t.Errorf("add over a tracked checklist: exit %d, want 2 naming git rm --cached\n%s%s", code, out, errOut)
	}
	if after, err := os.ReadFile(p); err != nil || !bytes.Equal(after, before) {
		t.Errorf("the refused add changed the tracked file: %v", err)
	}
}

// TestChecklistAddRecordsOwnerRefs: --owner-ref names the work an item is
// about, repeatable, in the order given, a repeat collapsed, through the same
// checked write as every other field (iss-2611281550014412).
func TestChecklistAddRecordsOwnerRefs(t *testing.T) {
	root := checklistCheckout(t)
	got := decodeJSON[checklistItemOutput](t, mustChecklist(t, "add", "Land the parser fix",
		"--owner-ref", "branch:fix/parser", "--owner-ref", "pr:42",
		"--owner-ref", "iss-2611100900000001", "--owner-ref", "branch:fix/parser", "--json"))
	want := []string{"branch:fix/parser", "pr:42", "iss-2611100900000001"}
	if strings.Join(got.Item.OwnerRefs, " ") != strings.Join(want, " ") {
		t.Errorf("owner_refs = %q, want %q", got.Item.OwnerRefs, want)
	}
	if c := onDisk(t, root); len(c.Items) != 1 || strings.Join(c.Items[0].OwnerRefs, " ") != strings.Join(want, " ") {
		t.Errorf("items on disk = %+v", c.Items)
	}
	if out := mustChecklist(t, "show", got.ID); !strings.Contains(out, "about: branch:fix/parser, pr:42, iss-2611100900000001") {
		t.Errorf("show does not list the refs:\n%s", out)
	}
}

// TestChecklistSetChangesOwnerRefsWithoutAState: set takes --owner-ref, which
// appends with a repeat collapsed, and --clear-owner-refs, which empties the
// list first, so the two together replace it; neither needs --state, and the
// state stays as it was unless --state is given too.
func TestChecklistSetChangesOwnerRefsWithoutAState(t *testing.T) {
	root := checklistCheckout(t)
	id := decodeJSON[checklistItemOutput](t, mustChecklist(t, "add", "Build the verbs", "--waits-on", "pr:7", "--json")).ID

	refs := func(args ...string) checklist.Item {
		t.Helper()
		return decodeJSON[checklistItemOutput](t, mustChecklist(t, append(append([]string{"set", id}, args...), "--json")...)).Item
	}
	if it := refs("--owner-ref", "branch:feat/a"); it.State != checklist.Waiting || strings.Join(it.OwnerRefs, " ") != "branch:feat/a" {
		t.Errorf("set --owner-ref = %+v, want the ref added and the state kept", it)
	}
	if it := refs("--owner-ref", "branch:feat/a", "--owner-ref", "pr:9"); strings.Join(it.OwnerRefs, " ") != "branch:feat/a pr:9" {
		t.Errorf("a second set = %q, want the new ref appended and the repeat collapsed", it.OwnerRefs)
	}
	if it := refs("--clear-owner-refs", "--owner-ref", "iss-2611100900000001"); strings.Join(it.OwnerRefs, " ") != "iss-2611100900000001" {
		t.Errorf("--clear-owner-refs with --owner-ref = %q, want the list replaced", it.OwnerRefs)
	}
	if it := refs("--state", "done", "--owner-ref", "pr:9"); it.State != checklist.Done || strings.Join(it.OwnerRefs, " ") != "iss-2611100900000001 pr:9" {
		t.Errorf("--state with --owner-ref = %+v, want both changed", it)
	}
	if it := refs("--clear-owner-refs"); len(it.OwnerRefs) != 0 || it.State != checklist.Done {
		t.Errorf("--clear-owner-refs = %+v, want no refs and the state kept", it)
	}
	if c := onDisk(t, root); len(c.Items) != 1 || len(c.Items[0].OwnerRefs) != 0 {
		t.Errorf("items on disk = %+v", c.Items)
	}
}

// TestChecklistSetDroppedRecordsTheBranchTips (iss-2612162309243963): setting
// an item dropped records the tip of each branch it names, as dropped_heads,
// so the stop check retires the branch only while it stays there; a branch
// this checkout does not hold records none, and leaving the dropped state
// clears them.
func TestChecklistSetDroppedRecordsTheBranchTips(t *testing.T) {
	root := checklistCheckout(t)
	gitAt(t, root, "-c", "user.email=t@example.com", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "seed")
	gitAt(t, root, "branch", "feat/superseded")
	tip := gitAt(t, root, "rev-parse", "refs/heads/feat/superseded")
	id := decodeJSON[checklistItemOutput](t, mustChecklist(t, "add", "The superseded stack",
		"--owner-ref", "branch:feat/superseded", "--owner-ref", "branch:feat/gone", "--owner-ref", "pr:4", "--json")).ID

	heads := func(args ...string) map[string]any {
		t.Helper()
		out := decodeJSON[struct {
			Item map[string]any `json:"item"`
		}](t, mustChecklist(t, append(append([]string{"set", id}, args...), "--json")...))
		h, _ := out.Item["dropped_heads"].(map[string]any)
		return h
	}
	if h := heads("--state", "dropped"); len(h) != 1 || h["feat/superseded"] != tip {
		t.Errorf("set --state dropped recorded dropped_heads %v, want feat/superseded at %s alone", h, tip)
	}
	onDisk(t, root)
	// The tip is kept beside the list, never in it (iss-2612241552008275).
	onFile := func(rel string) string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	const headsRel = checklist.TierRelPath + "/checklist.dropped-heads.json"
	if raw := onFile(headsRel); !strings.Contains(raw, tip) {
		t.Errorf("the tip recorded at the drop is not on disk:\n%s", raw)
	}
	for _, rel := range []string{checklist.FileRelPath, checklist.LastGoodRelPath} {
		if raw := onFile(rel); strings.Contains(raw, "dropped_heads") || strings.Contains(raw, tip) {
			t.Errorf("%s carries the tip, which older releases refuse:\n%s", rel, raw)
		}
	}

	// A change of references after the branch moved leaves the tip as it was.
	moved := gitAt(t, root, "-c", "user.email=t@example.com", "-c", "user.name=t",
		"commit-tree", "-p", tip, "-m", "after the drop", tip+"^{tree}")
	gitAt(t, root, "update-ref", "refs/heads/feat/superseded", moved)
	if h := heads("--owner-ref", "pr:9"); len(h) != 1 || h["feat/superseded"] != tip {
		t.Errorf("a change of references moved the tip: %v, want %s", h, tip)
	}
	if raw := onFile(headsRel); !strings.Contains(raw, tip) || strings.Contains(raw, moved) {
		t.Errorf("after a change of references the tips file holds:\n%s", raw)
	}

	if h := heads("--state", "working"); len(h) != 0 {
		t.Errorf("an item set back to working keeps dropped_heads %v", h)
	}
	// The entry goes with the write after the one that left dropped.
	mustChecklist(t, "add", "Another item")
	if raw := onFile(headsRel); strings.Contains(raw, tip) {
		t.Errorf("the write after leaving dropped kept the tip:\n%s", raw)
	}
}

// TestChecklistRefusesToReplaceATipsFileItCannotRead: the write refuses as it
// does over a list it cannot read, and leaves every file as it was.
func TestChecklistRefusesToReplaceATipsFileItCannotRead(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Build the verbs")
	heads := filepath.Join(root, filepath.FromSlash(checklist.TierRelPath+"/checklist.dropped-heads.json"))
	const newer = `{"schema":"abcd/checklist-dropped-heads/v1","items":{},"from_a_newer_abcd":true}`
	if err := os.WriteFile(heads, []byte(newer), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(checklist.FileRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	_, errOut, code := runChecklist(t, "add", "Another item")
	if code != 2 {
		t.Fatalf("add over a tips file it cannot read: exit %d, want 2 (%s)", code, errOut)
	}
	for _, want := range []string{"checklist.dropped-heads.json does not decode", "nothing was changed", "newer abcd",
		"a tip the list itself still carries"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("refusal %q does not say %q", errOut, want)
		}
	}
	if after, _ := os.ReadFile(heads); string(after) != newer {
		t.Errorf("the refused write changed the tips file:\n%s", after)
	}
	if after, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(checklist.FileRelPath))); !bytes.Equal(after, before) {
		t.Errorf("the refused write changed the list:\n%s", after)
	}
}

// TestChecklistOwnerRefRefusalsNameTheFieldNotTheValue: a ref the owner_refs
// rule refuses is refused by the write's own validation, exit 2, naming the
// field and never the value, and leaves the file as it was.
func TestChecklistOwnerRefRefusalsNameTheFieldNotTheValue(t *testing.T) {
	root := checklistCheckout(t)
	id := decodeJSON[checklistItemOutput](t, mustChecklist(t, "add", "Build the verbs", "--owner-ref", "pr:1", "--json")).ID
	before, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(checklist.FileRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	const marker = "zq-unrepeated-value"
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"add bad ref", []string{"add", "Wait", "--owner-ref", marker}, "owner_refs[0]"},
		{"add bad branch", []string{"add", "Wait", "--owner-ref", "pr:2", "--owner-ref", "branch:" + marker + "..x"}, "owner_refs[1]"},
		{"set bad ref", []string{"set", id, "--owner-ref", marker}, "owner_refs[1]"},
		{"set nothing to change", []string{"set", id}, "--owner-ref"},
		{"set unknown state with a ref", []string{"set", id, "--state", marker, "--owner-ref", "pr:3"}, "state"},
	} {
		out, errOut, code := runChecklist(t, append(tc.args, "--json")...)
		if code != 2 {
			t.Errorf("%s: exit %d, want 2\n%s%s", tc.name, code, out, errOut)
		}
		if strings.Contains(out+errOut, marker) {
			t.Errorf("%s: the refusal repeats the value:\n%s%s", tc.name, out, errOut)
		}
		if !strings.Contains(out+errOut, tc.want) {
			t.Errorf("%s: the refusal does not name %q:\n%s%s", tc.name, tc.want, out, errOut)
		}
	}
	after, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(checklist.FileRelPath)))
	if err != nil || !bytes.Equal(before, after) {
		t.Errorf("a refused write changed the file (%v)", err)
	}
}

// TestChecklistOwnerRefClearsTheStopHooksBehindNote: the stop check's note
// that the list is behind names --owner-ref, and naming the branch through it
// is what clears the note: while away, a stop over an unlisted branch blocks,
// and once `checklist add --owner-ref` names the branch a new session's stop
// goes unblocked (iss-2611040554222004's test).
func TestChecklistOwnerRefClearsTheStopHooksBehindNote(t *testing.T) {
	root := awayCheckout(t)
	t.Setenv(hostSessionIDEnv, testSessionID)
	pinStopClock(t, stopTestNow, time.UTC)
	owed := autonomy.Owed{Owned: []autonomy.OwnedRef{{Ref: "branch:feat/unlisted"}}}
	fakeOwed(t, &owed)
	setAwayAt(t, root, stopTestNow, false)

	out, so, _ := runStop(t, stopHookPayload(t, "s1", root, false, "Done.", "*/30 * * * *"))
	if out.Decision != "block" || !strings.Contains(out.Reason, "checklist is behind") || !strings.Contains(out.Reason, "--owner-ref") {
		t.Fatalf("away, the checklist behind: want a block naming --owner-ref, got %s", so)
	}

	mustChecklist(t, "add", "Ship the feature", "--owner-ref", "branch:feat/unlisted")
	if out, so, _ := runStop(t, stopHookPayload(t, "s2", root, false, "Done.", "*/30 * * * *")); out.Decision != "" || strings.Contains(so, "checklist is behind") {
		t.Fatalf("the checklist names the branch: the stop must not be blocked for it, got %s", so)
	}
}
