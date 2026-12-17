package term

// Role is what a run of CLI text means, which decides how it is painted: the
// one palette every plain-text front door paints with, defined once on the
// colour ladder above (adr-49) so no surface mints its own escape codes.
//
//	role      paint           drawn on
//	title     bold            a command's title line ("abcd drain"), the Run word
//	mode      dim             the mode or sub-verb after a title ("dry run")
//	positive  green           a good headline and its mark ("✓ Can fix")
//	negative  yellow          a blocked headline and its mark ("✗ Cannot fix")
//	warning   yellow          a warning's text; its "!" mark is bold yellow
//	danger    red             a refusal
//	command   dim             a command to type, under a row or a warning
//	run       cyan            the one command to run next
//	count     bold            a count
//	tree      dim             tree glyphs (├─ │ └─)
//	hint      dim             a share beside a count, a details hint
//	link      underline       a hyperlink's words ("Open on GitHub ↗")
//	text      dim italic      a record's own text under its row, never a command
//	mixed     orange          a count between a good one's green and a bad one's red
//
// Every colour rung paints the terminal's own sixteen named colours, never a
// 256-colour index or a hex value, so the person's terminal theme decides the
// exact shade, light or dark. That holds at TrueColor too: a terminal's
// background cannot be read reliably, and the design language's hex tokens
// (accent, warning, danger, success) are each a light and a dark value, so
// painting one would be right on half the terminals. A later opt-in may paint
// them; nothing does yet. The one exception is mixed, which no named colour
// says: the approved screens of `abcd experiment` show it in orange, so it is
// orange 214 where the terminal holds 256 colours, and yellow on sixteen
// (itd-2612141509467149). Mono paints nothing, so a pipe, NO_COLOR,
// --no-color and TERM=dumb get the same text with no escape byte.
//
// Colour is never the only carrier: the marks (✓ ✗ !) and the words stay in
// every mode. internal/core/board keeps its own Rung type, since the core does
// not import this package; its front door maps ColorMode onto it (boardRung).
type Role int

// The roles, in the table's order.
const (
	RolePlain Role = iota
	RoleTitle
	RoleMode
	RolePositive
	RoleNegative
	RoleWarning
	RoleWarningMark
	RoleDanger
	RoleCommand
	RoleRun
	RoleCount
	RoleTree
	RoleHint
	RoleLink
	RoleText
	RoleMixed
)

// roleSGR is each role's Select Graphic Rendition parameters.
var roleSGR = map[Role]string{
	RoleTitle:       "1",
	RoleMode:        "2",
	RolePositive:    "32",
	RoleNegative:    "33",
	RoleWarning:     "33",
	RoleWarningMark: "1;33",
	RoleDanger:      "31",
	RoleCommand:     "2",
	RoleRun:         "36",
	RoleCount:       "1",
	RoleTree:        "2",
	RoleHint:        "2",
	RoleLink:        "4",
	RoleText:        "2;3",
	RoleMixed:       "33",
}

// mixedSGR is RoleMixed's orange on a terminal of 256 colours or more.
const mixedSGR = "38;5;214"

// Paint wraps s in role's colour at mode m, closed by a reset; Mono, the plain
// role and an empty s leave s as it is. s must already be safe to print
// (termsafe): Paint adds escapes, it never removes them.
func (m ColorMode) Paint(role Role, s string) string {
	sgr, ok := roleSGR[role]
	if m == Mono || !ok || s == "" {
		return s
	}
	if role == RoleMixed && m != Ansi16 {
		sgr = mixedSGR
	}
	return "\x1b[" + sgr + "m" + s + "\x1b[0m"
}
