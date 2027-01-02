package ahoy

import (
	"strings"
	"testing"
)

// Taking out the parts at the very end of a page leaves a page shorter than the
// one their places were read from, by the line ending before the last part
// where the page had none of its own at the end. Every part before it is still
// found, and the page comes back byte for byte.

// TestRemovingTheLastPartsGivesThePageBack: two and three parts written at the
// end of a page, with and without a final line ending, then all of them taken
// out, and then only the last.
func TestRemovingTheLastPartsGivesThePageBack(t *testing.T) {
	three := []readmePartWant{
		{Name: "licence", Body: "Licensed under the MIT License; see [LICENSE](LICENSE)."},
		{Name: "links", Body: "- [Changelog](CHANGELOG.md)"},
		{Name: "contents", Body: "- [Use](#use)"},
	}
	for _, page := range []string{
		"<h1 align=\"center\">T</h1>",
		"<details open>\n<h1>Kite</h1>\nA small kite.\n</details>",
		"<details open>\n<h1>Kite</h1>\nA small kite.\n</details>\n",
		"<details open>\r\n<h1>Kite</h1>\r\nA small kite.\r\n</details>",
		"<details open>\r\n<h1>Kite</h1>\r\nA small kite.\r\n</details>\r\n",
		"# T",
		"# T\n",
		"# T\r\n",
	} {
		for _, parts := range [][]readmePartWant{three[:2], three} {
			wrote, _, err := planReadmeParts([]byte(page), parts)
			if err != nil {
				t.Fatal(err)
			}
			back, _, err := planReadmeParts(wrote, nil)
			if err != nil || string(back) != page {
				t.Errorf("%d parts: %q came back %q (%v)", len(parts), page, back, err)
			}
			kept := parts[:len(parts)-1]
			want, _, err := planReadmeParts([]byte(page), kept)
			if err != nil {
				t.Fatal(err)
			}
			got, _, err := planReadmeParts(wrote, kept)
			if err != nil || string(got) != string(want) {
				t.Errorf("%d parts, the last dropped: %q became %q, want %q (%v)", len(parts), page, got, want, err)
			}
		}
	}
}

// TestRemovingTheLastInlinePartsGivesThePageBack: the same for parts standing
// inside the owner's HTML block, whose lines go with no blank line.
func TestRemovingTheLastInlinePartsGivesThePageBack(t *testing.T) {
	for _, eol := range []string{"\n", "\r\n"} {
		for _, final := range []string{"", eol} {
			names := []string{"licence", "links", "contents"}
			for _, n := range []int{2, 3} {
				// page is the block with the first k parts in it.
				page := func(k int) string {
					lines := []string{"<div align=\"center\">"}
					for _, name := range names[:k] {
						part := string(renderReadmePart(name, "<i>"+name+"</i>", []byte(eol)))
						lines = append(lines, strings.TrimSuffix(part, eol))
					}
					return strings.Join(lines, eol) + final
				}
				back, _, err := planReadmeParts([]byte(page(n)), nil)
				if err != nil || string(back) != page(0) {
					t.Errorf("%d parts: %q came back %q, want %q (%v)", n, page(n), back, page(0), err)
				}
				var kept []readmePartWant
				for _, name := range names[:n-1] {
					kept = append(kept, readmePartWant{Name: name, Body: "BLOCK", Inline: "<i>" + name + "</i>"})
				}
				got, _, err := planReadmeParts([]byte(page(n)), kept)
				if err != nil || string(got) != page(n-1) {
					t.Errorf("%d parts, the last dropped: %q, want %q (%v)", n, got, page(n-1), err)
				}
			}
		}
	}
}
