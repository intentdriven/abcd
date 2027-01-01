package spendlimit

import "testing"

// TestOnlyTheModelAskedOrAVersionOfItIsPricedAsIt: another name may have another
// price, so only a dated or numbered version of the model asked is priced at it.
func TestOnlyTheModelAskedOrAVersionOfItIsPricedAsIt(t *testing.T) {
	const asked = "gemini-2.5-flash"
	for reported, want := range map[string]bool{
		asked: true, asked + "-001": true, asked + "@002": true, asked + "-05-20": true,
		asked + "-09-2025": true, asked + "-2025-09": true, asked + "-2025-09-25": true,
		asked + "-preview-05-20": false, asked + "-exp": false, asked + "-lite": false, asked + "-8b": false,
		asked + "1": false, "gemini-2.5-pro": false, "": false,
	} {
		if got := PricedAs(asked, reported); got != want {
			t.Errorf("PricedAs(%q, %q) = %v, want %v", asked, reported, got, want)
		}
	}
}
