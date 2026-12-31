package guard

import (
	"fmt"
	"strings"
	"testing"
)

// loosening are commands that can loosen a GitHub setting, one group per shape
// the rule reads.
var loosening = []struct{ name, cmd string }{
	{"ruleset delete", `gh api -X DELETE repos/{owner}/{repo}/rulesets/123`},
	{"ruleset put", `gh api -X PUT repos/o/r/rulesets/123 --input rs.json`},
	{"ruleset org patch", `gh api --method PATCH orgs/acme/rulesets/5 -f enforcement=disabled`},
	{"ruleset method joined", `gh api --method=delete "repos/$R/rulesets/$ID"`},
	{"ruleset short joined", `gh api -XPUT repos/o/r/rulesets/1 --input f.json`},
	{"ruleset short equals", `gh api -X=DELETE repos/o/r/rulesets/1`},
	{"ruleset clustered", `gh api -iX DELETE repos/o/r/rulesets/1`},
	{"ruleset clustered joined", `gh api -iXDELETE repos/o/r/rulesets/1`},
	{"ruleset clustered header", `gh api -iH 'Accept: x' -X DELETE repos/o/r/rulesets/1`},
	{"protection clustered field", `gh api -iF x=y -X PUT repos/o/r/branches/main/protection`},
	{"ruleset method unfixed", `gh api -X "$M" repos/o/r/rulesets/1`},
	{"ruleset full url", `gh api -X DELETE https://api.github.com/repos/o/r/rulesets/1`},
	{"ruleset base variable", `gh api -X DELETE "$BASE/rulesets/1"`},
	{"ruleset query string", `gh api -X DELETE 'repos/o/r/rulesets/1?per_page=1'`},
	{"ruleset behind sudo", `sudo gh api -X DELETE repos/o/r/rulesets/1`},
	{"ruleset gh repo flag", `gh -R o/r api -X DELETE repos/{owner}/{repo}/rulesets/1`},
	{"ruleset method before api", `gh -X DELETE api repos/o/r/rulesets/1`},
	{"ruleset after another command", `echo hi && gh api -X DELETE repos/o/r/rulesets/1`},
	{"ruleset in bash -c", `bash -c 'gh api -X DELETE repos/o/r/rulesets/1'`},
	{"protection delete", `gh api -X DELETE repos/o/r/branches/main/protection`},
	{"protection first put", `gh api -X PUT repos/o/r/branches/main/protection --input p.json`},
	{"protection reviews patch", `gh api -X PATCH repos/o/r/branches/main/protection/required_pull_request_reviews -F required_approving_review_count=0`},
	{"protection admins delete", `gh api -X DELETE repos/o/r/branches/main/protection/enforce_admins`},
	{"protection slashed branch", `gh api -X DELETE repos/o/r/branches/release/1.0/protection`},
	{"protection variables", `gh api -X DELETE "repos/$R/branches/$B/protection"`},
	{"restrictions post by field", `gh api repos/o/r/branches/main/protection/restrictions/users -f 'users[]=x'`},
	{"restrictions post", `gh api -X POST repos/o/r/branches/main/protection/restrictions/teams --input t.json`},
	{"alerts delete", `gh api -X DELETE repos/o/r/vulnerability-alerts`},
	{"fixes delete", `gh api -X DELETE "repos/$R/automated-security-fixes"`},
	{"visibility", `gh api -X PATCH repos/o/r -f visibility=public`},
	{"private typed", `gh api -X PATCH repos/o/r -F private=false`},
	{"default branch", `gh api -X PATCH "repos/$R" -f default_branch=dev`},
	{"default branch joined", `gh api -X PATCH repos/{owner}/{repo} -fdefault_branch=dev`},
	{"visibility long joined", `gh api -X PATCH repos/o/r --raw-field=visibility=public`},
	{"visibility unfixed value", `gh api -X PATCH repos/o/r -f visibility="$V"`},
	{"visibility unfixed method", `gh api -X "$M" repos/o/r -f visibility=public`},
	{"scanning off", `gh api -X PATCH repos/o/r -f 'security_and_analysis[secret_scanning][status]=disabled'`},
	{"push protection off", `gh api -X PATCH repos/o/r --field 'security_and_analysis[secret_scanning_push_protection][status]=disabled'`},
	{"scanning unfixed", `gh api -X PATCH repos/o/r -f "security_and_analysis[secret_scanning][status]=$S"`},
	{"scanning from a file", `gh api -X PATCH repos/o/r -F 'security_and_analysis[secret_scanning][status]=@s.txt'`},
	{"bypass delegation off", `gh api -X PATCH repos/o/r -f 'security_and_analysis[secret_scanning_delegated_bypass][status]=disabled'`},
	{"advanced security off", `gh api -X PATCH repos/o/r -f 'security_and_analysis[advanced_security][status]=disabled'`},
	{"body from stdin", `gh api -X PATCH repos/o/r --input - <<< '{"visibility":"public"}'`},
	{"body from a file", `gh api --method PATCH "repos/$R" --input=body.json`},
	{"post by field", `gh api repos/o/r -f visibility=public`},
	{"post body", `gh api repos/o/r --input body.json`},
	{"post named variable repository", `gh api -X POST "repos/$O/$R" -F private=false`},
	{"post one variable repository", `gh api "repos/$R" --input body.json`},
	{"rename by field", `gh api repos/o/r/branches/main/rename -f new_name=trunk`},
	{"rename post", `gh api --method POST repos/{owner}/{repo}/branches/dev/rename --input n.json`},
	{"edit visibility", `gh repo edit o/r --visibility public --accept-visibility-change-consequences`},
	{"edit visibility joined", `gh repo edit --visibility=private`},
	{"edit default branch", `gh -R o/r repo edit --default-branch dev`},
	{"edit scanning off", `gh repo edit --enable-secret-scanning=false`},
	{"edit push protection off", `gh repo edit o/r --enable-secret-scanning-push-protection=false`},
	{"edit advanced security off", `gh repo edit o/r --enable-advanced-security=false`},
	{"edit scanning unfixed", `gh repo edit --enable-secret-scanning="$V"`},
	{"graphql update ruleset", `gh api graphql -f query='mutation{updateRepositoryRuleset(input:{repositoryRulesetId:"x"}){clientMutationId}}'`},
	{"graphql delete ruleset", `gh api graphql -f query='mutation{deleteRepositoryRuleset(input:{repositoryRulesetId:"x"}){clientMutationId}}'`},
	{"graphql create protection", `gh api graphql -f query='mutation{createBranchProtectionRule(input:{repositoryId:"x"}){clientMutationId}}'`},
	{"graphql update protection", `gh api graphql -f query='mutation{updateBranchProtectionRule(input:{branchProtectionRuleId:"x"}){clientMutationId}}'`},
	{"graphql delete protection", `gh api graphql -f query='mutation{deleteBranchProtectionRule(input:{branchProtectionRuleId:"x"}){clientMutationId}}'`},
	{"remote apply", `abcd ahoy remote apply --yes`},
	{"remote apply wrapper script", `scripts/abcd.sh ahoy remote apply --yes`},
	{"remote apply go run", `go run ./cmd/abcd ahoy remote apply --yes`},
	{"remote apply plugin root", `"$CLAUDE_PLUGIN_ROOT"/abcd ahoy remote apply --yes --json`},
	{"remote apply global flag", `abcd --json ahoy remote apply --yes`},
	{"remote apply yes between", `abcd ahoy remote --yes apply`},
	{"remote apply built name", `./bin/abcd-darwin-arm64 ahoy remote apply --yes=true`},
}

