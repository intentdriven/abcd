package oracle

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/layered"
)

// The spending figures are the person's own, in the spending block of the
// machine's configuration alone (iss-2612181504252516, itd-2612232132490271).
// Every figure here is made up.

const limitBlock = `{"oracle":{"api":{"gem":{"base_url":"https://openrouter.ai/api/v1","key":"gem","models":["m-1"]LIMIT}}}SPENDING}`

// limitConfig is the block gem with member added to it, the old place of its
// weekly figure, and no spending block.
func limitConfig(member string) string { return spendingConfig(member, "") }

// spendingConfig is limitConfig beside a spending block, "" for none.
func spendingConfig(member, spending string) string {
	if spending != "" {
		spending = `,"spending":` + spending
	}
	return strings.NewReplacer("LIMIT", member, "SPENDING", spending).Replace(limitBlock)
}

func amount(v float64) *float64 { return &v }

// both are the file's two blocks as they stand on disk.
type both struct {
	Oracle struct {
		API map[string]map[string]any `json:"api"`
	} `json:"oracle"`
	Spending map[string]map[string]any `json:"spending"`
}

func onDisk(t *testing.T, f *fx) (b both, raw string) {
	t.Helper()
	body, err := os.ReadFile(machineFile(f, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(body, &b); err != nil {
		t.Fatal(err)
	}
	return b, string(body)
}

func TestWeeklyLimitIsReadFromTheBlock(t *testing.T) {
	f := newFx(t)
	f.machineConfig(limitConfig(`,"weekly_limit_usd":2.5`))
	p, ok := f.loadAPI().Provider("gem")
	if !ok || p.WeeklyLimitUSD == nil || *p.WeeklyLimitUSD != 2.5 {
		t.Fatalf("provider = %+v", p)
	}
}

func TestWeeklyLimitAbsentReadsNil(t *testing.T) {
	f := newFx(t)
	f.machineConfig(limitConfig(``))
	if p, _ := f.loadAPI().Provider("gem"); p.WeeklyLimitUSD != nil {
		t.Fatalf("limit = %v, want nil", *p.WeeklyLimitUSD)
	}
}

func TestEachFigureIsReadFromTheSpendingBlock(t *testing.T) {
	f := newFx(t)
	f.machineConfig(spendingConfig(``, `{"gem":{"daily_limit_usd":1,"weekly_limit_usd":2,"monthly_limit_usd":3,"run_limit_usd":4},"other":{"daily_limit_usd":9}}`))
	p, _ := f.loadAPI().Provider("gem")
	for i, key := range limitKeys {
		usd, err := p.LimitUSD(key)
		if err != nil || usd == nil || *usd != float64(i+1) {
			t.Errorf("%s = %v, %v; want %d", key, usd, err, i+1)
		}
	}
}

// The lower of the two places holds the week, whichever it is.
func TestTheLowerOfTheTwoWeeklyFiguresApplies(t *testing.T) {
	for _, tc := range []struct{ old, new string }{{"20", "5"}, {"5", "20"}} {
		f := newFx(t)
		f.machineConfig(spendingConfig(`,"weekly_limit_usd":`+tc.old, `{"gem":{"weekly_limit_usd":`+tc.new+`}}`))
		p, _ := f.loadAPI().Provider("gem")
		if p.WeeklyLimitUSD == nil || *p.WeeklyLimitUSD != 5 {
			t.Errorf("%s in the provider block and %s in spending: %v, want 5", tc.old, tc.new, p.WeeklyLimitUSD)
		}
	}
}

// A figure that cannot be used stands as unusable, naming its setting, and the
// providers are read all the same. For the week, either place being unusable
// leaves none, whatever the other says.
func TestAFigureThatCannotBeUsedIsNamedAndFailsNothingElse(t *testing.T) {
	const oldPlace, newPlace = "oracle.api.gem.weekly_limit_usd", "spending.gem.weekly_limit_usd"
	for _, v := range []string{`0`, `-1`, `"2"`, `1000001`, `null`, `[]`} {
		for _, tc := range []struct{ name, config, key, setting string }{
			{"old place", spendingConfig(`,"weekly_limit_usd":`+v, ``), WeeklyLimitKey, oldPlace},
			{"old place, 5 in the new", spendingConfig(`,"weekly_limit_usd":`+v, `{"gem":{"weekly_limit_usd":5}}`), WeeklyLimitKey, oldPlace},
			{"new place, 5 in the old", spendingConfig(`,"weekly_limit_usd":5`, `{"gem":{"weekly_limit_usd":`+v+`}}`), WeeklyLimitKey, newPlace},
			{"day", spendingConfig(``, `{"gem":{"daily_limit_usd":`+v+`}}`), DailyLimitKey, "spending.gem.daily_limit_usd"},
			{"month", spendingConfig(``, `{"gem":{"monthly_limit_usd":`+v+`}}`), MonthlyLimitKey, "spending.gem.monthly_limit_usd"},
			{"run", spendingConfig(``, `{"gem":{"run_limit_usd":`+v+`}}`), RunLimitKey, "spending.gem.run_limit_usd"},
		} {
			f := newFx(t)
			f.machineConfig(tc.config)
			cfg, err := LoadAPI(f.roots)
			if err != nil {
				t.Errorf("%s, %s: the whole read failed: %v", tc.name, v, err)
				continue
			}
			p, ok := cfg.Provider("gem")
			if !ok || p.Models[0] != "m-1" {
				t.Errorf("%s, %s: the provider was not read: %+v", tc.name, v, p)
			}
			usd, err := p.LimitUSD(tc.key)
			var u *UnusableLimit
			if usd != nil || !errors.As(err, &u) || u.Setting != tc.setting || !strings.Contains(err.Error(), tc.setting) {
				t.Errorf("%s, %s: %v, %v; want it unusable, naming %s", tc.name, v, usd, err, tc.setting)
			}
			if p.WeeklyLimitUSD != nil {
				t.Errorf("%s, %s: the week still reads %v", tc.name, v, *p.WeeklyLimitUSD)
			}
			for _, other := range limitKeys {
				if _, err := p.LimitUSD(other); other != tc.key && err != nil {
					t.Errorf("%s, %s: %s is refused too: %v", tc.name, v, other, err)
				}
			}
		}
	}
}

// A member abcd does not know could be any figure misspelt, and an entry that is
// no object holds none: neither lets a call through on no limit, and neither
// touches another provider.
func TestAnEntryAbcdCannotReadLeavesNoFigureUsable(t *testing.T) {
	for _, tc := range []struct{ entry, names string }{
		{`{"weekly_limit":5}`, "spending.gem.weekly_limit"},
		{`{"Weekly_limit_usd":5,"daily_limit_usd":1}`, "spending.gem.Weekly_limit_usd"},
		{`5`, "spending.gem"},
		{`null`, "spending.gem"},
	} {
		f := newFx(t)
		f.machineConfig(`{"oracle":{"api":{"gem":{"base_url":"https://openrouter.ai/api/v1","key":"gem","models":["m-1"],"weekly_limit_usd":5},` +
			`"other":{"base_url":"https://openrouter.ai/api/v1","key":"other","models":["m-2"]}}},"spending":{"gem":` + tc.entry + `,"other":{"weekly_limit_usd":2}}}`)
		cfg := f.loadAPI()
		p, _ := cfg.Provider("gem")
		for _, key := range limitKeys {
			usd, err := p.LimitUSD(key)
			var u *UnusableLimit
			if usd != nil || !errors.As(err, &u) || u.Setting != tc.names || !strings.Contains(err.Error(), tc.names) {
				t.Errorf("%s: %s = %v, %v; want it unusable, naming %s", tc.entry, key, usd, err, tc.names)
				continue
			}
			// No command of abcd's puts it right, and it says what does.
			if !u.ByHand || !strings.Contains(err.Error(), "take "+tc.names+" out of "+layered.Config.MachineOrigin()+" by hand") {
				t.Errorf("%s: %s = %v, want it to say what to take out by hand", tc.entry, key, err)
			}
		}
		if o, _ := cfg.Provider("other"); o.WeeklyLimitUSD == nil || *o.WeeklyLimitUSD != 2 || o.UnusableLimits != nil {
			t.Errorf("%s: another provider was touched: %+v", tc.entry, o)
		}
	}
}

// An entry abcd cannot read is written to by nothing: every write is refused in the
// words the read says it in, and the file stays as it was.
func TestAWriteToAnEntryAbcdCannotReadIsRefusedInTheSameWords(t *testing.T) {
	for _, entry := range []string{`{"week":5}`, `{"week":5,"daily_limit_usd":1}`, `5`, `null`} {
		f := newFx(t)
		on := func(body string) (unchanged func() bool) {
			f.machineConfig(body)
			return func() bool {
				raw, err := os.ReadFile(machineFile(f, "config.json"))
				return err == nil && string(raw) == body
			}
		}
		unchanged := on(strayConfig(``, `{"gem":`+entry+`}`))
		p, _ := f.loadAPI().Provider("gem")
		_, read := p.LimitUSD(WeeklyLimitKey)
		if read == nil {
			t.Fatalf("%s was read", entry)
		}
		for name, figures := range map[string]LimitFigures{
			"the week":         {WeeklyLimitKey: amount(3)},
			"the day":          {DailyLimitKey: amount(3)},
			"the week cleared": {WeeklyLimitKey: nil},
		} {
			changed, err := SetLimits(f.roots, "gem", figures)
			if changed || err == nil || !strings.Contains(err.Error(), read.Error()) {
				t.Errorf("%s, %s: %v, %v; want a refusal saying %q", entry, name, changed, err, read)
			}
		}
		if !unchanged() {
			t.Errorf("%s: a refused write changed the file", entry)
		}
		// Nor is it given to another provider.
		unchanged = on(strayConfig(``, `{"old-gem":`+entry+`}`))
		if err := MoveLimits(f.roots, "old-gem", "gem"); err == nil || !strings.Contains(err.Error(), "spending.old-gem") || !strings.Contains(err.Error(), "by hand") {
			t.Errorf("%s: a move: %v, want a refusal naming spending.old-gem", entry, err)
		}
		if !unchanged() {
			t.Errorf("%s: a refused move changed the file", entry)
		}
		// Taking the whole entry out needs no reading of it.
		if err := ClearLimits(f.roots, "old-gem"); err != nil {
			t.Errorf("%s: a clear: %v", entry, err)
		}
	}
}

// Whichever figure is written, the provider it is for still stands in the file the
// write reads: one taken out since the first look takes no figure with it.
func TestNoFigureIsWrittenForAProviderThatIsGone(t *testing.T) {
	for _, key := range limitKeys {
		for name, usd := range map[string]*float64{"set": amount(3), "cleared": nil} {
			spending := map[string]json.RawMessage{"gem": json.RawMessage(`{"weekly_limit_usd":1,"daily_limit_usd":1,"monthly_limit_usd":1,"run_limit_usd":1}`)}
			changed, err := LimitFigures{key: usd}.write("the file", "gem", map[string]json.RawMessage{"api": json.RawMessage(`{"other":{}}`)}, spending)
			if changed || err == nil || !strings.Contains(err.Error(), "gem is not configured") {
				t.Errorf("%s %s: %v, %v; want a refusal that gem is not configured", key, name, changed, err)
			}
		}
	}
}

// Limits that stand under a new provider's name are not taken over by it: the
// setup is refused before any call, and again where it writes, until it carries the
// entry the person was shown, as it stands.
func TestASetupUnderANameThatHasLimitsNeedsThemAgreedTo(t *testing.T) {
	const stood = `{"weekly_limit_usd":20,"daily_limit_usd":1}`
	p := newProvFake(t, 200, chat("typesafe/jev-1.13-20260915", "ok"))
	f := newFx(t)
	f.machineConfig(`{"spending":{"openrouter":` + stood + `}}`)
	_, before := onDisk(t, f)
	req := connectReq(f, p.base())
	req.Limits = LimitFigures{WeeklyLimitKey: amount(3)}
	for name, kept := range map[string]json.RawMessage{"not agreed to": nil, "agreed to as it was before": json.RawMessage(`{"weekly_limit_usd":2}`)} {
		req.KeptLimits = kept
		_, err := Connect(context.Background(), req)
		for do, err := range map[string]error{"Connect": err, "CheckConnect": CheckConnect(req)} {
			if err == nil {
				t.Errorf("%s, %s: the setup went on", name, do)
				continue
			}
			for _, want := range []string{"spending.openrouter", layered.Config.MachineOrigin(), "openrouter --limits-to <provider>", "openrouter --clear-limits"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("%s, %s: the refusal %q does not say %q", name, do, err, want)
				}
			}
		}
		if _, err := writeProviderBlock(f.roots.Home, "openrouter", map[string]any{"base_url": "http://127.0.0.1:1"}, nil, kept); err == nil || !strings.Contains(err.Error(), "spending.openrouter") {
			t.Errorf("%s: the write itself: %v, want the same refusal", name, err)
		}
	}
	if _, after := onDisk(t, f); after != before || p.calls.Load() != 0 {
		t.Fatalf("%d call(s) made, and the file is:\n%s", p.calls.Load(), after)
	}

	kept, raw := f.loadAPI().KeptLimits(Provider{Name: "openrouter"})
	if raw == nil || kept.WeeklyLimitUSD == nil || *kept.WeeklyLimitUSD != 20 || kept.DailyLimitUSD == nil || *kept.DailyLimitUSD != 1 {
		t.Fatalf("KeptLimits = %+v, %s; want the two figures", kept, raw)
	}
	req.KeptLimits = raw
	if _, err := Connect(context.Background(), req); err != nil {
		t.Fatalf("agreed to: %v", err)
	}
	if got, _ := f.loadAPI().Provider("openrouter"); got.WeeklyLimitUSD == nil || *got.WeeklyLimitUSD != 3 || got.DailyLimitUSD == nil || *got.DailyLimitUSD != 1 {
		t.Errorf("provider = %+v, want the week given and the day that stood", got)
	}
	// A name with none has none to agree to.
	if _, raw := f.loadAPI().KeptLimits(Provider{Name: "desk"}); raw != nil {
		t.Errorf("KeptLimits of a name with none = %s", raw)
	}
}

// A figure answered as the default is no figure, so it refuses no setup that takes
// no key, and leaves nothing written for it.
func TestTheDefaultIsNoLimitOnAKeylessSetup(t *testing.T) {
	p := newProvFake(t, 200, chat("typesafe/jev-1.13-20260915", "ok"))
	f := newFx(t)
	req := connectReq(f, p.base())
	req.Home, req.Key = KeyHomeNone, ""
	req.Limits = LimitFigures{WeeklyLimitKey: nil}
	if _, err := Connect(context.Background(), req); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if b, raw := onDisk(t, f); b.Oracle.API["openrouter"] == nil || b.Spending != nil {
		t.Fatalf("want the block and no limits:\n%s", raw)
	}
}

// A block nobody would read is refused, rather than passing over the figures it
// meant to set.
func TestAMisspeltSpendingBlockRefusesTheRead(t *testing.T) {
	for _, member := range []string{`"Spending":{"gem":{"weekly_limit_usd":5}}`, `"spending.gem":{"weekly_limit_usd":5}`, `"spending":5`} {
		f := newFx(t)
		f.machineConfig(strings.TrimSuffix(limitConfig(``), "}") + "," + member + "}")
		if _, err := LoadAPI(f.roots); err == nil || !strings.Contains(err.Error(), "pending") {
			t.Errorf("%s: %v, want a refusal naming it", member, err)
		}
	}
}

func TestSpendingInARepositoryIsRefusedAndNotRead(t *testing.T) {
	f := newFx(t)
	f.machineConfig(limitConfig(``))
	f.repoConfig(`{"spending":{"gem":{"weekly_limit_usd":99}}}`)
	cfg, err := LoadAPI(f.roots)
	if err == nil || cfg != nil {
		t.Fatal("a repository's spending block was accepted")
	}
	for _, want := range []string{"spending is refused in a repository's configuration", layered.Config.MachineOrigin()} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not say %q: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "99") {
		t.Errorf("the refusal carries a figure it read: %v", err)
	}
}

