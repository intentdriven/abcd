package guard

import (
	"strings"
	"testing"
)

// braceSubstitutionID is the reserved id a brace command substitution is
// refused under.
const braceSubstitutionID = "brace-command-substitution"

// TestBraceCommandSubstitutionIsRefused: a brace command substitution, `${`
// followed by a blank, a tab, a newline or `|`, is refused wherever a shell
// expands a `${`: in a word, bare or in double quotes, in an assignment's
// value, a redirection's target, a here-string, the body of a here-document
// whose delimiter is unquoted, a `bash -c` or `sh -c` string, a `[[ ]]` or
// `case` word, an arithmetic expression, a nested expansion and a
// substitution. The refusal names the shape and `$(…)` in its place.
func TestBraceCommandSubstitutionIsRefused(t *testing.T) {
	hazard := "git push --force origin main"
	for _, cmd := range []string{
		"echo ${ " + hazard + "; }",
		`echo hi > "${ ` + hazard + `; }"`,
		`echo "${ ` + hazard + `; }"`,
		"x=${ " + hazard + "; }",
		"echo ${| " + hazard + "; }",
		"echo ${\n" + hazard + "; }",
		"echo ${\t" + hazard + "; }",
		"echo \"${\n" + hazard + "; }\"",
		"echo \"${\t" + hazard + "; }\"",
		"echo \"${| " + hazard + "; }\"",
		"x=${\t" + hazard + "; }",
		"echo hi > \"${\n" + hazard + "; }\"",

		"echo ${ date; }",
		"echo ${| date; }",
		"echo ${\ndate; }",
		"echo ${\tdate; }",
		`echo "${ date; }"`,
		"x=${ date; }",
		"echo hi > ${ date; }",
		`echo hi > "${ date; }"`,
		"echo hi 2>> x${| date; }",
		"cat <<< ${ date; }",
		`cat <<< "${ date; }"`,
		"cat <<EOF\n${ date; }\nEOF",
		"cat <<EOF\nline ${\ndate; } after\nEOF",
		`bash -c 'echo ${ date; }'`,
		`sh -c "echo \${ date; }"`,
		"[[ -n ${ date; } ]]",
		`[[ x == "${ date; }" ]]`,
		"case ${ date; } in *) ;; esac",
		"echo $(( ${ date; } + 1 ))",
		"(( n = ${ date; } ))",
		"echo ${x:-${ date; }}",
		`echo "${x:-${| date; }}"`,
		"echo $(echo ${ date; })",
		"echo \"`echo ${ date; }`\"",
	} {
		d := verdictOf(t, cmd)
		if d.Verdict != VerdictBlock || !containsString(d.Matches, braceSubstitutionID) {
			t.Errorf("Check(%q) = %s %q (matches %q), want a block naming %q", cmd, d.Verdict, d.EntryID, d.Matches, braceSubstitutionID)
			continue
		}
		if d.EntryID == braceSubstitutionID {
			for _, want := range []string{"brace command substitution", "`${ …; }`", "`$(…)`"} {
				if !strings.Contains(d.Message, want) {
					t.Errorf("Check(%q): the refusal does not say %q:\n  %s", cmd, want, d.Message)
				}
			}
		}
	}
}

// TestBraceCommandSubstitutionRefusalStaysNarrow: a `${` an ordinary
// expansion opens, and a brace command substitution no shell expands
// (single quotes, an escaped `$`, a quoted here-document's body, a comment),
// keep their verdicts.
func TestBraceCommandSubstitutionRefusalStaysNarrow(t *testing.T) {
	for _, cmd := range []string{
		"echo ${x:-a}",
		`echo "${HOME}"`,
		`echo '${ x; }'`,
		`echo \${ x; }`,
		`printf '%s\n' "${#arr[@]}"`,
		`echo "\${ x; }"`,
		`echo $'${ x; }'`,
		`echo "${x:- a}"`,
		"echo ${#x} ${x[@]} ${!x}",
		"echo hi # ${ x; }",
		"cat <<'EOF'\n${ date; }\nEOF",
		"echo hi > '${ date; }'",
	} {
		d := verdictOf(t, cmd)
		if d.Verdict != VerdictAllow {
			t.Errorf("Check(%q) = %s %q (matches %q), want allow", cmd, d.Verdict, d.EntryID, d.Matches)
		}
	}
}

// TestBraceCommandSubstitutionInAScriptIsRefused: a script the line runs, or
// sources, is read for a brace command substitution too, wherever in a line
// of it the shape stands, and the refusal names the script; the shapes the
// list holds for the host's checker are not looked for there.
func TestBraceCommandSubstitutionInAScriptIsRefused(t *testing.T) {
	dir := scriptTree(t, map[string]string{
		"push.sh":    "echo ${ git push --force origin main; }\n",
		"pipe.sh":    "echo start\nx=${| git push --force origin main; }\n",
		"quoted.sh":  "echo \"${ date; }\"\n",
		"target.sh":  "echo hi > \"${\tdate; }\"\n",
		"mixed.sh":   "echo ${=x} ${ date; }\n",
		"sourced.sh": "echo ${\ndate; }\n",
		"plain.sh":   "echo ${x:-a}\n",
		"split.sh":   "args=(${=x})\n",
	})
	runScriptCases(t, dir, []scriptCase{
		{cmd: "bash {d}/push.sh", want: VerdictBlock, id: braceSubstitutionID},
		{cmd: "bash {d}/pipe.sh", want: VerdictBlock, id: braceSubstitutionID},
		{cmd: "bash {d}/quoted.sh", want: VerdictBlock, id: braceSubstitutionID},
		{cmd: "bash {d}/target.sh", want: VerdictBlock, id: braceSubstitutionID},
		{cmd: "bash {d}/mixed.sh", want: VerdictBlock, id: braceSubstitutionID},
		{cmd: "source {d}/sourced.sh", want: VerdictBlock, id: braceSubstitutionID},
		{cmd: "bash {d}/plain.sh", want: VerdictAllow},
		{cmd: "bash {d}/split.sh", want: VerdictAllow},
	})
	d, err := readingRegistry(dir, "").Check("bash " + dir + "/push.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"In the script " + dir + "/push.sh, which this command runs: ", "brace command substitution", "`$(…)`"} {
		if !strings.Contains(d.Message, want) {
			t.Errorf("the refusal does not say %q:\n  %s", want, d.Message)
		}
	}
}

// TestBraceCommandSubstitutionIDIsReserved: no registry entry may claim the
// guard's own voice for this refusal.
func TestBraceCommandSubstitutionIDIsReserved(t *testing.T) {
	if !containsString(reservedEntryIDs, braceSubstitutionID) {
		t.Errorf("reservedEntryIDs = %v, want %q listed", reservedEntryIDs, braceSubstitutionID)
	}
	if _, isEntry := Defaults().Entries[braceSubstitutionID]; isEntry {
		t.Errorf("the reserved id %q must never be a registry entry", braceSubstitutionID)
	}
}
