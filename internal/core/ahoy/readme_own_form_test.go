package ahoy

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A hand-made badge, licence line, link list or table of contents keeps
// abcd's version of it away, new parts stay clear of the owner's HTML, and
// adding then removing parts leaves the page unchanged
// (iss-2612301119066587).

// ownForm is a front page that already carries a release badge, a build
// badge and a licence section in the project's own form.
const ownForm = `<div align="center">
  <h1>Title</h1>
  <p>One line about it.</p>
  <a href="https://github.com/owner/repo/releases"><img src="https://img.shields.io/badge/release-latest-blue" alt="release"></a>
  <a href="https://github.com/owner/repo/actions/workflows/ci.yml"><img src="https://github.com/owner/repo/actions/workflows/ci.yml/badge.svg" alt="ci"></a>
</div>

## Usage

Run it.

## License

MIT.
`

func TestOwnFormPartsAreNeitherWrittenNorSilent(t *testing.T) {
	setupHermetic(t)
	files := publicProject()
	files["README.md"] = ownForm
	repo := planRepo(t, files)
	plan, res := proceed(t, repo, planOpts())
	written := readmePartsIn(t, repo)
	if !slices.Equal(written, []string{"links"}) {
		t.Errorf("wrote %v, want the links alone", written)
	}
	wantPlanNamesWritten(t, plan, written)
	report, err := json.Marshal(res.Report)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(report, []byte("already has")) || !bytes.Contains(report, []byte("licence")) {
		t.Errorf("the report does not say which parts the front page already has: %s", report)
	}
}

// TestOwnFormPartsAreNotOffered: the question about the parts offers only the
// parts the page lacks.
func TestOwnFormPartsAreNotOffered(t *testing.T) {
	setupHermetic(t)
	files := publicProject()
	files["README.md"] = ownForm
	repo := planRepo(t, files)
	p := &helpedPrompter{confirm: approveCategories, answers: map[string]string{ReadmePromptKey: "yes"}}
	adopt := true
	if _, err := Install(repo, InstallOptions{Adopt: &adopt}, p); err != nil {
		t.Fatal(err)
	}
	asked := p.readmeKeys()
	for _, name := range []string{"release-badge", "build-badge", "licence"} {
		if slices.Contains(asked, readmePartKeyPrefix+name) {
			t.Errorf("%s is offered, and the page has its own; asked %q", name, asked)
		}
	}
	if !slices.Contains(asked, readmePartKeyPrefix+"links") {
		t.Fatalf("the links were not asked; asked %q", asked)
	}
}

// outsideBlocks fails when a part of content opens between an opening div or
// details tag and its closing tag.
func outsideBlocks(t *testing.T, content string) {
	t.Helper()
	depth := 0
	for i, line := range strings.Split(content, "\n") {
		depth += strings.Count(line, "<div") + strings.Count(line, "<details")
		depth -= strings.Count(line, "</div>") + strings.Count(line, "</details>")
		if depth > 0 && strings.Contains(line, "<!-- BEGIN ABCD:") {
			t.Errorf("line %d of the page opens a part inside an HTML block:\n%s", i+1, content)
			return
		}
	}
}

func TestNoReadmePartLandsInsideAnHTMLBlock(t *testing.T) {
	want := []readmePartWant{
		{Name: "licence", Body: licenceMIT},
		{Name: "links", Body: "- [Changelog](CHANGELOG.md)"},
	}
	for name, content := range map[string]string{
		"a centred header with blank lines": "<div align=\"center\">\n\n  <h1>Title</h1>\n\n  <p>x</p>\n\n</div>\n\nprose\n",
		"a centred header without":          "<div align=\"center\">\n<h1>Title</h1>\n<p>x</p>\n</div>\n\nprose\n",
		"a heading then tagline":            "<h1>Title</h1>\n<p>x</p>\n\nprose\n",
		"a folded section under the title":  "# Title\n<details>\n<summary>more</summary>\n\ntext\n\n</details>\n",
		"a block that is the whole page":    "<div>\n\n<h1>Title</h1>\n\n</div>\n",
	} {
		path := writeReadme(t, content)
		if _, err := syncReadmeParts(path, want); err != nil {
			t.Fatal(err)
		}
		got := readReadme(t, path)
		t.Log(name)
		outsideBlocks(t, got)
		if name == "a heading then tagline" && !strings.Contains(got, "<h1>Title</h1>\n<p>x</p>\n") {
			t.Errorf("%s: a part split the heading from its tagline:\n%s", name, got)
		}
	}
}

// TestReadmePartsTakenOutGiveTheFileBack: a write then a removal gives the
// original byte for byte, whatever blank lines it had or lacked.
func TestReadmePartsTakenOutGiveTheFileBack(t *testing.T) {
	want := []readmePartWant{
		{Name: "release-badge", Body: "[![Release](https://img.shields.io/github/v/release/o/r)](https://github.com/o/r/releases/latest)"},
		{Name: "licence", Body: licenceMIT},
		{Name: "links", Body: "- [Changelog](CHANGELOG.md)"},
	}
	for _, original := range []string{
		"",
		"# Project\n",
		"# Project",
		"# Project\n\n",
		"# Project\n\nprose\n",
		"# Project\nprose right under\n",
		"# Project\n\n\n\nprose\n",
		"# Project\n\nprose with no newline at the end",
		"prose only",
		"prose only\n",
		"\n\nprose after blank lines\n",
		"---\ntitle: x\n---\n# Project\nprose\n",
		"---\ntitle: x\n---\n",
		"# Project\r\nprose\r\n",
		"<div>\n<h1>T</h1>\n</div>\nprose\n",
	} {
		for _, parts := range [][]readmePartWant{want, want[1:2], want[:1]} {
			path := writeReadme(t, original)
			if _, err := syncReadmeParts(path, parts); err != nil {
				t.Fatal(err)
			}
			if _, err := removeReadmeParts(path); err != nil {
				t.Fatal(err)
			}
			if got := readReadme(t, path); got != original {
				t.Errorf("write then remove of %d parts in %q gave back %q", len(parts), original, got)
			}
		}
	}
}

// TestUninstallGivesTheFrontPageBack: the same through setup and uninstall.
func TestUninstallGivesTheFrontPageBack(t *testing.T) {
	setupHermetic(t)
	files := publicProject()
	const original = "# Project\nprose right under\n"
	files["README.md"] = original
	repo := planRepo(t, files)
	proceed(t, repo, planOpts())
	if len(readmePartsIn(t, repo)) == 0 {
		t.Fatal("no part was written")
	}
	if _, err := Uninstall(repo, ""); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(repo, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != original {
		t.Errorf("after uninstall the page is %q, want %q", got, original)
	}
}
