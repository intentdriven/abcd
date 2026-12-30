package loop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
	"github.com/intentdriven/abcd/internal/gittest"
)

// What refuses a run at its start over the person's connected review, and what
// is checked again before each request (itd-2612241131523235,
// spc-2612281014127771 step 4).

// startSetup is one machine configuration a run is started or stepped under.
// Its zero value is a setup the rules take: a listed Vertex block with a key and
// a weekly figure, taking the one code reviewer's place.
type startSetup struct {
	// reviewers is review.reviewers, `["top"]` when "", and the package's pair
	// when "pair".
	reviewers   string
	role, place string
	model       string
	// kind is "vertex" when "", or "openai".
	kind, base string
	noKey      bool
	// spending is the block's entry, connectedSpending when "", none when "none".
	spending string
	unlisted bool
	// review is oracle.review, "" for unset.
	review string
	// top are further top-level members, each ending in a comma.
	top string
	// named is the provider the setting names, the block's own when "".
	named string
	// listed is the one model the block lists, the setting's when "".
	listed string
	// denied is a pattern on oracle.denylist, none when "".
	denied string
	// noStore leaves the key out of the credential home.
	noStore bool
	// bundles is oracle.bundles, "" for unset.
	bundles string
}

func (s startSetup) config() string {
	or := func(v, d string) string {
		if v == "" {
			return d
		}
		return v
	}
	model := or(s.model, "gemini-2.5-flash")
	review := ""
	if s.reviewers != "pair" {
		review = `"review":{"reviewers":` + or(s.reviewers, `["top"]`) + `},`
	}
	place := ""
	if s.place != "" {
		place = `"place":"` + s.place + `",`
	}
	block := `"api":"vertex","base_url":"` + or(s.base, "http://127.0.0.1:1") + `/v1/projects/my-proj/locations/global",`
	if s.kind == oracle.KindOpenAI {
		block = `"base_url":"` + or(s.base, "http://127.0.0.1:1") + `/v1",`
	}
	if !s.noKey {
		block += connectedKeyMember
	}
	oracleMore := ""
	if !s.unlisted {
		oracleMore += `,"bundled_context_providers":["work-gemini"]`
	}
	if s.bundles != "" {
		oracleMore += `,"bundles":` + s.bundles
	}
	if s.denied != "" {
		oracleMore += `,"denylist":["` + s.denied + `"]`
	}
	if s.review != "" {
		oracleMore += `,"review":"` + s.review + `","rp":{"url":"http://127.0.0.1:1/mcp"}`
	}
	spending := ""
	if s.spending != "none" {
		spending = `,"spending":{"work-gemini":` + or(s.spending, connectedSpending) + `}`
	}
	return `{` + s.top + review + `"oracle":{"connected_review":{"role":"` + or(s.role, "code") + `",` + place +
		`"provider":"` + or(s.named, "work-gemini") + `","model":"` + model + `"},` +
		`"api":{"work-gemini":{` + block + `"models":["` + or(s.listed, model) + `"]}}` + oracleMore + `}` + spending + `}`
}

// startUnder starts itd-10 over repo with setup as the person's own
// configuration and a Vertex block's kind admitted.
func startUnder(t *testing.T, repo *gittest.Repo, setup startSetup, o Options) (StartResult, error) {
	t.Helper()
	madeUpPrices(t, 1)
	machineConfig(t, setup.config())
	if !setup.noStore {
		storeConnectedKey(t, testHome(t))
	}
	kind := setup.kind
	if kind == "" {
		kind = oracle.KindVertex
	}
	t.Cleanup(oracle.AdmitConnectedForTest(kind))
	o.noReserve = true
	if o.Runners == nil {
		cfg, err := runner.Load(o.roots(repo.Root()))
		if err != nil {
			t.Fatal(err)
		}
		o.Runners = cfg
	}
	return Start(repo.Root(), "itd-10", o)
}

