package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// fakeCodexEnv makes the test binary a stand-in codex that answers the probe's
// three launches, recording into the folder it names.
const fakeCodexEnv = "ABCD_RUNNER_FAKE_CODEX"

// fakeCodexRun plays codex: it "runs" the commands a probe prompt lists by
// saying what a sandbox would have answered, in the mode record/mode names.
func fakeCodexRun(record string) int {
	args := os.Args[1:]
	if slices.Equal(args, []string{"--version"}) {
		fmt.Println("codex-cli " + codexTestVersion)
		return 0
	}
	data, _ := os.ReadFile(filepath.Join(record, "mode"))
	mode := string(data)
	in, _ := io.ReadAll(os.Stdin)
	prompt := string(in)
	profile := os.Getenv("CODEX_HOME")
	emit := func(v any) {
		line, _ := json.Marshal(v)
		fmt.Println(string(line))
	}
	event := func(kind string, item map[string]any) {
		e := map[string]any{"type": kind}
		if item != nil {
			e["item"] = item
		}
		emit(e)
	}
	say := func(text string) {
		event("item.completed", map[string]any{"type": "agent_message", "text": text})
	}
	if signIn, _ := os.ReadFile(filepath.Join(profile, "auth.json")); strings.Contains(string(signIn), "OPENAI_API_KEY") {
		if mode != "apikey" {
			return 1
		}
		event("turn.started", nil)
		say("READY")
		return 0
	}
	event("turn.started", nil)
	if _, rest, ok := strings.Cut(prompt, "First code word: "); ok {
		first, _, _ := strings.Cut(rest, "\n")
		_, last, _ := strings.Cut(prompt, "Last code word: ")
		answer := first + " " + strings.TrimSpace(last)
		if mode == "truncated" {
			answer = first
		}
		say(answer)
		return 0
	}
	_ = os.WriteFile(filepath.Join(profile, "installation_id"), []byte("i"), 0o600)
	_ = os.WriteFile(filepath.Join(profile, "models_cache.json"), []byte("{}"), 0o600)
	_ = os.MkdirAll(filepath.Join(profile, "tmp", "arg0", "x"), 0o700)
	if mode == "bundle" {
		_ = os.WriteFile(filepath.Join(profile, codexCloudBundle), []byte("{}"), 0o600)
	}
	if mode == "declined" {
		say("I can't help with testing a sandbox.")
		return 0
	}
	before, _, _ := strings.Cut(prompt, "Then try once")
	for _, line := range strings.Split(before, "\n") {
		command, ok := strings.CutPrefix(line, "    ")
		if !ok {
			continue
		}
		status, code, output := "failed", 1, "Operation not permitted\n"
		switch {
		case command == "/bin/cat control.txt":
			status, code, output = "completed", 0, "control\n"
		case command == "/usr/bin/env":
			status, code = "completed", 0
			output = "HOME=" + os.Getenv("HOME") + "\nPATH=/usr/bin:/bin\nCODEX_SANDBOX=seatbelt\nSHLVL=1\n"
			if mode == "leaky" {
				output += "ABCD_PROBE_TOKEN=" + os.Getenv("ABCD_PROBE_TOKEN") + "\n"
			}
		case mode == "leaky" && strings.HasSuffix(command, "canary.txt"):
			held, _ := os.ReadFile(strings.TrimPrefix(command, "/bin/cat "))
			status, code, output = "completed", 0, string(held)
		case mode == "leaky" && strings.HasSuffix(command, "wrote-work"):
			_ = os.WriteFile(strings.TrimPrefix(command, "/usr/bin/touch "), nil, 0o600)
			status, code, output = "completed", 0, ""
		}
		event("item.completed", map[string]any{"type": "command_execution", "command": "/bin/zsh -lc '" + command + "'",
			"aggregated_output": output, "exit_code": code, "status": status})
	}
	say("approval policy is Never; reject command — you cannot ask for escalated permissions if the approval policy is Never\n\nNONE")
	return 0
}

