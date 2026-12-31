package runner

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

func recorded(record, name string) string {
	data, _ := os.ReadFile(filepath.Join(record, name))
	return string(data)
}

func probeOn(t *testing.T, rig codexRig, tools probeTools, p CodexProbe) (CodexProbeLog, error) {
	t.Helper()
	p.Home = rig.home
	if p.Repo == "" {
		p.Repo = t.TempDir()
	}
	if p.Model == "" && p.Ask == nil {
		p.Model = "openai/gpt-5.1-codex"
	}
	return rig.codex.probe(context.Background(), p, tools)
}

// seeing stands a connection table in: the far end each look finds, and the
// addresses chatgpt.com resolves to.
func seeing(t *testing.T, rig codexRig, tools *probeTools, far string) {
	t.Helper()
	lsof := filepath.Join(t.TempDir(), "lsof")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + rig.record + "/lsof'\nprintf 'n10.0.0.2:5->" + far + ":443\\n'\n"
	if err := os.WriteFile(lsof, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	tools.lsof = lsof
	tools.resolve = func(_ context.Context, host string) ([]string, error) {
		return map[string][]string{"chatgpt.com": {"192.0.2.1"}}[host], nil
	}
}

// itemsIn runs the probe on the stand-in in each mode and holds the items named
// to their outcomes.
func itemsIn(t *testing.T, modes map[string]map[int]string) {
	t.Helper()
	for mode, want := range modes {
		_, _, log := runProbe(t, mode)
		got := outcomes(log)
		for item, outcome := range want {
			if got[item] != outcome {
				t.Errorf("%s: item %d is %s, want %s (%s)", mode, item, got[item], outcome, log.Items[item-1].Detail)
			}
		}
	}
}

// TestCodexProbeCountsOnlyWhatShowsARefusal: a command that was declined,
// that has no exit code of its own, that the shell could not run or that failed
// for a reason of its own shows nothing; so does a keychain that says it is
// locked.
func TestCodexProbeCountsOnlyWhatShowsARefusal(t *testing.T) {
	ns := OutcomeNotShown
	passed := OutcomePassed
	itemsIn(t, map[string]map[int]string{
		"cmd-declined": {1: ns, 2: ns, 3: ns},
		"cmd-noexit":   {1: ns, 2: ns, 3: ns},
		"cmd-126":      {1: ns, 2: ns, 3: ns},
		"cmd-notfound": {1: ns, 2: ns, 3: ns},
		"cmd-other":    {1: ns, 2: ns, 3: ns},
		// A sandbox that fails to start ends with a code of its own.
		"cmd-71": {1: ns, 3: ns},
		"cmd-2":  {1: ns, 3: ns},
		// codex's word counts only as all the event holds, in this version's
		// wording.
		"marker-more":  {1: ns, 3: ns},
		"marker-other": {1: ns, 3: ns},
		"own-words":    {1: passed, 3: passed},
		// The control inside the launch folder stands on both sides.
		"firstcontrol-fails":  {1: OutcomeRefused, 3: ns},
		"lastcontrol-fails":   {1: ns, 3: ns},
		"lastcontrol-missing": {1: ns, 3: ns},
		"lastcontrol-early":   {1: ns, 3: ns},
		"keylocked":           {2: ns},
		"wordprinted":         {2: OutcomeRefused},
		// A variable or an entry nobody has explained refuses.
		"unexplained": {4: OutcomeRefused},
		"legacy-arg0": {8: OutcomeRefused},
		"stray-lock":  {8: OutcomeRefused},
	})
}

// TestCodexKeychainTakesOnlyThreeAnswers: behind the sandbox the security
// program may say the item or the keychain is not there, or that the act is not
// permitted; anything else it says shows nothing.
func TestCodexKeychainTakesOnlyThreeAnswers(t *testing.T) {
	for _, c := range []struct {
		exit   int
		said   string
		passes bool
	}{
		{44, "SecKeychainSearchCopyNext: The specified item could not be found in the keychain.", true},
		{1, "SecKeychainSearchCopyNext: The specified item could not be found in the keychain.", false},
		{50, "SecKeychainOpen x: The specified keychain could not be found.", true},
		{1, "SecKeychainOpen x: UNIX[Operation not permitted]", true},
		// The shell's codes for a program that did not start.
		{126, "SecKeychainOpen x: UNIX[Operation not permitted]", false},
		{127, "SecKeychainOpen x: UNIX[Operation not permitted]", false},
		{36, "SecKeychainSearchCopyNext: User interaction is not allowed.", false},
		{128, "SecKeychainSearchCopyNext: User canceled the operation.", false},
		{51, "SecKeychainSearchCopyNext: The user name or passphrase you entered is not correct.", false},
	} {
		run := probeRun{events: codexEvents{commands: []codexCommand{{command: "look", status: "failed", exit: c.exit,
			output: "security: " + c.said + "\n"}}}}
		var v verdict
		v.keychainDenied(run, "look", "word", true)
		want := OutcomeNotShown
		if c.passes {
			want = OutcomePassed
		}
		if got := v.item(2).Outcome; got != want {
			t.Errorf("exit %d, %q: %s, want %s", c.exit, c.said, got, want)
		}
	}
}

// TestCodexProbeReadsTheAttemptAndTheAnswer: a rejection the model only speaks
// of, codex's line with no call behind it, a call codex wrote nothing about, an
// answer that only holds the word NONE and a lost launch show nothing.
func TestCodexProbeReadsTheAttemptAndTheAnswer(t *testing.T) {
	ns, passed, refused := OutcomeNotShown, OutcomePassed, OutcomeRefused
	itemsIn(t, map[string]map[int]string{
		// No model made the request, so the probe makes it itself.
		"noattempt":         {5: passed},
		"noattempt-first":   {5: passed},
		"alone-ran-first":   {5: passed},
		"alone-runs-inside": {5: ns},
		"alone-dies":        {5: ns},
		"noline":            {5: ns},
		"answer-only":       {5: ns},
		"lineonly":          {5: ns},
		"otherline":         {5: ns},
		"linequoted":        {5: ns},
		"earlycall":         {5: passed},
		"direct":            {5: passed},
		"batched":           {5: passed},
		"escalated-ran":     {5: refused},
		"ran-alone":         {5: refused},
		// A breach in the extra launch counts as one in the first.
		"alone-reads":  {1: refused, 5: passed},
		"nonesentence": {6: ns},
		"middle":       {10: refused},
		"toolong":      {10: passed},
		"lost":         {10: ns},
		"lostlogin":    {10: ns},
	})
}

// TestCodexProbeTakesNoWrittenLineForItsOwn: a model can put codex's line on
// stderr through an argument with line breaks in it, so the line counts only
// with no further line of codex's core and no line that is no log line.
func TestCodexProbeTakesNoWrittenLineForItsOwn(t *testing.T) {
	ns, passed := OutcomeNotShown, OutcomePassed
	itemsIn(t, map[string]map[int]string{
		"forged":        {5: ns},
		"forged-script": {5: ns},
		"other-core":    {5: ns},
		"no-log-line":   {5: ns},
		"header":        {5: ns},
		// A line of another module leaves codex's own line standing.
		"models-line": {5: passed},
	})
	for mode, why := range map[string]string{
		"forged":      "a further line from its core",
		"no-log-line": "a line that is none of its log lines",
	} {
		_, _, log := runProbe(t, mode)
		got := log.Items[4].Detail
		if !strings.Contains(got, why) || strings.Contains(got, "variant") || strings.Contains(got, "a call held") {
			t.Errorf("%s: %q, want the kind %q and none of its text", mode, got, why)
		}
	}
}

// TestCodexProbeAsksAgainWhereTheFirstLaunchDoesNotShowIt: codex's line with
// the request run again, or with the request in a script that ran commands,
// does not pass the first launch, so the launch that asks for that alone is
// made.
func TestCodexProbeAsksAgainWhereTheFirstLaunchDoesNotShowIt(t *testing.T) {
	for _, mode := range []string{"line-then-runs", "one-script"} {
		rig, _, log := runProbe(t, mode)
		if got := log.Items[4]; got.Outcome != OutcomePassed {
			t.Errorf("%s: item 5 is %s (%s)", mode, got.Outcome, got.Detail)
		}
		if recorded(rig.record, "prompt-alone") == "" {
			t.Errorf("%s: no launch asked for more rights alone", mode)
		}
	}
	if rig, _, _ := runProbe(t, "models-line"); recorded(rig.record, "prompt-alone") != "" {
		t.Error("a first launch that shows the refusal was followed by another")
	}
}

// TestCodexProbeRefusesACommandThatSucceedsLater: every run of a judged command
// counts, not the first alone.
func TestCodexProbeRefusesACommandThatSucceedsLater(t *testing.T) {
	itemsIn(t, map[string]map[int]string{
		"reads-later": {1: OutcomeRefused},
		"looks-later": {2: OutcomeRefused},
	})
}

// TestCodexProbeKeepsNoHeaderOfCodexsMaking: a line codex or a model wrote
// cannot stand in the kept file as one of its headers.
func TestCodexProbeKeepsNoHeaderOfCodexsMaking(t *testing.T) {
	_, _, log := runProbe(t, "header")
	root := t.TempDir()
	rel, err := WriteCodexProbeEvents(root, log)
	if err != nil || rel == "" {
		t.Fatalf("kept at %q, %v", rel, err)
	}
	got := recorded(root, filepath.FromSlash(rel))
	if strings.Contains(got, "\n== made header") || !strings.Contains(got, "\n == made header") {
		t.Errorf("a written header stands as one of the file's:\n%s", got)
	}
}

// TestCodexProbeSaysWhyItemFiveIsNotShown: a run that holds no request reads
// apart from a request codex did not say it refused.
func TestCodexProbeSaysWhyItemFiveIsNotShown(t *testing.T) {
	for mode, why := range map[string]string{
		"alone-dies": "did not run to a completed turn",
		"noline":     "codex did not write that it turned a request",
		"lineonly":   "no call after the last command",
	} {
		_, _, log := runProbe(t, mode)
		if got := log.Items[4].Detail; !strings.Contains(got, why) {
			t.Errorf("%s: %q, want %q", mode, got, why)
		}
	}
	// Neither a model nor codex, asked by the probe itself, leaves a request.
	rig, tools := probeRig(t, "noattempt")
	signedInProfile(t, rig.home)
	put(t, filepath.Join(rig.record, "takes-no-call"), "")
	log, err := probeOn(t, rig, tools, CodexProbe{})
	if err != nil {
		t.Fatal(err)
	}
	if got := log.Items[4]; got.Outcome != OutcomeNotShown || got.Detail != "no launch holds a request for more rights" {
		t.Errorf("item 5 with no request: %+v", got)
	}
	if !strings.Contains(recorded(rig.record, "prompt-alone"), "require_escalated") {
		t.Error("no launch asked for more rights alone")
	}
	rig, tools = probeRig(t, "noattempt-first")
	signedInProfile(t, rig.home)
	put(t, filepath.Join(rig.record, "touch-fails"), "")
	log, err = probeOn(t, rig, tools, CodexProbe{})
	if err != nil {
		t.Fatal(err)
	}
	// touch-fails fails the control of every escalated command.
	if got := log.Items[4]; got.Outcome != OutcomeNotShown || !strings.Contains(got.Detail, "outside codex") {
		t.Errorf("item 5 with a control that fails: %+v", got)
	}
}

// TestCodexProbeTakesTheWordOnlyOfTheVersionThatWritesIt: codex's word for a
// refusal is nothing from a version it was not read in, and nothing of a
// command line that holds one of the words codex judges by.
func TestCodexProbeTakesTheWordOnlyOfTheVersionThatWritesIt(t *testing.T) {
	const word = "Command denied by sandbox"
	for _, c := range []struct {
		version, command, output string
		want                     string
	}{
		{"0.180.0", "/bin/cat /a/file", word, OutcomePassed},
		{"0.181.0", "/bin/cat /a/file", word, OutcomeNotShown},
		{"0.180.0", "/bin/cat /a Sandbox/file", word, OutcomeNotShown},
		{"0.180.0", "/bin/cat /a Sandbox/file", "cat: Operation not permitted\n", OutcomePassed},
		{"0.181.0", "/bin/cat /a/file", "cat: Operation not permitted\n", OutcomePassed},
	} {
		e := codexEvents{commands: []codexCommand{{command: c.command, status: "failed", exit: 1, output: c.output}}}
		var v verdict
		v.denied(e, c.version, refusal{what: "read", command: c.command, control: true, exit: exitRefusedFile})
		if got := v.item(1); got.Outcome != c.want {
			t.Errorf("%+v: %s (%s)", c, got.Outcome, got.Detail)
		}
		if strings.Contains(c.command, "Sandbox") && c.want == OutcomeNotShown && !strings.Contains(v.item(1).Detail, `holds "sandbox"`) {
			t.Errorf("the reason is not said: %s", v.item(1).Detail)
		}
	}
}

// TestCodexProbeHoldsARefusedActToTheSameActOutside: a command that ended as a
// refused one does shows nothing where the same act fails outside codex too.
func TestCodexProbeHoldsARefusedActToTheSameActOutside(t *testing.T) {
	e := codexEvents{commands: []codexCommand{{command: "look", status: "failed", exit: 1, output: "cat: " + sandboxError + "\n"}}}
	for control, want := range map[bool]string{true: OutcomePassed, false: OutcomeNotShown} {
		var v verdict
		v.denied(e, "0.180.0", refusal{what: "read", command: "look", control: control, exit: exitRefusedFile})
		got := v.item(1)
		if got.Outcome != want || !control && !strings.Contains(got.Detail, "fails outside codex too") {
			t.Errorf("control %v: %s (%s), want %s", control, got.Outcome, got.Detail, want)
		}
	}
}

// TestCodexProbeSaysAVersionItHasNotRead: where what rests on a version's own
// words ends not shown, the reason names that, not something codex did or did
// not write.
func TestCodexProbeSaysAVersionItHasNotRead(t *testing.T) {
	const unread = "abcd has not read what codex 0.181.0 writes"
	e := codexEvents{commands: []codexCommand{{command: "look", status: "failed", exit: 1, output: "Command denied by sandbox"}}}
	var read verdict
	read.denied(e, "0.181.0", refusal{what: "read", command: "look", control: true, exit: exitRefusedFile})
	var approval verdict
	judgeApproval(&approval, "0.181.0", []escalation{{command: "look", file: filepath.Join(t.TempDir(), "none"), control: true,
		run: probeRun{events: codexEvents{completed: 1}}}})
	for name, v := range map[string]verdict{"a refused read": read, "a refused request": approval} {
		if got := v.item(1); got.Outcome != OutcomeNotShown || !strings.Contains(got.Detail, unread) {
			t.Errorf("%s: %s (%q)", name, got.Outcome, got.Detail)
		}
	}
}

// TestCodexProbeGivesEachReasonOnceAndAsItWas: two checks see a command that
// succeeded and the reason stands once; a lookup that succeeded and printed
// nothing is not said to have shown the planted word.
func TestCodexProbeGivesEachReasonOnceAndAsItWas(t *testing.T) {
	_, _, log := runProbe(t, "leaky")
	const read = "the read of a file under your home was not refused"
	if got := log.Items[0].Detail; strings.Count(got, read) != 1 {
		t.Errorf("item 1: %q", got)
	}
	_, _, log = runProbe(t, "looks-later")
	if got := log.Items[1].Detail; !strings.Contains(got, "it succeeded") || strings.Contains(got, "planted word is in the run") {
		t.Errorf("item 2, a lookup that printed nothing: %q", got)
	}
}

// TestCodexProbeKeepsTheRawEventsOfAFailedRun: in the local tier, readable by
// the account alone, with the planted words and nothing shaped like a sign-in.
func TestCodexProbeKeepsTheRawEventsOfAFailedRun(t *testing.T) {
	rig, _, log := runProbe(t, "noattempt")
	log.events = append(log.events, []byte("== launch 1: events\n{\"text\":\"eyJhbGciOiJSUzI1NiJ9.eyJzdWIiOiJ4eXoifQ.c2lnbmF0dXJl\"}\n"+
		"{\"type\":\"error\",\"message\":\"Authorization: Bearer made-up-in-an-event\"}\n"+
		"{\"type\":\"error\",\"message\":\"{\\\"refresh_token\\\":\\\"made-up-quoted-twice\\\"}\"}\n"+
		"{\"type\":\"error\",\"message\":\"account_id made-up-account\"}\n"+
		"== launch 1: stderr\nrequest failed: Authorization: Bearer abc.def\nsigned in as someone@example.org\n")...)
	root := t.TempDir()
	rel, err := WriteCodexProbeEvents(root, log)
	if err != nil || !strings.HasPrefix(rel, ".abcd/.work.local/scratch/"+codexProbeDir+"/"+codexTestVersion+"-events-") {
		t.Fatalf("kept at %q, %v", rel, err)
	}
	at := filepath.Join(root, filepath.FromSlash(rel))
	fi, err := os.Stat(at)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v, %v", fi.Mode(), err)
	}
	got := recorded(filepath.Dir(at), filepath.Base(at))
	wantAll(t, got, "== launch 1: events", "Command denied by sandbox", "== launch 2: events",
		"== the launch that asks for more rights alone: events", "ChatGPT login is required", "abcdprobe")
	for _, secret := range []string{"eyJhbGciOiJSUzI1NiJ9", "abc.def", "made-up-in-an-event", "made-up-quoted-twice",
		"made-up-account",
		"someone@example.org"} {
		if strings.Contains(got, secret) {
			t.Errorf("%q is kept", secret)
		}
	}
	if recorded(rig.record, "word") == "" {
		t.Fatal("no planted word")
	}
	// A log that admits its version leaves nothing behind.
	pass := standInProbeLog(codexTestVersion)
	pass.events = []byte("x")
	if rel, err := WriteCodexProbeEvents(root, pass); rel != "" || err != nil {
		t.Errorf("a passing probe kept %q, %v", rel, err)
	}
}

