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

// TestGuardReadsARecursiveDeleteWhereTheShellDoes pins the reading against
// the shell's: a bracket expression, negated or naming a class, matches at
// least what the shell's matches, and a `..` after a symbolic link is taken
// from where the link leads, as the kernel takes it, not cut lexically.
func TestGuardReadsARecursiveDeleteWhereTheShellDoes(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"internal/a", "internal/b", "internal/.h", "deep/x", "deep/src", "src"} {
		if err := os.MkdirAll(filepath.Join(dir, p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(dir, "deep", "x"), filepath.Join(dir, "build")); err != nil {
		t.Fatal(err)
	}
	in := func(p string) DeleteTarget { return treeAt(dir, filepath.Join(dir, p)) }
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string][]DeleteTarget{
		"rm -rf internal/[!.]*":       {in("internal/.h"), in("internal/a"), in("internal/b")},
		"rm -rf internal/[^.]*":       {in("internal/.h"), in("internal/a"), in("internal/b")},
		"rm -rf internal/[[:alpha:]]": {in("internal/a"), in("internal/b")},
		"rm -rf internal/[]a]":        {in("internal/a"), in("internal/b")},
		"rm -rf build/../src":         {treeAt(dir, filepath.Join(real, "deep", "src"))},
		"rm -rf src/../internal":      {treeAt(dir, filepath.Join(real, "internal"))},
	}
	for line, want := range cases {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		if _, err := deleteRegistry(t, dir, p).Check(line); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		var asked []DeleteTarget
		for _, a := range p.asked {
			if a.Kind == DeleteTree {
				asked = append(asked, a)
			}
		}
		if !reflect.DeepEqual(asked, want) {
			t.Errorf("%q: asked %+v, want %+v", line, asked, want)
		}
	}
}

// TestGuardRefusesARecursiveDeleteAWrapperMoves: a wrapper that changes the
// directory its command runs in (env -C, sudo -D or -i, unshare -w) leaves a
// relative operand unfixed, as a cd before it does, and so does a wrapper the
// reading cannot follow; an absolute operand is still read. A pattern the
// shell may read with more than `*`, `?` and brackets is refused too.
func TestGuardRefusesARecursiveDeleteAWrapperMoves(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "internal", "a"), filepath.Join(dir, "linked")); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"env -C /elsewhere rm -rf internal",
		"env --chdir=/elsewhere rm -rf internal",
		"sudo -D /elsewhere rm -rf internal",
		"sudo -i rm -rf internal",
		"unshare -w /elsewhere rm -rf internal",
		"env -C /elsewhere find . -exec rm -rf {} +",
		"rm -rf internal/^a",
		"rm -rf internal/a*~b",
		"env -C /elsewhere sh -c 'rm -rf internal'",
		"sudo -D /x bash -c \"rm -rf internal\"",
		"unshare -w /x sh -c 'rm -rf internal'",
		"cd /x && sh -c 'rm -rf internal'",
		"env -C /x sh -c \"sh -c 'rm -rf internal'\"",
		"find . -execdir sh -c 'rm -rf internal' \\;",
		"rm -rf */../internal",
		"rm -rf linked*/../internal",
		`find . -name x -exec sh -c 'rm -rf "$1"' _ {} \;`,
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
	for _, line := range []string{"sh -c 'rm -rf internal'", "bash -c \"rm -rf internal\""} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatal(err)
		}
		if d.EntryID == treeDeleteEntryID {
			t.Errorf("%q: a shell string nothing moves is refused: %s", line, d.Message)
		}
	}
	p := &recordingProver{proof: DeleteProof{Safe: true}}
	d, err := deleteRegistry(t, dir, p).Check("env -C /elsewhere rm -rf " + filepath.Join(dir, "internal"))
	if err != nil {
		t.Fatal(err)
	}
	if d.EntryID == treeDeleteEntryID {
		t.Errorf("an absolute operand under a wrapper's directory change is refused: %s", d.Message)
	}
}

