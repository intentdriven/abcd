package spendlimit

import (
	"errors"
	"strings"
	"testing"
)

// The shipped default of one US dollar a week is the person's ruling for
// Vertex accounts alone (dcn-2612181503259527); every other metered route has
// no default figure and is refused until a limit is set (adr-2611011231015519).

const perTokenBlock = `{"oracle":{"api":{"router":{"base_url":"https://openrouter.ai/api/v1","key":"router","models":["m-1"]LIMIT},"desk":{"base_url":"http://localhost:11434/v1","models":["m-1"]}}}}`

func perToken(limit string) string { return strings.Replace(perTokenBlock, "LIMIT", limit, 1) }

func TestOnlyAVertexBlockHasTheDefault(t *testing.T) {
	v := fixture(t, block(``), wed)
	if got, set, err := v.Limit("gem"); err != nil || set || got != 1_000_000 {
		t.Fatalf("vertex Limit = %d, %v, %v; want the default of one dollar, not set", got, set, err)
	}
	if err := v.Check("gem"); err != nil {
		t.Fatalf("a vertex block with no limit: %v", err)
	}

	o := fixture(t, perToken(``), wed)
	if got, set, err := o.Limit("router"); err != nil || set || got != 0 {
		t.Fatalf("per-token Limit = %d, %v, %v; want no default and not set", got, set, err)
	}
	err := o.Check("router")
	var none *NoLimit
	if !errors.As(err, &none) || none.Block != "router" {
		t.Fatalf("Check = %v, want a *NoLimit for the block", err)
	}
	for _, want := range []string{"router", "oracle.api.router.weekly_limit_usd", "abcd ahoy connect router --weekly-limit"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal %q does not say %q", err, want)
		}
	}
	// Spend recorded changes nothing: the route stays refused until a limit is set.
	if err := o.Record("router", 0.01); err != nil {
		t.Fatal(err)
	}
	if !errors.As(o.Check("router"), &none) {
		t.Fatal("a per-token block with no limit passed after a spend")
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
	if err := o.Check("router"); !errors.As(err, &reached) || reached.FromDefault {
		t.Fatalf("at the limit: %v, want a *LimitReached set by the person", err)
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
