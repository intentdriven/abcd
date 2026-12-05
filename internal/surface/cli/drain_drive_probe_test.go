package cli

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// drain_drive_probe_test.go proves the pure half of step 9 of
// spc-2611251808081374 ("What the terminal is asked", "The terminal is a trust
// boundary"): the questions, and the answers parsed as hostile on a fixture
// clock. Each security point is a test of its own, named for it.

var probeT0 = time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)

// at is the fixture clock ms milliseconds after the questions.
func at(ms int) time.Time { return probeT0.Add(time.Duration(ms) * time.Millisecond) }

// The answers a terminal that supports everything sends, one by one.
const (
	ansFrames   = "\x1b[?2026;2$y"
	ansSize     = "\x1b[?2048;2$y"
	ansFocus    = "\x1b[?1004;2$y"
	ansPaste    = "\x1b[?2004;1$y" // set: bracketed paste was switched on before the question
	ansKeyboard = "\x1b[?0u"
	ansNarrow   = "\x1b[12;2R"
	ansWide     = "\x1b[12;3R"
	ansAttrs    = "\x1b[?62;22c"
)

// newProbe is a probe asked at probeT0 of an 80 by 24 window.
func newProbe() *driveProbe { return newDriveProbe(probeT0, 80, 24) }

// leftoverKeys is what the key decoder makes of leftover bytes: the keys of
// one read, and of the wait after it.
func leftoverKeys(b []byte) []string {
	r := drivekeys.NewReader(ask.NewKeyStream())
	rd := r.Feed(b, probeT0)
	keys := append([]string(nil), rd.Keys...)
	for _, p := range rd.Pastes {
		keys = append(keys, "paste:"+p.Text)
	}
	ex := r.Expire(probeT0.Add(time.Hour))
	return append(keys, ex.Keys...)
}

// joined is the bytes of rs, in order.
func joined(rs []probeRead) []byte {
	var b []byte
	for _, r := range rs {
		b = append(b, r.Bytes...)
	}
	return b
}

// probeFeed is p.feed's bytes, joined.
func probeFeed(p *driveProbe, b []byte, now time.Time) []byte { return joined(p.feed(b, now)) }

// probeExpire is p.expire's bytes, joined.
func probeExpire(p *driveProbe, now time.Time) []byte { return joined(p.expire(now)) }

// timedRead is one read of the terminal and its time.
type timedRead struct {
	at time.Time
	b  []byte
}

// keyTally collects what a key reader read: every name, and the names read in
// a read clean enough to act on (not Several).
type keyTally struct{ names, actionable []string }

func (k *keyTally) take(rd drivekeys.Read) {
	for _, x := range []*drivekeys.Read{rd.Overdue, &rd} {
		if x == nil {
			continue
		}
		k.names = append(k.names, x.Keys...)
		if !x.Several {
			k.actionable = append(k.actionable, x.Keys...)
		}
	}
}

// readKeys feeds a key reader the reads directly, each at its own time, then
// the wait to end.
func readKeys(reads []timedRead, end time.Time) keyTally {
	r := drivekeys.NewReader(ask.NewKeyStream())
	var k keyTally
	for _, rd := range reads {
		k.take(r.Feed(rd.b, rd.at))
	}
	k.take(r.Expire(end))
	return k
}

// throughProbe feeds a key reader the reads as the probe gives them back, as
// the drive's loop does: each probeRead at its own time, one that is Holding
// marked Unclean and Several. It reports whether the probe took any byte.
func throughProbe(p *driveProbe, reads []timedRead, end time.Time) (keyTally, bool) {
	r := drivekeys.NewReader(ask.NewKeyStream())
	var k keyTally
	in, out := 0, 0
	give := func(prs []probeRead) {
		for _, pr := range prs {
			out += len(pr.Bytes)
			if len(pr.Bytes) == 0 {
				continue
			}
			rd := r.Feed(pr.Bytes, pr.At)
			if pr.Holding {
				rd.Unclean, rd.Several = true, true
			}
			k.take(rd)
		}
	}
	for _, rd := range reads {
		in += len(rd.b)
		give(p.feed(rd.b, rd.at))
	}
	give(p.expire(end))
	k.take(r.Expire(end))
	return k, in != out
}

