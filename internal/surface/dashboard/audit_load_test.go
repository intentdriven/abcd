package dashboard

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The browser audit loads the Playwright the script fetched and checked, by
// path from the folder ABCD_AUDIT_MODULES names, and never one found in a
// node_modules folder above the audit; without an absolute folder named it
// refuses before loading anything.
func TestAuditLoadsOnlyItsCheckedPlaywright(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal("node is not installed: the audit's loading cannot be checked")
	}
	src, err := os.ReadFile(filepath.Join("audit", "audit.js"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write := func(rel, body string) string {
		t.Helper()
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	// A copy found by a lookup through the folders above the audit, and the
	// checked copy the script names.
	write("tree/node_modules/playwright/index.js", "console.log('planted'); process.exit(9);\n")
	audit := write("tree/audit/audit.js", string(src))
	write("checked/playwright/index.js", "console.log('checked'); process.exit(7);\n")

	run := func(modules string) (string, int) {
		t.Helper()
		cmd := exec.Command(node, audit)
		cmd.Dir = filepath.Join(dir, "tree", "audit")
		env := []string{}
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(kv, "NODE_PATH=") && !strings.HasPrefix(kv, "ABCD_AUDIT_MODULES=") && !strings.HasPrefix(kv, "NODE_OPTIONS=") {
				env = append(env, kv)
			}
		}
		if modules != "" {
			env = append(env, "ABCD_AUDIT_MODULES="+modules)
		}
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		code := 0
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else if err != nil {
			t.Fatalf("node: %v", err)
		}
		return string(out), code
	}

	if out, code := run(filepath.Join(dir, "checked")); code != 7 || !strings.Contains(out, "checked") {
		t.Errorf("with the checked folder named, the audit loaded something else: exit %d, %q", code, out)
	}
	for _, modules := range []string{"", filepath.Join("..", "..", "checked")} {
		out, code := run(modules)
		if strings.Contains(out, "planted") || code != 2 || !strings.Contains(out, "ABCD_AUDIT_MODULES") {
			t.Errorf("with ABCD_AUDIT_MODULES=%q the audit did not refuse before loading: exit %d, %q", modules, code, out)
		}
	}
}

// errorLogDriver files errors into the audit's error log (audit/errors.js,
// whose path is its one argument) around shots, in each engine, and prints
// what the log kept as the page's and what it set apart. The errors are
// named by when they arrived, never by words a check could match.
const errorLogDriver = `'use strict';
const { errorLog } = require(process.argv[2]);
(async () => {
  const out = {};
  for (const engine of ['webkit', 'chromium']) {
    const log = errorLog(engine);
    log.record('before');
    await log.shot(async () => { log.record('shot1-first'); log.record('shot1-second'); });
    log.record('between');
    await log.shot(async () => {}, async () => { log.record('shot2-flushed'); });
    await log.shot(async () => {});
    log.record('after-quiet-shot');
    try { await log.shot(async () => { throw new Error('the shot failed'); }); } catch (e) {}
    log.record('after-failed-shot');
    let nested = false;
    await log.shot(async () => { try { await log.shot(async () => {}); } catch (e) { nested = true; } });
    out[engine] = { page: log.page, setApart: log.setApart, nested };
  }
  console.log(JSON.stringify(out));
})().catch((e) => { console.error(e); process.exit(1); });
`

// The audit reads the page's errors apart from the one refusal each WebKit
// screenshot causes. Playwright's WebKit screenshot puts a style element into
// the page before every shot, whatever the shot's options, and the board's
// content security policy refuses it: WebKit reports that refusal as a page
// error, which failed every WebKit frame of a page that applies no style of
// its own. In WebKit the first error that arrives during a shot, its flush
// included, is that shot's; a second in the same shot, every error outside a
// shot, and every error in Chromium (whose shots add nothing) is the page's.
func TestAuditSetsEachWebKitShotsRefusalApart(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal("node is not installed: the audit's error log cannot be checked")
	}
	lib, err := filepath.Abs(filepath.Join("audit", "errors.js"))
	if err != nil {
		t.Fatal(err)
	}
	driver := filepath.Join(t.TempDir(), "driver.js")
	if err := os.WriteFile(driver, []byte(errorLogDriver), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(node, driver, lib).CombinedOutput()
	if err != nil {
		t.Fatalf("the driver failed: %v\n%s", err, out)
	}
	var got map[string]struct {
		Page     []string `json:"page"`
		SetApart []string `json:"setApart"`
		Nested   bool     `json:"nested"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("the driver printed %q: %v", out, err)
	}
	want := map[string][2][]string{
		"webkit": {
			{"before", "shot1-second", "between", "after-quiet-shot", "after-failed-shot"},
			{"shot1-first", "shot2-flushed"},
		},
		"chromium": {
			{"before", "shot1-first", "shot1-second", "between", "shot2-flushed", "after-quiet-shot", "after-failed-shot"},
			{},
		},
	}
	for engine, w := range want {
		g := got[engine]
		if strings.Join(g.Page, ",") != strings.Join(w[0], ",") {
			t.Errorf("%s: the page's errors were %q, want %q", engine, g.Page, w[0])
		}
		if strings.Join(g.SetApart, ",") != strings.Join(w[1], ",") {
			t.Errorf("%s: the errors set apart were %q, want %q", engine, g.SetApart, w[1])
		}
		if !g.Nested {
			t.Errorf("%s: a shot inside a shot was not refused", engine)
		}
	}
}

// The audit takes every shot through the error log and every page error
// into it, and reads the page's errors at the end of the run, after the fog
// checks and their shots, so no part of the run goes unread.
func TestAuditReadsThePagesErrorsThroughItsLog(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("audit", "audit.js"))
	if err != nil {
		t.Fatal(err)
	}
	js := string(src)
	if n := strings.Count(js, ".screenshot("); n != 1 {
		t.Errorf("the audit calls screenshot %d times, want once, inside shoot", n)
	}
	shootFn := regexp.MustCompile(`(?s)\nfunction shoot\(page, file\) \{\n(.*?)\n\}\n`).FindStringSubmatch(js)
	if shootFn == nil || !strings.Contains(shootFn[1], "logs.get(page).shot(") || !strings.Contains(shootFn[1], ".screenshot(") {
		t.Errorf("shoot does not take its screenshot as one shot of the page's error log")
	}
	for _, want := range []string{
		"page.on('pageerror', (e) => errors.record(String(e)));",
		"page.on('console', (m) => { if (m.type() === 'error') errors.record(m.text()); });",
		"logs.set(page, errors);",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("the audit does not hold %q", want)
		}
	}
	if regexp.MustCompile(`errors\.push\(`).MatchString(js) {
		t.Errorf("the audit files an error past its log")
	}
	fog := strings.Index(js, "await checkFog(page")
	read := strings.Index(js, "ok('the page reports no error', errors.page.length === 0")
	if fog < 0 || read < 0 || read < fog {
		t.Errorf("the page's errors are not read from the log after the fog checks (fog at %d, read at %d)", fog, read)
	}
}
