package modelapi

import (
	"fmt"
	"strings"
	"testing"
)

// awkwardKey carries every character an encoder in a provider's stack
// rewrites: '/', '+', '<', '>', '&', both quotes, a backslash, a space and a
// non-ASCII rune.
const awkwardKey = `sk-aw/k+w<a>r&d'k"e\y é`

// keyEncodings are representations of awkwardKey a provider may echo, each
// hand-written rather than derived from the code under test. Every backslash
// below is written \x5c, so the escapes are the text a provider sends rather
// than a Go escape.
var keyEncodings = map[string]string{
	"literal":                    awkwardKey,
	"PHP json_encode, unicode":   "sk-aw\x5c/k+w<a>r&d'k\x5c\x22e\x5c\x5cy é",
	"PHP json_encode default":    "sk-aw\x5c/k+w<a>r&d'k\x5c\x22e\x5c\x5cy \x5cu00e9",
	"Go encoding/json":           "sk-aw/k+w\x5cu003ca\x5cu003er\x5cu0026d'k\x5c\x22e\x5c\x5cy é",
	"Go QuoteToASCII":            "sk-aw/k+w<a>r&d'k\x5c\x22e\x5c\x5cy \x5cu00e9",
	"html.EscapeString":          "sk-aw/k+w&lt;a&gt;r&amp;d&#39;k&#34;e\x5cy é",
	"url.QueryEscape":            "sk-aw%2Fk%2Bw%3Ca%3Er%26d%27k%22e%5Cy+%C3%A9",
	"url.PathEscape":             "sk-aw%2Fk+w%3Ca%3Er&d%27k%22e%5Cy%20%C3%A9",
	"Go encoding/json, / quoted": "sk-aw\x5c/k+w\x5cu003ca\x5cu003er\x5cu0026d'k\x5c\x22e\x5c\x5cy é",
}

// TestScrubRemovesTheKeyInEachEncoding: the scrub replaces the key in each
// encoding a provider's stack may give it, and nothing around it.
func TestScrubRemovesTheKeyInEachEncoding(t *testing.T) {
	s := NewScrubber(awkwardKey)
	for name, f := range keyEncodings {
		if got := Scrub("x "+f+" y", awkwardKey); got != "x [credential] y" {
			t.Errorf("%s: Scrub(%q) = %q", name, f, got)
		}
		if got := s.Scrub("x " + f + " y"); got != "x [credential] y" {
			t.Errorf("%s: Scrubber.Scrub(%q) = %q", name, f, got)
		}
	}
	// A rune above the Basic Multilingual Plane, escaped as a surrogate pair
	// by an encoder that emits ASCII only.
	astral := "sk-astral-\U0001F600"
	if got := Scrub("x sk-astral-\x5cud83d\x5cude00 y", astral); got != "x [credential] y" {
		t.Errorf("the key's surrogate-pair form survived: %q", got)
	}
}

// TestScrubKeepsTextWithoutTheKey: text without the key is kept byte for
// byte, and an empty key, or the zero Scrubber, scrubs nothing.
func TestScrubKeepsTextWithoutTheKey(t *testing.T) {
	if got := Scrub("rate limited: slow down", awkwardKey); got != "rate limited: slow down" {
		t.Errorf("Scrub changed text without the key: %q", got)
	}
	if got := Scrub("anything", ""); got != "anything" {
		t.Errorf("Scrub with no key = %q", got)
	}
	var zero Scrubber
	if zero.Keyed() || NewScrubber("").Keyed() {
		t.Error("a scrubber with no key reports a key")
	}
	if got := zero.Scrub(awkwardKey); got != awkwardKey {
		t.Errorf("the zero Scrubber changed text: %q", got)
	}
	if !NewScrubber(awkwardKey).Keyed() {
		t.Error("a scrubber with a key reports none")
	}
}

func escapeEveryRune(s string) string {
	var b strings.Builder
	for _, r := range s {
		fmt.Fprintf(&b, `\u%04x`, r)
	}
	return b.String()
}

func entityEveryRune(s string) string {
	var b strings.Builder
	for _, r := range s {
		fmt.Fprintf(&b, "&#%d;", r)
	}
	return b.String()
}

