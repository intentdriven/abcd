package modelapi

// scrub.go is the key scrub every adapter holds a provider's text to
// (spc-2612081304326083 step 3): a provider may echo the key it was sent in
// any field and in whatever encoding its stack applies, so its error, the
// model it reports and the answer itself are decoded and scrubbed of every
// representation of the key, and bounded and sanitised where they are
// quoted, before any of it reaches an error or a result. It is stated once
// here, so no protocol's adapter keeps a copy that can drift.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/termsafe"
)

const (
	// Redacted is what every representation of the key is replaced with.
	Redacted = "[credential]"
	// MaxEcho bounds how much of a provider's own text an error carries.
	MaxEcho = 200
	// MaxModelBytes bounds the model a provider reports, and any other short
	// string it names (CleanModel).
	MaxModelBytes = 200
)

// Scrubber removes every representation of one key from text. The zero
// Scrubber, and one made for an empty key, scrubs nothing.
type Scrubber struct {
	forms []string // every representation of the key, longest first
	also  func(string) string
}

// WithText is the scrubber that also runs f over every text it scrubs, after
// the key: for an adapter's error text, which names something besides the key
// (a project) that is not to reach a terminal. f runs wherever Scrub does,
// before any bound, so a cut cannot leave a fragment f would have caught.
func (s Scrubber) WithText(f func(string) string) Scrubber {
	s.also = f
	return s
}

// NewScrubber returns the scrubber for key.
func NewScrubber(key string) Scrubber { return Scrubber{forms: keyForms(key)} }

// Keyed reports whether the scrubber has a key to remove.
func (s Scrubber) Keyed() bool { return len(s.forms) > 0 }

// Scrub replaces every representation of the key wherever it appears.
func (s Scrubber) Scrub(text string) string {
	text = replaceForms(text, s.forms)
	if s.also != nil {
		text = s.also(text)
	}
	return text
}

// Scrub replaces every representation of key in s with "[credential]": the
// key itself and the forms an encoder in a provider's stack or in abcd's own
// error path may give it (JSON with and without HTML escaping, with '/'
// escaped and with non-ASCII escaped, Go's quoting, HTML escaping, URL query
// and path escaping, and the terminal-safe renderings). An empty key scrubs
// nothing. A front door that formats an error built from a provider's text
// scrubs it with this a last time.
func Scrub(s, key string) string { return replaceForms(s, keyForms(key)) }

func replaceForms(s string, forms []string) string {
	for _, f := range forms {
		s = strings.ReplaceAll(s, f, Redacted)
	}
	return s
}

// keyForms is key and each escaped form of it, distinct and longest first, so
// a longer form is replaced whole before a shorter one could cut into it.
func keyForms(key string) []string {
	if key == "" {
		return nil
	}
	unquote := func(q string) string { return q[1 : len(q)-1] }
	jsonForm := func(escapeHTML bool) string {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(escapeHTML)
		_ = enc.Encode(key)
		return unquote(strings.TrimSuffix(b.String(), "\n"))
	}
	var quoted []string
	for _, j := range []string{jsonForm(true), jsonForm(false)} {
		quoted = append(quoted, j, asciiEscape(j))
	}
	quoted = append(quoted, unquote(strconv.Quote(key)), unquote(strconv.QuoteToASCII(key)))
	forms := []string{key, html.EscapeString(key), url.QueryEscape(key), url.PathEscape(key),
		termsafe.Sanitize(key), termsafe.EncodeHiddenRunes(key)}
	for _, q := range quoted {
		forms = append(forms, q, strings.ReplaceAll(q, "/", `\/`))
	}
	seen := map[string]bool{}
	out := forms[:0]
	for _, f := range forms {
		if f != "" && !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}

// asciiEscape writes every non-ASCII rune of a JSON string body as a \u
// escape (a surrogate pair above the Basic Multilingual Plane), the form an
// encoder that emits ASCII only gives it.
func asciiEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r < utf8.RuneSelf:
			b.WriteRune(r)
		case r > 0xFFFF:
			r -= 0x10000
			fmt.Fprintf(&b, `\u%04x\u%04x`, 0xD800+(r>>10), 0xDC00+(r&0x3FF))
		default:
			fmt.Fprintf(&b, `\u%04x`, r)
		}
	}
	return b.String()
}

