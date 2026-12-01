package guard

import (
	"strings"
	"testing"
)

// TestHostUnreadableShapeIsRefusedWhereverAShellExpandsIt: a shell expands a
// parameter in the body of a here-document whose delimiter is unquoted (where
// a quote is text), in a redirection's target, and in an arithmetic
// expression, so a shape the host cannot read is refused there too, named.
func TestHostUnreadableShapeIsRefusedWhereverAShellExpandsIt(t *testing.T) {
	r := Defaults()
	for _, c := range []struct {
		cmd, shape string
	}{
		// The body of a here-document whose delimiter is unquoted.
		{"cat <<EOF\n${(f)x}\nEOF", "`${(flags)V}`"},
		{"cat <<EOF\n${=x}\nEOF", "`${=V}`"},
		{"cat <<-EOF\n\tpre $=x post\n\tEOF", "`$=V`"},
		{"cat <<EOF\n'${~x}'\nEOF", "`${~V}`"},
		{"cat <<EOF > out.txt\nline $^list\nEOF", "`$^V`"},
		// A redirection's target, bare and in double quotes.
		{"echo hi > ${=x}", "`${=V}`"},
		{"echo hi >> \"$~x\"", "`$~V`"},
		{"echo hi 2> pre${^x}", "`${^V}`"},
		{"cat < ${(f)x}", "`${(flags)V}`"},
		{"echo hi &> $=x", "`$=V`"},
		// An arithmetic expression: the expansion, the bare command, and one
		// in double quotes or in a here-document's body.
		{"echo $(( ${=x} + 1 ))", "`${=V}`"},
		{"(( n = ${(c)#x} ))", "`${(flags)V}`"},
		{"echo \"$(( $=x + 1 ))\"", "`$=V`"},
		{"cat <<EOF\n$(( ${^x} ))\nEOF", "`${^V}`"},
		// An unbraced shape in double quotes is refused even where it was
		// meant as text; single quotes or `\$` are the rewrite.
		{`perl -le "print $^O"`, "`$^V`"},
	} {
		d, err := r.Check(c.cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", c.cmd, err)
		}
		if d.Verdict != VerdictBlock || !containsString(d.Matches, hostUnreadableEntryID) {
			t.Errorf("Check(%q) = %s %q (matches %q), want a block naming %q", c.cmd, d.Verdict, d.EntryID, d.Matches, hostUnreadableEntryID)
			continue
		}
		if d.EntryID == hostUnreadableEntryID && !strings.Contains(d.Message, c.shape) {
			t.Errorf("Check(%q) refusal does not name %s:\n  %s", c.cmd, c.shape, d.Message)
		}
	}
}

// TestHostUnreadableShapeIsNotRefusedWhereNoShellExpandsIt: the body of a
// here-document whose delimiter is quoted is literal, a `$` a backslash
// escapes is text, a single-quoted redirection target is text, and an
// arithmetic expression or a target with no shape in it is plain.
func TestHostUnreadableShapeIsNotRefusedWhereNoShellExpandsIt(t *testing.T) {
	r := Defaults()
	for _, cmd := range []string{
		"cat <<'EOF'\n${=x} ${(f)y}\nEOF",
		"cat <<\\EOF\n${=x} $=y\nEOF",
		"cat <<\"EOF\"\n${(f)x}\nEOF",
		"cat <<-'EOF'\n\t$~x\n\tEOF",
		"cat <<EOF\n\\${=x} \\$=y\nEOF",
		"cat <<EOF\nplain ${x:-y} $x\nEOF",
		"echo hi > '${=x}'",
		"echo hi > $'${=x}'",
		`perl -le 'print $^O'`,
		`perl -le "print \$^O"`,
		"echo hi > \"${x:-out}.txt\"",
		"echo $(( 1 + 2 ))",
		"(( n = x + 1 ))",
		"echo \"$(( ${#x} + 1 ))\"",
		// A digit after the flag is read as text.
		`echo "price: $=5"`,
		`echo $^3 $~0`,
		"cat <<EOF\ncost $=5\nEOF",
	} {
		d, err := r.Check(cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", cmd, err)
		}
		if containsString(d.Matches, hostUnreadableEntryID) {
			t.Errorf("Check(%q) refused as a shape the host cannot read; nothing there is one:\n  %s", cmd, d.Message)
		}
	}
}
