package spendlimit

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
)

// The rate table and the pricing of a reply (itd-2612232132490271). The shipped
// table is held to its shape and to the models it must carry; every figure a
// price is worked out from here is made up.

func day(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

// classEquivalents are the Gemini models that stand for a model class, with the
// stand-in of one (dcn-2612181505265063).
var classEquivalents = []string{"gemini-4-neon", "gemini-3.1-pro-preview", "gemini-3.5-flash", "gemini-3.8-flash", "gemini-3-flash-preview"}

func shipped(t *testing.T) *RateTable {
	t.Helper()
	table, err := ShippedRates()
	if err != nil {
		t.Fatal(err)
	}
	return table
}

func TestTheShippedTableCarriesEveryClassEquivalentOrSaysWhyNot(t *testing.T) {
	table := shipped(t)
	for _, model := range classEquivalents {
		r, err := table.rate(model, table.Read)
		if err == nil {
			if r.Read.IsZero() || r.InputWindow == 0 || r.LargestOutput == 0 || r.short.input == 0 || r.short.output == 0 {
				t.Errorf("%s has half an entry: %+v", model, r)
			}
			continue
		}
		why := table.none[model]
		if why == "" {
			t.Errorf("%s has no entry and no reason: %v", model, err)
			continue
		}
		var none *Unpriced
		if !errors.As(err, &none) || !strings.Contains(err.Error(), why) || !strings.Contains(err.Error(), model) {
			t.Errorf("%s: the refusal %v does not give the reason %q", model, err, why)
		}
	}
}

// table is a whole rate table, rewritten by the given edits for a test.
func table(t *testing.T, edits ...func(doc map[string]any, entry map[string]any)) string {
	t.Helper()
	const whole = `{"schema_version":1,"about":"made up","pages":{"pricing":"https://cloud.google.com/pricing","gemini-9-fixed":"https://docs.cloud.google.com/9","gemini-9-pro-preview":"https://docs.cloud.google.com/9p"},
	"entries":[{"model":"gemini-9-fixed","kind":"fixed","prices":{"input":"2.00","cached_input":"0.20","output":"10.00"},
	"input_window":1000000,"largest_output":60000,"by_location":{"several":false},"thinking":true,"thinking_inside_output_limit":true,"read":{"pricing":"2026-12-02","gemini-9-fixed":"2026-12-01"}},
	{"model":"gemini-9-pro-preview","kind":"preview","prices":{"input":"1.00","cached_input":"0.10","cache_write":"1.25","output":"4.00"},
	"long_prompt":{"over_tokens":200000,"prices":{"input":"2.00","cached_input":"0.20","cache_write":"2.50","output":"6.00"}},
	"input_window":1000000,"largest_output":60000,"by_location":{"several":false},"thinking":false,"read":{"pricing":"2026-12-01","gemini-9-pro-preview":"2026-12-01"}}],
	"no_entry":[{"model":"gemini-9-mini","reason":"the page gives it no price","read":{"pricing":"2026-12-01"}}]}`
	var doc map[string]any
	if err := json.Unmarshal([]byte(whole), &doc); err != nil {
		t.Fatal(err)
	}
	for _, edit := range edits {
		edit(doc, doc["entries"].([]any)[0].(map[string]any))
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func parsed(t *testing.T, edits ...func(doc, entry map[string]any)) *RateTable {
	t.Helper()
	got, err := ParseRates([]byte(table(t, edits...)))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func set(key string, v any) func(_, entry map[string]any) {
	return func(_, entry map[string]any) {
		if v == nil {
			delete(entry, key)
			return
		}
		entry[key] = v
	}
}

type obj = map[string]any

func TestARateTableThatCouldPriceTooLowIsRefused(t *testing.T) {
	good := obj{"input": "1", "cached_input": "1", "output": "1"}
	// named is by_location with several true over the made-up prices of the first
	// entry (listed), each kind in changes replaced or, given nil, left out.
	named := func(changes obj) obj { return obj{"several": true, "prices": listed(changes)} }
	for name, tc := range map[string]struct {
		edit func(doc, entry map[string]any)
		says string
	}{
		"an alias":                                   {set("model", "gemini-flash"), "alias"},
		"a latest name":                              {set("model", "gemini-9-flash-latest"), "alias"},
		"no model of its kind":                       {set("model", "other-9-flash"), "alias"},
		"a preview called fixed":                     {set("model", "gemini-9-flash-preview"), "kind"},
		"no kind":                                    {set("kind", ""), "kind"},
		"an alias kind":                              {set("kind", "alias"), "kind"},
		"no input price":                             {set("prices", obj{"cached_input": "1", "output": "1"}), "input"},
		"a price of nothing":                         {set("prices", obj{"input": "0.00", "cached_input": "1", "output": "1"}), "input"},
		"a negative price":                           {set("prices", obj{"input": "1", "cached_input": "1", "output": "-1"}), "output"},
		"a fraction":                                 {set("prices", obj{"input": "1/3", "cached_input": "1", "output": "1"}), "input"},
		"an exponent":                                {set("prices", obj{"input": "1e2", "cached_input": "1", "output": "1"}), "input"},
		"an unknown price":                           {set("prices", obj{"input": "1", "cached_input": "1", "output": "1", "batch": "1"}), "batch"},
		"a short long prompt":                        {set("long_prompt", obj{"over_tokens": 127999, "prices": good}), "127999"},
		"a long prompt too long":                     {set("long_prompt", obj{"over_tokens": 1000000, "prices": good}), "window of 1000000"},
		"no input window":                            {set("input_window", nil), "input window"},
		"no largest output":                          {set("largest_output", 0), "largest output"},
		"too large a window":                         {set("input_window", maxCount+1), "more tokens"},
		"too large an output":                        {set("largest_output", maxCount+1), "more tokens"},
		"too much thinking":                          {set("most_thinking", maxCount+1), "more tokens"},
		"no word on thinking":                        {set("thinking", nil), "thinks"},
		"no word on the limit":                       {set("thinking_inside_output_limit", nil), "inside the output limit"},
		"thinking with no most":                      {set("thinking_inside_output_limit", false), "no most"},
		"no day read":                                {set("read", nil), "own page"},
		"no pricing page":                            {set("read", obj{"gemini-9-fixed": "2026-12-01"}), "pricing page"},
		"no page of the model":                       {set("read", obj{"pricing": "2026-12-01"}), "own page"},
		"a page not given":                           {set("read", obj{"pricing": "2026-12-01", "gemini-9-fixed": "2026-12-01", "blog": "2026-12-01"}), "blog"},
		"a day that is none":                         {set("read", obj{"pricing": "2026-13-01", "gemini-9-fixed": "2026-12-01"}), "date"},
		"a change with no day":                       {set("price_change", obj{"date": "soon", "prices": good}), "date"},
		"a change for one tier":                      {set("price_change", obj{"date": "2027-01-12", "prices": good, "long_prompt_prices": good}), "long-prompt"},
		"an unknown member":                          {set("price", "1"), "price"},
		"no word on location":                        {set("by_location", nil), "several by location"},
		"a member that says neither one nor several": {set("by_location", obj{}), "several by location"},
		"several false beside a list of prices":      {set("by_location", obj{"several": false, "prices": listed(nil)}), "has several false"},
		"several that lists none":                    {set("by_location", obj{"several": true}), "fewer than two"},
		"several with one price of a kind":           {set("by_location", named(obj{"output": []any{"10.00"}})), "fewer than two output"},
		"several with a kind unnamed":                {set("by_location", named(obj{"cached_input": nil})), "fewer than two cached_input"},
		"a price held below the highest named":       {set("by_location", named(obj{"input": []any{"2.20", "1.80"}})), "below the 2.20"},
		"a named price that is none":                 {set("by_location", named(obj{"input": []any{"2.00", "1/3"}})), "1/3"},
		"a named price of nothing":                   {set("by_location", named(obj{"input": []any{"2.00", "0"}})), "not a price"},
		"a kind the tier does not hold":              {set("by_location", named(obj{"cache_write": []any{"2.25", "2.50"}})), "does not hold"},
		"long-prompt prices listed, none held":       {set("by_location", obj{"several": true, "prices": listed(nil), "long_prompt_prices": listed(nil)}), "no prices of that tier"},
		"a change the entry does not announce":       {set("by_location", obj{"several": true, "prices": listed(nil), "change_prices": listed(nil)}), "no prices of that tier"},
		"a long prompt after no change":              {set("by_location", obj{"several": true, "prices": listed(nil), "change_long_prompt_prices": listed(nil)}), "no prices of that tier"},
		"a kind that is none":                        {set("by_location", named(obj{"batch": []any{"1", "2"}})), "batch"},
		"another site":                               {func(doc, _ map[string]any) { doc["pages"].(map[string]any)["pricing"] = "https://example.com/prices" }, "provider's own"},
		"another version":                            {func(doc, _ map[string]any) { doc["schema_version"] = 2 }, "schema_version"},
		"no entries":                                 {func(doc, _ map[string]any) { doc["entries"] = []any{} }, "no entry"},
		"a model listed twice": {func(doc, _ map[string]any) {
			es := doc["entries"].([]any)
			doc["entries"] = append(es, es[0])
		}, "twice"},
		"a model with an entry and a reason for none": {func(doc, _ map[string]any) {
			doc["no_entry"].([]any)[0].(map[string]any)["model"] = "gemini-9-fixed"
		}, "listed once"},
		"a model with no entry and no reason": {func(doc, _ map[string]any) {
			doc["no_entry"].([]any)[0].(map[string]any)["reason"] = " "
		}, "reason"},
	} {
		if got, err := ParseRates([]byte(table(t, tc.edit))); err == nil || got != nil || !strings.Contains(err.Error(), tc.says) {
			t.Errorf("%s: %v, want a refusal saying %q", name, err, tc.says)
		}
	}
	if _, err := ParseRates([]byte(table(t) + "{}")); err == nil {
		t.Error("a second document after the table was passed over")
	}
	parsed(t)
	parsed(t, set("long_prompt", obj{"over_tokens": 999999, "prices": good}))
}

// listed is the first made-up entry's prices as the page would give them by
// location, the entry's own being the higher, with changes; nil takes a kind out.
func listed(changes obj) obj {
	l := obj{"input": []any{"1.80", "2.00"}, "cached_input": []any{"0.18", "0.20"}, "output": []any{"9.00", "10.00"}}
	for kind, v := range changes {
		if v == nil {
			delete(l, kind)
			continue
		}
		l[kind] = v
	}
	return l
}

// With several true, no kind in any tier the entry holds may be priced below the
// highest listed for it. There are four such tiers: the current prices and the
// long-prompt ones, each before and after an announced change.
func TestEveryTierIsHeldToTheHighestPriceNamedByLocation(t *testing.T) {
	held := obj{"input": "3.00", "cached_input": "0.30", "cache_write": "3.75", "output": "15.00"}
	tier := func() obj {
		return obj{"input": []any{"2.70", "3.00"}, "cached_input": []any{"0.27", "0.30"}, "cache_write": []any{"3.40", "3.75"}, "output": []any{"13.50", "15.00"}}
	}
	over := map[string]string{"input": "3.01", "cached_input": "0.31", "cache_write": "3.76", "output": "15.01"}
	tiers := []string{"prices", "long_prompt_prices", "change_prices", "change_long_prompt_prices"}
	whole := func(change func(location obj)) []byte {
		location := obj{"several": true}
		for _, name := range tiers {
			location[name] = tier()
		}
		change(location)
		return []byte(table(t,
			set("prices", held),
			set("long_prompt", obj{"over_tokens": 200000, "prices": held}),
			set("price_change", obj{"date": "2027-01-12", "prices": held, "long_prompt_prices": held}),
			set("by_location", location)))
	}
	if _, err := ParseRates(whole(func(obj) {})); err != nil {
		t.Fatalf("an entry that holds the highest of each: %v", err)
	}
	// Holding more than the page's highest is no fault: it counts too much.
	if _, err := ParseRates(whole(func(l obj) { l["prices"].(obj)["cached_input"] = []any{"0.10", "0.15"} })); err != nil {
		t.Errorf("an entry that holds more than the highest named: %v", err)
	}
	for _, name := range tiers {
		if _, err := ParseRates(whole(func(l obj) { delete(l, name) })); err == nil || !strings.Contains(err.Error(), "fewer than two") || !strings.Contains(err.Error(), " "+name) {
			t.Errorf("%s not named: %v", name, err)
		}
		for kind, price := range over {
			_, err := ParseRates(whole(func(l obj) { l[name].(obj)[kind] = []any{price, "0.01"} }))
			if err == nil || !strings.Contains(err.Error(), "its "+kind+" price in "+name+" is") || !strings.Contains(err.Error(), "below the "+price) {
				t.Errorf("%s of %s above what is held: %v", kind, name, err)
			}
			_, err = ParseRates(whole(func(l obj) { l[name].(obj)[kind] = []any{"0.01"} }))
			if err == nil || !strings.Contains(err.Error(), "fewer than two "+kind+" prices in "+name) {
				t.Errorf("%s of %s named once: %v", kind, name, err)
			}
		}
	}
}

// Every entry built into this abcd carries by_location with several set, and the
// whole table parses.
func TestTheShippedTableSaysWhatThePageGivesByLocation(t *testing.T) {
	if _, err := ParseRates(ratesFile); err != nil {
		t.Fatal(err)
	}
	var doc ratesDoc
	if err := json.Unmarshal(ratesFile, &doc); err != nil {
		t.Fatal(err)
	}
	for _, e := range doc.Entries {
		if e.ByLocation == nil || e.ByLocation.Several == nil {
			t.Errorf("%s does not say whether the page gives one price for it or several", e.Model)
		}
	}
}

func TestAnEntryPricesUntilItsAgeAndNoLonger(t *testing.T) {
	table := parsed(t)
	for _, tc := range []struct {
		model string
		read  string
		days  int
	}{{"gemini-9-fixed", "2026-12-01", 90}, {"gemini-9-pro-preview", "2026-12-01", 30}} {
		last := day(tc.read).AddDate(0, 0, tc.days)
		r, err := table.rate(tc.model, last.Add(24*time.Hour-time.Second))
		if err != nil || !r.LastDay().Equal(last) || !r.Read.Equal(day(tc.read)) {
			t.Errorf("%s on its last day: %v, last day %v, read %v", tc.model, err, r.LastDay(), r.Read)
		}
		_, err = table.rate(tc.model, last.Add(24*time.Hour))
		var none *Unpriced
		if !errors.As(err, &none) || !strings.Contains(err.Error(), tc.model) || !strings.Contains(err.Error(), tc.read) {
			t.Errorf("%s a day later: %v, want a refusal naming it and %s", tc.model, err, tc.read)
		}
	}
	// The oldest page read sets the age, and the newest the table's own day.
	if got := table.Read; !got.Equal(day("2026-12-02")) {
		t.Errorf("the table was read on %v", got)
	}
	for _, model := range []string{"gemini-9-fixed-001", "gemini-9", "gemini-9-mini", ""} {
		_, err := table.rate(model, day("2026-12-03"))
		var none *Unpriced
		if !errors.As(err, &none) || !strings.Contains(err.Error(), "no entry") {
			t.Errorf("%q: %v, want a refusal", model, err)
			continue
		}
		// A model with no entry has no read date of its own, and the table's
		// is not put in its place.
		if strings.Contains(err.Error(), "2026-12-02") {
			t.Errorf("%q: the refusal names the table's date: %v", model, err)
		}
	}
}

func TestAnAnnouncedChangeTakesTheHigherPriceFromTheDayBefore(t *testing.T) {
	table := parsed(t, set("price_change", obj{"date": "2027-01-12", "prices": obj{"input": "3.00", "cached_input": "0.10", "cache_write": "4.00", "output": "9.00"}}))
	r := table.Rates[0]
	for _, tc := range []struct {
		at   string
		want prices
	}{
		{"2027-01-10T23:59:59Z", prices{2_000_000, 200_000, 2_000_000, 10_000_000}},
		{"2027-01-11T00:00:00Z", prices{3_000_000, 200_000, 4_000_000, 10_000_000}},
		{"2027-01-12T00:00:00Z", prices{3_000_000, 200_000, 4_000_000, 10_000_000}},
	} {
		at, err := time.Parse(time.RFC3339, tc.at)
		if err != nil {
			t.Fatal(err)
		}
		if got := r.prices(1000, at); got != tc.want {
			t.Errorf("%s: prices = %+v, want %+v", tc.at, got, tc.want)
		}
	}
}

func n(v int) *int { return &v }

// The made-up models cost, in dollars per million tokens, 2 in, 0.2 cached and 10
// out; and the preview 1 in, 0.1 cached, 1.25 written to the cache and 4 out, over
// 200,000 prompt tokens 2, 0.2, 2.5 and 6.
func TestAReplyIsPricedByWhatItCounts(t *testing.T) {
	table := parsed(t)
	fixed, preview := table.Rates[0], table.Rates[1]
	at := day("2026-12-03")
	// The preview does not think; a model like it but for its long-prompt price.
	thinks, plain := fixed, fixed
	plain.Thinking = false
	for _, tc := range []struct {
		name  string
		rate  Rate
		reply Reply
		want  int64
	}{
		{"input and output", thinks, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100), ReasoningTokens: n(40)}}, 2000 + 1000},
		{"the completion count holds the reasoning, so it is not added twice", thinks, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100), ReasoningTokens: n(40), TotalTokens: n(1100)}}, 2000 + 1000},
		{"cached input at its own price", thinks, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), CachedTokens: n(400), CacheWriteTokens: n(0), CompletionTokens: n(100), ReasoningTokens: n(0)}}, 1200 + 80 + 1000},
		{"a missing cache count is none", thinks, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100), ReasoningTokens: n(0)}}, 2000 + 1000},
		{"input that may have been written to the cache, at the highest input price", preview, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100)}}, 1250 + 400},
		{"input said not to have been", preview, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), CacheWriteTokens: n(0), CompletionTokens: n(100)}}, 1000 + 400},
		{"input said to have been in part", preview, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), CacheWriteTokens: n(400), CompletionTokens: n(100)}}, 600 + 500 + 400},
		{"a kind with no price takes the highest", thinks, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100), ReasoningTokens: n(0)}, Other: 10}, 2000 + 1000 + 100},
		{"a part of a micro-dollar is a whole one", thinks, Reply{Usage: modelapi.Usage{PromptTokens: n(1), CachedTokens: n(1), CompletionTokens: n(0), ReasoningTokens: n(0)}}, 1},

		{"up to the long prompt", preview, Reply{Usage: modelapi.Usage{PromptTokens: n(200_000), CacheWriteTokens: n(0), CompletionTokens: n(100)}}, 200_000 + 400},
		{"over it, every token takes the long price", preview, Reply{Usage: modelapi.Usage{PromptTokens: n(200_001), CacheWriteTokens: n(0), CompletionTokens: n(100)}}, 400_002 + 600},
		{"over it with most of it cached", preview, Reply{Usage: modelapi.Usage{PromptTokens: n(200_001), CachedTokens: n(200_000), CacheWriteTokens: n(0), CompletionTokens: n(100)}}, 2 + 40_000 + 600},

		{"the total less the prompt is the least output and reasoning cost", thinks, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100), ReasoningTokens: n(40), TotalTokens: n(1500)}}, 2000 + 5000},
		{"and at a gateway's address", thinks, Reply{Gateway: true, Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100), ReasoningTokens: n(40), TotalTokens: n(1500)}}, 2000 + 5000},
		{"a total too small changes nothing", thinks, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100), ReasoningTokens: n(40), TotalTokens: n(900)}}, 2000 + 1000},
		{"reasoning and a total with no output count", thinks, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), ReasoningTokens: n(300), TotalTokens: n(1500)}, OutputLimit: 5000}, 2000 + 5000},
		{"the same from a gateway", thinks, Reply{Gateway: true, Usage: modelapi.Usage{PromptTokens: n(1000), ReasoningTokens: n(300), TotalTokens: n(1500)}, OutputLimit: 5000}, 2000 + 5000},
		{"reasoning past the total is priced all the same", thinks, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), ReasoningTokens: n(700), TotalTokens: n(1500)}}, 2000 + 7000},

		{"no reasoning count: filled to the limit reserved", thinks, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100)}, OutputLimit: 5000}, 2000 + 50_000},
		{"no fill where the provider gives a total", thinks, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100), TotalTokens: n(1500)}, OutputLimit: 5000}, 2000 + 5000},
		{"a gateway's total leaves the fill", thinks, Reply{Gateway: true, Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100), TotalTokens: n(1500)}, OutputLimit: 5000}, 2000 + 50_000},
		{"a launch's step keeps it, and its total is not read", thinks, Reply{Step: true, Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100), TotalTokens: n(9000)}, OutputLimit: 5000}, 2000 + 50_000},
		{"no fill on a model that does not think", plain, Reply{Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100)}, OutputLimit: 5000}, 2000 + 1000},
		{"nor from a gateway", plain, Reply{Gateway: true, Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100)}, OutputLimit: 5000}, 2000 + 1000},
		{"nor on a launch's step", plain, Reply{Step: true, Usage: modelapi.Usage{PromptTokens: n(1000), CompletionTokens: n(100)}, OutputLimit: 5000}, 2000 + 1000},
	} {
		got, err := tc.rate.Cost(tc.reply, at)
		if err != nil || got != tc.want {
			t.Errorf("%s: %d, %v; want %d", tc.name, got, err, tc.want)
		}
	}
	for name, reply := range map[string]Reply{
		"no counts":                      {},
		"no input count":                 {Usage: modelapi.Usage{CompletionTokens: n(1), TotalTokens: n(2)}},
		"neither output nor total":       {Usage: modelapi.Usage{PromptTokens: n(1), ReasoningTokens: n(1)}},
		"a launch's step with no output": {Step: true, Usage: modelapi.Usage{PromptTokens: n(1), TotalTokens: n(2)}},
		"a negative count":               {Usage: modelapi.Usage{PromptTokens: n(-1), CompletionTokens: n(1)}},
		"a count nobody could reach":     {Usage: modelapi.Usage{PromptTokens: n(1), CompletionTokens: n(maxCount + 1)}},
	} {
		if got, err := thinks.Cost(reply, at); !errors.Is(err, ErrUncounted) || got != 0 {
			t.Errorf("%s: %d, %v; want it charged its whole reservation", name, got, err)
		}
	}
}