// notLoosening are commands the rule leaves alone in every mode.
var notLoosening = []string{
	`gh api repos/o/r/rulesets`,
	`gh api repos/o/r/rulesets/1`,
	`gh api -X POST repos/o/r/rulesets --input rs.json`,
	`gh api repos/o/r/rulesets --input rs.json`,
	`gh api -X POST "repos/$R/rulesets" --input rs.json`,
	`gh api repos/o/r/rules/branches/main`,
	`gh api repos/o/r/branches/main/protection`,
	`gh api -X GET repos/o/r/branches/main/protection -f x=y`,
	`gh api -X POST repos/o/r/branches/main/protection/enforce_admins`,
	`gh api -X POST repos/o/r/branches/main/protection/required_signatures`,
	`gh api -X POST repos/o/r/branches/main/protection/required_status_checks/contexts -f 'contexts[]=smoke'`,
	`gh api repos/o/r/branches/main/protection/restrictions/users`,
	`gh api -X PUT repos/o/r/vulnerability-alerts`,
	`gh api -X PUT repos/o/r/automated-security-fixes`,
	`gh api repos/o/r/vulnerability-alerts`,
	`gh api -X DELETE repos/o/r/git/refs/heads/feat`,
	`gh api -X DELETE repos/o/r/git/refs/heads/rulesets/old`,
	`gh api -X PUT repos/o/r/contents/.abcd/work/rulesets/main-protection.json -f message=x -f content=eA==`,
	`gh api -X PUT repos/o/r/contents/docs/branches/x/protection -f message=x -f content=eA==`,
	`gh api -X PATCH repos/o/r -f archived=true`,
	`gh api -X PATCH repos/o/r -f description='visibility=public'`,
	`gh api -X PATCH repos/o/r -f 'security_and_analysis[secret_scanning][status]=enabled'`,
	`gh api "repos/o/r" --jq .visibility`,
	`gh api -X PUT "repos/$REPO/collaborators/$U"`,
	`gh api -X PATCH repos/o/r/pulls/1 -f body='visibility=public'`,
	`gh api -X PATCH repos/o/r/security-advisories/GHSA-aaaa-bbbb-cccc -f state=closed`,
	`gh api -X POST repos/o/r/security-advisories --input a.json`,
	`gh api -X POST repos/o/r/actions/runs/1/rerun`,
	`gh api -X DELETE repos/o/r/actions/caches/1`,
	`gh api -X DELETE "$URL"`,
	`gh api repos/o/r -f description=probe`,
	`gh api "repos/$R/issues" --input body.json`,
	`gh api "repos/$R/rulesets" --input rs.json`,
	`gh api "repos/$T/generate" -f private=true`,
	`gh api -X PATCH repos/o/r/pulls/1 --input body.json`,
	`gh repo edit --enable-advanced-security`,
	`gh api -X DELETE repos/o/r/branches/main`,
	`gh repo edit --description 'what it is'`,
	`gh repo edit --add-topic go --delete-branch-on-merge`,
	`gh repo edit --enable-secret-scanning`,
	`gh repo edit --enable-secret-scanning=true --enable-secret-scanning-push-protection`,
	`gh repo edit --enable-auto-merge=false`,
	`gh repo view --json visibility,defaultBranchRef`,
	`gh api graphql -f query='query{repository(owner:"o",name:"r"){rulesets(first:5){nodes{name}}}}'`,
	`gh api graphql -f query='mutation{createRepositoryRuleset(input:{sourceId:"x"}){clientMutationId}}'`,
	`gh issue create --title t --body 'never run deleteRepositoryRuleset'`,
	`gh pr create --title t --body-file b.md`,
	`abcd ahoy remote apply`,
	`abcd ahoy remote apply --yes=false`,
	`abcd ahoy --remote`,
	`abcd ahoy install --yes`,
	`abcd capture "an agent ran abcd ahoy remote apply --yes"`,
	`abcd capture 'gh api -X DELETE repos/o/r/rulesets/1'`,
	`git grep -n "ahoy remote apply --yes"`,
	// A file or a label below a repository a variable holds is named by the
	// person, whatever that name is.
	`gh api -X PUT "repos/$REPO/contents/rulesets/main.json" -f message=x -f content=eA==`,
	`gh api -X DELETE "repos/$REPO/contents/rulesets/main.json" -f message=x -f sha=abc`,
	`gh api -X PUT "repos/$REPO/contents/branches/a/protection" -f message=x -f content=eA==`,
	`gh api -X DELETE "repos/$REPO/labels/vulnerability-alerts"`,
}

