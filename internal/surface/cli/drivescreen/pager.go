package drivescreen

// pager.go is the drive's log, opened on the screen by l (the 11 Dec round
// of the live drive screen): the log itself, scrollable, in place of its file
// name.
//
//	  abcd drain
//	  └─ run 1048 > lane 1 > iss-2610262032111048 > log
//
//	  10:31:02  lane-1 opened run-… for iss-2610262032111048
//	  …
//
//	  ── 12 of 214 lines · 6% ──
//	  ↑↓ j k scroll   space page   g G top, bottom   / search   f follow   ESC back
//
// The surface reads the log and hands its lines over (Board.ShowLog and
// Board.LogLines); the pager holds where the person is in them. Each line's
// stamp is drawn as the local clock in grey and the drive's own prefix is
// dropped; the rest is masked and cut to the window.

import (
	"strconv"
	"strings"
	"time"
)

// pager is the log view's state.
type pager struct {
	// path is what the log is of, and from the view it was opened from.
	path []string
	from View
	// all are the log's lines; top the first shown; rows how many the last
	// draw showed; follow set while the view keeps to the end.
	all    []string
	top    int
	rows   int
	follow bool
	// searching is set while a search is typed into typed; query is the last
	// search, and note what the last search found or did not.
	searching    bool
	typed, query string
	note         string
}

// take holds lines as the log's lines, keeping to the end where it follows.
func (p *pager) take(lines []string) {
	p.all = lines
	if p.follow {
		p.top = p.bottom()
	}
	p.top = min(p.top, p.bottom())
}

// bottom is the top at which the last line is the last shown.
func (p *pager) bottom() int { return max(0, len(p.all)-max(1, p.rows)) }

// page is how many lines a page moves.
func (p *pager) page() int { return max(1, p.rows-1) }

// key takes one key in the log view.
func (p *pager) key(name string) BoardAction {
	if p.searching {
		switch name {
		case "RET":
			p.searching = false
			if p.typed != "" {
				p.query = p.typed
			}
			p.find(p.top + 1)
		case "ESC", "C-g":
			p.searching = false
		case "DEL":
			if r := []rune(p.typed); len(r) > 0 {
				p.typed = string(r[:len(r)-1])
			}
		default:
			if r := []rune(name); len(r) == 1 {
				p.typed += name
			} else {
				return BoardNone
			}
		}
		return BoardDraw
	}
	p.note = ""
	top := p.top
	switch name {
	case "up", "k", "C-p":
		p.top--
	case "down", "j", "C-n":
		p.top++
	case " ", "pgdn", "C-v":
		p.top += p.page()
	case "pgup", "b", "M-v":
		p.top -= p.page()
	case "g", "home", "M-<":
		p.top = 0
	case "G", "end", "M->":
		p.top = p.bottom()
	case "f":
		p.follow = !p.follow
		if p.follow {
			p.top = p.bottom()
		}
		return BoardDraw
	case "/":
		p.searching, p.typed = true, ""
		return BoardDraw
	case "n":
		if p.query == "" {
			return BoardNone
		}
		p.find(p.top + 1)
		return BoardDraw
	default:
		return BoardNone
	}
	p.top = max(0, min(p.top, p.bottom()))
	if p.top != top {
		p.follow = false
	}
	return BoardDraw
}

// find moves the top to the first line from from on that holds the query,
// case aside, wrapping to the start once, and notes where none does.
func (p *pager) find(from int) {
	if p.query == "" {
		return
	}
	q := strings.ToLower(p.query)
	for i := range len(p.all) {
		at := (from + i) % max(1, len(p.all))
		if strings.Contains(strings.ToLower(p.all[at]), q) {
			p.top, p.follow = min(at, p.bottom()), false
			return
		}
	}
	p.note = "no line holds " + p.query
}

// logStamp splits a log line into its stamp, as the local clock, and its text
// with the drive's own prefix dropped; a line with no stamp is its text alone.
func logStamp(line string) (string, string) {
	head, rest, ok := strings.Cut(line, " ")
	if !ok {
		return "", line
	}
	at, err := time.Parse(time.RFC3339, head)
	if err != nil {
		return "", line
	}
	rest = strings.TrimPrefix(rest, "abcd drain --drive: ")
	return at.Local().Format("15:04:05"), rest
}

