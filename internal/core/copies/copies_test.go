package copies

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fixture is one computer's layout, rebuilt from the shape the host writes:
// a configuration folder holding plugins/installed_plugins.json (version 2,
// one list of installs per plugin id), and a cache root per version holding
// .claude-plugin/plugin.json and, sometimes, an .orphaned_at marker and the
// plugin's own binary.
type fixture struct {
	t       *testing.T
	home    string
	config  string
	project string
	cache   string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	home := t.TempDir()
	f := &fixture{t: t, home: home,
		config:  filepath.Join(home, ".claude"),
		project: filepath.Join(home, "work", "app"),
		cache:   filepath.Join(home, ".claude", "plugins", "cache", "abcd-marketplace", "abcd"),
	}
	for _, d := range []string{f.config, f.project} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// root lays a cache root whose manifest names version, and returns it.
func (f *fixture) root(version string) string {
	f.t.Helper()
	r := filepath.Join(f.cache, version)
	if err := os.MkdirAll(filepath.Join(r, ".claude-plugin"), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(r, "hooks"), 0o755); err != nil {
		f.t.Fatal(err)
	}
	manifest := `{"name": "abcd", "version": "` + version + `", "license": "MIT"}`
	if err := os.WriteFile(filepath.Join(r, ".claude-plugin", "plugin.json"), []byte(manifest), 0o644); err != nil {
		f.t.Fatal(err)
	}
	return r
}

// record writes the host's record of installs.
func (f *fixture) record(body string) {
	f.t.Helper()
	p := filepath.Join(f.config, "plugins", "installed_plugins.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

// split4Dec is the layout of 4 Dec 2026 (and of 25 Nov, a release apart):
// the user-scope copy one release behind the project-scope copy.
func (f *fixture) split4Dec() (user, project string) {
	user, project = f.root("0.17.1"), f.root("0.18.1")
	f.record(`{
  "version": 2,
  "plugins": {
    "abcd@abcd-marketplace": [
      {"scope": "user", "installPath": "` + user + `", "version": "0.17.1",
       "installedAt": "2026-08-26T06:59:10.807Z", "lastUpdated": "2026-11-25T17:26:24.044Z"},
      {"scope": "project", "projectPath": "` + f.project + `", "installPath": "` + project + `", "version": "0.18.1",
       "installedAt": "2026-10-22T19:45:26.839Z", "lastUpdated": "2026-12-04T18:04:09.306Z"}
    ],
    "other@elsewhere": [{"scope": "user", "installPath": "/nowhere", "version": "9.9.9"}]
  }
}`)
	return user, project
}

func (f *fixture) sources() Sources {
	return Sources{ConfigDir: f.config, Projects: []string{f.project}, RunningVersion: "v0.18.1"}
}

func find(inv Inventory, k Kind) (Copy, bool) {
	for _, c := range inv.Copies {
		if c.Kind == k {
			return c, true
		}
	}
	return Copy{}, false
}

func TestSplitLayoutNamesEachScopeAndTheOneAnswering(t *testing.T) {
	f := newFixture(t)
	user, _ := f.split4Dec()
	src := f.sources()
	src.AnswerRoot = user
	src.RunningVersion = "v0.17.1"
	inv := Read(src)

	u, ok := find(inv, KindPluginUser)
	if !ok || u.Version != "v0.17.1" || !u.Answering || !u.Release {
		t.Fatalf("user copy = %+v (found %v), want v0.17.1 answering", u, ok)
	}
	p, ok := find(inv, KindPluginProject)
	if !ok || p.Version != "v0.18.1" || p.Answering {
		t.Fatalf("project copy = %+v (found %v), want v0.18.1 not answering", p, ok)
	}
	if inv.Verdict != Differ || inv.Newest != "v0.18.1" {
		t.Fatalf("verdict %q newest %q, want differ at v0.18.1", inv.Verdict, inv.Newest)
	}
	if !u.Differs || p.Differs {
		t.Fatalf("differs: user %v project %v, want only the user copy", u.Differs, p.Differs)
	}
	if !inv.Outdated() {
		t.Fatal("the answering copy is older than another installed copy, so Outdated must hold")
	}
	if !inv.ProjectOlder == false && inv.ProjectOlder {
		t.Fatal("unreachable")
	}
	if inv.ProjectOlder {
		t.Fatal("the project copy is the newer one here, so ProjectOlder must not hold")
	}
	if inv.OtherProjects != 0 {
		t.Fatalf("other projects = %d, want 0", inv.OtherProjects)
	}
	if line := StartLine(inv, Held{}, time.Time{}); !strings.Contains(line, "v0.17.1") || !strings.Contains(line, "v0.18.1") ||
		!strings.Contains(line, "this session's plugin") || !strings.Contains(line, "abcd update") {
		t.Fatalf("start line = %q, want both versions, the session's plugin and abcd update", line)
	}
	if got := TitleSuffix(inv); got != " (v0.17.1, outdated)" {
		t.Fatalf("title suffix = %q", got)
	}
}

func TestProjectCopyOlderThanUserCopyIsSaid(t *testing.T) {
	f := newFixture(t)
	user, project := f.root("0.18.1"), f.root("0.17.1")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + user + `", "version": "0.18.1"},
 {"scope": "project", "projectPath": "` + f.project + `", "installPath": "` + project + `", "version": "0.17.1"}]}}`)
	src := f.sources()
	src.AnswerRoot = user
	inv := Read(src)
	if !inv.ProjectOlder {
		t.Fatal("the project copy is older than the user copy, so ProjectOlder must hold")
	}
	if inv.Outdated() {
		t.Fatal("the answering copy is the newest, so it is not outdated")
	}
	line := StartLine(inv, Held{}, time.Time{})
	if !strings.Contains(line, "project-scope plugin") || !strings.Contains(line, "behind") || !strings.Contains(line, "abcd update") ||
		strings.Contains(line, "new session") {
		t.Fatalf("start line = %q, want the project copy named behind, abcd update and no new session", line)
	}
	if got := TitleSuffix(inv); got != " (v0.18.1)" {
		t.Fatalf("title suffix = %q", got)
	}
}

func TestCopiesThatAgreeSayNothingAtStart(t *testing.T) {
	f := newFixture(t)
	r := f.root("0.18.1")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + r + `", "version": "0.18.1"},
 {"scope": "project", "projectPath": "` + f.project + `", "installPath": "` + r + `", "version": "0.18.1"}]}}`)
	src := f.sources()
	src.AnswerRoot = r
	inv := Read(src)
	if inv.Verdict != Agree || inv.Version != "v0.18.1" {
		t.Fatalf("verdict %q version %q, want agree at v0.18.1", inv.Verdict, inv.Version)
	}
	if StartLine(inv, Held{}, time.Time{}) != "" {
		t.Fatalf("start line = %q, want nothing", StartLine(inv, Held{}, time.Time{}))
	}
	if s := Summary(inv); !strings.Contains(s, "agree") || !strings.Contains(s, "no release was looked for") ||
		strings.Contains(s, "current") || strings.Contains(s, "newest") {
		t.Fatalf("summary = %q", s)
	}
}

func TestOtherProjectsAreCountedNotNamed(t *testing.T) {
	f := newFixture(t)
	r := f.root("0.18.1")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "project", "projectPath": "/elsewhere/one", "installPath": "` + r + `", "version": "0.18.1"},
 {"scope": "local", "projectPath": "/elsewhere/two", "installPath": "` + r + `", "version": "0.18.1"},
 {"scope": "user", "installPath": "` + r + `", "version": "0.18.1"}]}}`)
	inv := Read(f.sources())
	if inv.OtherProjects != 2 {
		t.Fatalf("other projects = %d, want 2", inv.OtherProjects)
	}
	for _, c := range inv.Copies {
		if strings.Contains(c.Path, "elsewhere") || strings.Contains(c.What, "elsewhere") {
			t.Fatalf("another project's copy is named: %+v", c)
		}
	}
}

func TestAnUnreadableRecordIsPartialAndGuessesNothing(t *testing.T) {
	for name, body := range map[string]string{
		"absent":    "",
		"garbage":   "{not json",
		"new shape": `{"version": 3, "plugins": {}}`,
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.root("0.18.1")
			if body != "" {
				f.record(body)
			}
			inv := Read(f.sources())
			if len(inv.Partial) == 0 {
				t.Fatal("an unreadable host record must make the comparison partial")
			}
			for _, c := range inv.Copies {
				if strings.HasPrefix(string(c.Kind), "plugin") {
					t.Fatalf("a plugin copy was guessed from the disk: %+v", c)
				}
			}
			if StartLine(inv, Held{}, time.Time{}) != "" {
				t.Fatalf("start line = %q, want nothing it cannot show", StartLine(inv, Held{}, time.Time{}))
			}
			if !strings.Contains(Summary(inv), "partial") {
				t.Fatalf("summary = %q, want partial", Summary(inv))
			}
		})
	}
}

func TestAManifestThatCannotBeReadIsNamedNotGuessedFromTheFolderName(t *testing.T) {
	f := newFixture(t)
	r := filepath.Join(f.cache, "0.18.1")
	if err := os.MkdirAll(r, 0o755); err != nil {
		t.Fatal(err)
	}
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [{"scope": "user", "installPath": "` + r + `", "version": "0.18.1"}]}}`)
	inv := Read(f.sources())
	u, ok := find(inv, KindPluginUser)
	if !ok || u.Version != "" || u.Unread == "" {
		t.Fatalf("user copy = %+v, want no version and the reason it was not read", u)
	}
	if len(inv.Partial) == 0 {
		t.Fatal("a copy whose version cannot be read makes the comparison partial")
	}
}