// (hostile answers) Held bytes go back at the time of the read that brought
// them, so the key reader reads every key as it would have without the probe:
// an Esc held while a question is open, then v 120 milliseconds later, is Esc
// then v, never M-v; Esc then [A is Esc and two characters, never up.
func TestDriveProbeHeldBytesKeepTheirReadsTime(t *testing.T) {
	for _, c := range []struct{ first, second, want string }{
		{"\x1b", "v", "ESC v"},
		{"\x1b", "[A", "ESC [ A"},
		{"\x1b[", "A", "A"},
		{"\x1b[?20", "26;2$y", "2 6 ; 2 $ y"},
	} {
		reads := []timedRead{{at(10), []byte(c.first)}, {at(130), []byte(c.second)}}
		direct := readKeys(reads, at(5000))
		got, took := throughProbe(newProbe(), reads, at(5000))
		if took {
			t.Errorf("%q then %q: the probe took bytes", c.first, c.second)
		}
		if strings.Join(got.names, " ") != c.want || strings.Join(direct.names, " ") != c.want {
			t.Errorf("%q then %q: keys %q through the probe, %q direct, want %q", c.first, c.second, got.names, direct.names, c.want)
		}
		if !slices.Equal(got.actionable, direct.actionable) {
			t.Errorf("%q then %q: actionable %q through the probe, %q direct", c.first, c.second, got.actionable, direct.actionable)
		}
	}
}

// (hostile answers) Two reads are never given back as one, even at one time:
// an Esc held from one read and a v from the next stay two reads for the key
// reader, which judges the second unclean as it would without the probe,
// never a clean M-v.
func TestDriveProbeReadsAreNeverMergedAtOneTime(t *testing.T) {
	rs := newProbe().feed([]byte("\x1b"), at(10))
	if len(rs) != 1 || len(rs[0].Bytes) != 0 || !rs[0].Holding {
		t.Fatalf("first read %+v", rs)
	}
	reads := []timedRead{{at(10), []byte("\x1b")}, {at(10), []byte("v")}, {at(10), []byte("\x1b[")}, {at(10), []byte("A")}}
	got, took := throughProbe(newProbe(), reads, at(5000))
	direct := readKeys(reads, at(5000))
	if took || !slices.Equal(got.names, direct.names) || !slices.Equal(got.actionable, direct.actionable) {
		t.Fatalf("through the probe %+v (took %v), direct %+v", got, took, direct)
	}
	if len(got.actionable) != 0 {
		t.Fatalf("acted on %q", got.actionable)
	}
}

// (hostile answers) A read that ends in a sequence the probe holds is reported
// Holding, so the key reader's flag on a read ending inside a sequence holds:
// q then an unfinished CSI is never a clean q.
func TestDriveProbeReadEndingInAHeldSequenceIsFlagged(t *testing.T) {
	rs := newProbe().feed([]byte("q\x1b["), at(10))
	last := rs[len(rs)-1]
	if string(last.Bytes) != "q" || !last.Holding || !last.At.Equal(at(10)) {
		t.Fatalf("reads %+v, want q at 10ms, holding", rs)
	}
	reads := []timedRead{{at(10), []byte("q\x1b[")}, {at(20), []byte("A")}}
	got, _ := throughProbe(newProbe(), reads, at(5000))
	direct := readKeys(reads, at(5000))
	if len(got.actionable) != 0 || len(direct.actionable) != 0 {
		t.Fatalf("actionable %q through the probe, %q direct, want none", got.actionable, direct.actionable)
	}
}

