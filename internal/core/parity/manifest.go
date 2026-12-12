// Package parity derives the parity manifest: the list of the reference host's
// functionality that every supported host must carry (itd-22,
// adr-2612090323109607, spc-2612090343258694 step 1).
//
// The manifest is read from the plugin's own files through the launch
// bundler's install-surface resolver, so no command, agent, skill, hook event
// or matcher token can be added to the reference host without appearing in it.
// Beside those it holds what the files cannot show: the reference hook shim's
// four controls, as hook-control entries, and the guard-health check, as
// health:guard (dcn-2612090405569118). Every entry is classed a control or a
// convenience (dcn-2612090406136594).
//
// It is derived on each call, sorted by id and encoded with no clock or
// environment read, and never written to the tree (dcn-2612090322591660,
// adr-5).
package parity

import (
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/intentdriven/abcd/internal/core/launch"
)

// Kind is what an entry is; it is the first segment of the entry's id.
type Kind string

const (
	KindCommand     Kind = "command"
	KindAgent       Kind = "agent"
	KindSkill       Kind = "skill"
	KindHook        Kind = "hook"
	KindHookControl Kind = "hook-control"
	KindHealth      Kind = "health"
)

// Class says what a host's degradation of an entry may be judged as: a control
// is part of the guard, the question rules or the rules injection, and is
// never an accepted degradation in its outcome or context; anything else is a
// convenience (dcn-2612090406136594).
type Class string

const (
	ClassControl     Class = "control"
	ClassConvenience Class = "convenience"
)

// The hook events whose entries are controls: the guard's and the question
// rules' pre-tool event, with each of its matcher tokens, and the prompt event
// where the secret, private-name and question rules are injected.
const (
	eventPreToolUse       = "PreToolUse"
	eventUserPromptSubmit = "UserPromptSubmit"
)

// HealthGuard is the id of the guard-health check's entry, whose counterpart on
// each host is that host's own check.
const HealthGuard = "health:guard"

// Entry is one element of the reference host's functionality.
type Entry struct {
	// ID is stable: `<kind>:<name>`, e.g. command:intent, agent:ruthless-reviewer,
	// hook:PreToolUse, hook:PreToolUse:Bash. A nested command's name carries its
	// namespace path, colon-separated (command:ns:name).
	ID    string `json:"id"`
	Kind  Kind   `json:"kind"`
	Class Class  `json:"class"`
	// Source is the payload-relative file the entry was read from: the page, the
	// skill's SKILL.md, or the hooks config that wires the event. A hook-control
	// or health entry has none.
	Source string `json:"source,omitempty"`
	// Oracle names the reference shim test that pins a hook-control entry.
	Oracle string `json:"oracle,omitempty"`
}

// Control is one of the reference hook shim's controls: behaviour the binary
// does not hold and the plugin files cannot show, so it is listed here, each
// with the reference shim test that is its oracle.
type Control struct {
	Name   string
	Oracle string
}

// shimControls returns the reference shim's four controls.
func shimControls() []Control {
	return []Control{
		// A guard killed by a signal holds the call (exit 2).
		{Name: "killed-guard-holds", Oracle: "TestGuardShimHoldsWhenTheGuardIsKilled"},
		// A guard that exits outside its contract, or a missing binary, prints a
		// loud line saying the guard did not run.
		{Name: "failed-guard-loud", Oracle: "TestGuardShimFailsOpenLoud"},
		// An abcd on PATH is refused unless the person's path-entry record names
		// it and it passes the ownership and writability rule.
		{Name: "path-binary-refused", Oracle: "TestGuardShimRefusesAnUnrecordedPathBinary"},
		// The old home folder stops the hook (exit 2).
		{Name: "old-home-stop", Oracle: "TestHookWrapperStopsBeforeProvisioning"},
	}
}

// Manifest is the parity manifest: every entry, sorted by id.
type Manifest struct {
	Entries []Entry `json:"entries"`
}