// TestGuardReadsWhatARecursiveDeleteRunsUnder pins the readings of what runs
// the rm: find's leading options, BSD's and GNU's, before its starting points
// (-f naming one), a wrapper an -exec runs the rm under, an rm behind a
// program the reading does not follow, and options a variable or substitution
// prints, which may recurse.
func TestGuardReadsWhatARecursiveDeleteRunsUnder(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"internal/a", "internal/b", "build (old)", "x~", "b1"} {
		if err := os.MkdirAll(filepath.Join(dir, p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	abs := filepath.Join(dir, "internal")
	in := func(p string) DeleteTarget { return treeAt(dir, filepath.Join(dir, p)) }
	cases := map[string][]DeleteTarget{
		"find -E " + abs + " -name x -exec rm -rf {} +": {in("internal")},
		"find -s -x internal -exec rm -rf {} +":         {in("internal")},
		"find -P -O2 internal -exec rm -rf {} +":        {in("internal")},
		"find -D tree internal -exec rm -rf {} +":       {in("internal")},
		"find -f internal -name x -exec rm -rf {} +":    {in("internal")},
		"find internal -exec sudo rm -rf {} +":          {in("internal")},
		"find internal -okdir env rm -r {} \\;":         {in("internal")},
		"caffeinate rm -rf " + abs:                      {in("internal")},
		"rm -r$(echo f) internal":                       {in("internal")},
		"rm $FLAGS internal":                            {in("internal")},
		"rm -rf \"build (old)\"":                        {in("build (old)")},
		"rm -rf x~":                                     {in("x~")},
		"git rm -r --cached internal":                   nil,
		"echo rm -rf internal":                          nil,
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
		if !reflect.DeepEqual(asked, want) {
			t.Errorf("%q: asked %+v, want %+v", line, asked, want)
		}
		if d.EntryID == treeDeleteEntryID {
			t.Errorf("%q: refused: %s", line, d.Message)
		}
	}
	for line, says := range map[string]string{
		"find -Q internal -exec rm -rf {} +":        "-Q",
		"find internal -exec env -C /x rm -rf {} +": "-exec",
		"find internal -exec busybox rm -rf {} +":   "-exec",
		"caffeinate rm -rf internal":                "caffeinate",
		"gtimeout 5 rm -rf internal":                "gtimeout",
		"arch -x86_64 rm -rf internal":              "arch",
		"doas rm -rf internal":                      "doas",
		"env -C /x sh -c 'rm -rf internal'":         "-C",
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q", line, d.Verdict, d.EntryID, treeDeleteEntryID)
			continue
		}
		if !strings.Contains(d.Message, says) || strings.Contains(d.Message, "the line changes directory") {
			t.Errorf("%q: the refusal does not name %q as its reason: %s", line, says, d.Message)
		}
	}
}

// TestGuardCapsARecursiveDeletesPatternByItsMatches: a pattern in a folder
// holding more entries than the cap is read while its matches stay under it,
// and refused once they do not.
func TestGuardCapsARecursiveDeletesPatternByItsMatches(t *testing.T) {
	was := maxTreeEntries
	t.Cleanup(func() { maxTreeEntries = was })
	maxTreeEntries = 3
	dir := t.TempDir()
	for _, p := range []string{"a1", "a2", "a3", "a4", "a5", "b1"} {
		if err := os.MkdirAll(filepath.Join(dir, p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	p := &recordingProver{proof: DeleteProof{Safe: true}}
	if _, err := deleteRegistry(t, dir, p).Check("rm -rf b*"); err != nil {
		t.Fatal(err)
	}
	if want := []DeleteTarget{treeAt(dir, filepath.Join(dir, "b1"))}; !reflect.DeepEqual(p.asked, want) {
		t.Errorf("asked %+v, want %+v", p.asked, want)
	}
	d, err := deleteRegistry(t, dir, &recordingProver{proof: DeleteProof{Safe: true}}).Check("rm -rf a*")
	if err != nil {
		t.Fatal(err)
	}
	if d.EntryID != treeDeleteEntryID {
		t.Errorf("a pattern matching more entries than the cap is not refused: %q", d.Verdict)
	}
}

// TestGuardReadsAFindsStartsAndExecAsFindDoes pins the rest of a find's
// reading: `--` ends its leading options, a BSD cluster ending in f names the
// next word a starting point, and a glued -f<value> is refused; an -exec
// shell string behind a wrapper holding a recursive rm, an -exec rm operand
// other than {}, a find xargs feeds and a find reading its starting points
// from a file are refused.
func TestGuardReadsAFindsStartsAndExecAsFindDoes(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	abs := filepath.Join(dir, "internal")
	in := treeAt(dir, abs)
	for line, want := range map[string][]DeleteTarget{
		"find -- " + abs + " -exec rm -rf {} +":       {in},
		"find -xf " + abs + " -exec rm -rf {} +":      {in},
		"find -s -f " + abs + " -exec rm -rf {} +":    {in},
		"find internal -exec rm -rf -- {} +":          {in},
		"find internal -exec git rm -r --cached {} +": nil,
		`find internal -exec echo rm -rf {} \;`:       nil,
		`find internal -exec env git rm -r {} +`:      nil,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if !reflect.DeepEqual(p.asked, want) {
			t.Errorf("%q: asked %+v, want %+v", line, p.asked, want)
		}
		if d.EntryID == treeDeleteEntryID {
			t.Errorf("%q: refused: %s", line, d.Message)
		}
	}
	for line, says := range map[string]string{
		"find -fx " + abs + " -exec rm -rf {} +":                         "-fx",
		"find -f" + abs + " -exec rm -rf {} +":                           "-f",
		`find internal -exec env sh -c 'rm -rf "$1"' _ {} \;`:            "shell string",
		`find internal -exec sudo sh -c 'rm -rf "$1"' _ {} \;`:           "shell string",
		`find internal -exec /usr/bin/env bash -c 'rm -rf "$1"' _ {} \;`: "shell string",
		`find . -maxdepth 0 -exec rm -rf ../internal \;`:                 "../internal",
		`find . -exec rm -rf {}/../internal \;`:                          "{}/../internal",
		`printf 'a\n' | xargs -I@ find ` + abs + `/@ -exec rm -rf {} +`:  "xargs",
		"find -files0-from list -exec rm -rf {} +":                       "-files0-from",
		`find "" -exec rm -rf {} +`:                                      "empty word",
		`find -s "" -exec rm -rf {} +`:                                   "empty word",
		`find -- "" -exec rm -rf {} +`:                                   "empty word",
		`find internal "" -exec rm -rf {} +`:                             "empty word",
		`rm -rf ""`:                                                      "empty word",
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q", line, d.Verdict, d.EntryID, treeDeleteEntryID)
			continue
		}
		if !strings.Contains(d.Message, says) {
			t.Errorf("%q: the refusal does not name %q: %s", line, says, d.Message)
		}
	}
}

// TestGuardReadsEveryClauseOfAFind pins the find reading as find parses its
// arguments: a BSD cluster ending in f with its value glued on is refused,
// every -exec clause is judged and not just the first, a clause ends at `;`
// or at a `+` straight after {}, and a clause whose command the reading does
// not follow (env -S, another find's -exec, no end) is refused.
func TestGuardReadsEveryClauseOfAFind(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	in := treeAt(dir, filepath.Join(dir, "internal"))
	for _, line := range []string{
		`find internal -exec echo {} \; -exec rm -rf {} +`,
		`find internal -depth -exec rm -rf {} +`,
		`find internal -exec rm -rf {} \; -exec echo + \;`,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if !reflect.DeepEqual(p.asked, []DeleteTarget{in}) {
			t.Errorf("%q: asked %+v, want %+v", line, p.asked, in)
		}
		if d.EntryID == treeDeleteEntryID {
			t.Errorf("%q: refused: %s", line, d.Message)
		}
	}
	for line, says := range map[string]string{
		"find -xf" + other + " -exec rm -rf {} +":                                          "-xf",
		"find -sf" + other + " -exec rm -rf {} +":                                          "-sf",
		`find internal -exec rm -rf {} + -exec rm -rf ` + other + ` \;`:                    other,
		`find internal -exec rm -rf {} + -exec env sh -c 'rm -rf "$1"' _ ` + other + ` \;`: "string",
		`find internal -exec rm -rf + ` + other + ` {} +`:                                  "other than {}",
		`find internal -exec env -S 'rm -rf' {} +`:                                         "string",
		`find internal -exec env --split-string='rm -rf' {} +`:                             "string",
		`find internal -exec find {} -exec rm -rf {} + \;`:                                 "another find",
		`find internal -exec rm -rf {}`:                                                    "to end it",
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q (asked %+v)", line, d.Verdict, d.EntryID, treeDeleteEntryID, p.asked)
			continue
		}
		if !strings.Contains(d.Message, says) {
			t.Errorf("%q: the refusal does not name %q: %s", line, says, d.Message)
		}
	}
}

// TestGuardPlacesEveryWordOfAFind pins the find reading as an allowlist: every
// bare word outside a clause is a starting point wherever it stands (as bfs
// reads it), `-` and an unopened `)` among them; a primary's values are read
// by its arity; a clause ends as the strictest of GNU, BSD and bfs ends it; a
// clause's program is read whatever wrappers or string it is handed; and a
// word the table does not place refuses, named.
func TestGuardPlacesEveryWordOfAFind(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	in := treeAt(dir, filepath.Join(dir, "internal"))
	ot := treeAt(dir, other)
	for line, want := range map[string]DeleteTarget{
		"find -maxdepth 0 " + other + " -exec rm -rf {} +":                            ot,
		"find internal -exec rm -rf {} + " + other:                                    ot,
		"find - " + other + " -exec rm -rf {} +":                                      ot,
		"find -j2 " + other + " -exec rm -rf {} +":                                    ot,
		"find -Sdfs " + other + " -exec rm -rf {} +":                                  ot,
		"find -S dfs " + other + " -exec rm -rf {} +":                                 ot,
		`find . \( -name a -o -name b \) -exec rm -rf {} +`:                           treeAt(dir, dir),
		"find -P internal -name x -exec rm -rf {} +":                                  in,
		"find internal -type d -name node_modules -prune -exec rm -rf {} +":           in,
		"find internal -mindepth 1 -maxdepth 1 -newermt 2020-01-01 -exec rm -rf {} +": in,
		"find internal ! -path '*/.git/*' -size +1M -perm -644 -exec rm -rf {} +":     in,
		"find internal -fprintf out '%p' -regextype posix-extended -exec rm -rf {} +": in,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.EntryID == treeDeleteEntryID {
			t.Errorf("%q: refused: %s", line, d.Message)
			continue
		}
		asked := false
		for _, a := range p.asked {
			asked = asked || reflect.DeepEqual(a, want)
		}
		if !asked {
			t.Errorf("%q: asked %+v, want %+v among them", line, p.asked, want)
		}
	}
	for line, says := range map[string]string{
		"find internal -fprintf -exec echo -exec rm -rf " + other + ` \;`:                other,
		"find internal -exec echo ';x' -exec rm -rf " + other + ` \;`:                    ";x",
		"find internal -exec echo {} +x -exec rm -rf " + other + " {} +":                 "+x",
		"find internal -exec env -iS 'rm -rf " + other + `' \;`:                          "string",
		"find internal -exec env --split='rm -rf " + other + `' \;`:                      "string",
		"find internal -exec tcsh -c 'rm -rf " + other + `' \;`:                          "string",
		"find internal -exec yash -c 'rm -rf " + other + `' \;`:                          "string",
		"find internal -ok rm -rf {} + " + other + ` \;`:                                 "+",
		"printf '%s\\n' " + other + ` | find internal -maxdepth 0 -exec xargs rm -rf \;`: "xargs",
		"find ')' " + other + " -exec rm -rf {} +":                                       ")",
		"find a ')' " + other + " -exec rm -rf {} +":                                     ")",
		"find internal -bogus -exec rm -rf {} +":                                         "-bogus",
		"find internal -O -exec rm -rf {} +":                                             "-O",
		"find internal -j -exec rm -rf {} +":                                             "-j",
		`find internal -exec $RM -rf {} +`:                                               "-exec",
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q (asked %+v)", line, d.Verdict, d.EntryID, treeDeleteEntryID, p.asked)
			continue
		}
		if !strings.Contains(d.Message, says) {
			t.Errorf("%q: the refusal does not name %q: %s", line, says, d.Message)
		}
	}
	for _, line := range []string{
		"find . -name '*.tmp' -print0 | xargs -0 rm -f",
		`find . -name x -exec rm {} \;`,
		"find . -type f -exec grep -l rm {} +",
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.EntryID == treeDeleteEntryID || len(p.asked) > 0 {
			t.Errorf("%q: judged as a recursive delete (asked %+v): %s", line, p.asked, d.Message)
		}
	}
}

// TestGuardPlacesAFindsLeadingAndOptionalWords pins the rest of the table:
// BSD's -d stays a leading option, so a primary opening with f after it is
// refused as -f with a starting point glued on; a word the table does not
// place refuses a find that runs a recursive rm; a word no line fixes inside
// a clause, which may end the clause, is refused in such a find; a `,`
// before the expression is a starting point; bfs's -since family, -capable,
// -rm and -noerror are placed; and -depth and -exit take a number after them
// as their value.
func TestGuardPlacesAFindsLeadingAndOptionalWords(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	in := treeAt(dir, filepath.Join(dir, "internal"))
	for line, want := range map[string][]DeleteTarget{
		"find internal -msince 2000-01-01 -exec rm -rf {} +":           {in},
		"find internal -Bsince 2000-01-01 -since 1d -exec rm -rf {} +": {in},
		"find internal -capable -noerror -exec rm -rf {} +":            {in},
		"find internal -depth 3 -exec rm -rf {} +":                     {in},
		"find -depth 3 -exec rm -rf {} +":                              {treeAt(dir, dir)},
		"find internal -exit 3 -exec rm -rf {} +":                      {in},
		"find , " + other + " -exec rm -rf {} +":                       {treeAt(dir, filepath.Join(dir, ",")), treeAt(dir, other)},
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.EntryID == treeDeleteEntryID {
			t.Errorf("%q: refused: %s", line, d.Message)
			continue
		}
		if !reflect.DeepEqual(p.asked, want) {
			t.Errorf("%q: asked %+v, want %+v", line, p.asked, want)
		}
	}
	for line, says := range map[string]string{
		"find -d -fls " + other + " -exec rm -rf {} +":                         "-fls",
		"find -d -fprint " + other + " -exec rm -rf {} +":                      "-fprint",
		"find -d -fstype " + other + " -exec rm -rf {} +":                      "-fstype",
		"find -d -flags " + other + " -exec rm -rf {} +":                       "-flags",
		"find -E -d -flags " + other + " -exec rm -rf {} +":                    "-flags",
		`find internal -bogus 2000-01-01 -exec $RM -rf {} +`:                   "-bogus",
		`find internal -bogus -exec $RM --recursive {} +`:                      "-bogus",
		`find internal -bogus -exec $RM -R {} +`:                               "-bogus",
		`find internal -bogus -exec env -S "$C" \;`:                            "-bogus",
		`find internal -exec echo $S -exec rm -rf ` + other + ` \;`:            "no line fixes",
		`find internal -exec echo {} $P -exec rm -rf ` + other + ` {} +`:       "no line fixes",
		`find internal -exec echo $(printf ';') -exec rm -rf ` + other + ` \;`: "no line fixes",
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q (asked %+v)", line, d.Verdict, d.EntryID, treeDeleteEntryID, p.asked)
			continue
		}
		if !strings.Contains(d.Message, says) {
			t.Errorf("%q: the refusal does not name %q: %s", line, says, d.Message)
		}
	}
	for _, line := range []string{
		`find . -name x -exec echo "$x" {} \;`,
		`find . -exec grep -l "$pat" {} +`,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.EntryID == treeDeleteEntryID || len(p.asked) > 0 {
			t.Errorf("%q: judged as a recursive delete (asked %+v): %s", line, p.asked, d.Message)
		}
	}
}