// entryLeads names, for the loosening commands an older registry entry also
// refuses, that entry: its words lead, and this rule is listed beside it.
var entryLeads = map[string]string{
	"body from a file":               "gh-api-ref-input",
	"post named variable repository": "gh-api-run-cancel-unread",
	"post one variable repository":   "gh-api-run-cancel-unread-field",
}

func TestAutoRefusesWhatCanLoosenAGitHubSetting(t *testing.T) {
	for _, c := range loosening {
		t.Run(c.name, func(t *testing.T) {
			reads := 0
			d, err := Defaults().WithMergeMode(modeOf(false, &reads)).Check(c.cmd)
			if err != nil {
				t.Fatal(err)
			}
			if lead := entryLeads[c.name]; lead != "" {
				if d.Verdict != VerdictBlock || d.EntryID != lead || !containsString(d.Matches, githubSettingsEntryID) {
					t.Fatalf("Check(%q) = %q via %q, matches %v, want a block via %q with %q listed", c.cmd, d.Verdict, d.EntryID, d.Matches, lead, githubSettingsEntryID)
				}
				wantSilent(t, "with a human facilitator", modeOf(true, &reads), c.cmd)
				return
			}
			if d.Verdict != VerdictBlock || d.EntryID != githubSettingsEntryID {
				t.Fatalf("Check(%q) = %q via %q (%s), want a block via %q", c.cmd, d.Verdict, d.EntryID, d.Message, githubSettingsEntryID)
			}
			for _, want := range []string{
				"facilitator.mode is auto, so no person watches this session, and a change that can loosen a GitHub setting is the person's.",
				`abcd mode queue "<step>" --act ruleset`,
				// The rule cannot judge direction, and says so with what is left.
				"so one that only tightens is refused too.",
				"a new ruleset, or a required status check or required signatures by POST.",
				"Do not send the refused change another way.",
			} {
				if !strings.Contains(d.Message, want) {
					t.Fatalf("Check(%q) says %q, want it to say %q", c.cmd, d.Message, want)
				}
			}
			wantSilent(t, "with a human facilitator", modeOf(true, &reads), c.cmd)
		})
	}
}