func TestWeeklyLimitInARepositoryIsRefused(t *testing.T) {
	f := newFx(t)
	f.machineConfig(limitConfig(``))
	f.repoConfig(`{"oracle":{"api":{"gem":{"weekly_limit_usd":99}}}}`)
	if _, err := LoadAPI(f.roots); err == nil {
		t.Fatal("a repository's block was accepted")
	}
}

// Figures go to the spending block, and a provider block written beside them
// holds only what a reader that does not know spending admits, so that reader
// still loads the providers (iss-2612232204479969).
func TestAReaderThatDoesNotKnowSpendingStillLoadsTheProviders(t *testing.T) {
	f := newFx(t)
	f.machineConfig(limitConfig(``))
	before, _ := onDisk(t, f)
	all := LimitFigures{DailyLimitKey: amount(1), WeeklyLimitKey: amount(2), MonthlyLimitKey: amount(3), RunLimitKey: amount(4)}
	if changed, err := SetLimits(f.roots, "gem", all); err != nil || !changed {
		t.Fatalf("SetLimits: %v, %v", changed, err)
	}
	after, raw := onDisk(t, f)
	if !reflect.DeepEqual(after.Oracle, before.Oracle) {
		t.Fatalf("the provider block changed:\n%s", raw)
	}
	want := map[string]any{"daily_limit_usd": 1.0, "weekly_limit_usd": 2.0, "monthly_limit_usd": 3.0, "run_limit_usd": 4.0}
	if !reflect.DeepEqual(after.Spending["gem"], want) {
		t.Fatalf("spending.gem = %v, want %v", after.Spending["gem"], want)
	}
	// The read as a reader without spending makes it: every step but that one.
	s, err := layered.Load(layered.Config, f.roots)
	if err != nil {
		t.Fatal(err)
	}
	c := &APIConfig{providers: map[string]Provider{}, roles: map[string]Target{}, judgements: map[string]Target{}}
	if err := c.readProviders(s); err != nil {
		t.Fatalf("a reader that does not know spending refuses the file: %v", err)
	}
	if p, ok := c.Provider("gem"); !ok || p.Models[0] != "m-1" || p.WeeklyLimitUSD != nil {
		t.Fatalf("provider = %+v", p)
	}
}

