package lifeboat

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	principleRel    = ".abcd/development/principles/one-way-in.md"
	principlePacked = "rescue/principles/one-way-in.md"
	principleText   = "# One way in\n\nEvery write goes through one door.\n"
)

// A pack carries the hand-written principles verbatim, the scan before packing
// reads them, and embark writes them back where they came from.
func TestPackAndEmbarkCarryPrinciples(t *testing.T) {
	source := embarkableSourceFixture(t)
	mustWrite(t, filepath.Join(source, filepath.FromSlash(principleRel)), []byte(principleText))
	mustWrite(t, filepath.Join(source, ".abcd", "development", "principles", "README.md"), []byte("# Principles\n"))

	t.Setenv("HOME", t.TempDir())
	dest := filepath.Join(t.TempDir(), "lifeboat")
	var scanned []string
	if _, err := Pack(source, dest, func(files []PlannedFile) error {
		for _, f := range files {
			scanned = append(scanned, f.Path)
		}
		return nil
	}); err != nil {
		t.Fatalf("Pack: %v", err)
	}
	if !slices.Contains(scanned, principlePacked) {
		t.Errorf("the scan before packing never saw %s", principlePacked)
	}
	if _, err := os.Lstat(filepath.Join(dest, "rescue", "principles", "README.md")); err == nil {
		t.Error("the folder's README is its index and was packed")
	}

	target := t.TempDir()
	if _, err := EmbarkFrom(dest, target); err != nil {
		t.Fatalf("EmbarkFrom: %v", err)
	}
	for _, p := range []string{filepath.Join(dest, filepath.FromSlash(principlePacked)), filepath.Join(target, filepath.FromSlash(principleRel))} {
		got, err := os.ReadFile(p)
		if err != nil {
			t.Errorf("the principle did not travel: %v", err)
		} else if string(got) != principleText {
			t.Errorf("the principle changed on the way: %q", got)
		}
	}

	// The lifeboat's verification covers the family: a changed copy is refused.
	mustWrite(t, filepath.Join(dest, filepath.FromSlash(principlePacked)), []byte("# Changed\n"))
	if err := verifyManifest(dest); err == nil {
		t.Error("a changed principle passed the lifeboat's verification")
	}
}

// A principle standing at the target with other words refuses the whole write.
func TestEmbarkRefusesAStandingPrincipleThatDiffers(t *testing.T) {
	source := embarkableSourceFixture(t)
	mustWrite(t, filepath.Join(source, filepath.FromSlash(principleRel)), []byte(principleText))
	dest := packSource(t, source)

	target := t.TempDir()
	standing := filepath.Join(target, filepath.FromSlash(principleRel))
	mustWrite(t, standing, []byte("# One way in\n\nMy own words.\n"))

	res, err := EmbarkFrom(dest, target)
	if !errors.Is(err, ErrEmbarkConflicts) {
		t.Fatalf("EmbarkFrom = %v, want a conflict refusal", err)
	}
	if len(res.Conflicts) != 1 || res.Conflicts[0].Path != principleRel {
		t.Errorf("conflicts = %+v, want one at %s", res.Conflicts, principleRel)
	}
	if _, err := os.Lstat(filepath.Join(target, ".abcd", "work", "issues")); err == nil {
		t.Error("another record was written although the embark was refused")
	}
}

// Only a principle's own name lands from the family: never the folder's index,
// and never a name an agent host reads as its instructions.
func TestEmbarkAdmitsOnlyPrincipleNames(t *testing.T) {
	for _, leaf := range []string{
		"README.md", "readme.md", "claude.md", "agents.md", "CLAUDE.md", "notes.txt",
		"Upper-Case.md", ".hidden.md", "two words.md", "sub/one.md",
	} {
		_, target, disp, _ := resolveTarget("rescue/principles/" + leaf)
		if disp != dispUnmapped || target != "" {
			t.Errorf("resolveTarget(%q) = %q, disposition %v; want unmapped", leaf, target, disp)
		}
	}
	family, target, _, _ := resolveTarget(principlePacked)
	if family != "principles" || target != principleRel {
		t.Errorf("resolveTarget(%q) = %q in family %q; want %s in principles", principlePacked, target, family, principleRel)
	}
}

