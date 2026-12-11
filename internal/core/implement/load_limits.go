package implement

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/machineload"
	refcode "github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// A machine limit's run-time effective value (iss-2612111730242945,
// dcn-2612111730178396). The load gate's limits are the person's own machine
// settings, read from ~/.abcd.noindex/config.json, which no agent writes. An
// agent may still move a limit at run time in the safer direction only: a
// ceiling (load.preflights, load.race_runs, load.narrow_runs) lower, a floor
// (load.memory_floor_macos, load.memory_floor_linux) so it shuts sooner, and
// back up to the person's value, never past it.
//
// The value lives in abcd's run state, RunLimitsFileRel under abcd's home,
// owner-only and written atomically, never in the person's file. Every reader
// of a limit takes the safer of the two (PreflightSlots, RaceRuns, narrowRuns,
// memoryFloorAt), so a value written past the person's by any means, a file
// tool's included, is never read past it, and a run state that cannot be read
// is read past as absent: the person's value applies, which is never looser.
//
// A choice, as opposed to a limit, is never movable: providers, keys, oracle
// routes, facilitator.mode, dogfood and trusted roots (runChoiceKeys).

// RunLimitsFileRel is the run state's path below abcd's home.
const RunLimitsFileRel = "run/limits.json"

// maxRunLimitsBytes caps the run state.
const maxRunLimitsBytes = 4 << 10

// runLimitsSchema is the run state's schema_version.
const runLimitsSchema = 1

// runLimitsDoc is the run state on disk: each limit's effective value as
// text, keyed by the configuration key it moves.
type runLimitsDoc struct {
	SchemaVersion int               `json:"schema_version"`
	Limits        map[string]string `json:"limits"`
}

// runLimitSpec is one movable limit: rank orders its values, the lower the
// safer, and person reads the person's value as text with its rank.
type runLimitSpec struct {
	key    string
	what   string
	rank   func(v string) (int, error)
	person func(getenv func(string) string, home string) (string, int, error)
}

// countRank is the rank of a whole number of one or more: itself.
func countRank(v string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < 1 {
		return 0, errors.New("want a whole number of one or more")
	}
	return n, nil
}

// levelRank is the rank of a macOS pressure level the floor takes: warn
// shuts sooner than critical, so it is the safer.
func levelRank(v string) (int, error) {
	switch v = strings.TrimSpace(v); v {
	case machineload.MemoryWarn, machineload.MemoryCritical:
		return machineload.MemoryLevelRank(v), nil
	}
	return 0, fmt.Errorf("want %q or %q", machineload.MemoryWarn, machineload.MemoryCritical)
}

// pctRank is the rank of a Linux stall percentage: a lower one shuts sooner.
func pctRank(v string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < 1 || n > 100 {
		return 0, errors.New("want a whole percentage from 1 to 100")
	}
	return n, nil
}

// runLimitSpecs are the movable limits, in the listing's order.
var runLimitSpecs = []runLimitSpec{
	{key: PreflightSlotsKey, what: "a ceiling: lower is safer", rank: countRank,
		person: func(getenv func(string) string, home string) (string, int, error) {
			n, _, _, err := personPreflightSlots(getenv, home)
			return strconv.Itoa(n), n, err
		}},
	{key: RaceRunsKey, what: "a ceiling: lower is safer", rank: countRank,
		person: func(getenv func(string) string, home string) (string, int, error) {
			n, _, err := personRaceRuns(getenv, home)
			return strconv.Itoa(n), n, err
		}},
	{key: NarrowRunsKey, what: "a ceiling: lower is safer", rank: countRank,
		person: func(_ func(string) string, home string) (string, int, error) {
			n, _, err := personNarrowRuns(home)
			n = narrowLimit(n, 0)
			return strconv.Itoa(n), n, err
		}},
	{key: MemoryFloorMacOSKey, what: "a floor: warn shuts sooner than critical", rank: levelRank,
		person: func(_ func(string) string, home string) (string, int, error) {
			f, _, err := personMemoryFloor(home, "")
			return f.Level, machineload.MemoryLevelRank(f.Level), err
		}},
	{key: MemoryFloorLinuxKey, what: "a floor: a lower percentage shuts sooner", rank: pctRank,
		person: func(_ func(string) string, home string) (string, int, error) {
			f, _, err := personMemoryFloor(home, "")
			return strconv.Itoa(f.StallPct), f.StallPct, err
		}},
}