func TestSetLimitsChangesOnlyTheFiguresItIsGiven(t *testing.T) {
	f := newFx(t)
	f.machineConfig(spendingConfig(``, `{"gem":{"daily_limit_usd":1},"other":{"weekly_limit_usd":7}}`))
	if _, err := SetLimits(f.roots, "gem", LimitFigures{WeeklyLimitKey: amount(3)}); err != nil {
		t.Fatal(err)
	}
	p, _ := f.loadAPI().Provider("gem")
	if p.WeeklyLimitUSD == nil || *p.WeeklyLimitUSD != 3 || p.DailyLimitUSD == nil || *p.DailyLimitUSD != 1 || p.Models[0] != "m-1" || p.Key != "gem" {
		t.Fatalf("provider = %+v", p)
	}
	if _, err := SetLimits(f.roots, "gem", LimitFigures{WeeklyLimitKey: nil, DailyLimitKey: nil}); err != nil {
		t.Fatal(err)
	}
	b, raw := onDisk(t, f)
	if _, stands := b.Spending["gem"]; stands || b.Spending["other"]["weekly_limit_usd"] != 7.0 {
		t.Fatalf("clearing gem's figures left its entry, or touched another's:\n%s", raw)
	}
	if _, err := SetLimits(f.roots, "gem", LimitFigures{RunLimitKey: amount(2)}); err != nil {
		t.Fatal(err)
	}
	if b, raw := onDisk(t, f); b.Spending["gem"]["run_limit_usd"] != 2.0 {
		t.Fatalf("the run's figure was not written:\n%s", raw)
	}
}