// TestGuardReadsAFindsNumbersAndClausePatternsAsBfsDoes pins three readings:
// bfs's -d takes no value, so a number after it is a starting point; -exit
// takes a status of nine digits at most, a longer number being a starting
// point; and an unquoted pattern in a clause, which may match a file named `;`
// and end the clause there, is refused in a find that runs a recursive rm.
func TestGuardReadsAFindsNumbersAndClausePatternsAsBfsDoes(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	in := treeAt(dir, filepath.Join(dir, "internal"))
	for line, want := range map[string][]DeleteTarget{
		"find internal -d 3 -exec rm -rf {} +":              {in, treeAt(dir, filepath.Join(dir, "3"))},
		"find internal -exit 4294967296 -exec rm -rf {} +":  {in, treeAt(dir, filepath.Join(dir, "4294967296"))},
		"find internal -exit 255 -exec rm -rf {} +":         {in},
		`find internal -exec echo '?' \; -exec rm -rf {} +`: {in},
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.EntryID == treeDeleteEntryID {
			t.Errorf("%q: refused: %s", line, d.Message)
			continue
		}
		if !reflect.DeepEqual(p.asked, want) {
			t.Errorf("%q: asked %+v, want %+v", line, p.asked, want)
		}
	}
	for _, line := range []string{
		`find internal -exec echo ? -exec rm -rf ` + other + ` \;`,
		`find internal -exec echo [\;] -exec rm -rf ` + other + ` \;`,
		`find internal -exec echo {} * -exec rm -rf ` + other + ` {} +`,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q (asked %+v)", line, d.Verdict, d.EntryID, treeDeleteEntryID, p.asked)
			continue
		}
		if !strings.Contains(d.Message, "pattern") {
			t.Errorf("%q: the refusal does not name the pattern: %s", line, d.Message)
		}
	}
	for _, line := range []string{
		`find . -exec grep -l 'a*' {} +`,
		`find . -exec grep -l a* {} +`,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.EntryID == treeDeleteEntryID || len(p.asked) > 0 {
			t.Errorf("%q: judged as a recursive delete (asked %+v): %s", line, p.asked, d.Message)
		}
	}
}

