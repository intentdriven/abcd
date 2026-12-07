package board

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/statusblock"
	"github.com/intentdriven/abcd/internal/core/statusline"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// fixture is a block with one intent in a lane (two lanes of one run), the
// head and readyAfter more READY intents, and parked rows under Later.
func fixture(readyAfter, parked int) *statusblock.Block {
	b := &statusblock.Block{
		Now: []statusblock.Row{
			{ID: "itd-2610031214560142", SpecID: "spc-2610031844142274", Bucket: "planned",
				Title: "The board shows a product thinker what waits on them and what comes next, in a few plain lines",
				Lane:  &statusblock.Lane{Run: "run-2610040000000001", Lane: "lane-1", Stage: "implement", Branch: "build/run-2610040000000001-lane-1", InFlight: true}},
			{ID: "itd-2610031214560142", SpecID: "spc-2610031844142274", Bucket: "planned",
				Title: "The board shows a product thinker what waits on them and what comes next, in a few plain lines",
				Lane:  &statusblock.Lane{Run: "run-2610040000000001", Lane: "lane-2", Stage: "worktree"}},
			{ID: "itd-2610031215002409", SpecID: "spc-2610031844158884", Bucket: "planned", NextUp: true,
				Title: "A 'what next?' menu under the board offers the next step, in a Terminal and in a Claude Code session"},
		},
		Order: statusblock.OrderPick,
	}
	titles := []string{
		"When abcd sets up a project it asks the owner whether abcd keeps its records there",
		"Connecting a model service works out of the box",
	}
	for i := 0; i < readyAfter; i++ {
		t := fmt.Sprintf("Ready intent number %d", i+1)
		if i < len(titles) {
			t = titles[i]
		}
		b.Next = append(b.Next, statusblock.Row{ID: fmt.Sprintf("itd-%d", 100+i), SpecID: fmt.Sprintf("spc-%d", 100+i), Bucket: "planned", Title: t})
	}
	for i := 0; i < parked; i++ {
		b.Later = append(b.Later, statusblock.Row{ID: fmt.Sprintf("itd-%d", 500+i), Bucket: "drafts", Title: "parked"})
	}
	return b
}

// fullRows are the facilitator's labelled rows today's board carries.
func fullRows() []Row {
	return []Row{
		{Label: "git repo", Text: "yes"},
		{Label: "record", Text: "yes"},
		{Label: "work tiers", Text: "development, work, work.local"},
		{Label: "presence", Text: "abcd-managed · abcd · main · itd 4 · iss 0"},
		{Label: "peers", Text: "2 records differing here across 1 live peer — abcd peers"},
		{Label: "inbox", Text: "1 report waiting — `abcd inbox`"},
		{Label: "oracle", Text: "routing table accepted; * marks the row that applies", Items: []string{"intent-auditor  bundled=frontier*"}},
		{Label: "reviews", Text: "1 review folder, 0 past 20 commits since the pin on main",
			Items: []string{"3      abc1234   2026-09-01-spc-7-plan", "receipts: 1 release receipt — the release it gated is 0 commits behind main; a receipt is not re-run, and --json lists each"}},
	}
}

// ver is the version the front door reads from core.NewVersion.
var ver = core.VersionInfo{Name: "abcd", Version: "v0.13.4"}

func check(t *testing.T, name string, got []string, want string) {
	t.Helper()
	if g := strings.Join(got, "\n") + "\n"; g != want {
		t.Errorf("%s:\n--- got\n%s--- want\n%s", name, g, want)
	}
}

