package dashboard

import (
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

// screenshotCall is one call of Playwright's screenshot in the audit, with
// its options object.
var screenshotCall = regexp.MustCompile(`\.screenshot\(\s*(\{[^{}]*\})?`)

// screenshotsAddNothing reports each screenshot call in js that leaves the
// caret to Playwright's default or does not say so in its own options.
func screenshotsAddNothing(js string) []string {
	var bad []string
	for _, m := range screenshotCall.FindAllStringSubmatch(js, -1) {
		if !regexp.MustCompile(`\bcaret\s*:\s*'initial'`).MatchString(m[1]) {
			bad = append(bad, m[0])
		}
	}
	return bad
}

// The audit's shots add nothing to the page. Left to its default, a
// Playwright screenshot hides the caret by putting a style element into the
// page; the board's content security policy refuses it, and WebKit reports
// the refusal as the page's own error, so the audit failed a page that
// applies no style of its own. Every shot keeps the caret as it is.
func TestAuditShotsPutNoStyleIntoThePage(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("audit", "audit.js"))
	if err != nil {
		t.Fatal(err)
	}
	js := string(src)
	if n := len(screenshotCall.FindAllString(js, -1)); n == 0 {
		t.Fatal("the audit takes no screenshot: the scan has nothing to read")
	}
	if bad := screenshotsAddNothing(js); len(bad) > 0 {
		t.Errorf("a screenshot leaves Playwright to put a style into the page:\n%s", strings.Join(bad, "\n"))
	}
	// The scan is armed: a shot left to the default is refused, and one
	// that keeps the caret passes.
	for _, probe := range []string{
		"await page.screenshot({ path: p });",
		"await page.screenshot();",
		"await page.screenshot({ path: p, caret: 'hide' });",
		"await el.screenshot({ path: p });",
	} {
		if len(screenshotsAddNothing(probe)) == 0 {
			t.Errorf("the scan let %q through", probe)
		}
	}
	if bad := screenshotsAddNothing("await page.screenshot({ path: p, caret: 'initial' });"); len(bad) != 0 {
		t.Errorf("the scan refused a shot that keeps the caret: %q", bad)
	}
}
