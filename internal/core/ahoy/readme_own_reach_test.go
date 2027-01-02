package ahoy

import (
	"strings"
	"testing"
)

// TestRemovingAPartKeepsApartWhatStoodApart: the owner's text above and below a
// part, set apart by the part and the blank line above it, stays two
// paragraphs once the part goes; a page nobody edited comes back byte for byte.
func TestRemovingAPartKeepsApartWhatStoodApart(t *testing.T) {
	want := []readmePartWant{{Name: "links", Body: "[Changelog](CHANGELOG.md)"}}
	for name, page := range map[string]string{
		"text right below the title": "# P\nprose\n",
		"crlf":                       "# P\r\nprose\r\n",
		"frontmatter":                "---\na: 1\n---\nprose\n",
		"html title":                 "<h1>P</h1>\n\nprose\n",
		"at the top":                 "prose\n",
		"title alone":                "# P\n",
		"no final newline":           "# P\nprose",
	} {
		wrote, _, err := planReadmeParts([]byte(page), want)
		if err != nil {
			t.Fatal(err)
		}
		back, _, err := planReadmeParts(wrote, nil)
		if err != nil || string(back) != page {
			t.Errorf("%s: %q came back %q (%v)", name, page, back, err)
		}
	}
	for _, page := range []string{"# P\nprose\n", "# P\r\nprose\r\n"} {
		eol := string(detectEOL([]byte(page)))
		wrote, _, err := planReadmeParts([]byte(page), want)
		if err != nil {
			t.Fatal(err)
		}
		title := "# P" + eol + eol
		edited := strings.Replace(string(wrote), title, title+"Intro."+eol+eol, 1)
		back, _, err := planReadmeParts([]byte(edited), nil)
		if err != nil {
			t.Fatal(err)
		}
		if w := title + "Intro." + eol + eol + "prose" + eol; string(back) != w {
			t.Errorf("edited page came back %q, want %q", back, w)
		}
	}
}

// TestRemovingAPartNeverPutsTextInsideAnHTMLBlock: the owner added HTML above
// a part, apart from it by a blank line. Taking the part out keeps a blank line
// below that HTML, which the forge would otherwise read the text below as part
// of, showing its Markdown as typed.
func TestRemovingAPartNeverPutsTextInsideAnHTMLBlock(t *testing.T) {
	want := []readmePartWant{{Name: "links", Body: "[Changelog](CHANGELOG.md)"}}
	for name, html := range map[string]string{
		"a closed paragraph": `<p align="center"><img src="logo.png"></p>`,
		"an opening tag":     `<div align="center">`,
		"a lone image":       `<img src="logo.png">`,
		"a lone closing tag": `</details>`,
		"a tag of its own":   `<video src="tour.mp4">`,
	} {
		for _, eol := range []string{"\n", "\r\n"} {
			page := "# P" + eol + "prose **bold**" + eol
			wrote, _, err := planReadmeParts([]byte(page), want)
			if err != nil {
				t.Fatal(err)
			}
			title := "# P" + eol + eol
			edited := strings.Replace(string(wrote), title, title+html+eol+eol, 1)
			back, _, err := planReadmeParts([]byte(edited), nil)
			if err != nil {
				t.Fatal(err)
			}
			if w := title + html + eol + eol + "prose **bold**" + eol; string(back) != w {
				t.Errorf("%s: the page came back %q, want %q", name, back, w)
			}
		}
	}
}