// (hostile answers) Nothing is held longer than the key reader's own wait
// after its last byte: the deadline is drivekeys.EscWait after it, and what is
// given back then carries the time of its read.
func TestDriveProbeHoldsNoLongerThanTheKeyReadersWait(t *testing.T) {
	p := newProbe()
	probeFeed(p, []byte("\x1b[?20"), at(10))
	if d, ok := p.deadline(); !ok || !d.Equal(at(10).Add(drivekeys.EscWait)) {
		t.Fatalf("deadline %v %v, want EscWait after the held byte", d, ok)
	}
	rs := p.expire(at(10).Add(drivekeys.EscWait))
	if string(joined(rs)) != "\x1b[?20" || !rs[0].At.Equal(at(10)) {
		t.Fatalf("expire gave %+v", rs)
	}
}

// (hostile answers) Once the key reader's wait has passed after an Esc it took
// as a key, the parser starts afresh: an answer after it is taken.
func TestDriveProbeStartsAfreshAfterTheKeyReadersWait(t *testing.T) {
	p := newProbe()
	probeFeed(p, []byte(ansAttrs), at(1)) // the start's questions are over
	if left := probeFeed(p, []byte("\x1b"), at(300)); string(left) != "\x1b" {
		t.Fatalf("an Esc with no question open was held: %q", left) // given back: a key
	}
	p.askCursor(at(5000), 80, 24)
	if left := probeFeed(p, []byte("\x1b[12;1R"), at(5010)); len(left) != 0 {
		t.Fatalf("the answer after an earlier Esc was not taken: %q", left)
	}
	if _, _, ok := p.cursor(); !ok {
		t.Fatal("no cursor answer")
	}
}

func TestDriveProbeQuestionsAreOneWriteWithAttributesLast(t *testing.T) {
	q := string(driveProbeQuestions())
	for _, want := range []string{
		"\x1b[?2026$p", "\x1b[?2048$p", "\x1b[?1004$p", "\x1b[?2004$p",
		"\x1b[?u",
		"\r" + driveProbeGlyph + "\x1b[6n\r\x1b[K",
	} {
		if strings.Count(q, want) != 1 {
			t.Errorf("the questions %q hold %q %d times, want once", q, want, strings.Count(q, want))
		}
	}
	if !strings.HasSuffix(q, "\x1b[c") || strings.Count(q, "\x1b[c") != 1 {
		t.Fatalf("the questions %q do not end with the device-attributes question, once", q)
	}
	if textwidth.Columns(driveProbeGlyph) != 1 || textwidth.WideColumns(driveProbeGlyph) != 2 {
		t.Fatalf("the probe's glyph %q is not East Asian ambiguous", driveProbeGlyph)
	}
}

// With a terminal that answers a chosen subset, only what was answered is on.
func TestDriveProbeOnlyWhatWasAnsweredIsOn(t *testing.T) {
	for _, c := range []struct {
		name    string
		answers string
		want    driveTermFeatures
	}{
		{"everything", ansFrames + ansSize + ansFocus + ansPaste + ansKeyboard + ansNarrow + ansAttrs,
			driveTermFeatures{Frames: true, SizeReports: true, Focus: true, Paste: true, PasteConfirmed: true, Keyboard: true, Attributes: true}},
		{"frames alone", ansFrames + ansAttrs, driveTermFeatures{Frames: true, Attributes: true}},
		{"keyboard alone", ansKeyboard + ansAttrs, driveTermFeatures{Keyboard: true, Attributes: true}},
		{"focus and size", ansSize + ansFocus + ansAttrs, driveTermFeatures{SizeReports: true, Focus: true, Attributes: true}},
		{"modes not recognised", "\x1b[?2026;0$y\x1b[?2048;4$y\x1b[?1004;0$y" + ansAttrs, driveTermFeatures{Attributes: true}},
		{"permanently set", "\x1b[?2026;3$y" + ansAttrs, driveTermFeatures{Frames: true, Attributes: true}},
		{"wide", ansWide + ansAttrs, driveTermFeatures{AmbiguousWide: true, Attributes: true}},
		{"attributes alone", ansAttrs, driveTermFeatures{Attributes: true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := newProbe()
			if left := probeFeed(p, []byte(c.answers), at(30)); len(left) != 0 {
				t.Fatalf("leftover %q", left)
			}
			if got := p.features(); got != c.want {
				t.Fatalf("features = %+v, want %+v", got, c.want)
			}
			if !p.done(at(30)) {
				t.Fatal("not done once the device attributes answered")
			}
		})
	}
}

