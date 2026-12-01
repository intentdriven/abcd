package guard

import (
	"strings"
	"testing"
)

// The host's own command checker reads a shell command as bash does. A shape
// it cannot read that way makes it stop and ask a person before the command
// runs, even when every permission is waived, and an agent working alone waits
// at that question (iss-2612010917136757). zsh's parameter flags are the
// shapes seen so far: `args=(${=cmd}); args=("${(@)args[2,-1]}")` stopped a
// review agent on 2026-12-01. The guard refuses each such shape first, naming
// it and the portable form, so the agent rewrites the command before any host
// has to ask.

// TestHostUnreadableShapesAreRefused: each zsh shape is refused under the
// guard's own id, bare and inside double quotes, and the refusal names the
// shape and the portable rewrite.
func TestHostUnreadableShapesAreRefused(t *testing.T) {
	r := Defaults()
	for _, c := range []struct {
		cmd, shape string
	}{
		// The command that stopped the review agent.
		{`args=(${=cmd}); args=("${(@)args[2,-1]}")`, "`${=V}`"},
		{`args=("${(@)args[2,-1]}")`, "`${(flags)V}`"},
		{`print -l ${(f)"$(git ls-files)"}`, "`${(flags)V}`"},
		{`echo "${(j:,:)names}"`, "`${(flags)V}`"},
		{`for w in ${=line}; do echo "$w"; done`, "`${=V}`"},
		{`echo "${=line}"`, "`${=V}`"},
		{`echo a${^list}b`, "`${^V}`"},
		{`echo "${^list}"`, "`${^V}`"},
		{`ls ${~pattern}`, "`${~V}`"},
		{`ls "${~pattern}"`, "`${~V}`"},
		{`set -- $=cmd`, "`$=V`"},
		{`echo "$=cmd"`, "`$=V`"},
		{`print -l x$^@`, "`$^V`"},
		{`echo "$^arr"`, "`$^V`"},
		{`ls $~@`, "`$~V`"},
		{`ls "$~glob"`, "`$~V`"},
		// Flags stacked after the first are the first's shape.
		{`echo ${^=list}`, "`${^V}`"},
		{`echo $=~cmd`, "`$=V`"},
		// A shape nested in a default is read too.
		{`echo "${x:-${=y}}"`, "`${=V}`"},
	} {
		d, err := r.Check(c.cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", c.cmd, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != hostUnreadableEntryID {
			t.Errorf("Check(%q) = %s %q, want block %q\n  %s", c.cmd, d.Verdict, d.EntryID, hostUnreadableEntryID, d.Message)
			continue
		}
		for _, want := range []string{c.shape, "`bash <file>`", "`python3 -I <file>`", "POSIX expansion", "ask a person"} {
			if !strings.Contains(d.Message, want) {
				t.Errorf("Check(%q) refusal does not carry %q:\n  %s", c.cmd, want, d.Message)
			}
		}
	}
}

