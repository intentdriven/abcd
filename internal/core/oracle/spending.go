package oracle

// spending.go is the person's spending figures: a top-level spending block of
// the machine's configuration, keyed by the provider block's name
// (itd-2612232132490271). It is read from the person's own file alone, and one in
// a repository's configuration refuses the read.
//
// The figures stand outside the provider block because an abcd admits only the
// members it knows there: a figure inside it makes every older abcd on the
// machine refuse the whole provider configuration, while one that does not know
// spending passes over it (iss-2612232204479969). A weekly figure still in the
// provider block is read too, the lower of the two applying, and every write of
// the weekly figure takes that one out.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/intentdriven/abcd/internal/core/layered"
)

const (
	// spendingKey is the block of the machine's configuration that holds the
	// spending figures.
	spendingKey = "spending"
	// The figures of one provider block, in US dollars: what it may spend in a
	// UTC day, a UTC week (WeeklyLimitKey) and a UTC month, and what one run may.
	DailyLimitKey   = "daily_limit_usd"
	MonthlyLimitKey = "monthly_limit_usd"
	RunLimitKey     = "run_limit_usd"
	// maxLimitUSD bounds a typed figure, so a typo cannot make a limit that
	// never bites.
	maxLimitUSD = 100000.0
)

// limitKeys are the figures an entry of spending may hold.
var limitKeys = []string{DailyLimitKey, WeeklyLimitKey, MonthlyLimitKey, RunLimitKey}

// LimitFigures are figures to write for one provider, by key: an amount in US
// dollars, or nil to take the figure out. A key that is absent is left as it is.
type LimitFigures map[string]*float64

// Any reports whether f sets a figure, rather than only taking figures out.
func (f LimitFigures) Any() bool {
	for _, usd := range f {
		if usd != nil {
			return true
		}
	}
	return false
}

// LimitsEntry is where the figures under name are kept, as a message names it.
func LimitsEntry(name string) string { return spendingKey + "." + layered.BoundKey(name) }

// LimitSetting is where provider's figure key is kept, as a message names it.
func LimitSetting(provider, key string) string { return spendingKey + "." + provider + "." + key }

// UnusableLimit is a figure in the person's file that cannot be used. It does not
// fail the read: it stands in the figure's place, so what would be held to the
// figure is refused and nothing else is.
type UnusableLimit struct {
	Setting string `json:"setting"`
	Why     string `json:"why"`
	// ByHand is set where abcd has no command that puts it right: the person takes
	// what Setting names out of the file.
	ByHand bool `json:"-"`
}

func (u *UnusableLimit) Error() string {
	return u.Setting + " in " + layered.Config.MachineOrigin() + " cannot be used: " + u.Why
}

// LimitUSD is the figure key in force on p, nil where the person set none, and an
// *UnusableLimit where one stands that cannot be used.
func (p Provider) LimitUSD(key string) (*float64, error) {
	if u, bad := p.UnusableLimits[key]; bad {
		return nil, &u
	}
	switch key {
	case DailyLimitKey:
		return p.DailyLimitUSD, nil
	case MonthlyLimitKey:
		return p.MonthlyLimitUSD, nil
	case RunLimitKey:
		return p.RunLimitUSD, nil
	}
	return p.WeeklyLimitUSD, nil
}

// unusable marks the figure key as standing and not usable. The week's is worked
// out from two places, so the other place's figure goes too.
func (p *Provider) unusable(key string, u UnusableLimit) {
	if p.UnusableLimits == nil {
		p.UnusableLimits = map[string]UnusableLimit{}
	}
	p.UnusableLimits[key] = u
	if key == WeeklyLimitKey {
		p.WeeklyLimitUSD = nil
	}
}

// byHand is setting where abcd has no command that puts it right: why it cannot be
// used, and what the person takes out of the file.
func byHand(setting, why string) *UnusableLimit {
	return &UnusableLimit{Setting: setting, Why: why + "; take " + setting + " out of " + layered.Config.MachineOrigin() + " by hand", ByHand: true}
}

// LimitsByHand is why p's entry of spending cannot be used at all, nil where each
// of its figures can be set again with its own flag.
func (p Provider) LimitsByHand() *UnusableLimit {
	for _, key := range limitKeys {
		if u := p.UnusableLimits[key]; u.ByHand {
			return &u
		}
	}
	return nil
}

// Metered reports whether a call through p can cost money: a block that names no
// key is a server that takes none, unless it is a Vertex block.
func (p Provider) Metered() bool { return p.Key != "" || p.Kind() == KindVertex }

