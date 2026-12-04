package jsonstrict

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"unicode"
)

// TestNoDuplicateKeysRefusesEverySpellingEncodingJSONBindsAsOne pins the
// refusal against the way encoding/json matches a key to a struct field:
// case-insensitively, under Unicode simple folding, the last match winning. A
// key the decoder would bind to the same field as an earlier key is the same
// key, whatever its bytes (iss-2609252251311346).
func TestNoDuplicateKeysRefusesEverySpellingEncodingJSONBindsAsOne(t *testing.T) {
	cases := []struct{ name, doc string }{
		{"exact repeat", `{"a":1,"a":2}`},
		{"ASCII case twin", `{"verificationResult":"REJECT","VerificationResult":"PROMOTE"}`},
		{"kill-switch case twin", `{"disabled":false,"Disabled":true}`},
		{"all capitals", `{"disabled":false,"DISABLED":true}`},
		{"map keys differing in case", `{"domains":{"PII":{"rules":["a"]},"pii":{"rules":["b"]}}}`},
		{"unicode escape spelling the twin", `{"verificationResult":"REJECT","\u0056erificationResult":"PROMOTE"}`},
		{"unicode escape spelling the exact key", `{"state":"a","\u0073tate":"b"}`},
		{"escaped solidus spelling the same key", `{"a/b":1,"a\/b":2}`},
		{"long s folds to s", `{"disabled":false,"di\u017fabled":true}`},
		{"Kelvin sign folds to k", `{"kind":"a","\u212aind":"b"}`},
		{"non-ASCII case twin", `{"\u00e9t\u00e9":1,"\u00c9T\u00c9":2}`},
		{"nested object", `{"a":{"b":{"state":"active","State":"dormant"}}}`},
		{"object inside an array", `{"a":[1,{"k":1,"K":2}]}`},
		{"top-level array of objects", `[{"x":1},{"y":1,"Y":2}]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !json.Valid([]byte(tc.doc)) {
				t.Fatalf("fixture is not valid JSON: %s", tc.doc)
			}
			err := NoDuplicateKeys([]byte(tc.doc))
			if err == nil {
				t.Fatalf("%s was admitted; encoding/json would read one of its keys last-wins", tc.doc)
			}
			var dk *DuplicateKeyError
			if !errors.As(err, &dk) {
				t.Fatalf("the refusal is not a *DuplicateKeyError: %T %v", err, err)
			}
			if !strings.Contains(err.Error(), "duplicate key") {
				t.Fatalf("the refusal does not say what it refused: %v", err)
			}
		})
	}
}

// TestNoDuplicateKeysAdmitsDistinctKeys guards the other side: keys encoding/json
// keeps apart stay apart, the same key in sibling or nested objects is not a
// repeat, and a malformed document is left for the decoder to report.
func TestNoDuplicateKeysAdmitsDistinctKeys(t *testing.T) {
	for _, doc := range []string{
		`{}`,
		`[]`,
		`"scalar"`,
		`{"a":1,"b":2}`,
		`{"a":{"k":1},"b":{"k":1}}`,
		`{"k":{"k":{"k":1}}}`,
		`[{"k":1},{"k":2}]`,
		`{"work_minutes":1,"workminutes":2,"work-minutes":3}`,
		`{"s":1,"t":2}`,
		`{"a":1,"a":2`, // malformed: the unmarshal reports it
		``,
	} {
		if err := NoDuplicateKeys([]byte(doc)); err != nil {
			t.Errorf("%q was refused: %v", doc, err)
		}
	}
}

// TestNoDuplicateKeysNamesTheRepeatAndWhereItSits: the refusal names the later
// spelling, the earlier one it collides with, and the enclosing path, so a
// reader can find both.
func TestNoDuplicateKeysNamesTheRepeatAndWhereItSits(t *testing.T) {
	err := NoDuplicateKeys([]byte(`{"domains":{"PII":{"rules":["a"]},"pii":{"rules":["b"]}}}`))
	var dk *DuplicateKeyError
	if !errors.As(err, &dk) {
		t.Fatalf("want a *DuplicateKeyError, got %v", err)
	}
	if dk.Key != "pii" || dk.First != "PII" || strings.Join(dk.Path, ".") != "domains" {
		t.Fatalf("got key %q first %q path %q", dk.Key, dk.First, dk.Path)
	}
	for _, want := range []string{`"pii"`, `"PII"`, "domains"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal %q does not name %s", err, want)
		}
	}

	err = NoDuplicateKeys([]byte(`{"a":[{"k":1,"k":2}]}`))
	if !errors.As(err, &dk) || strings.Join(dk.Path, ".") != "a.[]" || dk.Key != "k" || dk.First != "k" {
		t.Fatalf("an array element's path is not named: %+v", dk)
	}
}

// TestNoDuplicateKeysJudgesEveryNumberAJSONNumberReads: every number json.Valid
// accepts is a token the walk reads, as a decoder with UseNumber reads it, a
// number beyond a float64's range among them, so a repeat anywhere in such a
// document is found, and the document with no repeat is admitted.
func TestNoDuplicateKeysJudgesEveryNumberAJSONNumberReads(t *testing.T) {
	for _, doc := range []string{
		`{"n":1e400,"k":1,"k":2}`,
		`{"o":{"n":-1e400},"k":1,"K":2}`,
		`[1e400,{"k":1,"k":2}]`,
	} {
		if !json.Valid([]byte(doc)) {
			t.Fatalf("precondition: %s is not valid JSON", doc)
		}
		var v any
		dec := json.NewDecoder(strings.NewReader(doc))
		dec.UseNumber()
		if err := dec.Decode(&v); err != nil {
			t.Fatalf("precondition: a decoder with UseNumber does not read %s: %v", doc, err)
		}
		var dk *DuplicateKeyError
		if err := NoDuplicateKeys([]byte(doc)); !errors.As(err, &dk) || fold(dk.Key) != fold("k") {
			t.Errorf("NoDuplicateKeys(%s) = %v, want the repeated k named", doc, err)
		}
	}
	if err := NoDuplicateKeys([]byte(`{"n":1e400,"k":1,"j":[2e400]}`)); err != nil {
		t.Errorf("a document with no repeat and numbers beyond a float64: %v, want it admitted", err)
	}
}

// TestTheKeyWalkAnswersAnErrorWhenItCannotReadOn: a walk whose decoder cannot
// read the next token answers an error, never nil, so a document it did not
// read through is never judged free of repeats.
func TestTheKeyWalkAnswersAnErrorWhenItCannotReadOn(t *testing.T) {
	for _, cut := range []string{`{"a":`, `{"a":1,`, `[1,`, `{"a":[1,2`, `{"a":{"b":1}`} {
		dec := json.NewDecoder(strings.NewReader(cut))
		tok, err := dec.Token()
		if err != nil {
			t.Fatalf("precondition: %s has no first token: %v", cut, err)
		}
		if err := checkValue(dec, tok, nil); err == nil {
			t.Errorf("the walk of %s, cut short, answered nil", cut)
		}
	}
}

// TestFoldingMatchesEncodingJSONAndEqualFold holds the fold to the decoder it
// guards: every case twin the refusal names is one encoding/json really binds to
// the same field, last-wins, and the fold agrees with strings.EqualFold, the
// Unicode simple folding the decoder's own foldName is documented against.
func TestFoldingMatchesEncodingJSONAndEqualFold(t *testing.T) {
	type target struct {
		Disabled bool   `json:"disabled"`
		Kind     string `json:"kind"`
	}
	for _, doc := range []string{
		`{"disabled":false,"Disabled":true}`,
		`{"disabled":false,"di\u017fabled":true}`,
	} {
		var got target
		if err := json.Unmarshal([]byte(doc), &got); err != nil {
			t.Fatal(err)
		}
		if !got.Disabled {
			t.Fatalf("premise: encoding/json no longer binds the twin in %s; revisit the fold", doc)
		}
	}
	var got target
	if err := json.Unmarshal([]byte(`{"kind":"a","\u212aind":"b"}`), &got); err != nil || got.Kind != "b" {
		t.Fatalf("premise: encoding/json no longer binds the Kelvin-sign twin (got %q, %v)", got.Kind, err)
	}

	runes := []rune{'a', 'A', 'k', 'K', '\u212a', 's', 'S', '\u017f', '\u00e9', '\u00c9',
		'\u03c3', '\u03a3', '\u03c2', '\u00df', '\u1e9e', 'i', 'I', '\u0130', '\u0131', '_', '-', '1'}
	for _, a := range runes {
		for _, b := range runes {
			x, y := string(a), string(b)
			if (fold(x) == fold(y)) != strings.EqualFold(x, y) {
				t.Errorf("fold(%q)==fold(%q) is %v, strings.EqualFold says %v",
					x, y, fold(x) == fold(y), strings.EqualFold(x, y))
			}
		}
	}
	// Every rune in a fold orbit shares one folded form.
	for r := rune(0); r <= unicode.MaxRune; r += 97 {
		for o := unicode.SimpleFold(r); o != r; o = unicode.SimpleFold(o) {
			if fold(string(o)) != fold(string(r)) {
				t.Fatalf("%U and %U share a fold orbit but fold apart", r, o)
			}
		}
	}
}

type decodeTarget struct {
	Name  string `json:"name"`
	Inner struct {
		Code *int `json:"code"`
	} `json:"inner"`
}

// TestDecodeRefusesWhatAStrictReaderMustNotRead pins the strict decode every
// trust-boundary reader shares: one document, no key repeated in any spelling
// encoding/json binds as one, no field the target does not name, and nothing
// after the document.
func TestDecodeRefusesWhatAStrictReaderMustNotRead(t *testing.T) {
	cases := []struct {
		name  string
		doc   string
		check func(error) bool
	}{
		{"a repeated key", `{"name":"a","inner":{"code":1,"code":0}}`, func(err error) bool {
			var d *DuplicateKeyError
			return errors.As(err, &d) && d.Key == "code"
		}},
		{"a repeated key spelt as a case twin", `{"name":"a","NAME":"b"}`, func(err error) bool {
			var d *DuplicateKeyError
			return errors.As(err, &d) && d.Key == "NAME" && d.First == "name"
		}},
		{"an unknown field", `{"name":"a","verdict":"SHIP"}`, func(err error) bool {
			var d *DuplicateKeyError
			return err != nil && !errors.As(err, &d) && !errors.Is(err, ErrTrailing) && strings.Contains(err.Error(), `"verdict"`)
		}},
		{"a second document", `{"name":"a"} {}`, func(err error) bool { return errors.Is(err, ErrTrailing) }},
		{"trailing bytes", `{"name":"a"} x`, func(err error) bool { return errors.Is(err, ErrTrailing) }},
		{"not JSON", `{"name":`, func(err error) bool {
			var d *DuplicateKeyError
			return err != nil && !errors.As(err, &d) && !errors.Is(err, ErrTrailing)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var v decodeTarget
			err := Decode([]byte(tc.doc), &v)
			if !tc.check(err) {
				t.Fatalf("Decode(%s) = %v; want the %s refused", tc.doc, err, tc.name)
			}
		})
	}
}

// TestNoTrailingRefusesAnythingAfterTheDocument: after a decoder's one Decode,
// NoTrailing admits whitespace and nothing else. A stray '}' or ']' is
// content, the case json.Decoder.More reads as the end.
func TestNoTrailingRefusesAnythingAfterTheDocument(t *testing.T) {
	cases := []struct {
		name, doc string
		want      error
	}{
		{"nothing", `{"name":"a"}`, nil},
		{"whitespace", "{\"name\":\"a\"}\n\t \r\n", nil},
		{"a stray closing brace", `{"name":"a"}}`, ErrTrailing},
		{"a stray closing brace and more", `{"name":"a"}} {"name":"b"}`, ErrTrailing},
		{"a stray closing bracket", `{"name":"a"}]`, ErrTrailing},
		{"a stray closing bracket after an array", `["a"]]`, ErrTrailing},
		{"a stray closing brace after an array", `["a"]}`, ErrTrailing},
		{"a second document", `{"name":"a"} {}`, ErrTrailing},
		{"bytes that are not JSON", `{"name":"a"} x`, ErrTrailing},
		{"a stray comma", `{"name":"a"},`, ErrTrailing},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dec := json.NewDecoder(strings.NewReader(tc.doc))
			var v any
			if err := dec.Decode(&v); err != nil {
				t.Fatalf("Decode(%s): %v", tc.doc, err)
			}
			if err := NoTrailing(dec); !errors.Is(err, tc.want) {
				t.Fatalf("NoTrailing after %q = %v, want %v", tc.doc, err, tc.want)
			}
		})
	}
}

// TestDecodeReadsOneStrictDocument: a document that names only known fields,
// once each, decodes, trailing whitespace included.
func TestDecodeReadsOneStrictDocument(t *testing.T) {
	var v decodeTarget
	if err := Decode([]byte("{\"name\":\"a\",\"inner\":{\"code\":0}}\n\t "), &v); err != nil {
		t.Fatal(err)
	}
	if v.Name != "a" || v.Inner.Code == nil || *v.Inner.Code != 0 {
		t.Fatalf("decoded %+v", v)
	}
}
