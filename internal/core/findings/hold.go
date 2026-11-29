package findings

import (
	"fmt"
	"sort"
	"strings"

	"github.com/intentdriven/abcd/internal/termsafe"
)

// hold.go — what of the list holds a session's stop, and the words the hold
// says (step 2 of spc-2611252115253843). The hold carries entry text, and goes
// only to the session that owns it; every other render names handles, kinds
// and the count alone.

const (
	// MaxHoldBytes bounds the hold's words.
	MaxHoldBytes = 3000
	// holdNamed is how many entries the hold names before it counts the rest.
	holdNamed = 10
	// holdTextBytes is how much of an entry's redacted text the hold carries.
	holdTextBytes = 120
)

// SessionOwed is session's open entries that count toward its hold, oldest
// first: every one where all is true (the person away, or an implementer's
// stage), and otherwise all but those the words alone made. A private entry
// is never on the open list, and holds nothing.
func (v View) SessionOwed(session string, all bool) []Entry {
	var out []Entry
	for _, e := range v.Open {
		if e.Session != session || e.Kind == KindPrivate || e.Words && !all {
			continue
		}
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].At.Equal(out[j].At) {
			return out[i].At.Before(out[j].At)
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// actWords is how the hold names each act's flag.
var actWords = map[Act]string{
	ActCaptured:    "--captured <iss-N>",
	ActSettled:     "--settled <record>",
	ActRefuted:     `--refuted "<test>"`,
	ActOwn:         `--own "<run on the base>"`,
	ActNotAFinding: `--not-a-finding "<reason>"`,
	ActPrivate:     "--private",
}

// HoldWords is the hold over owed, the entries fresh names first and marked
// new: each by handle, kind and holdTextBytes of its redacted text (or why it
// was withheld), holdNamed at most and then the count, the acts each kind
// present takes after abcd, the hook's own executable, and the word to name
// the handle on each line that answers; within MaxHoldBytes. short is the
// count and the command, said in its place beside an away reason too long to
// join.
func HoldWords(owed []Entry, fresh map[string]bool, abcd string) (reason, short string) {
	ordered := append([]Entry(nil), owed...)
	sort.SliceStable(ordered, func(i, j int) bool { return fresh[ordered[i].Name] && !fresh[ordered[j].Name] })
	head := fmt.Sprintf("abcd findings: this session's list holds %d finding(s) not yet answered, %d new since its last hold. Answer each before you stop:", len(ordered), countFresh(ordered, fresh))
	var kinds []Kind
	seen := map[Kind]bool{}
	for _, e := range ordered {
		if !seen[e.Kind] {
			seen[e.Kind] = true
			kinds = append(kinds, e.Kind)
		}
	}
	var acts []string
	for _, k := range kinds {
		var flags []string
		for _, a := range ClearingActs(k) {
			flags = append(flags, actWords[a])
		}
		acts = append(acts, string(k)+": "+strings.Join(flags, " | "))
	}
	tail := fmt.Sprintf("Fix what is yours to fix, then clear each with `%s capture owed <handle>` and one act its kind takes (%s). Where your closing text answers one, name the handle on each line that answers.",
		abcd, strings.Join(acts, "; "))
	short = fmt.Sprintf("abcd findings: %d finding(s) of this session's list are not yet answered; `%s capture owed` lists them and the act that clears each.", len(ordered), abcd)

	var b strings.Builder
	b.WriteString(head)
	budget := MaxHoldBytes - len(head) - len(tail) - 2 - len("\n- and 9999 more")
	named := 0
	for _, e := range ordered {
		if named == holdNamed {
			break
		}
		ln := "\n- " + e.Handle() + " (" + string(e.Kind)
		if fresh[e.Name] {
			ln += ", new"
		}
		ln += "): " + entryWords(e)
		if b.Len()-len(head)+len(ln) > budget {
			break
		}
		b.WriteString(ln)
		named++
	}
	if rest := len(ordered) - named; rest > 0 {
		fmt.Fprintf(&b, "\n- and %d more", rest)
	}
	b.WriteString("\n" + tail)
	reason = b.String()
	if len(reason) > MaxHoldBytes {
		reason = short
	}
	return reason, short
}

// entryWords is what the hold says of e's text: its first holdTextBytes,
// one clean line, or why it was withheld.
func entryWords(e Entry) string {
	if l := e.WithheldLine(); l != "" {
		return termsafe.CleanProseLine(l, 512)
	}
	return termsafe.CleanProseLine(strings.Join(strings.Fields(e.Text), " "), holdTextBytes)
}

func countFresh(es []Entry, fresh map[string]bool) int {
	n := 0
	for _, e := range es {
		if fresh[e.Name] {
			n++
		}
	}
	return n
}

// OwedLine is the person's line on a stop the list did not hold: the count of
// the session's findings still on the list and the command that lists them,
// or "" for none. It carries no entry's text.
func OwedLine(n int, abcd string) string {
	switch {
	case n <= 0:
		return ""
	case n == 1:
		return fmt.Sprintf("abcd: 1 finding this session put is still on the list; `%s capture owed` lists it.", abcd)
	}
	return fmt.Sprintf("abcd: %d findings this session put are still on the list; `%s capture owed` lists them.", n, abcd)
}
