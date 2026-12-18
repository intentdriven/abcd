package term

import (
	"regexp"
	"testing"
)

// TestPaletteMonoPaintsNothing: at Mono every role leaves the text exactly as
// it is, so a pipe, NO_COLOR and TERM=dumb carry no escape byte.
func TestPaletteMonoPaintsNothing(t *testing.T) {
	for r := RolePlain; r <= RoleText; r++ {
		if got := Mono.Paint(r, "abcd drain"); got != "abcd drain" {
			t.Errorf("role %d at Mono = %q, want the text alone", r, got)
		}
	}
}

// TestPaletteStaysOnTheNamedColours: every colour rung, TrueColor included,
// paints with bold, dim, italic, underline and the terminal's own named
// colours only, so the terminal's theme decides the shade; never a 256 index
// or a hex value. Mixed, which no named colour says, is the one exception.
func TestPaletteStaysOnTheNamedColours(t *testing.T) {
	named := regexp.MustCompile(`^\x1b\[(1|2|2;3|4|3[1-7]|1;3[1-7])mx\x1b\[0m$`)
	for _, m := range []ColorMode{Ansi16, Ansi256, TrueColor} {
		for r := RoleTitle; r <= RoleText; r++ {
			if got := m.Paint(r, "x"); !named.MatchString(got) {
				t.Errorf("role %d at mode %d = %q, want one named-colour sequence", r, m, got)
			}
		}
	}
}

// TestPaletteRoles pins the role table the doc comment states.
func TestPaletteRoles(t *testing.T) {
	want := map[Role]string{
		RoleTitle: "1", RoleMode: "2", RolePositive: "32", RoleNegative: "33",
		RoleWarning: "33", RoleWarningMark: "1;33", RoleDanger: "31", RoleCommand: "2",
		RoleRun: "36", RoleCount: "1", RoleTree: "2", RoleHint: "2",
		RoleLink: "4", RoleText: "2;3", RoleMixed: "33",
	}
	for r, sgr := range want {
		if got := Ansi16.Paint(r, "x"); got != "\x1b["+sgr+"mx\x1b[0m" {
			t.Errorf("role %d = %q, want SGR %s", r, got, sgr)
		}
	}
	for m, sgr := range map[ColorMode]string{Mono: "", Ansi16: "33", Ansi256: "38;5;214", TrueColor: "38;5;214"} {
		want := "x"
		if sgr != "" {
			want = "\x1b[" + sgr + "mx\x1b[0m"
		}
		if got := m.Paint(RoleMixed, "x"); got != want {
			t.Errorf("mixed at mode %d = %q, want %q", m, got, want)
		}
	}
	if got := Ansi16.Paint(RolePlain, "x"); got != "x" {
		t.Errorf("the plain role painted %q", got)
	}
	if got := Ansi16.Paint(RoleRun, ""); got != "" {
		t.Errorf("an empty text painted %q", got)
	}
}