// ratesAt gives l the table t, at now.
func ratesAt(l *Ledger, t *RateTable, now time.Time) *Ledger {
	c := *l
	c.rates, c.Now = t, func() time.Time { return now }
	return &c
}

func TestAnAbcdWithAnOlderTablePricesNothing(t *testing.T) {
	older := parsed(t)
	newer := parsed(t, func(doc, _ map[string]any) {
		for _, e := range doc["entries"].([]any) {
			for page := range e.(map[string]any)["read"].(map[string]any) {
				e.(map[string]any)["read"].(map[string]any)[page] = "2026-12-10"
			}
		}
	})
	l := fixture(t, "", wed)
	old, fresh := ratesAt(l, older, wed), ratesAt(l, newer, wed)
	if _, err := old.Rate("gemini-9-fixed"); err != nil {
		t.Fatalf("the only table there has been: %v", err)
	}
	if _, err := fresh.Rate("gemini-9-none"); err == nil {
		t.Fatal("a model with no entry was priced")
	}
	if _, err := old.Rate("gemini-9-fixed"); err != nil {
		t.Fatalf("a newer table that priced nothing shut out an older one: %v", err)
	}
	if r, err := fresh.Rate("gemini-9-fixed"); err != nil || r.Model != "gemini-9-fixed" {
		t.Fatalf("Rate = %+v, %v", r, err)
	}
	_, err := old.Rate("gemini-9-fixed")
	var none *Unpriced
	if !errors.As(err, &none) || !strings.Contains(err.Error(), "2026-12-02") || !strings.Contains(err.Error(), "2026-12-10") {
		t.Errorf("the older table: %v, want a refusal naming both days", err)
	}
	if _, err := fresh.Rate("gemini-9-fixed"); err != nil {
		t.Errorf("the newer table again: %v", err)
	}
	// Kept beside the ledgers and never read as one.
	name := filepath.Join(spendDir(l), newestName)
	if raw, err := os.ReadFile(name); err != nil || string(raw) != "2026-12-10\n" || strings.HasSuffix(name, ".jsonl") {
		t.Fatalf("%s = %q, %v", newestName, raw, err)
	}
	for _, bad := range []string{"", "soon", "2026-12-10 2026-12-01"} {
		if err := os.WriteFile(name, []byte(bad), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := fresh.Rate("gemini-9-fixed"); err == nil || !strings.Contains(err.Error(), newestName) {
			t.Errorf("%q kept as the day: %v, want a refusal naming the file", bad, err)
		}
	}
}

// The day kept beside the ledgers is held to the same rule as they are: one name.
func TestTheNewestDaysFileWithAnotherHardLinkIsRefused(t *testing.T) {
	l := ratesAt(fixture(t, "", wed), parsed(t), wed)
	if _, err := l.Rate("gemini-9-fixed"); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(spendDir(l), newestName)
	before, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.Link(name, other); err != nil {
		t.Skipf("no hard links here: %v", err)
	}
	_, err = l.Rate("gemini-9-fixed")
	if err == nil || !strings.Contains(err.Error(), newestName) || !strings.Contains(err.Error(), "another hard link") || !strings.Contains(err.Error(), "person") {
		t.Errorf("Rate = %v, want a refusal naming the file and its other link", err)
	}
	if after, err := os.ReadFile(name); err != nil || string(after) != string(before) {
		t.Errorf("the file was changed to %q, %v", after, err)
	}
	// With one name again it is read.
	if err := os.Remove(other); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Rate("gemini-9-fixed"); err != nil {
		t.Errorf("with one name again: %v", err)
	}
}

// A clock earlier than the day the table was read is a clock set wrong.
func TestAClockBeforeTheTableWasReadRefuses(t *testing.T) {
	early := day("2026-12-02").Add(-time.Second)
	l := ratesAt(fixture(t, "", wed), parsed(t), early)
	for name, do := range map[string]func() error{
		"Reserve":     func() error { _, err := l.Reserve("gem", 0.1); return err },
		"ReserveCall": func() error { _, err := l.ReserveCall(keyed("gem", keyA, 0.1)); return err },
		"Check":       func() error { return l.Check("gem") },
		"Rate":        func() error { _, err := l.Rate("gemini-9-fixed"); return err },
	} {
		if err := do(); err == nil || !strings.Contains(err.Error(), "2026-12-02") || !strings.Contains(err.Error(), "2026-12-01") {
			t.Errorf("%s: %v, want a refusal naming the clock's day and the table's", name, err)
		}
	}
	// Money already spent is still written down.
	if err := l.Record("gem", 0.1); err != nil {
		t.Errorf("Record: %v", err)
	}
	if err := ratesAt(l, parsed(t), day("2026-12-02")).Check("gem"); err != nil {
		t.Errorf("on the day itself: %v", err)
	}
}

// The data file says what the entries do: every page an entry rests on is named
// once and used.
func TestTheShippedTableNamesNoPageItDoesNotRestOn(t *testing.T) {
	var doc ratesDoc
	if err := json.Unmarshal(ratesFile, &doc); err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for _, e := range doc.Entries {
		for page := range e.Read {
			used[page] = true
		}
		if len(e.Notes) == 0 {
			t.Errorf("%s says nothing of how its prices were taken", e.Model)
		}
	}
	for _, e := range doc.NoEntry {
		for page := range e.Read {
			used[page] = true
		}
	}
	var given, rest []string
	for page := range doc.Pages {
		given = append(given, page)
	}
	for page := range used {
		rest = append(rest, page)
	}
	slices.Sort(given)
	slices.Sort(rest)
	if !reflect.DeepEqual(given, rest) {
		t.Errorf("pages given %v, pages rested on %v", given, rest)
	}
}

// The refresh a release's refusal sends its reader to names every page an entry's
// age is counted from: one left out keeps every entry at its old age.
func TestTheRefreshStepNamesEveryPageAnEntryReads(t *testing.T) {
	raw, err := os.ReadFile(filepath.FromSlash("../../../commands/launch.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, step, found := strings.Cut(string(raw), "refresh the rate table\n")
	step, _, ended := strings.Cut(step, "\n### ")
	if !found || !ended {
		t.Fatal("commands/launch.md has no step that refreshes the rate table")
	}
	var doc ratesDoc
	if err := json.Unmarshal(ratesFile, &doc); err != nil {
		t.Fatal(err)
	}
	models := map[string]bool{}
	for _, d := range doc.Entries {
		models[d.Model] = true
	}
	for _, d := range doc.NoEntry {
		models[d.Model] = true
	}
	shared := 0
	for name := range doc.Pages {
		if models[name] {
			continue
		}
		shared++
		if !strings.Contains(step, "`"+name+"`") {
			t.Errorf("the step does not name the page %s, which every entry's age is counted from", name)
		}
	}
	if shared == 0 || !strings.Contains(step, "every page") {
		t.Errorf("the step asks for no page beyond the models' own (%d shared)", shared)
	}
	// And the member that holds what the pricing page gives by location, with
	// each of its own members.
	for _, member := range []string{"by_location", "several", "prices", "long_prompt_prices", "change_prices", "change_long_prompt_prices"} {
		if !strings.Contains(step, "`"+member+"`") {
			t.Errorf("the step does not name the member %s", member)
		}
	}
}

// A reply that does not count its reasoning is priced at the output limit, and at
// the most thinking besides where the model's thinking counts beside that limit.
func TestUncountedThinkingIsPricedAtTheMostItCanBe(t *testing.T) {
	n := func(i int) *int { return &i }
	reply := Reply{Usage: modelapi.Usage{PromptTokens: n(0), CompletionTokens: n(10)}, OutputLimit: 1000}
	for name, c := range map[string]struct {
		rate Rate
		want int64
	}{
		"inside the limit": {Rate{Thinking: true}, 1000},
		"beside the limit": {Rate{Thinking: true, ThinkingOutside: true, MostThinking: 500}, 1500},
		"does not think":   {Rate{}, 10},
	} {
		c.rate.short = prices{output: 1_000_000}
		if got, err := c.rate.Cost(reply, wed); err != nil || got != c.want {
			t.Errorf("%s: Cost = %d, %v; want %d", name, got, err, c.want)
		}
	}
}
