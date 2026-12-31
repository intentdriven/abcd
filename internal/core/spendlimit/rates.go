package spendlimit

// rates.go is what a call on a Gemini model costs: the rate table built into
// abcd (rates.json), copied by hand from the provider's public pages, and the
// pricing of a reply from it. A price is only as good as the day it was read, so
// an entry past its age, a model with none, a clock earlier than the reading and a
// table older than one that has priced on this machine each price nothing. Every
// choice in it errs towards counting too much.

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/fsutil"
)

//go:embed rates.json
var ratesFile []byte

const (
	// kindFixed is a name the provider lists as generally available, whose model
	// does not change under it, and kindPreview one it labels a preview.
	kindFixed   = "fixed"
	kindPreview = "preview"
	// How many days after it was read an entry of each kind still prices.
	fixedDays   = 90
	previewDays = 30
	// minLongPrompt is the context a launch is held to (dcn-2612202027342927):
	// a long-prompt price that starts below it would reach a launch abcd takes
	// for a short one.
	minLongPrompt = 128000
	// newestName keeps the newest reading any abcd has priced with here. It does
	// not end as a ledger does.
	newestName = "rates.read"
	// maxCount is the most tokens of one kind a reply is believed to report.
	maxCount = 1_000_000_000
)

// modelNameRe is a Gemini model's own name, with its version in it.
var modelNameRe = regexp.MustCompile(`^gemini-[0-9]+(\.[0-9]+)?(-[a-z0-9]+)+$`)

// priceRe is a price as the page prints it, in US dollars.
var priceRe = regexp.MustCompile(`^[0-9]{1,4}(\.[0-9]{1,6})?$`)

// pagePrefixes are the provider's own sites, the only source an entry may name.
var pagePrefixes = []string{"https://cloud.google.com/", "https://docs.cloud.google.com/"}

// ratesDoc is rates.json as it is written.
type ratesDoc struct {
	SchemaVersion int               `json:"schema_version"`
	About         string            `json:"about"`
	Pages         map[string]string `json:"pages"`
	Entries       []rateDoc         `json:"entries"`
	NoEntry       []struct {
		Model  string            `json:"model"`
		Reason string            `json:"reason"`
		Read   map[string]string `json:"read"`
	} `json:"no_entry"`
}

type rateDoc struct {
	Model       string    `json:"model"`
	Kind        string    `json:"kind"`
	Prices      priceDoc  `json:"prices"`
	LongPrompt  *longDoc  `json:"long_prompt"`
	PriceChange *struct { // announced on the page, not yet in force when read
		Date       string    `json:"date"`
		Prices     priceDoc  `json:"prices"`
		LongPrompt *priceDoc `json:"long_prompt_prices"`
	} `json:"price_change"`
	InputWindow   int64 `json:"input_window"`
	LargestOutput int64 `json:"largest_output"`
	Thinking      *bool `json:"thinking"`
	// ByLocation is what the pricing page gives for the model by location.
	ByLocation *locationDoc `json:"by_location"`
	// ThinkingInside is whether thinking counts inside the output limit, and
	// MostThinking the most it allows where it does not.
	ThinkingInside *bool `json:"thinking_inside_output_limit"`
	MostThinking   int64 `json:"most_thinking"`
	// Read is the day each page the entry rests on was read, by its name in
	// pages.
	Read  map[string]string `json:"read"`
	Notes []string          `json:"notes"`
}

// locationDoc is what the pricing page gives for a model by location: one price,
// or several, and then each of them by kind in every tier the entry holds.
type locationDoc struct {
	Several          *bool    `json:"several"`
	Prices           *listDoc `json:"prices"`
	LongPrompt       *listDoc `json:"long_prompt_prices"`
	Change           *listDoc `json:"change_prices"`
	ChangeLongPrompt *listDoc `json:"change_long_prompt_prices"`
}

// listDoc is the prices the page gives for one tier, by kind.
type listDoc struct {
	Input       []string `json:"input"`
	CachedInput []string `json:"cached_input"`
	CacheWrite  []string `json:"cache_write"`
	Output      []string `json:"output"`
}

type longDoc struct {
	OverTokens int64    `json:"over_tokens"`
	Prices     priceDoc `json:"prices"`
}