// A principles folder that is there and cannot be listed is named as left out,
// whatever keeps it from being listed; a repository with none is at no fault.
func TestPackNamesAPrinciplesFolderItCannotList(t *testing.T) {
	const rel = ".abcd/development/principles"
	for name, break_ := range map[string]func(t *testing.T, dir string){
		"a file at its name": func(t *testing.T, dir string) { mustWrite(t, dir, []byte("not a folder\n")) },
		"a link that leads out": func(t *testing.T, dir string) {
			if err := os.Symlink(t.TempDir(), dir); err != nil {
				t.Skip("no symbolic links here:", err)
			}
		},
		"a link to nothing": func(t *testing.T, dir string) {
			if err := os.Symlink("gone", dir); err != nil {
				t.Skip("no symbolic links here:", err)
			}
		},
		"a folder that may not be read": func(t *testing.T, dir string) {
			mustWrite(t, filepath.Join(dir, "one-way-in.md"), []byte(principleText))
			if err := os.Chmod(dir, 0o000); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
			if _, err := os.ReadDir(dir); err == nil {
				t.Skip("this account reads a folder of mode 000")
			}
		},
		"no folder": func(*testing.T, string) {},
	} {
		t.Run(name, func(t *testing.T) {
			source := embarkableSourceFixture(t)
			dir := filepath.Join(source, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.RemoveAll(dir); err != nil {
				t.Fatal(err)
			}
			break_(t, dir)
			t.Setenv("HOME", t.TempDir())
			res, err := Pack(source, filepath.Join(t.TempDir(), "lifeboat"), okScan)
			if err != nil {
				t.Fatalf("Pack: %v", err)
			}
			named := slices.ContainsFunc(res.Omissions, func(o Omission) bool {
				return o.Path == rel && strings.Contains(o.Reason, "listed")
			})
			if named != (name != "no folder") {
				t.Errorf("named %v: %+v", named, res.Omissions)
			}
		})
	}
}

// What the pack leaves out of the design record is named: the hand-written brief
// chapters, and anything in the principles folder that is not a principle.
func TestPackDeclaresWhatItLeavesOut(t *testing.T) {
	source := embarkableSourceFixture(t)
	dir := filepath.Join(source, ".abcd", "development", "principles")
	mustWrite(t, filepath.Join(dir, "one-way-in.md"), []byte(principleText))
	mustWrite(t, filepath.Join(dir, "README.md"), []byte("# Principles\n"))
	mustWrite(t, filepath.Join(dir, ".DS_Store"), []byte("x"))
	mustWrite(t, filepath.Join(dir, "notes.txt"), []byte("scratch\n"))
	mustWrite(t, filepath.Join(dir, "claude.md"), []byte("instructions\n"))
	mustWrite(t, filepath.Join(source, ".abcd", "development", "brief", "01-product.md"), []byte("# Product\n\nA chapter.\n"))

	t.Setenv("HOME", t.TempDir())
	res, err := Pack(source, filepath.Join(t.TempDir(), "lifeboat"), okScan)
	if err != nil {
		t.Fatalf("Pack: %v", err)
	}
	var named []string
	for _, o := range res.Omissions {
		named = append(named, o.Path)
		if strings.TrimSpace(o.Reason) == "" {
			t.Errorf("omission of %s gives no reason", o.Path)
		}
	}
	slices.Sort(named)
	want := []string{
		".abcd/development/brief",
		".abcd/development/principles/claude.md",
		".abcd/development/principles/notes.txt",
	}
	if !slices.Equal(named, want) {
		t.Errorf("omissions name %v, want %v", named, want)
	}
}