func TestAutoLeavesOtherGitHubCommandsAlone(t *testing.T) {
	for _, cmd := range notLoosening {
		reads := 0
		wantSilent(t, "on auto", modeOf(false, &reads), cmd)
	}
}

// wantSilent: the rule says nothing of cmd, and the line is judged as it is
// with no mode handed in, so what another entry blocks it still blocks.
func wantSilent(t *testing.T, when string, mode MergeMode, cmd string) {
	t.Helper()
	base, err := Defaults().Check(cmd)
	if err != nil {
		t.Fatalf("Check(%q): %v", cmd, err)
	}
	d, err := Defaults().WithMergeMode(mode).Check(cmd)
	if err != nil || d.Verdict != base.Verdict || d.EntryID != base.EntryID || containsString(d.Matches, githubSettingsEntryID) {
		t.Errorf("%s, Check(%q) = %q via %q, matches %v, %v; want the rule silent and %q via %q",
			when, cmd, d.Verdict, d.EntryID, d.Matches, err, base.Verdict, base.EntryID)
	}
}

// TestTheModeIsReadOnlyForAGitHubSettingsShape: reading the mode fetches, so a
// line with no shape of the rule or of the merge rule costs no read.
func TestTheModeIsReadOnlyForAGitHubSettingsShape(t *testing.T) {
	reads := 0
	r := Defaults().WithMergeMode(modeOf(false, &reads))
	for _, cmd := range []string{
		`ls -la`,
		`gh api repos/o/r/rulesets/1`,
		`gh api -X POST repos/o/r/rulesets --input rs.json`,
		`gh repo edit --description x`,
		`abcd ahoy remote apply`,
		`gh issue list`,
	} {
		if _, err := r.Check(cmd); err != nil {
			t.Fatal(err)
		}
		if reads != 0 {
			t.Fatalf("Check(%q) read the mode %d times, want none", cmd, reads)
		}
	}
	if _, err := r.Check(`gh api -X DELETE repos/o/r/rulesets/1`); err != nil || reads != 1 {
		t.Fatalf("a shape read the mode %d times, %v; want one", reads, err)
	}
}

