package spendlimit

import (
	"errors"
	"strings"
	"testing"
)

// No kind of account has a weekly limit the person did not set: one that charges
// and has none is refused with a *NoLimit naming the command that sets it.

const perTokenBlock = `{"oracle":{"api":{"router":{"base_url":"https://openrouter.ai/api/v1","key":"router","models":["m-1"]LIMIT},"desk":{"base_url":"http://localhost:11434/v1","models":["m-1"]}}}}`

func perToken(limit string) string { return strings.Replace(perTokenBlock, "LIMIT", limit, 1) }

func TestAnAccountWithNoWeeklyLimitIsRefusedWhateverItsKind(t *testing.T) {
	for name, config := range map[string]string{"gem": spending(`{"daily_limit_usd":5}`), "router": perToken(``)} {
		l := fixture(t, config, wed)
		if got, set, err := l.Limit(name); err != nil || set || got != 0 {
			t.Errorf("%s: Limit = %d, %v, %v; want none", name, got, set, err)
		}
		refused := func(what string, err error) {
			t.Helper()
			var none *NoLimit
			if !errors.As(err, &none) || none.Block != name {
				t.Errorf("%s: %s = %v, want a *NoLimit for the block", name, what, err)
				return
			}
			for _, want := range []string{name, "spending." + name + ".weekly_limit_usd", "abcd ahoy connect " + name + " --weekly-limit"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("%s: the refusal %q does not say %q", name, err, want)
				}
			}
			if strings.Contains(err.Error(), "default") {
				t.Errorf("%s: the refusal speaks of a default: %q", name, err)
			}
		}
		refused("Check", l.Check(name))
		_, err := l.Reserve(name, 0.01)
		refused("Reserve", err)
		// Spend recorded changes nothing.
		if err := l.Record(name, 0.01); err != nil {
			t.Fatal(err)
		}
		refused("Check after a spend", l.Check(name))
	}
}

func TestAPerTokenBlockWithALimitIsHeldToIt(t *testing.T) {
	o := fixture(t, perToken(`,"weekly_limit_usd":0.5`), wed)
	if err := o.Check("router"); err != nil {
		t.Fatalf("below the limit: %v", err)
	}
	if err := o.Record("router", 0.5); err != nil {
		t.Fatal(err)
	}
	var reached *LimitReached
	if err := o.Check("router"); !errors.As(err, &reached) {
		t.Fatalf("at the limit: %v, want a *LimitReached", err)
	}
}

func TestAKeylessBlockSpendsNothingAndAnUnknownOneIsRefused(t *testing.T) {
	o := fixture(t, perToken(``), wed)
	if err := o.Check("desk"); err != nil {
		t.Fatalf("a keyless block was refused: %v", err)
	}
	var none *NoLimit
	if err := o.Check("nobody"); !errors.As(err, &none) {
		t.Fatalf("a block that is not configured: %v, want a *NoLimit", err)
	}
}

// The refusal names a step that helps: no command sets a limit on a block that
// holds no key, and a name nobody configured has no limit to set.
func TestTheRefusalForNoWeeklyLimitNamesAStepThatHelps(t *testing.T) {
	desk := strings.TrimSuffix(perToken(``), "}") + `,"spending":{"desk":{"daily_limit_usd":5}}}`
	for name, c := range map[string]struct{ config, says, never string }{
		"desk":   {desk, "spending.desk.weekly_limit_usd", "abcd ahoy connect"},
		"nobody": {perToken(``), "not configured", "weekly"},
	} {
		err := fixture(t, c.config, wed).Check(name)
		var none *NoLimit
		if !errors.As(err, &none) || !strings.Contains(err.Error(), c.says) || strings.Contains(err.Error(), c.never) {
			t.Errorf("%s: %v, want a *NoLimit that says %q and not %q", name, err, c.says, c.never)
		}
	}
}
