package experiment

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/drainrule"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// offerConfig holds one model for each answer the lab gives: what can review,
// what can build, and one for each refusal.
const offerConfig = `{"oracle":{"api":{
"anthropic":{"base_url":"https://api.anthropic.com/v1","key":"anthropic","models":["reads","unpriced"]},
"openrouter":{"base_url":"https://openrouter.ai/api/v1","key":"openrouter","models":["vendor/model","vendor/other","vendor/loose"],"pins":{
 "vendor/model":{"order":["deepinfra"],"quantizations":["fp8"],"canonical_slug":"vendor/model-20240723"},
 "vendor/other":{"order":["deepinfra"],"quantizations":["fp8"],"canonical_slug":"vendor/other-20240723"}}},
"vertex":{"api":"vertex","base_url":"https://aiplatform.googleapis.com/v1/projects/my-proj/locations/global","key":"vertex","models":["gemini"]},
"elsewhere":{"base_url":"https://api.example.com/v1","key":"elsewhere","models":["far"]},
"local":{"base_url":"http://127.0.0.1:11535/v1","models":["a","b","loose"],"pins":{"a":PIN,"b":PIN}}}},
"runner":{"opencode":{},"claude":{}},
"matrix":{"spend_cap":{"amount":25,"unit":"usd"},"cost_per_copy":{
 "anthropic/reads":{"amount":0.4,"unit":"usd"},"vertex/gemini":{"amount":0.4,"unit":"usd"},
 "openrouter/vendor/model":{"amount":0.05,"unit":"usd"},"openrouter/vendor/other":{"amount":0.004,"unit":"usd"},
 "openrouter/vendor/loose":{"amount":0.05,"unit":"usd"},"elsewhere/far":{"amount":0.1,"unit":"usd"}}}}`

