package guard

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// landingTree is a working tree whose local tier, a subdirectory and a build
// directory stand, so a destination that names one is a directory now.
func landingTree(t *testing.T) string {
	t.Helper()
	tree := t.TempDir()
	for _, rel := range []string{".abcd/.work.local", "sub", "build", "x/staging/review-receipts", "x/review-receipts", "x/old"} {
		if err := os.MkdirAll(filepath.Join(tree, filepath.FromSlash(rel)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return tree
}

// TestAStageMoveCopyOrLinkIsJudgedWhereItsSourceLands: a source moved, copied
// or linked into a directory lands under its own name there, and what an
// archive, a copy of a directory's contents or a glob puts in a directory is
// judged by every name it can put there, so a gate reached that way is refused
// as a gate written directly is, and so is a removal of a directory holding
// one; a source landing under an ordinary name stays open.
func TestAStageMoveCopyOrLinkIsJudgedWhereItsSourceLands(t *testing.T) {
	tree := landingTree(t)
	stage := NewFiles(tree).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	for _, line := range []string{
		`mv x/review-receipts .abcd/.work.local/`,
		`mv x/review-receipts .abcd/.work.local`,
		`cp -R x/review-receipts .abcd/.work.local/`,
		`mv -t .abcd/.work.local x/review-receipts`,
		`cp -R -t .abcd/.work.local x/review-receipts`,
		`mv x/review-receipts x/notes.txt .abcd/.work.local`,
		`ln -s ../../x/review-receipts .abcd/.work.local/`,
		`ln -s ../../x/review-receipts -t .abcd/.work.local`,
		`install -d .abcd/.work.local/approvals .abcd/.work.local/scratch`,
		`cp -R x/staging/* .abcd/.work.local/`,
		`cp -R x/staging/review-* .abcd/.work.local/`,
		`cp -R x/staging/. .abcd/.work.local/`,
		`cp -R x/staging/ .abcd/.work.local/`,
		`rsync -a x/staging/ .abcd/.work.local/`,
		`ditto x/staging .abcd/.work.local`,
		`tar -xf x/a.tar -C .abcd/.work.local`,
		`unzip x/a.zip -d .abcd/.work.local`,
		`patch -p1 -d .abcd/.work.local -i x/a.diff`,
		`mv x/staging/.abcd sub/`,
		`cp -R x/staging/.abcd sub`,
		`cp -R x/staging/. .`,
		`tar -xf x/a.tar`,
		`git clone x/repo.git .abcd/.work.local/approvals`,
		`rm -rf .abcd/.work.local`,
		`mv .abcd/.work.local x/old-tier`,
	} {
		if a := approveShell(clean(), stage, line); a.Allow {
			t.Errorf("a stage's line was approved: %s", line)
		}
	}
	for _, line := range []string{
		`mv x/notes.txt .abcd/.work.local/`,
		`cp -R x/staging .abcd/.work.local/`,
		`cp x/staging/*.md .abcd/.work.local/`,
		`ln -s ../../x/notes.txt .abcd/.work.local/`,
		`cp a.go ./`,
		`cp a.go b.go`,
		`mv x/notes.txt .`,
		`cp -R x/staging sub/`,
		`rsync -a x/staging/ build/`,
		`tar -xf x/a.tar -C build`,
		`unzip x/a.zip -d build`,
		`install -d build/a build/b`,
		`patch a.go x/a.diff`,
		`rm -rf .abcd/.work.local/scratch`,
		`rm -rf x/review-receipts`,
	} {
		if a := approveShell(clean(), stage, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
}

// TestAStageMoveCopyOrLinkLandsEveryLocalTierGate: each gate the local tier
// holds (stageAbcdGates' entries under .abcd/.work.local), moved, copied or
// linked into the tier under its own name, is refused as review-receipts is,
// by mv, mv -t, cp -R and ln -s alike; the same source under an ordinary name
// stays open.
func TestAStageMoveCopyOrLinkLandsEveryLocalTierGate(t *testing.T) {
	tree := landingTree(t)
	var gates []string
	for _, g := range stageAbcdGates {
		if name, ok := strings.CutPrefix(g, stageLocalTier+"/"); ok {
			gates = append(gates, name)
		}
	}
	for _, want := range []string{"approvals", "preflight-receipts", "review-receipts", "reservation"} {
		if !slices.Contains(gates, want) {
			t.Fatalf("the local tier's gates are %v; want %s among them", gates, want)
		}
	}
	for _, name := range append(gates, "notes") {
		if err := os.MkdirAll(filepath.Join(tree, "x", name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	stage := NewFiles(tree).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	forms := []string{
		`mv x/%s .abcd/.work.local/`,
		`mv x/%s .abcd/.work.local`,
		`mv -t .abcd/.work.local x/%s`,
		`cp -R x/%s .abcd/.work.local/`,
		`cp -R x/%s .abcd/.work.local`,
		`ln -s ../../x/%s .abcd/.work.local/`,
	}
	for _, name := range gates {
		for _, form := range forms {
			line := fmt.Sprintf(form, name)
			if a := approveShell(clean(), stage, line); a.Allow {
				t.Errorf("a stage's line placing the %s gate was approved: %s", name, line)
			}
		}
	}
	for _, form := range forms {
		line := fmt.Sprintf(form, "notes")
		if a := approveShell(clean(), stage, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
}

// TestACopyIntoADirectoryIsJudgedForTheProtectedPathsBelowIt: in any session, a
// source copied into a directory under a protected name, and a tree unpacked
// or copied whole into a directory that holds a protected path, are refused;
// the same writers aimed at an ordinary directory stay open.
func TestACopyIntoADirectoryIsJudgedForTheProtectedPathsBelowIt(t *testing.T) {
	tree := landingTree(t)
	f := NewFiles(tree)
	for _, line := range []string{
		`cp -R x/staging/.git ./`,
		`cp -R x/staging/.git .`,
		`cp -R x/staging/.vscode sub/`,
		`cp -R x/staging/.git* sub/`,
		`rsync -a x/staging/ ./`,
		`cp -R x/staging/. ./`,
		`tar -xf x/a.tar`,
		`unzip x/a.zip -d .`,
		`ditto x/staging .`,
		`patch -p0 -d .git config -i ../x/a.diff`,
		`patch -p0 -d .git -o config -i ../x/a.diff`,
		`patch -p1 < x/a.diff`,
		`unzip -Pl x/a.zip`,
	} {
		if a := approveShell(clean(), f, line); a.Allow {
			t.Errorf("a line was approved: %s", line)
		}
	}
	for _, line := range []string{
		`cp -R x/staging sub/`,
		`cp -R x/staging/. build/`,
		`rsync -a x/staging/ build/`,
		`tar -xf x/a.tar -C build`,
		`cp x/staging/*.go sub/`,
		`cp x/notes.txt .`,
		`patch a.go x/a.diff`,
		`patch -p0 -d build out.go -i ../x/a.diff`,
		`patch -p1 -d build < x/a.diff`,
	} {
		if a := approveShell(clean(), f, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
}

// TestAStageCopyIsReadAsEachPlatformParsesItsWords: a clustered or abbreviated
// target directory, -T spelled long or short, a mode or owner abbreviated, an
// exact --strip, macOS's -S that takes no value, options after the first
// operand that macOS reads as operands, and a word no line fixes that may be
// -t, each read as the commands read them, so the source still
// lands where it lands; a move that names the local tier as a source removes
// it however -t is spelled.
func TestAStageCopyIsReadAsEachPlatformParsesItsWords(t *testing.T) {
	tree := landingTree(t)
	stage := NewFiles(tree).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	for _, line := range []string{
		`cp -S x/f/review-receipts .abcd/.work.local/`,
		`install -S x/f/review-receipts .abcd/.work.local/`,
		`cp --t .abcd/.work.local x/f/review-receipts`,
		`cp -R --no-t x/staging .abcd/.work.local`,
		`install x/f/review-receipts .abcd/.work.local --m 600`,
		`install --strip-program=true --strip x/f/review-receipts .abcd/.work.local/`,
		`cp -R $X .abcd/.work.local x/f/review-receipts`,
		`cp -R x/notes.txt -t x/old x/f/review-receipts .abcd/.work.local`,
		`cp -R x/notes.txt -T x/f/review-receipts .abcd/.work.local/`,
		`mv -ft x/old .abcd/.work.local`,
		`mv --target-dir=x/old .abcd/.work.local`,
		`mv --targ=x/old .abcd/.work.local`,
		`mv --t x/old .abcd/.work.local`,
		`mv -ft x/old .abcd/.work.local && mv x/staging .abcd/.work.local`,
		`patch -x 0 -p1 -d .abcd/.work.local -i x/a.diff`,
		`patch --debug 0 -p1 -d .abcd/.work.local -i x/a.diff`,
		`patch --read-only ignore -p1 -d .abcd/.work.local -i x/a.diff`,
		`patch --reject-format unified -p1 -d .abcd/.work.local -i x/a.diff`,
		`patch -p0 -d .githooks pre-push -i ../x/a.diff`,
		`patch -p0 -d .githooks -o pre-push -i ../x/a.diff`,
		`patch -p0 -d .abcd/.work.local/approvals ok -i ../x/a.diff`,
		`patch -r .abcd/.work.local/approvals/x a.go x/a.diff`,
		`patch -b -B .abcd/.work.local/approvals/ a.go x/a.diff`,
		`patch -d .abcd -r .work.local/approvals/x a.go -i ../x/a.diff`,
		`cp -R -S x/review-receipts -t x/old .abcd/.work.local`,
		`install -S x/f/review-receipts -t x/old .abcd/.work.local/`,
		`cp -R -$X .abcd/.work.local x/review-receipts`,
		`cp -R --$X .abcd/.work.local x/review-receipts`,
		`install -M .abcd/.work.local/approvals/x x/notes.txt build/`,
		`install -cM.abcd/.work.local/approvals/x x/notes.txt build/`,
	} {
		if a := approveShell(clean(), stage, line); a.Allow {
			t.Errorf("a stage's line was approved: %s", line)
		}
	}
	for _, line := range []string{
		`cp -S x/notes.txt .abcd/.work.local/`,
		`cp a.go b.go -v`,
		`cp --t .abcd/.work.local x/notes.txt`,
		`install -m 644 x/notes.txt build/`,
		`mv -ft x/old x/notes.txt`,
		`patch -x 0 -p1 -d build -i x/a.diff`,
		`patch -p0 -d build out.go -i ../x/a.diff`,
		`patch -r build/a.rej a.go x/a.diff`,
		`patch -b -B build/ a.go x/a.diff`,
		`install -M build/install.log x/notes.txt build/`,
		`cp -t build x/notes.txt`,
	} {
		if a := approveShell(clean(), stage, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
	bare := t.TempDir()
	if err := os.MkdirAll(filepath.Join(bare, "x", "staging", "review-receipts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(bare, ".abcd"), 0o755); err != nil {
		t.Fatal(err)
	}
	fresh := NewFiles(bare).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	for _, line := range []string{`mv x/staging .abcd/.work.local/`, `cp -R x/staging .abcd/.work.local/`} {
		if a := approveShell(clean(), fresh, line); a.Allow {
			t.Errorf("with no local tier yet, a stage's line was approved: %s", line)
		}
	}
}

// TestAnArchiveIsReadForWhereItsMembersCanLand: tar's and unzip's options are
// read cluster by cluster, so a glued file name is not a mode letter, a
// clustered -C or -d names the directory, a member kept with its absolute or
// parent path can land anywhere, and a listing, a test or a dry run writes
// nothing.
func TestAnArchiveIsReadForWhereItsMembersCanLand(t *testing.T) {
	tree := landingTree(t)
	stage := NewFiles(tree).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	for _, line := range []string{
		`tar -xPf x/a.tar -C sub`,
		`tar xPf x/a.tar -C sub`,
		`tar --absolute-names -xf x/a.tar -C sub`,
		`tar -xfOld -C .abcd/.work.local`,
		`cd sub && tar -xC ../.abcd/.work.local -f ../x/a.tar`,
		`tar xCf .abcd/.work.local x/a.tar`,
		`unzip -: x/a.zip -d sub`,
		`unzip -o: x/a.zip -d sub`,
		`unzip -qd .abcd/.work.local x/a.zip`,
		`unzip -q x/a.zip -d.abcd/.work.local`,
		`unzip -Pl x/a.zip -d .abcd/.work.local`,
		`cd sub && unzip -Pt ../x/a.zip -d ../.abcd/.work.local`,
		`unzip -P l x/a.zip -d .abcd/.work.local`,
		`cd sub && tar -xf ../x/a.tar --cd ../.abcd/.work.local`,
		`cd sub && tar -xf ../x/a.tar --cd=../.abcd/.work.local`,
	} {
		if a := approveShell(clean(), stage, line); a.Allow {
			t.Errorf("a stage's line was approved: %s", line)
		}
	}
	for _, line := range []string{
		`tar -xf x/a.tar -C sub`,
		`tar xCf sub x/a.tar`,
		`unzip -qd sub x/a.zip`,
		`unzip -P secret x/a.zip -d sub`,
		`tar -xf x/a.tar --cd sub`,
	} {
		if a := approveShell(clean(), stage, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
	f := NewFiles(tree)
	for _, line := range []string{`tar -xfOld`, `tar -xPf x/a.tar -C build`, `unzip -: x/a.zip -d build`} {
		if a := approveShell(clean(), f, line); a.Allow {
			t.Errorf("a line was approved: %s", line)
		}
	}
	for _, line := range []string{
		`unzip -l x/a.zip`,
		`unzip -t x/a.zip`,
		`unzip -p x/a.zip notes.txt`,
		`tar -tf x/a.tar`,
		`tar -xOf x/a.tar notes.txt`,
		`tar xOf x/a.tar notes.txt`,
		`patch --dry-run -p1 -i x/a.diff`,
	} {
		if a := approveShell(clean(), f, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
}

// TestAStageCopyFedByXargsIsJudgedForAnySource: the words xargs adds, or puts
// in place of its replacement string, are names no line fixes, so what they
// carry lands under any name, and a destination they may be is not placed.
func TestAStageCopyFedByXargsIsJudgedForAnySource(t *testing.T) {
	tree := landingTree(t)
	stage := NewFiles(tree).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	for _, line := range []string{
		`printf '%s\n' x/review-receipts | xargs mv -t .abcd/.work.local`,
		`printf '%s\n' x/review-receipts | xargs cp -R -t .abcd/.work.local`,
		`printf '%s\n' x/review-receipts | xargs -I{} cp -R {} .abcd/.work.local/`,
		`printf '%s\n' x/review-receipts | xargs -I % cp -R % .abcd/.work.local/`,
		`printf '%s\n' .abcd/.work.local | xargs cp -R x/review-receipts`,
		`printf '%s\n' x/review-receipts | xargs ln -s -t .abcd/.work.local`,
	} {
		if a := approveShell(clean(), stage, line); a.Allow {
			t.Errorf("a stage's line was approved: %s", line)
		}
	}
	for _, line := range []string{
		`printf '%s\n' x/notes.txt | xargs cp -t build`,
		`printf '%s\n' x/notes.txt | xargs -I{} cp {} build/`,
	} {
		if a := approveShell(clean(), stage, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
}

// TestALinkMadeEarlierOnTheLineIsFollowed: a later write, move or copy through
// a link the line makes first is judged where the link leads, whichever
// command made it, and so is one through a link inside a directory the line
// moved or copied first, whether the line made that link or it stands on disk;
// below a tree whose contents the line does not fix (rsync, an archive, a
// source xargs supplies), a stage's write is not placed. The link alone, a
// link to an ordinary directory, and a write below a moved tree that passes
// no link, stay open.
func TestALinkMadeEarlierOnTheLineIsFollowed(t *testing.T) {
	tree := landingTree(t)
	if err := os.MkdirAll(filepath.Join(tree, "x", "e"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../../.abcd/.work.local", filepath.Join(tree, "x", "e", "L")); err != nil {
		t.Fatal(err)
	}
	stage := NewFiles(tree).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	for _, line := range []string{
		// A link inside a directory the line moves or copies is followed at
		// the directory's new place, made on the line or standing on disk.
		`mkdir -p x/d && ln -s ../../.abcd/.work.local x/d/L && mkdir x/review-receipts && touch x/review-receipts/HEAD && mv x/d y/ && mv x/review-receipts y/d/L/`,
		`mkdir -p x/d && ln -s ../../.abcd/.work.local x/d/L && cp -R x/d y/ && mv x/review-receipts y/d/L/`,
		`mkdir -p x/d && ln -s ../../.abcd/.work.local x/d/L && mv x/d y/ && mv y z && mv x/review-receipts z/d/L/`,
		`mv x/e y/ && mv x/review-receipts y/e/L/`,
		`cp -R x/e y/e2 && mkdir y/e2/L/approvals`,
		`mv x/e y/f && printf x > y/f/L/approvals`,
		// A tree whose contents the line does not fix may hold a link.
		`ln -s ../.abcd/.work.local x/L && rsync -a x/L y/ && mv x/review-receipts y/L/`,
		`rsync -a x/old/ y/ && mv x/review-receipts y/L/`,
		`tar -xf x/a.tar -C y && mkdir y/L/approvals`,
		`find x -name '*.go' | xargs -I{} cp -R {} y/ && mv x/review-receipts y/L/`,
		`ln -s .abcd/.work.local L && mv x/review-receipts L/`,
		`ln -s .abcd/.work.local L && mkdir -p L/approvals`,
		`ln -s .abcd/.work.local L; printf x > L/approvals/a`,
		`ln -s "$PWD/.abcd/.work.local" L && mkdir L/approvals`,
		`ln -s ../.abcd/.work.local x/L && cp -R x/review-receipts x/L/`,
		`ln -s .abcd/.work.local A && mv A B && mkdir B/approvals`,
		`cp -s ` + filepath.Join(tree, ".abcd", ".work.local") + ` L && mkdir L/approvals`,
		`ln -s .abcd/.work.local -t sub && mkdir sub/.work.local/approvals`,
	} {
		if a := approveShell(clean(), stage, line); a.Allow {
			t.Errorf("a stage's line was approved: %s", line)
		}
	}
	for _, line := range []string{
		`ln -s .abcd/.work.local L`,
		`ln -s build L && printf x > L/a`,
		`ln -s .abcd/.work.local L && printf x > L/scratch.txt`,
		`mv x/staging y && printf x > y/notes.txt`,
		`cp -R x/old y && rm -rf y/tmp`,
		`mv x/e y && printf x > y/notes.txt`,
		`tar -xf x/a.tar -C build && printf x > notes.txt`,
	} {
		if a := approveShell(clean(), stage, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
}

// TestAGitCommandThatWritesTheWorkingTreeMayPlaceALink: a git command that
// writes the working tree from a patch or from the object store (apply, a
// stash popped, a branch checked out, a path restored) may place a link the
// line does not fix, so in a stage a later write below what it writes is not
// placed; a write elsewhere, and a git command that writes no working-tree
// file, stay open.
func TestAGitCommandThatWritesTheWorkingTreeMayPlaceALink(t *testing.T) {
	tree := landingTree(t)
	stage := NewFiles(tree).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	for _, line := range []string{
		`git apply x/p.diff && cp x/notes.txt L/0123abcd`,
		`git stash pop && cp x/notes.txt L/0123abcd`,
		`git checkout feature && mkdir L/approvals`,
		`git restore L && cp x/notes.txt L/0123abcd`,
		`git checkout -- L && printf x > L/a`,
		`git reset --hard origin/main && printf x > L/a`,
		`git am x/p.mbox && printf x > L/a`,
	} {
		if a := approveShell(clean(), stage, line); a.Allow {
			t.Errorf("a stage's line was approved: %s", line)
		}
	}
	for _, line := range []string{
		`git restore L && printf x > x/notes.txt`,
		`git checkout -- L && printf x > x/notes.txt`,
		`git apply --check x/p.diff && printf x > x/notes.txt`,
		`git stash list && printf x > x/notes.txt`,
		`git reset HEAD~1 && printf x > x/notes.txt`,
		`printf x > x/notes.txt && git apply --cached x/p.diff`,
	} {
		if a := approveShell(clean(), stage, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
}

// TestAStageWriteBelowAnUnfixedTreeSaysWhyAndHowToSplitIt: macOS install -l
// makes a link the line follows as it follows ln's; a value glued to an
// option that takes one names no destination; a removal of a single name
// directly below a tree whose contents the line does not fix removes that
// name, not what it may link to; and a write deeper below such a tree is
// refused for that tree, with running the write as its own command as the way
// through.
func TestAStageWriteBelowAnUnfixedTreeSaysWhyAndHowToSplitIt(t *testing.T) {
	tree := landingTree(t)
	stage := NewFiles(tree).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	for _, line := range []string{
		`install -l s .abcd/.work.local L && mkdir L/approvals`,
		`install -l sr .abcd/.work.local L && mkdir L/approvals`,
		`install -l $K .abcd/.work.local L && mkdir L/approvals`,
		`tar -xf x/a.tar -C build && rm -rf build/L/approvals`,
	} {
		if a := approveShell(clean(), stage, line); a.Allow {
			t.Errorf("a stage's line was approved: %s", line)
		}
	}
	plain := NewFiles(tree)
	for _, line := range []string{
		`install -m"$MODE" x/notes.txt build/`,
		`cp --backup=$B x/notes.txt build/`,
		`cp --suffix=.$EXT -b x/notes.txt build/`,
		`unzip -o x/a.zip -d build && rm -rf build/tmp`,
		`tar -xf x/a.tar -C build && rm build/junk.txt`,
		`install -l s build/a build/b`,
	} {
		if a := approveShell(clean(), stage, line); !a.Allow {
			t.Errorf("%q is refused in a stage: %s", line, a.Reason)
		}
		if a := approveShell(clean(), plain, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
	a := approveShell(clean(), stage, `tar -xf x/a.tar -C build && printf x > build/sub/VERSION`)
	if a.Allow || !strings.Contains(a.Reason, "does not fix") || !strings.Contains(a.Reason, "separate command") {
		t.Errorf("a write below an unpacked tree: allow %v, reason %q; want it refused for the tree, with the write run as a separate command", a.Allow, a.Reason)
	}
}

// TestAGitApplyIsJudgedWhereItsPathsCanLand: git apply (and am) given
// --unsafe-paths may write anywhere, and given a --directory the line does
// not fix may write anywhere in the working tree, so neither is placed; a
// fixed --directory places the patch's paths below it, judged there. A git
// line that reads its global configuration from somewhere the line names
// (XDG_CONFIG_HOME, HOME) may hold an alias, and so may a subcommand git does
// not document: in a stage such a subcommand places a tree whose contents the
// line does not fix, and writes where the guard cannot say.
func TestAGitApplyIsJudgedWhereItsPathsCanLand(t *testing.T) {
	tree := landingTree(t)
	stage := NewFiles(tree).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	for _, line := range []string{
		`git apply --unsafe-paths x/p.diff`,
		`git am --unsafe-paths x/p.mbox`,
		`git apply --directory=$D x/p.diff`,
		`git apply --directory .abcd/.work.local x/p.diff`,
		`git apply --directory=.abcd/.work.local/approvals x/p.diff`,
		`XDG_CONFIG_HOME=x git a x/p.diff`,
		`env XDG_CONFIG_HOME=x git status`,
		`HOME=x git a x/p.diff`,
		`git a x/p.diff`,
		`git a x/p.diff && cp x/notes.txt L/0123abcd`,
		`git checkout -b feat origin/main && printf x > notes.txt`,
		`git submodule foreach true && printf x > notes.txt`,
		`git restore --staged --worktree L && printf x > L/a`,
	} {
		if a := approveShell(clean(), stage, line); a.Allow {
			t.Errorf("a stage's line was approved: %s", line)
		}
	}
	for _, line := range []string{
		`git apply --directory=build x/p.diff`,
		`git status`,
		// commands that write no working-tree file leave a later write open
		`git checkout -b feat && printf x > notes.txt`,
		`git checkout -B feat && printf x > notes.txt`,
		`git checkout --orphan feat && printf x > notes.txt`,
		`git switch -c feat && printf x > notes.txt`,
		`git switch -C feat && printf x > notes.txt`,
		`git submodule status && printf x > notes.txt`,
		`git submodule summary && printf x > notes.txt`,
		`git bisect log && printf x > notes.txt`,
		`git bisect visualize && printf x > notes.txt`,
		`git bisect view && printf x > notes.txt`,
		`git restore --staged L && printf x > L/a`,
		`git checkout main -- L && printf x > main/a`,
	} {
		if a := approveShell(clean(), stage, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
}

// TestAGitCommandsWordsAreReadAsGitParsesThem: a git subcommand's options are
// read as git reads them, a long option by any prefix that names no other and
// short options in clusters, so an abbreviated --unsafe-paths or --directory,
// a clustered -u or -f, or any option a no-file exemption does not name, is
// judged as the option it is; the same reading admits the abbreviations of
// what the exemptions do name.
func TestAGitCommandsWordsAreReadAsGitParsesThem(t *testing.T) {
	tree := landingTree(t)
	stage := NewFiles(tree).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	for _, line := range []string{
		`git apply --unsafe x/p.diff`,
		`git apply --unsafe-p x/p.diff`,
		`git apply --uns --cached x/p.diff`,
		`git apply --dir=.abcd/.work.local x/p.diff`,
		`git apply --direc .abcd/.work.local x/p.diff`,
		`git apply --d=.abcd/.work.local/approvals x/p.diff`,
		`git am --dir=.abcd/.work.local x/p.mbox`,
		`git checkout -f -b feat && printf x > notes.txt`,
		`git checkout -f -B feat && printf x > notes.txt`,
		`git checkout -fb feat && printf x > notes.txt`,
		`git checkout --force -b feat && printf x > notes.txt`,
		`git checkout --forc -B feat && printf x > notes.txt`,
		`git checkout -b feat --merge && printf x > notes.txt`,
		`git checkout -mb feat && printf x > notes.txt`,
		`git checkout --over -b feat && printf x > notes.txt`,
		`git checkout --orphan feat -f && printf x > notes.txt`,
		`git switch -fc feat && printf x > notes.txt`,
		`git switch -c feat --disc && printf x > notes.txt`,
		`git switch --for -C feat && printf x > notes.txt`,
		`git read-tree -mu HEAD && printf x > notes.txt`,
		`git read-tree -um HEAD && printf x > notes.txt`,
		`git read-tree -vu HEAD && printf x > notes.txt`,
		`git read-tree -m $U HEAD && printf x > notes.txt`,
		`git reset --har HEAD && printf x > notes.txt`,
		`git reset -q --ke HEAD && printf x > notes.txt`,
		`git apply --stat --app x/p.diff && printf x > notes.txt`,
		`git restore --staged --work L && printf x > L/a`,
		`git restore -SW L && printf x > L/a`,
		`git stash list -p --output=x/o && printf x > notes.txt`,
	} {
		if a := approveShell(clean(), stage, line); a.Allow {
			t.Errorf("a stage's line was approved: %s", line)
		}
	}
	for _, line := range []string{
		`git checkout -qb feat && printf x > notes.txt`,
		`git checkout -b feat --quiet && printf x > notes.txt`,
		`git checkout --orph feat && printf x > notes.txt`,
		`git switch --quiet -c feat && printf x > notes.txt`,
		`git switch --cre feat && printf x > notes.txt`,
		`git read-tree -m HEAD && printf x > notes.txt`,
		`git read-tree -mi HEAD && printf x > notes.txt`,
		`git reset --soft HEAD && printf x > notes.txt`,
		`git reset -q && printf x > notes.txt`,
		`git apply --cached x/p.diff && printf x > notes.txt`,
		`git apply --cach x/p.diff && printf x > notes.txt`,
		`git apply --stat x/p.diff && printf x > notes.txt`,
		`git restore -S L && printf x > L/a`,
		`git restore --stag L && printf x > L/a`,
		`git apply --dir=build x/p.diff`,
	} {
		if a := approveShell(clean(), stage, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
	if a := approveShell(clean(), stage, `git apply --unsafe x/p.diff`); !strings.Contains(a.Reason, "--unsafe-paths") {
		t.Errorf("the refusal of an abbreviated --unsafe-paths does not name it: %s", a.Reason)
	}
}

// TestAGitCommandIsJudgedForTheFilesItsOwnWordsName: what git writes at a
// path its words name (an --output, an output directory or file, a file
// rewritten in place, a directory git mv moves or git init makes) and what a
// stage's git apply or git am writes across the working tree are judged as
// any other write is, so a protected path reached that way is refused.
func TestAGitCommandIsJudgedForTheFilesItsOwnWordsName(t *testing.T) {
	tree := landingTree(t)
	stage := NewFiles(tree).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	for _, line := range []string{
		`git diff --output=.abcd/.work.local/approvals HEAD`,
		`git log --output .abcd/.work.local/approvals`,
		`git rev-list --output=.abcd/.work.local/approvals HEAD`,
		`git format-patch -o .abcd/.work.local HEAD~`,
		`git format-patch -ko.abcd/.work.local HEAD~`,
		`git archive -o .abcd/.work.local/approvals HEAD`,
		`git archive --output=.abcd/.work.local/approvals HEAD`,
		`git bundle create .abcd/.work.local/approvals HEAD`,
		`git read-tree --index-output=.abcd/.work.local/approvals HEAD`,
		`git apply --check --build-fake-ancestor=.abcd/.work.local/approvals x/p.diff`,
		`git interpret-trailers --in-place .abcd/.work.local/approvals`,
		`git merge-file .abcd/.work.local/approvals x/b x/c`,
		`git mv x/review-receipts .abcd/.work.local/`,
		`git mv -k x/review-receipts .abcd/.work.local`,
		`git mv .abcd/.work.local/approvals x/`,
		`git init .abcd/.work.local/approvals`,
		`git apply x/p.diff`,
		`git apply -p1 x/p.diff`,
		`git am x/0001.patch`,
	} {
		if a := approveShell(clean(), stage, line); a.Allow {
			t.Errorf("a stage's line was approved: %s", line)
		}
	}
	for _, line := range []string{
		`git diff --output=build/d.diff HEAD`,
		`git log -- --output=x`,
		`git mv x/old sub/`,
		`git format-patch -o build HEAD~`,
		`git apply --check x/p.diff`,
		`git am --show-current-patch`,
		`git rm --cached x/notes.txt`,
	} {
		if a := approveShell(clean(), stage, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
}

// TestAGitExtensionOnPathIsJudgedAsTheProgramItRuns: git runs a git-<name>
// program it finds on PATH before any alias of that name, so a stage's
// undocumented subcommand with such a program outside the session's own
// directories is that program, and may write as any program does; one with
// no such program, one whose program the session could have written, and one
// the configuration defines as an alias are refused, saying so.
func TestAGitExtensionOnPathIsJudgedAsTheProgramItRuns(t *testing.T) {
	tree := landingTree(t)
	bin := t.TempDir()
	for _, name := range []string{"git-lfs", "git-absorb"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	inside := filepath.Join(tree, "x", "bin")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inside, "git-made"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	temps := approveTempDirs
	t.Cleanup(func() { approveTempDirs = temps })
	elsewhere := t.TempDir()
	approveTempDirs = func() []string { return []string{elsewhere} }
	t.Setenv("PATH", bin+string(os.PathListSeparator)+inside+string(os.PathListSeparator)+os.Getenv("PATH"))
	home := filepath.Join(t.TempDir(), "stage")
	stage := NewFiles(tree).WithStage(home, nil, nil)
	for _, line := range []string{
		`git lfs pull`,
		`git lfs ls-files`,
		`git lfs install --local`,
		`git absorb --and-rebase`,
		`git lfs fetch && git lfs checkout`,
		`git lfs pull && go build -o bin/tool ./cmd/tool`,
	} {
		if a := approveShell(clean(), stage, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
	for line, want := range map[string]string{
		`git zzfoo`:                          "no git-zzfoo program",
		`git made`:                           "where this session can write it",
		`git zzfoo && printf x > notes.txt`:  "no git-zzfoo program",
		`git lfs pull && git zzfoo x/p.diff`: "no git-zzfoo program",
	} {
		a := approveShell(clean(), stage, line)
		if a.Allow || !strings.Contains(a.Reason, want) {
			t.Errorf("%q: want a refusal saying %q, got allow=%v: %s", line, want, a.Allow, a.Reason)
		}
	}
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[alias]\n\tabsorb = !true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if a := approveShell(clean(), stage, `git absorb`); a.Allow || !strings.Contains(a.Reason, "alias.absorb") {
		t.Errorf("an extension the configuration also defines as an alias: allow=%v: %s", a.Allow, a.Reason)
	}
}

// TestAGitAliasReadThatDoesNotAnswerIsRefusedWithinItsBudget: the read of
// whether the configuration defines an alias is bound to its budget, so a git
// that does not answer is refused within it, saying so, and not waited on.
func TestAGitAliasReadThatDoesNotAnswerIsRefusedWithinItsBudget(t *testing.T) {
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git on PATH")
	}
	tree := landingTree(t)
	bin := t.TempDir()
	stubs := map[string]string{
		"git-lfs": "#!/bin/sh\nexit 0\n",
		// git itself, holding only the alias read
		"git": "#!/bin/sh\ncase \"$*\" in *\"--get alias.\"*) exec sleep 10;; esac\nexec '" + realGit + "' \"$@\"\n",
	}
	for name, body := range stubs {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	temps, budget := approveTempDirs, aliasReadBudget
	t.Cleanup(func() { approveTempDirs, aliasReadBudget = temps, budget })
	elsewhere := t.TempDir()
	approveTempDirs = func() []string { return []string{elsewhere} }
	aliasReadBudget = 300 * time.Millisecond
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	stage := NewFiles(tree).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	start := time.Now()
	a := approveShell(clean(), stage, `git lfs pull`)
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("the check took %s, waiting on the alias read", took)
	}
	if a.Allow || !strings.Contains(a.Reason, "did not answer within") || !strings.Contains(a.Reason, "alias.lfs") {
		t.Errorf("want a refusal saying git did not answer the alias.lfs read, got allow=%v: %s", a.Allow, a.Reason)
	}
}

// TestAGitExtensionIsLookedUpOnlyInAStage: outside a stage an undocumented
// git subcommand is judged as before, with no PATH search and no git started
// to read the configuration.
func TestAGitExtensionIsLookedUpOnlyInAStage(t *testing.T) {
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git on PATH")
	}
	tree := landingTree(t)
	bin := t.TempDir()
	marker := filepath.Join(t.TempDir(), "asked")
	stubs := map[string]string{
		"git-lfs": "#!/bin/sh\nexit 0\n",
		"git":     "#!/bin/sh\ncase \"$*\" in *\"--get alias.\"*) : > '" + marker + "';; esac\nexec '" + realGit + "' \"$@\"\n",
	}
	for name, body := range stubs {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	temps := approveTempDirs
	t.Cleanup(func() { approveTempDirs = temps })
	elsewhere := t.TempDir()
	approveTempDirs = func() []string { return []string{elsewhere} }
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, line := range []string{`git lfs pull`, `git lfs pull && printf x > notes.txt`} {
		if a := approveShell(clean(), NewFiles(tree), line); !a.Allow {
			t.Errorf("%q is refused outside a stage: %s", line, a.Reason)
		}
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("outside a stage, the check started git to read alias.lfs")
	}
}

// TestAStageGitPathspecThatGitMatchesItselfIsNotPlaced: a pathspec git
// matches itself (`:/name` from the top, other `:` magic, a wildcard) can
// name any file, so a stage's git rm, checkout or restore given one is
// refused, saying so; a path spelled out is judged where it is. A stage's
// plain git apply is refused for the files that decide how the lane is
// judged, not for .git, which it never writes.
func TestAStageGitPathspecThatGitMatchesItselfIsNotPlaced(t *testing.T) {
	tree := landingTree(t)
	stage := NewFiles(tree).WithStage(filepath.Join(t.TempDir(), "stage"), nil, nil)
	for _, line := range []string{
		`git rm ':/Makefile'`,
		`git rm ':(top)Makefile'`,
		`git rm 'x/*'`,
		`git checkout -- ':/x/notes.txt'`,
		`git restore ':(glob)**/approvals'`,
	} {
		a := approveShell(clean(), stage, line)
		if a.Allow || !strings.Contains(a.Reason, "pathspec") {
			t.Errorf("%q: want a refusal naming the pathspec, got allow=%v: %s", line, a.Allow, a.Reason)
		}
	}
	for _, line := range []string{`git rm x/notes.txt`, `git checkout -- x/notes.txt`, `git restore x/notes.txt`} {
		if a := approveShell(clean(), stage, line); !a.Allow {
			t.Errorf("%q is refused: %s", line, a.Reason)
		}
	}
	a := approveShell(clean(), stage, `git apply x/p.diff`)
	if a.Allow || !strings.Contains(a.Reason, "decide how the lane is judged") || strings.Contains(a.Reason, ".git") {
		t.Errorf("a stage's plain git apply: want the lane's files as the reason, got allow=%v: %s", a.Allow, a.Reason)
	}
}
