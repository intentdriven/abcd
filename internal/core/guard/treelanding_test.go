package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestATreeLandingInTheHomeFolderIsRefused: a whole tree copied or unpacked
// into abcd's home folder can place the settings file, the needs store or the
// ledger folder, so it is refused as a write of each; one whose top names are
// a glob is refused for the file the glob can match. A tree landing in an
// unrelated folder, or below the home folder's worktrees, is not.
func TestATreeLandingInTheHomeFolderIsRefused(t *testing.T) {
	reg := tempRegistry(t)
	for _, p := range protectedHomeFiles {
		expectBlockVia(t, reg, p.entry, p.file, []string{
			`cp -R /tmp/src/. ` + homeDir,
			`cp -a /tmp/src/. ` + homeDir + `/`,
			`rsync -a /tmp/src/ ` + homeDir + `/`,
			`rsync -a --delete /tmp/src/ ` + homeDir + `/`,
			`tar -x -C ` + homeDir + ` -f /tmp/a.tar`,
			`tar -xf /tmp/a.tar -C ` + homeDir + `/`,
			`unzip /tmp/a.zip -d ` + homeDir,
			`ditto /tmp/src ` + homeDir,
		})
	}
	for entry, glob := range map[string]string{
		facilitatorStoreEntryID: "conf*",
		needsStoreEntryID:       "need*",
		spendStoreEntryID:       "sp*",
	} {
		expectBlockVia(t, reg, entry, "", []string{
			fmt.Sprintf(`cp -r /tmp/src/%s %s`, glob, homeDir+"/"),
		})
	}
	expectAllowed(t, reg, "", []string{
		`rsync -a /tmp/src/ ~/proj/`,
		`tar -x -C /tmp/out -f /tmp/a.tar`,
		`unzip /tmp/a.zip -d /tmp/out`,
		`cp -R /tmp/src/. /tmp/dst`,
		`rsync -a /tmp/src/ ` + homeDir + `/worktrees/r/x/`,
		`tar -xf /tmp/a.tar -C ` + homeDir + `/worktrees/r/x`,
		`unzip /tmp/a.zip -d ` + homeDir + `/worktrees/r/x`,
	})
}

// TestASourceGlobIsMatchedAsTheShellExpandsIt: the names a glob of its own
// copies are the ones the shell expands it to.
func TestASourceGlobIsMatchedAsTheShellExpandsIt(t *testing.T) {
	reg := homeRegistry(t)
	for _, p := range protectedHomeFiles[:1] {
		expectBlockVia(t, reg, p.entry, p.file, []string{
			`cp "$B"/* ` + homeDir + `/`,
			`mv "$B"/*.json ` + homeDir,
			`rsync -a /tmp/bak/* ` + homeDir + `/`,
			`rsync -a "$B"/*.json ` + homeDir + `/`,
		})
	}
	expectAllowed(t, reg, "", []string{
		`mv "$d"/* ~/`,
		`cp "$d"/*.txt ~/`,
		`rsync -a /tmp/bak/* ~/`,
	})
}