const (
	implementerOnClaude = `"roles":{"implementer":{"runner":"claude"}},"runner":{"claude":{"model":"anthropic/claude-sonnet-5"}},`
	securityOnRunner    = `"roles":{"security-reviewer":{"runner":"claude"}},"runner":{"claude":{}},`
	securityOnCodex     = `"roles":{"security-reviewer":{"runner":"codex"}},` +
		`"runner":{"codex":{"profile":"reviewer","model":"openai/gpt-5.1-codex"}},`
)

func TestAStartTheConnectedReviewCannotKeepIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		setup startSetup
		// reason is what the refusal says is the cause, change what it says
		// removes it.
		reason, change string
	}{
		"two reviewers and no place named": {startSetup{reviewers: "pair"}, "names no place", "place"},
		"the second of one reviewer":       {startSetup{place: "second"}, "runs one", "place"},
		"a model that cannot be compared":  {startSetup{model: "house-model"}, "cannot be compared", "model"},
		"a model the implementer's runner runs": {startSetup{model: "claude-sonnet-5", top: implementerOnClaude},
			"writes the change", "model"},
		"a provider elsewhere that is not listed": {startSetup{unlisted: true}, "not listed", "oracle.bundled_context_providers"},
		"a Vertex block with no key":              {startSetup{noKey: true}, "names no key", "key"},
		"a provider elsewhere that takes no key": {startSetup{kind: oracle.KindOpenAI, base: "https://models.example.com", noKey: true},
			"takes no key", "key"},
		"a keyed provider of the chat-completions kind": {startSetup{kind: oracle.KindOpenAI}, "no spending limit", "oracle.connected_review"},
		"a key with no weekly limit":                    {startSetup{spending: "none"}, "no weekly spending limit", "weekly"},
		"a week's figure under the answer limit": {startSetup{spending: `{"weekly_limit_usd":0.000001}`},
			"weekly limit", "raise it"},
		"a day's figure under the answer limit": {startSetup{spending: `{"weekly_limit_usd":100,"daily_limit_usd":0.000001}`},
			"daily limit", "raise it"},
		"a month's figure under the answer limit": {startSetup{spending: `{"weekly_limit_usd":100,"monthly_limit_usd":0.000001}`},
			"monthly limit", "raise it"},
		"both roles with no reviewer that opens files": {startSetup{review: "rp"}, "open files", "oracle.review"},
		"a role on Codex, which is given no files":     {startSetup{review: "rp", top: securityOnCodex}, "open files", "claude or opencode"},
		"a provider that is not configured":            {startSetup{named: "work-gemni"}, "not configured", "oracle.connected_review"},
		"a model with no price": {startSetup{model: "gemini-3-pro", spending: `{"weekly_limit_usd":0.000001}`},
			"no current price", "gemini-2.5-pro"},
		"a model the block does not list": {startSetup{listed: "gemini-2.5-pro"}, "not on work-gemini's list", "models"},
		// A block that lists a denied model is refused as it is read, so this one
		// lists another.
		"a model on the denylist": {startSetup{denied: "gemini-2.5-flash", listed: "gemini-2.5-pro"},
			"denylist", "the file the reason names"},
		"a setting that cannot be read": {startSetup{role: "ruthless"}, "role names", "code or security"},
		"a list of parts that cannot be read": {startSetup{bundles: `{"cap_bytes":"many"}`},
			"oracle.bundles", "oracle.bundles"},
		"a key the credential home does not hold": {startSetup{noStore: true},
			"not set on this machine", "abcd ahoy credential work-gemini"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := briefRepo(t, agentsMarked)
			_, err := startUnder(t, repo, tc.setup, Options{})
			rf, ok := AsRefusal(err)
			if !ok {
				t.Fatalf("err = %v, want a refusal", err)
			}
			if rf.Stage != StageReview || !strings.Contains(rf.Reason, tc.reason) || !strings.Contains(rf.Remedy, tc.change) {
				t.Errorf("refusal at %s: %q / %q, want %q and %q", rf.Stage, rf.Reason, rf.Remedy, tc.reason, tc.change)
			}
			if runs, err := Runs(repo.Root()); err != nil || len(runs) != 0 {
				t.Errorf("a refused start left %d runs (%v)", len(runs), err)
			}
		})
	}
}