// TestProviderSaidLeavesNoFormOfTheKey: a provider's error, in Google's
// shape and the chat-completions protocol's alike (error.message), in plain
// text and in JSON cut short, has the key removed however it was escaped:
// rune by rune as JSON escapes or as HTML character references.
func TestProviderSaidLeavesNoFormOfTheKey(t *testing.T) {
	s := NewScrubber(awkwardKey)
	every := escapeEveryRune(awkwardKey)
	bodies := map[string]string{
		"Google error.message": `{"error":{"code":403,"message":"API key ` + every + ` not valid","status":"PERMISSION_DENIED"}}`,
		"error as a string":    `{"error":"bad key ` + every + `"}`,
		"plain text":           "bad key " + every + " was refused",
		"JSON cut short":       `{"detail":"bad key ` + every,
		"HTML entities":        "bad key " + entityEveryRune(awkwardKey),
		"literal in JSON":      `{"error":{"message":"bad key ` + strings.ReplaceAll(strings.ReplaceAll(awkwardKey, `\`, `\\`), `"`, `\"`) + `"}}`,
	}
	for name, body := range bodies {
		got := s.ProviderSaid([]byte(body))
		if strings.Contains(got, "sk-aw") || strings.Contains(got, `sk-aw`) || strings.Contains(got, "&#115;&#107;") {
			t.Errorf("%s: the key survived: %q", name, got)
		}
		if !strings.Contains(got, Redacted) {
			t.Errorf("%s: no redaction in %q", name, got)
		}
	}
	if got := s.ProviderSaid([]byte(`{"error":{"message":"quota exceeded"}}`)); got != "quota exceeded" {
		t.Errorf("a message without the key = %q, want it quoted as it is", got)
	}
	if got := s.ProviderSaid([]byte(strings.Repeat("x", 3*MaxEcho))); len(got) > MaxEcho+3 {
		t.Errorf("a long message is %d bytes, want it bounded to %d", len(got), MaxEcho)
	}
}

// TestAnswerLeavesNoFormOfTheKeyAReaderWouldDecode: an answer that carries
// the key escaped, which a reader of the payload would decode, comes back
// with the key removed; one that carries none keeps the provider's bytes.
func TestAnswerLeavesNoFormOfTheKeyAReaderWouldDecode(t *testing.T) {
	s := NewScrubber(awkwardKey)
	for name, answer := range map[string]string{
		"JSON value":     `{"verdict":"` + escapeEveryRune(awkwardKey) + `"}`,
		"JSON key":       `{"` + escapeEveryRune(awkwardKey) + `":1}`,
		"plain text":     "the key is " + escapeEveryRune(awkwardKey),
		"HTML in a JSON": `{"v":"` + entityEveryRune(awkwardKey) + `"}`,
	} {
		got := s.Answer(answer)
		if strings.Contains(UnescapeJSONText(got), "sk-aw") || strings.Contains(got, "&#115;&#107;") {
			t.Errorf("%s: a reader would find the key in %q", name, got)
		}
	}
	const clean = `{"verdict":"ok","n":1.50}`
	if got := s.Answer(clean); got != clean {
		t.Errorf("an answer without the key = %q, want its bytes kept", got)
	}
}

// TestCleanModelAndBoundCutOnARuneBoundary: what a provider names is bounded
// without splitting a rune, and a hidden rune is encoded.
func TestCleanModelAndBoundCutOnARuneBoundary(t *testing.T) {
	// One ASCII byte ahead of the two-byte runes puts every even offset, the
	// cut included, inside a rune, so the back-off is what keeps it whole.
	long := "x" + strings.Repeat("é", MaxModelBytes)
	if got := CleanModel(long); len(got) > MaxModelBytes+3 || !strings.HasSuffix(got, "...") || strings.ContainsRune(got, '�') {
		t.Errorf("CleanModel(long) = %q", got)
	}
	if got := CleanModel("gemini‮\x1b"); strings.ContainsAny(got, "‮\x1b") {
		t.Errorf("CleanModel kept a hidden or control rune: %q", got)
	}
	if got := Bound("x" + strings.Repeat("é", MaxEcho)); len(got) > MaxEcho+3 || strings.ContainsRune(got, '�') {
		t.Errorf("Bound(long) = %q", got)
	}
}