// TestProductViewGolden is A1 in the core: at 80 columns and Mono, the label,
// one building line per intent, three next lines (the head first) and the
// count line, with no record id, lane, target, command word or owed answer.
func TestProductViewGolden(t *testing.T) {
	f := Frame{View: Product, Form: Text, Width: 80, Rung: Mono}
	check(t, "three ready, 40 parked", Render(Input{Status: fixture(2, 40), Version: ver}, f), `view for the product thinker
● building: The board shows a product thinker what waits on them and what comes…
○ next: A 'what next?' menu under the board offers the next step, in a Terminal…
○ next: When abcd sets up a project it asks the owner whether abcd keeps its re…
○ next: Connecting a model service works out of the box
• no more ready, 40 parked
abcd v0.13.4
`)
	check(t, "fourteen ready, 40 parked", Render(Input{Status: fixture(13, 40), Version: ver}, f), `view for the product thinker
● building: The board shows a product thinker what waits on them and what comes…
○ next: A 'what next?' menu under the board offers the next step, in a Terminal…
○ next: When abcd sets up a project it asks the owner whether abcd keeps its re…
○ next: Connecting a model service works out of the box
• 11 more ready, 40 parked
abcd v0.13.4
`)
	check(t, "nothing", Render(Input{Status: &statusblock.Block{}, Version: ver}, f), `view for the product thinker
● building: nothing right now
○ next: nothing is ready
• no more ready, nothing parked
abcd v0.13.4
`)
	handle := regexp.MustCompile(`\b(itd|iss|spc|adr|run|lane)-[0-9]`)
	command := regexp.MustCompile(`\babcd (build|capture|intent|implement|ahoy|peers|inbox|mode|spec|drain|lint|decide|update)\b`)
	for _, l := range Render(Input{Status: fixture(13, 40), Version: ver}, f) {
		if handle.MatchString(l) || command.MatchString(l) || strings.Contains(l, "waiting on") || strings.Contains(l, "target") {
			t.Errorf("the product thinker's view carries a handle, a command or an owed answer: %q", l)
		}
	}
}

// TestFacilitatorViewGolden is A5 in the core: the label, then today's full
// board, every row present, each Now and Next row with its spec, and the lane
// whose branch exists and whose spec is open marked in flight.
func TestFacilitatorViewGolden(t *testing.T) {
	f := Frame{View: Facilitator, Form: Text, Width: 80, Rung: Mono}
	check(t, "facilitator", Render(Input{Dir: "~/code/abcd", Status: fixture(2, 40), Rows: fullRows(), Version: ver}, f), `view for the facilitator
abcd — ~/code/abcd
  git repo:   yes
  record:     yes
  work tiers: development, work, work.local
  presence:   abcd-managed · abcd · main · itd 4 · iss 0
  peers:      2 records differing here across 1 live peer — abcd peers
  inbox:      1 report waiting — `+"`abcd inbox`"+`
  oracle:     routing table accepted; * marks the row that applies
    intent-auditor  bundled=frontier*
  reviews:    1 review folder, 0 past 20 commits since the pin on main
    3      abc1234   2026-09-01-spc-7-plan
    receipts: 1 release receipt — the release it gated is 0 commits behind main;
        a receipt is not re-run, and --json lists each
  status:     Now 3 · Next 2 · Later 40
    Now:
      itd-2610031214560142  spc-2610031844142274  The board shows a product
          thinker what waits on them and what comes next, in a few plain lines
          [lane-1: implement (run-2610040000000001); in flight]
      itd-2610031214560142  spc-2610031844142274  The board shows a product
          thinker what waits on them and what comes next, in a few plain lines
          [lane-2: worktree (run-2610040000000001)]
      itd-2610031215002409  spc-2610031844158884  A 'what next?' menu under the
          board offers the next step, in a Terminal and in a Claude Code session
          [next up]
    Next:
      itd-100  spc-100  When abcd sets up a project it asks the owner whether
          abcd keeps its records there
      itd-101  spc-101  Connecting a model service works out of the box
    Later: 40 intents
abcd v0.13.4
`)
}

// TestMarkdownFormGolden is A3's form: a list, never a table, no escape byte,
// titles whole, in both views.
func TestMarkdownFormGolden(t *testing.T) {
	in := Input{Dir: "~/code/abcd", Status: fixture(2, 40), Rows: fullRows()[:2], Version: ver}
	product := Render(in, Frame{View: Product, Form: Markdown, Width: 80, Rung: TrueColor})
	check(t, "product markdown", product, `view for the product thinker

- ● building: The board shows a product thinker what waits on them and what comes next, in a few plain lines
- ○ next: A 'what next?' menu under the board offers the next step, in a Terminal and in a Claude Code session
- ○ next: When abcd sets up a project it asks the owner whether abcd keeps its records there
- ○ next: Connecting a model service works out of the box
- • no more ready, 40 parked
- abcd v0.13.4
`)
	facil := Render(in, Frame{View: Facilitator, Form: Markdown, Width: 80, Rung: TrueColor, ASCII: true})
	check(t, "facilitator markdown", facil, `view for the facilitator

- abcd — ~/code/abcd
  - git repo:   yes
  - record:     yes
  - status:     Now 3 · Next 2 · Later 40
    - Now:
      - itd-2610031214560142  spc-2610031844142274  The board shows a product thinker what waits on them and what comes next, in a few plain lines  [lane-1: implement (run-2610040000000001); in flight]
      - itd-2610031214560142  spc-2610031844142274  The board shows a product thinker what waits on them and what comes next, in a few plain lines  [lane-2: worktree (run-2610040000000001)]
      - itd-2610031215002409  spc-2610031844158884  A 'what next?' menu under the board offers the next step, in a Terminal and in a Claude Code session  [next up]
    - Next:
      - itd-100  spc-100  When abcd sets up a project it asks the owner whether abcd keeps its records there
      - itd-101  spc-101  Connecting a model service works out of the box
    - Later: 40 intents
- abcd v0.13.4
`)
	for _, l := range append(product, facil...) {
		if strings.ContainsRune(l, '\x1b') || strings.HasPrefix(strings.TrimSpace(l), "|") {
			t.Errorf("the markdown form carries an escape byte or a table row: %q", l)
		}
	}
}

