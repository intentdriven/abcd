package landreview

import (
	"cmp"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/capture"
)

// mask.go keeps the values and key lines the secret scanner reported when it
// read each touched file from end to end, both versions, and replaces them in
// every text the request is built from.

const (
	maskedSecret = "[redacted-secret]"
	// looseKeyLine is the shortest line of a key block that is blanked wherever
	// it occurs; a shorter one is blanked only where it is a whole line, so
	// that a few characters of a block's last line do not eat other text.
	looseKeyLine = 16
)

type secrets struct{ values, keyLines map[string]bool }

func (s *secrets) add(found capture.Secrets) {
	if s.values == nil {
		s.values, s.keyLines = map[string]bool{}, map[string]bool{}
	}
	for _, v := range found.Values {
		if v != "" {
			s.values[v] = true
		}
	}
	for _, l := range found.KeyLines {
		s.keyLines[l] = true
		if len(l) >= looseKeyLine {
			s.values[l] = true
		}
	}
}

// mask is text with every occurrence blanked, and how many spans that took.
// Spans are found on text as it stands and merged, so one value inside or
// across another leaves no remainder of either.
func (s secrets) mask(text string) (string, int) {
	type span struct{ from, to int }
	var spans []span
	for v := range s.values {
		for off := 0; ; {
			i := strings.Index(text[off:], v)
			if i < 0 {
				break
			}
			spans = append(spans, span{off + i, off + i + len(v)})
			off += i + 1
		}
	}
	if len(s.keyLines) > 0 {
		at := 0
		for _, line := range strings.SplitAfter(text, "\n") {
			// As it stands in a file, and after a diff's one-character prefix.
			for _, skip := range []int{0, 1} {
				if skip >= len(line) {
					continue
				}
				if l := strings.TrimSpace(line[skip:]); s.keyLines[l] {
					from := at + skip + strings.Index(line[skip:], l)
					spans = append(spans, span{from, from + len(l)})
					break
				}
			}
			at += len(line)
		}
	}
	if len(spans) == 0 {
		return text, 0
	}
	slices.SortFunc(spans, func(a, b span) int { return cmp.Or(cmp.Compare(a.from, b.from), cmp.Compare(b.to, a.to)) })
	var b strings.Builder
	n, done := 0, 0
	for i := 0; i < len(spans); {
		from, to := spans[i].from, spans[i].to
		for i++; i < len(spans) && spans[i].from < to; i++ {
			to = max(to, spans[i].to)
		}
		b.WriteString(text[done:from])
		b.WriteString(maskedSecret)
		done = to
		n++
	}
	b.WriteString(text[done:])
	return b.String(), n
}