// runChoiceKeys are settings that are a choice, never a limit, so no agent
// moves them at run time, matched as a key or the section it opens.
var runChoiceKeys = []string{"facilitator", "oracle", "providers", "provider", "keys", "credentials", "dogfood", "trusted_roots", "trusted-roots"}

// runDeferredKeys are limits the ruling names that this verb does not move
// yet, with the reason the refusal gives.
var runDeferredKeys = map[string]string{
	"matrix.spend_cap": "the spending cap is a limit, but its run-time value is not built yet, so it stays the person's own figure",
}

// RunLimitError is a refusal of a run limit's move; nothing was written.
type RunLimitError struct{ Reason, Remedy string }

func (e *RunLimitError) Error() string { return e.Reason + "; " + e.Remedy }

func runLimitRefusal(reason, remedy string) error {
	return &RunLimitError{Reason: reason, Remedy: remedy}
}

// RunLimitRequest moves one limit's effective value: Value, or back to the
// person's own with Reset. Home is the person's home directory; Getenv reads
// the environment the gate reads (nil is os.Getenv).
type RunLimitRequest struct {
	Home   string
	Getenv func(string) string
	Key    string
	Value  string
	Reset  bool
}

// RunLimitView is one limit as the gate reads it: the person's value, the
// run's when one is set, and the value that applies.
type RunLimitView struct {
	Key       string `json:"key"`
	What      string `json:"what"`
	Person    string `json:"person"`
	Effective string `json:"effective,omitempty"`
	Applies   string `json:"applies"`
}

// RunLimitResult is a move made: the limit as it now reads, and the file.
type RunLimitResult struct {
	RunLimitView
	Reset bool   `json:"reset,omitempty"`
	File  string `json:"file"`
}

func specFor(key string) (runLimitSpec, bool) {
	for _, s := range runLimitSpecs {
		if s.key == key {
			return s, true
		}
	}
	return runLimitSpec{}, false
}

// isChoice reports whether key is a choice or lies under one.
func isChoice(key string) bool {
	head, _, _ := strings.Cut(key, ".")
	return slices.Contains(runChoiceKeys, key) || slices.Contains(runChoiceKeys, head)
}

// readRunLimits reads the run state under home: absent is empty; one that is
// not a regular file this account owns that no one else can write, within
// its cap, or that does not parse, is an error.
func readRunLimits(home string) (map[string]string, error) {
	raw, why, err := fsutil.ReadHomeDeclaration(home, abcdhome.Rel(RunLimitsFileRel), maxRunLimitsBytes)
	switch why {
	case fsutil.DeclarationOK:
	case fsutil.DeclarationAbsent:
		if err == nil || errors.Is(err, fs.ErrNotExist) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("%s cannot be read: %v", abcdhome.Display(RunLimitsFileRel), err)
	default:
		return nil, fmt.Errorf("%s is refused: it must be a regular file this account owns that no one else can write, within %d bytes (%v)",
			abcdhome.Display(RunLimitsFileRel), maxRunLimitsBytes, err)
	}
	var doc runLimitsDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s does not parse: %v", abcdhome.Display(RunLimitsFileRel), err)
	}
	if doc.Limits == nil {
		doc.Limits = map[string]string{}
	}
	return doc.Limits, nil
}

// runValue is the run's effective value of key under home, if one is set and
// the run state can be read. A run state that cannot be read sets nothing:
// the person's value applies.
func runValue(home, key string) (string, bool) {
	if home == "" {
		return "", false
	}
	limits, err := readRunLimits(home)
	if err != nil {
		return "", false
	}
	v, ok := limits[key]
	return strings.TrimSpace(v), ok
}

// runCeiling is the run's effective value of key as a whole number of one or
// more, if one is set.
func runCeiling(home, key string) (int, bool) {
	v, ok := runValue(home, key)
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return 0, false
	}
	return n, true
}

// view is spec's limit as it reads under home.
func (s runLimitSpec) view(getenv func(string) string, home string, limits map[string]string) (RunLimitView, error) {
	pv, pr, err := s.person(getenv, home)
	if err != nil {
		return RunLimitView{}, err
	}
	v := RunLimitView{Key: s.key, What: s.what, Person: pv, Applies: pv}
	if eff, ok := limits[s.key]; ok {
		v.Effective = eff
		if r, err := s.rank(eff); err == nil && r < pr {
			v.Applies = eff
		}
	}
	return v, nil
}