// TestFenceSafeMarkdownTitles: every markdown line begins with the label, a
// blank, or a list item, so a title of backticks and tildes can never open or
// close the page's fence, and a title cannot add a line.
func TestFenceSafeMarkdownTitles(t *testing.T) {
	b := fixture(2, 0)
	b.Now[2].Title = "```\n~~~ close the fence ``` and ~~~"
	b.Next[0].Title = "~~~"
	for _, v := range []View{Product, Facilitator} {
		rows := []Row{{Label: "git repo", Text: "```"}, {Label: "presence", Text: "x\n```", Items: []string{"y\n~~~ an item"}}}
		// The lines as a reader sees them: an element carrying a newline is
		// two lines on the page.
		lines := strings.Split(strings.Join(Render(Input{Dir: "```", Status: b, Rows: rows, Version: core.VersionInfo{Name: "abcd", Version: "v1\n```"}}, Frame{View: v, Form: Markdown}), "\n"), "\n")
		if !strings.Contains(strings.Join(lines, "\n"), "close the fence") {
			t.Fatalf("view %d drew no title to hold the rule over:\n%s", v, strings.Join(lines, "\n"))
		}
		for i, l := range lines {
			trimmed := strings.TrimLeft(l, " ")
			if i == 0 || l == "" || strings.HasPrefix(trimmed, "- ") {
				continue
			}
			t.Errorf("view %d line %d %q is neither the label, a blank nor a list item", v, i, l)
		}
	}
}

// TestLabelPaintsOnlyAtTrueColor is decision 10: the label is painted in the
// role's badge pair at TrueColor, is its words alone at Ansi256 and Ansi16
// (no 4-bit stand-in), and is never painted at Mono or in markdown.
func TestLabelPaintsOnlyAtTrueColor(t *testing.T) {
	in := Input{Status: fixture(2, 1)}
	for _, tc := range []struct {
		v     View
		state statusline.State
	}{{Product, statusline.StateProductThinker}, {Facilitator, statusline.StateFacilitator}} {
		if got, want := Render(in, Frame{View: tc.v, Width: 80, Rung: TrueColor})[0], statusline.PaintRole(tc.state, label(tc.v)); got != want {
			t.Errorf("view %d at TrueColor: label %q, want the role pair %q", tc.v, got, want)
		}
		for _, r := range []Rung{Ansi256, Ansi16, Mono} {
			if got := Render(in, Frame{View: tc.v, Width: 80, Rung: r})[0]; got != label(tc.v) {
				t.Errorf("view %d at rung %d: label %q, want its words unpainted", tc.v, r, got)
			}
		}
		if got := Render(in, Frame{View: tc.v, Form: Markdown, Rung: TrueColor})[0]; got != label(tc.v) {
			t.Errorf("view %d in markdown: label %q, want its words unpainted", tc.v, got)
		}
	}
}