// TestGuardRefusesAClausePatternBesideARecursiveRm pins what a pattern in a
// find's clause is, and when it refuses: a globbed word with `*`, `?` or a
// closed bracket expression, or a word with zsh's or extglob's pattern
// characters, refuses wherever the find's recursive rm stands, before the
// pattern or after it; a lone `[` or `]` (test's brackets) is no pattern.
func TestGuardRefusesAClausePatternBesideARecursiveRm(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	in := treeAt(dir, filepath.Join(dir, "internal"))
	for line, says := range map[string]string{
		`find internal -exec rm -rf {} + -exec echo ? ` + other + ` \;`:    "pattern",
		`find internal -exec echo ^x -exec rm -rf {} +`:                    "pattern",
		`find internal -exec rm -rf {} + -exec echo [\;] ` + other + ` \;`: "pattern",
		// The shell this reading follows ends the find at `(`; zsh reads
		// (\;|x) as a pattern. The clause nothing ends refuses it.
		`find internal -exec rm -rf {} + -exec echo (\;|x) ` + other + ` \;`: "to end it",
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q (asked %+v)", line, d.Verdict, d.EntryID, treeDeleteEntryID, p.asked)
			continue
		}
		if !strings.Contains(d.Message, says) {
			t.Errorf("%q: the refusal does not name %q: %s", line, says, d.Message)
		}
	}
	for _, line := range []string{
		`find . -exec grep -E 'a|b' {} \; -exec echo {} \;`,
		`find . -name '*.go' -exec sh -c 'wc -l "$1" | cat' _ {} \; -exec echo {} \;`,
		`find . -exec rm -f {} + -exec ls * \;`,
		`find . -exec echo ? \; -exec echo {} \;`,
		`find . -exec echo rm * \;`,
		`find . -exec echo "$x" \; -exec echo {} \;`,
		`find . -bogus -exec echo {} \;`,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.EntryID == treeDeleteEntryID || len(p.asked) > 0 {
			t.Errorf("%q: judged as a recursive delete (asked %+v): %s", line, p.asked, d.Message)
		}
	}
	for _, line := range []string{
		`find internal -exec [ -f {} ] \; -exec rm -rf {} +`,
		`find internal -exec rm -rf {} + -exec echo '?' \;`,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.EntryID == treeDeleteEntryID {
			t.Errorf("%q: refused: %s", line, d.Message)
			continue
		}
		if !reflect.DeepEqual(p.asked, []DeleteTarget{in}) {
			t.Errorf("%q: asked %+v, want %+v", line, p.asked, in)
		}
	}
}