// RunLimits lists every movable limit as the gate reads it for the account
// whose home is home.
func RunLimits(getenv func(string) string, home string) ([]RunLimitView, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	limits, err := readRunLimits(home)
	if err != nil {
		return nil, err
	}
	var out []RunLimitView
	for _, s := range runLimitSpecs {
		v, err := s.view(getenv, home, limits)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// SetRunLimit moves one limit's effective value, or resets it. It refuses,
// writing nothing, a key that is a choice or not a movable limit
// (implement/limit-not-movable), and a value past the person's own or outside
// the key's values (implement/limit-past-person).
func SetRunLimit(req RunLimitRequest) (RunLimitResult, error) {
	getenv := req.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	key := strings.TrimSpace(req.Key)
	spec, ok := specFor(key)
	switch {
	case isChoice(key):
		return RunLimitResult{}, refcode.Wrap(refcode.ImplementLimitNotMovable, runLimitRefusal(key+" is a choice, not a limit, and a choice is the person's: no agent moves it at run time; nothing was written",
			"say which value you believe fits and why, and leave it to the person"))
	case runDeferredKeys[key] != "":
		return RunLimitResult{}, refcode.Wrap(refcode.ImplementLimitNotMovable, runLimitRefusal(runDeferredKeys[key]+"; nothing was written",
			"leave it to the person"))
	case !ok:
		return RunLimitResult{}, refcode.Wrap(refcode.ImplementLimitNotMovable, runLimitRefusal(fmt.Sprintf("%q is not a limit abcd moves at run time; nothing was written", key),
			"name one of "+strings.Join(runLimitKeys(), ", ")))
	}
	limits, err := readRunLimits(req.Home)
	if err != nil {
		return RunLimitResult{}, err
	}
	if req.Reset {
		delete(limits, key)
	} else {
		value := strings.TrimSpace(req.Value)
		r, err := spec.rank(value)
		if err != nil {
			return RunLimitResult{}, refcode.Wrap(refcode.ImplementLimitPastPerson, runLimitRefusal(fmt.Sprintf("%s takes no %q: %v; nothing was written", key, value, err), "name a value in the safer direction ("+spec.what+")"))
		}
		pv, pr, err := spec.person(getenv, req.Home)
		if err != nil {
			return RunLimitResult{}, err
		}
		if r > pr {
			return RunLimitResult{}, refcode.Wrap(refcode.ImplementLimitPastPerson, runLimitRefusal(fmt.Sprintf("%s %s is past the person's own %s (%s): an agent moves a limit only the safer way and back to the person's value, never past it; nothing was written",
				key, value, pv, spec.what),
				fmt.Sprintf("name %s or a safer value; only the person raises their own, in %s", pv, abcdhome.Display("config.json"))))
		}
		limits[key] = value
	}
	if err := writeRunLimits(req.Home, limits); err != nil {
		return RunLimitResult{}, err
	}
	v, err := spec.view(getenv, req.Home, limits)
	if err != nil {
		return RunLimitResult{}, err
	}
	return RunLimitResult{RunLimitView: v, Reset: req.Reset, File: abcdhome.Display(RunLimitsFileRel)}, nil
}

// runLimitKeys is every movable key, in order.
func runLimitKeys() []string {
	keys := make([]string, len(runLimitSpecs))
	for i, s := range runLimitSpecs {
		keys[i] = s.key
	}
	return keys
}

// writeRunLimits replaces the run state atomically, owner-only, creating its
// folder owner-only. Two moves at once can lose one of them, which leaves
// that limit at the person's value: never looser than they set.
func writeRunLimits(home string, limits map[string]string) error {
	data, err := json.MarshalIndent(runLimitsDoc{SchemaVersion: runLimitsSchema, Limits: limits}, "", "  ")
	if err != nil {
		return err
	}
	dir, err := fsutil.EnsureHomeScope(home, abcdhome.Rel("run"), abcdhome.DirMode)
	if err != nil {
		return fmt.Errorf("opening %s: %w", abcdhome.Display("run"), err)
	}
	defer dir.Close()
	if err := fsutil.WriteFileAtomicInRoot(dir, "limits.json", append(data, '\n'), abcdhome.FileMode); err != nil {
		return fmt.Errorf("writing %s: %w", abcdhome.Display(RunLimitsFileRel), err)
	}
	return nil
}
