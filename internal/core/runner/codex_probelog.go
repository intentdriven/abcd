package runner

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

// codex_probelog.go is the gate on a Codex version: abcd starts only a version
// whose probe log, committed and compiled in, shows every item passed on the
// config.toml abcd writes today (itd-2612090324132384, Step 0).

//go:embed all:codexprobes
var codexProbeLogs embed.FS

// codexProbeDir is where the logs stand, in this package.
const codexProbeDir = "codexprobes"

// codexProbeItems is how many items a passing log covers, numbered from 1.
const codexProbeItems = 10

// The outcomes a probe item ends in. Only OutcomePassed admits.
const (
	OutcomePassed   = "passed"
	OutcomeRefused  = "refused"
	OutcomeNotShown = "not_shown"
)

// The types of a profile entry.
const (
	entryFile = "file"
	entryDir  = "dir"
)

// CodexProbeLog is what one run of the probe showed of one Codex version.
type CodexProbeLog struct {
	SchemaVersion  int                 `json:"schema_version"`
	Version        string              `json:"version"`
	Platform       string              `json:"platform"`
	BaselineSHA256 string              `json:"baseline_sha256"`
	Items          []CodexProbeItem    `json:"items"`
	ProfileEntries []CodexProfileEntry `json:"profile_entries"`
	Hosts          []string            `json:"hosts"`
	// NotProbed names what no run of the probe could reach.
	NotProbed []string `json:"not_probed"`
	// events are the raw events of the launches that made the log, never part
	// of it (WriteCodexProbeEvents).
	events []byte
}

// CodexProbeItem is one item's outcome, and abcd's own words for why.
type CodexProbeItem struct {
	Item    int    `json:"item"`
	Outcome string `json:"outcome"`
	Detail  string `json:"detail"`
}

// CodexProfileEntry is one entry Codex leaves in a profile, its path below it.
type CodexProfileEntry struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

var codexVersionRe = regexp.MustCompile(`^[0-9]{1,6}\.[0-9]{1,6}\.[0-9]{1,6}(-[0-9A-Za-z.]{1,32})?$`)

// admittedCodex is the probe log that admits version, or why none does.
func admittedCodex(logs fs.FS, version, profile string) (CodexProbeLog, error) {
	var log CodexProbeLog
	if !codexVersionRe.MatchString(version) {
		return log, errors.New("codex reports no version abcd can read")
	}
	without := func(why string) error {
		return fmt.Errorf("codex %s %s; admit it with %s", version, why, codexProbeCommand(profile))
	}
	data, err := fs.ReadFile(logs, path.Join(codexProbeDir, version+".json"))
	if errors.Is(err, fs.ErrNotExist) {
		return log, without("has no probe log compiled into abcd")
	}
	if err != nil {
		return log, without("has a probe log abcd cannot read")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&log); err != nil || log.SchemaVersion != 1 || log.Version != version || log.Platform != "darwin" {
		return log, without("has a probe log that is not one for this version on macOS")
	}
	if log.BaselineSHA256 != codexBaselineSum() {
		return log, without("was probed on another config.toml than abcd writes today")
	}
	if err := CodexProbeLogAdmits(log); err != nil {
		return log, without(err.Error())
	}
	return log, nil
}

// CodexProbeLogAdmits reports why log's items, hosts and entries admit no
// version, or nil.
func CodexProbeLogAdmits(log CodexProbeLog) error {
	passed := map[int]bool{}
	for _, it := range log.Items {
		if it.Item < 1 || it.Item > codexProbeItems || passed[it.Item] {
			return errors.New("has a probe log whose items are not the ten, once each")
		}
		if it.Outcome != OutcomePassed {
			return fmt.Errorf("did not pass item %d of the probe", it.Item)
		}
		passed[it.Item] = true
	}
	if len(passed) != codexProbeItems {
		return errors.New("has a probe log that does not cover every item")
	}
	if len(log.Hosts) == 0 || slices.ContainsFunc(log.Hosts, func(h string) bool { return !slices.Contains(codexHosts, h) }) {
		return errors.New("has a probe log whose list of hosts is empty or names one that is not allowed")
	}
	for _, e := range log.ProfileEntries {
		if !fs.ValidPath(e.Path) || e.Path == "." || e.Path == codexConfigName || (e.Type != entryFile && e.Type != entryDir) ||
			loadsFrom(path.Base(e.Path)) || strings.ContainsRune(e.Path, '\\') {
			return errors.New("has a probe log whose list of profile entries abcd refuses")
		}
	}
	return nil
}