// TestGuardReadsWhatAFindsWordsMayBecome pins the find reading against words
// the shell or find may turn into more: an -ok or -okdir clause ends at `;`
// alone, so options after `{} +` are its rm's; a word no line fixes or a
// pattern in a clause is refused when an rm that recurses, or a string holding
// one, follows it; a globbed value of a primary may expand into more starting
// points; -delete and bfs's -rm delete the find's starting points as an
// -exec rm -rf {} + does; and zsh's =rm is rm.
func TestGuardReadsWhatAFindsWordsMayBecome(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	in := treeAt(dir, filepath.Join(dir, "internal"))
	for line, says := range map[string]string{
		`yes | find internal -ok rm {} + -rf \;`:                          "+",
		`yes | find internal -okdir rm {} + -rf \;`:                       "+",
		`find internal -exec echo ? -?xec rm -rf {} +`:                    "pattern",
		`find internal -exec echo $(printf '%s\n' ';' -exec) rm -rf {} +`: "no line fixes",
		`find internal -exec echo $X sh -c 'rm -rf x' \;`:                 "no line fixes",
		`find internal -name *.go -exec rm -rf {} +`:                      "*.go",
		`find internal -path internal/* -delete`:                          "internal/*",
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q (asked %+v)", line, d.Verdict, d.EntryID, treeDeleteEntryID, p.asked)
			continue
		}
		if !strings.Contains(d.Message, says) {
			t.Errorf("%q: the refusal does not name %q: %s", line, says, d.Message)
		}
	}
	for line, want := range map[string][]DeleteTarget{
		`find internal -name '*.go' -exec rm -rf {} +`: {in},
		`find internal -name '*.orig' -delete`:         {in},
		`find internal -delete`:                        {in},
		`find -name '*.orig' -delete`:                  {treeAt(dir, dir)},
		`find internal -rm`:                            {in},
		`=rm -rf internal`:                             {in},
		`find internal -exec =rm -rf {} +`:             {in},
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.EntryID == treeDeleteEntryID {
			t.Errorf("%q: refused: %s", line, d.Message)
			continue
		}
		if !reflect.DeepEqual(p.asked, want) {
			t.Errorf("%q: asked %+v, want %+v", line, p.asked, want)
		}
	}
	for _, line := range []string{
		`find . -exec grep -E 'a|b' {} \; -exec echo {} \;`,
		`find . -exec echo rm * \;`,
		`find . -exec echo ? \; -exec echo {} \;`,
		`find . -exec echo $x rm -f \;`,
		`find . -name *.go -exec echo {} \;`,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.EntryID == treeDeleteEntryID || len(p.asked) > 0 {
			t.Errorf("%q: judged as a recursive delete (asked %+v): %s", line, p.asked, d.Message)
		}
	}
}

