package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// The tests in this file are iss-2612160104546713: every opencode launch,
// pinned or not, runs under a configuration sealed for it that gives access to
// its own brief's and receipt's folders alone and keeps a refused path from
// ending the session, and never over a denial of the person's. The fake plays
// opencode's side; opencode_live_test.go holds the same against the real one.

// sealedText is the sealed configuration of a run with the given provider
// block ("" for none) granted folders, byte for byte.
func sealedText(provider string, folders ...string) string {
	b := `{"$schema":"https://opencode.ai/config.json",`
	if provider != "" {
		b += `"provider":` + provider + `,`
	}
	if len(folders) > 0 {
		var g []string
		for _, f := range folders {
			g = append(g, `"`+f+`/?":"allow"`)
		}
		b += `"permission":{"external_director?":{` + strings.Join(g, ",") + `}},`
	}
	return b + `"experimental":{"continue_loop_on_deny":true}}` + "\n"
}

// sealedSeen is the configuration the fake opencode's run read.
func (f fakeEnv) sealedSeen(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(f.log, "opencode.config.json"))
	if err != nil {
		t.Fatalf("the run read no sealed configuration: %v", err)
	}
	return string(raw)
}

// rulesAsked reports whether opencode was asked for the run's rules.
func (f fakeEnv) rulesAsked() bool {
	_, err := os.Stat(filepath.Join(f.log, "rules.argv.json"))
	return err == nil
}

// TestAnUnpinnedOpenCodeRunIsGrantedItsOwnFolderAlone: the configuration of a
// run with no pin is the grant and the setting that outlives a refusal, whole;
// the file is private, outside the repository and gone when the run ends; and
// the rules were asked for under the same configuration, before the grant.
func TestAnUnpinnedOpenCodeRunIsGrantedItsOwnFolderAlone(t *testing.T) {
	f := newFake(t, "ok", OpenCode)
	if _, _, err := newOpenCode("openrouter/"+orModel).Run(context.Background(), f.request("ruthless-reviewer")); err != nil {
		t.Fatal(err)
	}
	if got, want := f.sealedSeen(t), sealedText("", f.lane); got != want {
		t.Fatalf("sealed configuration =\n%s\nwant\n%s", got, want)
	}
	if mode, _ := os.ReadFile(filepath.Join(f.log, "opencode.config.mode")); string(mode) != "600 700" {
		t.Fatalf("file and directory modes = %s, want 600 700", mode)
	}
	cfg, _ := envValue(envOf(t, f, OpenCode+".env"), "OPENCODE_CONFIG")
	if !filepath.IsAbs(cfg) || strings.HasPrefix(cfg, f.repo+string(filepath.Separator)) {
		t.Fatalf("OPENCODE_CONFIG = %q, want a file of the run's own outside the repository", cfg)
	}
	if _, err := os.Stat(filepath.Dir(cfg)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the run's configuration directory outlived it: %v", err)
	}
	if asked, _ := envValue(envOf(t, f, "rules.env"), "OPENCODE_CONFIG"); asked != cfg {
		t.Errorf("the rules were asked for with OPENCODE_CONFIG = %q, want the run's own", asked)
	}
}