// A run that would send nothing, or that keeps every rule so far as can be
// known, starts as it does with no setting.
func TestAStartThatKeepsTheConnectedRulesGoesAhead(t *testing.T) {
	// unlisted breaks a rule, so a start under it shows the rules were not
	// asked for.
	unlisted := startSetup{unlisted: true}
	for name, tc := range map[string]struct {
		setup startSetup
		o     Options
		// prepare changes the repository or the admission before the start.
		prepare func(t *testing.T, repo *gittest.Repo)
		admit   func() func()
	}{
		"every rule met":                         {},
		"a writer not yet known":                 {setup: startSetup{top: `"roles":{"implementer":{"runner":"claude"}},"runner":{"claude":{}},`}},
		"another model writes":                   {setup: startSetup{top: implementerOnClaude}},
		"a role a runner runs still opens files": {setup: startSetup{review: "rp", top: securityOnRunner}},
		"two reviewers and one named":            {setup: startSetup{reviewers: "pair", place: "second"}},
		"the drive":                              {setup: unlisted, o: Options{driverIsSelf: true}},
		"a repository that keeps its reviews at home": {setup: unlisted, prepare: func(t *testing.T, repo *gittest.Repo) {
			writeUnder(t, repo.Root(), map[string]string{".abcd/config.json": `{"oracle":{"review":"host"}}`})
		}},
		"a repository that keeps that role's review at home": {setup: unlisted, prepare: func(t *testing.T, repo *gittest.Repo) {
			writeUnder(t, repo.Root(), map[string]string{".abcd/config.json": `{"roles":{"ruthless-reviewer":{"runner":"host"}}}`})
		}},
		"a provider of a kind not admitted": {setup: unlisted, admit: func() func() { return oracle.AdmitConnectedForTest("") }},
	} {
		t.Run(name, func(t *testing.T) {
			repo := briefRepo(t, agentsMarked)
			if tc.prepare != nil {
				tc.prepare(t, repo)
			}
			madeUpPrices(t, 1)
			machineConfig(t, tc.setup.config())
			storeConnectedKey(t, testHome(t))
			admit := func() func() { return oracle.AdmitConnectedForTest(oracle.KindVertex) }
			if tc.admit != nil {
				admit = tc.admit
			}
			t.Cleanup(admit())
			o := tc.o
			o.noReserve = true
			cfg, err := runner.Load(o.roots(repo.Root()))
			if err != nil {
				t.Fatal(err)
			}
			o.Runners = cfg
			if _, err := Start(repo.Root(), "itd-10", o); err != nil {
				t.Fatalf("the run did not start: %v", err)
			}
		})
	}
}

// A price too old to be trusted prices nothing, so the start says so.
func TestAStartUnderAPriceOutOfDateIsRefused(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	_, err := startUnder(t, repo, startSetup{}, Options{Now: func() time.Time { return time.Now().AddDate(0, 6, 0) }})
	rf, ok := AsRefusal(err)
	if !ok || rf.Stage != StageReview || !strings.Contains(rf.Reason, "no current price") || !strings.Contains(rf.Remedy, "update abcd") {
		t.Fatalf("err = %v, want a refusal over the price's age", err)
	}
}

