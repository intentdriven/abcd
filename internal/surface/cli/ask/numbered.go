package ask

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// NumberedHint is the numbered reader's one instruction, written beneath
// every list it draws.
const NumberedHint = "Type a number, or part of a name to narrow the list, then Enter."

// TypedHint is the numbered reader's instruction beneath a question with a
// typed part: a line that is not a number is the answer itself.
const TypedHint = "Type a number, or type your answer, then Enter."

// numberedPage is how many answers the numbered reader lists at a time.
const numberedPage = 20

// numbered is the numbered reader (spc-2610030911534855, "The numbered
// fallback"): the same layout, then the hint, and whole lines read back. It
// never touches the terminal's modes, which is why it is the mode a screen
// reader and a terminal that cannot move its cursor are served by.
//
// A typed number chooses the answer with that number, which is its place in
// the full list, Later being the last. "n" and "p" page a long list 20 at a
// time; on a list with one page they narrow, like other text. Other typed text
// narrows the list as the arrow-key list's does (narrow) and lists it again,
// numbered as before; an empty line clears the narrowing. On a question with a
// typed part, a line that is not a number (nor a page key on a list with
// pages) is the typed answer instead (spc-2610031241482088). Each part of a
// tabbed Ask is asked in turn. What was typed at a terminal before a part
// appeared is dropped. Input that ends before an answer is an error, never a
// default taken silently.
func (t Terminal) numbered(a question.Ask) ([]Answer, error) {
	safe := Safe(a)
	cols, _ := term.Size(t.In, t.Getenv)
	in := lineReader{r: t.In, tty: term.IsTerminal(t.In)}
	var out []Answer
	for i, q := range safe.Questions {
		f := Frame{Width: cols, Mode: t.Mode, ASCII: t.ASCII, Tab: i, Current: -1}
		d := newDrawer(f)
		all := entries(q)
		answers := all[:len(all)-1]
		w := &errWriter{w: t.Out}
		w.lines(d.head(safe, i))
		w.lines([]string{""})

		filter, page := "", 0
		show := func(note string) {
			matches := narrow(filter, answers, q)
			pages := max(1, (len(matches)+numberedPage-1)/numberedPage)
			page = max(0, min(page, pages-1))
			pad := strings.Repeat(" ", indent)
			// The typed line is echoed sanitised, as the arrow-key list's
			// filter line is; matching keeps the text as typed.
			echo := termsafe.Sanitize(filter)
			var ls []string
			if filter != "" {
				ls = append(ls, pad+"filter: "+echo)
			}
			if note != "" {
				ls = append(ls, pad+note)
			}
			if len(matches) == 0 && !namesLater(filter, q) {
				ls = append(ls, pad+fmt.Sprintf("nothing matches %q", echo))
			}
			from, to := page*numberedPage, min(len(matches), (page+1)*numberedPage)
			ls = append(ls, d.optionLines(all, matches[from:to], -1)...)
			if len(matches) > numberedPage {
				ls = append(ls, pad+fmt.Sprintf("%d to %d of %d; n for the next %d, p for the previous "+
					"(a lone n or p pages; type more to narrow by it)",
					from+1, to, len(matches), numberedPage))
			}
			ls = append(ls, d.optionLines(all, []int{len(all) - 1}, -1)...)
			ls = append(ls, d.typed(q)...)
			if state := d.state(q); len(state) > 0 {
				ls = append(ls, "")
				ls = append(ls, state...)
			}
			hint := NumberedHint
			if q.Typed != "" {
				hint = TypedHint
			}
			ls = append(ls, "", hint)
			w.lines(ls)
		}
		// paged reports whether the list on screen has pages: only then is a
		// lone "n" or "p" paging, as its paging line says; otherwise it
		// narrows like any other text.
		paged := func() bool { return len(narrow(filter, answers, q)) > numberedPage }
		show("")
		if err := discard(t.In); err != nil {
			return nil, err
		}
		term.LineReady()
		chosen, typed := -1, ""
		for chosen < 0 && typed == "" {
			if w.err != nil {
				return nil, w.err
			}
			line, err := in.line()
			if err != nil {
				if errors.Is(err, io.EOF) {
					return nil, fmt.Errorf("the input ended before %s was answered", q.ID)
				}
				return nil, err
			}
			switch text := strings.TrimSpace(line); {
			case isNumber(text):
				n, err := strconv.Atoi(text)
				if err != nil || n < 1 || n > len(all) {
					show(noSuchNumber(t.Withhold, text, len(all)))
					continue
				}
				chosen = n - 1
			case text == "n" && paged():
				page++
				show("")
			case text == "p" && paged():
				page--
				show("")
			case text == "?" && t.Explain:
				return nil, ErrExplain
			case text == "":
				filter, page = "", 0
				show("")
			case q.Typed != "":
				// A line that is not a number is the typed answer.
				typed = text
			default:
				filter, page = text, 0
				show("")
			}
		}
		if typed != "" {
			out = append(out, Answer{ID: a.Questions[i].ID, Value: typed, Label: termsafe.Sanitize(typed), Typed: true})
			if t.Withhold == nil || !t.Withhold(typed) {
				w.lines([]string{d.glyph + " " + q.Chip + ": " + termsafe.Sanitize(typed), ""})
			}
		} else {
			out = append(out, answerFor(a.Questions[i], all, chosen))
			w.lines([]string{d.glyph + " " + q.Chip + ": " + all[chosen].Label, ""})
		}
		if w.err != nil {
			return nil, w.err
		}
	}
	return out, nil
}

// answerFor is the answer recorded for choosing entry i of a question whose
// drawn entries are all: the value as the question carried it.
func answerFor(q question.Question, all []question.Option, i int) Answer {
	orig := entries(q)
	return Answer{ID: q.ID, Value: orig[i].Value, Label: all[i].Label, Later: i == len(all)-1}
}

// errWriter writes lines and keeps the first error.
type errWriter struct {
	w   io.Writer
	err error
}

func (e *errWriter) lines(ls []string) {
	if e.err != nil {
		return
	}
	_, e.err = io.WriteString(e.w, strings.Join(ls, "\n")+"\n")
}

// lineReader reads whole lines a byte at a time, so it never reads past the
// line it returns: what follows stays in the input for the next question.
// At a terminal a line the input ended, with no ENTER, is no line.
type lineReader struct {
	r   io.Reader
	tty bool
}

func (l *lineReader) line() (string, error) {
	var b []byte
	one := make([]byte, 1)
	for {
		n, err := l.r.Read(one)
		if n == 1 {
			if one[0] == '\n' {
				return string(b), nil
			}
			b = append(b, one[0])
			continue
		}
		if err != nil {
			if errors.Is(err, io.EOF) && len(b) > 0 && !l.tty {
				return string(b), nil
			}
			return "", err
		}
	}
}
