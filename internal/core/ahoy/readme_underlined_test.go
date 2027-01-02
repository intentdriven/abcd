package ahoy

import (
	"slices"
	"testing"
)

// A heading underlined with = or - is a heading like one opened with #, so a
// section written that way is the owner's own part (iss-2612301119066587).

func TestAnUnderlinedHeadingCountsAsTheOwnersPart(t *testing.T) {
	for _, tc := range []struct {
		name, part, page string
		own              bool
	}{
		{"a licence heading with hyphens", "licence", "# Loom\n\nLicence\n-------\n\nSee the file.\n", true},
		{"a licence heading with equals signs", "licence", "License\n=======\n\nSee the file.\n", true},
		{"a licence heading and its companion, CRLF", "licence", "# Loom\r\n\r\nLicense and copyright\r\n---\r\n", true},
		{"a heading about something else", "licence", "License keys\n------------\n\nBuy one.\n", false},
		{"a two-line heading about something else", "licence", "Where to store your\nlicence\n---\n", false},
		{"a rule after a blank line", "licence", "The licence\n\n---\n", false},
		{"a list item above a rule", "licence", "- licence\n---\n", false},
		{"a contents heading", "contents", "# Loom\n\nContents\n--------\n\nLater.\n", true},
		{"a table of contents with equals signs", "contents", "Table of contents\n=================\n", true},
		{"a heading about the contents of a box", "contents", "Contents of the box\n-------------------\n", false},
		{"a list of underlined sections", "contents",
			"# Loom\n\n- [Warp](#warp)\n- [Weft](#weft)\n\nWarp\n----\n\nLong.\n\nWeft\n----\n\nAcross.\n", true},
		{"a list of one underlined section", "contents",
			"# Loom\n\n- [Warp](#warp)\n- [Weft](#weft)\n\nWarp\n----\n\nLong.\n", false},
	} {
		if got := readOwn([]byte(tc.page)).has(tc.part, "acme/loom", ""); got != tc.own {
			t.Errorf("%s: counted as the owner's own: %v, want %v\n%s", tc.name, got, tc.own, tc.page)
		}
	}
}

// A button that downloads a file of a release is not a release badge; a badge
// that leads to the releases page or to one release is.
func TestADownloadButtonIsNoReleaseBadge(t *testing.T) {
	button := func(to string) string {
		return "# Loom\n\n[![Get it](docs/get.png)](" + to + ")\n"
	}
	for to, own := range map[string]bool{
		"https://github.com/acme/loom/releases/latest/download/loom.zip": false,
		"https://github.com/acme/loom/releases/download/v2.0.0/loom.dmg": false,
		"../../releases/latest/download/loom.tar.gz":                     false,
		"https://github.com/acme/loom/Releases/Download/v2/loom.exe?x=1": false,
		"https://github.com/acme/loom/releases":                          true,
		"https://github.com/acme/loom/releases/":                         true,
		"https://github.com/acme/loom/releases?expanded=true":            true,
		"https://github.com/acme/loom/releases/latest":                   true,
		"https://github.com/acme/loom/releases/tag/v2.0.0":               true,
		"https://github.com/acme/loom/releases/tag/download":             true,
		"../../releases": true,
	} {
		if got := readOwn([]byte(button(to))).has("release-badge", "acme/loom", ""); got != own {
			t.Errorf("a linked image to %s counted as the release badge: %v, want %v", to, got, own)
		}
	}
}

// TestTheNamedReleaseBadgeIsWrittenBesideADownloadButton: the flag names the
// badge, and a download button on the page does not withhold it.
func TestTheNamedReleaseBadgeIsWrittenBesideADownloadButton(t *testing.T) {
	setupHermetic(t)
	files := publicProject()
	files["README.md"] = "# Loom\n\n<a href=\"https://github.com/owner/repo/releases/latest/download/loom.zip\">" +
		"<img src=\"get.png\" alt=\"Get it\"></a>\n"
	repo := planRepo(t, files)
	opts := planOpts()
	opts.ReadmeParts = "release-badge"
	proceed(t, repo, opts)
	if got := readmePartsIn(t, repo); !slices.Equal(got, []string{"release-badge"}) {
		t.Errorf("wrote %v, want the release badge", got)
	}
}