// checkLimit is why usd is no limit, "" where it is one.
func checkLimit(usd float64) string {
	if math.IsNaN(usd) || usd <= 0 || usd > maxLimitUSD {
		return fmt.Sprintf("it is %v, and a limit is a positive amount in US dollars, at most %v", usd, maxLimitUSD)
	}
	return ""
}

// readLimit reads one figure: nil where there is none, or why it cannot be used.
func readLimit(raw json.RawMessage) (usd *float64, why string) {
	if len(raw) == 0 {
		return nil, ""
	}
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil || bytes.Equal(raw, []byte("null")) {
		return nil, "it is not a number of US dollars"
	}
	if why := checkLimit(v); why != "" {
		return nil, why
	}
	return &v, ""
}

// readSpending reads the spending block into the providers it names.
func (c *APIConfig) readSpending(s *layered.Stack) error {
	found, err := s.Lookup(spendingKey)
	if err != nil {
		return fmt.Errorf("oracle adapter: %w", err)
	}
	for _, fd := range found {
		if fd.Layer == layered.Repo {
			return fmt.Errorf("oracle adapter: %s (repo layer): %s is refused in a repository's configuration: "+
				"what a provider may spend is the person's own choice, so only this machine's %s sets it",
				fd.Origin, spendingKey, layered.Config.MachineOrigin())
		}
	}
	names, err := s.Members(layered.Machine, spendingKey)
	if err != nil {
		return fmt.Errorf("oracle adapter: %w", err)
	}
	// Every name is one the block may hold, so this refuses only a block nobody
	// would read: spelt in another case, or as one dotted key.
	if err := s.Claim(spendingKey, names...); err != nil {
		return fmt.Errorf("oracle adapter: %w", err)
	}
	entries := map[string]json.RawMessage{}
	for _, fd := range found {
		if fd.Layer == layered.Machine {
			if err := json.Unmarshal(fd.Raw, &entries); err != nil {
				return fmt.Errorf("oracle adapter: %s (machine layer): %s is not an object", fd.Origin, spendingKey)
			}
		}
	}
	c.spending = entries
	for name, p := range c.providers {
		if raw, ok := entries[name]; ok {
			p.readEntry(raw)
			c.providers[name] = p
		}
	}
	return nil
}

// entryMembers is the entry of spending called name by its members, or why none of
// it can be used: it is no object, or it holds a member abcd does not know, which
// could be any figure misspelt.
func entryMembers(name string, raw json.RawMessage) (map[string]json.RawMessage, *UnusableLimit) {
	at := spendingKey + "." + layered.BoundKey(name)
	var entry map[string]json.RawMessage
	if err := json.Unmarshal(raw, &entry); err != nil || entry == nil {
		return nil, byHand(at, "it is not an object of figures")
	}
	var unknown []string
	for k := range entry {
		if !slices.Contains(limitKeys, k) {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, byHand(at+"."+layered.BoundKey(unknown[0]), "abcd knows no such figure; an entry takes "+strings.Join(limitKeys, ", "))
	}
	return entry, nil
}

// readEntry reads p's entry of spending. One that cannot be read leaves none of its
// figures usable.
func (p *Provider) readEntry(raw json.RawMessage) {
	entry, bad := entryMembers(p.Name, raw)
	if bad != nil {
		for _, key := range limitKeys {
			p.unusable(key, *bad)
		}
		return
	}
	for _, key := range limitKeys {
		usd, why := readLimit(entry[key])
		if why != "" {
			p.unusable(key, UnusableLimit{Setting: LimitSetting(p.Name, key), Why: why})
			continue
		}
		switch key {
		case DailyLimitKey:
			p.DailyLimitUSD = usd
		case MonthlyLimitKey:
			p.MonthlyLimitUSD = usd
		case RunLimitKey:
			p.RunLimitUSD = usd
		case WeeklyLimitKey:
			// The provider block's own figure is read already. The lower of
			// the two holds, and neither where that one cannot be used.
			_, bad := p.UnusableLimits[key]
			if usd != nil && !bad && (p.WeeklyLimitUSD == nil || *usd < *p.WeeklyLimitUSD) {
				p.WeeklyLimitUSD = usd
			}
		}
	}
}

// KeptLimits is what stands in spending under p's name: p with those figures, as it
// would have them once it is set up, and the entry as the file holds it, nil where
// there is none.
func (c *APIConfig) KeptLimits(p Provider) (Provider, json.RawMessage) {
	raw, ok := c.spending[p.Name]
	if ok {
		p.readEntry(raw)
	}
	return p, raw
}

// agreedLimits refuses the setup of a new provider called name where stands, the
// entry of spending under that name, is not agreed, the entry the person was shown
// and agreed to; nil is no entry. One that cannot be read holds nothing to agree to.
func agreedLimits(origin, name string, stands, agreed json.RawMessage) error {
	if stands != nil {
		if _, bad := entryMembers(name, stands); bad != nil {
			return fmt.Errorf("oracle adapter: %w", bad)
		}
	}
	switch {
	case sameEntry(stands, agreed):
		return nil
	case stands == nil:
		return fmt.Errorf("oracle adapter: %s.%s, the limits agreed to, is no longer in %s; run the setup again", spendingKey, name, origin)
	}
	return fmt.Errorf("oracle adapter: %s.%s in %s holds limits already, and a new provider does not take them over unseen; "+
		"at a terminal, run the setup and say yes to them, give them to the provider they are for with `abcd ahoy connect %s --limits-to <provider>`, "+
		"or take them out with `abcd ahoy connect %s --clear-limits`", spendingKey, name, origin, name, name)
}

// sameEntry reports whether a and b are one entry, however each is spaced; nil is
// no entry.
func sameEntry(a, b json.RawMessage) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	var x, y bytes.Buffer
	return json.Compact(&x, a) == nil && json.Compact(&y, b) == nil && bytes.Equal(x.Bytes(), y.Bytes())
}

