// Package settingsdir tells whether a change to a repository's committed
// .abcd/config.json is stricter (iss-2612111730242945, dcn-2612111730178396).
//
// Under facilitator.mode auto an agent may commit a settings change only when
// every change in it is stricter: a check turned on or a load limit lowered. A
// change that loosens anything, touches a choice (a route, a provider, a key,
// a reviewer's model class, the mode itself), or
// whose direction cannot be told stays the person's. Direction is known only
// for the keys this package names; every other key's change is of unknown
// direction, so the table can only ever hand a change back, never wave one
// through.
//
// Nothing here judges a ruleset or a GitHub setting. Changing one is the
// person's act, and so is `abcd ahoy remote apply`, with a single opening
// (dcn-2612251508296335): while facilitator.mode is auto, a repository whose
// committed rules, in the copy on origin's default branch, carry the person's
// grant lets a session tighten those settings by hand, and only tighten them.
// The person alone writes such a grant or widens it. A session may cut it back
// or delete it, and takes an edit it cannot judge as loosening.
package settingsdir

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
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

// ceilings are the keys whose lower number is the stricter. A limit whose
// lowering narrows what a check reads (consistency.max_request_bytes, which
// sends a larger document to unreviewed) is not one: its direction is
// unknown.
var ceilings = []string{"load.preflights", "load.race_runs", "load.narrow_runs", "load.go_cache_limit_gib",
	"load.memory_floor_linux"}

// checks are the keys whose true turns a check on.
var checks = []string{"outbound.forge", "outbound.hook", "outbound.declare_mentions"}

// choiceSections are the sections and keys that hold a choice, never moved by
// an agent in either direction. review is one: its reviewers are model
// classes, a route choice, and a list of them has no stricter end.
var choiceSections = []string{"facilitator", "oracle", "providers", "provider", "keys", "credentials", "dogfood", "trusted_roots", "github", "repo", "sessions", "review"}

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
		// A value is typed before it is ranked: a list or an object read from
		// the file is no level, and indexing a map with one would panic.
		r := map[string]float64{"warn": 0, "critical": 1}
		bs, bstr := bv.(string)
		as, astr := av.(string)
		bi, bknown := r[bs]
		ai, aknown := r[as]
		return order(bok && aok && bstr && astr && bknown && aknown, ai, bi, "the floor shuts later", "the floor is set or taken out, or a value is no level, so what it was or will be cannot be told")
	case slices.Contains(ceilings, k):
		// Every ceiling takes a whole number of one or more: a zero, a
		// negative or a fraction is no value the gate reads, so it is not
		// lower, and what the reader falls back to cannot be told from here.
		bn, bnum := bv.(float64)
		an, anum := av.(float64)
		if aok && anum && (an < 1 || an != math.Trunc(an)) {
			return Change{Direction: Unknown, Why: "the value is not a whole number of one or more, so what the reader makes of it cannot be told"}
		}
		return order(bok && aok && bnum && anum, an, bn, "the limit is raised", "the limit is set or taken out, and the default it falls to cannot be told")
	case slices.Contains(checks, k):
		on := func(v any, ok bool) bool { t, _ := v.(bool); return ok && t }
		if !on(bv, bok) && on(av, aok) {
			return Change{Direction: Stricter}
		}
		if on(bv, bok) && !on(av, aok) {
			return Change{Direction: Looser, Why: "the check is turned off"}
		}
		return Change{Direction: Unknown, Why: "the value is not true or false"}
	}
	return Change{Direction: Unknown, Why: "abcd cannot tell whether this key's change is stricter"}
}

// order judges a change whose values have a rank, the lower the stricter.
func order(known bool, after, before float64, looser, unknown string) Change {
	switch {
	case !known:
		return Change{Direction: Unknown, Why: unknown}
	case after <= before:
		return Change{Direction: Stricter}
	}
	return Change{Direction: Looser, Why: looser}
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
// is a leaf. A key named twice in one object is refused, as the loader
// refuses it. A key that holds a dot, or is empty, is refused: it would read
// as the path of another key, so {"outbound.forge": true} beside
// {"outbound": {"forge": false}} could hide a check turned off.
func flatten(data []byte) (map[string]any, error) {
	out := map[string]any{}
	if len(bytes.TrimSpace(data)) == 0 {
		return out, nil
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("not one JSON object: %w", err)
	}
	// The settings loader refuses a file naming a key twice
	// (layered.refuseDuplicateKeys), where encoding/json keeps the last one
	// silently: such a file will not load, so its change cannot be judged.
	if err := jsonstrict.NoDuplicateKeys(data); err != nil {
		return nil, fmt.Errorf("the file will not load: %w", err)
	}
	var walk func(prefix string, m map[string]any) error
	walk = func(prefix string, m map[string]any) error {
		for k, v := range m {
			if k == "" || strings.Contains(k, ".") {
				return fmt.Errorf("the key %q under %q is empty or holds a dot, so it cannot be told from another key's path", k, prefix)
			}
			key := k
			if prefix != "" {
				key = prefix + "." + k
			}
			if sub, ok := v.(map[string]any); ok && len(sub) > 0 {
				if err := walk(key, sub); err != nil {
					return err
				}
				continue
			}
			out[key] = v
		}
		return nil
	}
	if err := walk("", root); err != nil {
		return nil, err
	}
	return out, nil
}