// TestOnlyTheOwnersOwnPartCounts: words that only resemble one of abcd's README
// parts do not keep it out of the page, and the real thing still does.
func TestOnlyTheOwnersOwnPartCounts(t *testing.T) {
	const repo = "acme/tool"
	for _, tc := range []struct {
		part, page string
		own        bool
	}{
		{"licence", "The bundled fonts are released under the OFL.\n", false},
		{"licence", "v2 was released under a new name.\n", false},
		{"licence", "The examples are licensed under CC0 by their authors.\n", false},
		{"licence", "## License keys\n", false},
		{"licence", "## Licensing server setup\n", false},
		{"licence", "<h2>License keys</h2>\n", false},
		{"licence", "## License\n", true},
		{"licence", "## Licence\r\n", true},
		{"licence", "## License and copyright\n", true},
		{"licence", "<h2>License</h2>\n", true},
		{"licence", "This project is released under the MIT License.\n", true},
		{"licence", "tool is licensed under Apache-2.0.\n", true},
		{"licence", "Released under the MIT license.\n", true},
		{"licence", "Licensed under the terms of the [MIT License](x).\n", true},
		{"licence", "Read [the terms](LICENSE).\n", true},
		{"licence", "![terms](https://img.shields.io/github/license/globex/parser)\n", false},
		{"licence", "![l](https://img.shields.io/github/license/acme/tool)\n", true},
		{"licence", "![l](https://img.shields.io/badge/license-MIT-blue)\n", true},
		{"licence", "See the [font licence](assets/fonts/LICENSE.txt).\n", false},
		{"licence", "Read [zlib's terms](third_party/zlib/LICENSE).\n", false},
		{"licence", "<a href=\"vendor/x/COPYING\">their terms</a>\n", false},
		{"licence", "[terms](https://github.com/acme/tool/blob/main/vendor/zlib/LICENSE)\n", false},
		{"licence", "[terms](https://github.com/madler/zlib/blob/master/LICENSE)\n", false},
		{"licence", "[terms](./LICENSE-MIT)\n", true},
		{"licence", "[terms](/LICENSE.md#top)\n", true},
		{"licence", "[terms](../../blob/main/LICENSE)\n", true},
		{"licence", "[terms](https://github.com/acme/tool/blob/main/LICENSE)\n", true},
		{"licence", "[terms](https://raw.githubusercontent.com/acme/tool/main/COPYING)\n", true},
		{"licence", "Our charts are drawn by Vega. It is released under the BSD 3-Clause License.\n", false},
		{"licence", "## License and activation\n", false},
		{"licence", "## License-key setup\n", false},
		{"licence", "## License - MIT\n", true},
		{"licence", "## License (MIT)\n", true},
		{"licence", "## License and acknowledgements\n", true},
		{"contents", "## Contents of the archive\n", false},
		{"contents", "See [setup](#setup) before [usage](#usage).\n\n## Setup\n\n## Usage\n", false},
		{"contents", "## Contents\n", true},
		{"contents", "## Table of contents\n", true},
		{"contents", "- [Setup](#setup)\n- [Usage](#usage)\n\n## Setup\n\n## Usage\n", true},
		{"contents", "[Setup](#setup) · [Usage](#usage)\n\n## Setup\n\n## Usage\n", true},
		{"contents", "<p><a href=\"#setup\">Setup</a> | <a href=\"#usage\">Usage</a></p>\n\n## Setup\n\n## Usage\n", true},
		{"release-badge", "[![latest](i.png)](https://github.com/acme/tool-docs/releases)\n", false},
		{"release-badge", "![v](https://img.shields.io/github/v/release/acme/tool-docs)\n", false},
		{"release-badge", "![v](https://img.shields.io/github/v/release/other-acme/tool)\n", false},
		{"release-badge", "[![latest](i.png)](https://github.com/acme/tool/releases)\n", true},
		{"release-badge", "![v](https://img.shields.io/github/v/release/acme/tool?label=v)\n", true},
		{"build-badge", "![ci](https://github.com/acme/tool-docs/workflows/ci/badge.svg)\n", false},
		{"build-badge", "![ci](https://github.com/acme/tool/workflows/ci/badge.svg)\n", true},
		{"build-badge", "![ci](https://circleci.com/gh/acme/tool.svg)\n", true},
	} {
		if got := readOwn([]byte(tc.page)).has(tc.part, repo, ""); got != tc.own {
			t.Errorf("%s: %q counted as the owner's own: %v, want %v", tc.part, tc.page, got, tc.own)
		}
	}
}