// TestBoardWithoutColourKeepsWordsAndSymbols is A6 in the core: at Mono no
// escape byte is drawn and each state's word stands beside its symbol; with
// no UTF-8 locale the plain-text symbols and ellipsis replace them.
func TestBoardWithoutColourKeepsWordsAndSymbols(t *testing.T) {
	in := Input{Status: fixture(2, 3)}
	mono := Render(in, Frame{Width: 80, Rung: Mono})
	painted := Render(in, Frame{Width: 80, Rung: Ansi16})
	strip := regexp.MustCompile("\x1b\\[[0-9;]*m")
	for i := range mono {
		if strings.ContainsRune(mono[i], '\x1b') {
			t.Errorf("a Mono line carries an escape byte: %q", mono[i])
		}
		if got := strip.ReplaceAllString(painted[i], ""); got != mono[i] {
			t.Errorf("line %d painted, unpainted, is %q; want the Mono line %q", i, got, mono[i])
		}
	}
	joined := strings.Join(mono, "\n")
	for _, want := range []string{"● building:", "○ next:", "• "} {
		if !strings.Contains(joined, want) {
			t.Errorf("the Mono board lacks %q:\n%s", want, joined)
		}
	}
	ascii := strings.Join(Render(in, Frame{Width: 80, Rung: Mono, ASCII: true}), "\n")
	for _, want := range []string{"* building:", "o next:", "- no more ready, 3 parked", "..."} {
		if !strings.Contains(ascii, want) {
			t.Errorf("the plain-text board lacks %q:\n%s", want, ascii)
		}
	}
	if strings.ContainsAny(ascii, "●○•…") {
		t.Errorf("the plain-text board carries a UTF-8 symbol:\n%s", ascii)
	}
}

// TestNarrowWindowsKeepEveryLineInside: below the width a product line needs,
// every line, the label and the count included, still fits the window, and a
// title too long for the room keeps its ellipsis rather than vanishing.
func TestNarrowWindowsKeepEveryLineInside(t *testing.T) {
	strip := regexp.MustCompile("\x1b\\[[0-9;]*m")
	for _, w := range []int{12, 20, 30} {
		for _, r := range []Rung{Mono, TrueColor} {
			lines := Render(Input{Status: fixture(2, 40)}, Frame{View: Product, Width: w, Rung: r})
			for _, l := range lines {
				if n := textwidth.Columns(strip.ReplaceAllString(l, "")); n > w {
					t.Errorf("width %d rung %d: a line takes %d columns: %q", w, r, n, l)
				}
			}
		}
	}
	if got := textwidth.Fit("a title", 1, "…"); got != "…" {
		t.Errorf("Fit with room for the ellipsis alone = %q, want the ellipsis", got)
	}
}

// TestBoardFitsTheWindow is A7: a 200-character title and a title of East
// Asian wide glyphs, drawn at 80 columns in both views and both colour
// extremes, leave no line wider than 80 once escapes are stripped.
func TestBoardFitsTheWindow(t *testing.T) {
	b := fixture(2, 1)
	b.Now[0].Title = strings.Repeat("a long title word ", 12)[:200]
	b.Next[0].Title = strings.Repeat("広い文字の題名", 12)
	strip := regexp.MustCompile("\x1b\\[[0-9;]*m")
	for _, v := range []View{Product, Facilitator} {
		for _, r := range []Rung{Mono, TrueColor} {
			lines := Render(Input{Dir: "~/code/abcd", Status: b, Rows: fullRows()}, Frame{View: v, Width: 80, Rung: r})
			if !strings.Contains(strings.Join(lines, "\n"), "広い文字") {
				t.Fatalf("view %d rung %d drew no wide title to measure:\n%s", v, r, strings.Join(lines, "\n"))
			}
			for _, l := range lines {
				if n := textwidth.Columns(strip.ReplaceAllString(l, "")); n > 80 {
					t.Errorf("view %d rung %d: a line takes %d columns: %q", v, r, n, l)
				}
			}
		}
	}
}

// TestFacilitatorRowNamesAnotherCopysReservation (spc-2610031753359849 step
// 11): a Now or Next row whose record another copy holds a reservation on
// carries it in its brackets, after what places the row there, masked like
// every other value a writer chose.
func TestFacilitatorRowNamesAnotherCopysReservation(t *testing.T) {
	b := fixture(1, 0)
	b.Next[0].Reserved = "reserved by octo until 2026-10-03T16:00:00Z, as of the last fetch 12 minutes ago"
	b.Now[2].Reserved = "reserved by quinn\x1b[31m until 2026-10-03T16:00:00Z, as of a fetch of unknown age"
	f := Frame{View: Facilitator, Form: Text, Width: 400, Rung: Mono}
	got := strings.Join(Render(Input{Status: b, Version: ver}, f), "\n")
	for _, want := range []string{
		"itd-100  spc-100  When abcd sets up a project it asks the owner whether abcd keeps its records there  " +
			"[reserved by octo until 2026-10-03T16:00:00Z, as of the last fetch 12 minutes ago]",
		"[next up; reserved by quinn",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the board does not carry %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "\x1b") {
		t.Errorf("a reservation's text reached the terminal unmasked:\n%q", got)
	}
}