// TestEveryHostUnreadableShapeIsRefusedByItsExample: the shapes are one list,
// each with the command that shows it, so a shape added to the list is
// refused, and named, by its own example.
func TestEveryHostUnreadableShapeIsRefusedByItsExample(t *testing.T) {
	if len(hostUnreadableShapes) == 0 {
		t.Fatal("no shapes listed")
	}
	r := Defaults()
	for _, sh := range hostUnreadableShapes {
		if sh.example == "" || sh.posix == "" || sh.name == "" {
			t.Errorf("shape %q lacks an example, a name or a portable form", sh.prefix)
			continue
		}
		d, err := r.Check(sh.example)
		if err != nil {
			t.Fatalf("Check(%q): %v", sh.example, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != sh.entryID() || !strings.Contains(d.Message, sh.name) ||
			!strings.Contains(d.Message, sh.posix) {
			t.Errorf("shape %q: Check(%q) = %s %q, want block %q naming %q and %q\n  %s",
				sh.prefix, sh.example, d.Verdict, d.EntryID, sh.entryID(), sh.name, sh.posix, d.Message)
		}
	}
}

// TestHostUnreadableShapeIsRefusedInsideStringsAndSubstitutions: a shell's
// `-c` string and a command substitution are commands of the line, and a
// shape in one is refused as it is at the top level.
func TestHostUnreadableShapeIsRefusedInsideStringsAndSubstitutions(t *testing.T) {
	r := Defaults()
	for _, cmd := range []string{
		`bash -c 'args=(${=cmd}); echo "${args[@]}"'`,
		`bash -lc 'echo "${(@)args}"'`,
		`zsh -c 'print -l ${(f)x}'`,
		`zsh -c 'for w in $=line; do echo $w; done'`,
		`sh -c "echo \${=x}"`,
		`echo $(echo ${=x})`,
		`echo "$(printf '%s\n' "${(@)arr}")"`,
		"echo `echo $^x`",
		`n=$(echo ${~glob} | wc -l)`,
	} {
		d, err := r.Check(cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", cmd, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != hostUnreadableEntryID {
			t.Errorf("Check(%q) = %s %q, matches %v, want block %q\n  %s", cmd, d.Verdict, d.EntryID, d.Matches, hostUnreadableEntryID, d.Message)
		}
	}
}

// TestHostUnreadableRefusalStaysNarrow: the POSIX expansions abcd reads on
// purpose, text no shell expands (single quotes, an escaped `$`, a quoted
// here-document's body, a comment), and the shapes the list leaves out for
// want of evidence are not refused under the id.
func TestHostUnreadableRefusalStaysNarrow(t *testing.T) {
	r := Defaults()
	for _, cmd := range []string{
		`echo "${V:-x}"`,
		`echo ${V:-x}`,
		`echo ${#V}`,
		`printf '%s\n' "${a[@]}"`,
		`echo "${a[@]:1}"`,
		`echo $((1 + 2))`,
		`echo "$(date)"`,
		`echo $(date)`,
		`echo "$V" $V ${V} "${V}"`,
		`echo "${V#x}" "${V%/*}" "${V/a/b}" "${V^^}" "${!V}" "${V,,}"`,
		`echo "$@" "$*" "$#" "$?" "$$" "$!" "$-"`,
		`echo $1 "${10}"`,
		// Text no shell expands.
		`echo '${=V} $=V ${(f)V}'`,
		`echo \${=V} \$=V`,
		`grep -E '\$\{[=^~(]' file`,
		"cat <<'EOF'\n${=x} ${(f)y}\nEOF",
		"git commit -F - <<'EOF'\nfix: refuse ${=cmd}\nEOF",
		"echo hi # ${=x}",
		// A `$` and a flag character with no parameter after them.
		`echo "cost: $=" '$^' "$~"`,
		// The shapes this change does not refuse: no evidence yet that the
		// host's checker asks about them.
		`sed -i '' 's/a/b/' f.txt`,
		"cat > f.txt <<EOF\nhello\nEOF",
		`python3 -c 'print(1)'`,
		"python3 - <<'EOF'\nprint(1)\nEOF",
	} {
		d, err := r.Check(cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", cmd, err)
		}
		if containsString(d.Matches, hostUnreadableEntryID) {
			t.Errorf("Check(%q) = %s %q, matches %v: refused as a shape the host cannot read\n  %s", cmd, d.Verdict, d.EntryID, d.Matches, d.Message)
		}
	}
}

// TestHostUnreadableShapeInAScriptFileIsNotRefused: the rewrite the refusal
// names passes. A script file the line runs is read by the guard and never
// by the host's checker, so a zsh shape in it is not this refusal's.
func TestHostUnreadableShapeInAScriptFileIsNotRefused(t *testing.T) {
	dir := scriptTree(t, map[string]string{
		"split.zsh": "cmd='git status --short'\nargs=(${=cmd})\nprint -l \"${(@)args[2,-1]}\"",
	})
	runScriptCases(t, dir, []scriptCase{
		{cmd: "zsh {d}/split.zsh", want: VerdictAllow},
		{cmd: "bash {d}/split.zsh", want: VerdictAllow},
	})
}

// TestHostUnreadableRefusalLeavesOtherBlockersTheirMessage: a line that is a
// registry hazard as well keeps the hazard's message, with the shape listed.
func TestHostUnreadableRefusalLeavesOtherBlockersTheirMessage(t *testing.T) {
	d, err := Defaults().Check(`git push --force origin "${(@)refs}"`)
	if err != nil {
		t.Fatal(err)
	}
	if d.Verdict != VerdictBlock || d.EntryID != "git-push-force" || !containsString(d.Matches, hostUnreadableEntryID) {
		t.Errorf("force push with a zsh flag = %s %q, matches %v; want git-push-force speaking with %q listed",
			d.Verdict, d.EntryID, d.Matches, hostUnreadableEntryID)
	}
}

// TestHostUnreadableRefusalIDIsReserved: no registry entry may claim the
// guard's own voice for this refusal.
func TestHostUnreadableRefusalIDIsReserved(t *testing.T) {
	if !containsString(reservedEntryIDs, hostUnreadableEntryID) {
		t.Errorf("reservedEntryIDs = %v, want %q listed", reservedEntryIDs, hostUnreadableEntryID)
	}
}

// TestHostUnreadableLessonIsTheRefusal: the teaching plane's rule names every
// shape on the list and carries the refusal's own reason and rewrite, so what
// `abcd rules SHELL` lists is what the guard says when it refuses.
func TestHostUnreadableLessonIsTheRefusal(t *testing.T) {
	r := Defaults()
	got := r.HostUnreadableLesson()
	if want := "Refused by the guard (" + hostUnreadableEntryID + "): "; !strings.HasPrefix(got, want) {
		t.Errorf("the lesson does not open with %q:\n%s", want, got)
	}
	for _, sh := range hostUnreadableShapes {
		if named := strings.Contains(got, sh.label()); named != (sh.id == "") {
			t.Errorf("the lesson names %s: %v, want %v (it names the shapes refused under %q):\n%s",
				sh.label(), named, sh.id == "", hostUnreadableEntryID, got)
		}
	}
	for _, want := range []string{"`bash -c`", "`bash <file>`", "`python3 -I <file>`", "POSIX expansion", "`sed -i`", "here-document", "`python -c`"} {
		if !strings.Contains(got, want) {
			t.Errorf("the lesson does not carry %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "\n") {
		t.Errorf("the lesson spans lines; a rule is one bullet:\n%s", got)
	}
	off := Defaults()
	off.Disabled = true
	if l := off.HostUnreadableLesson(); !strings.HasPrefix(l, guardOffLead+" ("+hostUnreadableEntryID+"): ") {
		t.Errorf("under a disabled registry the lesson does not say the guard is off:\n%s", l)
	}
}

// TestDisabledRegistryRefusesNoShape: the committed kill switch stands over
// this refusal as over every other.
func TestDisabledRegistryRefusesNoShape(t *testing.T) {
	r := Defaults()
	r.Disabled = true
	d, err := r.Check(`args=(${=cmd})`)
	if err != nil {
		t.Fatal(err)
	}
	if d.Verdict != VerdictAllow {
		t.Errorf("a disabled registry = %s %q, want allow", d.Verdict, d.EntryID)
	}
}
