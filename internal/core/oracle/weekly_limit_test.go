package oracle

import (
	"context"
	"os"
	"strings"
	"testing"
)

// The weekly spending limit is a member of a provider block in the machine's
// configuration alone (iss-2612181504252516). The figures here are made up.

const limitBlock = `{"oracle":{"api":{"gem":{"base_url":"https://openrouter.ai/api/v1","key":"gem","models":["m-1"]LIMIT}}}}`

func limitConfig(member string) string { return strings.Replace(limitBlock, "LIMIT", member, 1) }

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

func TestWeeklyLimitMustBeAPositiveAmount(t *testing.T) {
	for _, v := range []string{`0`, `-1`, `"2"`, `1000001`} {
		f := newFx(t)
		f.machineConfig(limitConfig(`,"weekly_limit_usd":` + v))
		_, err := LoadAPI(f.roots)
		if err == nil || !strings.Contains(err.Error(), "weekly_limit_usd") {
			t.Fatalf("value %s: err = %v, want a refusal naming weekly_limit_usd", v, err)
		}
	}
}

func TestSetWeeklyLimitChangesOnlyThatMember(t *testing.T) {
	f := newFx(t)
	f.machineConfig(limitConfig(``))
	usd := 3.0
	if err := SetWeeklyLimit(f.roots, "gem", &usd); err != nil {
		t.Fatal(err)
	}
	p, _ := f.loadAPI().Provider("gem")
	if p.WeeklyLimitUSD == nil || *p.WeeklyLimitUSD != 3 || p.Models[0] != "m-1" || p.Key != "gem" {
		t.Fatalf("provider = %+v", p)
	}
	if err := SetWeeklyLimit(f.roots, "gem", nil); err != nil {
		t.Fatal(err)
	}
	if p, _ := f.loadAPI().Provider("gem"); p.WeeklyLimitUSD != nil {
		t.Fatal("nil did not take the member back to the default")
	}
	raw, _ := os.ReadFile(machineFile(f, "config.json"))
	if strings.Contains(string(raw), "weekly_limit_usd") {
		t.Fatalf("the member is still in the file: %s", raw)
	}
}

func TestSetWeeklyLimitRefusesAnUnknownBlockAndABadAmount(t *testing.T) {
	f := newFx(t)
	f.machineConfig(limitConfig(``))
	usd := 1.0
	if err := SetWeeklyLimit(f.roots, "nope", &usd); err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("unknown block: %v", err)
	}
	bad := -2.0
	if err := SetWeeklyLimit(f.roots, "gem", &bad); err == nil {
		t.Fatal("a negative limit was written")
	}
}

func TestConnectWritesTheWeeklyLimitBesideTheBlock(t *testing.T) {
	p := newProvFake(t, 200, chat("typesafe/jev-1.13-20260915", "ok"))
	f := newFx(t)
	req := connectReq(f, p.base())
	usd := 4.25
	req.WeeklyLimitUSD = &usd
	if _, err := Connect(context.Background(), req); err != nil {
		t.Fatal(err)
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
	usd := 4.0
	req.WeeklyLimitUSD = &usd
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

func TestWeeklyLimitInARepositoryIsRefused(t *testing.T) {
	f := newFx(t)
	f.machineConfig(limitConfig(``))
	f.repoConfig(`{"oracle":{"api":{"gem":{"weekly_limit_usd":99}}}}`)
	if _, err := LoadAPI(f.roots); err == nil {
		t.Fatal("a repository's block was accepted")
	}
}