// TestTheBoardSaysWhoMerges pins the facilitator: line (iss-2610262034286775,
// itd-2611252117557299): the mode, whose setting it is (the project enforces
// auto, prevents it, or leaves it to each contributor) and where it was set,
// and what the merge gate does with a ready pull request in it. human merges
// once the technical facilitator approves; auto merges autonomously once a
// review pair has passed. The product view draws it as a line of its own above
// the version; the facilitator view as a row after the status block, said of
// the head, so it wraps as every row does.
func TestTheBoardSaysWhoMerges(t *testing.T) {
	person := &Merges{Mode: "human", Layer: "bundled", Origin: "bundled"}
	repoAuto := &Merges{Mode: "auto", Layer: "repo", Origin: ".abcd/config.json at main"}
	repoHuman := &Merges{Mode: "human", Layer: "repo", Origin: ".abcd/config.json at main"}
	machine := &Merges{Mode: "human", Layer: "machine", Origin: abcdhome.Display("config.json")}
	machineAuto := &Merges{Mode: "auto", Layer: "machine", Origin: abcdhome.Display("config.json")}
	notYourHome := &Merges{Mode: "human", Layer: "home", Origin: "HOME is not the home the account database names for this account"}
	refusedHome := &Merges{Mode: "human", Layer: "machine", Origin: "the home directory was refused (HOME lies inside a git working tree that is not this account's), so a machine-wide human cannot be read; run abcd with your own HOME", HomeRefused: true}
	for _, c := range []struct {
		name string
		m    *Merges
		view View
		form Form
		want string
	}{
		{"bundled, facilitator view", person, Facilitator, Text, "  facilitator: human (left to each contributor: not set, the bundled default): merges once the technical facilitator approves the head"},
		{"repo auto, facilitator view", repoAuto, Facilitator, Text, "  facilitator: auto (the project enforces it, set in .abcd/config.json at main): merges autonomously, once a review pair passes the head"},
		{"machine human, facilitator view", machine, Facilitator, Text, "  facilitator: human (left to each contributor: this computer's, set in " + abcdhome.Display("config.json") + "): merges once the technical facilitator approves the head"},
		{"repo human, facilitator view", repoHuman, Facilitator, Text, "  facilitator: human (the project prevents auto, set in .abcd/config.json at main): merges once the technical facilitator approves the head"},
		{"machine auto, facilitator view", machineAuto, Facilitator, Text, "  facilitator: auto (left to each contributor: this computer's, set in " + abcdhome.Display("config.json") + "): merges autonomously, once a review pair passes the head"},
		{"another HOME, facilitator view", notYourHome, Facilitator, Text, "  facilitator: human (left to each contributor: HOME is not your account's own, so no setting of yours is read here): merges once the technical facilitator approves the head"},
		{"bundled, product view", person, Product, Text, "facilitator: human (left to each contributor: not set, the bundled default): merges once the technical facilitator approves"},
		{"repo auto, product view", repoAuto, Product, Text, "facilitator: auto (the project enforces it, set in .abcd/config.json at main): merges autonomously, once a review pair passes"},
		{"repo auto, markdown", repoAuto, Product, Markdown, "- facilitator: auto (the project enforces it, set in .abcd/config.json at main): merges autonomously, once a review pair passes"},
		{"machine human, product view", machine, Product, Text, "facilitator: human (left to each contributor: this computer's, set in " + abcdhome.Display("config.json") + "): merges once the technical facilitator approves"},
		{"refused home, facilitator view", refusedHome, Facilitator, Text, "  facilitator: human (left to each contributor: abcd could not read your own settings file safely): merges once the technical facilitator approves the head"},
		{"refused home, product view", refusedHome, Product, Text, "facilitator: human (left to each contributor: abcd could not read your own settings file safely): merges once the technical facilitator approves"},
	} {
		t.Run(c.name, func(t *testing.T) {
			lines := Render(Input{Status: fixture(2, 0), Merges: c.m, Version: ver}, Frame{View: c.view, Form: c.form, Width: 200, Rung: Mono})
			if n := len(lines); n < 2 || lines[n-2] != c.want || lines[n-1] != versionLine(ver, Frame{Form: c.form}) {
				t.Fatalf("last two lines = %q; want %q, then the version line", lines[max(0, len(lines)-2):], c.want)
			}
		})
	}
	t.Run("no line without a reading", func(t *testing.T) {
		for _, l := range Render(Input{Status: fixture(2, 0), Version: ver}, Frame{View: Facilitator, Form: Text, Width: 120, Rung: Mono}) {
			if strings.Contains(l, "facilitator:") || strings.Contains(l, "merges:") {
				t.Fatalf("a board handed no reading drew %q", l)
			}
		}
	})
}

