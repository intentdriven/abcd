package lint_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The dashboard's browser audit (spc-2610040741034208 D27,
// dcn-2612041900303407) downloads Playwright and two browsers each run, so it
// is part of no gate: `make dashboard-audit` runs it by hand, and an optional
// job in site-screenshots.yml runs it on a change to the dashboard. These
// tests hold that, and hold the script to what it may trust.

const (
	dashboardAuditScript   = "scripts/dashboard-audit.sh"
	dashboardAuditWorkflow = ".github/workflows/site-screenshots.yml"
)

// TestDashboardAuditStaysOutOfTheGates: in the Makefile only the audit's own
// rule (its target, its one recipe line and the .PHONY list) names it, so no
// gate's prerequisites or recipe, nor a variable a gate expands, reaches it;
// no other workflow, script or ruleset mirror names it, so no required check
// or gate script runs it.
func TestDashboardAuditStaysOutOfTheGates(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	mentions := regexp.MustCompile(`dashboard-audit`)
	allowed := map[string]bool{
		"dashboard-audit:":             true,
		"\tscripts/dashboard-audit.sh": true,
	}
	inPhony := false
	for i, line := range strings.Split(readRepoFile(t, root, "Makefile"), "\n") {
		if strings.HasPrefix(line, ".PHONY:") {
			inPhony = true
		}
		phony := inPhony
		if inPhony && !strings.HasSuffix(line, "\\") {
			inPhony = false
		}
		if !mentions.MatchString(line) || strings.HasPrefix(strings.TrimSpace(line), "#") || phony || allowed[line] {
			continue
		}
		t.Errorf("Makefile:%d names the dashboard audit outside its own rule, so a gate can reach it: %s", i+1, line)
	}

	check := func(dir, keep string) {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			rel := dir + "/" + e.Name()
			if e.IsDir() || rel == keep {
				continue
			}
			if mentions.MatchString(readRepoFile(t, root, rel)) {
				t.Errorf("%s names the dashboard audit; only %s and %s run it", rel, dashboardAuditWorkflow, "make dashboard-audit")
			}
		}
	}
	check(".github/workflows", dashboardAuditWorkflow)
	check("scripts", dashboardAuditScript)
	check(".abcd/work/rulesets", "")
}

// TestDashboardAuditTrustsOnlyItsPinsAndTheRunner: the script runs no package
// install (so no package script runs), fetches the two packages of the
// workflow's pin and checks each against an integrity recorded for that very
// version; it keys what a runner may skip or install on GITHUB_ACTIONS, which
// the runner sets, never on a CI variable any shell may carry; and on a
// runner it fails when an engine asked for did not run.
func TestDashboardAuditTrustsOnlyItsPinsAndTheRunner(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	script := readRepoFile(t, root, dashboardAuditScript)
	code := dashboardShellCode(script)

	for _, re := range []string{`\bnpm\s+(install|i|ci|exec|x)\b`, `\bnpx\b`, `\byarn\b`, `\bpnpm\b`} {
		if m := regexp.MustCompile(re).FindString(code); m != "" {
			t.Errorf("%s runs a package install or runner (%q): a package's scripts could run as the person", dashboardAuditScript, m)
		}
	}
	if m := regexp.MustCompile(`\$\{?CI\b`).FindString(code); m != "" {
		t.Errorf("%s reads %q: an ambient CI variable must decide nothing; key on GITHUB_ACTIONS", dashboardAuditScript, m)
	}
	if !regexp.MustCompile(`"\$\{GITHUB_ACTIONS:-\}" = "true"`).MatchString(code) {
		t.Errorf("%s does not key the runner's choices on GITHUB_ACTIONS", dashboardAuditScript)
	}

	pin := regexp.MustCompile(`(?m)^\s*PLAYWRIGHT_VERSION:\s*'([0-9.]+)'`).FindStringSubmatch(readRepoFile(t, root, dashboardAuditWorkflow))
	if pin == nil {
		t.Fatalf("%s pins no PLAYWRIGHT_VERSION", dashboardAuditWorkflow)
	}
	recorded := regexp.MustCompile(`(?m)^integrity_for="([0-9.]+)"$`).FindStringSubmatch(code)
	if recorded == nil || recorded[1] != pin[1] {
		t.Errorf("%s records integrity for %v, and the workflow pins %s: record the pinned version's values", dashboardAuditScript, recorded, pin[1])
	}
	for _, name := range []string{"integrity_playwright", "integrity_playwright_core"} {
		if !regexp.MustCompile(`(?m)^` + name + `="sha512-[A-Za-z0-9+/]{86}=="$`).MatchString(code) {
			t.Errorf("%s holds no sha512 value for %s", dashboardAuditScript, name)
		}
	}
	if !strings.Contains(code, "openssl dgst -sha512") || !regexp.MustCompile(`if \[ "\$got" != "\$want" \]; then\n[^\n]*\n\s*exit 1`).MatchString(code) {
		t.Errorf("%s does not check each download against its recorded integrity before using it", dashboardAuditScript)
	}
	if !regexp.MustCompile(`if \[ "\$on_runner" = "true" \] && \[ "\$status" -eq 0 \]; then\n\s*if \[ "\$ready" != "\$engines" \] \|\| grep -q '"skipped"'`).MatchString(code) {
		t.Errorf("%s does not fail on a runner when an engine asked for did not run", dashboardAuditScript)
	}
}

