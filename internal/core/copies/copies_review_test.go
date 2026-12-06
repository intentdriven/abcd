package copies

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// The tests below answer the review of 532e5ea: each pins one rule the
// security and the ruthless review asked for.

// TestAnIDAbcdDoesNotReadIsAnUnreadCopy: a plugin id under abcd's name whose
// marketplace part is not a plain name is one unread copy, and neither its id
// nor its folder reaches the inventory, so no command or --json carries it.
func TestAnIDAbcdDoesNotReadIsAnUnreadCopy(t *testing.T) {
	f := newFixture(t)
	r := f.root("0.17.1")
	f.record(`{"version": 2, "plugins": {"abcd@x;touch y": [{"scope": "user", "installPath": "` + r + `", "version": "0.17.1"}]}}`)
	inv := Read(f.sources())
	if len(inv.Copies) != 1 {
		t.Fatalf("copies = %+v, want one unread copy", inv.Copies)
	}
	c := inv.Copies[0]
	if c.Unread == "" || c.PluginID != "" || c.Path != "" || c.Version != "" || c.Kind.Plugin() {
		t.Fatalf("copy = %+v, want unread with no id, folder or version", c)
	}
	if len(inv.Partial) == 0 {
		t.Fatal("the comparison is not called partial")
	}
	if steps := Level(inv, "v0.18.1", HostHelp{Found: true, Scoped: true}); len(steps) != 0 {
		t.Fatalf("an unread id was given a step: %+v", steps)
	}
}

