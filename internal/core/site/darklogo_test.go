package site

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A repository that commits docs/assets/img/logo-dark.png beside logo.png gets
// the dark one in the header where the reader's system asks for a dark page,
// which is the signal the stylesheet's dark tokens follow.
func TestTheHeaderShowsTheDarkLogoWhereTheSystemAsksForDark(t *testing.T) {
	f := newFixture(t)
	dark := append(bytes.Clone(onePixelPNG), 0)
	f.writeBytes("docs/assets/img/logo-dark.png", dark)

	for _, base := range []string{"/", "/widgets/"} {
		out, files := buildFixtureAt(t, f, base)
		want := `<picture><source srcset="` + base + `assets/img/logo-dark.png" media="(prefers-color-scheme: dark)">` +
			`<img src="` + base + `assets/img/logo.png" alt="" width="1" height="1" loading="lazy"></picture>`
		if page := string(files["index.html"]); !strings.Contains(page, want) {
			t.Errorf("at %s the header does not offer the dark logo; want %s", base, want)
		}
		got, err := os.ReadFile(filepath.Join(out, "assets", "img", "logo-dark.png"))
		if err != nil {
			t.Fatalf("at %s the build did not copy the dark logo: %v", base, err)
		}
		if !bytes.Equal(got, dark) {
			t.Errorf("at %s the copied dark logo is not the committed file", base)
		}
	}
}

// A repository with no logo-dark.png keeps the header of one picture: the mark
// stands in the brand link unwrapped.
func TestAHeaderWithNoDarkLogoIsTheOnePicture(t *testing.T) {
	f := newFixture(t)

	_, files := buildFixtureAt(t, f, "/")
	want := `<a class="brand" href="/"><img src="/assets/img/logo.png" alt="" width="1" height="1" loading="lazy">fixture</a>`
	if page := string(files["index.html"]); !strings.Contains(page, want) {
		t.Errorf("a repository with no dark logo has another header; want %s", want)
	}
}

// A project site renders no picture, so it offers no dark logo and publishes
// none, even where the repository commits one.
func TestAProjectSitePublishesNoDarkLogo(t *testing.T) {
	f := newProjectFixture(t)
	f.writeBytes("docs/assets/img/logo-dark.png", onePixelPNG)

	_, files := buildProject(t, f)
	want := `<a class="brand" href="/">fixture</a>`
	if page := string(files["index.html"]); !strings.Contains(page, want) {
		t.Errorf("the project site's header is not the wordmark alone; want %s", want)
	}
	for rel, data := range files {
		if strings.HasPrefix(rel, "assets/img/logo") {
			t.Errorf("the project build published %s", rel)
		}
		if strings.HasSuffix(rel, ".html") && bytes.Contains(data, []byte("logo-dark")) {
			t.Errorf("%s names the dark logo", rel)
		}
	}
}

// The dark logo is a second rendering of the mark, never a mark of its own: a
// repository without logo.png keeps its wordmark and publishes neither file.
func TestADarkLogoAloneIsNotTheMark(t *testing.T) {
	f := newFixture(t)
	f.writeBytes("docs/assets/img/logo-dark.png", onePixelPNG)
	if err := os.Remove(filepath.Join(f.Root(), "docs", "assets", "img", "logo.png")); err != nil {
		t.Fatal(err)
	}

	_, files := buildFixtureAt(t, f, "/")
	if strings.Contains(string(files["index.html"]), "logo-dark") {
		t.Error("the page names the dark logo in a repository with no light one")
	}
	if _, ok := files["assets/img/logo-dark.png"]; ok {
		t.Error("the build published a dark logo nothing shows")
	}
}