// priceDoc is US dollars per million tokens, as the page prints them.
type priceDoc struct {
	Input       string `json:"input"`
	CachedInput string `json:"cached_input"`
	CacheWrite  string `json:"cache_write"`
	Output      string `json:"output"`
}

// prices are micro-dollars per million tokens.
type prices struct{ input, cachedInput, cacheWrite, output int64 }

func (p priceDoc) read() (prices, error) {
	var out prices
	if p.CacheWrite == "" {
		// The page lists none: what is written is input all the same.
		p.CacheWrite = p.Input
	}
	for _, f := range []struct {
		name, text string
		into       *int64
	}{{"input", p.Input, &out.input}, {"cached_input", p.CachedInput, &out.cachedInput}, {"cache_write", p.CacheWrite, &out.cacheWrite}, {"output", p.Output, &out.output}} {
		var err error
		if *f.into, err = readPrice(f.name, f.text); err != nil {
			return out, err
		}
	}
	return out, nil
}

// readPrice is a price of one kind as the page prints it, exact, in
// micro-dollars per million tokens.
func readPrice(kind, text string) (int64, error) {
	r, ok := new(big.Rat).SetString(text)
	if !ok || !priceRe.MatchString(text) || r.Sign() <= 0 {
		return 0, fmt.Errorf("%s %q is not a price in US dollars", kind, layered.BoundKey(text))
	}
	return r.Mul(r, big.NewRat(microPerUSD, 1)).Num().Int64(), nil
}

// higher is the higher of p and q for each kind.
func (p prices) higher(q prices) prices {
	return prices{max(p.input, q.input), max(p.cachedInput, q.cachedInput), max(p.cacheWrite, q.cacheWrite), max(p.output, q.output)}
}

func (p prices) highest() int64 { return max(p.input, p.cachedInput, p.cacheWrite, p.output) }

// Rate is one model's entry.
type Rate struct {
	Model string
	// Preview is set for a name the provider labels a preview.
	Preview bool
	// Read is the day the entry's oldest page was read, which its age runs from.
	Read time.Time
	// InputWindow and LargestOutput are the most tokens a call can send and get.
	InputWindow, LargestOutput int64
	// Thinking is set for a model that thinks; its thinking counts inside the
	// output limit unless ThinkingOutside, and MostThinking is then the most.
	Thinking, ThinkingOutside bool
	MostThinking              int64

	// short and long are the prices up to and over longOver prompt tokens, 0
	// where there is one price.
	short, long prices
	longOver    int64
	// changes is the day an announced change starts, zero for none, and
	// newShort and newLong its prices.
	changes           time.Time
	newShort, newLong prices
}

// RateTable is every entry, checked.
type RateTable struct {
	// Read is the day the newest page in it was read.
	Read  time.Time
	Rates []Rate
	// none is why a model the table was asked to carry has no entry.
	none map[string]string
}

// ShippedRates is the table built into this abcd.
var ShippedRates = sync.OnceValues(func() (*RateTable, error) { return ParseRates(ratesFile) })

// ParseRates reads a rate table and refuses one that is not whole: a member it
// does not know, a price or a date it cannot read, a page that is not the
// provider's, a name that is no fixed version and no preview, or an entry that
// could price a call too low.
func ParseRates(raw []byte) (*RateTable, error) {
	refuse := func(where string, err error) (*RateTable, error) {
		return nil, fmt.Errorf("spend limit: the rate table: %s%w", where, err)
	}
	var doc ratesDoc
	if err := jsonstrict.Decode(raw, &doc); err != nil {
		return refuse("", err)
	}
	if doc.SchemaVersion != 1 {
		return refuse("", fmt.Errorf("schema_version is %d, and this abcd reads 1", doc.SchemaVersion))
	}
	for name, page := range doc.Pages {
		if !slices.ContainsFunc(pagePrefixes, func(p string) bool { return strings.HasPrefix(page, p) }) {
			return refuse("", fmt.Errorf("the page %s is not one of the provider's own", layered.BoundKey(name)))
		}
	}
	t := &RateTable{none: map[string]string{}}
	seen := map[string]bool{}
	for _, d := range doc.Entries {
		where := layered.BoundKey(d.Model) + ": "
		if seen[d.Model] {
			return refuse(where, errors.New("listed twice"))
		}
		seen[d.Model] = true
		r, newest, err := d.rate(doc.Pages)
		if err != nil {
			return refuse(where, err)
		}
		if newest.After(t.Read) {
			t.Read = newest
		}
		t.Rates = append(t.Rates, r)
	}
	for _, d := range doc.NoEntry {
		where := layered.BoundKey(d.Model) + ": "
		if seen[d.Model] || d.Model == "" || strings.TrimSpace(d.Reason) == "" {
			return refuse(where, errors.New("a model with no entry is listed once, with its reason and no entry"))
		}
		seen[d.Model] = true
		if _, _, err := readDays(d.Read, doc.Pages); err != nil {
			return refuse(where, err)
		}
		t.none[d.Model] = d.Reason
	}
	if len(t.Rates) == 0 {
		return refuse("", errors.New("it holds no entry"))
	}
	return t, nil
}