// deriveManifest reads tree's plugin surface and returns its parity manifest: one
// entry per command page, agent page, skill, wired hook event and matcher
// token the reference host loads, the four hook-control entries and
// health:guard. A page a manifest key declares that the tree does not carry is
// loaded by no host and is not an entry; the files a hook command runs (origin
// hook-command: the shims and the binary) are the reference host's wiring, not
// entries. It stays unexported until a front door calls it
// (spc-2612090343258694 step 4, abcd lint parity): an exported core function
// no production code reaches is refused by internal/reachaudit.
func deriveManifest(tree launch.PayloadTree) (Manifest, error) {
	surface, err := launch.ResolveInstallSurface(tree)
	if err != nil {
		return Manifest{}, fmt.Errorf("read the plugin surface for the parity manifest: %w", err)
	}
	byID := map[string]Entry{}
	add := func(e Entry) {
		if _, dup := byID[e.ID]; !dup {
			byID[e.ID] = e
		}
	}
	for _, s := range surface.Entries {
		if s.Origin == launch.OriginHookCommand || !tree.Has(s.Path) {
			continue
		}
		if kind, name, ok := pageName(s); ok {
			add(Entry{ID: string(kind) + ":" + name, Kind: kind, Source: s.Path})
		}
	}
	for _, w := range surface.HookWiring {
		id := string(KindHook) + ":" + w.Event
		if w.Token != "" {
			id += ":" + w.Token
		}
		add(Entry{ID: id, Kind: KindHook, Source: w.Config})
	}
	for _, c := range shimControls() {
		add(Entry{ID: string(KindHookControl) + ":" + c.Name, Kind: KindHookControl, Oracle: c.Oracle})
	}
	add(Entry{ID: HealthGuard, Kind: KindHealth})

	m := Manifest{Entries: make([]Entry, 0, len(byID))}
	for _, e := range byID {
		e.Class = classOf(e.ID)
		m.Entries = append(m.Entries, e)
	}
	sort.Slice(m.Entries, func(i, j int) bool { return m.Entries[i].ID < m.Entries[j].ID })
	return m, nil
}

// pageName names a command, agent or skill entry of the install surface, or
// reports false for any other entry (a hooks config, a file a directory
// declaration swept up that the host does not load as a page).
func pageName(s launch.SurfaceEntry) (Kind, string, bool) {
	switch s.Kind {
	case launch.SurfaceCommand:
		if !strings.HasSuffix(s.Path, ".md") {
			return "", "", false
		}
		rel := path.Base(s.Path)
		switch {
		case s.Origin == launch.OriginConvention:
			rel = strings.TrimPrefix(s.Path, "commands/")
		case s.DeclaredAs != "":
			// A file under a declared directory is namespaced by its path below it.
			dir := path.Clean(strings.TrimPrefix(strings.TrimSpace(s.DeclaredAs), "./"))
			rel = strings.TrimPrefix(s.Path, dir+"/")
		}
		return KindCommand, strings.ReplaceAll(strings.TrimSuffix(rel, ".md"), "/", ":"), true
	case launch.SurfaceAgent:
		if !strings.HasSuffix(s.Path, ".md") {
			return "", "", false
		}
		return KindAgent, strings.TrimSuffix(path.Base(s.Path), ".md"), true
	case launch.SurfaceSkill:
		if path.Base(s.Path) != "SKILL.md" || path.Dir(s.Path) == "." {
			return "", "", false
		}
		return KindSkill, path.Base(path.Dir(s.Path)), true
	}
	return "", "", false
}

// classOf classes an entry by its id: the pre-tool event and each of its
// matcher tokens, the prompt event, every hook-control entry and health:guard
// are controls; everything else is a convenience. A token added to the
// pre-tool matcher is a control the moment it appears.
func classOf(id string) Class {
	switch {
	case id == string(KindHook)+":"+eventPreToolUse,
		strings.HasPrefix(id, string(KindHook)+":"+eventPreToolUse+":"),
		id == string(KindHook)+":"+eventUserPromptSubmit,
		strings.HasPrefix(id, string(KindHookControl)+":"),
		id == HealthGuard:
		return ClassControl
	}
	return ClassConvenience
}

// Encode renders the manifest as indented JSON ending in a newline. It reads
// nothing but the manifest, so the same manifest always encodes to the same
// bytes.
func (m Manifest) Encode() ([]byte, error) {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