// With nothing answered every feature stays off, and the wait ends at 200
// milliseconds on the fixture clock.
func TestDriveProbeNothingAnsweredLeavesEverythingOff(t *testing.T) {
	p := newProbe()
	if p.done(at(199)) {
		t.Fatal("done before the wait was over")
	}
	if d, ok := p.deadline(); !ok || !d.Equal(at(200)) {
		t.Fatalf("deadline = %v %v, want 200ms after the questions", d, ok)
	}
	if left := probeExpire(p, at(200)); len(left) != 0 {
		t.Fatalf("expire gave %q", left)
	}
	if !p.done(at(200)) {
		t.Fatal("not done at 200ms")
	}
	if got := p.features(); got != (driveTermFeatures{}) || got.anyAnswered() {
		t.Fatalf("features = %+v with nothing answered", got)
	}
	if _, ok := p.deadline(); ok {
		t.Fatal("a deadline remains once the wait is over")
	}
}

func TestDriveProbeWaitIsAtMost200Milliseconds(t *testing.T) {
	p := newProbe()
	if left := probeFeed(p, []byte(ansFrames), at(199)); len(left) != 0 || !p.features().Frames {
		t.Fatalf("an answer at 199ms was not taken: %q", left)
	}
	p = newProbe()
	if left := probeFeed(p, []byte(ansFrames), at(200)); string(left) != ansFrames || p.features().Frames {
		t.Fatalf("an answer at 200ms was taken: %q", left)
	}
	if !p.done(at(200)) {
		t.Fatal("still waiting at 200ms")
	}
}

// (hostile answers) An answer that arrives late is not taken, and goes to the
// key decoder, which drops it whole.
func TestDriveProbeLateAnswerGoesToTheKeyDecoder(t *testing.T) {
	all := ansFrames + ansSize + ansFocus + ansPaste + ansKeyboard + ansWide + ansAttrs
	p := newProbe()
	left := probeFeed(p, []byte(all), at(201))
	if string(left) != all {
		t.Fatalf("leftover %q, want every late answer", left)
	}
	if got := p.features(); got != (driveTermFeatures{}) {
		t.Fatalf("late answers switched on %+v", got)
	}
	if keys := leftoverKeys(left); len(keys) != 0 {
		t.Fatalf("the key decoder read %q from late answers", keys)
	}
}

// (hostile answers) An answer over its bound is not taken, and is dropped
// whole by the key decoder.
func TestDriveProbeAnswerOverItsBoundIsNotTaken(t *testing.T) {
	for _, over := range []string{
		"\x1b[?02026;2$y", // five digits of mode
		"\x1b[?2026;02$y", // two digits of value
		"\x1b[?0000u",     // four digits of flags
		"\x1b[?" + strings.Repeat("1;", 40) + "1c", // attributes past the bound
		"\x1b[00012;2R",  // five digits of row
		"\x1b[12;00003R", // five digits of column
		"\x1b[?2026;2" + strings.Repeat(" ", 70) + "$y", // padded past the bound
	} {
		p := newProbe()
		left := probeFeed(p, []byte(over+"q"), at(10))
		if string(left) != over+"q" {
			t.Errorf("%q: leftover %q, want it whole", over, left)
		}
		if got := p.features(); got != (driveTermFeatures{}) {
			t.Errorf("%q switched on %+v", over, got)
		}
		if keys := leftoverKeys(left); len(keys) != 1 || keys[0] != "q" {
			t.Errorf("%q: the key decoder read %q, want q alone", over, keys)
		}
	}
}