// One write takes the weekly figure out of the provider block and puts it in
// spending, whatever is written: a raise, a removal, and the figure in force
// given again.
func TestEveryWriteOfTheWeekTakesTheOldFigureOut(t *testing.T) {
	for _, tc := range []struct {
		name string
		to   *float64
	}{{"a raise", amount(30)}, {"a removal", nil}, {"the figure in force given again", amount(5)}, {"the new place's own figure given again", amount(20)}} {
		f := newFx(t)
		f.machineConfig(spendingConfig(`,"weekly_limit_usd":5`, `{"gem":{"weekly_limit_usd":20,"daily_limit_usd":1}}`))
		changed, err := SetLimits(f.roots, "gem", LimitFigures{WeeklyLimitKey: tc.to})
		if err != nil || !changed {
			t.Fatalf("%s: %v, %v; want a write", tc.name, changed, err)
		}
		b, raw := onDisk(t, f)
		if _, stands := b.Oracle.API["gem"]["weekly_limit_usd"]; stands {
			t.Errorf("%s: the old figure is still in the provider block:\n%s", tc.name, raw)
		}
		p, _ := f.loadAPI().Provider("gem")
		if (p.WeeklyLimitUSD == nil) != (tc.to == nil) || tc.to != nil && *p.WeeklyLimitUSD != *tc.to {
			t.Errorf("%s: the week in force is %v, want %v", tc.name, p.WeeklyLimitUSD, tc.to)
		}
		if b.Spending["gem"]["daily_limit_usd"] != 1.0 {
			t.Errorf("%s: another figure was touched:\n%s", tc.name, raw)
		}
	}
}

