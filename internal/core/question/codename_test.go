package question

import (
	"slices"
	"strings"
	"testing"
)

// asksOfProductThinker is the findings of the well-built tab, for the product
// thinker, with text before its material.
func asksOfProductThinker(text string) []Finding {
	tab := wellBuiltTab()
	tab.Text = text + "\n\n" + tab.Text
	return CheckLimits(one(tab), Default, productThinker())
}

// TestACodeNameIsRefusedToTheProductThinker (iss-2611241109321287): a
// snake_case word, a camelCase word with two inner capitals, a name written as
// a call and a source path are words only a reader of the source knows.
func TestACodeNameIsRefusedToTheProductThinker(t *testing.T) {
	for text, want := range map[string]string{
		"The retry_count is three.":                      "retry_count",
		"Set MAX_RETRIES to three.":                      "MAX_RETRIES",
		"The getUserName step fails.":                    "getUserName",
		"The step openFile(path) fails.":                 "openFile",
		"The step save() fails.":                         "save()",
		"The fault is in internal/core/question.":        "internal/core/question",
		"The fault is in web/views/basket.tsx.":          "web/views/basket.tsx",
		"The fault is in basket.rb.":                     "basket.rb",
		"The fault is in src/views/basket.js.":           "src/views/basket.js",
		"The fault is in src/components/Button.":         "src/components/Button",
		"The nightly run reads .github/workflows/ci.yml": ".github/workflows/ci.yml",
	} {
		fs := asksOfProductThinker(text)
		if got := valuesOf(fs); !slices.Equal(got, []string{want}) {
			t.Errorf("%q: words named %q, want %q:\n%s", text, got, want, render(fs))
			continue
		}
		if fs[0].Rule != RuleRegister || !strings.Contains(fs[0].Remedy, "quotation marks") {
			t.Errorf("%q: finding %s", text, render(fs))
		}
	}
}

// TestProductAndFileNamesPassForTheProductThinker: what a person writes about
// their own product and files is no code name.
func TestProductAndFileNamesPassForTheProductThinker(t *testing.T) {
	for _, text := range []string{
		"The iPhone and the iPad show it.",
		"It runs on macOS, iPadOS and watchOS.",
		"The link is on GitHub and YouTube.",
		"The eBay listing is out of date.",
		"It is made with Node.js and JavaScript.",
		"The page is at https://example.com/my_shop/getUserName and www.example.org/a_b.",
		"The page is at github.com/our/shop/blob/main/web/basket.py for now.",
		"Write to first_last@example.com about it.",
		"Open report.pdf and my_report.pdf again.",
		"The file holiday_photos.zip is large.",
		`The button reads "add_to_basket" today.`,
		"The button reads \u201cgoToCheckoutNow\u201d today.",
		"The label 'save()' is on the button.",
		"> The receipt says order_total.",
		"Choose the file(s) and/or the folder(s).",
		"Keep it yes/no/later, at 40 km/h, on 24/7.",
		"The input/output side is the same.",
		"Follow @our_little_shop and @sam.lee_designs when you share a photo of the order, then tell a friend.",
		"Sort the notes by core/surface/utils first.",
		"It works with Vue.js/Next.js today.",
		"Ask @sam_lee_jones first.",
		"Tag it #our_summer_sale there.",
		"The address ntfy.sh is free.",
		"Buy shop.py or shop.rs as the address.",
		"The address theGreatShop.berlin is free.",
		"The page is at my-shop.berlin/our_offers today.",
		"Upload cover_art.webp to the page.",
		"Send team_photo.avif and price_list.md with it.",
	} {
		if fs := asksOfProductThinker(text); len(fs) != 0 {
			t.Errorf("%q is refused:\n%s", text, render(fs))
		}
	}
}

// TestACameraFileAndABracketedProductNamePass: a camera's file name written
// without its ending, and a product's name run into a bracket, are the person's
// own words. Only a known camera's first letters and only a name opening on i or
// e are let through, so every other name of those shapes is refused as before.
func TestACameraFileAndABracketedProductNamePass(t *testing.T) {
	for _, text := range []string{
		"The photo IMG_4032 is blurred.",
		"Keep DSC_00417 and MVI_1234 for the listing.",
		"Your iPhone(the older one) shows it.",
		"The iPad(mini) and the iMac(old one) do too.",
		"Put the eSIM(card) back.",
		"The listing on eBay(UK shop) is out of date.",
	} {
		if fs := asksOfProductThinker(text); len(fs) != 0 {
			t.Errorf("%q is refused:\n%s", text, render(fs))
		}
	}
	for text, want := range map[string]string{
		"The IMG_name step fails.":        "IMG_name",
		"Set SHA_256 for it.":             "SHA_256",
		"The LIMIT_ROWS_5000 is reached.": "LIMIT_ROWS_5000",
		"The step isReady(user) fails.":   "isReady",
		"The step iPhoneName() fails.":    "iPhoneName()",
		"Open PORT_8080 for it.":          "PORT_8080",
		"It stops with ERR_1234.":         "ERR_1234",
		"The step xPos(value) fails.":     "xPos",
	} {
		if got := valuesOf(asksOfProductThinker(text)); !slices.Equal(got, []string{want}) {
			t.Errorf("%q: words named %q, want %q", text, got, want)
		}
	}
}

// TestACodeNamePassesForTheTechnicalFacilitator: the rule is the product
// thinker's register alone.
func TestACodeNamePassesForTheTechnicalFacilitator(t *testing.T) {
	tab := headed("Tech Q1")
	tab.Text = "The retry_count in internal/core/question is three.\n\n" + tab.Text
	if fs := CheckLimits(one(tab), Default, Addressee{}); len(fs) != 0 {
		t.Errorf("a technical question is refused:\n%s", render(fs))
	}
}

// TestAQualityGateIsBelowTheFloor: a gate, a queue and an advisory are below
// the floor in their two-word forms; a gate or a queue alone is ordinary
// English.
func TestAQualityGateIsBelowTheFloor(t *testing.T) {
	for text, want := range map[string][]string{
		"The quality gate is slow.":             {"quality gate"},
		"Two release gates wait.":               {"release gates"},
		"The build queue is long.":              {"build queue"},
		"The draft advisory waits for a week.":  {"draft advisory"},
		"The advisory text is long.":            {"advisory text"},
		"People queue at the gate for an hour.": nil,
		"An advisory board meets on Monday.":    nil,
	} {
		fs := asksOfProductThinker(text)
		if got := valuesOf(fs); !slices.Equal(got, want) && len(got)+len(want) > 0 {
			t.Errorf("%q: words named %q, want %q:\n%s", text, got, want, render(fs))
		}
	}
}