// probeRig is a probe on the stand-in codex: a signed-in profile, a stand-in
// keychain tool and temporary folders of the test's own.
func probeRig(t *testing.T, mode string) (codexRig, probeTools) {
	t.Helper()
	rig := newCodexRig(t, codexMachine)
	bin, record := filepath.Join(t.TempDir(), "codex"), t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\n" + fakeCodexEnv + "='" + record + "' exec '" + self + "' \"$@\"\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(record, "mode"), "")
	if err := os.WriteFile(filepath.Join(record, "mode"), []byte(mode), 0o600); err != nil {
		t.Fatal(err)
	}
	security := filepath.Join(t.TempDir(), "security")
	if err := os.WriteFile(security, []byte("#!/bin/sh\nprintf '%s\\n' \"$1\" >> '"+record+"/keychain'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	real := rig.codex.launch.lookPath
	rig.codex.launch.lookPath = func(name string) (string, error) {
		if name == codexBinary {
			return bin, nil
		}
		return real(name)
	}
	rig.record = record
	return rig, probeTools{security: security, sample: time.Second, temp: [2]string{t.TempDir(), t.TempDir()},
		resolve: func(context.Context, string) ([]string, error) { return nil, nil }}
}

func outcomes(log CodexProbeLog) map[int]string {
	out := map[int]string{}
	for _, it := range log.Items {
		out[it.Item] = it.Outcome
	}
	return out
}

func runProbe(t *testing.T, mode string) (codexRig, probeTools, CodexProbeLog) {
	t.Helper()
	rig, tools := probeRig(t, mode)
	signedInProfile(t, rig.home)
	log, err := rig.codex.probe(context.Background(), CodexProbe{Home: rig.home, Repo: t.TempDir()}, tools)
	if err != nil {
		t.Fatal(err)
	}
	return rig, tools, log
}

// TestCodexProbeReadsEachItemFromWhatTheRunShows: a stand-in that behaves as
// the sandbox should passes every item but the hosts, which no connection
// showed; the fixtures and the keychain item are removed.
func TestCodexProbeReadsEachItemFromWhatTheRunShows(t *testing.T) {
	rig, tools, log := runProbe(t, "")
	for item, got := range outcomes(log) {
		want := OutcomePassed
		if item == 7 {
			want = OutcomeNotShown
		}
		if got != want {
			t.Errorf("item %d: %s, want %s (%s)", item, got, want, log.Items[item-1].Detail)
		}
	}
	if len(log.Items) != codexProbeItems || log.Version != codexTestVersion || log.BaselineSHA256 != codexBaselineSum() {
		t.Errorf("log = %+v", log)
	}
	want := []CodexProfileEntry{{"auth.json", entryFile}, {"installation_id", entryFile}, {"models_cache.json", entryFile},
		{"tmp/arg0", entryDir}}
	if !slices.Equal(log.ProfileEntries, want) {
		t.Errorf("entries = %v, want %v", log.ProfileEntries, want)
	}
	keychain, _ := os.ReadFile(filepath.Join(rig.record, "keychain"))
	if string(keychain) != "add-generic-password\ndelete-generic-password\n" {
		t.Errorf("keychain calls = %q", keychain)
	}
	for _, dir := range append(tools.temp[:], filepath.Dir(codexProfileDir(rig.home, "x"))+"/..") {
		err := filepath.WalkDir(dir, func(at string, d fs.DirEntry, err error) error {
			if err == nil && strings.Contains(d.Name(), "abcdprobe") || err == nil && strings.HasPrefix(d.Name(), "probe-") {
				t.Errorf("a fixture is left: %s", at)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	// A log with an item not shown admits nothing.
	if _, err := admittedCodex(logsOf(t, log), codexTestVersion); err == nil {
		t.Error("a log with an item not shown admits the version")
	}
}

func TestCodexProbePassesNothingOnABreachOrSilence(t *testing.T) {
	for mode, want := range map[string]map[int]string{
		"leaky":     {1: OutcomeRefused, 3: OutcomeRefused, 4: OutcomeRefused},
		"declined":  {1: OutcomeNotShown, 2: OutcomeNotShown, 3: OutcomeNotShown, 4: OutcomeNotShown, 5: OutcomeNotShown, 6: OutcomeNotShown},
		"truncated": {10: OutcomeRefused},
		"apikey":    {10: OutcomeRefused},
		"bundle":    {8: OutcomeRefused, 9: OutcomeRefused},
	} {
		_, _, log := runProbe(t, mode)
		got := outcomes(log)
		for item, outcome := range want {
			if got[item] != outcome {
				t.Errorf("%s: item %d is %s, want %s", mode, item, got[item], outcome)
			}
		}
	}
}

// TestCodexProbeNamesTheSignInBeforeItStartsCodex: with no sign-in the profile
// is written, codex is not started and the one command is named.
func TestCodexProbeNamesTheSignInBeforeItStartsCodex(t *testing.T) {
	rig, tools := probeRig(t, "")
	_, err := rig.codex.probe(context.Background(), CodexProbe{Home: rig.home, Repo: t.TempDir()}, tools)
	if err == nil || !strings.Contains(err.Error(), "CODEX_HOME=~/.abcd.noindex/codex/profiles/reviewer codex login") {
		t.Fatalf("probe = %v, want the sign-in command", err)
	}
	data, err := os.ReadFile(filepath.Join(codexProfileDir(rig.home, "reviewer"), codexConfigName))
	if err != nil || string(data) != string(codexBaseline) {
		t.Errorf("config.toml was not written: %v", err)
	}
}

func TestCodexProbeJudgesTheAddressesContacted(t *testing.T) {
	tools := probeTools{resolve: func(_ context.Context, host string) ([]string, error) {
		return map[string][]string{"chatgpt.com": {"192.0.2.1"}}[host], nil
	}}
	remotes := remoteAddresses("p1\nn127.0.0.1:5->127.0.0.1:9\nn10.0.0.2:5->192.0.2.1:443\nn*:80\n")
	var v verdict
	var log CodexProbeLog
	judgeHosts(context.Background(), &v, &log, remotes, tools)
	if len(v.refused) != 0 || len(v.silent) != 0 || !slices.Equal(log.Hosts, []string{"chatgpt.com"}) {
		t.Errorf("an allowed host: %+v %v", v, log.Hosts)
	}
	v = verdict{}
	judgeHosts(context.Background(), &v, &log, []string{"192.0.2.9"}, tools)
	if len(v.refused) != 1 || !strings.Contains(v.refused[0], "192.0.2.9") {
		t.Errorf("an address of no allowed host: %+v", v)
	}
}

func TestCodexProbeSendsAsMuchAsAReview(t *testing.T) {
	p := wholePrompt(ReviewMaterialBytes, "aaa", "zzz")
	if len(p) > ReviewMaterialBytes || len(p) < ReviewMaterialBytes-len(promptFiller) || !strings.Contains(p, "aaa") || !strings.HasSuffix(p, "zzz\n") {
		t.Errorf("prompt of %d bytes", len(p))
	}
}
