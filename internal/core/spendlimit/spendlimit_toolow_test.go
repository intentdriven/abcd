package spendlimit

import (
	"errors"
	"strings"
	"testing"
)

// A figure smaller than a call's ceiling is told apart from a cap that only has
// too little left (itd-2612241131523235).

func TestACeilingAboveAFigureItselfIsNamedTooLow(t *testing.T) {
	l := fixture(t, spending(`{"weekly_limit_usd":2,"daily_limit_usd":1}`), wed)

	if err := l.TooLow("gem", 1_000_000); err != nil {
		t.Fatalf("a ceiling equal to the day's figure fits one call: %v", err)
	}
	err := l.TooLow("gem", 1_000_001)
	var low *LimitTooLow
	if !errors.As(err, &low) || low.Period != Day || low.LimitMicro != 1_000_000 {
		t.Fatalf("err = %v, want the day's figure", err)
	}
	for _, want := range []string{"daily limit of $1.00", "$1.000001", "no day lets it through", "--daily-limit"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal lacks %q: %v", want, err)
		}
	}
	if got := USD(180); got != "$0.00018" {
		t.Fatalf("USD(180) = %q", got)
	}
}