// TestTheGitHubSettingsRefusalSpeaksForTheRepositoryDeleteEntry: where the
// registry's entry for deleting a repository also fires, the rule's words are
// the ones said on auto, and the entry's verdict is unchanged in every mode.
func TestTheGitHubSettingsRefusalSpeaksForTheRepositoryDeleteEntry(t *testing.T) {
	for _, cmd := range []string{
		`gh api --method=delete "repos/$R/rulesets/$ID"`,
		`gh api -X DELETE "repos/$R/automated-security-fixes"`,
		`gh api -X "$M" repos/o/r -f visibility=public`,
	} {
		reads := 0
		d, err := Defaults().WithMergeMode(modeOf(false, &reads)).Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != githubSettingsEntryID ||
			!containsString(d.Matches, githubSettingsEntryID) || !containsString(d.Matches, repoDeleteRouteEntryID) {
			t.Errorf("on auto, Check(%q) = %q via %q, matches %v, %v; want %q speaking with %q listed",
				cmd, d.Verdict, d.EntryID, d.Matches, err, githubSettingsEntryID, repoDeleteRouteEntryID)
		}
		for when, mode := range map[string]MergeMode{"human": modeOf(true, &reads), "unread": unreadMode} {
			d, err := Defaults().WithMergeMode(mode).Check(cmd)
			if err != nil || d.Verdict != VerdictBlock || d.EntryID != repoDeleteRouteEntryID {
				t.Errorf("%s, Check(%q) = %q via %q, %v; want the entry's block", when, cmd, d.Verdict, d.EntryID, err)
			}
		}
	}
}

// TestTheGitHubSettingsRefusalSpeaksForTheRepositoryDeleteEntryInAScript:
// a script's blockers reach the line as verdicts of their own, and the same
// words lead there; a repository delete in a script keeps its own.
func TestTheGitHubSettingsRefusalSpeaksForTheRepositoryDeleteEntryInAScript(t *testing.T) {
	dir := scriptTree(t, map[string]string{
		"ruleset.sh": `gh api -X DELETE "repos/$R/rulesets/$ID"`,
		"outer.sh":   "bash ruleset.sh",
		"delete.sh":  `gh api -X DELETE "repos/$R"`,
	})
	reads := 0
	r := readingRegistry(dir, "").WithMergeMode(modeOf(false, &reads))
	for _, cmd := range []string{`bash ruleset.sh`, `bash outer.sh`} {
		d, err := r.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != githubSettingsEntryID ||
			!containsString(d.Matches, repoDeleteRouteEntryID) || strings.Contains(d.Message, "is ordinary work") {
			t.Errorf("Check(%q) = %q via %q, matches %v, %v (%s); want %q speaking with %q listed",
				cmd, d.Verdict, d.EntryID, d.Matches, err, d.Message, githubSettingsEntryID, repoDeleteRouteEntryID)
		}
	}
	if d, err := r.Check(`bash delete.sh`); err != nil || d.Verdict != VerdictBlock || d.EntryID != scriptHazardEntryID {
		t.Errorf("a script that deletes the repository = %q via %q, %v; want %q", d.Verdict, d.EntryID, err, scriptHazardEntryID)
	}
}