// TestAReceiptInAFolderOfItsOwnIsGrantedToo: a brief and a receipt in two
// folders are granted one each; a folder inside the directory the run works
// in needs no grant, and a run with none is not asked for its rules.
func TestAReceiptInAFolderOfItsOwnIsGrantedToo(t *testing.T) {
	f := newFake(t, "ok", OpenCode)
	req := f.request("ruthless-reviewer")
	out := filepath.Join(filepath.Dir(f.lane), "out")
	if err := os.Mkdir(out, 0o700); err != nil {
		t.Fatal(err)
	}
	req.Receipt = filepath.Join(out, "receipt.json")
	if _, _, err := newOpenCode("").Run(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if got, want := f.sealedSeen(t), sealedText("", f.lane, out); got != want {
		t.Fatalf("sealed configuration =\n%s\nwant\n%s", got, want)
	}

	f = newFake(t, "ok", OpenCode)
	req = f.request("ruthless-reviewer")
	req.Dir = realPath(f.repo)
	req.Brief, req.Receipt = filepath.Join(req.Dir, "brief.md"), filepath.Join(req.Dir, "out", "receipt.json")
	if _, _, err := newOpenCode("").Run(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if got, want := f.sealedSeen(t), sealedText(""); got != want {
		t.Fatalf("sealed configuration =\n%s\nwant\n%s", got, want)
	}
	if f.rulesAsked() {
		t.Error("a run that needs no grant was asked for its rules")
	}
}

// TestTheGrantNeverOverridesThePersonsOwnRules: a folder the person's own
// rules deny refuses the run before its model is started, naming the
// permission; one they allow is granted nothing, so nothing of theirs is
// written over; and a denial of some other folder changes nothing.
func TestTheGrantNeverOverridesThePersonsOwnRules(t *testing.T) {
	rule := func(permission, pattern, action string) string {
		raw, _ := json.Marshal(map[string]string{"permission": permission, "pattern": pattern, "action": action})
		return "," + string(raw)
	}
	for _, c := range []struct {
		name            string
		rules           func(lane string) string
		refused, grants bool
	}{
		{"denied outright", func(string) string { return rule("external_directory", "*", "deny") }, true, false},
		{"every permission denied", func(string) string { return rule("*", "*", "deny") }, true, false},
		{"a parent denied", func(lane string) string { return rule("external_directory", filepath.Dir(lane)+"/*", "deny") }, true, false},
		{"allowed, then denied", func(lane string) string {
			return rule("external_directory", "*", "allow") + rule("external_directory", lane+"/*", "deny")
		}, true, false},
		{"denied, then allowed", func(lane string) string {
			return rule("external_directory", "*", "deny") + rule("external_directory", lane+"/*", "allow")
		}, false, false},
		{"everything allowed", func(string) string { return rule("*", "*", "allow") }, false, false},
		{"another folder denied", func(string) string { return rule("external_directory", "/srv/private/*", "deny") }, false, true},
		{"asked about", func(string) string { return rule("external_directory", "*", "ask") }, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFake(t, "ok", OpenCode)
			t.Setenv(fakeRulesEnv, c.rules(f.lane))
			_, _, err := newOpenCode("").Run(context.Background(), f.request("ruthless-reviewer"))
			if c.refused {
				var fl *Failure
				if !errors.As(err, &fl) || fl.Reason != ReasonFailed || !strings.Contains(fl.Detail, "external_directory") ||
					!strings.Contains(fl.Detail, "denies") {
					t.Fatalf("err = %v, want a refusal naming the denial", err)
				}
				if f.launched(OpenCode) {
					t.Fatal("opencode was launched")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := sealedText("")
			if c.grants {
				want = sealedText("", f.lane)
			}
			if got := f.sealedSeen(t); got != want {
				t.Fatalf("sealed configuration =\n%s\nwant\n%s", got, want)
			}
		})
	}
}

// TestAGrantThatDoesNotDecideRefusesTheRun: opencode reads the person's rules
// for the agent itself, and some of their files, after the sealed
// configuration, so a question there decides over the grant and would end in
// a rejected brief. The run is refused before its model is started, naming the
// folder and the permission.
func TestAGrantThatDoesNotDecideRefusesTheRun(t *testing.T) {
	f := newFake(t, "ok", OpenCode)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv(fakeAgentRulesEnv, `,{"permission":"external_directory","pattern":"*","action":"ask"}`)
	_, _, err := newOpenCode("").Run(context.Background(), f.request("ruthless-reviewer"))
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonFailed {
		t.Fatalf("err = %v, want a refusal", err)
	}
	for _, want := range []string{fsutil.RedactHome(f.lane), "external_directory", "agent.build.permission"} {
		if !strings.Contains(fl.Detail, want) {
			t.Errorf("the refusal does not name %q: %s", want, fl.Detail)
		}
	}
	if f.launched(OpenCode) {
		t.Fatal("opencode was launched")
	}
	if entries, _ := os.ReadDir(tmp); len(entries) != 0 {
		t.Fatalf("the sealed configuration outlived the refusal: %v", entries)
	}
}

// TestAFolderThatCannotBeGrantedAloneRefusesTheRun: a folder whose name
// opencode would read as a pattern or a substitution is refused before its
// model is started, the brief's and the receipt's alike, unless the person's
// own rules allow it and no grant is written.
func TestAFolderThatCannotBeGrantedAloneRefusesTheRun(t *testing.T) {
	for i, name := range []string{"a*b", "a?b", "{env:HOME}", "{file:x}", `a\b`, "a\nb"} {
		for _, which := range []string{"brief", "receipt"} {
			for _, allowed := range []bool{false, true} {
				// Numbered, not named: the test's own temporary folder takes
				// its name from the subtest's.
				t.Run(fmt.Sprintf("%s %d allowed %v", which, i, allowed), func(t *testing.T) {
					f := newFake(t, "ok", OpenCode)
					tmp := t.TempDir()
					t.Setenv("TMPDIR", tmp)
					if allowed {
						t.Setenv(fakeRulesEnv, `,{"permission":"external_directory","pattern":"*","action":"allow"}`)
					}
					_, _, err := newOpenCode("").Run(context.Background(), f.inFolder(t, name, which))
					if entries, _ := os.ReadDir(tmp); len(entries) != 0 {
						t.Errorf("the sealed configuration outlived the run: %v", entries)
					}
					if allowed {
						if err != nil {
							t.Fatalf("a folder the person allows was refused: %v", err)
						}
						if got, want := f.sealedSeen(t), sealedText(""); got != want {
							t.Fatalf("sealed configuration =\n%s\nwant\n%s", got, want)
						}
						return
					}
					var fl *Failure
					if !errors.As(err, &fl) || fl.Reason != ReasonFailed || !strings.Contains(fl.Detail, "the run's "+which) {
						t.Fatalf("err = %v, want a refusal naming the %s's folder %q", err, which, name)
					}
					if f.launched(OpenCode) {
						t.Fatal("opencode was launched")
					}
				})
			}
		}
	}
}

// TestAFolderNamedWithSquareBracketsIsGranted: opencode reads a bracket in a
// pattern as itself.
func TestAFolderNamedWithSquareBracketsIsGranted(t *testing.T) {
	f := newFake(t, "ok", OpenCode)
	req := f.inFolder(t, "a[b]c", "brief")
	if _, _, err := newOpenCode("").Run(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if got, want := f.sealedSeen(t), sealedText("", f.lane, filepath.Dir(req.Brief)); got != want {
		t.Fatalf("sealed configuration =\n%s\nwant\n%s", got, want)
	}
}

// inFolder is f's request with its brief or its receipt, as which says, in a
// folder called name under the lane's.
func (f fakeEnv) inFolder(t *testing.T, name, which string) Request {
	t.Helper()
	req := f.request("ruthless-reviewer")
	folder := filepath.Join(f.lane, name)
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if which == "receipt" {
		req.Receipt = filepath.Join(folder, "receipt.json")
		return req
	}
	raw, err := os.ReadFile(req.Brief)
	if err != nil {
		t.Fatal(err)
	}
	req.Brief = filepath.Join(folder, "brief.md")
	if err := os.WriteFile(req.Brief, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return req
}

// TestARunWhoseRulesAreNotReadIsNotStarted: an opencode that does not answer
// for its rules could be one the person denied the folder, so nothing is
// granted and the run is refused.
func TestARunWhoseRulesAreNotReadIsNotStarted(t *testing.T) {
	f := newFake(t, "ok", OpenCode)
	t.Setenv(fakeRulesEnv, "none")
	_, _, err := newOpenCode("").Run(context.Background(), f.request("ruthless-reviewer"))
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonFailed || !strings.Contains(fl.Detail, "permission rules") {
		t.Fatalf("err = %v, want a refusal naming the rules", err)
	}
	if f.launched(OpenCode) {
		t.Fatal("opencode was launched")
	}
}

// TestOpenCodeMatchReadsPatternsAsOpenCodeDoes: the reading the grant and the
// person's rules are judged by, and the grant's own reach: the question for
// the folder itself, and not one for a folder beside, above or inside it.
func TestOpenCodeMatchReadsPatternsAsOpenCodeDoes(t *testing.T) {
	for _, c := range []struct {
		s, pattern string
		want       bool
	}{
		{"external_directory", "external_director?", true},
		{"edit", "external_director?", false},
		{"/a/b/*", "/a/b/?", true},
		{"/a/b/c/*", "/a/b/?", false},
		{"/a[b]c/*", "/a[b]c/?", true},
		{"/ab/*", "/a[b]/?", false},
		{"/a/bc/*", "/a/b/?", false},
		{"/a/*", "/a/b/?", false},
		{"/a/b/c/*", "/a/*", true},
		{"/a/b/*", "*", true},
		{"/a+b/(c)/*", "/a+b/(c)/*", true},
		{"/aab/c/*", "/a+b/c/*", false},
		{"git", "git *", true},
		{"git push", "git *", true},
		{"github", "git *", false},
		{"/a/b/*", `\a\b\*`, true},
	} {
		if got := openCodeMatch(c.s, c.pattern); got != c.want {
			t.Errorf("openCodeMatch(%q, %q) = %v, want %v", c.s, c.pattern, got, c.want)
		}
	}
}