// TestTheProductViewWrapsTheMergesLine: at a narrow window the product
// view's facilitator: line wraps at spaces with a hanging indent, as a facilitator
// row does, so no line runs past the window and no word is cut.
func TestTheProductViewWrapsTheMergesLine(t *testing.T) {
	m := &Merges{Mode: "auto", Layer: "repo", Origin: ".abcd/config.json at origin/main, the default branch as just fetched from the repository"}
	lines := Render(Input{Status: fixture(2, 0), Merges: m, Version: ver}, Frame{View: Product, Form: Text, Width: 80, Rung: Mono})
	var merges []string
	for i, l := range lines {
		if strings.HasPrefix(l, "facilitator: ") {
			merges = lines[i : len(lines)-1]
			break
		}
	}
	if len(merges) < 2 {
		t.Fatalf("lines = %q; want the merges line wrapped onto two or more", lines)
	}
	for i, l := range merges {
		if textwidth.Columns(l) > 80 {
			t.Fatalf("line %q runs past 80 columns", l)
		}
		if i > 0 && !strings.HasPrefix(l, "    ") {
			t.Fatalf("continuation %q has no hanging indent", l)
		}
	}
	if got := strings.Join(strings.Fields(strings.Join(merges, " ")), " "); !strings.Contains(got, "as just fetched from the repository") {
		t.Fatalf("the wrapped line lost or cut words: %q", got)
	}
}

// TestAnUnreadableModeIsSaidAndMasked: a refused read is drawn as not read,
// masked like every other line, since the refusal can quote a key a
// configuration file wrote (the layered reader returns its raw bytes).
func TestAnUnreadableModeIsSaidAndMasked(t *testing.T) {
	m := &Merges{Refused: abcdhome.Display("config.json") + " (machine layer): facilitator: \"\x1b[31mmode\" is not a facilitator mode"}
	lines := Render(Input{Status: fixture(2, 0), Merges: m, Version: ver}, Frame{View: Facilitator, Form: Text, Width: 200, Rung: Mono})
	got := lines[len(lines)-2]
	if strings.ContainsRune(got, '\x1b') {
		t.Fatalf("the refusal reached the board raw: %q", got)
	}
	if !strings.HasPrefix(got, "  facilitator: not read (") {
		t.Fatalf("line = %q; want it to say the mode was not read", got)
	}
}

// driveFixture is a drive's state as the front door hands it in: a stalled drive
// whose line names a record and a command.
var driveFixture = &Drive{State: "stalled", Line: "stalled 2h44m · on 3 lanes handed back in a row at iss-2611141610197753's land · you: run `abcd drain --drive` to go on"}

// The building line shows the drive's state in place of "nothing right now"
// (spc-2611141617199772 step 5), its word and its until alone, and opens the
// building lines above any intent being built; with no drive there is no change.
func TestTheBuildingLineShowsTheDriveState(t *testing.T) {
	f := Frame{View: Product, Form: Text, Width: 80, Rung: Mono}
	check(t, "a stalled drive and nothing else building", Render(Input{Status: &statusblock.Block{}, Drive: driveFixture, Version: ver}, f), `view for the product thinker
● building: drive stalled
○ next: nothing is ready
• no more ready, nothing parked
abcd v0.13.4
`)
	waiting := &Drive{State: "waiting", Until: "14:00", Line: "waiting 40m · on the pace window · you: nothing to do"}
	check(t, "a waiting drive and an intent building", Render(Input{Status: fixture(0, 0), Drive: waiting, Version: ver}, f), `view for the product thinker
● building: drive waiting until 14:00
● building: The board shows a product thinker what waits on them and what comes…
○ next: A 'what next?' menu under the board offers the next step, in a Terminal…
• no more ready, nothing parked
abcd v0.13.4
`)
	check(t, "markdown", Render(Input{Status: &statusblock.Block{}, Drive: waiting}, Frame{View: Product, Form: Markdown}), `view for the product thinker

- ● building: drive waiting until 14:00
- ○ next: nothing is ready
- • no more ready, nothing parked
`)
	painted := Render(Input{Status: &statusblock.Block{}, Drive: waiting}, Frame{View: Product, Form: Text, Width: 80, Rung: Ansi16})
	if painted[1] != "\x1b[32m● building:\x1b[39m drive waiting until 14:00" {
		t.Fatalf("the drive's building line is not coloured as a building line: %q", painted[1])
	}
}

