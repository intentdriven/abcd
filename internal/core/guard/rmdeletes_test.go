package guard

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The recursive delete's proof (iss-2611281623098395): `rm -r` of tracked
// paths gets the proof a branch delete or a worktree removal gets
// (deletes.go). Each tree a recursive rm removes reaches the prover, which
// proves it holds nothing git has not committed; a tree no prover proves is
// refused, and a line whose trees cannot be read is refused too.

// treeAt is the target a recursive rm of p makes, run in dir.
func treeAt(dir, p string) DeleteTarget {
	return DeleteTarget{Kind: DeleteTree, Dir: dir, Path: p}
}

// TestGuardBlocksARecursiveDeleteNoProverProves pins the fail-closed default:
// a registry with no prover refuses every recursive rm, in each spelling of
// the recursion, under the tree delete's own id, naming the person's
// one-command way past it; an rm that does not recurse is not judged here.
func TestGuardBlocksARecursiveDeleteNoProverProves(t *testing.T) {
	r := deleteRegistry(t, t.TempDir(), nil)
	for _, line := range []string{
		"rm -r build",
		"rm -rf build",
		"rm -fr build",
		"rm -R build",
		"rm -Rf build",
		"rm --recursive build",
		"rm --recur --force build",
		"rm -r -f build",
		"rm -rfv build",
		"rm build -rf",
		"sudo rm -rf build",
		"/bin/rm -rf build",
		"sh -c 'rm -rf build'",
		"git status && rm -rf build",
		"find . -name gen -exec rm -rf {} +",
	} {
		d, err := r.Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q", line, d.Verdict, d.EntryID, treeDeleteEntryID)
			continue
		}
		if !strings.Contains(d.Message, "abcd guard allow --once") {
			t.Errorf("%q: the refusal does not name the person's allow: %s", line, d.Message)
		}
		if !d.AllowableOnce {
			t.Errorf("%q: the person's allow cannot let the refused delete through", line)
		}
	}
	for _, line := range []string{"rm -f build.txt", "rm build.txt", "rmdir build", "ls -R build", "git rm -r --cached build"} {
		d, err := r.Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.EntryID == treeDeleteEntryID {
			t.Errorf("%q: a delete that does not recurse is judged as one that does", line)
		}
	}
}

// TestGuardAsksTheProverForEveryTreeARecursiveDeleteNames pins the reading:
// each operand reaches the prover as the absolute path it names, a glob or a
// word a variable ends as each entry it can match where it stands, a find's
// -exec rm -r as the find's starting points, and an operand that opens with a
// variable is not read.
func TestGuardAsksTheProverForEveryTreeARecursiveDeleteNames(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"out1", "out2", "keep", "gen/a", "gen/b"} {
		if err := os.MkdirAll(filepath.Join(dir, p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	home, _ := os.UserHomeDir()
	in := func(p string) DeleteTarget { return treeAt(dir, filepath.Join(dir, p)) }
	cases := map[string][]DeleteTarget{
		"rm -rf build":                     {in("build")},
		"rm -rf ./build/":                  {in("build")},
		"rm -rf /srv/x build":              {treeAt(dir, "/srv/x"), in("build")},
		"rm -rf -- -odd":                   {in("-odd")},
		"rm build -r":                      {in("build")},
		"rm -rf ~/scratch/x":               {treeAt(dir, filepath.Join(home, "scratch/x"))},
		"rm -rf out*":                      {in("out1"), in("out2")},
		"rm -rf ./gen/$name":               {in("gen/a"), in("gen/b")},
		"rm -rf o$x":                       {in("out1"), in("out2")},
		"rm -rf \"out*\"":                  {in("out*")},
		"rm -rf missing/*":                 nil,
		"rm -rf \"$tmp\"":                  nil,
		"rm -rf \"$HOME/.cache/x\"":        nil,
		"rm -f a b":                        nil,
		"d=gen; rm -rf $d":                 {in("gen")},
		"find . -name x -exec rm -rf {} +": {in(".")},
		"find gen -exec rm -r {} \\;":      {in("gen")},
	}
	for line, want := range cases {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		var asked []DeleteTarget
		for _, a := range p.asked {
			if a.Kind == DeleteTree {
				asked = append(asked, a)
			}
		}
		for i := range want {
			want[i].Path = filepath.Clean(want[i].Path)
		}
		if !reflect.DeepEqual(asked, want) {
			t.Errorf("%q: asked %+v, want %+v", line, asked, want)
		}
		if d.EntryID == treeDeleteEntryID {
			t.Errorf("%q: a proven delete is refused: %s", line, d.Message)
		}
	}
}

// TestGuardRefusesARecursiveDeleteItCannotRead pins the doubts: a delete
// xargs hands its operands, a home the reading does not expand, a relative
// operand after a directory change and an option rm's reading does not know
// are refused, whatever the prover would say.
func TestGuardRefusesARecursiveDeleteItCannotRead(t *testing.T) {
	dir := t.TempDir()
	for _, line := range []string{
		"printf 'a\\n' | xargs rm -rf",
		"rm -rf ~bob/x",
		"pushd sub; rm -r -- build",
		"rm -rZ build",
		"rm --recursive --frobnicate build",
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q", line, d.Verdict, d.EntryID, treeDeleteEntryID)
		}
	}
}

// TestGuardRefusesARecursiveDeleteItsProverFindsUnsafe pins the refusal's
// text: it names the path, the check that failed and what settles it.
func TestGuardRefusesARecursiveDeleteItsProverFindsUnsafe(t *testing.T) {
	dir := t.TempDir()
	p := &recordingProver{proof: DeleteProof{Failed: "it holds 2 file(s) git has not committed", Settle: "Commit them first."}}
	d, err := deleteRegistry(t, dir, p).Check("rm -rf internal")
	if err != nil {
		t.Fatal(err)
	}
	if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
		t.Fatalf("verdict %q under %q, want a block under %q", d.Verdict, d.EntryID, treeDeleteEntryID)
	}
	for _, want := range []string{filepath.Join(dir, "internal"), "it holds 2 file(s) git has not committed", "Commit them first."} {
		if !strings.Contains(d.Message, want) {
			t.Errorf("the refusal does not say %q: %s", want, d.Message)
		}
	}
}

// TestGuardLeavesARecursiveDeleteToTheBundledDefaults: with no repository
// behind the registry there is nothing to prove a tree against, as for the
// git deletes, and the registry's own rm entries speak alone.
func TestGuardLeavesARecursiveDeleteToTheBundledDefaults(t *testing.T) {
	d, err := Defaults().Check("rm -rf build")
	if err != nil {
		t.Fatal(err)
	}
	if d.Verdict != VerdictAllow {
		t.Errorf("verdict %q under %q, want an allow", d.Verdict, d.EntryID)
	}
}