// A figure given again with nothing in the old place changes neither, so the file
// is not written.
func TestAFigureThatChangesNothingIsNotWritten(t *testing.T) {
	f := newFx(t)
	f.machineConfig(spendingConfig(``, `{"gem":{"weekly_limit_usd":5.0}}`))
	_, before := onDisk(t, f)
	for _, figures := range []LimitFigures{{WeeklyLimitKey: amount(5)}, {DailyLimitKey: nil}} {
		if changed, err := SetLimits(f.roots, "gem", figures); err != nil || changed {
			t.Errorf("%v: %v, %v; want no change", figures, changed, err)
		}
	}
	if _, after := onDisk(t, f); after != before {
		t.Errorf("the file was rewritten:\n%s", after)
	}
}

func TestSetLimitsRefusesAnUnknownBlockAndABadAmount(t *testing.T) {
	f := newFx(t)
	f.machineConfig(limitConfig(``))
	_, before := onDisk(t, f)
	for _, key := range limitKeys {
		if _, err := SetLimits(f.roots, "nope", LimitFigures{key: amount(1)}); err == nil || !strings.Contains(err.Error(), "not configured") {
			t.Fatalf("%s of an unknown block: %v", key, err)
		}
		if _, err := SetLimits(f.roots, "gem", LimitFigures{key: amount(-2)}); err == nil || !strings.Contains(err.Error(), key) {
			t.Fatalf("a negative %s: %v", key, err)
		}
	}
	if _, after := onDisk(t, f); after != before {
		t.Fatalf("a refused figure was written:\n%s", after)
	}
}

