// Package jsonstrict holds the strict-JSON checks encoding/json does not make:
// the one place a repeated object key is refused rather than read last-wins,
// shared by every reader whose input is a trust boundary (the rules overlay,
// the release-gate receipts, the layered configuration files, the reading
// presets).
package jsonstrict

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
)

// DuplicateKeyError names one object key a document repeats. Key is the later
// spelling and First the earlier one it collides with: equal for an exact
// repeat, different for a case twin encoding/json binds to the same field. Path
// is the chain of enclosing object keys from the root, "[]" standing for an
// array element. Callers that phrase their own refusal read the fields; Error is
// the general form.
type DuplicateKeyError struct {
	Path  []string
	Key   string
	First string
}

func (e *DuplicateKeyError) Error() string {
	where := ""
	if len(e.Path) > 0 {
		where = fmt.Sprintf(" under %q", strings.Join(e.Path, "."))
	}
	if e.Key == e.First {
		return fmt.Sprintf("duplicate key %q%s (last-wins is silent — refusing)", e.Key, where)
	}
	return fmt.Sprintf("duplicate key %q%s: it is %q spelt another way, and encoding/json binds "+
		"the two to one field case-insensitively (last-wins is silent — refusing)", e.Key, where, e.First)
}

// ErrTrailing is Decode's and NoTrailing's answer for data that carries
// anything after its one JSON document: a second document, or bytes that are
// not JSON at all.
var ErrTrailing = errors.New("content after the one JSON document")

// ErrUnwalked is NoDuplicateKeys' answer for a document json.Valid accepts but
// its walk cannot read through to the end: such a document is not judged free
// of repeated keys.
var ErrUnwalked = errors.New("the JSON document could not be read through to judge its keys")

// NoTrailing judges a decoder that has just decoded its one document: it
// answers ErrTrailing unless the next token is io.EOF, the check Decode makes,
// for a reader that decodes with options of its own. Whitespace after the
// document is not content. json.Decoder.More cannot make this judgement: it
// answers false when the next byte is a '}' or ']', so a document followed by
// a stray closer, and anything after that, reads as a document followed by
// nothing.
func NoTrailing(dec *json.Decoder) error {
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return ErrTrailing
	}
	return nil
}

// Decode is the strict decode a trust-boundary reader makes: data is exactly
// one JSON document, no object in it repeats a key (a *DuplicateKeyError, judged
// as NoDuplicateKeys judges it), no field is one v's type does not name
// (encoding/json's unknown-field error), and nothing follows the document
// (ErrTrailing). Whitespace after the document is not content.
func Decode(data []byte, v any) error {
	if err := NoDuplicateKeys(data); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return ErrTrailing
	}
	return nil
}

// NoDuplicateKeys walks the JSON token stream and refuses any object that
// carries a repeated key at any nesting level, answering a *DuplicateKeyError.
// It runs before the unmarshal precisely because encoding/json would otherwise
// collapse the duplicate silently.
//
// "Repeated" is judged the way encoding/json matches a key to a struct field:
// after unescaping, and case-insensitively under Unicode simple folding (its
// foldName, which agrees with strings.EqualFold), so "VerificationResult",
// "VERIFICATIONRESULT" and "\u0056erificationResult" all repeat
// "verificationResult". The checker does not know the target type, so it folds
// in every object, map-shaped ones included: a map encoding/json would keep two
// entries in ("PII" and "pii") is refused too, because one name in two spellings
// is illegible to the reader the refusal protects.
//
// A malformed document answers nil and is left for the unmarshal to report with
// its position. A document json.Valid accepts is walked to its end, its numbers
// read as json.Number, a token that cannot fail to convert however large the
// number, so the walk reads every token; a walk that cannot read on answers ErrUnwalked,
// never nil, so no valid document is left part-judged. The stdlib decoder enforces a max
// nesting depth, so no separate depth guard is needed.
func NoDuplicateKeys(data []byte) error {
	if !json.Valid(data) {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return ErrUnwalked
	}
	return checkValue(dec, tok, nil)
}

// checkValue recursively verifies the value whose opening token is tok, at path.
// For an object it tracks the folded keys seen at that level; for an array it
// descends into each element. Scalars terminate. It is called only on a document
// json.Valid accepted, so a read error, or a key that is not a string, is a
// walk that cannot read on, and answers ErrUnwalked.
func checkValue(dec *json.Decoder, tok json.Token, path []string) error {
	delim, ok := tok.(json.Delim)
	if !ok {
		return nil // scalar
	}
	switch delim {
	case '{':
		seen := map[string]string{} // folded key -> the spelling seen first
		for dec.More() {
			kt, err := dec.Token()
			if err != nil {
				return ErrUnwalked
			}
			key, ok := kt.(string)
			if !ok {
				return ErrUnwalked
			}
			folded := fold(key)
			if first, dup := seen[folded]; dup {
				return &DuplicateKeyError{Path: append([]string(nil), path...), Key: key, First: first}
			}
			seen[folded] = key
			vt, err := dec.Token()
			if err != nil {
				return ErrUnwalked
			}
			if err := checkValue(dec, vt, append(path, key)); err != nil {
				return err
			}
		}
		if _, err := dec.Token(); err != nil { // closing '}'
			return ErrUnwalked
		}
	case '[':
		for dec.More() {
			vt, err := dec.Token()
			if err != nil {
				return ErrUnwalked
			}
			if err := checkValue(dec, vt, append(path, "[]")); err != nil {
				return err
			}
		}
		if _, err := dec.Token(); err != nil { // closing ']'
			return ErrUnwalked
		}
	}
	return nil
}

// fold maps a key to the form encoding/json compares field names in: each rune
// replaced by the smallest rune of its Unicode simple-fold orbit, which is the
// decoder's own foldRune. Two keys fold equal exactly when strings.EqualFold
// holds between them.
func fold(s string) string {
	return strings.Map(foldRune, s)
}

// foldRune returns the smallest rune in r's simple-fold orbit.
func foldRune(r rune) rune {
	for {
		r2 := unicode.SimpleFold(r)
		if r2 <= r {
			return r2
		}
		r = r2
	}
}