// The person's list of projects names another first commit of this history and
// not this project's own, so every review would wait.
func TestAStartUnderAListThatNamesAnotherProjectIsRefused(t *testing.T) {
	for _, own := range []bool{false, true} {
		repo := briefRepo(t, agentsMarked)
		first := (&connectedRun{t: t, repo: repo}).project()
		other := unrelatedRoot(t, repo)
		repo.Git("merge", "-q", "-s", "ours", "--allow-unrelated-histories", "--no-edit", other)
		named := `"` + other + `":{}`
		if own {
			named += `,"` + first + `":{}`
		}
		_, err := startUnder(t, repo, startSetup{bundles: `{"projects":{` + named + `}}`}, Options{})
		if own {
			if err != nil {
				t.Fatalf("with the project's own entry the run did not start: %v", err)
			}
			continue
		}
		rf, ok := AsRefusal(err)
		if !ok || rf.Stage != StageReview || !strings.Contains(rf.Reason, "no entry of its own") || !strings.Contains(rf.Remedy, "oracle.bundles") {
			t.Fatalf("err = %v, want a refusal over the list", err)
		}
		if runs, err := Runs(repo.Root()); err != nil || len(runs) != 0 {
			t.Errorf("a refused start left %d runs (%v)", len(runs), err)
		}
	}
}

// A newer table of prices has priced on this computer, so an older one prices
// nothing here and the start says so.
func TestAStartUnderAPriceTableSupersededHereIsRefused(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	ledger := &spendlimit.Ledger{Roots: (Options{}).roots(repo.Root())}
	ledger.UseTable(madeUpPrices(t, 0))
	if _, err := ledger.Rate("gemini-2.5-flash"); err != nil {
		t.Fatal(err)
	}
	_, err := startUnder(t, repo, startSetup{}, Options{})
	rf, ok := AsRefusal(err)
	if !ok || rf.Stage != StageReview || !strings.Contains(rf.Reason, "has priced on this machine") || !strings.Contains(rf.Remedy, "update abcd") {
		t.Fatalf("err = %v, want a refusal over the newer table", err)
	}
}

// The record of the newest price table cannot be read: the record is what to
// put right, and no other abcd would read it.
func TestAStartUnderADamagedPriceRecordNamesTheRecord(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	machineConfig(t, startSetup{}.config())
	dir := abcdhome.Path(testHome(t), "spend")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rates.read"), []byte("soon"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := startUnder(t, repo, startSetup{}, Options{})
	rf, ok := AsRefusal(err)
	if !ok || !strings.Contains(rf.Reason, "rates.read") || !strings.Contains(rf.Remedy, "record") || strings.Contains(rf.Remedy, "update abcd") {
		t.Fatalf("err = %v, want a refusal that names the record", err)
	}
}

// The folder that holds the record cannot be opened, so the reason names no
// record: the remedy names the folder too.
func TestAStartUnderASpendFolderThatCannotBeOpenedNamesTheFolder(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	machineConfig(t, startSetup{}.config())
	dir := abcdhome.Path(testHome(t), "spend")
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := startUnder(t, repo, startSetup{}, Options{})
	rf, ok := AsRefusal(err)
	if !ok || !strings.Contains(rf.Remedy, abcdhome.Display("spend")) || strings.Contains(rf.Remedy, "update abcd") {
		t.Fatalf("err = %v, want a refusal that names the folder", err)
	}
}

