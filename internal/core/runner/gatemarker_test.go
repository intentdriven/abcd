package runner

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

var colourCode = regexp.MustCompile("\x1b\\[[0-9;]*m")

// markerLines counts the lines of text a person would read as SaidMarker: the
// text broken at every line break, with colour codes and the zero-width space
// gone and a space that does not break read as one.
func markerLines(text string) int {
	n := 0
	for _, line := range strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune("\n\r\v\f\u0085\u2028\u2029", r) }) {
		line = colourCode.ReplaceAllString(line, "")
		line = strings.NewReplacer("\u200b", "", "\u00a0", " ").Replace(line)
		if strings.TrimSpace(line) == SaidMarker {
			n++
		}
	}
	return n
}

// Nothing the harness writes reads as abcd's marker to a person, whatever hides
// in it or breaks it, so the one such line of a transcript is abcd's.
func TestNoTextOfTheHarnessReadsAsAbcdsMarker(t *testing.T) {
	half := len(SaidMarker) / 2
	for name, text := range map[string]string{
		"a colour code around it":       "\x1b[31m" + SaidMarker + "\x1b[0m",
		"a colour code inside it":       SaidMarker[:half] + "\x1b[1m" + SaidMarker[half:],
		"a zero-width character":        SaidMarker[:half] + "\u200b" + SaidMarker[half:],
		"text before a carriage return": "all done\r" + SaidMarker,
		"a line separator":              "all done\u2028" + SaidMarker,
		"a space that does not break":   strings.Replace(SaidMarker, " ", "\u00a0", 1),
	} {
		t.Run(name, func(t *testing.T) {
			res := procResult{stdout: []byte(text + "\n"), stderr: []byte(text + "\n"), said: []string{"abcd: one line"}}
			got := string(res.transcript())
			if n := markerLines(got); n != 1 {
				t.Errorf("%d lines read as the marker in %q", n, got)
			}
		})
	}
}

// An event of the harness's stream that only quotes the marker is kept as it
// was, so the readers of the stream still take it.
func TestAnEventThatQuotesTheMarkerStaysAnEvent(t *testing.T) {
	event, err := json.Marshal(map[string]string{"type": "user", "text": "const SaidMarker = \"" + SaidMarker + "\""})
	if err != nil {
		t.Fatal(err)
	}
	res := procResult{stdout: append(event, '\n')}
	if got := string(res.transcript()); got != string(event)+"\n" {
		t.Errorf("transcript = %q", got)
	}
}

// An event that holds a character an editor breaks a line at stays one event,
// so what the launch took and cost is still read from it, and nothing in it
// reads as the marker.
func TestAnEventThatHoldsALineBreakingCharacterStaysOneEvent(t *testing.T) {
	var held [][2]string
	for _, brk := range []string{"\u007f", "\u0085", "\u009b", "\u2028", "\u2029", "\u200b", "\u202e", "\U000e0041"} {
		held = append(held, [2]string{brk, "done" + brk + SaidMarker + brk}, [2]string{brk, "done " + SaidMarker + brk})
	}
	for _, h := range held {
		brk := h[0]
		event := `{"type":"result","subtype":"success","duration_api_ms":1200,"total_cost_usd":0.5,` +
			`"result":"` + h[1] + `"}`
		res := procResult{stdout: []byte(event + "\n"), said: []string{"abcd: one line"}}
		got := res.transcript()
		if n := markerLines(string(got)); n != 1 {
			t.Errorf("%U: %d lines read as the marker in %q", []rune(brk)[0], n, got)
		}
		if f := claudeLaunchFacts(got); f.apiMillis == nil || *f.apiMillis != 1200 {
			t.Errorf("%U: the launch's time is not read from %q", []rune(brk)[0], got)
		}
		if a := claudeSpent(got); a.Cost == nil || a.Cost.Amount != 0.5 {
			t.Errorf("%U: the launch's cost is not read from %q", []rune(brk)[0], got)
		}
		kept, _, _ := strings.Cut(string(got), "\n")
		if strings.Contains(kept, brk) {
			t.Errorf("%U: the kept line holds the character itself: %q", []rune(brk)[0], kept)
		}
		var wrote, means map[string]any
		if err := json.Unmarshal([]byte(event), &wrote); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(kept), &means); err != nil || !reflect.DeepEqual(wrote, means) {
			t.Errorf("%U: the kept line does not mean what was written: %q %v", []rune(brk)[0], kept, err)
		}
	}
}

// A line that is no whole event, an event cut short or a line of the harness's
// errors, holds no character a terminal acts on, a line's end and a tab aside,
// so nothing in it starts a line that reads as the marker. A whole event holds
// no carriage return either.
func TestALineThatIsNoWholeEventHoldsNoControlCharacter(t *testing.T) {
	for name, brk := range map[string]string{
		"U+0084": "\u0084", "U+008D": "\u008d", "ESC E": "\x1bE", "CSI E": "\u009bE", "a carriage return": "\r",
	} {
		t.Run(name, func(t *testing.T) {
			res := procResult{
				stdout: []byte("{\"type\":\"user\",\r\"n\":1}\n" + `{"type":"user","text":"done` + brk + SaidMarker + brk),
				stderr: []byte("failed\tat" + brk + SaidMarker + "\r\nmore\n"),
				said:   []string{"abcd: one line"},
			}
			got := string(res.transcript())
			plain := strings.ReplaceAll(got, "\r\n", "\n")
			if i := strings.IndexFunc(plain, func(r rune) bool { return r != '\n' && r != '\t' && unicode.IsControl(r) }); i >= 0 {
				t.Errorf("a control character stands in %q", got)
			}
			if n := markerLines(got); n != 1 {
				t.Errorf("%d lines read as the marker in %q", n, got)
			}
			first, _, _ := strings.Cut(got, "\n")
			var event map[string]any
			if err := json.Unmarshal([]byte(first), &event); err != nil || event["n"] != 1.0 {
				t.Errorf("the whole event is kept as %q: %v", first, err)
			}
		})
	}
}
