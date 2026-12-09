package drivekeys

import (
	"time"
	"unicode"
)

// EscWait is how long the reader waits after a read that left part of a
// sequence unfinished, a lone Esc byte above all, before deciding what it was:
// a terminal sends an arrow key's sequence in one write, so whatever has not
// come by then is not coming. It is also how close to an earlier read that held
// a key, dropped a byte or was flagged a read must come to be flagged: bytes a
// terminal splits across reads arrive closer together than that, and keys a
// person types do not.
const EscWait = 50 * time.Millisecond

// PasteQuiet ends a bracketed paste whose end marker never came, once the
// input has been quiet this long: a lost marker must not swallow every key
// after it.
const PasteQuiet = time.Second

// PrefixWait is how long C-x waits for its second key before it lapses, so a
// stray C-x, or a paste that ends in one, never takes the person's next key.
const PrefixWait = 5 * time.Second

// MaxPaste is the most of a paste's printable characters a Paste carries.
const MaxPaste = 4096

// MinRead is the smallest buffer a caller reads the terminal into: more than
// the longest key the decoder takes (a protocol key with every field, 50
// bytes), so a full read always holds more than one key's bytes.
const MinRead = 64

// Decoder is the byte decoder the reader reads through (ask.NewKeyStream). It
// takes a terminal it does not trust: an unfinished sequence or character at
// the end of a read is held, within a bound, until the next read completes it
// or Expire decides it.
type Decoder interface {
	// Decode returns the keys complete in what was held and b.
	Decode(b []byte) []Key
	// Waiting reports whether something is held for the next read, or a
	// sequence is being dropped across reads.
	Waiting() bool
	// Expire decides what is held, the wait being over: a lone Esc is Escape.
	Expire() []Key
	// Dropped is how many bytes the decoder has dropped since it was made:
	// bytes that came to no key.
	Dropped() uint64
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
	// At is the time of the read: the time Feed was given, or for a key Expire
	// decided, the time of the read that held it.
	At time.Time
	// Keys are the keys by name, in order; StopChord for C-x then C-c.
	Keys []string
	// Several is set when the read held more than one key, named or not, or is
	// Unclean: a caller opens, answers or ends no stop on it.
	Several bool
	// Unclean is set when the read held more than its keys: bytes that came to
	// no key, a sequence open at its start or its end, any part of a paste, a
	// chord whose C-x came in a flagged read; or it came within EscWait of an
	// earlier read that held a key, dropped a byte or was flagged. A read that
	// is Several but not Unclean held keys alone, so a caller can tell the same
	// key pressed twice in one read from bytes that arrived together.
	Unclean bool
	// Pastes are the pastes that ended in this read.
	Pastes []Paste
	// Overdue, when Feed came after the reader's deadline, is what the wait
	// came to before this read's bytes were decoded: an earlier read, with its
	// own time and flags, that a caller takes first.
	Overdue *Read
}

// Reader turns a terminal's reads into key names. It holds the little state
// there is: what the decoder holds, the C-x prefix, a paste in progress and
// when a read last held a key, dropped a byte or was flagged. It keeps no clock of its own: the caller
// passes the time of each read and calls Expire once Deadline has passed (a
// Feed after the deadline decides it first). It is not safe for concurrent
// use.
type Reader struct {
	dec         Decoder
	last        time.Time // when the last read came
	busyAt      time.Time // when the last read that held a key, dropped a byte or was flagged came
	busy        bool      // some read has done so
	prefix      bool      // C-x was read and its second key not yet
	prefixAt    time.Time // when C-x was read
	prefixDirty bool      // C-x came in a flagged read
	pasting     bool
	paste       []rune
	pasteCut    bool
}

// NewReader is a reader over d.
func NewReader(d Decoder) *Reader { return &Reader{dec: d} }