// readDays is the oldest and the newest day of read, whose names are pages'.
func readDays(read, pages map[string]string) (oldest, newest time.Time, err error) {
	if read["pricing"] == "" {
		return oldest, newest, errors.New("it does not say when the pricing page was read")
	}
	for name, day := range read {
		if pages[name] == "" {
			return oldest, newest, fmt.Errorf("it rests on the page %s, which the table does not give", layered.BoundKey(name))
		}
		d, err := time.Parse(time.DateOnly, day)
		if err != nil {
			return oldest, newest, fmt.Errorf("the day %s was read is not a date", layered.BoundKey(name))
		}
		if oldest.IsZero() || d.Before(oldest) {
			oldest = d
		}
		if d.After(newest) {
			newest = d
		}
	}
	return oldest, newest, nil
}

// checkName refuses a name that is no fixed version and no preview: an alias, or
// a latest name, moves to another model at another price without a word.
func (d rateDoc) checkName() error {
	parts := strings.Split(d.Model, "-")
	preview := slices.Contains(parts, "preview") || slices.Contains(parts, "exp")
	switch {
	case !modelNameRe.MatchString(d.Model) || slices.Contains(parts, "latest"):
		return errors.New("the name is an alias or a latest name, which can move to another model; list the name it stands for")
	case d.Kind == kindFixed && preview, d.Kind != kindFixed && d.Kind != kindPreview:
		return fmt.Errorf("kind %q is not what the name is: %s for a version the provider lists as generally available, %s for one it labels a preview", layered.BoundKey(d.Kind), kindFixed, kindPreview)
	}
	return nil
}

func (d rateDoc) rate(pages map[string]string) (r Rate, newest time.Time, err error) {
	if err = d.checkName(); err != nil {
		return r, newest, err
	}
	if pages[d.Model] == "" || d.Read[d.Model] == "" {
		return r, newest, errors.New("it does not rest on the model's own page")
	}
	r = Rate{Model: d.Model, Preview: d.Kind == kindPreview, InputWindow: d.InputWindow, LargestOutput: d.LargestOutput, MostThinking: d.MostThinking}
	if r.Read, newest, err = readDays(d.Read, pages); err != nil {
		return r, newest, err
	}
	if d.InputWindow <= 0 || d.LargestOutput <= 0 {
		return r, newest, errors.New("it gives no input window or no largest output")
	}
	if max(d.InputWindow, d.LargestOutput, d.MostThinking) > maxCount {
		return r, newest, fmt.Errorf("it gives more tokens than the %d a count may be", maxCount)
	}
	if d.Thinking == nil {
		return r, newest, errors.New("it does not say whether the model thinks")
	}
	if r.Thinking = *d.Thinking; r.Thinking {
		if d.ThinkingInside == nil {
			return r, newest, errors.New("it does not say whether thinking counts inside the output limit")
		}
		if r.ThinkingOutside = !*d.ThinkingInside; r.ThinkingOutside && d.MostThinking <= 0 {
			return r, newest, errors.New("thinking does not count inside the output limit, and it gives no most")
		}
	}
	if r.short, err = d.Prices.read(); err != nil {
		return r, newest, err
	}
	if d.LongPrompt != nil {
		if r.longOver = d.LongPrompt.OverTokens; r.longOver < minLongPrompt {
			return r, newest, fmt.Errorf("its long-prompt price starts at %d tokens, below the %d a launch is held to", r.longOver, minLongPrompt)
		}
		if r.longOver >= d.InputWindow {
			return r, newest, fmt.Errorf("its long-prompt price starts over %d tokens, which no prompt in its window of %d is", r.longOver, d.InputWindow)
		}
		if r.long, err = d.LongPrompt.Prices.read(); err != nil {
			return r, newest, fmt.Errorf("long prompt: %w", err)
		}
	}
	if c := d.PriceChange; c != nil {
		if r.changes, err = time.Parse(time.DateOnly, c.Date); err != nil {
			return r, newest, errors.New("the day its price changes is not a date")
		}
		if r.newShort, err = c.Prices.read(); err != nil {
			return r, newest, fmt.Errorf("price change: %w", err)
		}
		if (c.LongPrompt == nil) != (d.LongPrompt == nil) {
			return r, newest, errors.New("its price change and its prices do not both give a long-prompt price")
		}
		if c.LongPrompt != nil {
			if r.newLong, err = c.LongPrompt.read(); err != nil {
				return r, newest, fmt.Errorf("price change, long prompt: %w", err)
			}
		}
	}
	return r, newest, d.checkByLocation()
}