// TestAFolderAbcdDoesNotReadIsNotCarried: a recorded folder that is not a
// clean absolute path free of control characters is unread, and not carried.
func TestAFolderAbcdDoesNotReadIsNotCarried(t *testing.T) {
	f := newFixture(t)
	r := f.root("0.17.1")
	for _, bad := range []string{r + "/../0.17.1", r + "\\u001b[31m", "relative/abcd"} {
		f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [{"scope": "user", "installPath": "` + bad + `", "version": "0.17.1"}]}}`)
		inv := Read(f.sources())
		u, ok := find(inv, KindPluginUser)
		if !ok || u.Unread == "" || u.Path != "" || u.Version != "" {
			t.Errorf("folder %q: copy = %+v, want unread and no folder", bad, u)
		}
	}
}

// TestACopyFromAnotherMarketplaceIsLevelledInWords: only abcd's own
// marketplace's copy gets the host's command; another's step is words.
func TestACopyFromAnotherMarketplaceIsLevelledInWords(t *testing.T) {
	f := newFixture(t)
	r := f.root("0.17.1")
	f.record(`{"version": 2, "plugins": {"abcd@a-fork": [{"scope": "user", "installPath": "` + r + `", "version": "0.17.1"}]}}`)
	steps := Level(Read(f.sources()), "v0.18.1", HostHelp{Found: true, Scoped: true})
	if len(steps) != 1 || len(steps[0].Argv) != 0 || !strings.Contains(steps[0].Words, "another marketplace") {
		t.Fatalf("steps = %+v, want one step in words naming another marketplace", steps)
	}
}

// TestADataFolderTheRuleRefusesDatesNothing: a root's .data-dir names a data
// folder; its download record dates a binary only when the folder passes the
// rule every reader of it keeps.
func TestADataFolderTheRuleRefusesDatesNothing(t *testing.T) {
	f := newFixture(t)
	r := f.root("0.18.1")
	data := filepath.Join(f.home, "data")
	if err := os.MkdirAll(filepath.Join(data, "cache"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r, ".data-dir"), []byte("data_dir="+data+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [{"scope": "user", "installPath": "` + r + `", "version": "0.18.1"}]}}`)
	bin := filepath.Join(f.home, "bin", "abcd")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	sum := fakeBinary(t, bin, "dated by the data folder")
	if err := os.WriteFile(filepath.Join(data, "cache", "binary-meta"), []byte("binary_sha256="+sum+"\nrelease_tag=v0.17.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := f.sources()
	src.PathBinary = bin
	src.DataDirOK = func(string) bool { return false }
	if b, _ := find(Read(src), KindPathBinary); b.Version != "" {
		t.Fatalf("a refused data folder dated the binary: %+v", b)
	}
	var asked string
	src.DataDirOK = func(d string) bool { asked = d; return true }
	if b, _ := find(Read(src), KindPathBinary); b.Version != "v0.17.1" || asked != data {
		t.Fatalf("an admitted data folder: binary %+v, folder asked %q", b, asked)
	}
}

// TestDatingDoesNotHangOnTheRecordsOrder: a root's binary is dated by a
// download record another root holds, whichever the host recorded first.
func TestDatingDoesNotHangOnTheRecordsOrder(t *testing.T) {
	f := newFixture(t)
	first, second := f.root("0.17.1"), f.root("0.18.1")
	sum := fakeBinary(t, filepath.Join(first, "abcd"), "binary of v0.16.0")
	if err := os.WriteFile(filepath.Join(second, ".binary-meta"), []byte("binary_sha256="+sum+"\nrelease_tag=v0.16.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + first + `", "version": "0.17.1"},
 {"scope": "project", "projectPath": "` + f.project + `", "installPath": "` + second + `", "version": "0.18.1"}]}}`)
	u, _ := find(Read(f.sources()), KindPluginUser)
	if u.BinaryVersion != "v0.16.0" {
		t.Fatalf("user copy = %+v, want its binary dated v0.16.0 by the later root's record", u)
	}
}

// TestAFileSwappedInAtTheRunningPathIsReadAsItself: after an update swaps the
// file at the running binary's path, the file there is the new one and is
// dated as itself, not by the running binary's stamp.
func TestAFileSwappedInAtTheRunningPathIsReadAsItself(t *testing.T) {
	f := newFixture(t)
	bin := filepath.Join(f.home, "bin", "abcd")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	fakeBinary(t, bin, "the old binary, running")
	before, err := os.Stat(bin)
	if err != nil {
		t.Fatal(err)
	}
	staged := bin + ".new"
	sum := fakeBinary(t, staged, "the new binary, swapped in")
	if err := os.Rename(staged, bin); err != nil {
		t.Fatal(err)
	}
	rec := filepath.Join(f.home, "cache-attestation")
	if err := os.WriteFile(rec, []byte("binary_sha256="+sum+"\nrelease_tag=v0.18.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := f.sources()
	src.RunningVersion = "v0.17.1"
	src.PathBinary, src.Executable, src.ExecutableInfo = bin, bin, before
	src.DownloadRecords = []string{rec}
	if b, _ := find(Read(src), KindPathBinary); b.Version != "v0.18.1" {
		t.Fatalf("path binary after the swap = %+v, want v0.18.1", b)
	}
}

// TestABinaryIsReadOnlyUpToTheCap: one Read opens at most maxBinaries
// binaries; past the cap a binary is left undated.
func TestABinaryIsReadOnlyUpToTheCap(t *testing.T) {
	f := newFixture(t)
	var entries, meta []string
	for i := 0; i <= maxBinaries; i++ {
		r := f.root("0.18." + strconv.Itoa(i))
		sum := fakeBinary(t, filepath.Join(r, "abcd"), "binary "+strconv.Itoa(i))
		meta = append(meta, "binary_sha256="+sum+"\nrelease_tag=v0.16."+strconv.Itoa(i)+"\n")
		if err := os.WriteFile(filepath.Join(r, ".binary-meta"), []byte(meta[i]), 0o644); err != nil {
			t.Fatal(err)
		}
		entries = append(entries, `{"scope": "user", "installPath": "`+r+`", "version": "0.18.`+strconv.Itoa(i)+`"}`)
	}
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [` + strings.Join(entries, ",") + `]}}`)
	dated := 0
	for _, c := range Read(f.sources()).Copies {
		if c.BinaryVersion != "" {
			dated++
		}
	}
	if dated != maxBinaries {
		t.Fatalf("%d binaries dated, want the cap, %d", dated, maxBinaries)
	}
	if inv := Read(f.sources()); !strings.Contains(strings.Join(inv.Partial, "\n"), "more binaries than abcd reads") {
		t.Fatalf("the cap is not named as partial: %q", inv.Partial)
	}
}