// Feed takes one read, b, that came at now. A wait whose deadline has passed
// is decided first and reported as the read's Overdue.
//
// The caller reads into a buffer of at least MinRead bytes, so a read that
// fills its buffer can never be one key alone: the flag then holds even for
// a paste of padded keys delivered one buffer at a time. ask's answer loop
// reads 256 bytes at a time (ask/loop.go), which meets it.
func (r *Reader) Feed(b []byte, now time.Time) Read {
	var overdue *Read
	if at, ok := r.Deadline(); ok && !now.Before(at) {
		if o := r.Expire(now); len(o.Keys) > 0 || len(o.Pastes) > 0 {
			overdue = &o
		}
	}
	soon := r.busy && now.Sub(r.busyAt) < EscWait
	began := r.dec.Waiting() || r.pasting
	dropped := r.dec.Dropped()
	r.last = now
	keys := r.dec.Decode(b)
	out, armed := r.take(keys)
	out.At, out.Overdue = now, overdue
	if soon || began || r.dec.Waiting() || r.pasting || r.dec.Dropped() != dropped {
		out.Unclean = true
	}
	if len(keys) > 0 || r.dec.Dropped() != dropped {
		r.busy, r.busyAt = true, now
	}
	r.settle(&out, armed)
	return out
}

// Deadline is when Expire next has something to decide, and false when the
// reader waits on nothing.
func (r *Reader) Deadline() (time.Time, bool) {
	var at time.Time
	ok := false
	earliest := func(t time.Time) {
		if !ok || t.Before(at) {
			at, ok = t, true
		}
	}
	if r.dec.Waiting() {
		earliest(r.last.Add(EscWait))
	}
	if r.pasting {
		earliest(r.last.Add(PasteQuiet))
	}
	if r.prefix {
		earliest(r.prefixAt.Add(PrefixWait))
	}
	return at, ok
}

// Expire decides what the reader waits on once its deadline has passed at
// now: what the decoder holds after EscWait, a paste with no end after
// PasteQuiet, a C-x prefix after PrefixWait. Before a deadline it does
// nothing about that wait. The Read carries the time of the read that held
// what it decided, and is clean only when it decided one key and dropped
// nothing.
func (r *Reader) Expire(now time.Time) Read {
	out := Read{At: r.last}
	if r.prefix && !now.Before(r.prefixAt.Add(PrefixWait)) {
		r.prefix, r.prefixDirty = false, false
	}
	if r.dec.Waiting() && !now.Before(r.last.Add(EscWait)) {
		wasPasting := r.pasting
		dropped := r.dec.Dropped()
		keys := r.dec.Expire()
		out, _ = r.take(keys) // Expire decides Esc or a Meta key, never C-x
		out.At = r.last
		if wasPasting || len(keys) != 1 || r.dec.Dropped() != dropped {
			out.Unclean = true
		}
	}
	if r.pasting && !now.Before(r.last.Add(PasteQuiet)) {
		out.Pastes = append(out.Pastes, r.endPaste(true))
		out.Unclean = true
	}
	r.settle(&out, false)
	return out
}

// settle sets Several from Unclean and remembers a flagged read, for the
// next read that comes soon after it. A C-x armed in a flagged read marks
// the chord it opens.
func (r *Reader) settle(out *Read, armed bool) {
	if out.Unclean {
		out.Several = true
	}
	if out.Several {
		r.busy, r.busyAt = true, r.last
		if armed {
			r.prefixDirty = true
		}
	}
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
// after it, and a key outside the vocabulary is dropped. armed reports a C-x
// that opened the chord in these keys, for settle to mark when the read is
// flagged.
func (r *Reader) take(keys []Key) (out Read, armed bool) {
	count := 0
	for _, k := range keys {
		switch k.Kind {
		case PasteStart:
			if !r.pasting {
				r.pasting, r.paste, r.pasteCut, r.prefix = true, nil, false, false
			}
			out.Unclean = true
			continue
		case PasteEnd:
			if r.pasting {
				out.Pastes = append(out.Pastes, r.endPaste(false))
			}
			out.Unclean = true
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
				if r.prefixDirty {
					out.Unclean = true
				}
			}
			continue
		}
		if !ok {
			continue
		}
		if name == prefixC {
			r.prefix, r.prefixAt, r.prefixDirty, armed = true, r.last, false, true
			continue
		}
		out.Keys = append(out.Keys, name)
	}
	if count > 1 {
		out.Several = true
	}
	return out, armed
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