// Answer is an answer with every representation of the key removed,
// including the ones a reader of the payload would undo: a JSON answer, one
// document in which no object names a member twice, is decoded, and each
// string in it, field names included, is judged with its HTML character
// references resolved; any other answer is judged with its JSON escapes undone
// and its character references resolved. An answer that
// reveals no key that way keeps the provider's bytes, the literal forms
// scrubbed; one that does is replaced by its decoded text, scrubbed, a JSON
// answer rendered again from its decoded values. As in ProviderSaid, the scrub
// runs before each decoding step as well as after it.
func (s Scrubber) Answer(text string) string {
	text = s.Scrub(text)
	if !s.Keyed() {
		return text
	}
	// clean is v as a reader would take it, scrubbed, and whether that
	// differs from the unscrubbed reading, which is when v carries the key.
	clean := func(v string) (string, bool) {
		out := s.Scrub(html.UnescapeString(s.Scrub(v)))
		return out, out != html.UnescapeString(v)
	}
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil || jsonstrict.NoTrailing(dec) != nil || jsonstrict.NoDuplicateKeys([]byte(text)) != nil {
		out, revealed := clean(UnescapeJSONText(text))
		if !revealed {
			return text
		}
		return out
	}
	var walk func(any) (any, bool)
	walk = func(v any) (any, bool) {
		switch t := v.(type) {
		case string:
			if out, revealed := clean(t); revealed {
				return out, true
			}
			return t, false
		case []any:
			changed := false
			for i, e := range t {
				var ch bool
				t[i], ch = walk(e)
				changed = changed || ch
			}
			return t, changed
		case map[string]any:
			out, changed := make(map[string]any, len(t)), false
			for k, e := range t {
				nk, kc := clean(k)
				if !kc {
					nk = k
				}
				ne, ec := walk(e)
				out[nk] = ne
				changed = changed || kc || ec
			}
			return out, changed
		}
		return v, false
	}
	w, revealed := walk(v)
	if !revealed {
		return text
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if enc.Encode(w) != nil {
		out, _ := clean(UnescapeJSONText(text))
		return out
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// ProviderSaid is a provider's own error message, bounded, sanitised and
// scrubbed of the key: the error.message member when the body carries one
// (the chat-completions protocol and Google's APIs both write it there), else
// the body itself. A provider may echo the key in any field and in any
// encoding its stack applies, so the text is decoded before the scrub: a
// JSON body is re-rendered from its decoded values (every \u, \/ and other
// escape undone), a body that does not decode (plain text, or JSON the
// provider cut short) has its JSON escapes undone where they stand
// (UnescapeJSONText), and HTML character references are resolved, which
// leaves the key, wherever it was, in the one literal form the scrub
// matches. The scrub runs before each decoding step as well as after it, so
// a key written literally is removed before a step could rewrite it, and it
// removes the key's escaped forms besides.
func (s Scrubber) ProviderSaid(raw []byte) string {
	var env struct {
		Error json.RawMessage `json:"error"`
	}
	said := ""
	if json.Unmarshal(raw, &env) == nil && len(env.Error) > 0 {
		var obj struct {
			Message string `json:"message"`
		}
		var str string
		switch {
		case json.Unmarshal(env.Error, &obj) == nil && obj.Message != "":
			said = obj.Message
		case json.Unmarshal(env.Error, &str) == nil:
			said = str
		}
	}
	if said == "" {
		var decoded bool
		if said, decoded = DecodedBody(raw); !decoded {
			said = UnescapeJSONText(s.Scrub(said))
		}
	}
	said = s.Scrub(html.UnescapeString(s.Scrub(said)))
	return termsafe.Sanitize(Bound(strings.TrimSpace(said)))
}

// DecodedBody is a body as text with its JSON escapes undone: a JSON document
// is decoded and rendered again without escaping anything JSON does not
// require, and decoded is true; anything else is returned as it is, and
// decoded is false.
func DecodedBody(raw []byte) (text string, decoded bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil || jsonstrict.NoTrailing(dec) != nil {
		return string(raw), false
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if enc.Encode(v) != nil {
		return string(raw), false
	}
	return strings.TrimSuffix(b.String(), "\n"), true
}

// UnescapeJSONText undoes, once and wherever it stands, every well-formed
// JSON string escape in s: the short escapes (\" \\ \/ \b \f \n \r \t) and
// \uXXXX in either case of hex, a surrogate pair joined into its rune. It is
// lenient where a decoder is strict: anything that is not a well-formed
// escape (an unknown letter, short or non-hex digits, a trailing backslash,
// a surrogate without its partner) is kept exactly as it is, and so is every
// byte outside an escape, so it never fails and never drops text. That makes
// it total over a body a decoder refuses: a key escaped rune by rune in any
// mix of these forms comes out literal, which is the form the scrub matches.
func UnescapeJSONText(s string) string {
	if !strings.Contains(s, "\\") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] != '\\' || i+1 == len(s) {
			b.WriteByte(s[i])
			i++
			continue
		}
		if r, ok := shortEscape(s[i+1]); ok {
			b.WriteByte(r)
			i += 2
			continue
		}
		r, ok := hex4(s, i)
		if !ok {
			b.WriteByte(s[i])
			i++
			continue
		}
		switch {
		case utf16.IsSurrogate(r):
			// A surrogate is a rune only with its partner; alone it is kept
			// as written.
			if lo, ok := hex4(s, i+6); ok && r < 0xDC00 {
				if joined := utf16.DecodeRune(r, lo); joined != utf8.RuneError {
					b.WriteRune(joined)
					i += 12
					continue
				}
			}
			b.WriteString(s[i : i+6])
		default:
			b.WriteRune(r)
		}
		i += 6
	}
	return b.String()
}

// shortEscape is the byte a JSON short escape \c stands for.
func shortEscape(c byte) (byte, bool) {
	switch c {
	case '"', '\\', '/':
		return c, true
	case 'b':
		return '\b', true
	case 'f':
		return '\f', true
	case 'n':
		return '\n', true
	case 'r':
		return '\r', true
	case 't':
		return '\t', true
	}
	return 0, false
}

// hex4 reads a \uXXXX escape starting at s[i], and reports whether one
// stands there.
func hex4(s string, i int) (rune, bool) {
	if i+6 > len(s) || s[i] != '\\' || s[i+1] != 'u' {
		return 0, false
	}
	v, err := strconv.ParseUint(s[i+2:i+6], 16, 16)
	if err != nil {
		return 0, false
	}
	return rune(v), true
}

// CleanModel bounds a provider-reported model, or any other short string the
// provider names (a finish reason, a generation id, an upstream provider), and
// percent-encodes any hidden or control rune, so it is recorded but cannot
// reorder or escape the record. It does not scrub: a caller scrubs first.
func CleanModel(m string) string {
	m = termsafe.EncodeHiddenRunes(m)
	if len(m) > MaxModelBytes {
		cut := MaxModelBytes
		for cut > 0 && m[cut]&0xC0 == 0x80 {
			cut--
		}
		m = m[:cut] + "..."
	}
	return m
}

// Bound cuts s to MaxEcho bytes on a rune boundary.
func Bound(s string) string {
	if len(s) <= MaxEcho {
		return s
	}
	cut := MaxEcho
	for cut > 0 && s[cut]&0xC0 == 0x80 {
		cut--
	}
	return s[:cut] + "..."
}