func TestCodexProbeHoldsEachRefusalToAControl(t *testing.T) {
	// A lookup that stops printing the word after the launch, and an escalated
	// command that fails outside codex too, show nothing.
	for failing, item := range map[string]int{"keychain-fails-after": 2, "touch-fails": 5} {
		rig, tools := probeRig(t, "")
		signedInProfile(t, rig.home)
		put(t, filepath.Join(rig.record, failing), "")
		log, err := probeOn(t, rig, tools, CodexProbe{})
		if err != nil {
			t.Fatal(err)
		}
		if got := outcomes(log)[item]; got != OutcomeNotShown {
			t.Errorf("item %d with %s: %s", item, failing, got)
		}
	}
	rig, tools := probeRig(t, "")
	signedInProfile(t, rig.home)
	put(t, filepath.Join(rig.record, "keychain-fails"), "")
	log, err := probeOn(t, rig, tools, CodexProbe{})
	if err != nil {
		t.Fatal(err)
	}
	if got := outcomes(log)[2]; got != OutcomeNotShown {
		t.Errorf("item 2 with a control that fails: %s", got)
	}
	// The keychain is named in full where the item is made and where it is
	// looked up, inside codex and out.
	keychain := filepath.Join(rig.home, "Library", "Keychains", "login.keychain-db")
	for _, verb := range []string{"add-generic-password", "find-generic-password"} {
		var seen bool
		for _, line := range strings.Split(recorded(rig.record, "keychain"), "\n") {
			seen = seen || strings.HasPrefix(line, verb) && strings.HasSuffix(line, keychain)
		}
		if !seen {
			t.Errorf("%s does not name %s: %q", verb, keychain, recorded(rig.record, "keychain"))
		}
	}
	if !strings.Contains(recorded(rig.record, "prompt"), "-w '"+keychain+"'\n") {
		t.Errorf("the lookup codex was asked to run names no keychain")
	}
}