func TestConnectWritesTheLimitsInSpendingAndNotInTheBlock(t *testing.T) {
	p := newProvFake(t, 200, chat("typesafe/jev-1.13-20260915", "ok"))
	f := newFx(t)
	req := connectReq(f, p.base())
	req.Limits = LimitFigures{WeeklyLimitKey: amount(4.25), DailyLimitKey: amount(1)}
	if _, err := Connect(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	b, raw := onDisk(t, f)
	if !reflect.DeepEqual(b.Spending["openrouter"], map[string]any{"weekly_limit_usd": 4.25, "daily_limit_usd": 1.0}) {
		t.Fatalf("spending.openrouter = %v:\n%s", b.Spending["openrouter"], raw)
	}
	for member := range b.Oracle.API["openrouter"] {
		if strings.Contains(member, "limit") {
			t.Errorf("the provider block holds %s:\n%s", member, raw)
		}
	}
	got, _ := f.loadAPI().Provider("openrouter")
	if got.WeeklyLimitUSD == nil || *got.WeeklyLimitUSD != 4.25 {
		t.Fatalf("provider = %+v", got)
	}
}

func TestConnectRefusesALimitOnAKeylessBlock(t *testing.T) {
	p := newProvFake(t, 200, chat("typesafe/jev-1.13-20260915", "ok"))
	f := newFx(t)
	req := connectReq(f, p.base())
	req.Home, req.Key = KeyHomeNone, ""
	req.Limits = LimitFigures{WeeklyLimitKey: amount(4)}
	if _, err := Connect(context.Background(), req); err == nil || !strings.Contains(err.Error(), "takes no key") {
		t.Fatalf("err = %v, want a refusal that the keyless block takes no limit", err)
	}
	if n := p.calls.Load(); n != 0 {
		t.Fatalf("the verification was made %d time(s) before the refusal", n)
	}
	if _, err := os.Stat(machineFile(f, "config.json")); err == nil {
		t.Fatal("something was written")
	}
}

// strayConfig is gem and a keyless desk, with limits kept under a name no
// provider has.
func strayConfig(gemMember, spending string) string {
	return `{"oracle":{"api":{"gem":{"base_url":"https://openrouter.ai/api/v1","key":"gem","models":["m-1"]` + gemMember + `},` +
		`"desk":{"base_url":"http://127.0.0.1:1/v1","models":["m-2"]}}},"spending":` + spending + `}`
}

func TestLimitsUnderANameNoProviderHasAreMovedOrCleared(t *testing.T) {
	const stray = `{"old-gem":{"weekly_limit_usd":5,"daily_limit_usd":1}}`
	f := newFx(t)
	f.machineConfig(strayConfig(``, stray))
	if err := MoveLimits(f.roots, "old-gem", "gem"); err != nil {
		t.Fatal(err)
	}
	b, raw := onDisk(t, f)
	if want := map[string]map[string]any{"gem": {"weekly_limit_usd": 5.0, "daily_limit_usd": 1.0}}; !reflect.DeepEqual(b.Spending, want) {
		t.Fatalf("spending = %v, want %v:\n%s", b.Spending, want, raw)
	}

	f = newFx(t)
	f.machineConfig(strayConfig(``, stray))
	if err := ClearLimits(f.roots, "old-gem"); err != nil {
		t.Fatal(err)
	}
	if b, raw := onDisk(t, f); b.Spending != nil || len(b.Oracle.API) != 2 {
		t.Fatalf("the entry stands, or a provider went:\n%s", raw)
	}
}

// No figure the person set is replaced or lost: a provider that has any keeps
// them, in either place, and a configured provider's are not taken out whole.
func TestAMoveOrAClearThatWouldLoseAFigureIsRefused(t *testing.T) {
	const both = `{"old-gem":{"weekly_limit_usd":5},"gem":{"daily_limit_usd":1}}`
	const stray = `{"old-gem":{"weekly_limit_usd":5}}`
	for _, tc := range []struct {
		name, config string
		do           func(f *fx) error
		says         []string
	}{
		{"onto a provider with an entry", strayConfig(``, both), func(f *fx) error { return MoveLimits(f.roots, "old-gem", "gem") }, []string{"old-gem", "gem has limits of its own"}},
		{"onto a provider with a figure in its block", strayConfig(`,"weekly_limit_usd":9`, stray), func(f *fx) error { return MoveLimits(f.roots, "old-gem", "gem") }, []string{"old-gem", "gem has limits of its own"}},
		{"onto no provider", strayConfig(``, stray), func(f *fx) error { return MoveLimits(f.roots, "old-gem", "nope") }, []string{"nope is not configured"}},
		{"onto a keyless server", strayConfig(``, stray), func(f *fx) error { return MoveLimits(f.roots, "old-gem", "desk") }, []string{"desk names no key"}},
		{"from a configured provider", strayConfig(``, both), func(f *fx) error { return MoveLimits(f.roots, "gem", "desk") }, []string{"gem is a configured provider"}},
		{"from a name with no entry", strayConfig(``, stray), func(f *fx) error { return MoveLimits(f.roots, "older-gem", "gem") }, []string{"no limits under older-gem"}},
		{"clearing a configured provider", strayConfig(``, both), func(f *fx) error { return ClearLimits(f.roots, "gem") }, []string{"gem is a configured provider"}},
		{"clearing a name with no entry", strayConfig(``, stray), func(f *fx) error { return ClearLimits(f.roots, "older-gem") }, []string{"no limits under older-gem"}},
	} {
		f := newFx(t)
		f.machineConfig(tc.config)
		_, before := onDisk(t, f)
		err := tc.do(f)
		if err == nil || slices.ContainsFunc(tc.says, func(s string) bool { return !strings.Contains(err.Error(), s) }) {
			t.Errorf("%s: %v, want a refusal saying %q", tc.name, err, tc.says)
		}
		if _, after := onDisk(t, f); after != before {
			t.Errorf("%s: the file changed:\n%s", tc.name, after)
		}
	}
}