// (hostile answers) An answer not in the form asked for is not taken, and is
// dropped whole by the key decoder.
func TestDriveProbeAnswerNotInTheFormAskedIsNotTaken(t *testing.T) {
	for _, odd := range []string{
		"\x1b[?25;1$y",            // a mode not asked about
		"\x1b[?2026;5$y",          // a value outside 0 to 4
		"\x1b[2026;2$y",           // no '?'
		"\x1b[?2026;2$x",          // the wrong final
		"\x1b[?2026;2;3$y",        // a field too many
		"\x1b[?2026$y",            // no value
		"\x1b[?;2$y",              // no mode
		"\x1b[?1;2u",              // keyboard flags with a field too many
		"\x1b[?u",                 // keyboard flags missing
		"\x1b[>1;10;0c",           // the secondary attributes
		"\x1b[?62;;22c",           // an empty field
		"\x1b[?62:22c",            // a sub-field
		"\x1b[?12;3R",             // a cursor report with '?'
		"\x1b[12;5R",              // a column the probe cannot have drawn
		"\x1b[12R",                // one field
		"\x1b[0;2R",               // row 0
		"\x1b]11;rgb:0/0/0\x1b\\", // an OSC answer never asked for
	} {
		p := newProbe()
		left := probeFeed(p, []byte(odd), at(10))
		if string(left) != odd {
			t.Errorf("%q: leftover %q, want it whole", odd, left)
		}
		if got := p.features(); got != (driveTermFeatures{}) {
			t.Errorf("%q switched on %+v", odd, got)
		}
		if keys := leftoverKeys(left); len(keys) != 0 {
			t.Errorf("%q: the key decoder read %q", odd, keys)
		}
	}
}

// Keys typed while the answers come pass to the key decoder in order, with
// the answers taken out.
func TestDriveProbeKeysAroundAnswersPassInOrder(t *testing.T) {
	p := newProbe()
	left := probeFeed(p, []byte("q"+ansFrames+"a\x1b[A"+ansKeyboard+"\x03"), at(20))
	if string(left) != "qa\x1b[A\x03" {
		t.Fatalf("leftover %q", left)
	}
	if f := p.features(); !f.Frames || !f.Keyboard {
		t.Fatalf("features %+v", f)
	}
	if keys := leftoverKeys(left); strings.Join(keys, " ") != "q a up C-c" {
		t.Fatalf("keys %q", keys)
	}
}

// An answer split across reads is held, within its bound, and taken whole.
func TestDriveProbeAnswerSplitAcrossReadsIsTaken(t *testing.T) {
	p := newProbe()
	for i, part := range []string{"\x1b", "[?20", "04;1", "$y"} {
		if left := probeFeed(p, []byte(part), at(10+i)); len(left) != 0 {
			t.Fatalf("part %d gave %q", i, left)
		}
	}
	if f := p.features(); !f.Paste || !f.PasteConfirmed {
		t.Fatalf("features %+v", f)
	}
}

// What is held is given to the key decoder once the wait is over, in order: a
// lone Esc the person typed is not lost.
func TestDriveProbeHeldBytesGoToTheDecoderAtTheDeadline(t *testing.T) {
	p := newProbe()
	if left := probeFeed(p, []byte("x\x1b"), at(10)); string(left) != "x" {
		t.Fatalf("leftover %q", left)
	}
	if d, ok := p.deadline(); !ok || !d.Equal(at(60)) {
		t.Fatalf("deadline %v %v", d, ok)
	}
	if left := probeExpire(p, at(40)); len(left) != 0 {
		t.Fatalf("expire before the deadline gave %q", left)
	}
	if left := probeExpire(p, at(60)); string(left) != "\x1b" {
		t.Fatalf("expire gave %q", left)
	}
	p = newProbe()
	probeFeed(p, []byte("\x1b[?20"), at(10))
	if left := probeFeed(p, []byte("26;2$y"), at(250)); string(left) != "\x1b[?2026;2$y" || p.features().Frames {
		t.Fatalf("an answer completed late: %q, %+v", left, p.features())
	}
}

// (hostile answers) An answer is taken once: a second answer to the same
// question is not.
func TestDriveProbeSecondAnswerIsNotTaken(t *testing.T) {
	p := newProbe()
	left := probeFeed(p, []byte("\x1b[?2026;4$y"+"\x1b[?2026;2$y"), at(10))
	if string(left) != "\x1b[?2026;2$y" || p.features().Frames {
		t.Fatalf("leftover %q, features %+v", left, p.features())
	}
}