// fakeBinary writes a file standing in for a plugin root's binary and returns
// its sha256, the key a download record names it by.
func fakeBinary(t *testing.T, path, body string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

func TestARootWhoseBinaryReportsAnotherVersionDiffersFromItself(t *testing.T) {
	f := newFixture(t)
	r := f.root("0.17.1")
	sum := fakeBinary(t, filepath.Join(r, "abcd"), "binary of v0.16.0")
	rec := filepath.Join(f.home, "binary-meta")
	if err := os.WriteFile(rec, []byte("release_tag=v0.16.0\nbinary_sha256="+sum+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [{"scope": "user", "installPath": "` + r + `", "version": "0.17.1"}]}}`)
	src := f.sources()
	src.DownloadRecords = []string{rec}
	inv := Read(src)
	u, _ := find(inv, KindPluginUser)
	if u.Version != "v0.17.1" || u.BinaryVersion != "v0.16.0" {
		t.Fatalf("user copy = %+v, want manifest v0.17.1 and binary v0.16.0", u)
	}
	if inv.Verdict != Differ {
		t.Fatalf("verdict = %q, want differ", inv.Verdict)
	}
	if steps := Level(inv, "", HostHelp{Found: true, Scoped: true}); len(steps) != 0 {
		t.Fatalf("a root differing from itself is given no step, got %+v", steps)
	}
}

func TestThePathBinaryIsDatedByItsDownloadRecord(t *testing.T) {
	f := newFixture(t)
	r := f.root("0.18.1")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [{"scope": "user", "installPath": "` + r + `", "version": "0.18.1"}]}}`)
	bin := filepath.Join(f.home, "bin", "abcd")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	sum := fakeBinary(t, bin, "path copy")
	rec := filepath.Join(f.home, "cache-attestation")
	if err := os.WriteFile(rec, []byte("binary_sha256="+sum+"\nrelease_tag=v0.17.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := f.sources()
	src.PathBinary = bin
	src.DownloadRecords = []string{rec}
	inv := Read(src)
	b, ok := find(inv, KindPathBinary)
	if !ok || b.Version != "v0.17.1" || !b.Differs {
		t.Fatalf("path binary = %+v, want v0.17.1 differing", b)
	}
	if !strings.Contains(copyStep(b, HostHelp{Found: true, Scoped: true}), "abcd update") {
		t.Fatalf("the path binary's step = %q, want abcd update", copyStep(b, HostHelp{}))
	}

	// Undated, it is named unread and not guessed.
	src.DownloadRecords = nil
	inv = Read(src)
	b, _ = find(inv, KindPathBinary)
	if b.Version != "" || b.Unread == "" {
		t.Fatalf("undated path binary = %+v, want unread", b)
	}
}

func TestTheRunningBinaryOnThePathAnswersWithItsOwnVersion(t *testing.T) {
	f := newFixture(t)
	bin := filepath.Join(f.home, "abcd")
	fakeBinary(t, bin, "me")
	src := f.sources()
	src.PathBinary, src.Executable = bin, bin
	inv := Read(src)
	b, _ := find(inv, KindPathBinary)
	if b.Version != "v0.18.1" || !b.Answering {
		t.Fatalf("path binary = %+v, want the running version, answering", b)
	}
}

func TestBuildsFromSourceAreNamedAndLeftOutOfTheComparison(t *testing.T) {
	f := newFixture(t)
	r := f.root("0.18.1")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [{"scope": "user", "installPath": "` + r + `", "version": "0.18.1"}]}}`)
	src := filepath.Join(f.project, ".abcd", ".work.local", "bin", "abcd")
	if err := os.MkdirAll(filepath.Dir(src), 0o755); err != nil {
		t.Fatal(err)
	}
	fakeBinary(t, src, "source")
	dog := filepath.Join(f.home, "dogfood", "abcd")
	if err := os.MkdirAll(filepath.Dir(dog), 0o755); err != nil {
		t.Fatal(err)
	}
	fakeBinary(t, dog, "dogfood")
	s := f.sources()
	s.SourceBuild, s.SourceCommit = src, "4360bef39482aaaa4360bef39482aaaa4360bef3"
	s.DogfoodBuild, s.DogfoodCommit = dog, "80eab323c000000080eab323c000000080eab323"
	s.Executable, s.RunningVersion = src, "dev"
	inv := Read(s)
	sb, ok := find(inv, KindSourceBuild)
	if !ok || sb.Release || sb.Commit == "" || !sb.Answering {
		t.Fatalf("source build = %+v", sb)
	}
	db, ok := find(inv, KindDogfoodBuild)
	if !ok || db.Release || db.Commit == "" {
		t.Fatalf("dogfood build = %+v", db)
	}
	if inv.Verdict != Agree {
		t.Fatalf("verdict = %q, want agree: the builds take no part", inv.Verdict)
	}
	if copyStep(sb, HostHelp{Found: true, Scoped: true}) != "" {
		t.Fatal("a build from source is given no update step")
	}
	if got := TitleSuffix(inv); got != " (dev 4360bef39482)" {
		t.Fatalf("title suffix = %q", got)
	}
}

func TestARootNotInTheRecordIsFoundOnlyWhenItAnswers(t *testing.T) {
	f := newFixture(t)
	f.split4Dec()
	byPath := filepath.Join(f.home, "plugin-dir")
	if err := os.MkdirAll(filepath.Join(byPath, ".claude-plugin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(byPath, ".claude-plugin", "plugin.json"), []byte(`{"name":"abcd","version":"0.19.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	src := f.sources()
	src.AnswerRoot = byPath
	inv := Read(src)
	c, ok := find(inv, KindPluginByPath)
	if !ok || c.Version != "v0.19.0" || !c.Answering {
		t.Fatalf("by-path copy = %+v (found %v)", c, ok)
	}
}

func TestReadChangesNothingOnDisk(t *testing.T) {
	f := newFixture(t)
	user, _ := f.split4Dec()
	before := snapshot(t, f.home)
	src := f.sources()
	src.AnswerRoot = user
	_ = Read(src)
	if after := snapshot(t, f.home); after != before {
		t.Fatalf("Read changed the disk:\nbefore %s\nafter  %s", before, after)
	}
}

func snapshot(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	_ = filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		b.WriteString(p + " " + fi.Mode().String() + " " + fi.ModTime().String() + "\n")
		return nil
	})
	return b.String()
}

func TestVersionsCompareAsReleases(t *testing.T) {
	cases := []struct {
		a, b string
		less bool
	}{
		{"v0.9.0", "v0.10.0", true},
		{"v0.18.1", "v0.18.1", false},
		{"v1.0.0-rc.1", "v1.0.0", true},
		{"v0.17.1", "v0.16.0", false},
	}
	for _, c := range cases {
		if got := older(c.a, c.b); got != c.less {
			t.Errorf("older(%s, %s) = %v, want %v", c.a, c.b, got, c.less)
		}
	}
	if Normalize("0.18.1") != "v0.18.1" || Normalize("v0.18.1") != "v0.18.1" || Normalize("dev") != "" || Normalize("0.18.1\x1b[2J") != "" {
		t.Fatal("Normalize must prefix a release with v and refuse anything else")
	}
}