// checkByLocation holds the entry to what it says the pricing page gives by
// location. The ledger does not choose a price by address, so where the page
// gives several, every tier of the entry holds at least the highest of each kind
// named for it.
func (d rateDoc) checkByLocation() error {
	l := d.ByLocation
	if l == nil || l.Several == nil {
		return errors.New("it does not say, in by_location, whether the page gives one price or several by location")
	}
	var long, change, changeLong *priceDoc
	if d.LongPrompt != nil {
		long = &d.LongPrompt.Prices
	}
	if c := d.PriceChange; c != nil {
		change, changeLong = &c.Prices, c.LongPrompt
	}
	for _, tier := range []struct {
		name  string
		held  *priceDoc
		named *listDoc
	}{{"prices", &d.Prices, l.Prices}, {"long_prompt_prices", long, l.LongPrompt},
		{"change_prices", change, l.Change}, {"change_long_prompt_prices", changeLong, l.ChangeLongPrompt}} {
		switch {
		case !*l.Several && tier.named != nil:
			return fmt.Errorf("by_location has several false, yet gives prices under %s", tier.name)
		case tier.held == nil && tier.named != nil:
			return fmt.Errorf("by_location gives prices under %s, and the entry has no prices of that tier", tier.name)
		case !*l.Several || tier.held == nil:
			continue
		}
		var named listDoc
		if tier.named != nil {
			named = *tier.named
		}
		for _, k := range []struct {
			kind, held string
			named      []string
		}{{"input", tier.held.Input, named.Input}, {"cached_input", tier.held.CachedInput, named.CachedInput},
			{"cache_write", tier.held.CacheWrite, named.CacheWrite}, {"output", tier.held.Output, named.Output}} {
			if k.held == "" {
				if len(k.named) > 0 {
					return fmt.Errorf("by_location names a %s price in %s, which the entry does not hold there", k.kind, tier.name)
				}
				continue
			}
			if len(k.named) < 2 {
				return fmt.Errorf("with several true, by_location gives fewer than two %s prices in %s", k.kind, tier.name)
			}
			held, err := readPrice(k.kind, k.held)
			if err != nil {
				return err
			}
			for _, text := range k.named {
				price, err := readPrice(k.kind, text)
				if err != nil {
					return fmt.Errorf("by_location, %s: %w", tier.name, err)
				}
				if held < price {
					return fmt.Errorf("its %s price in %s is %s, below the %s by_location names", k.kind, tier.name, k.held, text)
				}
			}
		}
	}
	return nil
}

// Days is how many days after Read the entry still prices.
func (r Rate) Days() int {
	if r.Preview {
		return previewDays
	}
	return fixedDays
}

// LastDay is the last UTC day the entry prices a call.
func (r Rate) LastDay() time.Time { return r.Read.AddDate(0, 0, r.Days()) }

// kind is how a message says what the entry's name is.
func (r Rate) kind() string {
	if r.Preview {
		return "a preview's"
	}
	return "a fixed version's"
}

// Unpriced is the refusal of a model no price can be trusted for: nothing is
// sent.
type Unpriced struct {
	Model string
	why   string
}

func (e *Unpriced) Error() string {
	return fmt.Sprintf("model %s cannot be priced: %s, so nothing is sent to it", layered.BoundKey(e.Model), e.why)
}