// TestAClusteredApproveFlagIsReadByTheApprovalRule: `-ab` is -a and -b, and
// a letter after a flag that takes a value is that flag's value.
func TestAClusteredApproveFlagIsReadByTheApprovalRule(t *testing.T) {
	for _, human := range []bool{true, false} {
		reads := 0
		r := Defaults().WithMergeMode(modeOf(human, &reads))
		for _, cmd := range []string{
			`gh pr review 12 -ab "LGTM"`,
			`gh pr review 12 -aF note.md`,
			`gh pr review -aR o/r 12`,
			`gh pr review 12 -abLGTM`,
			`gh pr review 12 -b "- a nit" -a`,
			`gh pr review 12 -ab"$BODY"`,
			`gh pr review 12 -ab"$(cat notes.md)"`,
			`gh pr review 12 --approve="$V"`,
			`gh pr review 12 --body $NOTE --body --approve`,
			`gh pr review 12 -b $(true) -b -a`,
			`bash -c "gh pr review 12 --body $NOTE --body --approve"`,
		} {
			d, err := r.Check(cmd)
			if err != nil || d.Verdict != VerdictBlock || d.EntryID != approveForgeEntryID {
				t.Errorf("human %v: Check(%q) = %q via %q, %v; want a block via %q", human, cmd, d.Verdict, d.EntryID, err, approveForgeEntryID)
			}
		}
		for _, cmd := range []string{
			`gh pr review 12 -cb "a fine day"`,
			`gh pr review 12 -rbsame`,
			`gh pr review 12 --comment -Fa.md`,
			`gh pr review 12 -a=false -c -b ok`,
			`gh pr review 12 --comment --body "- a nit: rename this"`,
			`gh pr review 12 -cb "- a nit"`,
			`gh pr review 12 -r -b "-race is missing"`,
			`gh pr review 12 --request-changes --body "- the name is unclear"`,
			`gh pr review 12 --comment --body "$BODY"`,
		} {
			d, err := r.Check(cmd)
			if err != nil || d.Verdict == VerdictBlock {
				t.Errorf("human %v: Check(%q) = %q via %q, %v; want it allowed", human, cmd, d.Verdict, d.EntryID, err)
			}
		}
	}
}

// flagOrderAllowed are lines the flag-order refusal leaves alone: the command
// written first, a command whose first word is no group a rule reads, and a
// program the line does not fix, which is not read as gh.
var flagOrderAllowed = []string{
	`gh pr list --state open`,
	`gh -R o/r pr view 12`,
	`gh --repo=o/r pr view 12`,
	`gh pr --help`,
	`gh --version`,
	`gh repo edit o/r --description x`,
	`gh pr review 12 --comment --body "$BODY"`,
	`gh api -X GET repos/o/r/pulls -f state=open`,
	`gh issue list -l bug --search new`,
	`gh search --limit 5 repos abcd`,
	`gh search --limit 5 prs review`,
	`gh browse --branch new`,
	`gh status --org api`,
	`"$GIT" checkout -b new`,
	`"$GIT" -C "$WT" merge origin/main`,
	`"$KUBECTL" -n prod delete pod x`,
	`$SUDO git -C /srv/app merge origin/main`,
	`"$DOCKER" --context x create img`,
	`"$PY" gen.py --mode create`,
}

