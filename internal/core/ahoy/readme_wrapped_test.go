package ahoy

import (
	"strings"
	"testing"
)

// TestALineTypedAbovePartStaysApartAfterRemoval: the owner types a line right
// above a part's opening mark, where the mark keeps it apart from the text
// below. Taking the part out keeps the two apart.
func TestALineTypedAbovePartStaysApartAfterRemoval(t *testing.T) {
	want := []readmePartWant{{Name: "links", Body: "[Changelog](CHANGELOG.md)"}}
	for _, below := range []string{"A kite that flies.", "---"} {
		for _, eol := range []string{"\n", "\r\n"} {
			page := "# Kite" + eol + below + eol
			wrote, _, err := planReadmeParts([]byte(page), want)
			if err != nil {
				t.Fatal(err)
			}
			const mark = "<!-- BEGIN ABCD:links"
			edited := strings.Replace(string(wrote), mark, "Fold it first."+eol+mark, 1)
			if edited == string(wrote) {
				t.Fatalf("no opening mark in %q", wrote)
			}
			back, _, err := planReadmeParts([]byte(edited), nil)
			if err != nil {
				t.Fatal(err)
			}
			if w := "# Kite" + eol + eol + "Fold it first." + eol + eol + below + eol; string(back) != w {
				t.Errorf("%q below: the page came back %q, want %q", below, back, w)
			}
		}
	}
}

// TestWhereALicenceSentenceWrapsMakesNoDifference: a sentence is judged by how
// it opens and what it is about, not by which of its words starts a line.
func TestWhereALicenceSentenceWrapsMakesNoDifference(t *testing.T) {
	for _, tc := range []struct {
		page string
		own  bool
	}{
		{"The icon set is Lucide, which is\nlicensed under the ISC License.\n", false},
		{"The fonts, all\nlicensed under the OFL licence.\n", false},
		{"> Charts come from Vega, which is\n> released under the BSD License.\n", false},
		{"- a parser taken from elsewhere and\n  licensed under the MIT License\n", false},
		{"This project is\nlicensed under the MIT License.\n", true},
		{"Thanks for reading.\nLicensed under the Apache License 2.0.\n", true},
		{"![ci](ci.svg)\nReleased under the MIT license.\n", true},
		{"<p align=\"center\">\nReleased under the MIT License.\n</p>\n", true},
		{"## Terms\nLicensed under the MIT License.\n", true},
	} {
		if got := readOwn([]byte(tc.page)).has("licence", "acme/tool", ""); got != tc.own {
			t.Errorf("%q counted as the owner's own: %v, want %v", tc.page, got, tc.own)
		}
	}
}

// TestAWrappedLicenceSentenceStopsAtAFenceOnly: a line carries on the
// paragraph above unless mdrecord reads it as opening a fence, quoted or
// indented under a list item. Three backticks with another backtick behind
// them on the line open none.
func TestAWrappedLicenceSentenceStopsAtAFenceOnly(t *testing.T) {
	for _, tc := range []struct {
		page string
		own  bool
	}{
		{"Released under the\n``` ` MIT License.\n", true},
		{"> Released under the\n> ``` `` MIT License.\n", true},
		{"> Released under the\n> ``` MIT License\n", false},
		{"> Released under the\n> ~~~ ` MIT License\n", false},
		{"- Released under the\n      ``` MIT License\n", false},
	} {
		if got := readOwn([]byte(tc.page)).has("licence", "acme/tool", ""); got != tc.own {
			t.Errorf("%q counted as the owner's own: %v, want %v", tc.page, got, tc.own)
		}
	}
}