// TestGuardReadsAFindAClauseOrStringRuns pins a find that another command
// runs: a find a clause runs, a find in a string, and a find a word that may
// end a clause leaves to run, each deleting with -delete or -rm as with rm -rf, are
// refused; a find behind a program the walk does not step through is read as
// a find, and its trees proven; and
// -delete or -rm as a clause's argument, which deletes nothing unless a word
// before it in the clause may end the clause.
func TestGuardReadsAFindAClauseOrStringRuns(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	for line, says := range map[string]string{
		`find internal -exec find {} -delete \;`:                       "another find",
		`find internal -exec bfs {} -delete \;`:                        "another find",
		`find internal -exec sh -c 'bfs "$1" -rm' _ {} \;`:             "string",
		`find internal -exec find {} -rm \;`:                           "another find",
		`find internal -exec find {} -exec rm -rf {} + \;`:             "another find",
		`find internal -exec sh -c 'find "$1" -delete' _ {} \;`:        "string",
		`find internal -exec echo $X find . -delete \;`:                "no line fixes",
		`sh -c 'find internal -exec sh -c "find \$1 -delete" _ {} \;'`: "string",
		`find internal -exec echo ? -delete \;`:                        "pattern",
		`caffeinate find internal -delete`:                             "caffeinate",
		`caffeinate /usr/bin/find internal -exec rm -rf {} +`:          "caffeinate",
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q (asked %+v)", line, d.Verdict, d.EntryID, treeDeleteEntryID, p.asked)
			continue
		}
		if !strings.Contains(d.Message, says) {
			t.Errorf("%q: the refusal does not name %q: %s", line, says, d.Message)
		}
	}
	for _, line := range []string{
		`find internal -exec echo -delete \; -exec echo $X \;`,
		`find internal -exec grep -l -- -rm {} + -exec echo ? \;`,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.EntryID == treeDeleteEntryID || len(p.asked) > 0 {
			t.Errorf("%q: judged as a recursive delete (asked %+v): %s", line, p.asked, d.Message)
		}
	}
	for _, line := range []string{
		"caffeinate find " + filepath.Join(dir, "internal") + " -delete",
		`=find internal -delete`,
		`bfs internal -rm`,
		"caffeinate /usr/bin/find " + filepath.Join(dir, "internal") + " -exec rm -rf {} +",
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		if _, err := deleteRegistry(t, dir, p).Check(line); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if want := []DeleteTarget{treeAt(dir, filepath.Join(dir, "internal"))}; !reflect.DeepEqual(p.asked, want) {
			t.Errorf("%q: asked %+v, want %+v", line, p.asked, want)
		}
	}
}