// Entry is model's entry, whatever its age, or why the table has none.
func (t *RateTable) Entry(model string) (r Rate, none string) {
	for _, r := range t.Rates {
		if r.Model == model {
			return r, ""
		}
	}
	if why, ok := t.none[model]; ok {
		return Rate{}, "abcd's rate table has no entry for it, since " + why
	}
	return Rate{}, "abcd's rate table has no entry for it"
}

// rate is model's entry as it stands on the day now is in.
func (t *RateTable) rate(model string, now time.Time) (Rate, error) {
	r, none := t.Entry(model)
	if none != "" {
		return Rate{}, &Unpriced{model, none}
	}
	if now.UTC().Truncate(24 * time.Hour).After(r.LastDay()) {
		return Rate{}, &Unpriced{model, fmt.Sprintf("its price was read on %s, and %s is trusted for %d days; an abcd with a newer rate table prices it",
			r.Read.Format(time.DateOnly), r.kind()+" price", r.Days())}
	}
	return r, nil
}

// rateTable is the table l prices from.
func (l *Ledger) rateTable() (*RateTable, error) {
	if l.rates != nil {
		return l.rates, nil
	}
	return ShippedRates()
}

// checkClock refuses a clock earlier than the day the rate table was read, which
// is a clock set wrong: every period and every age is worked out from it.
func (l *Ledger) checkClock(now time.Time) error {
	t, err := l.rateTable()
	if err != nil {
		return err
	}
	if now.Before(t.Read) {
		return fmt.Errorf("spend limit: the clock says %s, before %s, the day abcd's rate table was read, so nothing is started until the clock is right; ask the person to set it",
			now.UTC().Format(time.DateOnly), t.Read.Format(time.DateOnly))
	}
	return nil
}

// Rate is the entry a call on model is priced by. It refuses a model with none or
// one past its age (*Unpriced), a clock earlier than the table, and any price at
// all where a newer table has priced on this machine: an older abcd would price
// from figures a newer one has replaced. The newest reading priced with is kept
// with the ledger.
func (l *Ledger) Rate(model string) (Rate, error) {
	t, err := l.rateTable()
	if err != nil {
		return Rate{}, err
	}
	var r Rate
	err = l.locked(func(b *book) error {
		if err := l.checkClock(b.now); err != nil {
			return err
		}
		newest, err := readNewest(b.root)
		if err != nil {
			return err
		}
		if err := superseded(t, model, newest); err != nil {
			return err
		}
		if r, err = t.rate(model, b.now); err != nil || !newest.Before(t.Read) {
			return err
		}
		if err := fsutil.WriteFileAtomicInRoot(b.root, newestName, []byte(t.Read.Format(time.DateOnly)+"\n"), abcdhome.FileMode); err != nil {
			return fmt.Errorf("spend limit: %s could not be written, so nothing is priced: %v", shown(newestName), err)
		}
		return nil
	})
	if err != nil {
		return Rate{}, err
	}
	return r, nil
}

// Superseded is the refusal Rate gives every model where a table newer than l's
// has priced on this machine, nil where none has. It writes nothing.
func (l *Ledger) Superseded(model string) error {
	t, err := l.rateTable()
	if err != nil {
		return err
	}
	root, err := l.open(false)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("spend limit: %w", err)
	}
	defer root.Close()
	newest, err := readNewest(root)
	if err != nil {
		return err
	}
	return superseded(t, model, newest)
}

// superseded refuses t's prices where newest, the newest reading priced with
// here, is later than t's.
func superseded(t *RateTable, model string, newest time.Time) error {
	if !t.Read.Before(newest) {
		return nil
	}
	return &Unpriced{model, fmt.Sprintf("this abcd's rate table was read on %s, and one read on %s has priced on this machine (%s); update this abcd",
		t.Read.Format(time.DateOnly), newest.Format(time.DateOnly), shown(newestName))}
}

// readNewest is the newest reading any abcd has priced with here, zero for none.
func readNewest(root *os.Root) (time.Time, error) {
	raw, err := fsutil.ReadGuardedInRoot(root, newestName, 64)
	if errors.Is(err, os.ErrNotExist) {
		return time.Time{}, nil
	}
	if err == nil {
		// Held to a single name, as the ledger's other files are.
		var fi fs.FileInfo
		if fi, err = root.Lstat(newestName); err == nil {
			if err := soleName(fi, shown(newestName)); err != nil {
				return time.Time{}, err
			}
		}
	}
	if err == nil {
		var day time.Time
		if day, err = time.Parse(time.DateOnly, strings.TrimSpace(string(raw))); err == nil {
			return day, nil
		}
		err = errors.New("it does not hold a date")
	}
	return time.Time{}, fmt.Errorf("spend limit: %s could not be read (%v), so nothing is priced; it holds the day the newest rate table used here was read: ask the person to look at it", shown(newestName), err)
}