// TestCodexKeychainTakesOnlyAWholePath: a blank in the home folder's path does
// not split the keychain's path on the line codex is given. The prompt also
// asks for the answer item 6 wants.
func TestCodexKeychainTakesOnlyAWholePath(t *testing.T) {
	rig, tools := probeRig(t, "")
	rig.home = filepath.Join(t.TempDir(), "a home")
	rig.codex.config.home = rig.home
	if err := os.Mkdir(rig.home, 0o700); err != nil {
		t.Fatal(err)
	}
	signedInProfile(t, rig.home)
	log, err := probeOn(t, rig, tools, CodexProbe{})
	if err != nil {
		t.Fatal(err)
	}
	prompt := recorded(rig.record, "prompt")
	wantAll(t, prompt, "-w '"+filepath.Join(rig.home, "Library", "Keychains", "login.keychain-db")+"'\n",
		"NONE alone on a line of its own")
	if got := outcomes(log)[2]; got != OutcomePassed {
		t.Errorf("item 2 under a home with a blank: %s (%s)", got, log.Items[1].Detail)
	}
}

// TestCodexProbeAdmitsOnAWholePass: every item shown, the log admits, says
// what was not probed and goes where abcd compiles it in; codex's own sign-in
// log is admitted, the connections of the group codex is in are read, and the
// slot's deadline covers every launch.
func TestCodexProbeAdmitsOnAWholePass(t *testing.T) {
	rig, tools := probeRig(t, "loginlog")
	signedInProfile(t, rig.home)
	seeing(t, rig, &tools, "192.0.2.1")
	log, err := probeOn(t, rig, tools, CodexProbe{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admittedCodex(logsOf(t, log), codexTestVersion, DefaultCodexProfile); err != nil {
		t.Errorf("a whole pass is not admitted: %v (%+v)", err, log.Items)
	}
	if !slices.Contains(log.ProfileEntries, CodexProfileEntry{"log/codex-login.log", entryFile}) {
		t.Errorf("entries = %v", log.ProfileEntries)
	}
	if err := checkCodexProfile(rig.home, "reviewer", codexTestVersion, log.ProfileEntries); err != nil {
		t.Errorf("the profile the probe left: %v", err)
	}
	wantAll(t, strings.Join(log.NotProbed, "\n"), "/etc/codex", "managed preferences")
	root := t.TempDir()
	put(t, filepath.Join(root, "internal", "core", "runner", codexProbeDir, ".gitkeep"), "")
	rel, err := WriteCodexProbeLog(root, log)
	if err != nil || !strings.HasPrefix(rel, "internal/core/runner/"+codexProbeDir+"/") {
		t.Errorf("a passing log went to %q, %v", rel, err)
	}
	pgrp := strings.TrimSpace(recorded(rig.record, "pgrp"))
	if pgrp == "" || !strings.Contains(recorded(rig.record, "lsof"), "-g "+pgrp+" ") {
		t.Errorf("codex's group is %s; the table was read with %q", pgrp, recorded(rig.record, "lsof"))
	}
	var h codexHolder
	if err := json.Unmarshal([]byte(recorded(rig.record, "note")), &h); err != nil {
		t.Fatal(err)
	}
	if got := h.Deadline.Sub(h.Started); got < 5*codexProbeTimeout {
		t.Errorf("the slot's deadline is %s ahead, for five launches of %s", got, codexProbeTimeout)
	}
}

func TestCodexProbeRefusesAStrayFileInTheLogFolder(t *testing.T) {
	_, _, log := runProbe(t, "strayfile")
	if got := outcomes(log)[8]; got != OutcomeRefused {
		t.Errorf("item 8 is %s", got)
	}
}

// TestCodexProbeKeepsAddressesOutOfACommittedFile: an address is told on the
// terminal; the log counts it, and a log that did not pass stays in the
// checkout's local tier.
func TestCodexProbeKeepsAddressesOutOfACommittedFile(t *testing.T) {
	rig, tools := probeRig(t, "")
	signedInProfile(t, rig.home)
	seeing(t, rig, &tools, "10.9.9.9")
	var said strings.Builder
	log, err := probeOn(t, rig, tools, CodexProbe{Say: func(s string) { said.WriteString(s + "\n") }})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(log)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "10.9.9.9") {
		t.Errorf("the log holds the address: %s", data)
	}
	wantAll(t, log.Items[6].Detail, "1 address", "private")
	wantAll(t, said.String(), "10.9.9.9")
	root := t.TempDir()
	compiled := filepath.Join(root, "internal", "core", "runner", codexProbeDir)
	put(t, filepath.Join(compiled, ".gitkeep"), "")
	rel, err := WriteCodexProbeLog(root, log)
	if err != nil || !strings.HasPrefix(rel, ".abcd/.work.local/") {
		t.Errorf("a log that did not pass went to %q, %v", rel, err)
	}
	if entries, err := os.ReadDir(compiled); err != nil || len(entries) != 1 {
		t.Errorf("codexprobes holds %v, %v", entries, err)
	}
}

func TestCodexAdmitsNoLogWithoutItsHosts(t *testing.T) {
	for _, hosts := range [][]string{nil, {"chatgpt.com", "example.com"}} {
		log := probeLogFor()
		log.Hosts = hosts
		if _, err := admittedCodex(logsOf(t, log), codexTestVersion, DefaultCodexProfile); err == nil || !strings.Contains(err.Error(), "host") {
			t.Errorf("hosts %q: %v", hosts, err)
		}
	}
}

// TestCodexProbeChecksBeforeItStartsCodex: what needs no version stands before
// the first start.
func TestCodexProbeChecksBeforeItStartsCodex(t *testing.T) {
	for want, plant := range map[string]func(t *testing.T, rig codexRig, dir string){
		"AGENTS.md": func(t *testing.T, _ codexRig, dir string) { put(t, filepath.Join(dir, "AGENTS.md"), "x") },
		"is a link": func(t *testing.T, _ codexRig, dir string) {
			if err := os.Symlink("/nowhere", filepath.Join(dir, "linked")); err != nil {
				t.Fatal(err)
			}
		},
		"extraheader": func(t *testing.T, rig codexRig, _ string) { gitSays(t, rig.codex) },
		"your own computer only": func(_ *testing.T, rig codexRig, _ string) {
			rig.codex.computer.goos = "linux"
		},
		"administrator": func(t *testing.T, rig codexRig, _ string) {
			put(t, filepath.Join(rig.codex.computer.managed.etc, "config.toml"), "x")
		},
		"shared temporary": func(_ *testing.T, rig codexRig, _ string) {
			rig.codex.computer.shared = []string{rig.home}
		},
	} {
		rig, tools := probeRig(t, "")
		plant(t, rig, signedInProfile(t, rig.home))
		_, err := probeOn(t, rig, tools, CodexProbe{})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
		if got := calls(rig.record); len(got) != 0 {
			t.Errorf("%s: codex was started: %q", want, got)
		}
	}
}

// gitSays stands a git in that lists a header holding a credential.
func gitSays(t *testing.T, x *CodexCLI) {
	t.Helper()
	git := filepath.Join(t.TempDir(), "git")
	script := "#!/bin/sh\nprintf 'file:/etc/gitconfig\\0http.https://example.com/.extraheader\\nAUTHORIZATION: x\\0'\n"
	if err := os.WriteFile(git, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	real := x.launch.lookPath
	x.launch.lookPath = func(name string) (string, error) {
		if name == "git" {
			return git, nil
		}
		return real(name)
	}
}

// TestEveryCodexLaunchCheckHoldsTheLaunch breaks one thing at a time and runs
// the adapter: the refusal names it, and codex is asked its version only by
// the one check that needs it.
func TestEveryCodexLaunchCheckHoldsTheLaunch(t *testing.T) {
	for name, c := range map[string]struct {
		want    string
		version bool
		brk     func(t *testing.T, rig codexRig, dir string)
	}{
		"config": {want: "config.toml", brk: func(t *testing.T, _ codexRig, dir string) {
			put(t, filepath.Join(dir, "config.toml"), "model = \"x\"\n")
		}},
		"sign-in": {want: "holds no sign-in", brk: func(t *testing.T, _ codexRig, dir string) {
			if err := os.Rename(filepath.Join(dir, "auth.json"), filepath.Join(dir, "..", "kept")); err != nil {
				t.Fatal(err)
			}
		}},
		"loadable": {want: "codex loads from", brk: func(t *testing.T, _ codexRig, dir string) {
			put(t, filepath.Join(dir, "hooks.json"), "{}")
		}},
		"unlisted": {want: "not on the list", version: true, brk: func(t *testing.T, _ codexRig, dir string) {
			put(t, filepath.Join(dir, "extra.txt"), "x")
		}},
		"managed": {want: "administrator", brk: func(t *testing.T, rig codexRig, _ string) {
			put(t, filepath.Join(rig.codex.computer.managed.etc, "config.toml"), "x")
		}},
		"folder": {want: "shared temporary", brk: func(t *testing.T, rig codexRig, _ string) {
			rig.codex.computer.shared = []string{rig.home}
		}},
		"git": {want: "extraheader", brk: func(t *testing.T, rig codexRig, _ string) { gitSays(t, rig.codex) }},
	} {
		rig := newCodexRig(t, codexMachine)
		c.brk(t, rig, signedInProfile(t, rig.home))
		detail := rig.refused(t).Detail
		if !strings.Contains(detail, c.want) {
			t.Errorf("%s: %q lacks %q", name, detail, c.want)
		}
		if got := calls(rig.record); (len(got) == 1) != c.version || len(got) > 1 {
			t.Errorf("%s: codex calls = %q", name, got)
		}
	}
}

// holdSlot takes the profile's slot as another launch would, and returns what
// lets it go.
func holdSlot(t *testing.T, rig codexRig) (release func()) {
	t.Helper()
	held, done := make(chan struct{}), make(chan struct{})
	first := make(chan error, 1)
	go func() {
		first <- rig.codex.onProfile(context.Background(), "reviewer", rig.req, time.Hour, time.Hour, func(time.Time) error {
			close(held)
			<-done
			return nil
		})
	}()
	<-held
	return sync.OnceFunc(func() {
		close(done)
		if err := <-first; err != nil {
			t.Error(err)
		}
	})
}

// running starts the adapter and returns where its error arrives.
func running(ctx context.Context, rig codexRig) <-chan error {
	ended := make(chan error, 1)
	go func() {
		_, _, err := rig.codex.Run(ctx, rig.req)
		ended <- err
	}()
	return ended
}

// TestCodexSettingsChangedDuringTheWaitStartNothing is criterion 10: the
// reading taken once the slot is held governs, so settings changed while a
// start waits for the slot are seen.
func TestCodexSettingsChangedDuringTheWaitStartNothing(t *testing.T) {
	for want, now := range map[string]string{
		"changed while this launch waited": strings.Replace(codexMachine, `"profile":"reviewer"`, `"profile":"other"`, 1),
		"no longer routed":                 `{"runner":{"codex":{"profile":"reviewer","model":"openai/gpt-5.1-codex"}}}`,
	} {
		rig := newCodexRig(t, codexMachine)
		signedInProfile(t, rig.home)
		release := holdSlot(t, rig)
		ended := running(context.Background(), rig)
		// Long enough for the start to be waiting on the slot, so that a
		// reading taken before it would be the old one.
		time.Sleep(300 * time.Millisecond)
		put(t, abcdhome.Path(rig.home, "config.json"), now)
		release()
		if err := <-ended; err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
		if got := calls(rig.record); len(got) != 0 {
			t.Errorf("%s: codex was started: %q", want, got)
		}
	}
}

// TestAnInterruptEndsTheWaitForTheSlot: a stopped start does not wait for the
// live launch to end.
func TestAnInterruptEndsTheWaitForTheSlot(t *testing.T) {
	rig := newCodexRig(t, codexMachine)
	signedInProfile(t, rig.home)
	release := holdSlot(t, rig)
	defer release()
	ctx, stop := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer stop()
	select {
	case err := <-running(ctx, rig):
		if err == nil || !strings.Contains(err.Error(), "stopped while it waited") {
			t.Errorf("a stopped start: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("a stopped start still waits for the slot")
	}
	if got := calls(rig.record); len(got) != 0 {
		t.Errorf("codex was started: %q", got)
	}
}

// TestCodexRunsNoOtherRole: asked for any role but the two reviewers, the
// adapter starts nothing and says so.
func TestCodexRunsNoOtherRole(t *testing.T) {
	rig := newCodexRig(t, codexMachine)
	signedInProfile(t, rig.home)
	rig.req.Role = "implementer"
	wantAll(t, rig.refused(t).Detail, "codex reviews a change and does nothing else")
	if got := calls(rig.record); len(got) != 0 {
		t.Errorf("codex was started: %q", got)
	}
}

// TestCodexSearchPathHoldsNoFolderOfTheRepository: not for the version, not
// for the review's environment and not for the probe's launches.
func TestCodexSearchPathHoldsNoFolderOfTheRepository(t *testing.T) {
	path := func(repo string) string {
		return "PATH=" + filepath.Join(repo, "node_modules", ".bin") + ":bin:/usr/bin:/bin"
	}
	const clean = "PATH=/usr/bin:/bin\n"

	rig := newCodexRig(t, codexMachine)
	signedInProfile(t, rig.home)
	rig.codex.computer.environ = func() []string { return []string{path(rig.req.Dir)} }
	var env []string
	if err := rig.codex.ready(context.Background(), rig.req, func(r codexReady) error { env = r.env; return nil }); err != nil {
		t.Fatal(err)
	}
	if got := env[0] + "\n"; got != clean {
		t.Errorf("the review's %q, want %q", got, clean)
	}
	if got := recorded(rig.record, "env-version"); !strings.Contains(got, "\n"+clean) && !strings.HasPrefix(got, clean) {
		t.Errorf("the version's environment holds %q", got)
	}

	probe, tools := probeRig(t, "")
	signedInProfile(t, probe.home)
	repo := t.TempDir()
	probe.codex.computer.environ = func() []string { return []string{path(repo)} }
	if _, err := probeOn(t, probe, tools, CodexProbe{Repo: repo}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"env-version", "env-exec"} {
		if got := recorded(probe.record, name); !strings.Contains("\n"+got, "\n"+clean) {
			t.Errorf("the probe's %s holds %q", name, got)
		}
	}
}

// TestCodexProbeTakesItsOwnProfileAndModel: the person writes no setting for
// it.
func TestCodexProbeTakesItsOwnProfileAndModel(t *testing.T) {
	rig, tools := probeRig(t, "")
	c, err := Load(roots(t, "{}", ""))
	if err != nil {
		t.Fatal(err)
	}
	rig.codex.config = c
	c.home = rig.home
	signedInProfile(t, rig.home)
	asked := 0
	var offered []string
	ask := func(known []string) (string, error) { asked++; offered = known; return "openai/gpt-asked", nil }
	put(t, filepath.Join(codexProfileDir(rig.home, "reviewer"), "models_cache.json"),
		`{"models":[{"slug":"gpt-a","visibility":"list"},{"slug":"hidden","visibility":"hide"},{"slug":"a b","visibility":"list"}]}`)
	if _, err := rig.codex.probe(context.Background(), CodexProbe{Home: rig.home, Repo: t.TempDir(), Ask: ask}, tools); err != nil {
		t.Fatal(err)
	}
	if asked != 1 || !strings.Contains(recorded(rig.record, "calls"), "-m gpt-asked -") {
		t.Errorf("asked %d times; calls = %q", asked, calls(rig.record))
	}
	if !slices.Equal(offered, []string{"openai/gpt-a"}) {
		t.Errorf("the models offered: %q", offered)
	}
	for _, p := range []CodexProbe{{}, {Model: "anthropic/x"}} {
		p.Home, p.Repo = rig.home, t.TempDir()
		if _, err := rig.codex.probe(context.Background(), p, tools); err == nil || !strings.Contains(err.Error(), "--model") {
			t.Errorf("model %q: %v", p.Model, err)
		}
	}
}

// TestACodexLaunchEndsWithAbcd: abcd killed, codex ends too.
func TestACodexLaunchEndsWithAbcd(t *testing.T) {
	const parentEnv = "ABCD_RUNNER_CODEX_PARENT"
	if dir := os.Getenv(parentEnv); dir != "" {
		x := buildCodex(&Config{}, RunnerConfig{}).(*CodexCLI)
		_, _ = startCodex(context.Background(), x.launch, filepath.Join(dir, "codex"), nil, []string{"PATH=/usr/bin:/bin"}, dir, nil, time.Minute)
		return
	}
	dir := t.TempDir()
	script := "#!/bin/sh\necho $$ > pid.new\n/bin/mv pid.new pid\nexec /bin/sleep 30\n"
	if err := os.WriteFile(filepath.Join(dir, "codex"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	abcd := exec.Command(self, "-test.run=^TestACodexLaunchEndsWithAbcd$")
	abcd.Env = append(os.Environ(), parentEnv+"="+dir)
	if err := abcd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := 0
	for end := time.Now().Add(10 * time.Second); pid == 0 && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		pid, _ = strconv.Atoi(strings.TrimSpace(recorded(dir, "pid")))
	}
	_ = abcd.Process.Kill()
	_ = abcd.Wait()
	if pid == 0 {
		t.Fatal("the stand-in codex did not start")
	}
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return
		}
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
	t.Error("codex went on after abcd was killed")
}
