package oracle

// uses.go is what a configured provider is used for, in the words a setup
// asks them in: "What should <name> do?" (the Connect lab, ruling G of
// 2026-12-11). Each use is the routes it writes into the machine's
// ~/.abcd.noindex/config.json, as <provider>/<model>, through the same locked
// writer the provider block takes (editMachineOracle). Only a route a verb
// reads today is a use, and a use whose agents read files is offered only to
// a provider that holds no key, since ruling DR5 refuses them to one that
// does (admitAgent): pointing them there would only break the verb. A
// withdrawn use is offered to no provider, and stays listed so the routes it
// once wrote are still cleared.

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/layered"
)

// Use is one thing a provider can be set to do.
type Use struct {
	// Name is the word --use takes.
	Name string `json:"name"`
	// Label is the plain words the setup asks it in.
	Label string `json:"label"`
	// Note is the grey line under the label.
	Note string `json:"note"`
	// Roles are the oracle.roles entries it writes.
	Roles []string `json:"roles,omitempty"`
	// Judgements are the oracle.judgements entries it writes, each turned on.
	Judgements []string `json:"judgements,omitempty"`
	// Keyed is whether a provider that holds a key may take it (DR5).
	Keyed bool `json:"-"`
	// Withdrawn is why no provider is offered the use, "" when one may be.
	Withdrawn string `json:"-"`
}

// allUses is every use, in the order the setup offers them.
var allUses = []Use{
	{Name: "readings", Label: "cold readings", Note: "the design read by a fresh model",
		Roles: []string{"cold-reading-comparative", "cold-reading-detection", "cold-reading-entailment", "cold-reading-widening"}, Keyed: true},
	{Name: "audits", Label: "intent audits", Note: "shipped work against its promise", Roles: []string{"intent-auditor"},
		Withdrawn: "an intent audit's request does not carry the delivered code, so no provider is sent one"},
	{Name: "notes", Label: "release notes", Note: "the changelog for a cut", Roles: []string{"release-changelog-composer"}},
	{Name: "drain", Label: "the drain's checks", Note: "which issues it may fix alone", Judgements: []string{"eligibility-residual"}, Keyed: true},
}

// UsesFor returns the uses a provider may take: every one still offered for a
// provider that holds no key, the self-contained ones for one that does.
func UsesFor(keyed bool) []Use {
	var out []Use
	for _, u := range allUses {
		if u.Withdrawn == "" && (u.Keyed || !keyed) {
			out = append(out, u)
		}
	}
	return out
}

// UseNames returns the --use words, in order.
func UseNames() []string {
	var out []string
	for _, u := range UsesFor(false) {
		out = append(out, u.Name)
	}
	return out
}

// refuseWithdrawn refuses a --use word naming a withdrawn use, with its reason.
func refuseWithdrawn(name string) error {
	for _, u := range allUses {
		if u.Name == name && u.Withdrawn != "" {
			return fmt.Errorf("--use %s is not offered: %s; the uses are %s, or none", u.Name, u.Withdrawn, strings.Join(UseNames(), ", "))
		}
	}
	return nil
}

// ParseUses reads a --use list: comma-separated use names, or none alone.
// A name repeated is read once; the result keeps the offered order.
func ParseUses(list string) ([]string, error) {
	list = strings.TrimSpace(list)
	if list == "none" {
		return []string{}, nil
	}
	want := map[string]bool{}
	for _, w := range strings.Split(list, ",") {
		w = strings.TrimSpace(w)
		if err := refuseWithdrawn(w); err != nil {
			return nil, err
		}
		if !slices.Contains(UseNames(), w) {
			return nil, fmt.Errorf("--use %s is not one of %s, or none", layered.BoundKey(w), strings.Join(UseNames(), ", "))
		}
		want[w] = true
	}
	var out []string
	for _, n := range UseNames() {
		if want[n] {
			out = append(out, n)
		}
	}
	return out, nil
}