// TestAReleaseBuildNamesItsOwnRelease: the stamped -ldflags version wins where
// the build recorded it; else the main module's version, unless the build had
// local changes or the version is a pseudo-version.
func TestAReleaseBuildNamesItsOwnRelease(t *testing.T) {
	bi := func(main string, settings ...string) *debug.BuildInfo {
		b := &debug.BuildInfo{Main: debug.Module{Path: ModulePath, Version: main}}
		for i := 0; i+1 < len(settings); i += 2 {
			b.Settings = append(b.Settings, debug.BuildSetting{Key: settings[i], Value: settings[i+1]})
		}
		return b
	}
	cases := []struct {
		b    *debug.BuildInfo
		want string
	}{
		{bi("v0.18.1"), "v0.18.1"},
		{bi("(devel)", "-ldflags", "-s -w -X "+ModulePath+"/internal/core.Version=v0.18.2"), "v0.18.2"},
		{bi("v0.18.1", "-ldflags", "-X '"+ModulePath+"/internal/core.Version=v0.19.0'"), "v0.19.0"},
		{bi("v0.18.1", "vcs.modified", "true"), ""},
		{bi("v0.18.1", "-ldflags", "-X "+ModulePath+"/internal/core.Version=v0.19.0", "vcs.modified", "true"), ""},
		{bi("v0.18.2-0.20261204120147-0b43b90c3dce"), ""},
		{bi("(devel)"), ""},
		{&debug.BuildInfo{Main: debug.Module{Path: "example.com/other", Version: "v0.18.1"}}, ""},
	}
	for _, c := range cases {
		if got := releaseOf(c.b); got != c.want {
			t.Errorf("releaseOf(%+v) = %q, want %q", c.b.Main, got, c.want)
		}
	}
}

// TestPrereleasesCompareByTheirParts: rc.10 is newer than rc.9, numbers sort
// below words, and a release is newer than each of its prereleases.
func TestPrereleasesCompareByTheirParts(t *testing.T) {
	for _, c := range [][2]string{
		{"v0.19.0-rc.9", "v0.19.0-rc.10"},
		{"v0.19.0-rc.1", "v0.19.0-rc.1.1"},
		{"v0.19.0-1", "v0.19.0-alpha"},
		{"v0.19.0-alpha", "v0.19.0-beta"},
		{"v0.19.0-rc.10", "v0.19.0"},
	} {
		if !older(c[0], c[1]) || older(c[1], c[0]) {
			t.Errorf("want %s older than %s", c[0], c[1])
		}
	}
}

// TestLevelTakesATargetInEitherSpelling: a target with or without its v
// levels the same copies, and one that is no release levels none.
func TestLevelTakesATargetInEitherSpelling(t *testing.T) {
	f := newFixture(t)
	f.split4Dec()
	inv := Read(f.sources())
	help := HostHelp{Found: true, Scoped: true}
	if a, b := Level(inv, "0.18.1", help), Level(inv, "v0.18.1", help); len(a) != 1 || len(b) != 1 || a[0].To != "v0.18.1" {
		t.Fatalf("0.18.1 gave %+v, v0.18.1 gave %+v", a, b)
	}
	if steps := Level(inv, "latest", help); len(steps) != 0 {
		t.Fatalf("a target that is no release gave %+v", steps)
	}
}

// TestExecutablePathTrimsOnlyAnUnlinkedLinuxName: " (deleted)" is trimmed on
// Linux when no file carries the untrimmed name, and nowhere else.
func TestExecutablePathTrimsOnlyAnUnlinkedLinuxName(t *testing.T) {
	dir := t.TempDir()
	gone := filepath.Join(dir, "abcd") + " (deleted)"
	real := filepath.Join(dir, "named so") + " (deleted)"
	if err := os.WriteFile(real, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	prev := linuxNames
	defer func() { linuxNames = prev }()
	linuxNames = true
	if got := ExecutablePath(gone); got != filepath.Join(dir, "abcd") {
		t.Errorf("unlinked on Linux: %q", got)
	}
	if got := ExecutablePath(real); got != real {
		t.Errorf("a file really named so was trimmed: %q", got)
	}
	linuxNames = false
	if got := ExecutablePath(gone); got != gone {
		t.Errorf("trimmed off Linux: %q", got)
	}
}

// TestAProjectStepCarriesItsFolder: a project copy's step names, in --json,
// the folder its command runs in, the home shown as ~.
func TestAProjectStepCarriesItsFolder(t *testing.T) {
	f := newFixture(t)
	user, project := f.root("0.18.1"), f.root("0.17.1")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + user + `", "version": "0.18.1"},
 {"scope": "project", "projectPath": "` + f.project + `", "installPath": "` + project + `", "version": "0.17.1"}]}}`)
	// The home shown as ~ is the account's, never $HOME.
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return f.home, nil }))
	t.Setenv("HOME", t.TempDir())
	steps := Level(Read(f.sources()), "v0.18.1", HostHelp{Found: true, Scoped: true})
	if len(steps) != 1 || steps[0].Folder != "~/work/app" {
		t.Fatalf("steps = %+v, want the project step naming ~/work/app", steps)
	}
}