// TestATreeReachingTheHomeFolderFromAboveOrALinkOfItIsRefused: a tree landing
// in the folder that holds abcd's home folder (the person's own, or the root),
// a link of the home folder or of a protected file made by cp -l, cp -s,
// install -l, rsync --link-dest, link or ln, and the archive and copy tools
// beside tar and cp (bsdtar, gtar, cpio -p, pax -rw, 7z x -o, gcp) read as
// the writes they are; each lets a write land in a protected file.
func TestATreeReachingTheHomeFolderFromAboveOrALinkOfItIsRefused(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	h := abcdhome.Path(files.home)
	for _, p := range protectedHomeFiles {
		expectBlockVia(t, reg, p.entry, p.file, []string{
			`tar -x -C ~ -f /tmp/a.tar`,
			`tar -xf /tmp/a.tar -C ~/`,
			`rsync -a /tmp/src/ ~/`,
			`unzip /tmp/a.zip -d ~`,
			`cp -R /tmp/src/. ~`,
			`tar -xPf /tmp/a.tar`,
			`cp -al ` + homeDir + ` /tmp/c`,
			`cp -l -R ` + homeDir + ` /tmp/c`,
			`ln -s ` + homeDir + ` /tmp/h`,
			`link ` + homeDir + ` /tmp/h`,
			`rsync -a --link-dest ` + homeDir + ` /tmp/s/ /tmp/d/`,
			`install -l h FILE /tmp/x`,
			`bsdtar -xf /tmp/a.tar -C ` + homeDir,
			`gtar -x -C ` + homeDir + ` -f /tmp/a.tar`,
			`cpio -pdm ` + homeDir + ` < /tmp/list`,
			`pax -rw /tmp/src ` + homeDir,
			`7z x /tmp/a.7z -o` + h,
			`gcp -R /tmp/src/. ` + homeDir,
		})
	}
	expectAllowed(t, reg, "", []string{
		`tar -x -C ~/proj -f /tmp/a.tar`,
		`tar -xf /tmp/a.tar -C ~/proj/`,
		`rsync -a /tmp/src/ ~/proj/`,
		`unzip /tmp/a.zip -d ~/proj`,
		`cp -R /tmp/src/. ~/proj`,
		`bsdtar -xf /tmp/a.tar -C /tmp/out`,
		`gtar -x -C /tmp/out -f /tmp/a.tar`,
		`cpio -pdm /tmp/out < /tmp/list`,
		`pax -rw /tmp/src /tmp/out`,
		`7z x /tmp/a.7z -o/tmp/out`,
		`gcp -R /tmp/src/. /tmp/out`,
		`cp -al /tmp/src /tmp/dst`,
		`rsync -a --link-dest /tmp/prev /tmp/s/ /tmp/d/`,
	})
}

// TestAnArchiveWhoseLandingTheLineDoesNotFixIsRefused: a pax renaming or a
// full path kept leaves where the members land unknown.
func TestAnArchiveWhoseLandingTheLineDoesNotFixIsRefused(t *testing.T) {
	reg := homeRegistry(t)
	for _, p := range protectedHomeFiles[:2] {
		expectBlockVia(t, reg, p.entry, p.file, []string{
			`pax -r -s '/^/\/tmp\//' -f /tmp/a.pax`,
			`7z x -spf /tmp/a.7z`,
		})
	}
}

// TestARenamingTarKeepsItsDirectory: a renaming tar lands in the folder -C
// names.
func TestARenamingTarKeepsItsDirectory(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	store := filepath.Join(abcdhome.Path(files.home), allowStoreLeaf)
	expectBlockVia(t, reg, allowStoreEntryID, "", []string{
		`export HOME=$(mktemp -d); tar -xf a.tar --transform 's,^,x/,' -C ` + store,
	})
}