// TestAFlagBeforeAGhVerbIsRefusedInEveryMode: the rules read a verb's flags
// after it, so a line with one in front is refused.
func TestAFlagBeforeAGhVerbIsRefusedInEveryMode(t *testing.T) {
	for _, human := range []bool{true, false} {
		reads := 0
		r := Defaults().WithMergeMode(modeOf(human, &reads))
		for _, cmd := range []string{
			`gh pr --approve 12 review`,
			`gh pr -a 12 review`,
			`gh --approve 12 pr review`,
			`gh --approve=true pr review 12`,
			`gh repo --visibility=public edit o/r`,
			`gh repo --enable-advanced-security=false edit o/r`,
			`gh pr --squash 12 merge`,
			`GH=gh; "$GH" pr --approve 12 review`,
			`$DIR/gh pr --approve 12 review`,
		} {
			d, err := r.Check(cmd)
			if err != nil || d.Verdict != VerdictBlock || !containsString(d.Matches, ghFlagsFirstEntryID) {
				t.Errorf("human %v: Check(%q) = %q via %q, %v; want a block carrying %q", human, cmd, d.Verdict, d.EntryID, err, ghFlagsFirstEntryID)
			}
		}
		files := map[string]string{}
		for i, line := range flagOrderAllowed {
			files[fmt.Sprintf("allowed%d.sh", i)] = line
		}
		in := readingRegistry(scriptTree(t, files), "").WithMergeMode(modeOf(human, &reads))
		for i, line := range flagOrderAllowed {
			for _, run := range []struct {
				reg Registry
				cmd string
			}{{r, line}, {in, fmt.Sprintf("bash allowed%d.sh", i)}} {
				d, err := run.reg.Check(run.cmd)
				if err != nil || d.Verdict == VerdictBlock || containsString(d.Matches, ghFlagsFirstEntryID) {
					t.Errorf("human %v: Check(%q) of %q = %q via %q, %v; want it allowed", human, run.cmd, line, d.Verdict, d.EntryID, err)
				}
			}
		}
	}
	if !containsString(reservedEntryIDs, ghFlagsFirstEntryID) {
		t.Errorf("reservedEntryIDs = %v, want %q listed", reservedEntryIDs, ghFlagsFirstEntryID)
	}
}

