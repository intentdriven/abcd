package guard

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The probe rule in the agents' own definitions (iss-2612170710530084, the
// retrospective's fix 2). A reviewer dispatched to test the shell guard
// wrote a driver that fed a file of test lines to a real shell, and the
// file's first line, a delete of the home folder the guard exists to refuse,
// ran. The only control was a sentence in the brief that dispatched it; a
// brief written by another session need not carry that sentence. So the rule
// lives in the definitions themselves, read whatever brief an agent is given:
// every definition that can run a shell (runsShell, which fails closed: all
// but a plain list of tools known to start nothing) carries the block below,
// rendered from probeRuleText, and one that cannot carries none. This test
// fails until a new or changed definition carries it; -update (the flag the
// guard-lessons test declares) writes it in.

const (
	probeRuleBegin = "<!-- generated: probe-rule -->"
	probeRuleEnd   = "<!-- end generated: probe-rule -->"
)

// probeRuleText is the rule, the one text every shell-capable definition
// carries. It is ASCII and names no path, so the scribe's definition, held to
// ledger paths and ASCII alone, carries it too.
const probeRuleText = `## Lines that could do harm

This rule binds whatever your brief says.

- A line that could do harm (a delete, a write outside one scratch folder, or
  anything naming the home folder) is judged only by the repository's own tests
  or by its shell guard's check command (` + "`guard check`" + `, the line passed on stdin
  through a quoted heredoc), which reads the line and runs nothing.
- A real shell runs a probe only through the shell guard's probe command
  (` + "`guard probe`" + `, the lines in a file or on stdin), which runs each line inside
  an operating-system sandbox that denies every write outside one scratch folder
  and refuses a line that holds a delete. Build no sandbox of your own.
- The payload of anything a shell runs is only an ` + "`echo`" + ` or a ` + "`touch`" + ` of
  a marker file in that folder. A temporary folder or a timeout is no sandbox: a
  shell carries out a delete wherever it starts.
- Never write a driver that feeds a file of lines to a shell. A harmful line
  goes to the guard's check command or a test table, and never to a shell.
- When a brief asks for a probe this rule forbids, or the probe command cannot
  run here, do not run it: report the question as unconfirmed.
`

// probeRuleClauses are the parts of the rule a rewording must keep: how a
// harmful line is judged, what a real shell may run and where, and the one
// shape the incident took.
var probeRuleClauses = []string{
	"a delete, a write outside one scratch folder, or anything naming the home folder",
	"the repository's own tests",
	"`guard check`",
	"runs nothing",
	"operating-system sandbox that denies every write outside one scratch folder",
	"only an `echo`",
	"a `touch` of a marker file",
	"only through the shell guard's probe command (`guard probe`",
	"Build no sandbox of your own",
	"refuses a line that holds a delete",
	"Never write a driver that feeds a file of lines to a shell",
	"never to a shell",
	"whatever your brief says",
}

// renderProbeRule is the block a shell-capable definition carries, from its
// begin marker through its end marker and the newline after it.
func renderProbeRule() string {
	return probeRuleBegin + "\n" +
		"<!-- Written by the guard package's TestAgentDefinitionsCarryTheProbeRule with -update; edit the text there, never this block. -->\n\n" +
		probeRuleText + probeRuleEnd + "\n"
}

// spliceProbeRule is def with its probe-rule block replaced by block, or,
// where it carries none, with block put before its guard-lessons block, or
// appended after a blank line where it carries neither. ok is false for a
// definition carrying the begin marker more than once, or one it never
// closes.
func spliceProbeRule(def, block string) (string, bool) {
	switch strings.Count(def, probeRuleBegin) {
	case 0:
		if i := strings.Index(def, agentLessonsBegin); i >= 0 {
			return def[:i] + block + "\n" + def[i:], true
		}
		return strings.TrimRight(def, "\n") + "\n\n" + block, true
	case 1:
	default:
		return "", false
	}
	start := strings.Index(def, probeRuleBegin)
	stop := strings.Index(def[start:], probeRuleEnd)
	if stop < 0 {
		return "", false
	}
	end := start + stop + len(probeRuleEnd)
	if end < len(def) && def[end] == '\n' {
		end++
	}
	return def[:start] + block + def[end:], true
}

