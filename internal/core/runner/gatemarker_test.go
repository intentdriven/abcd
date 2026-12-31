package runner

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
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