// TestAClusteredIncludeFlagIsReadByTheMergeRuleToo: -i clustered before a
// flag that takes a value is read as that flag, so the merge and approval
// rules read the route, the method and the field written that way.
func TestAClusteredIncludeFlagIsReadByTheMergeRuleToo(t *testing.T) {
	reads := 0
	r := Defaults().WithMergeMode(modeOf(true, &reads))
	for _, c := range []struct{ cmd, id string }{
		{`gh api -iX PUT repos/{owner}/{repo}/pulls/1/merge`, mergeRESTEntryID},
		{`gh api -iXPUT repos/{owner}/{repo}/pulls/1/merge`, mergeRESTEntryID},
		{`gh api -iH 'Accept: x' -X PUT repos/{owner}/{repo}/pulls/1/merge`, mergeRESTEntryID},
		{`gh api -iH 'Accept: x' repos/{owner}/{repo}/pulls/12/reviews -f event=APPROVE`, approveForgeEntryID},
		{`gh api repos/{owner}/{repo}/pulls/12/reviews -if event=APPROVE`, approveForgeEntryID},
	} {
		d, err := r.Check(c.cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != c.id {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", c.cmd, d.Verdict, d.EntryID, err, c.id)
		}
	}
}

// TestTheEndpointOfAGhAPICallIsReadAsBefore: a line with no such cluster
// gives the merge rule the endpoint word it gave before the cluster was read.
func TestTheEndpointOfAGhAPICallIsReadAsBefore(t *testing.T) {
	for _, c := range []struct{ words, endpoint string }{
		{`repos/o/r`, "repos/o/r"},
		{`-X PUT repos/o/r`, "repos/o/r"},
		{`-XPUT repos/o/r`, "repos/o/r"},
		{`--method PUT repos/o/r`, "repos/o/r"},
		{`-H x repos/o/r`, "repos/o/r"},
		{`-i repos/o/r`, "repos/o/r"},
		{`-i -X PUT repos/o/r`, "repos/o/r"},
		{`-f k=v --jq .x repos/o/r`, "repos/o/r"},
		{`--include -R o/r repos/o/r`, "repos/o/r"},
		{`-- repos/o/r`, "repos/o/r"},
	} {
		s := segment{tokens: strings.Fields(c.words)}
		eps := apiEndpoints(s, 0)
		if len(eps) != 1 || s.tokens[eps[0]] != c.endpoint {
			t.Errorf("apiEndpoints(%q) = %v, want the word %q alone", c.words, eps, c.endpoint)
		}
	}
}

// unreadMode is a facilitator.mode that cannot be read, as a front door hands
// it in.
func unreadMode() (bool, string) { return true, ModeUnreadPrefix + "origin does not answer)" }

// TestTheGitHubSettingsIDIsReserved: no repository entry may speak under the
// rule's id.
func TestTheGitHubSettingsIDIsReserved(t *testing.T) {
	if !containsString(reservedEntryIDs, githubSettingsEntryID) {
		t.Errorf("reservedEntryIDs = %v, want %q listed", reservedEntryIDs, githubSettingsEntryID)
	}
}

func TestNoModeNoGitHubSettingsVerdict(t *testing.T) {
	for _, c := range loosening {
		d, err := Defaults().Check(c.cmd)
		if err != nil || d.EntryID == githubSettingsEntryID {
			t.Errorf("a registry with no mode: Check(%q) = %+v, %v", c.cmd, d, err)
		}
	}
}

// TestAnUnreadableModeWarnsOfAGitHubSettingsShape: a mode that cannot be read
// counts as human for a merge, and here warns rather than refuses.
func TestAnUnreadableModeWarnsOfAGitHubSettingsShape(t *testing.T) {
	unread := MergeMode(func() (bool, string) {
		return true, ModeUnreadPrefix + "origin could not say which branch is its default), so it counts as human"
	})
	r := Defaults().WithMergeMode(unread)
	for _, c := range loosening {
		d, err := r.Check(c.cmd)
		if err != nil {
			t.Fatal(err)
		}
		// A line another entry blocks stays blocked, by that entry.
		if base, _ := Defaults().Check(c.cmd); base.Verdict == VerdictBlock {
			if d.Verdict != VerdictBlock || d.EntryID != base.EntryID {
				t.Errorf("unread, Check(%q) = %q via %q, want %q via %q", c.cmd, d.Verdict, d.EntryID, base.Verdict, base.EntryID)
			}
			continue
		}
		if d.Verdict != VerdictWarn || d.EntryID != githubSettingsEntryID ||
			!strings.Contains(d.Message, "facilitator.mode cannot be read, so the guard did not check whether this GitHub settings change is the person's.") ||
			!strings.Contains(d.Message, "Ask the person if it loosens a setting.") {
			t.Errorf("Check(%q) = %q via %q (%s), want the rule's warning", c.cmd, d.Verdict, d.EntryID, d.Message)
		}
	}
	for _, cmd := range notLoosening {
		if d, err := r.Check(cmd); err != nil || d.EntryID == githubSettingsEntryID {
			t.Errorf("Check(%q) = %+v, %v; want no line from the rule", cmd, d, err)
		}
	}
}

// TestAScriptHoldingAGitHubSettingsChangeIsRefused: a block is carried out of
// a script the line runs, and a warning is not.
func TestAScriptHoldingAGitHubSettingsChangeIsRefused(t *testing.T) {
	dir := scriptTree(t, map[string]string{
		"loosen.sh": "gh api -X DELETE repos/o/r/rulesets/1",
		"apply.sh":  "scripts/abcd.sh ahoy remote apply --yes",
		"read.sh":   "gh api repos/o/r/rulesets/1",
	})
	reads := 0
	r := readingRegistry(dir, "").WithMergeMode(modeOf(false, &reads))
	for _, cmd := range []string{`bash loosen.sh`, `./apply.sh`} {
		d, err := r.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || !strings.Contains(strings.Join(d.Matches, " "), githubSettingsEntryID) {
			t.Errorf("Check(%q) = %+v, %v; want a block carrying %q", cmd, d, err, githubSettingsEntryID)
		}
	}
	if d, err := r.Check(`bash read.sh`); err != nil || d.Verdict != VerdictAllow {
		t.Errorf("a script that reads = %+v, %v; want it allowed", d, err)
	}
}