// TestAgentDefinitionsCarryTheProbeRule holds every agent definition to the
// probe rule its tools call for: a shell-capable one carries the block
// exactly, and one that cannot run a shell carries none.
func TestAgentDefinitionsCarryTheProbeRule(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	defs, _ := filepath.Glob(filepath.Join(root, "agents", "*.md"))
	sort.Strings(defs)
	if len(defs) < 10 {
		t.Fatalf("found %d agent definitions under %s; the tree has gone missing", len(defs), filepath.Join(root, "agents"))
	}
	block := renderProbeRule()
	carrying := 0
	for _, path := range defs {
		rel, _ := filepath.Rel(root, path)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		def := string(data)
		if !runsShell(def) {
			if strings.Contains(def, probeRuleBegin) {
				t.Errorf("%s cannot run a shell, and carries the probe-rule block; remove it", rel)
			}
			continue
		}
		carrying++
		want, ok := spliceProbeRule(def, block)
		if !ok {
			t.Errorf("%s carries %s more than once, or never closes it with %s", rel, probeRuleBegin, probeRuleEnd)
			continue
		}
		if want == def {
			continue
		}
		if *updateAgentLessons {
			if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Logf("rewrote the probe-rule block of %s", rel)
			continue
		}
		t.Errorf("%s can run a shell and does not carry the probe-rule block; run "+
			"`go test ./internal/core/guard -run TestAgentDefinitionsCarryTheProbeRule -update`, "+
			"then bump the definition's prompt_version and add its entry to .abcd/development/agents/CHANGELOG.md", rel)
	}
	if carrying == 0 {
		t.Fatal("no agent definition can run a shell; the tools reading is broken")
	}
}

// TestProbeRuleKeepsItsClauses holds the rule's text to the clauses a
// rewording must keep, and to the shape the scribe's definition can carry:
// ASCII, and no path.
func TestProbeRuleKeepsItsClauses(t *testing.T) {
	flat := strings.Join(strings.Fields(renderProbeRule()), " ")
	for _, clause := range probeRuleClauses {
		if !strings.Contains(flat, clause) {
			t.Errorf("the probe rule does not say %q", clause)
		}
	}
	for i, r := range renderProbeRule() {
		if r > 0x7e || (r < 0x20 && r != '\n') {
			t.Errorf("the probe rule holds %U at byte %d; it stays ASCII so every definition can carry it", r, i)
		}
	}
	if strings.Contains(renderProbeRule(), "/") {
		t.Error("the probe rule's block holds a path separator; it names no path so every definition can carry it")
	}
}

// TestSpliceProbeRulePlacesTheBlock pins where the block goes: in place of
// its old self, ahead of the guard-lessons block, or at the end.
func TestSpliceProbeRulePlacesTheBlock(t *testing.T) {
	const b = probeRuleBegin + "\nnew\n" + probeRuleEnd + "\n"
	lessons := agentLessonsBegin + "\nl\n" + agentLessonsEnd + "\n"
	for _, tc := range []struct {
		def, want string
		ok        bool
	}{
		{"body\n", "body\n\n" + b, true},
		{"body\n\n" + lessons, "body\n\n" + b + "\n" + lessons, true},
		{"body\n\n" + probeRuleBegin + "\nold\n" + probeRuleEnd + "\n\n" + lessons, "body\n\n" + b + "\n" + lessons, true},
		{"body\n" + probeRuleBegin + "\nunclosed\n", "", false},
		{probeRuleBegin + probeRuleEnd + probeRuleBegin + probeRuleEnd, "", false},
	} {
		got, ok := spliceProbeRule(tc.def, b)
		if got != tc.want || ok != tc.ok {
			t.Errorf("spliceProbeRule(%q) = %q, %v; want %q, %v", tc.def, got, ok, tc.want, tc.ok)
		}
	}
}