// UsesResult is what SetUses did.
type UsesResult struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	// Keyed is whether the provider holds a key, which rules out the uses
	// whose agents read files (DR5).
	Keyed bool     `json:"keyed"`
	Uses  []string `json:"uses"`
	// Routes are the entries written, each "<key> = <value>".
	Routes []string `json:"routes"`
	// Cleared are the entries removed, each a key: a use not chosen whose
	// route pointed at this provider.
	Cleared []string `json:"cleared"`
	Wrote   []string `json:"wrote"`
}

// SetUses points the routes of each use named at provider's first model and
// removes the routes of every other use that point at provider, a withdrawn
// use's among them, leaving a route to another provider alone. provider must
// be configured; a withdrawn use, or one its key rules out (DR5), is refused
// before anything is written. It makes no call and touches no key.
func SetUses(roots layered.Roots, provider string, names []string) (UsesResult, error) {
	cfg, err := LoadAPI(roots)
	if err != nil {
		return UsesResult{}, fmt.Errorf("%w; fix the configuration before changing a provider's uses", err)
	}
	p, ok := cfg.providers[provider]
	if !ok {
		return UsesResult{}, fmt.Errorf("oracle adapter: provider %s is not configured in %s, so it has no uses to change; set it up first",
			layered.BoundKey(provider), layered.Config.MachineOrigin())
	}
	offered := UsesFor(keyed(p))
	for _, n := range names {
		if err := refuseWithdrawn(n); err != nil {
			return UsesResult{}, fmt.Errorf("oracle adapter: %w", err)
		}
		if !slices.ContainsFunc(offered, func(u Use) bool { return u.Name == n }) {
			return UsesResult{}, fmt.Errorf("oracle adapter: provider %s holds a key, and %s reads files, which ruling DR5 keeps off a provider "+
				"that holds a key; the uses it can take are %s", provider, n, useNames(offered))
		}
	}
	model := p.Models[0]
	target := provider + "/" + model
	res := UsesResult{Provider: provider, Model: model, Keyed: keyed(p), Uses: append([]string{}, names...), Routes: []string{}, Cleared: []string{}}
	err = editMachineOracle(roots.Home, func(origin string, oracleObj, _ map[string]json.RawMessage) error {
		roles, err := routeTable(oracleObj, "roles", origin)
		if err != nil {
			return err
		}
		judgements, err := routeTable(oracleObj, "judgements", origin)
		if err != nil {
			return err
		}
		for _, u := range allUses {
			on := slices.Contains(names, u.Name)
			for _, t := range []struct {
				key   string
				table map[string]json.RawMessage
				names []string
			}{{rolesKey, roles, u.Roles}, {judgementsKey, judgements, u.Judgements}} {
				for _, n := range t.names {
					if on {
						t.table[n], _ = json.Marshal(target)
						res.Routes = append(res.Routes, t.key+"."+n+" = "+target)
						continue
					}
					var v string
					if json.Unmarshal(t.table[n], &v) == nil && routesTo(v, provider) {
						delete(t.table, n)
						res.Cleared = append(res.Cleared, t.key+"."+n)
					}
				}
			}
		}
		for k, t := range map[string]map[string]json.RawMessage{"roles": roles, "judgements": judgements} {
			if len(t) == 0 {
				delete(oracleObj, k)
				continue
			}
			if oracleObj[k], err = json.Marshal(t); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return UsesResult{}, err
	}
	res.Wrote = []string{layered.Config.MachineOrigin()}
	return res, nil
}

// routeTable is the oracle object's member key as a route table, empty when
// absent.
func routeTable(oracleObj map[string]json.RawMessage, key, origin string) (map[string]json.RawMessage, error) {
	t := map[string]json.RawMessage{}
	if v, ok := oracleObj[key]; ok {
		if err := json.Unmarshal(v, &t); err != nil || t == nil {
			return nil, fmt.Errorf("oracle adapter: %s: oracle.%s is not an object, so the uses were not written", origin, key)
		}
	}
	return t, nil
}

// routesTo reports whether a route's value points at provider, in its bare
// or shadow form.
func routesTo(value, provider string) bool {
	value, _ = routeValue(judgementsKey, value)
	p, _, ok := strings.Cut(value, "/")
	return ok && p == provider
}

// useNames is the names of us, comma-separated.
func useNames(us []Use) string {
	out := make([]string, len(us))
	for i, u := range us {
		out[i] = u.Name
	}
	return strings.Join(out, ", ")
}

// UsesOf returns the uses whose every route points at provider in cfg.
func (c *APIConfig) UsesOf(provider string) []string {
	var out []string
	for _, u := range allUses {
		all := len(u.Roles)+len(u.Judgements) > 0
		for _, r := range u.Roles {
			if t, ok := c.roles[r]; !ok || t.Provider != provider {
				all = false
			}
		}
		for _, j := range u.Judgements {
			if t, ok := c.judgements[j]; !ok || t.Provider != provider {
				all = false
			}
		}
		if all {
			out = append(out, u.Name)
		}
	}
	return out
}

// KeyUsedBy names a configured provider whose block reads the credential
// keyName, "" when none does (or the configuration cannot be read). A setup
// never reuses a saved key another provider's block relies on.
func KeyUsedBy(roots layered.Roots, keyName string) string {
	cfg, err := LoadAPI(roots)
	if err != nil {
		return ""
	}
	names := make([]string, 0, len(cfg.providers))
	for n := range cfg.providers {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		if cfg.providers[n].Key == keyName {
			return n
		}
	}
	return ""
}

// UndoConnect removes the provider block a setup in this run wrote, and the
// routes this run's uses step wrote (routes, each "<key> = <value>" as
// UsesResult.Routes gives them), so the person can go back past the
// verification and change an answer: the next verification writes the
// block again. A route the run did not write stays, even one that points
// at the provider, and so does a route it wrote that now points elsewhere.
// The key the setup kept stays where it is, and the same value is no change
// the next time. The provider's entry of spending goes back, in the same write,
// to limitsBefore, as the run found it (ConnectResult.LimitsBefore), nil for
// none. A provider that is not configured is no change.
func UndoConnect(roots layered.Roots, provider string, routes []string, limitsBefore json.RawMessage) error {
	return editMachineOracle(roots.Home, func(origin string, oracleObj, spending map[string]json.RawMessage) error {
		api := map[string]json.RawMessage{}
		if v, ok := oracleObj["api"]; ok {
			if err := json.Unmarshal(v, &api); err != nil || api == nil {
				return fmt.Errorf("oracle adapter: %s: oracle.api is not an object, so the provider block was not removed", origin)
			}
		}
		if _, configured := api[provider]; configured {
			if delete(spending, provider); limitsBefore != nil {
				spending[provider] = limitsBefore
			}
		}
		delete(api, provider)
		var err error
		if len(api) == 0 {
			delete(oracleObj, "api")
		} else if oracleObj["api"], err = json.Marshal(api); err != nil {
			return err
		}
		for _, k := range []string{"roles", "judgements"} {
			t, err := routeTable(oracleObj, k, origin)
			if err != nil {
				return err
			}
			prefix := "oracle." + k + "."
			for _, r := range routes {
				key, _, ok := strings.Cut(r, " = ")
				if !ok || !strings.HasPrefix(key, prefix) {
					continue
				}
				n := strings.TrimPrefix(key, prefix)
				var v string
				if json.Unmarshal(t[n], &v) == nil && routesTo(v, provider) {
					delete(t, n)
				}
			}
			if len(t) == 0 {
				delete(oracleObj, k)
			} else if oracleObj[k], err = json.Marshal(t); err != nil {
				return err
			}
		}
		return nil
	})
}