// prices are what a call with prompt tokens, priced at now, costs. An announced
// change counts from the day before it, each kind at the higher of the two, since
// the day it takes hold is not the same hour everywhere.
func (r Rate) prices(prompt int64, now time.Time) prices {
	p, next := r.short, r.newShort
	if r.longOver > 0 && prompt > r.longOver {
		p, next = r.long, r.newLong
	}
	if !r.changes.IsZero() && !now.Before(r.changes.AddDate(0, 0, -1)) {
		p = p.higher(next)
	}
	return p
}

// Reply is a finished call as it is priced.
type Reply struct {
	// Usage is what it reports. Its completion count holds the reasoning too.
	Usage modelapi.Usage
	// Other are tokens it reports of a kind the entry has no price for.
	Other int64
	// OutputLimit is the output limit the call's reservation counted, without any
	// thinking it counted beside that limit, which Cost adds itself.
	OutputLimit int64
	// Step is set for one step of a launch, and Gateway for a reply that did not
	// come from the provider's own address.
	Step, Gateway bool
}

// ErrUncounted is a reply whose counts cannot price it: its call is charged the
// whole of its reservation.
var ErrUncounted = errors.New("spend limit: the reply does not count what it cost, so its call is charged its whole reservation")

// Cost is what reply cost in micro-dollars, priced at now, a part of one counted
// as whole.
//
// The whole prompt sets the tier. Tokens reported as cached or as written to the
// cache take those prices and the rest the input price, or, where the reply does
// not say what was written, the highest price any input takes. Output and
// reasoning together are priced at no fewer tokens than a single call's total
// less its prompt. A model that thinks, in a reply that does not count its
// reasoning, is priced as if it had thought up to the limit, unless the provider
// itself gave the total, which then settles it.
func (r Rate) Cost(reply Reply, now time.Time) (int64, error) {
	u := reply.Usage
	total := u.TotalTokens
	if reply.Step {
		total = nil
	}
	if u.PromptTokens == nil || u.CompletionTokens == nil && total == nil {
		return 0, ErrUncounted
	}
	for _, n := range []*int{u.PromptTokens, u.CompletionTokens, total, u.CachedTokens, u.CacheWriteTokens, u.ReasoningTokens} {
		if n != nil && (*n < 0 || *n > maxCount) {
			return 0, ErrUncounted
		}
	}
	if reply.Other < 0 || reply.Other > maxCount || reply.OutputLimit < 0 || reply.OutputLimit > maxCount {
		return 0, ErrUncounted
	}
	count := func(n *int) int64 {
		if n == nil {
			return 0
		}
		return int64(*n)
	}
	cached, written := count(u.CachedTokens), count(u.CacheWriteTokens)
	prompt := max(count(u.PromptTokens), cached+written)
	p := r.prices(prompt, now)
	rest := p.input
	if u.CacheWriteTokens == nil {
		rest = max(p.input, p.cachedInput, p.cacheWrite)
	}
	out := max(count(u.CompletionTokens), count(u.ReasoningTokens))
	if total != nil {
		out = max(out, count(total)-count(u.PromptTokens))
	}
	if r.Thinking && u.ReasoningTokens == nil && (total == nil || reply.Gateway) {
		most := reply.OutputLimit
		if r.ThinkingOutside {
			most += r.MostThinking
		}
		out = max(out, most)
	}
	sum := new(big.Int)
	for _, part := range [][2]int64{{cached, p.cachedInput}, {written, p.cacheWrite}, {prompt - cached - written, rest}, {out, p.output}, {reply.Other, p.highest()}} {
		sum.Add(sum, new(big.Int).Mul(big.NewInt(part[0]), big.NewInt(part[1])))
	}
	whole, part := new(big.Int).QuoRem(sum, big.NewInt(1_000_000), new(big.Int))
	if part.Sign() > 0 {
		whole.Add(whole, big.NewInt(1))
	}
	return whole.Int64(), nil
}