// (hostile answers) Nothing is taken after the device attributes, which a
// terminal answers last.
func TestDriveProbeNothingIsTakenAfterTheAttributes(t *testing.T) {
	p := newProbe()
	left := probeFeed(p, []byte(ansAttrs+ansFrames+ansAttrs), at(10))
	if string(left) != ansFrames+ansAttrs || p.features().Frames {
		t.Fatalf("leftover %q, features %+v", left, p.features())
	}
}

// (hostile answers) Answer-shaped bytes inside a bracketed paste are pasted
// text, never an answer.
func TestDriveProbeNoAnswerInsideAPaste(t *testing.T) {
	in := "\x1b[200~" + ansPaste + ansKeyboard + ansAttrs + "\x1b[201~"
	p := newProbe()
	left := probeFeed(p, []byte(in), at(10))
	if string(left) != in || p.features() != (driveTermFeatures{}) {
		t.Fatalf("leftover %q, features %+v", left, p.features())
	}
	if left := probeFeed(p, []byte(ansFrames), at(20)); len(left) != 0 || !p.features().Frames {
		t.Fatalf("an answer after the paste ended was not taken: %q", left)
	}
}

// (hostile answers) An answer whose removal would join the bytes around it
// into a key the terminal never sent is not taken: after a lone Esc, after an
// unfinished character, and where it cuts a sequence or a control string.
func TestDriveProbeTakingAnAnswerJoinsNothing(t *testing.T) {
	for _, c := range []struct{ before, after string }{
		{"\x1b", "[A"},       // Esc, then up once joined
		{"\xe2\x94", "\x80"}, // an unfinished character, whole once joined
		{"\x1b[1;5", "A"},    // a cut sequence, C-up once joined
		{"\x1b]0;x", "q"},    // a cut control string, swallowing q once joined
	} {
		in := c.before + ansFrames + c.after
		p := newProbe()
		left := probeFeed(p, []byte(in), at(10))
		if string(left) != in || p.features().Frames {
			t.Errorf("%q: leftover %q, features %+v", in, left, p.features())
		}
		if got, want := leftoverKeys(left), leftoverKeys([]byte(in)); strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("%q: keys %q, want %q", in, got, want)
		}
	}
}

// (cursor report) A cursor report is taken only within 200 milliseconds of its
// question, and only with a row and a column inside the window.
func TestDriveProbeCursorReportOnlyInTimeAndInsideTheWindow(t *testing.T) {
	for _, c := range []struct {
		report string
		ms     int
		taken  bool
	}{
		{"\x1b[24;3R", 10, true},
		{"\x1b[25;3R", 10, false}, // below the window
		{"\x1b[12;3R", 200, false},
		{"\x1b[1;3R", 10, false}, // the form of a modified F3
	} {
		p := newDriveProbe(probeT0, 80, 24)
		left := probeFeed(p, []byte(c.report), at(c.ms))
		if taken := len(left) == 0; taken != c.taken {
			t.Errorf("%q at %dms: taken %v, want %v", c.report, c.ms, taken, c.taken)
		}
		if p.features().AmbiguousWide != c.taken {
			t.Errorf("%q at %dms: wide %v", c.report, c.ms, p.features().AmbiguousWide)
		}
	}
	p := newDriveProbe(probeT0, 2, 24) // a window too narrow for the probe's column
	if left := probeFeed(p, []byte("\x1b[12;3R"), at(10)); len(left) == 0 {
		t.Fatal("a column outside a two-column window was taken")
	}
}

