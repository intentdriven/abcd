package ahoy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// abcdBranchRoutes is the Dessau repository with nothing protecting abcd's
// own branches and no ruleset of its own yet.
func abcdBranchRoutes() ghRoutes {
	r := dessauRoutes()
	r["GET repos/"+auditRepo+"/rulesets?per_page=100&includes_parents=false"] = ghRoute{Body: `[]`}
	for _, probe := range []string{"abcd/spotcheck", "abcd/reserve/iss-1", "abcd/status/probe"} {
		r["GET repos/"+auditRepo+"/rules/branches/"+probe] = ghRoute{Body: `[]`}
	}
	return r
}

// abcdRulesetPosts is every ruleset body the apply created for abcd's own
// branches, by name.
func abcdRulesetPosts(t *testing.T, logPath string) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, c := range callsTo(t, logPath, "POST", "repos/"+auditRepo+"/rulesets") {
		var body map[string]any
		if err := json.Unmarshal([]byte(stdinOf(c)), &body); err != nil {
			t.Fatal(err)
		}
		if name, _ := body["name"].(string); strings.HasSuffix(name, " branch") || strings.HasSuffix(name, " branches") {
			out[name] = body
		}
	}
	return out
}

// TestRemoteApplyProtectsAbcdsOwnBranches is dcn-2612021307052202: apply
// creates abcd: spotcheck branch, abcd: reserve branches and abcd: status
// branches, each on its family in the abcd/ folder and blocking deletion and
// forced pushes, the reserve one bypassed by the declared abcd App alone,
// and mirrors each.
func TestRemoteApplyProtectsAbcdsOwnBranches(t *testing.T) {
	setupHermetic(t)
	logPath, _ := ghRoutedFake(t, abcdBranchRoutes())
	repo := dessauRepo(t)
	setConfigValue(t, repo, "github", "app_id", 4242)

	read, err := RemoteRead(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{settingSpotcheckBranch, settingReserveBranches, settingStatusBranches} {
		if f := findingOf(read.Audit, s); f.State != findingDiffers || f.Current != "deletion and forced pushes allowed" {
			t.Errorf("%s = %+v; want it differing, deletion and forced pushes allowed", s, f)
		}
	}

	// The App the reserve ruleset will let delete spent reservations is named
	// before the apply asks, in the text and in --json.
	if f := findingOf(read.Audit, settingReserveBranches); !strings.Contains(f.Note, "GitHub App 4242") {
		t.Errorf("reserve_branches note = %q; want it to name the App 4242", f.Note)
	}
	if data, _ := json.Marshal(read.Audit); !strings.Contains(string(data), `"app_id":4242`) {
		t.Errorf("the audit's JSON = %s; want app_id 4242", data)
	}

	res, err := RemoteApply(repo, confirmingPrompter{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != "clean" {
		t.Fatalf("status %q, notes %v", res.Status, res.Notes)
	}
	named := false
	for _, c := range res.Changes {
		named = named || (strings.HasPrefix(c, settingReserveBranches+":") && strings.Contains(c, "GitHub App 4242"))
	}
	if !named {
		t.Errorf("changes = %q; want the reserve_branches line to name the App 4242", res.Changes)
	}
	posts := abcdRulesetPosts(t, logPath)
	want := map[string]string{
		"abcd: spotcheck branch": "refs/heads/abcd/spotcheck",
		"abcd: reserve branches": "refs/heads/abcd/reserve/**",
		"abcd: status branches":  "refs/heads/abcd/status/**",
	}
	if len(posts) != len(want) {
		t.Fatalf("created %d rulesets for abcd's branches, want %d: %v", len(posts), len(want), posts)
	}
	for name, ref := range want {
		body, ok := posts[name]
		if !ok {
			t.Fatalf("no ruleset %q was created: %v", name, posts)
		}
		data, _ := json.Marshal(body)
		got := string(data)
		if body["target"] != "branch" || body["enforcement"] != "active" ||
			!strings.Contains(got, `"include":["`+ref+`"]`) ||
			!strings.Contains(got, `{"type":"deletion"}`) || !strings.Contains(got, `{"type":"non_fast_forward"}`) {
			t.Errorf("%s = %s; want an active branch ruleset on %s blocking deletion and forced pushes", name, got, ref)
		}
		actors, _ := body["bypass_actors"].([]any)
		switch name {
		case "abcd: reserve branches":
			if len(actors) != 1 || !strings.Contains(got, `"bypass_actors":[{"actor_id":4242,"actor_type":"Integration","bypass_mode":"always"}]`) {
				t.Errorf("%s bypass = %v; want the declared App 4242 alone", name, actors)
			}
		default:
			if len(actors) != 0 {
				t.Errorf("%s bypass = %v; want none", name, actors)
			}
		}
	}
	for _, name := range []string{"abcd-spotcheck-branch.json", "abcd-reserve-branches.json", "abcd-status-branches.json"} {
		if _, err := os.Stat(filepath.Join(repo, ".abcd", "work", "rulesets", name)); err != nil {
			t.Errorf("ruleset mirror %s: %v", name, err)
		}
	}
}

// TestTheReserveRulesetIsOwedWithoutADeclaredApp: with no abcd App declared,
// the audit lists the reserve branches' ruleset as owed, naming the key that
// declares one, and the apply creates the other two alone, never the reserve
// one without its bypass.
func TestTheReserveRulesetIsOwedWithoutADeclaredApp(t *testing.T) {
	setupHermetic(t)
	logPath, _ := ghRoutedFake(t, abcdBranchRoutes())
	repo := dessauRepo(t)

	res, err := RemoteApply(repo, confirmingPrompter{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if f := findingOf(res.Audit, settingReserveBranches); f.State != findingOwed || !strings.Contains(f.Note, "github.app_id") {
		t.Fatalf("reserve_branches = %+v; want it owed, naming github.app_id", f)
	}
	posts := abcdRulesetPosts(t, logPath)
	if _, ok := posts["abcd: reserve branches"]; ok || len(posts) != 2 {
		t.Fatalf("created %v; want the spotcheck and status rulesets alone", posts)
	}
}

// TestAProtectedFamilyIsLeftAlone: a family whose effective rules already
// block deletion and forced pushes, by any ruleset, is ok and not written.
func TestAProtectedFamilyIsLeftAlone(t *testing.T) {
	setupHermetic(t)
	routes := abcdBranchRoutes()
	routes["GET repos/"+auditRepo+"/rules/branches/abcd/spotcheck"] = ghRoute{Body: `[{"type":"deletion"},{"type":"non_fast_forward"}]`}
	routes["GET repos/"+auditRepo+"/rules/branches/abcd/status/probe"] = ghRoute{Body: `[{"type":"deletion"}]`}
	logPath, _ := ghRoutedFake(t, routes)
	repo := dessauRepo(t)

	res, err := RemoteApply(repo, confirmingPrompter{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if f := findingOf(res.Audit, settingSpotcheckBranch); f.State != findingOK {
		t.Errorf("spotcheck_branch = %+v; want ok", f)
	}
	if f := findingOf(res.Audit, settingStatusBranches); f.State != findingDiffers || f.Current != "forced pushes allowed" {
		t.Errorf("status_branches = %+v; want it differing, forced pushes allowed", f)
	}
	if posts := abcdRulesetPosts(t, logPath); len(posts) != 1 || posts["abcd: status branches"] == nil {
		t.Fatalf("created %v; want the status ruleset alone", posts)
	}
}

// TestGitHubAppIDMustBeAnAppsNumber: github.app_id is refused unless it is a
// whole positive number.
func TestGitHubAppIDMustBeAnAppsNumber(t *testing.T) {
	for _, bad := range []any{"4242", -1, 0, 1.5, true} {
		if _, err := readGitHubOverrides(map[string]any{"github": map[string]any{"app_id": jsonNumber(bad)}}); err == nil {
			t.Errorf("github.app_id %v was accepted", bad)
		}
	}
	ov, err := readGitHubOverrides(map[string]any{"github": map[string]any{"app_id": float64(4242)}})
	if err != nil || ov.appID != 4242 {
		t.Fatalf("github.app_id 4242 = %+v, %v", ov, err)
	}
}

// jsonNumber is v as encoding/json decodes it into an any.
func jsonNumber(v any) any {
	data, _ := json.Marshal(v)
	var out any
	_ = json.Unmarshal(data, &out)
	return out
}

// findingOf is the audit's finding for setting.
func findingOf(a *SettingsAudit, setting string) Finding {
	if a == nil {
		return Finding{}
	}
	for _, f := range a.Findings {
		if f.Setting == setting {
			return f
		}
	}
	return Finding{}
}