// offerMachine is machine with offerConfig, each replacement applied to it, a
// key stored for each block that names one and no harness to ask anything of.
func offerMachine(t *testing.T, replace ...string) (*gittest.Repo, Host) {
	t.Helper()
	r, h := machine(t)
	config := strings.NewReplacer(append(replace, "PIN", localPin)...).Replace(offerConfig)
	if err := os.WriteFile(abcdhome.Path(h.Home, "config.json"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"anthropic", "openrouter", "elsewhere"} {
		if _, err := credential.Set(h.Home, name, credential.Choice{Home: credential.HomeABCD, Value: testsecret.Synthetic(uint64(700+i), 40)}); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", "/usr/bin:/bin")
	t.Setenv("ANTHROPIC_API_KEY", "")
	return r, h
}

func offersOf(t *testing.T, h Host) map[string]matrix.ModelOffer {
	t.Helper()
	rows, _, err := h.Models(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]matrix.ModelOffer{}
	for _, m := range rows {
		out[m.Model] = m
	}
	return out
}

// Each refusal of the plan, and of the launch before it claims a copy, has a
// model that draws it, and that model cannot be chosen in that role.
func TestEachModelTheLabRefusesSaysWhy(t *testing.T) {
	_, h := offerMachine(t)
	got := offersOf(t, h)
	for _, tc := range []struct {
		model             string
		reviewer, builder string // a part of the reason, "" where it can be chosen
	}{
		{"anthropic/reads", "", ""},
		{"vertex/gemini", "uses the vertex API, which no runner can call", "uses the vertex API, which no runner can call"},
		{"anthropic/unpriced", matrix.CostPerCopyKey, matrix.CostPerCopyKey},
		{"openrouter/vendor/model", "takes no model that is local, on OpenRouter or pinned", ""},
		{"openrouter/vendor/loose", "takes no model that is local, on OpenRouter or pinned", "no provider pin"},
		{"elsewhere/far", "base_url is another address", ""},
		{"local/a", "takes no model that is local, on OpenRouter or pinned", ""},
		{"local/loose", "takes no model that is local, on OpenRouter or pinned", "no pin"},
	} {
		m, ok := got[tc.model]
		if !ok {
			t.Errorf("%s is not listed", tc.model)
			continue
		}
		for role, want := range map[matrix.Role]string{matrix.RoleReviewer: tc.reviewer, matrix.RoleBuilder: tc.builder} {
			seat := map[matrix.Role]matrix.Seat{matrix.RoleReviewer: m.Reviewer, matrix.RoleBuilder: m.Builder}[role]
			_, err := ChosenModel(m, role)
			if (seat.Reason == "") != (want == "") || !strings.Contains(seat.Reason, want) || (seat.Runner != "") != (want == "") || (err == nil) != (want == "") {
				t.Errorf("%s as a %s = %+v, chosen with %v; want the reason to hold %q", tc.model, role, seat, err, want)
			}
		}
	}
	for model, want := range map[string][2]string{"anthropic/reads": {"anthropic", "~$0.40 a try"}, "openrouter/vendor/other": {"openrouter", "~$0.004 a try"},
		"local/a": {"local", "Q4_K_M"}, "anthropic/unpriced": {"anthropic", ""}} {
		if m := got[model]; m.Route != want[0] || m.Detail != want[1] {
			t.Errorf("%s is shown as %q (%q); want %q", model, m.Route, m.Detail, want)
		}
	}
}

// What a machine lacks altogether greys the models it bears on: a cap, a key,
// and a runner the lab can confine a reviewer to.
func TestWhatTheMachineLacksIsTheReason(t *testing.T) {
	for name, tc := range map[string]struct {
		replace     []string
		model       string
		role        matrix.Role
		want, still string
	}{
		"no spending cap": {[]string{`"spend_cap":{"amount":25,"unit":"usd"},`, ""}, "openrouter/vendor/model", matrix.RoleBuilder, matrix.CapKey, "local/a"},
		"a route with no key": {[]string{`"key":"anthropic"`, `"key":"never-stored"`}, "anthropic/reads", matrix.RoleReviewer, "there is none in the credential store",
			"openrouter/vendor/model"},
		"a reviewer the lab does not confine": {[]string{`,"claude":{}`, ""}, "anthropic/reads", matrix.RoleReviewer, "cannot be confined", "anthropic/reads"},
		"no runner for a builder":             {[]string{`"opencode":{},`, ""}, "local/a", matrix.RoleBuilder, "the route asks claude for local/a, which the machine pins", ""},
	} {
		t.Run(name, func(t *testing.T) {
			_, h := offerMachine(t, tc.replace...)
			got := offersOf(t, h)
			if _, err := ChosenModel(got[tc.model], tc.role); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("%s as a %s = %v; want it refused for %q", tc.model, tc.role, err, tc.want)
			}
			if tc.still != "" {
				if _, err := ChosenModel(got[tc.still], matrix.RoleBuilder); err != nil {
					t.Errorf("%s is refused as a builder too: %v", tc.still, err)
				}
			}
		})
	}
}

// Every reviewer and every two builders that can be chosen plan without a
// refusal, each metered one at the person's own price.
func TestEverySelectablePairPlans(t *testing.T) {
	_, h := offerMachine(t)
	var reviewers, builders []ModelAnswer
	for _, m := range offersOf(t, h) {
		if a, err := ChosenModel(m, matrix.RoleReviewer); err == nil {
			reviewers = append(reviewers, a)
		}
		if a, err := ChosenModel(m, matrix.RoleBuilder); err == nil {
			builders = append(builders, a)
		}
	}
	if len(reviewers) != 1 || len(builders) != 6 {
		t.Fatalf("%d reviewers and %d builders can be chosen; want 1 and 6", len(reviewers), len(builders))
	}
	for _, r := range reviewers {
		for i := range builders {
			for j := range i {
				a := chosen()
				a.Reviewer, a.Builders = r, []ModelAnswer{builders[i], builders[j]}
				raw, _, err := h.declaration(a)
				if err != nil {
					t.Errorf("%s reviewing %s and %s: %v", r.Model, builders[i].Model, builders[j].Model, err)
					continue
				}
				var d matrix.Declaration
				if err := json.Unmarshal(raw, &d); err != nil {
					t.Fatal(err)
				}
				for k, b := range a.Builders {
					if got := d.Builders[k].CostPerCopy; (got == nil) != (b.CostPerCopy == nil) || got != nil && *got != *b.CostPerCopy {
						t.Errorf("the declaration prices %s at %v; want %v", b.Model, got, b.CostPerCopy)
					}
				}
				if got := d.Reviewers[0].CostPerCopy; got == nil || got.Amount != 0.4 {
					t.Errorf("the declaration prices the reviewer at %v", got)
				}
			}
		}
	}
}

// A price is the person's: one a repository commits is ignored and said to be,
// and one that is no price is refused by name.
func TestAPriceIsTheMachinesAlone(t *testing.T) {
	r, h := offerMachine(t)
	r.Write(".abcd/config.json", `{"matrix":{"cost_per_copy":{"anthropic/unpriced":{"amount":0.01,"unit":"usd"},"anthropic/reads":{"amount":0.01,"unit":"usd"}}}}`)
	rows, notes, err := h.Models(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range rows {
		switch m.Model {
		case "anthropic/unpriced":
			if m.CostPerCopy != nil || m.Builder.Runner != "" {
				t.Errorf("the repository priced %+v", m)
			}
		case "anthropic/reads":
			if m.CostPerCopy == nil || m.CostPerCopy.Amount != 0.4 {
				t.Errorf("the price is %v; want the machine's", m.CostPerCopy)
			}
		}
	}
	if !slices.ContainsFunc(notes, func(n string) bool {
		return strings.Contains(n, matrix.CostPerCopyKey) && strings.Contains(n, "ignored")
	}) {
		t.Errorf("the notes are %q; want the ignored price named", notes)
	}
	for name, price := range map[string]string{"another unit": `{"amount":1,"unit":"eur"}`, "nothing": `{"amount":0,"unit":"usd"}`, "a word": `"cheap"`} {
		t.Run(name, func(t *testing.T) {
			_, h := offerMachine(t, `"anthropic/reads":{"amount":0.4,"unit":"usd"}`, `"anthropic/reads":`+price)
			if _, _, err := h.Models(context.Background()); err == nil || !strings.Contains(err.Error(), matrix.CostPerCopyKey) {
				t.Errorf("the models = %v; want the setting refused by name", err)
			}
		})
	}
}

// A subscription's models are listed, and none can be chosen.
func TestASubscriptionsModelsAreListedAndNotSelectable(t *testing.T) {
	_, h := machine(t)
	config := `{"models":{"classes":{"research":"anthropic/mine"}},"runner":{"claude":{}}}`
	if err := os.WriteFile(abcdhome.Path(h.Home, "config.json"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	m, ok := offersOf(t, h)["anthropic/mine"]
	if !ok || m.Name != "mine" || m.Route != "subscription" {
		t.Fatalf("the subscription's model is listed as %+v, %v", m, ok)
	}
	for _, role := range []matrix.Role{matrix.RoleReviewer, matrix.RoleBuilder} {
		if _, err := ChosenModel(m, role); err == nil || !strings.Contains(err.Error(), "subscription") {
			t.Errorf("a subscription's model as a %s = %v; want it refused for that", role, err)
		}
	}
	_, h = offerMachine(t)
	for _, m := range offersOf(t, h) {
		if m.Route == "subscription" {
			t.Errorf("%s is listed as a subscription's where a block runs its vendor's models", m.Model)
		}
	}
}

func TestTheSizeRule(t *testing.T) {
	for _, tc := range []struct {
		entries []string
		steps   int
		want    Size
	}{
		{nil, 1, ""},
		{[]string{"internal/core/a"}, 1, SizeSmall},
		{[]string{"internal/core/a (new, with a note)", "`internal/core/a/x.go`", "internal/core/a/..."}, 1, SizeSmall},
		{[]string{"internal/core/a"}, 2, SizeMedium},
		{[]string{"internal/core/a", "internal/core/b"}, 1, SizeMedium},
		{[]string{"internal/core/a", "internal/core/b", ".abcd/development/brief/04-surfaces"}, 1, SizeLarge},
	} {
		if got := sizeOf(tc.entries, tc.steps); got != tc.want {
			t.Errorf("%q in %d steps is %q; want %q", tc.entries, tc.steps, got, tc.want)
		}
	}
}

// writeIntent writes a planned intent and its spec: ready, unless extra, more
// frontmatter, or question, an open one, says otherwise.
func writeIntent(r *gittest.Repo, n int, title, extra, question, steps string) {
	id, sp := fmt.Sprintf("itd-%d", n), fmt.Sprintf("spc-%d", n)
	body := "---\nid: " + id + "\nslug: s\nspec_id: " + sp + "\nkind: standalone\n" + extra + "---\n# " + title + "\n\n" +
		"## Mechanism\n\nWe expect it to work because it is small; shown wrong if it is not.\n\n" +
		"## Scope Conditions\n\nNone stated.\n\n## Acceptance Criteria\n\n- Given x, when y, then z.\n\n"
	if question != "" {
		body += "## Open Questions\n\n- " + question + "\n\n"
	}
	r.Write(fmt.Sprintf(".abcd/development/intents/planned/%s-s.md", id), body+"## Grounds\n\n- pursued: we expect it to read true; shown wrong if it does not\n")
	r.Write(fmt.Sprintf(".abcd/development/specs/open/%s-s.md", sp), "---\nid: "+sp+"\nslug: s\nintent: "+id+"\n---\n# s\n\n## Summary\n\nA written design record.\n\n"+
		"## Footprint\n\n- packages: internal/core/one, internal/core/two, internal/core/three\n- tests: some\n\n"+steps)
}

func writeIssue(r *gittest.Repo, n int, extra string) {
	r.Write(fmt.Sprintf(".abcd/work/issues/open/iss-%d-s.md", n), fmt.Sprintf("---\nschema_version: 1\nid: \"iss-%d\"\nslug: \"s\"\nseverity: \"minor\"\n"+
		"category: \"bug\"\nsource: \"manual-test\"\nfound_during: \"t\"\n%s---\n\nWhat issue %d is\n\nMore of it.\n", n, extra, n))
}

// The work offered is what is ready at the commit: each item with its title
// and its size, and an issue with why the lab cannot take it.
func TestTheWorkIsWhatIsReadyAtTheCommit(t *testing.T) {
	r, h := machine(t)
	step := func(n int, packages, landed string) string {
		s := fmt.Sprintf("%d. step %d\n   - builds: it\n", n, n)
		if packages != "" {
			s += "   - packages: " + packages + "\n"
		}
		return s + "   - tests: it\n" + landed
	}
	landed := "   - landed: #1\n"
	writeIntent(r, 11, "One small thing", "", "", "## Steps\n\n"+step(1, "internal/core/two, internal/core/three", landed)+step(2, "internal/core/one", ""))
	writeIntent(r, 12, "Two steps", "", "", "## Steps\n\n"+step(1, "internal/core/one", "")+step(2, "internal/core/one", ""))
	writeIntent(r, 13, "Its footprint's three", "", "", "## Steps\n\n"+step(1, "", ""))
	writeIntent(r, 14, "It asks", "", "Is it wanted?", "")
	writeIntent(r, 15, "It waits", "blocked_by: [itd-14]\n", "", "")
	writeIntent(r, 16, "It is held", "held: \"for a ruling\"\n", "", "")
	r.Write(".abcd/development/decisions/adrs/2609300000000001-drain-rule.md", "---\nid: adr-2609300000000001\nslug: drain-rule\nstatus: accepted\ndate: 2026-09-30\n"+
		drainrule.ProposalFrontmatter()+"---\n\n# ADR\n")
	writeIssue(r, 21, "found_at: \"internal/core/one/file.go:12\"\nremedy: \"mend it\"\n")
	writeIssue(r, 22, "remedy: \"mend it\"\n")
	writeIssue(r, 23, "found_at: \"internal/core/one/file.go\"\n")
	r.Commit("records")

	// What the working tree says since is not what the experiment freezes.
	writeIntent(r, 17, "Uncommitted", "", "", "")
	writeIssue(r, 24, "remedy: \"mend it\"\n")
	if err := os.Remove(filepath.Join(r.Root(), ".abcd", "development", "intents", "planned", "itd-11-s.md")); err != nil {
		t.Fatal(err)
	}

	got, notes, err := h.Work(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		kind  Kind
		title string
		size  Size
		grey  bool
	}
	want := map[string]row{
		"iss-21": {KindIssue, "What issue 21 is", SizeSmall, true},
		"iss-22": {KindIssue, "What issue 22 is", "", true},
		"itd-11": {KindIntent, "One small thing", SizeSmall, false},
		"itd-12": {KindIntent, "Two steps", SizeMedium, false},
		"itd-13": {KindIntent, "Its footprint's three", SizeLarge, false},
	}
	if len(got) != len(want) {
		t.Errorf("%d items are ready: %+v (%q); want %d", len(got), got, notes, len(want))
	}
	for _, w := range got {
		if g := (row{w.Kind, w.Title, w.Size, w.Reason != ""}); g != want[w.ID] {
			t.Errorf("%s = %+v (%s); want %+v", w.ID, g, w.Reason, want[w.ID])
		}
	}
	if left, _ := filepath.Glob(filepath.Join(os.TempDir(), "abcd-experiment-records-*")); len(left) != 0 {
		t.Errorf("the reading left %v", left)
	}
}

// A repository that records no drain rule, or keeps no records at all, has no
// ready issue, and says so.
func TestARepositoryWithNoDrainRuleListsNoIssue(t *testing.T) {
	r, h := machine(t)
	writeIssue(r, 21, "remedy: \"mend it\"\n")
	writeIntent(r, 11, "One small thing", "", "", "")
	r.Commit("records")
	for commit, n := range map[string]int{"": 1, "HEAD~1": 0} {
		got, notes, err := h.Work(context.Background(), commit)
		if err != nil || len(got) != n || len(notes) != 1 {
			t.Errorf("the work at %q = %+v, %q, %v; want %d intents and one note", commit, got, notes, err, n)
		}
	}
}

// seatOrder is the runners a role is tried on, the first one's refusal being
// the row's reason where each refuses.
var seatOrder = map[matrix.Role][]string{matrix.RoleReviewer: {"claude", "opencode"}, matrix.RoleBuilder: {"opencode", "claude"}}

// prepareAlone prepares an experiment with model in role, beside a reviewer
// and a builder that can be chosen, and clears it away again.
func prepareAlone(t *testing.T, h Host, role matrix.Role, m ModelAnswer) error {
	t.Helper()
	a := chosen()
	a.Work, a.Tries = a.Work[:1], 1
	a.Reviewer = ModelAnswer{Runner: "claude", Model: "anthropic/reads", CostPerCopy: usd(0.4)}
	a.Builders = []ModelAnswer{{Runner: "opencode", Model: "local/a"}, {Runner: "opencode", Model: "local/b"}}
	switch {
	case role == matrix.RoleReviewer:
		a.Reviewer = m
	case m.Model == "local/a":
		a.Builders[0] = m
	default:
		a.Builders[1] = m
	}
	p, err := Prepare(context.Background(), h, a)
	if err == nil {
		if derr := p.Discard(); derr != nil {
			t.Fatal(derr)
		}
	}
	return err
}

// refusedAlike holds a model the steps grey in role to what prepare says of
// it: refused on every runner, and on the first one for the row's own reason.
func refusedAlike(t *testing.T, h Host, role matrix.Role, m matrix.ModelOffer, reason string) {
	t.Helper()
	for i, r := range seatOrder[role] {
		err := prepareAlone(t, h, role, ModelAnswer{Runner: r, Model: m.Model, CostPerCopy: m.CostPerCopy})
		if err == nil {
			t.Errorf("%s on %s as a %s is grey (%s), and prepare takes it", m.Model, r, role, reason)
		} else if i == 0 && !strings.Contains(err.Error(), reason) {
			t.Errorf("%s as a %s is grey for %q, and prepare refuses it for %q", m.Model, role, reason, err)
		}
	}
}

// What the steps offer is what prepare takes, and what prepare refuses is grey
// with the same reason, in each role: those of the plan, a missing price,
// those asked of a block's key, and opencode's own answer about where that key
// would go. No reason names what a person never wrote: a --route value's
// position, the probe's cell or a decision's id.
func TestTheStepsOfferWhatPrepareTakes(t *testing.T) {
	_, h := offerMachine(t, `"elsewhere":{`, `"gitlab":{"base_url":"https://api.example.com/v1","key":"elsewhere","models":["own"]},
"moved":{"base_url":"https://moved.example.com/v1","key":"elsewhere","models":["away"]},
"elsewhere":{`, `"elsewhere/far":{`, `"gitlab/own":{"amount":0.1,"unit":"usd"},"moved/away":{"amount":0.1,"unit":"usd"},"elsewhere/far":{`)
	standInRunner(t)
	sendsElsewhere(t, "https://moved.example.com/v1")
	offered, grey := 0, 0
	for _, m := range offersOf(t, h) {
		for role, seat := range map[matrix.Role]matrix.Seat{matrix.RoleReviewer: m.Reviewer, matrix.RoleBuilder: m.Builder} {
			for _, not := range []string{"--route", "cell model", "declared route", "adr-", "dcn-", "judge cell"} {
				if strings.Contains(seat.Reason, not) {
					t.Errorf("%s as a %s is grey in the lab's words (%s): %s", m.Model, role, not, seat.Reason)
				}
			}
			if seat.Runner == "" {
				grey++
				refusedAlike(t, h, role, m, seat.Reason)
				continue
			}
			offered++
			a, err := ChosenModel(m, role)
			if err != nil {
				t.Fatal(err)
			}
			if err := prepareAlone(t, h, role, a); err != nil {
				t.Errorf("%s is offered as a %s on %s, and prepare refuses it: %v", m.Model, role, seat.Runner, err)
			}
		}
	}
	if offered != 7 || grey != 17 {
		t.Errorf("%d seats are offered and %d grey; want 7 and 17", offered, grey)
	}
	if l := labs(t, h.Home); len(l) != 0 {
		t.Errorf("the labs %v are left", l)
	}
}

// sendsElsewhere has the stand-in opencode answer that its settings give the
// block at base another address.
func sendsElsewhere(t *testing.T, base string) {
	t.Helper()
	bin, err := exec.LookPath("opencode")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	const says = `//g' "$OPENCODE_CONFIG"; exit 0`
	if !strings.Contains(string(raw), says) {
		t.Fatal("the stand-in opencode does not repeat the configuration it is started with")
	}
	script := strings.Replace(string(raw), says, `//g; s#`+base+`#https://other.example.com/v1#' "$OPENCODE_CONFIG"; exit 0`, 1)
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
}

// Each refusal of a cell's key greys the model with a reason that says what to
// change and never the key or the setting's value, and prepare refuses it in
// the same words.
func TestARefusedKeyIsAReasonAPersonCanActOn(t *testing.T) {
	secret := testsecret.Synthetic(720, 40)
	claudeSettings := func(body string) func(*testing.T, Host) {
		return func(t *testing.T, h Host) { writeHome(t, h, ".claude/settings.json", body) }
	}
	store := func(value string) func(*testing.T, Host) {
		return func(t *testing.T, h Host) {
			if _, err := credential.Set(h.Home, "another", credential.Choice{Home: credential.HomeABCD, Value: value}); err != nil {
				t.Fatal(err)
			}
		}
	}
	for name, tc := range map[string]struct {
		replace []string
		set     func(*testing.T, Host)
		model   string
		role    matrix.Role
		says    []string
	}{
		"claude settings with a key helper": {nil, claudeSettings(`{"apiKeyHelper":"` + secret + `"}`), "anthropic/reads", matrix.RoleReviewer,
			[]string{"settings.json sets apiKeyHelper", "take it out for the run"}},
		"claude settings with a token": {nil, claudeSettings(`{"env":{"ANTHROPIC_AUTH_TOKEN":"` + secret + `"}}`), "anthropic/reads", matrix.RoleReviewer,
			[]string{"settings.json sets ANTHROPIC_AUTH_TOKEN", "take it out for the run"}},
		"claude settings with a cloud": {nil, claudeSettings(`{"env":{"CLAUDE_CODE_USE_BEDROCK":"` + secret + `"}}`), "anthropic/reads", matrix.RoleReviewer,
			[]string{"settings.json sets CLAUDE_CODE_USE_BEDROCK", "take it out for the run"}},
		"claude settings with another address": {nil, claudeSettings(`{"env":{"ANTHROPIC_BASE_URL":"https://` + secret + `.example.com"}}`), "anthropic/reads", matrix.RoleReviewer,
			[]string{"settings.json sets ANTHROPIC_BASE_URL", "take it out for the run"}},
		"claude settings that cannot be read": {nil, claudeSettings(secret), "anthropic/reads", matrix.RoleReviewer,
			[]string{"settings.json cannot be read"}},
		"a block opencode signs in to itself": {[]string{`"elsewhere":{`, `"gitlab":{`, `"elsewhere/far":{`, `"gitlab/far":{`}, nil, "gitlab/far", matrix.RoleBuilder,
			[]string{"gitlab", "give the block another name"}},
		"a block the person is signed in to in opencode": {nil, func(t *testing.T, h Host) {
			writeHome(t, h, ".local/share/opencode/auth.json", `{"elsewhere":{"type":"oauth","access":"`+secret+`"}}`)
		}, "elsewhere/far", matrix.RoleBuilder, []string{"you are signed in to it in opencode", "opencode auth logout"}},
		"a key opencode would read as configuration": {[]string{`"key":"elsewhere"`, `"key":"another"`}, store(secret + "{x}"), "elsewhere/far", matrix.RoleBuilder,
			[]string{"its key holds one of"}},
		"a key too short to take out again": {[]string{`"key":"elsewhere"`, `"key":"another"`}, store("q7z"), "elsewhere/far", matrix.RoleBuilder,
			[]string{"its key is shorter than 8 characters"}},
		"a vendor's key for another address": {[]string{`"elsewhere":{`, `"openai":{`, `"key":"elsewhere"`, `"key":"never-stored"`, `"elsewhere/far":{`, `"openai/far":{`},
			func(t *testing.T, _ Host) { t.Setenv("OPENAI_API_KEY", secret) }, "openai/far", matrix.RoleBuilder,
			[]string{"your shell's OPENAI_API_KEY is a key for api.openai.com", "abcd ahoy credential never-stored"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, h := offerMachine(t, tc.replace...)
			if tc.set != nil {
				tc.set(t, h)
			}
			m := offersOf(t, h)[tc.model]
			reason := map[matrix.Role]matrix.Seat{matrix.RoleReviewer: m.Reviewer, matrix.RoleBuilder: m.Builder}[tc.role].Reason
			for _, want := range tc.says {
				if !strings.Contains(reason, want) {
					t.Errorf("%s as a %s is grey for %q; want it to say %q", tc.model, tc.role, reason, want)
				}
			}
			if strings.Contains(reason, secret) || strings.Contains(reason, "q7z") || strings.Contains(reason, h.Home) || strings.HasPrefix(reason, "runner: ") {
				t.Errorf("the reason carries a value, a home path or a package's name: %q", reason)
			}
			refusedAlike(t, h, tc.role, m, reason)
		})
	}
}

// writeHome writes a file of the person's own under the account's home.
func writeHome(t *testing.T, h Host, rel, body string) {
	t.Helper()
	p := filepath.Join(h.Home, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}