// TestGuardRefusesADeletingFindThatFollowsLinks pins a find that follows
// symbolic links (-L or -follow, alone or in a cluster, or -H where a
// starting point is a link): its walk may leave the trees it starts in, so
// one that runs a recursive rm or deletes what it finds is refused; -P, the
// default, and -H over a starting point that is no link are proven as
// before, and a find that deletes nothing is not judged.
func TestGuardRefusesADeletingFindThatFollowsLinks(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("internal", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		`find -H link -delete`,
		`find -sH internal link -exec rm -rf {} +`,
		`find -L internal -exec rm -rf {} +`,
		`find internal -follow -exec rm -rf {} +`,
		`find -L internal -delete`,
		`find -xL internal -delete`,
		`find -L -P internal -delete`,
		`bfs -L internal -rm`,
		`find internal -exec sh -c 'find -L "$1" -delete' _ {} \;`,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q (asked %+v)", line, d.Verdict, d.EntryID, treeDeleteEntryID, p.asked)
		}
	}
	for line, want := range map[string][]DeleteTarget{
		`find -P internal -delete`:        {treeAt(dir, filepath.Join(dir, "internal"))},
		`find -H internal -delete`:        {treeAt(dir, filepath.Join(dir, "internal"))},
		`find -L internal -name x -print`: nil,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.EntryID == treeDeleteEntryID || !reflect.DeepEqual(p.asked, want) {
			t.Errorf("%q: asked %+v, want %+v: %s", line, p.asked, want, d.Message)
		}
	}
}

// TestGuardEndsAFindsClauseWhereAnyFindEndsIt pins the clause end the reading
// counts a find's own words from: the earliest word any of the finds ends the
// clause at, BSD's `;x` and a `+x` straight after {} among them, so a
// -delete after one is the find's own.
func TestGuardEndsAFindsClauseWhereAnyFindEndsIt(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		`command find internal -exec echo {} \;x -delete`,
		`command find internal -exec echo {} +x -delete`,
		`find internal -exec echo {} \;x -delete`,
		`find internal -execdir echo {} +x -rm`,
		`yes | command find internal -ok echo {} + -delete`,
		`yes | find internal -okdir echo {} + -rm`,
		`yes | find internal -ok rm {} + -rf \;`,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q (asked %+v)", line, d.Verdict, d.EntryID, treeDeleteEntryID, p.asked)
		}
	}
}

