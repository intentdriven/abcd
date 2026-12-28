package oracle

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// The list of parts and the size cap the person's own file holds for a project
// (spc-2612281014127771 step 6).

var bundleProjectID = strings.Repeat("0a", 20)

func thisProject() (string, error) { return bundleProjectID, nil }

func (f *fx) bundle(kind string) Bundle {
	f.t.Helper()
	b, err := LoadBundle(f.roots, kind, thisProject)
	if err != nil {
		f.t.Fatal(err)
	}
	return b
}

func TestLoadBundleReadsTheProjectsListAndCap(t *testing.T) {
	f := newFx(t)
	f.machineConfig(`{"oracle":{"bundles":{"cap_bytes":400000,"projects":{"` + bundleProjectID + `":{"cap_bytes":100000,` +
		`"kinds":{"code_review":["brief","diff","changed_files","path:docs/**"],"intent_audit":["anything"]}}}}}}`)
	b := f.bundle(BundleCodeReview)
	key := BundlesKey + ".projects." + bundleProjectID
	if b.Cap != 100000 || b.CapKey != key+".cap_bytes" || b.ListKey != key+".kinds.code_review" ||
		!b.Has(PartBrief) || b.Has(PartReport) || !b.NamesPaths() || !b.Named("docs/a/b.md") || b.Named("src/a.go") {
		t.Fatalf("bundle = %+v", b)
	}
	// The other role has no list of its own here: abcd's own, under the cap.
	s := f.bundle(BundleSecurityReview)
	if s.ListKey != "" || !s.Has(PartReport) || !s.Has(PartChangedFiles) || s.NamesPaths() || s.Cap != 100000 {
		t.Fatalf("bundle = %+v", s)
	}
}

func TestLoadBundleTakesThePersonsDefaultCapForAnotherProject(t *testing.T) {
	f := newFx(t)
	if b := f.bundle(BundleCodeReview); b.Cap != 0 || b.CapKey != "" || b.ListKey != "" || !b.Has(PartDiff) {
		t.Fatalf("with nothing set: %+v", b)
	}
	f.machineConfig(`{"oracle":{"bundles":{"cap_bytes":400000,"projects":{"` + strings.Repeat("b", 40) +
		`":{"cap_bytes":1,"kinds":{"code_review":[]}}}}}}`)
	if b := f.bundle(BundleCodeReview); b.Cap != 400000 || b.CapKey != BundlesKey+".cap_bytes" || b.ListKey != "" {
		t.Fatalf("bundle = %+v", b)
	}
	f.machineConfig(`{"oracle":{"bundles":{"cap_bytes":0}}}`)
	if b := f.bundle(BundleCodeReview); b.Cap != 0 {
		t.Fatalf("a cap of zero is no cap: %+v", b)
	}
}

// A repository's list or cap is never read, and LoadConnected says so.
func TestARepositorysBundlesAreSkippedWithANotice(t *testing.T) {
	f := newFx(t)
	t.Cleanup(AdmitConnectedForTest(KindVertex))
	f.repoConfig(`{"oracle":{"bundles":{"cap_bytes":1,"anything":true}}}`)
	if b := f.bundle(BundleCodeReview); b.Cap != 0 || b.CapKey != "" {
		t.Fatalf("a repository's cap was read: %+v", b)
	}
	f.machineConfig(connectedFile(`{"role":"code","provider":"work-gemini","model":"gemini-2.5-flash"}`))
	_, notes := f.loadConnected()
	if len(notes) != 1 || !strings.Contains(notes[0], BundlesKey) || !strings.Contains(notes[0], "skipped") ||
		!strings.Contains(notes[0], abcdhome.Display("config.json")) {
		t.Fatalf("notes = %q", notes)
	}
}

func TestLoadBundleRefusesWhatItCannotRead(t *testing.T) {
	project := func(body string) string {
		return `{"oracle":{"bundles":{"projects":{"` + bundleProjectID + `":` + body + `}}}}`
	}
	for name, tc := range map[string]struct{ file, want string }{
		"a misspelt part":     {project(`{"kinds":{"code_review":["brief","chnaged_files"]}}`), "chnaged_files"},
		"a misspelt kind":     {project(`{"kinds":{"code_reveiw":[]}}`), "code_reveiw"},
		"a null list":         {project(`{"kinds":{"code_review":null}}`), "null"},
		"no pattern":          {project(`{"kinds":{"code_review":["path:"]}}`), "path:"},
		"a pattern above":     {project(`{"kinds":{"code_review":["path:../x"]}}`), "../x"},
		"a broken pattern":    {project(`{"kinds":{"code_review":["path:a/[b"]}}`), "a/[b"},
		"an unknown member":   {project(`{"cap":1}`), "cap"},
		"a short project key": {`{"oracle":{"bundles":{"projects":{"0a0a":{}}}}}`, "0a0a"},
		"a cap in words":      {`{"oracle":{"bundles":{"cap_bytes":"1MB"}}}`, "oracle.bundles"},
		"another case":        {`{"oracle":{"Bundles":{}}}`, "Bundles"},
		"one dotted key":      {`{"oracle.bundles":{}}`, "oracle.bundles"},
		"not an object":       {`{"oracle":{"bundles":[]}}`, "oracle.bundles"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFx(t)
			f.machineConfig(tc.file)
			_, err := LoadBundle(f.roots, BundleCodeReview, thisProject)
			if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "config.json") {
				t.Fatalf("err = %v, want it to name the file and %q", err, tc.want)
			}
		})
	}
}

func TestABundlePathPatternNamesFilesAndFolders(t *testing.T) {
	for _, tc := range []struct {
		pattern, name string
		want          bool
	}{
		{"docs", "docs/a.md", true},
		{"docs/", "docs/a/b.md", true},
		{"docs", "docsx/a.md", false},
		{"docs/a.md", "docs/a.md", true},
		{"docs/*.md", "docs/a.md", true},
		{"docs/*.md", "docs/sub/a.md", false},
		{"docs/**", "docs/sub/a.md", true},
		{"**/*.md", "a.md", true},
		{"**/*.md", "x/y/a.md", true},
		{"a/**/b", "a/b", true},
		{"a/**/b", "a/x/y/b", true},
		{"a/**/b", "a/x/y/c", false},
		{"*", "a/b", false},
	} {
		if got := pathNamed(tc.pattern, tc.name); got != tc.want {
			t.Errorf("pathNamed(%q, %q) = %v, want %v", tc.pattern, tc.name, got, tc.want)
		}
	}
}