// (cursor report) After a resize, a report is taken only within 200
// milliseconds of the question and only inside the new window.
func TestDriveProbeCursorReportAfterAResize(t *testing.T) {
	p := newProbe()
	probeFeed(p, []byte(ansAttrs), at(5))
	if left := probeFeed(p, []byte("\x1b[10;1R"), at(1000)); len(left) == 0 {
		t.Fatal("a report with no question was taken")
	}
	p.askCursor(at(2000), 40, 10)
	if d, ok := p.deadline(); !ok || !d.Equal(at(2200)) {
		t.Fatalf("deadline %v %v", d, ok)
	}
	if left := probeFeed(p, []byte("\x1b[11;1R"), at(2010)); len(left) == 0 {
		t.Fatal("a row outside the new window was taken")
	}
	if left := probeFeed(p, []byte("\x1b[10;41R"), at(2010)); len(left) == 0 {
		t.Fatal("a column outside the new window was taken")
	}
	if left := probeFeed(p, []byte("\x1b[10;1R"), at(2199)); len(left) != 0 {
		t.Fatalf("a report in time and inside was not taken: %q", left)
	}
	if row, col, ok := p.cursor(); !ok || row != 10 || col != 1 {
		t.Fatalf("cursor %d %d %v", row, col, ok)
	}
	if left := probeFeed(p, []byte("\x1b[9;1R"), at(2100)); len(left) == 0 {
		t.Fatal("a second report to one question was taken")
	}
	p.askCursor(at(3000), 40, 10)
	if _, _, ok := p.cursor(); ok {
		t.Fatal("a new question kept the last answer")
	}
	if left := probeFeed(p, []byte("\x1b[5;1R"), at(3200)); len(left) == 0 {
		t.Fatal("a report at 200ms was taken")
	}
}

// An ambiguous character reported two columns wide selects the ASCII glyph
// set.
func TestDriveProbeAmbiguousWideSelectsTheASCIIGlyphs(t *testing.T) {
	for _, c := range []struct {
		report string
		ascii  bool
	}{{ansWide, true}, {ansNarrow, false}} {
		p := newProbe()
		probeFeed(p, []byte(c.report+ansAttrs), at(10))
		f := drivescreen.Frame{Cols: 80, Rows: 24, UTF8: true, AmbiguousWide: p.features().AmbiguousWide}
		if f.ASCII() != c.ascii {
			t.Errorf("%q: ASCII %v, want %v", c.report, f.ASCII(), c.ascii)
		}
	}
}

// Bracketed paste is reported apart: recognised is one thing, confirmed set
// (which lifts the 100-millisecond floor) another.
func TestDriveProbeBracketedPasteIsConfirmedApart(t *testing.T) {
	for _, c := range []struct {
		value            string
		paste, confirmed bool
	}{
		{"1", true, true}, {"3", true, true}, {"2", true, false}, {"0", false, false}, {"4", false, false},
	} {
		p := newProbe()
		probeFeed(p, []byte("\x1b[?2004;"+c.value+"$y"+ansAttrs), at(10))
		f := p.features()
		if f.Paste != c.paste || f.PasteConfirmed != c.confirmed {
			t.Errorf("value %s: paste %v confirmed %v", c.value, f.Paste, f.PasteConfirmed)
		}
	}
	if (driveTermFeatures{PasteConfirmed: true}).floorLifted() != true || (driveTermFeatures{Paste: true}).floorLifted() {
		t.Fatal("floorLifted does not follow the confirmation alone")
	}
}

// What the table of the spec switches on from the answers.
func TestDriveProbeFeatureUses(t *testing.T) {
	none := driveTermFeatures{Attributes: true}
	if none.anyAnswered() || none.links() || none.progress() || none.title() || none.notify() || none.clipboard() {
		t.Fatalf("a terminal that answered only its attributes gets %+v", none)
	}
	frames := driveTermFeatures{Frames: true}
	if !frames.anyAnswered() || !frames.links() || !frames.progress() || !frames.title() || frames.notify() || frames.clipboard() {
		t.Fatal("frames alone should allow links, progress and the title, and nothing else")
	}
	if !(driveTermFeatures{Focus: true}).notify() || !(driveTermFeatures{Keyboard: true}).clipboard() {
		t.Fatal("focus allows notifications, and the keyboard answer the clipboard")
	}
	if !(driveTermFeatures{Paste: true}).anyAnswered() {
		t.Fatal("a paste answer is an answer")
	}
}

