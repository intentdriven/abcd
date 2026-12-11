// Package settingsdir tells whether a change to a repository's committed
// .abcd/config.json is stricter (iss-2612111730242945, dcn-2612111730178396).
//
// Under facilitator.mode auto an agent may commit a settings change only when
// every change in it is stricter: a check turned on, a required reviewer
// added, a limit lowered. A change that loosens anything, touches a choice, or
// whose direction cannot be told stays the person's. Direction is known only
// for the keys this package names; every other key's change is of unknown
// direction, so the table can only ever hand a change back, never wave one
// through. Rulesets and GitHub's own settings are not judged here: they stay
// the person's.
package settingsdir

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"
)

// The directions a change is given.
const (
	Stricter = "stricter"
	Looser   = "looser"
	Unknown  = "unknown"
	Choice   = "choice"
)

// Change is one key whose value differs, with its direction and, for any
// direction but stricter, why it is the person's.
type Change struct {
	Key       string `json:"key"`
	Before    string `json:"before,omitempty"`
	After     string `json:"after,omitempty"`
	Direction string `json:"direction"`
	Why       string `json:"why,omitempty"`
}

// Result is every change, and whether all of them are stricter (true when
// there is none).
type Result struct {
	Changes  []Change `json:"changes"`
	Stricter bool     `json:"stricter"`
}

// ceilings are the keys whose lower number is the stricter.
var ceilings = []string{"load.preflights", "load.race_runs", "load.narrow_runs", "load.go_cache_limit_gib",
	"load.memory_floor_linux", "consistency.max_request_bytes"}

// checks are the keys whose true turns a check on.
var checks = []string{"outbound.forge", "outbound.hook", "outbound.declare_mentions"}

// requiredSets are the keys listing what is required, so a superset is the
// stricter.
var requiredSets = []string{"review.reviewers"}

// choiceSections are the sections and keys that hold a choice, never moved by
// an agent in either direction.
var choiceSections = []string{"facilitator", "oracle", "providers", "provider", "keys", "credentials", "dogfood", "trusted_roots", "github", "repo", "sessions"}

// Compare judges the change from before to after, each a .abcd/config.json's
// bytes; an empty side is an empty object. A side that is not one JSON
// object is an error.
func Compare(before, after []byte) (Result, error) {
	b, err := flatten(before)
	if err != nil {
		return Result{}, fmt.Errorf("the settings before the change: %w", err)
	}
	a, err := flatten(after)
	if err != nil {
		return Result{}, fmt.Errorf("the settings after the change: %w", err)
	}
	keys := map[string]bool{}
	for k := range b {
		keys[k] = true
	}
	for k := range a {
		keys[k] = true
	}
	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	res := Result{Stricter: true, Changes: []Change{}}
	for _, k := range sorted {
		bv, bok := b[k]
		av, aok := a[k]
		if bok && aok && reflect.DeepEqual(bv, av) {
			continue
		}
		c := judge(k, bv, bok, av, aok)
		c.Key, c.Before, c.After = k, show(bv, bok), show(av, aok)
		if c.Direction != Stricter {
			res.Stricter = false
		}
		res.Changes = append(res.Changes, c)
	}
	return res, nil
}

// judge gives one changed key its direction.
func judge(k string, bv any, bok bool, av any, aok bool) Change {
	head, _, _ := strings.Cut(k, ".")
	switch {
	case slices.Contains(choiceSections, head) || slices.Contains(choiceSections, k):
		return Change{Direction: Choice, Why: "a choice, not a limit: it is the person's in either direction"}
	case k == "load.memory_floor_macos":
		r := map[any]int{"warn": 0, "critical": 1}
		bi, bknown := r[bv]
		ai, aknown := r[av]
		return order(bok && aok && bknown && aknown, ai, bi, "the floor shuts later", "the floor is set or taken out, and what it was or will be cannot be told")
	case slices.Contains(ceilings, k):
		bn, bnum := bv.(float64)
		an, anum := av.(float64)
		return order(bok && aok && bnum && anum, int(an*1000), int(bn*1000), "the limit is raised", "the limit is set or taken out, and the default it falls to cannot be told")
	case slices.Contains(checks, k):
		on := func(v any, ok bool) bool { t, _ := v.(bool); return ok && t }
		if !on(bv, bok) && on(av, aok) {
			return Change{Direction: Stricter}
		}
		if on(bv, bok) && !on(av, aok) {
			return Change{Direction: Looser, Why: "the check is turned off"}
		}
		return Change{Direction: Unknown, Why: "the value is not true or false"}
	case slices.Contains(requiredSets, k):
		bs, bstr := stringList(bv, bok)
		as, astr := stringList(av, aok)
		if !bstr || !astr {
			return Change{Direction: Unknown, Why: "the value is not a list of names"}
		}
		for _, s := range bs {
			if !slices.Contains(as, s) {
				return Change{Direction: Looser, Why: "a required one is taken out: " + s}
			}
		}
		return Change{Direction: Stricter}
	}
	return Change{Direction: Unknown, Why: "abcd cannot tell whether this key's change is stricter"}
}

// order judges a change whose values have a rank, the lower the stricter.
func order(known bool, after, before int, looser, unknown string) Change {
	switch {
	case !known:
		return Change{Direction: Unknown, Why: unknown}
	case after <= before:
		return Change{Direction: Stricter}
	}
	return Change{Direction: Looser, Why: looser}
}

// stringList is a list of strings, an absent one empty.
func stringList(v any, ok bool) ([]string, bool) {
	if !ok {
		return nil, true
	}
	list, isList := v.([]any)
	if !isList {
		return nil, false
	}
	out := make([]string, 0, len(list))
	for _, e := range list {
		s, isStr := e.(string)
		if !isStr {
			return nil, false
		}
		out = append(out, s)
	}
	return out, true
}

// show is a value as a change names it, "" when absent.
func show(v any, ok bool) string {
	if !ok {
		return ""
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(raw)
}

// flatten reads one JSON object into its leaves, keyed by dotted path; a list
// is a leaf.
func flatten(data []byte) (map[string]any, error) {
	out := map[string]any{}
	if len(bytes.TrimSpace(data)) == 0 {
		return out, nil
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("not one JSON object: %w", err)
	}
	var walk func(prefix string, m map[string]any)
	walk = func(prefix string, m map[string]any) {
		for k, v := range m {
			key := k
			if prefix != "" {
				key = prefix + "." + k
			}
			if sub, ok := v.(map[string]any); ok && len(sub) > 0 {
				walk(key, sub)
				continue
			}
			out[key] = v
		}
	}
	walk("", root)
	return out, nil
}