// The audit's work folder is made fresh for each run, private, under
// ~/.abcd.noindex/dashboard-audit; the script refuses a HOME that is not
// absolute, and refuses each of those two folders, before it makes anything
// beneath it, when it is a link, another account's, or writable by group or
// other, so no folder above the unpacked Playwright is anyone else's to
// write. The audit is handed that copy by path, never a lookup path.
func TestDashboardAuditWorksInAPrivateFolderOfItsOwn(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	code := dashboardShellCode(readRepoFile(t, root, dashboardAuditScript))
	for _, re := range []string{`case \$home in\n/\*\) ;;\n\*\)\n[^\n]*\n\s*exit 2`,
		`(?m)^store="\$home/\.abcd\.noindex"\nruns="\$store/dashboard-audit"$`,
		`for dir in "\$store" "\$runs"; do\n\s*if \[ ! -e "\$dir" \] && \[ ! -L "\$dir" \]; then\n\s*mkdir -m 700 "\$dir"\n\s*fi\n\s*if \[ -L "\$dir" \] \|\| \[ ! -d "\$dir" \] \|\| \[ ! -O "\$dir" \] \|\| \[ -n "\$\(find "\$dir" -maxdepth 0 \\\( -perm -020 -o -perm -002 \\\) -print\)" \]; then\n[^\n]*\n\s*exit 2`,
		`(?m)^\s*chmod 700 "\$runs"$`,
		`(?m)^\s*work="\$\(mktemp -d "\$runs/run\.XXXXXX"\)"$`,
		`"\$runs"/run\.\*\) rm -rf -- "\$work" ;;`,
		`ABCD_AUDIT_MODULES="\$work/node/node_modules" node internal/surface/dashboard/audit/audit\.js`,
	} {
		if !regexp.MustCompile(re).MatchString(code) {
			t.Errorf("%s does not hold %s", dashboardAuditScript, re)
		}
	}
	if strings.Index(code, `for dir in "$store" "$runs"`) > strings.Index(code, `mktemp -d`) {
		t.Errorf("%s makes its work folder before it checks the folders above it", dashboardAuditScript)
	}
	for _, re := range []string{`TMPDIR`, `/tmp\b`, `NODE_PATH`, `mkdir -p "\$(runs|store)"`} {
		if m := regexp.MustCompile(re).FindString(code); m != "" {
			t.Errorf("%s uses %q: the work folder and the module folder are its own", dashboardAuditScript, m)
		}
	}
	audit := readRepoFile(t, root, filepath.Join("internal", "surface", "dashboard", "audit", "audit.js"))
	if m := regexp.MustCompile(`require\(\s*['"]playwright['"]\s*\)`).FindString(audit); m != "" {
		t.Errorf("audit.js loads Playwright by name (%s): it loads the checked copy by path", m)
	}
}

// dashboardShellCode is a shell script with its comment lines dropped.
func dashboardShellCode(script string) string {
	var keep []string
	for _, line := range strings.Split(script, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		keep = append(keep, line)
	}
	return strings.Join(keep, "\n")
}
