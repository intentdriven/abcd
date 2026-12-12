package drivescreen

import (
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
)

// TestBeforeTheFirstLaneTheBoardNamesTheStage: where no run is drawn and no
// lane was taken, the board says the drain is judging, with the count of the
// issues it judges where known, while the drive works, and that no lane opened
// yet otherwise (iss-2612071558445690), so a drive that judges for minutes
// reads as working. Watched failing: the board said no run yet in every case.
func TestBeforeTheFirstLaneTheBoardNamesTheStage(t *testing.T) {
	now := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	f := Frame{Cols: 90, Rows: 30, UTF8: true, Color: term.Ansi16}
	for _, c := range []struct {
		word       string
		candidates int
		want       string
	}{
		{"working", 988, "judging 988 issues"},
		{"working", 1, "judging 1 issue"},
		{"working", 0, "judging the issues"},
		{"waiting", 988, "no lanes yet"},
	} {
		m := &Model{Candidates: c.candidates}
		m.Set(State{Word: c.word, Since: now, Written: now})
		var b strings.Builder
		for _, l := range f.BoardLines(m, BoardHead{Start: now}, "", now, 0) {
			b.WriteString(l.text() + "\n")
		}
		if !strings.Contains(b.String(), c.want) {
			t.Errorf("%s with %d candidates: the board lacks %q:\n%s", c.word, c.candidates, c.want, b.String())
		}
	}
}