// lines are the log view drawn in f.
func (p *pager) lines(f Frame, version string) []Line {
	title := f.treeLines("abcd drain", version, []string{strings.Join(append(append([]string(nil), p.path...), "log"), " > ")})
	hs := []hint{{key: "ESC", does: "back"}, {key: "↑↓ j k", does: "scroll"}, {key: "space", does: "page"}, {key: "g G", does: "top, bottom"},
		{key: "/", does: "search"}, {key: "f", does: "follow"}}
	// The fixed lines: the title, a blank, a blank, the position and the hints.
	fixed := len(title) + 4
	rows := len(p.all)
	if f.Rows > 0 {
		rows = max(1, f.Rows-1-fixed)
	}
	if p.rows != rows {
		p.rows = rows
		if p.follow {
			p.top = p.bottom()
		}
		p.top = max(0, min(p.top, p.bottom()))
	}
	out := append(title, Line{})
	end := min(len(p.all), p.top+rows)
	for _, l := range p.all[p.top:end] {
		at, text := logStamp(l)
		line := Line{{boardIndent, Style{}}}
		if at != "" {
			line = append(line, Span{at, Grey}, Span{"  ", Style{}})
		}
		out = append(out, append(line, Span{f.Mask(text), Style{}}))
	}
	if len(p.all) == 0 {
		out = append(out, Line{{boardIndent, Style{}}, {"the log has no lines yet", Grey}})
	}
	out = append(out, Line{})
	pos := strconv.Itoa(end) + " of " + strconv.Itoa(len(p.all)) + " lines" + f.Sep() + strconv.Itoa(percent(end, len(p.all))) + "%"
	if p.follow {
		pos += f.Sep() + "following"
	}
	if p.note != "" {
		pos += f.Sep() + p.note
	}
	out = append(out, Line{{boardIndent, Style{}}, {f.rule(pos), Grey}})
	if p.searching {
		out = append(out, Line{{boardIndent, Style{}}, {"/", KeyStyle}, {f.Mask(p.typed), Style{}}, {"   ", Style{}},
			{"ESC", KeyStyle}, {" cancel", Grey}, {"   ", Style{}}, {"ENTER", KeyStyle}, {" find", Grey}})
	} else {
		out = append(out, f.hintLine(hs...))
	}
	return f.fitAll(out)
}

// HelpLines is the help ? opens: every key, the ones the footers leave out
// among them, and the command that carries the drive on.
func (f Frame) HelpLines(h BoardHead) []Line {
	out := append(f.treeLines("abcd drain", h.Version, []string{"help"}), Line{})
	rows := [][2]string{
		{"↑↓ j k", "choose a lane"},
		{"ENTER", "open it"},
		{"ESC", "back"},
		{"l", "the log; in a lane, its own lines"},
		{"s", "stop the chosen lane, after a yes"},
		{"y", "what is yours"},
		{"e", "every lane that ended"},
		{"q", "stop all lanes, after a yes"},
		{"C-c", "the same as q"},
		{"C-c twice", "stop all now, with no question"},
		{"n", "at the stop question: keep going; with a stop after set: ask to stop now"},
		{"k", "at the stop question, with a stop after set: withdraw it and keep going"},
		{"a", "at the stop question: stop after the lanes in hand"},
		{"?", "this help"},
	}
	w := 0
	for _, r := range rows {
		w = max(w, f.Columns(f.keyName(r[0])))
	}
	for _, r := range rows {
		out = append(out, Line{{boardIndent, Style{}}, {f.Pad(f.keyName(r[0]), w), KeyStyle}, {"  ", Style{}}, {r[1], Grey}})
	}
	if r := f.resumeLines(h.Resume); r != nil {
		out = append(out, Line{})
		out = append(out, r...)
	}
	out = append(out, Line{}, f.hintLine(hint{key: "ESC", does: "back"}, hint{key: "q", does: "stop all"}))
	return f.fitAll(out)
}