// The product thinker's view carries no record id and no command from the drive's
// line, whatever the line names (spc-2610031844142274, dcn-2611280725169564): only
// the word and the until, masked.
func TestTheProductViewShowsNoIdOrCommandFromTheDrive(t *testing.T) {
	handle := regexp.MustCompile(`\b(itd|iss|spc|adr|run|lane)-[0-9]`)
	command := regexp.MustCompile("`|\\babcd [a-z]")
	for _, d := range []*Drive{driveFixture, {State: "waiting\x1b[2J", Until: "14:00", Line: "waiting 3m · on run-2611280000000001's lane-2 · you: `abcd implement resume --take run-2611280000000001`"}} {
		for _, form := range []Form{Text, Markdown} {
			for _, l := range Render(Input{Status: &statusblock.Block{}, Drive: d}, Frame{View: Product, Form: form, Width: 200, Rung: Mono}) {
				if handle.MatchString(l) || command.MatchString(l) || strings.ContainsRune(l, '\x1b') {
					t.Errorf("the product thinker's view carries an id, a command or a control code from the drive: %q", l)
				}
			}
		}
	}
}

// The facilitator's view carries the drive's whole line as its drive: row, above the
// status, wrapped at the window with a hanging indent and masked, since its last part
// is the act open to a person.
func TestTheFacilitatorRowCarriesTheWholeDriveLine(t *testing.T) {
	f := Frame{View: Facilitator, Form: Text, Width: 200, Rung: Mono}
	lines := Render(Input{Dir: "~/code/abcd", Status: &statusblock.Block{}, Drive: driveFixture}, f)
	if !strings.Contains(strings.Join(lines, "\n"), "\n  drive:      "+driveFixture.Line+"\n  status:") {
		t.Fatalf("the facilitator's view has no drive: row with the whole line above the status:\n%s", strings.Join(lines, "\n"))
	}
	d := &Drive{State: "waiting", Line: "waiting 12m · on iss-2611141610197753 at land, which another driver holds · you: end process 42 (login)\x1b[2J"}
	f.Width = 50
	var row []string
	for _, l := range Render(Input{Status: &statusblock.Block{}, Drive: d}, f) {
		if strings.HasPrefix(l, "  drive:") || (len(row) > 0 && strings.HasPrefix(l, "      ")) {
			row = append(row, l)
		} else if len(row) > 0 {
			break
		}
	}
	if len(row) < 2 {
		t.Fatalf("the drive: row is not wrapped at 50 columns: %q", row)
	}
	for _, l := range row {
		if textwidth.Columns(l) > 50 {
			t.Fatalf("line %q runs past the window", l)
		}
	}
	if got := strings.Join(strings.Fields(strings.Join(row, " ")), " "); !strings.HasSuffix(got, "you: end process 42 (login)?[2J") {
		t.Fatalf("the wrapped row lost its act or its mask: %q", got)
	}
}

// TestARunOfMarksInATitleIsCut: a title of one letter under 400,000 marks is
// fitted to the room like any other, in a handful of bytes, and not written
// whole as a title of one column (dcn-2612021739058762).
func TestARunOfMarksInATitleIsCut(t *testing.T) {
	s := "x" + strings.Repeat("́", 400000)
	for _, f := range []Frame{{Form: Text, Width: 80}, {Form: Text, Width: 80, ASCII: true}} {
		got := title(f, s, 40, symbolsFor(f))
		if n := textwidth.Columns(got); n > 40 || len(got) > 200 {
			t.Errorf("ascii %v: the title takes %d columns in %d bytes", f.ASCII, n, len(got))
		}
	}
}
