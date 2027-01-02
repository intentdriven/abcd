package runner

import (
	"encoding/json"
	"io/fs"
	"testing"
	"testing/fstest"
	"time"
)

// codex_standin.go stands a computer in for a test of the Codex reviewer, in
// this package or another: a stand-in reads no managed settings of the real
// computer, and admits by a probe log of its own, not by those compiled into
// abcd. Nothing here runs outside a test binary.

// standInProbeLog is a probe log for version, every item passed on the
// config.toml abcd writes.
func standInProbeLog(version string) CodexProbeLog {
	log := CodexProbeLog{SchemaVersion: 1, Version: version, Platform: "darwin",
		BaselineSHA256: codexBaselineSum(), ProfileEntries: codexExpectedEntries, Hosts: []string{"chatgpt.com"}}
	for i := 1; i <= codexProbeItems; i++ {
		log.Items = append(log.Items, CodexProbeItem{Item: i, Outcome: OutcomePassed})
	}
	return log
}

// StandInCodexForTest is the Codex reviewer on a stand-in computer: a Mac with no CI
// mark, no managed settings (none is a folder that does not exist), the parent
// environment environ, and a probe log that admits admitted, or none where it
// is "". The program started is still the one PATH finds. It panics outside a
// test binary.
func StandInCodexForTest(c *Config, admitted, none string, environ []string) *CodexCLI {
	if !testing.Testing() {
		panic("runner: the stand-in codex computer is for tests only")
	}
	logs := fstest.MapFS{}
	if admitted != "" {
		data, err := json.Marshal(standInProbeLog(admitted))
		if err != nil {
			panic(err)
		}
		logs[codexProbeDir+"/"+admitted+".json"] = &fstest.MapFile{Data: data}
	}
	return &CodexCLI{config: c, launch: codexLauncher(), computer: codexComputer{
		goos:    "darwin",
		getenv:  func(string) string { return "" },
		environ: func() []string { return environ },
		managed: codexManaged{etc: none + "/etc", preferences: none + "/preferences", person: "someone"},
		logs:    fs.FS(logs),
	}}
}

// WaitForSlotForTest shortens how long x waits for a profile another launch
// holds. It panics outside a test binary.
func (x *CodexCLI) WaitForSlotForTest(d time.Duration) *CodexCLI {
	if !testing.Testing() {
		panic("runner: the slot wait is shortened in tests only")
	}
	x.slotWait = d
	return x
}

// BoundProjectForTest lowers the most of a project x gives a review. It panics
// outside a test binary.
func (x *CodexCLI) BoundProjectForTest(files int, bytes int64) *CodexCLI {
	if !testing.Testing() {
		panic("runner: the project's bounds are lowered in tests only")
	}
	x.projectFiles, x.projectBytes = files, bytes
	return x
}