// errNothingToWrite ends an edit of the machine's configuration that would leave
// it as it is, so nothing is written.
var errNothingToWrite = errors.New("nothing to write")

// SetLimits writes figures as provider's spending figures and reports whether the
// file changed. The provider must be configured, and a figure that is not a
// positive amount in US dollars is refused before anything is written. A write
// that names the weekly figure takes one still in the provider block out, in the
// same write; one that would leave both places as they are writes nothing.
func SetLimits(roots layered.Roots, provider string, figures LimitFigures) (changed bool, err error) {
	if err := figures.check(); err != nil {
		return false, fmt.Errorf("oracle adapter: provider %s: %w; nothing was written", provider, err)
	}
	cfg, err := LoadAPI(roots)
	if err != nil {
		return false, fmt.Errorf("%w; fix the configuration before changing a provider's limits", err)
	}
	if _, ok := cfg.providers[provider]; !ok {
		return false, fmt.Errorf("oracle adapter: provider %s is not configured in %s, so it has no limit to change; set it up first",
			layered.BoundKey(provider), layered.Config.MachineOrigin())
	}
	err = editMachineOracle(roots.Home, func(origin string, oracleObj, spending map[string]json.RawMessage) error {
		wrote, err := figures.write(origin, provider, oracleObj, spending)
		if err != nil {
			return err
		}
		if !wrote {
			return errNothingToWrite
		}
		changed = true
		return nil
	})
	return changed && err == nil, err
}

// check refuses a figure that is no limit.
func (f LimitFigures) check() error {
	for _, key := range limitKeys {
		if usd := f[key]; usd != nil {
			if why := checkLimit(*usd); why != "" {
				return fmt.Errorf("%s cannot be used: %s", key, why)
			}
		}
	}
	return nil
}

// write puts f into provider's entry of spending, an entry left empty taken out,
// and takes the weekly figure out of the provider block where f names it. It
// reports whether either place changed. A provider the file no longer configures
// takes no figure, and an entry that cannot be read is left as it is: both refuse.
func (f LimitFigures) write(origin, provider string, oracleObj, spending map[string]json.RawMessage) (changed bool, err error) {
	if len(f) == 0 {
		return false, nil
	}
	api, err := apiBlocks(origin, oracleObj)
	if err != nil {
		return false, err
	}
	if _, stands := api[provider]; !stands {
		return false, fmt.Errorf("oracle adapter: provider %s is not configured in %s, so the limit was not written", provider, origin)
	}
	entry := map[string]json.RawMessage{}
	if raw, ok := spending[provider]; ok {
		var bad *UnusableLimit
		if entry, bad = entryMembers(provider, raw); bad != nil {
			return false, fmt.Errorf("oracle adapter: %w; nothing was written", bad)
		}
	}
	if _, weekly := f[WeeklyLimitKey]; weekly {
		if changed, err = takeOutOldWeek(origin, provider, oracleObj, api); err != nil {
			return false, err
		}
	}
	for key, usd := range f {
		held, why := readLimit(entry[key])
		_, stands := entry[key]
		switch {
		case usd == nil && !stands:
			continue
		case usd == nil:
			delete(entry, key)
		case why == "" && held != nil && *held == *usd:
			continue
		default:
			if entry[key], err = json.Marshal(*usd); err != nil {
				return false, err
			}
		}
		changed = true
	}
	if len(entry) == 0 {
		delete(spending, provider)
		return changed, nil
	}
	spending[provider], err = json.Marshal(entry)
	return changed, err
}