func TestDriveProbeFeaturesSwitchOnOnlyAnswered(t *testing.T) {
	var s drivescreen.Switched
	on := driveTermFeatures{Frames: true, Focus: true}.switchOn(&s)
	want := drivescreen.FocusEvents(true) + drivescreen.TitlePush()
	if on != want {
		t.Fatalf("switchOn wrote %q, want %q", on, want)
	}
	want2 := []drivescreen.Feature{drivescreen.FeatureFrames, drivescreen.FeatureFocus, drivescreen.FeatureTitle}
	if got := s.List(); !slices.Equal(got, want2) {
		t.Fatalf("on: %v, want %v", got, want2)
	}
	var none drivescreen.Switched
	if on := (driveTermFeatures{Attributes: true}).switchOn(&none); on != "" || len(none.List()) != 0 {
		t.Fatalf("nothing answered switched on %q", on)
	}
}

// FuzzDriveProbe holds the probe to what it may do with any input, cut into
// reads at any times: the bytes it gives back are the input with whole
// answers taken out, in order and in time order; it never holds more than its
// bound; and where it took nothing, the key reader fed through it reads the
// same keys, and the same keys clean enough to act on, as fed directly.
func FuzzDriveProbe(f *testing.F) {
	for _, s := range []string{
		ansFrames + ansSize + ansFocus + ansPaste + ansKeyboard + ansWide + ansAttrs,
		"q\x1b[A\x1b", "\x1b[200~" + ansFrames, "\x1b]0;x" + ansFrames + "q", "\xe2" + ansKeyboard,
		"\x1b[?" + strings.Repeat("9", 200), "\x1bv\x1b[Aq\x1b", "\x18\x03a\x1b[1;5A",
	} {
		for _, gap := range []uint16{0, 30, 120} {
			f.Add([]byte(s), uint8(3), gap)
			f.Add([]byte(s), uint8(0), gap)
		}
	}
	f.Fuzz(func(t *testing.T, in []byte, cut uint8, gap uint16) {
		orig := bytes.Clone(in)
		var reads []timedRead
		now := probeT0
		for len(in) > 0 {
			n := int(cut)%len(in) + 1
			reads = append(reads, timedRead{now, in[:n]})
			in = in[n:]
			now = now.Add(time.Duration(gap%300) * time.Millisecond)
		}
		end := now.Add(time.Hour)

		p := newProbe()
		var out []byte
		var last time.Time
		check := func(rs []probeRead) {
			for _, r := range rs {
				if len(r.Bytes) == 0 {
					continue // the caller feeds the key reader nothing for it
				}
				if r.At.Before(last) {
					t.Fatalf("a read at %v after one at %v", r.At, last)
				}
				last = r.At
				out = append(out, r.Bytes...)
			}
		}
		for _, rd := range reads {
			check(p.feed(rd.b, rd.at))
			if len(p.held) > driveProbeAnswerBound {
				t.Fatalf("held %d bytes", len(p.held))
			}
		}
		check(p.expire(end))
		if len(p.held) != 0 {
			t.Fatal("bytes held after the last deadline")
		}
		if !subsequence(out, orig) {
			t.Fatalf("gave back %q, which is not %q with bytes taken out", out, orig)
		}

		got, took := throughProbe(newProbe(), reads, end)
		if took {
			return
		}
		direct := readKeys(reads, end)
		if !slices.Equal(got.names, direct.names) || !slices.Equal(got.actionable, direct.actionable) {
			t.Fatalf("keys %q (acting on %q) through the probe, %q (acting on %q) direct",
				got.names, got.actionable, direct.names, direct.actionable)
		}
	})
}

// subsequence reports whether a is b with some bytes taken out, in order.
func subsequence(a, b []byte) bool {
	for _, c := range a {
		i := bytes.IndexByte(b, c)
		if i < 0 {
			return false
		}
		b = b[i+1:]
	}
	return true
}