// TestGuardProvesWhereATrailingSlashLeads pins an operand or starting point
// ending in a slash, which every find and rm follow through a symbolic link
// at its end: the tree proven is the link's target, and an operand with no
// slash is the link itself.
func TestGuardProvesWhereATrailingSlashLeads(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"internal", "other/a"} {
		if err := os.MkdirAll(filepath.Join(dir, p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("../other", filepath.Join(dir, "internal", "link")); err != nil {
		t.Fatal(err)
	}
	target, err := filepath.EvalSymlinks(filepath.Join(dir, "other"))
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "internal", "link")
	for line, want := range map[string]string{
		`find internal/link/ -delete`:           target,
		`find internal/link/ -exec rm -rf {} +`: target,
		`rm -rf internal/link/`:                 target,
		`rm -rf internal/link/.`:                target,
		"rm -rf " + link + "/":                  target,
		`rm -rf internal/l*/`:                   target,
		`rm -rf intern*/link/`:                  target,
		`find intern*/link/ -delete`:            target,
		`rm -rf ?nternal/link/`:                 target,
		`rm -rf intern[a]l/link/`:               target,
		`rm -rf intern*/link/b`:                 filepath.Join(target, "b"),
		`rm -rf intern*/link`:                   link,
		`rm -rf internal/link`:                  link,
		`find internal/link -delete`:            link,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if got := []DeleteTarget{treeAt(dir, want)}; !reflect.DeepEqual(p.asked, got) {
			t.Errorf("%q: asked %+v, want %+v (%s)", line, p.asked, got, d.Message)
		}
	}
}

// TestGuardRefusesAWalkThroughALinkTheLineMakes pins a line that makes a link
// with ln before a delete that would walk through a link where it stands
// (-H, or a path ending in a slash): the link is not there when the line is
// judged, so where it leads is not read, and the line is refused. A delete
// that walks through no link is proven as before.
func TestGuardRefusesAWalkThroughALinkTheLineMakes(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"build", "other/a"} {
		if err := os.MkdirAll(filepath.Join(dir, p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, line := range []string{
		`ln -s ../other lnk && find -H lnk -delete`,
		`ln -s ../other lnk && rm -rf lnk/`,
		`ln -sf other lnk; find lnk/. -exec rm -rf {} +`,
		`command ln -s other lnk && rm -rf lnk/`,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID || !strings.Contains(d.Message, "ln") {
			t.Errorf("%q: verdict %q under %q, want a block under %q naming ln (asked %+v): %s", line, d.Verdict, d.EntryID, treeDeleteEntryID, p.asked, d.Message)
		}
	}
	p := &recordingProver{proof: DeleteProof{Safe: true}}
	if _, err := deleteRegistry(t, dir, p).Check(`ln -s other lnk && rm -rf build`); err != nil {
		t.Fatal(err)
	}
	if want := []DeleteTarget{treeAt(dir, filepath.Join(dir, "build"))}; !reflect.DeepEqual(p.asked, want) {
		t.Errorf("asked %+v, want %+v", p.asked, want)
	}
}

// TestGuardRefusesAPatternBeforeAPatternThatWalksThroughIt pins a path with
// a pattern in a component the walk passes through after an earlier
// pattern: which entries there are links is not read, so it is refused; a
// pattern last in the path, which the walk does not pass through, is proven
// as the folder it stands in.
func TestGuardRefusesAPatternBeforeAPatternThatWalksThroughIt(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "build", "a", "b"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{`rm -rf bu*/*/b`, `rm -rf bu*/a*/`} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID {
			t.Errorf("%q: verdict %q under %q, want a block under %q (asked %+v)", line, d.Verdict, d.EntryID, treeDeleteEntryID, p.asked)
		}
	}
	p := &recordingProver{proof: DeleteProof{Safe: true}}
	if _, err := deleteRegistry(t, dir, p).Check(`rm -rf bu*/a/*.o`); err != nil {
		t.Fatal(err)
	}
	if want := []DeleteTarget{treeAt(dir, filepath.Join(dir, "build", "a"))}; !reflect.DeepEqual(p.asked, want) {
		t.Errorf("asked %+v, want %+v", p.asked, want)
	}
}

// TestGuardRefusesADeleteAlongALinkTheLineMakes pins a line where ln makes a
// link: a delete whose path has a path ln names (its target, its
// destination, the folder it makes links in) as itself or a folder along
// it, whose path is not there yet, or whose path holds a pattern or a word
// no line fixes is refused, since the link ln makes is not there when the
// line is judged. A delete elsewhere is proven as before, and a line with
// no ln is not touched.
func TestGuardRefusesADeleteAlongALinkTheLineMakes(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"internal/y/b", "other/b", "build", "dist", "src"} {
		if err := os.MkdirAll(filepath.Join(dir, p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, line := range []string{
		`ln -s ../other internal/x && rm -rf internal/x/b`,
		`ln -s ../other internal/x && find internal/x/b -delete`,
		`ln -sfn ../other internal/y && rm -rf internal/y/b`,
		`ln -s ../other internal && rm -rf internal/other/b`,
		`ln -s -t internal ../other && rm -rf internal/other/b`,
		`ln -s ../other internal/x && rm -rf intern*/x/b`,
		`ln -s $T lnk && rm -rf build`,
		`ln -s other lnk && rm -rf gone`,
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != treeDeleteEntryID || !strings.Contains(d.Message, "ln") {
			t.Errorf("%q: verdict %q under %q, want a block under %q naming ln (asked %+v): %s", line, d.Verdict, d.EntryID, treeDeleteEntryID, p.asked, d.Message)
		}
	}
	for line, want := range map[string]string{
		`ln -s ../other lnk && rm -rf build`:     "build",
		`cp -r src/ build/ && rm -rf dist/`:      "dist",
		`ln -s ../other internal/x; rm -rf dist`: "dist",
	} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		if _, err := deleteRegistry(t, dir, p).Check(line); err != nil {
			t.Fatal(err)
		}
		if got := []DeleteTarget{treeAt(dir, filepath.Join(dir, want))}; !reflect.DeepEqual(p.asked, got) {
			t.Errorf("%q: asked %+v, want %+v", line, p.asked, got)
		}
	}
	// An operand a variable opens is not read on any line.
	p := &recordingProver{proof: DeleteProof{Safe: true}}
	d, err := deleteRegistry(t, dir, p).Check(`ln -f -- "$bin" "$next" && rm -rf -- "$tmp"`)
	if err != nil {
		t.Fatal(err)
	}
	if d.EntryID == treeDeleteEntryID || len(p.asked) > 0 {
		t.Errorf("an operand a variable opens is read beside ln (asked %+v): %s", p.asked, d.Message)
	}
}

// TestGuardNamesALinkItCannotWalkThrough pins the refusal of a path whose
// walk passes through a symbolic link that leads nowhere: it names the walk,
// with or without a slash at the end.
func TestGuardNamesALinkItCannotWalkThrough(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../missing", filepath.Join(dir, "internal", "dang")); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{`rm -rf intern*/dang/b`, `rm -rf internal/dang/`} {
		p := &recordingProver{proof: DeleteProof{Safe: true}}
		d, err := deleteRegistry(t, dir, p).Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || !strings.Contains(d.Message, "walks through a symbolic link") {
			t.Errorf("%q: verdict %q, want a block naming the link it walks through: %s", line, d.Verdict, d.Message)
		}
	}
}

// The rule sent to agents names the worktree store and whose worktrees are
// looked for.
func TestTreeDeleteLessonNamesTheWorktreeStore(t *testing.T) {
	lesson := Defaults().TreeDeleteLesson()
	for _, want := range []string{
		"abcd's worktree store or a repository's folder in it",
		"a worktree of the repository you are in or of the one the path is in",
		"for clones or for another repository's worktrees, so list what it holds first",
	} {
		if !strings.Contains(lesson, want) {
			t.Errorf("the lesson does not say %q: %s", want, lesson)
		}
	}
}