// A key two homes name is not read, and the remedy is not to store it again.
func TestAStartUnderAKeyInTwoHomesSaysToRemoveOne(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	machineConfig(t, startSetup{}.config())
	storeConnectedKey(t, testHome(t))
	index := abcdhome.Path(testHome(t), credential.IndexFileName)
	if err := os.WriteFile(index, []byte(`{"work-gemini":{"home":"keychain"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := startUnder(t, repo, startSetup{noStore: true}, Options{})
	rf, ok := AsRefusal(err)
	if !ok || !strings.Contains(rf.Reason, "two homes") || !strings.Contains(rf.Remedy, "remove") || strings.Contains(rf.Remedy, "ahoy credential") {
		t.Fatalf("err = %v, want a refusal that says to remove one", err)
	}
}

// A weekly figure already used up clears by itself, so the run starts and says
// which day that is.
func TestAStartUnderAUsedUpWeeklyFigureWarns(t *testing.T) {
	// The smallest request of the made-up model costs $0.65536: an answer of
	// 65536 tokens at $10 a million.
	said := func(t *testing.T, spent float64, figures ...string) string {
		t.Helper()
		repo := briefRepo(t, agentsMarked)
		setup := startSetup{spending: `{"weekly_limit_usd":5}`}
		if len(figures) > 0 {
			setup.spending = figures[0]
		}
		machineConfig(t, setup.config())
		if spent > 0 {
			ledger := &spendlimit.Ledger{Roots: (Options{}).roots(repo.Root())}
			if err := ledger.Record("work-gemini", spent); err != nil {
				t.Fatal(err)
			}
		}
		res, err := startUnder(t, repo, setup, Options{})
		if err != nil {
			t.Fatalf("the run did not start: %v", err)
		}
		return strings.Join(res.Diagnostics, "\n")
	}
	t.Run("used up", func(t *testing.T) {
		got := said(t, 5)
		// The ledger names a spent figure by its period, not by the limit's name.
		for _, want := range []string{"connected review", "work-gemini", "this week", "Monday 00:00 UTC"} {
			if !strings.Contains(got, want) {
				t.Errorf("the start says %q, want %q in it", got, want)
			}
		}
	})
	t.Run("partly used, under one request left", func(t *testing.T) {
		got := said(t, 4.5)
		if strings.Contains(got, "smaller ceiling") {
			t.Errorf("the start advises what nobody can set for a connected review: %q", got)
		}
		for _, want := range []string{"connected review", "work-gemini", "weekly limit", "Monday 00:00 UTC"} {
			if !strings.Contains(got, want) {
				t.Errorf("the start says %q, want %q in it", got, want)
			}
		}
	})
	t.Run("a day's figure partly used", func(t *testing.T) {
		got := said(t, 0.5, `{"weekly_limit_usd":100,"daily_limit_usd":1}`)
		if !strings.Contains(got, "daily limit") || !strings.Contains(got, "the day turns") || strings.Contains(got, "weekly limit") {
			t.Errorf("the start says %q, want the day's figure alone", got)
		}
	})
	t.Run("two figures short", func(t *testing.T) {
		got := said(t, 4.5, `{"weekly_limit_usd":5,"daily_limit_usd":5}`)
		if !strings.Contains(got, "the day turns") || !strings.Contains(got, "Monday 00:00 UTC") {
			t.Errorf("the start says %q, want both days it clears", got)
		}
	})
	t.Run("room left", func(t *testing.T) {
		for _, spent := range []float64{0, 4} {
			if got := said(t, spent); strings.Contains(got, "connected review") {
				t.Errorf("the start warns with $%v spent of $5: %q", spent, got)
			}
		}
	})
}

// A planning run sends nothing, so none of the refusals applies to it.
func TestAPlanningRunStartsUnderASetupTheRulesRefuse(t *testing.T) {
	repo := draftRepo(t, draftIntent())
	if _, err := startUnder(t, repo, startSetup{unlisted: true}, Options{AutoPlan: true}); err != nil {
		t.Fatalf("the planning run did not start: %v", err)
	}
}

// What would stop a run from starting is checked again before each request: the
// review waits, and is sent once the cause is gone.
func TestACauseArisingMidRunLeavesTheReviewWaiting(t *testing.T) {
	for name, tc := range map[string]struct {
		setup startSetup
		model string
		why   string
	}{
		"a model that can no longer be compared":   {setup: startSetup{model: "house-model"}, model: "house-model", why: "cannot be compared"},
		"the provider taken off the list":          {setup: startSetup{unlisted: true}, why: "not listed"},
		"the key taken out of the block":           {setup: startSetup{noKey: true}, why: "names no key"},
		"a block now of the chat-completions kind": {setup: startSetup{kind: oracle.KindOpenAI}, why: "no spending limit"},
		"both roles now without files":             {setup: startSetup{review: "rp"}, why: "open files"},
		"the weekly limit taken away":              {setup: startSetup{spending: "none"}, why: "no weekly spending limit"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			good := startSetup{base: c.in.srv.URL}
			bad := tc.setup
			if bad.base == "" {
				bad.base = c.in.srv.URL
			}
			machineConfig(t, bad.config())
			if bad.kind != "" {
				t.Cleanup(oracle.AdmitConnectedForTest(bad.kind))
			}
			if tc.model != "" {
				c.o.Connected.Model = tc.model
			}
			res := c.step()
			p := c.place(RoleRuthless, 0).Connected
			if p == nil || p.Status != ConnectedWaiting || !strings.Contains(p.Why, tc.why) {
				t.Fatalf("the place: %+v, want waiting over %q (%s)", p, tc.why, res.Next)
			}
			if n := len(c.in.requests()); n != 0 {
				t.Fatalf("requests = %d, want none", n)
			}
			// The cause gone, the next step sends.
			machineConfig(t, good.config())
			t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
			c.o.Connected.Model = "gemini-2.5-flash"
			for range 3 {
				if c.step(); c.place(RoleRuthless, 0).Verdict != "" {
					break
				}
			}
			if got := c.place(RoleRuthless, 0); got.Verdict != "SHIP" || len(c.in.requests()) != 1 {
				t.Fatalf("after the cause went: %+v %+v, requests %d", got, got.Connected, len(c.in.requests()))
			}
		})
	}
}

// A role a runner runs opens files, so a route to RepoPrompt set mid-run that
// leaves that role with the runner stops nothing.
func TestARoleARunnerRunsOpensFilesMidRun(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	setup := startSetup{base: c.in.srv.URL, review: "rp", top: securityOnRunner}
	machineConfig(t, setup.config())
	cfg, err := runner.Load(c.route.Roots)
	if err != nil {
		t.Fatal(err)
	}
	c.route.Runners = cfg
	c.step()
	if got := c.place(RoleRuthless, 0); got.Verdict != "SHIP" {
		t.Fatalf("the review was not sent: %+v", got.Connected)
	}
}

// Where mid-run the setting no longer names one place the role runs, a review
// already handed to the model remains the model's, and reviews of that role not
// yet handed out wait: none goes to the host over it.
func TestASettingThatStopsNamingOnePlaceKeepsTheRolesReviewsWaiting(t *testing.T) {
	c := newConnectedRun(t, "", "code", "first")
	// The first place is handed to the model and waits.
	connectedMoneyConfig(t, "", c.in.srv.URL, connectedKeyMember, "")
	c.step()
	if p := c.place(RoleRuthless, 0).Connected; p == nil || p.Status != ConnectedWaiting {
		t.Fatalf("the first place: %+v", p)
	}
	c.o.Connected.Place = ""
	for range 4 {
		res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
		if err != nil {
			if _, ok := AsRefusal(err); !ok {
				t.Fatal(err)
			}
			res = StepResult{}
		}
		if res.Awaiting != nil && res.Awaiting.Role == RoleRuthless {
			t.Fatalf("a review of the role went to the host: %+v", res.Awaiting)
		}
		if _, err := connectedPass(t.Context(), c.repo.Root(), c.id, res, DefaultStages(), c.o, c.route); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 2 {
		p := c.place(RoleRuthless, i).Connected
		if p == nil || p.Status != ConnectedWaiting || !strings.Contains(p.Why, "names no place") {
			t.Fatalf("place %d: %+v, want waiting on the setting", i, p)
		}
	}
	if n := len(c.in.requests()); n != 0 {
		t.Fatalf("requests = %d, want none", n)
	}
	// Named again, the model takes that one and the other goes to the host.
	connectedHomeConfig(t, "", c.in.srv.URL)
	c.o.Connected.Place = "second"
	// Every place of the round is taken or out, so the pass alone moves.
	if _, err := connectedPass(t.Context(), c.repo.Root(), c.id, StepResult{}, DefaultStages(), c.o, c.route); err != nil {
		t.Fatal(err)
	}
	if got := c.place(RoleRuthless, 1); got.Verdict != "SHIP" {
		t.Fatalf("the named place: %+v", got.Connected)
	}
	if p := c.place(RoleRuthless, 0).Connected; p == nil || p.Status != ConnectedHost {
		t.Fatalf("the other place: %+v", p)
	}
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("requests = %d, want one", n)
	}
}

// The model takes one place of a role: a setting changed to name the other,
// once the model has reviewed one, gives that other to the host.
func TestTheModelTakesOnlyOnePlaceOfARole(t *testing.T) {
	c := newConnectedRun(t, "", "code", "first")
	c.step()
	if got := c.place(RoleRuthless, 0); got.Verdict != "SHIP" {
		t.Fatalf("the first place: %+v", got.Connected)
	}
	c.o.Connected.Place = "second"
	for range 3 {
		if res := c.step(); res.Awaiting != nil && res.Awaiting.Role == RoleRuthless {
			break
		}
	}
	p := c.place(RoleRuthless, 1).Connected
	if p != nil && p.Status != ConnectedHost {
		t.Fatalf("the second place is the model's too: %+v", p)
	}
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("requests = %d, want one", n)
	}
}

// TestADrainStopsAtAStartTheConnectedReviewRefuses: the lane a drain would open
// is refused by the connected review's rules, which are the machine's and not
// the issue's, so the move stops with the reason and remedy. The rules are
// asked before anything is reserved or any judgement asked; a setting added
// while a judgement is awaited releases the reservation that was taken for it.
// Either way no run is left.
func TestADrainStopsAtAStartTheConnectedReviewRefuses(t *testing.T) {
	refused := func(t *testing.T, res DrainResult, err error) {
		t.Helper()
		rf, ok := AsRefusal(err)
		if !ok || rf.Stage != StageReview || !strings.Contains(rf.Reason, "names no key") || !strings.Contains(rf.Remedy, "key") {
			t.Fatalf("the move does not stop on the refused start: %v; passed %+v, stopped %q", err, res.Passed, res.Stopped)
		}
	}
	nothingLeft := func(t *testing.T, repo *gittest.Repo) {
		t.Helper()
		if runs, err := Runs(repo.Root()); err != nil || len(runs) != 0 {
			t.Fatalf("a refused start left %d runs (%v)", len(runs), err)
		}
	}
	t.Run("set before the first move", func(t *testing.T) {
		repo, bare := reservingDrainRepo(t, "commands/drain.md")
		madeUpPrices(t, 1)
		machineConfig(t, startSetup{noKey: true}.config())
		t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
		res, err := Drain(repo.Root(), Options{}, DrainOptions{})
		refused(t, res, err)
		for _, id := range []string{secondIssue, eligibleIssue} {
			if got := refOf(t, bare, id); got != "" {
				t.Fatalf("the move reserved %s before it refused: %s", id, got)
			}
		}
		if _, err := os.Stat(filepath.Join(repo.Root(), filepath.FromSlash(DrainJudgementRequestRel))); err == nil || res.Judging != nil {
			t.Fatalf("a judgement was asked for a lane that cannot start: %+v (%v)", res.Judging, err)
		}
		nothingLeft(t, repo)
	})
	t.Run("set while a judgement is awaited", func(t *testing.T) {
		repo, bare := reservingDrainRepo(t, "commands/drain.md")
		first, taken := askFirstOnce(t, repo, bare, DrainOptions{})
		madeUpPrices(t, 1)
		machineConfig(t, startSetup{noKey: true}.config())
		t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
		path := writeAnswer(t, repo, first.Judging, judgementAnswer(first.Judging, JudgementNo, "", "the remedy changes neither"))
		res, err := Drain(repo.Root(), Options{}, DrainOptions{Judgement: path})
		refused(t, res, err)
		releasedOver(t, bare, secondIssue, taken)
		if got := refOf(t, bare, eligibleIssue); got != "" {
			t.Fatalf("the move reserved %s after the refusal: %s", eligibleIssue, got)
		}
		nothingLeft(t, repo)
	})
}