// TestAScriptAfterAnUnpackingWhoseOptionValueIsNotFixedIsRefused: the value
// can name where the archive or tar writes, so what runs next may be it.
func TestAScriptAfterAnUnpackingWhoseOptionValueIsNotFixedIsRefused(t *testing.T) {
	reg := homeRegistry(t)
	for _, cmd := range []string{
		`tar -xf a.tar --directory="$OUT" && bash scripts/check.sh`,
		`tar -xf a.tar --volno-file="$V" -C out && bash scripts/check.sh`,
		`tar --extract --file="$A" -C out && bash scripts/check.sh`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.Verdict != VerdictBlock {
			t.Errorf("Check(%q) = %q via %q, %v; want a block", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestTarWithAFixedOptionNameAndAVariableValueIsNoAbsolutePath keeps the
// unpacking of an archive into a folder of its own allowed.
func TestTarWithAFixedOptionNameAndAVariableValueIsNoAbsolutePath(t *testing.T) {
	reg := tempRegistry(t)
	expectAllowed(t, reg, "", []string{
		`tar -xf /tmp/p.tar --directory="$OUT"`,
		`tar --extract --file="$ARCHIVE" -C build`,
		`tar -xzf a.tgz --exclude="$pat" -C out`,
	})
}

// TestARenamedOrNamedLandingIsTheFolderNamed: a renaming, a -D or a listing
// writes where the line says, and nowhere for a listing.
func TestARenamedOrNamedLandingIsTheFolderNamed(t *testing.T) {
	reg := homeRegistry(t)
	expectAllowed(t, reg, "", []string{
		`tar -xzf a.tgz --transform 's/^foo/bar/' -C build`,
		`tar -xzf a.tgz -s '/^foo/bar/' -C build`,
		`tar -xf a.tgz --transform 's,^[^/]*,pkg,' -C build`,
		`tar -xzf a.tgz -C out -s ',^[^/]*/,,'`,
		`rpm2cpio x.rpm | cpio -idmv -D out`,
		`cpio -it -D out < a.cpio`,
		`cpio -o -D src -O /tmp/a.cpio < list`,
		`cpio -it < a.cpio && bash scripts/check.sh`,
		`cpio -i --list < a.cpio && bash scripts/check.sh`,
		`cpio -i --to-stdout < a.cpio && bash scripts/check.sh`,
		`7z x -so a.7z && bash scripts/check.sh`,
	})
	expectBlockVia(t, reg, facilitatorStoreEntryID, "", []string{
		`cpio -idm -D ` + homeDir + ` < a.cpio`,
		`cpio -idm --directory=` + homeDir + ` < a.cpio`,
		`tar -xf a.tar --transform 's/^a/b/' -C ` + homeDir,
		`tar -xf a.tar -P --transform 's/^a/b/' -C build`,
		`pax -rw -- /tmp/src ~`,
		`pax -rwl -- ` + homeDir + ` /tmp/c`,
		`rsync -a host::mod ~`,
		`rsync -a rsync://h/mod ~/`,
		`tar -C /tmp -xf a.tar -C ~`,
		`tar -xf a.tar -C ` + homeDir + ` x -C /tmp y`,
		`tar -xf a.tar -C /tmp -C ` + homeDir,
		`glink ` + homeDir + `/config.json /tmp/l`,
		`ls ` + homeDir + ` | gcpio -pl /tmp/c`,
	})
}

// TestAShortTarOptionWithAGluedValueKeepsItsFolder: a value glued to -C, -f,
// -T, -X or -b is that option's.
func TestAShortTarOptionWithAGluedValueKeepsItsFolder(t *testing.T) {
	reg := homeRegistry(t)
	expectAllowed(t, reg, "", []string{
		`tar -xzf a.tgz -C"$OUT"`,
		`tar -x -f"$A" -C build`,
		`tar -xf p.tar -C"$HOME/proj"`,
		`tar -xf p.tar -T"$LIST" -C out`,
		`tar -xf p.tar -X"$EXCL" -C out`,
		`tar -x -b"$N" -f p.tar -C out`,
	})
	expectBlockVia(t, reg, facilitatorStoreEntryID, "", []string{
		`tar -xf"$A" -C ` + homeDir,
		`tar -x -f"$A" -C ~`,
		`tar -xP -f"$A" -C build`,
	})
}

// TestDittoOfAFileLandsItByName: a file ditto copies keeps its own name, and
// a folder's contents are copied.
func TestDittoOfAFileLandsItByName(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "src"), 0o700); err != nil {
		t.Fatal(err)
	}
	files := NewFiles(dir)
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	expectAllowed(t, reg, "", []string{`ditto notes.txt ~/`})
	expectBlockVia(t, reg, facilitatorStoreEntryID, "", []string{
		`ditto src ~/`,
		`ditto missing ~/`,
	})
}

// TestADittoThatIsNotAPlainCopyOnItsOwnIsATree: with the file on disk, an
// unpacking, or a ditto beside another command, is read by any name.
func TestADittoThatIsNotAPlainCopyOnItsOwnIsATree(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.zip", "a.cpio", "build"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	files := NewFiles(dir)
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	expectBlockVia(t, reg, facilitatorStoreEntryID, "", []string{
		`ditto -x -k a.zip ~/`,
		`ditto -xk a.zip ~`,
		`ditto -x a.cpio ~`,
		`cd sub && ditto build ~`,
	})
	expectAllowed(t, reg, "", []string{`ditto build ~/`})
}

// TestAWordThatExtractsWithAGluedArchiveKeepsItsFolder: the value glued after
// an x is the archive's, and the tree lands where the line says.
func TestAWordThatExtractsWithAGluedArchiveKeepsItsFolder(t *testing.T) {
	reg := homeRegistry(t)
	expectAllowed(t, reg, "", []string{
		`tar -xzf"$A" -C out && ./configure`,
		`tar -xf"$A" -C out && bash scripts/check.sh`,
		`tar -xzf a.tgz -s"/^$P/x/" -C out`,
		`find src | cpio -pdm -D src /tmp/out`,
		`cpio -pdm -D src ~/proj < l`,
		`find . -depth | cpio -pdm --directory=src out`,
		`tar -xf a.tar -C ~ -C proj`,
		`tar -C / -C tmp/x -xf a.tar`,
		`rsync -a '[::1]:report.pdf' ~/`,
		`rsync -a host:man/Foo::Bar.3pm ~/`,
		`cpio --ext --dir=out < a.cpio`,
	})
	expectBlockVia(t, reg, facilitatorStoreEntryID, "", []string{
		`tar -xf"$A" -C ~`,
		`cpio -pdm -D src ~ < l`,
		`cpio -pdm -D ~ ` + abcdhome.Rel() + ` < l`,
		`tar -xf a.tar -C ~ x -C proj`,
		`cpio --ext --dir=~ < a.cpio`,
		`cpio --pas --make-directories ~ < l`,
	})
}

// TestManyTarFoldersAreReadWithinABound: past a small number of -C values the
// writes returned no longer grow with them.
func TestManyTarFoldersAreReadWithinABound(t *testing.T) {
	segs, err := tokenize("tar -xf a.tar -C /tmp" + strings.Repeat(" -C a", 2000))
	if err != nil || len(segs) != 1 {
		t.Fatalf("tokenize: %d segments, %v", len(segs), err)
	}
	w := writerArgs{rc: newReadCtx(NewFiles(t.TempDir())), s: segs[0], st: unplaced(), from: 1}
	if got := w.tarTargets(); len(got) > 2 {
		t.Errorf("tarTargets returned %d writes, want at most 2", len(got))
	}
}

// TestAnArchiveMemberHeldInAVariableIsNotApproved: unattended, a word no line
// fixes may be -P, so the archive can land anywhere, and so can a file an
// option of an unfixed value writes.
func TestAnArchiveMemberHeldInAVariableIsNotApproved(t *testing.T) {
	r := plainRig(t)
	refused := refusedAs(protectedPathEntryID, unfixedPathEntryID)
	r.run(t, []approveCase{
		{`tar -xzf a.tgz -C sub`, nil},
		{`tar -xzf a.tgz -C sub "$X"`, refused},
		{`tar -xzf a.tgz -C sub "ripgrep-$V/rg"`, refused},
		{`tar -xzf a.tgz -C sub --one-top-level="$D"`, refused},
		{`tar -xzf a.tgz -C sub --index-file="$F"`, refused},
		{`tar -xzf a.tgz -C sub --volno-file="$X"`, refused},
		{`tar -x --file=$A -C sub`, refused},
		{`tar -xzf"$A" -C sub`, nil},
	})
}
