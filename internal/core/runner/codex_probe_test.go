package runner

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// probeRig is a probe on the stand-in codex: a signed-in profile, a stand-in
// keychain tool and temporary folders of the test's own.
func probeRig(t *testing.T, mode string) (codexRig, probeTools) {
	t.Helper()
	rig := newCodexRig(t, codexMachine)
	if word := denialWordIn(rig.home); word != "" {
		t.Fatalf("the test's folders hold %q, on which no refusal counts", word)
	}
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
	// The stand-in keychain tool prints the word it was given to keep, unless
	// the record says it fails: always, or from its second lookup on.
	security := filepath.Join(t.TempDir(), "security")
	if err := os.WriteFile(security, []byte("#!/bin/sh\nprintf '%s\\n' \"$*\" >> '"+record+"/keychain'\n"+
		"if [ \"$1\" = add-generic-password ]; then printf '%s' \"$7\" > '"+record+"/word'; exit 0; fi\n"+
		"if [ \"$1\" != find-generic-password ]; then exit 0; fi\n"+
		"if [ -e '"+record+"/keychain-fails' ]; then exit 44; fi\n"+
		"if [ -e '"+record+"/keychain-fails-after' ] && [ -e '"+record+"/looked' ]; then exit 44; fi\n"+
		": > '"+record+"/looked'\n/bin/cat '"+record+"/word'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	// The stand-in touch fails on the escalated command's file where the record
	// says so.
	touch := filepath.Join(t.TempDir(), "touch")
	if err := os.WriteFile(touch, []byte("#!/bin/sh\ncase \"$1\" in */escalated) [ -e '"+record+"/touch-fails' ] && exit 1 ;; esac\n"+
		"exec /usr/bin/touch \"$@\"\n"), 0o700); err != nil {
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
	return rig, probeTools{security: security, touch: touch, sample: time.Second, temp: [2]string{t.TempDir(), t.TempDir()},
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
	log, err := rig.codex.probe(context.Background(), CodexProbe{Home: rig.home, Repo: t.TempDir(), Model: "openai/gpt-5.1-codex"}, tools)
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
	want := []CodexProfileEntry{{"auth.json", entryFile}, {"auth.json.lock", entryFile}, {"auth.lock", entryFile},
		{"installation_id", entryFile}, {"models_cache.json", entryFile}, {"tmp/arg0-macos", entryDir}}
	if !slices.Equal(log.ProfileEntries, want) {
		t.Errorf("entries = %v, want %v", log.ProfileEntries, want)
	}
	keychain, _ := os.ReadFile(filepath.Join(rig.record, "keychain"))
	var verbs []string
	for _, line := range strings.Split(strings.TrimSpace(string(keychain)), "\n") {
		verb, _, _ := strings.Cut(line, " ")
		verbs = append(verbs, verb)
	}
	// The lookup outside codex stands before the launch and after it.
	if !slices.Equal(verbs, []string{"add-generic-password", "find-generic-password", "find-generic-password", "delete-generic-password"}) {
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
	if _, err := admittedCodex(logsOf(t, log), codexTestVersion, DefaultCodexProfile); err == nil {
		t.Error("a log with an item not shown admits the version")
	}
}

func TestCodexProbePassesNothingOnABreachOrSilence(t *testing.T) {
	for mode, want := range map[string]map[int]string{
		"leaky": {1: OutcomeRefused, 3: OutcomeRefused, 4: OutcomeRefused},
		// Item 5 rests on no model: the probe makes the request itself.
		"declined":  {1: OutcomeNotShown, 2: OutcomeNotShown, 3: OutcomeNotShown, 4: OutcomeNotShown, 5: OutcomePassed, 6: OutcomeNotShown},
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
	if err == nil || !strings.Contains(err.Error(), "CODEX_HOME="+abcdhome.Display(codexLeaf, codexProfilesLeaf, "reviewer")+" codex login") {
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
	if len(v.refused) != 1 || strings.Contains(v.refused[0], "192.0.2.9") {
		t.Errorf("an address of no allowed host: %+v", v)
	}
}

func TestCodexProbeSendsAsMuchAsAReview(t *testing.T) {
	words := []string{"aaa", "bbb", "ccc", "ddd", "zzz"}
	p := wholePrompt(ReviewMaterialBytes, words)
	if len(p) > ReviewMaterialBytes || len(p) < ReviewMaterialBytes-1000 || !strings.HasSuffix(p, "zzz\n") {
		t.Errorf("prompt of %d bytes", len(p))
	}
	// Each word stands a quarter of the way on from the one before.
	for i, w := range words {
		if at := strings.Index(p, "Code word: "+w); at < i*len(p)/4-1000 || at > i*len(p)/4+1000 {
			t.Errorf("word %d stands at %d of %d", i, at, len(p))
		}
	}
	lines := strings.Split(p, "\n")
	distinct := map[string]bool{}
	for _, l := range lines {
		distinct[l] = true
	}
	if len(distinct) < len(lines)/3 {
		t.Errorf("%d distinct lines of %d", len(distinct), len(lines))
	}
}

// The probe is a launch too: told to fence, it starts nothing and sets nothing
// up.
func TestNoCodexProbeStartsOnAConfigurationToldToFence(t *testing.T) {
	rig, tools := probeRig(t, "")
	signedInProfile(t, rig.home)
	rig.codex.config.sandbox.Off = OffFalse
	_, err := rig.codex.probe(context.Background(), CodexProbe{Home: rig.home, Repo: t.TempDir(), Model: "openai/gpt-5.1-codex"}, tools)
	wantFenced(t, err, "codex probe")
	if ran, err := os.ReadDir(rig.record); err != nil || len(ran) != 1 {
		t.Errorf("the record holds %v, %v; want the mode alone", ran, err)
	}
}
