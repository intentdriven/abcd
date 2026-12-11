package term

import "time"

// EnterDebounce is how long after a question appears its ENTER is ignored:
// one burst of ENTERs answers one question, never the next ones too.
const EnterDebounce = 300 * time.Millisecond

// EnterGate holds a question's ENTER back for EnterDebounce from the moment
// it opens. Now is the clock, time.Now when nil; tests set it.
type EnterGate struct {
	Now    func() time.Time
	opened time.Time
}

// Open starts the debounce: the question has just appeared.
func (g *EnterGate) Open() { g.opened = g.now() }

// Admits reports whether an ENTER pressed now answers the question.
func (g *EnterGate) Admits() bool { return g.now().Sub(g.opened) >= EnterDebounce }

func (g *EnterGate) now() time.Time {
	if g.Now != nil {
		return g.Now()
	}
	return time.Now()
}
