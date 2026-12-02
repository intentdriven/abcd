package drivekeys

import (
	"time"
	"unicode"
)

// EscWait is how long the reader waits after a read that left part of a
// sequence unfinished, a lone Esc byte above all, before deciding what it was:
// a terminal sends an arrow key's sequence in one write, so whatever has not
// come by then is not coming.
const EscWait = 50 * time.Millisecond

// PasteQuiet ends a bracketed paste whose end marker never came, once the
// input has been quiet this long: a lost marker must not swallow every key
// after it.
const PasteQuiet = time.Second

// MaxPaste is the most of a paste's printable characters a Paste carries.
const MaxPaste = 4096

// Decoder is the byte decoder the reader reads through (ask.NewKeyStream). It
// takes a terminal it does not trust: an unfinished sequence or character at
// the end of a read is held, within a bound, until the next read completes it
// or Expire decides it.
type Decoder interface {
	// Decode returns the keys complete in what was held and b.
	Decode(b []byte) []Key
	// Waiting reports whether something is held for the next read.
	Waiting() bool
	// Expire decides what is held, the wait being over: a lone Esc is Escape.
	Expire() []Key
}

// Paste is one bracketed paste. The drive takes no key from it: a search or a
// filter prompt takes its text, and everything else drops it whole.
type Paste struct {
	Text    string // its printable characters, at most MaxPaste
	Cut     bool   // it held more than MaxPaste of them
	Unended bool   // its end marker never came: it ended on PasteQuiet
}

// Read is what one read of the terminal, or one Expire, came to.
type Read struct {
	// Keys are the keys by name, in order; StopChord for C-x then C-c.
	Keys []string
	// Several is set when the read held more than one key, named or not, or
	// any part of a paste: a caller opens, answers or ends no stop on it.
	Several bool
	// Pastes are the pastes that ended in this read.
	Pastes []Paste
}

// Reader turns a terminal's reads into key names. It holds the little state
// there is: what the decoder holds, the C-x prefix, and a paste in progress.
// It keeps no clock of its own: the caller passes the time of each read and
// calls Expire once Deadline has passed. It is not safe for concurrent use.
type Reader struct {
	dec      Decoder
	last     time.Time // when the last read came
	prefix   bool      // C-x was read and its second key not yet
	pasting  bool
	paste    []rune
	pasteCut bool
}

// NewReader is a reader over d.
func NewReader(d Decoder) *Reader { return &Reader{dec: d} }

// Feed takes one read, b, that came at now.
func (r *Reader) Feed(b []byte, now time.Time) Read {
	r.last = now
	wasPasting := r.pasting
	out := r.take(r.dec.Decode(b))
	if wasPasting || r.pasting {
		out.Several = true
	}
	return out
}

// Deadline is when Expire next has something to decide, and false when the
// reader waits on nothing.
func (r *Reader) Deadline() (time.Time, bool) {
	switch {
	case r.dec.Waiting():
		return r.last.Add(EscWait), true
	case r.pasting:
		return r.last.Add(PasteQuiet), true
	}
	return time.Time{}, false
}

// Expire decides what the reader waits on once its deadline has passed at
// now: what the decoder holds after EscWait, a paste with no end after
// PasteQuiet. Before the deadline it does nothing.
func (r *Reader) Expire(now time.Time) Read {
	var out Read
	if r.dec.Waiting() {
		if now.Before(r.last.Add(EscWait)) {
			return out
		}
		wasPasting := r.pasting
		out = r.take(r.dec.Expire())
		if wasPasting {
			out.Several = true
		}
	}
	if r.pasting && !now.Before(r.last.Add(PasteQuiet)) {
		out.Pastes = append(out.Pastes, r.endPaste(true))
		out.Several = true
	}
	return out
}

// Prefix is what the key bar shows while a chord waits for its second key:
// "C-x-", or nothing.
func (r *Reader) Prefix() string {
	if r.prefix {
		return prefixC + "-"
	}
	return ""
}

// take names keys: a paste's keys go to the paste, C-x waits for the key
// after it, and a key outside the vocabulary is dropped.
func (r *Reader) take(keys []Key) Read {
	var out Read
	count := 0
	for _, k := range keys {
		switch k.Kind {
		case PasteStart:
			if !r.pasting {
				r.pasting, r.paste, r.pasteCut, r.prefix = true, nil, false, false
			}
			out.Several = true
			continue
		case PasteEnd:
			if r.pasting {
				out.Pastes = append(out.Pastes, r.endPaste(false))
			}
			out.Several = true
			continue
		}
		count++
		if r.pasting {
			r.addToPaste(k)
			continue
		}
		name, ok := Name(k)
		if r.prefix {
			r.prefix = false
			if ok && name == "C-c" {
				out.Keys = append(out.Keys, StopChord)
			}
			continue
		}
		if !ok {
			continue
		}
		if name == prefixC {
			r.prefix = true
			continue
		}
		out.Keys = append(out.Keys, name)
	}
	if count > 1 {
		out.Several = true
	}
	return out
}

// addToPaste keeps a pasted key's character, when it is a printable one and
// the paste is within MaxPaste.
func (r *Reader) addToPaste(k Key) {
	if k.Kind != Char || k.Mod != 0 || !unicode.IsPrint(k.Rune) {
		return
	}
	if len(r.paste) >= MaxPaste {
		r.pasteCut = true
		return
	}
	r.paste = append(r.paste, k.Rune)
}

// endPaste ends the paste in progress and returns it.
func (r *Reader) endPaste(unended bool) Paste {
	p := Paste{Text: string(r.paste), Cut: r.pasteCut, Unended: unended}
	r.pasting, r.paste, r.pasteCut = false, nil, false
	return p
}