// apiBlocks is oracle.api of the file being edited.
func apiBlocks(origin string, oracleObj map[string]json.RawMessage) (map[string]json.RawMessage, error) {
	api := map[string]json.RawMessage{}
	if v, ok := oracleObj["api"]; ok {
		if err := json.Unmarshal(v, &api); err != nil || api == nil {
			return nil, fmt.Errorf("oracle adapter: %s: %s is not an object, so nothing was written", origin, apiKey)
		}
	}
	return api, nil
}

// takeOutOldWeek takes the weekly figure out of provider's own block in api, which
// is oracleObj's, reporting whether one stood there.
func takeOutOldWeek(origin, provider string, oracleObj, api map[string]json.RawMessage) (changed bool, err error) {
	block := map[string]json.RawMessage{}
	if err := json.Unmarshal(api[provider], &block); err != nil || block == nil {
		return false, fmt.Errorf("oracle adapter: %s: %s.%s is not an object, so the limit was not written", origin, apiKey, provider)
	}
	if _, stands := block[WeeklyLimitKey]; !stands {
		return false, nil
	}
	delete(block, WeeklyLimitKey)
	if api[provider], err = json.Marshal(block); err != nil {
		return false, err
	}
	oracleObj["api"], err = json.Marshal(api)
	return true, err
}

// MoveLimits gives the entry of spending called from, which names no provider
// block, to provider. A provider that has figures of its own keeps them: the move
// is refused, naming both.
func MoveLimits(roots layered.Roots, from, provider string) error {
	return editStrayLimits(roots, from, func(cfg *APIConfig, origin string, api, spending map[string]json.RawMessage) error {
		raw, ok := api[provider]
		p, read := cfg.providers[provider]
		if !ok || !read {
			return fmt.Errorf("oracle adapter: provider %s is not configured in %s, so it takes no limits; nothing was moved", layered.BoundKey(provider), origin)
		}
		if !p.Metered() {
			return fmt.Errorf("oracle adapter: provider %s names no key, so it spends nothing and takes no limits; nothing was moved", provider)
		}
		block := map[string]json.RawMessage{}
		if err := json.Unmarshal(raw, &block); err != nil {
			return fmt.Errorf("oracle adapter: %s: %s.%s is not an object, so nothing was moved", origin, apiKey, provider)
		}
		_, week := block[WeeklyLimitKey]
		if _, entry := spending[provider]; entry || week {
			return fmt.Errorf("oracle adapter: %s has limits of its own in %s, so those kept under %s were not moved onto it, and both stay as they are; "+
				"set %s's figures as you want them, then take %s out with `abcd ahoy connect %s --clear-limits`",
				provider, origin, layered.BoundKey(from), provider, layered.BoundKey(from), layered.BoundKey(from))
		}
		if _, bad := entryMembers(from, spending[from]); bad != nil {
			return fmt.Errorf("oracle adapter: %w; nothing was moved", bad)
		}
		spending[provider] = spending[from]
		delete(spending, from)
		return nil
	})
}

// ClearLimits takes the entry of spending called name, which names no provider
// block, out.
func ClearLimits(roots layered.Roots, name string) error {
	return editStrayLimits(roots, name, func(_ *APIConfig, _ string, _, spending map[string]json.RawMessage) error {
		delete(spending, name)
		return nil
	})
}

// editStrayLimits runs edit on the figures under name, which must be an entry of
// spending that names no provider block: a configured provider's figures are
// changed one by one.
func editStrayLimits(roots layered.Roots, name string, edit func(cfg *APIConfig, origin string, api, spending map[string]json.RawMessage) error) error {
	cfg, err := LoadAPI(roots)
	if err != nil {
		return fmt.Errorf("%w; fix the configuration before changing its limits", err)
	}
	return editMachineOracle(roots.Home, func(origin string, oracleObj, spending map[string]json.RawMessage) error {
		api, err := apiBlocks(origin, oracleObj)
		if err != nil {
			return err
		}
		if _, configured := api[name]; configured {
			return fmt.Errorf("oracle adapter: %s is a configured provider, so its limits are neither moved nor taken out whole; "+
				"change a figure with its own flag, where default clears it", layered.BoundKey(name))
		}
		if _, stands := spending[name]; !stands {
			return fmt.Errorf("oracle adapter: %s keeps no limits under %s, so nothing was changed", origin, layered.BoundKey(name))
		}
		return edit(cfg, origin, api, spending)
	})
}
