package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/testtiming"
)

// toolsWorld is two directories on a PATH, the second holding a program named
// make, and the environment that PATH stands in.
func toolsWorld(t *testing.T) (ahead, found string, env []string) {
	t.Helper()
	ahead, found = t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(ahead, "notes"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(found, "make"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return ahead, found, []string{"HOME=/nowhere", "PATH=" + ahead + string(os.PathListSeparator) + found}
}

// TestAProgramPlacedAheadOnPATHAfterTheSnapshotIsRefused: a file named make
// that appears in a directory PATH searches before the make the snapshot found
// refuses the check, which names the directory and the program.
func TestAProgramPlacedAheadOnPATHAfterTheSnapshotIsRefused(t *testing.T) {
	ahead, _, env := toolsWorld(t)
	snap := snapshotTools(env, []string{"make"}, nil, nil)
	if err := os.WriteFile(filepath.Join(ahead, "make"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := snap.Check(env)
	var changed *ToolChangedError
	if !errors.As(err, &changed) {
		t.Fatalf("the check passed a PATH whose first directory gained make: %v", err)
	}
	if changed.Program != "make" || changed.Dir != ahead {
		t.Fatalf("the refusal names %q in %q, want make in %q", changed.Program, changed.Dir, ahead)
	}
	if msg := err.Error(); !strings.Contains(msg, "make") || !strings.Contains(msg, filepath.Base(ahead)) {
		t.Fatalf("the refusal's words do not name the program and the directory: %s", msg)
	}
}

// TestAProgramChangedInPlaceAfterTheSnapshotIsRefused: the same path holding
// other bytes, or the same bytes under another mode, refuses the check.
func TestAProgramChangedInPlaceAfterTheSnapshotIsRefused(t *testing.T) {
	for name, change := range map[string]func(path string) error{
		"content": func(path string) error { return os.WriteFile(path, []byte("#!/bin/sh\nexit 1\n"), 0o755) },
		"mode":    func(path string) error { return os.Chmod(path, 0o700) },
	} {
		t.Run(name, func(t *testing.T) {
			_, found, env := toolsWorld(t)
			snap := snapshotTools(env, []string{"make"}, nil, nil)
			if err := change(filepath.Join(found, "make")); err != nil {
				t.Fatal(err)
			}
			err := snap.Check(env)
			var changed *ToolChangedError
			if !errors.As(err, &changed) {
				t.Fatalf("the check passed a make changed in place: %v", err)
			}
			if changed.Program != "make" || changed.Dir != found {
				t.Fatalf("the refusal names %q in %q, want make in %q", changed.Program, changed.Dir, found)
			}
		})
	}
}

// TestAnUnchangedPATHPasses: nothing changed, a program PATH does not hold
// included, and the check passes.
func TestAnUnchangedPATHPasses(t *testing.T) {
	_, _, env := toolsWorld(t)
	snap := snapshotTools(env, []string{"make", "no-such-program-here"}, nil, nil)
	if err := snap.Check(env); err != nil {
		t.Fatalf("an unchanged PATH was refused: %v", err)
	}
}

// TestAPreflightPATHOtherThanTheSnapshotsIsRefused: the check reads the PATH
// it is handed, and one other than the snapshot's refuses it.
func TestAPreflightPATHOtherThanTheSnapshotsIsRefused(t *testing.T) {
	ahead, found, env := toolsWorld(t)
	snap := snapshotTools(env, []string{"make"}, nil, nil)
	other := []string{"PATH=" + found + string(os.PathListSeparator) + ahead}
	var changed *ToolChangedError
	if err := snap.Check(other); !errors.As(err, &changed) {
		t.Fatalf("the check passed a PATH other than the snapshot's: %v", err)
	}
}

// TestAProgramThatAppearsWhereNoneWasIsRefused: a program PATH did not hold at
// the snapshot that comes to stand on it refuses the check, naming where.
func TestAProgramThatAppearsWhereNoneWasIsRefused(t *testing.T) {
	ahead, _, env := toolsWorld(t)
	snap := snapshotTools(env, []string{"bash"}, nil, nil)
	if err := os.WriteFile(filepath.Join(ahead, "bash"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var changed *ToolChangedError
	if err := snap.Check(env); !errors.As(err, &changed) || changed.Dir != ahead {
		t.Fatalf("the check did not name where bash appeared: %v", err)
	}
}

// TestANameAddedBehindTheLastProgramFoundIsRefused: every directory on PATH is
// held to its names, not only those searched ahead of a program found, so a
// file placed in a directory behind all of them refuses the check, naming it.
func TestANameAddedBehindTheLastProgramFoundIsRefused(t *testing.T) {
	_, found, env := toolsWorld(t)
	behind := t.TempDir()
	env = append(env, "PATH="+found+string(os.PathListSeparator)+behind)
	snap := snapshotTools(env, []string{"make"}, nil, nil)
	if err := os.WriteFile(filepath.Join(behind, "gitleaks"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var changed *ToolChangedError
	if err := snap.Check(env); !errors.As(err, &changed) || changed.Dir != behind {
		t.Fatalf("the check did not name the directory behind the program found: %v", err)
	}
}

// TestAProgramTheGatesRunChangedInPlaceIsRefused: a program the preflight's
// scripts start by name, beyond the five every preflight starts, is held by
// content too.
func TestAProgramTheGatesRunChangedInPlaceIsRefused(t *testing.T) {
	_, found, env := toolsWorld(t)
	path := filepath.Join(found, "gitleaks")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	snap := snapshotTools(env, PreflightPrograms, nil, nil)
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var changed *ToolChangedError
	if err := snap.Check(env); !errors.As(err, &changed) || changed.Program != "gitleaks" {
		t.Fatalf("the check passed a gitleaks rewritten in place: %v", err)
	}
}

// TestTheRefusalSaysWhatChangedAndHowToGoOn: the refusal names the directory,
// what it gained, each name in quotes so that none reads as the refusal's own
// words, and that the way on is to check the change and start the drive again,
// which reads afresh.
func TestTheRefusalSaysWhatChangedAndHowToGoOn(t *testing.T) {
	ahead, _, env := toolsWorld(t)
	snap := snapshotTools(env, []string{"make"}, nil, nil)
	for _, name := range []string{"jq", "x; go\u00a0on"} {
		if err := os.WriteFile(filepath.Join(ahead, name), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	err := snap.Check(env)
	if err == nil {
		t.Fatal("the check passed a directory that gained a name")
	}
	for _, want := range []string{filepath.Base(ahead), `gained "jq", "x; go\u00a0on" since`, "start the drive again"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal lacks %q: %s", want, err)
		}
	}
}

// TestAPATHThatOnlyRepeatsADirectoryPasses: PATH is compared by the order it
// searches its directories in, so a directory put first again where it already
// was first, as a start tried again pins its programs, changes nothing.
func TestAPATHThatOnlyRepeatsADirectoryPasses(t *testing.T) {
	ahead, found, env := toolsWorld(t)
	snap := snapshotTools(env, []string{"make"}, nil, nil)
	again := []string{"PATH=" + ahead + string(os.PathListSeparator) + ahead + string(os.PathListSeparator) + found}
	if err := snap.Check(again); err != nil {
		t.Fatalf("a PATH that only repeats a directory was refused: %v", err)
	}
}

// TestTheDrivesOwnFilesBesideItsBinaryAreLeftOutOfTheReading: the drive's own
// binary, its kept copy and its staging name, which a move onto a new release
// writes, are read by neither name nor content, so the move does not refuse
// itself; anything else in that directory still is.
func TestTheDrivesOwnFilesBesideItsBinaryAreLeftOutOfTheReading(t *testing.T) {
	_, found, env := toolsWorld(t)
	bin := filepath.Join(found, "abcd")
	if err := os.WriteFile(bin, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	own := []string{bin, filepath.Join(found, ".abcd.previous"), filepath.Join(found, ".abcd.new")}
	snap := snapshotTools(env, []string{"make", "abcd"}, own, nil)
	if err := os.Rename(bin, own[1]); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{bin, own[2]} {
		if err := os.WriteFile(path, []byte("new"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := snap.Check(env); err != nil {
		t.Fatalf("the drive's own move was refused: %v", err)
	}
	if err := os.WriteFile(filepath.Join(found, "jq"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := snap.Check(env); err == nil {
		t.Fatal("a name placed beside the drive's own binary passed")
	}
}

// goRootWorld is a Go root holding programs in bin and its tool directory and
// the library source a build compiles.
func goRootWorld(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for path, body := range map[string]string{
		"bin/go": "tool", "bin/gofmt": "tool", "pkg/tool/os_arch/vet": "tool", "pkg/tool/os_arch/compile": "tool",
		"src/testing/testing.go": "package testing\n",
	} {
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// TestAGoRootFileChangedAfterTheReadingIsRefused: every regular file under the
// Go root the preflight selects is held by its path, mode and content.
func TestAGoRootFileChangedAfterTheReadingIsRefused(t *testing.T) {
	for name, change := range map[string]func(root string) error{
		"vet rewritten": func(root string) error {
			return os.WriteFile(filepath.Join(root, "pkg", "tool", "os_arch", "vet"), []byte("other"), 0o755)
		},
		"gofmt's mode": func(root string) error { return os.Chmod(filepath.Join(root, "bin", "gofmt"), 0o700) },
		"a tool added": func(root string) error {
			return os.WriteFile(filepath.Join(root, "pkg", "tool", "os_arch", "asm"), []byte("tool"), 0o755)
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, env := toolsWorld(t)
			root := goRootWorld(t)
			snap := snapshotTools(env, []string{"make"}, nil, []string{root})
			if err := snap.Check(env); err != nil {
				t.Fatalf("an unchanged Go root was refused: %v", err)
			}
			if err := change(root); err != nil {
				t.Fatal(err)
			}
			var changed *ToolChangedError
			if err := snap.Check(env); !errors.As(err, &changed) || !strings.Contains(err.Error(), "the Go toolchain at") {
				t.Fatalf("the check passed a changed Go root: %v", err)
			}
		})
	}
}

// TestAChangeToTheGoToolchainsSourceIsRefused: the library source under the
// Go root, which every build of the preflight compiles, is held by content.
func TestAChangeToTheGoToolchainsSourceIsRefused(t *testing.T) {
	_, _, env := toolsWorld(t)
	root := goRootWorld(t)
	snap := snapshotTools(env, []string{"make"}, nil, []string{root})
	if err := os.WriteFile(filepath.Join(root, "src", "testing", "testing.go"), []byte("package testing // other\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var changed *ToolChangedError
	if err := snap.Check(env); !errors.As(err, &changed) || changed.Dir != root {
		t.Fatalf("the check passed a change to the Go toolchain's source: %v", err)
	}
}

// TestALinkUnderTheGoRootIsHeldWhereverItLeads: a link under the Go root is
// held by its path and link text, whether it leads inside the root, out of it
// or nowhere, so a source file added as a link to a file elsewhere is seen.
func TestALinkUnderTheGoRootIsHeldWhereverItLeads(t *testing.T) {
	for name, change := range map[string]func(root, outside string) error{
		"a link leading out added": func(root, outside string) error {
			return os.Symlink(filepath.Join(outside, "zz.go"), filepath.Join(root, "src", "testing", "zz.go"))
		},
		"a dangling link added": func(root, outside string) error {
			return os.Symlink(filepath.Join(outside, "absent.go"), filepath.Join(root, "src", "testing", "zz.go"))
		},
		"a link leading out pointed elsewhere": func(root, outside string) error {
			link := filepath.Join(root, "src", "testing", "out.go")
			if err := os.Remove(link); err != nil {
				return err
			}
			return os.Symlink(filepath.Join(outside, "zz.go"), link)
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, env := toolsWorld(t)
			root := goRootWorld(t)
			outside := t.TempDir()
			for _, file := range []string{"zz.go", "other.go"} {
				if err := os.WriteFile(filepath.Join(outside, file), []byte("package testing\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(filepath.Join(outside, "other.go"), filepath.Join(root, "src", "testing", "out.go")); err != nil {
				t.Fatal(err)
			}
			snap := snapshotTools(env, []string{"make"}, nil, []string{root})
			if err := snap.Check(env); err != nil {
				t.Fatalf("an unchanged Go root holding a link out of it was refused: %v", err)
			}
			if err := change(root, outside); err != nil {
				t.Fatal(err)
			}
			var changed *ToolChangedError
			if err := snap.Check(env); !errors.As(err, &changed) || changed.Dir != root {
				t.Fatalf("the check passed a changed link under the Go root: %v", err)
			}
		})
	}
}

// fakeGo puts a go on PATH whose body is script, and a go.mod in a new
// directory, which it returns.
func fakeGo(t *testing.T, script, gomod string) (dir string, env []string) {
	t.Helper()
	_, found, env := toolsWorld(t)
	if err := os.WriteFile(filepath.Join(found, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	dir = t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", lastEnvValue(env, "PATH"))
	return dir, env
}

// TestAnUnpinnedRepositoryReadsTheGoRootItsGoSelects: the Go root is asked of
// the go PATH finds, in the repository, with no GOTOOLCHAIN of the drive's
// own, so a go.mod that pins no toolchain reads the root that go selects.
func TestAnUnpinnedRepositoryReadsTheGoRootItsGoSelects(t *testing.T) {
	script := "#!/bin/sh\n[ -z \"$GOTOOLCHAIN\" ] || exit 3\nprintf '%s\\n%s\\n' /local/root /local/root/pkg/tool/os_arch\n"
	dir, env := fakeGo(t, script, "module example.invalid/m\n\ngo 1.31.4\n")
	roots, note := goRootDirs(context.Background(), env, dir)
	if !slices.Equal(roots, []string{"/local/root"}) {
		t.Fatalf("the Go root read is %q (%s), want /local/root", roots, note)
	}
}

// TestTheGoRootOfTheToolchainGoModDeclaresIsReadToo: where the go PATH finds
// selects another toolchain than the one go.mod declares, as a newer local go
// does, the root that declared toolchain names is read as well, since a
// Makefile may pin it for the preflight's own steps.
func TestTheGoRootOfTheToolchainGoModDeclaresIsReadToo(t *testing.T) {
	script := "#!/bin/sh\nif [ \"$GOTOOLCHAIN\" = go1.31.4 ]; then printf '%s\\n%s\\n' /declared/root /declared/root/pkg/tool/os_arch; else printf '%s\\n%s\\n' /local/root /local/root/pkg/tool/os_arch; fi\n"
	dir, env := fakeGo(t, script, "module example.invalid/m\n\ngo 1.31.4\n")
	roots, note := goRootDirs(context.Background(), env, dir)
	if !slices.Equal(roots, []string{"/local/root", "/declared/root"}) {
		t.Fatalf("the Go roots read are %q (%s), want the local one and the declared one", roots, note)
	}
}

// TestBothTheToolchainLineAndTheGoLineAreRead: a go.mod with a toolchain line
// and a go line naming another full release has the root of each read, since
// Go's own switch takes the first and a Makefile may pin the second.
func TestBothTheToolchainLineAndTheGoLineAreRead(t *testing.T) {
	script := "#!/bin/sh\ncase \"$GOTOOLCHAIN\" in go1.32.1) r=/declared/root;; go1.31.4) r=/go/line/root;; *) r=/local/root;; esac\nprintf '%s\\n%s\\n' $r $r/pkg/tool/os_arch\n"
	dir, env := fakeGo(t, script, "module example.invalid/m\n\ngo 1.31.4\n\ntoolchain go1.32.1\n")
	roots, note := goRootDirs(context.Background(), env, dir)
	if !slices.Equal(roots, []string{"/local/root", "/declared/root", "/go/line/root"}) {
		t.Fatalf("the Go roots read are %q (%s), want the local one, the toolchain line's and the go line's", roots, note)
	}
}

// TestAToolchainLineThatIsNotAPlainReleaseIsSaid: a toolchain line naming
// something other than a plain release is not asked for, and is said.
func TestAToolchainLineThatIsNotAPlainReleaseIsSaid(t *testing.T) {
	script := "#!/bin/sh\nprintf '%s\\n%s\\n' /local/root /local/root/pkg/tool/os_arch\n"
	dir, env := fakeGo(t, script, "module example.invalid/m\n\ngo 1.31.4\n\ntoolchain go1.32rc1\n")
	if _, note := goRootDirs(context.Background(), env, dir); !strings.Contains(note, "go1.32rc1") {
		t.Fatalf("a toolchain line that is not a plain release is not said: %q", note)
	}
}

// TestADeclaredToolchainThatCannotBeFetchedLeavesTheFirstRootAndSaysWhy: an
// ask for the declared toolchain that fails, as one with no network does,
// keeps the root already read and says which toolchain was not read and why.
func TestADeclaredToolchainThatCannotBeFetchedLeavesTheFirstRootAndSaysWhy(t *testing.T) {
	script := "#!/bin/sh\n[ \"$GOTOOLCHAIN\" = go1.31.4 ] && exit 1\nprintf '%s\\n%s\\n' /local/root /local/root/pkg/tool/os_arch\n"
	dir, env := fakeGo(t, script, "module example.invalid/m\n\ngo 1.31.4\n")
	roots, note := goRootDirs(context.Background(), env, dir)
	if !slices.Equal(roots, []string{"/local/root"}) || !strings.Contains(note, "go1.31.4") || !strings.Contains(note, "could not be resolved") {
		t.Fatalf("a failed ask for the declared toolchain reads %q and says %q", roots, note)
	}
}

// TestADeclaredToolchainAskEndsWithTheDrivesContext: an ask for the declared
// toolchain that does not answer, as a slow fetch does, ends with the drive's
// context, keeping the root already read and saying it was ended.
func TestADeclaredToolchainAskEndsWithTheDrivesContext(t *testing.T) {
	// The declared ask stalls for stall, the work the drive's context cuts short;
	// sleep is named by path, since the ask's PATH holds only the test's go.
	const stall = 30 * time.Second
	asked := filepath.Join(t.TempDir(), "asked")
	script := "#!/bin/sh\n[ \"$GOTOOLCHAIN\" = go1.31.4 ] && : > '" + asked + "' && exec /bin/sleep 30\nprintf '%s\\n%s\\n' /local/root /local/root/pkg/tool/os_arch\n"
	dir, env := fakeGo(t, script, "module example.invalid/m\n\ngo 1.31.4\n")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		testtiming.Await(t, 10*time.Millisecond, func() bool { _, err := os.Stat(asked); return err == nil })
		cancel()
	}()
	began := time.Now()
	roots, note := goRootDirs(ctx, env, dir)
	if err := testtiming.CutShort.Check("the declared toolchain's ask the drive's context ended", time.Since(began), stall); err != nil {
		t.Errorf("%v; it ends with the drive's context", err)
	}
	if !slices.Equal(roots, []string{"/local/root"}) || !strings.Contains(note, "ended before it answered") {
		t.Fatalf("an ask ended by the drive's context reads %q and says %q", roots, note)
	}
}

// goCacheAndRootAnswers is the body of a go that names the Go caches a
// drive's walls ask for, and answers a GOROOT ask with root, recording in rec
// the module cache each such ask was given.
func goCacheAndRootAnswers(rec, root string) string {
	return "case \"$2\" in\nGOCACHE) printf '%s\\n' /caches/build /caches/mod /caches/path;;\n" +
		"GOROOT) printf 'mod=%s\\n' \"$GOMODCACHE\" >> '" + rec + "'; printf '%s\\n%s\\n' '" + root + "' '" + root + "/pkg/tool/os_arch';;\n*) exit 1;;\nesac"
}

// goModDir is a new directory holding a go.mod declaring a full release.
func goModDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.invalid/m\n\ngo 1.31.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// recordedModuleCaches are the module caches rec says each GOROOT ask was given.
func recordedModuleCaches(t *testing.T, rec string) []string {
	t.Helper()
	raw, err := os.ReadFile(rec)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		out = append(out, strings.TrimPrefix(line, "mod="))
	}
	return out
}

// TestNoGoToolchainIsAskedForWithTheStagesHomeAsItsModuleCache: before a
// drive's walls have named the person's Go caches, the module cache a Go ask
// would use is the stage's own home, so no Go root is asked for, and that is
// said; no ask is ever given a module cache under the stage's files.
func TestNoGoToolchainIsAskedForWithTheStagesHomeAsItsModuleCache(t *testing.T) {
	p := wallProfile(t)
	rec := filepath.Join(t.TempDir(), "rec")
	stubGo(t, 0o755, goCacheAndRootAnswers(rec, "/local/root"))
	_, note := PreflightTools(context.Background(), p, goModDir(t), nil)
	for _, mod := range recordedModuleCaches(t, rec) {
		if mod == "" || withinRoot(p.StageRoot, filepath.Clean(mod)) {
			t.Fatalf("go was asked for its root with the module cache %q, which leaves it the stage's files at %s", mod, p.StageRoot)
		}
	}
	if !strings.Contains(note, "module cache") {
		t.Fatalf("a reading taken before the module cache is named does not say so: %q", note)
	}
}

// TestTheGoToolchainIsAskedForWithThePersonsModuleCache: once the walls have
// named the person's Go caches, the Go root is asked for with that module
// cache and read.
func TestTheGoToolchainIsAskedForWithThePersonsModuleCache(t *testing.T) {
	p := wallProfile(t)
	rec := filepath.Join(t.TempDir(), "rec")
	stubGo(t, 0o755, goCacheAndRootAnswers(rec, "/local/root"))
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatal(err)
	}
	s, note := PreflightTools(context.Background(), p, goModDir(t), nil)
	if mods := recordedModuleCaches(t, rec); len(mods) == 0 || mods[0] != "/caches/mod" {
		t.Fatalf("the Go root was asked for with the module caches %q, want /caches/mod (%s)", mods, note)
	}
	if !slices.Equal(s.goRoots, []string{"/local/root"}) {
		t.Fatalf("the Go roots read are %q (%s), want /local/root", s.goRoots, note)
	}
}

// TestAGoRootUnderTheStagesFilesIsNotRead: a Go root a go names under the
// stage's own files is neither read nor held, and that is said.
func TestAGoRootUnderTheStagesFilesIsNotRead(t *testing.T) {
	p := wallProfile(t)
	rec := filepath.Join(t.TempDir(), "rec")
	root := filepath.Join(p.ShellHome, "go", "pkg", "mod", "golang.org", "toolchain@v0.0.1-go1.31.4.os-arch")
	stubGo(t, 0o755, goCacheAndRootAnswers(rec, root))
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatal(err)
	}
	s, note := PreflightTools(context.Background(), p, goModDir(t), nil)
	if len(s.goRoots) != 0 || !strings.Contains(note, "stage") {
		t.Fatalf("a Go root under the stage's files reads %q and says %q", s.goRoots, note)
	}
}

// TestARelativeOrEmptyPATHEntryIsSaid: an entry on PATH that is relative, or
// empty, is searched from wherever the preflight runs and read by nothing, so
// the reading says so.
func TestARelativeOrEmptyPATHEntryIsSaid(t *testing.T) {
	sep := string(os.PathListSeparator)
	t.Setenv("PATH", "lanebin"+sep+sep+os.Getenv("PATH"))
	_, note := PreflightTools(context.Background(), Profile{Dir: t.TempDir()}, "", nil)
	if !strings.Contains(note, "lanebin") || !strings.Contains(note, "relative or empty") {
		t.Fatalf("a relative or empty PATH entry is not said: %q", note)
	}
	if !strings.Contains(note, `"."`) {
		t.Fatalf("the empty PATH entry is not named, as \".\", beside the relative one: %q", note)
	}
}

// TestAGoRootThatCannotBeResolvedIsSaidAndRefusesNothing: a go that cannot
// name its root leaves the Go root unread, says why, and the reading still
// passes an unchanged PATH.
func TestAGoRootThatCannotBeResolvedIsSaidAndRefusesNothing(t *testing.T) {
	dir, env := fakeGo(t, "#!/bin/sh\nexit 1\n", "module example.invalid/m\n\ngo 1.31.4\n")
	roots, note := goRootDirs(context.Background(), env, dir)
	if roots != nil || !strings.Contains(note, "Go toolchain") {
		t.Fatalf("a root that cannot be resolved reads %q and says %q", roots, note)
	}
	if err := snapshotTools(env, []string{"make"}, nil, roots).Check(env); err != nil {
		t.Fatalf("an unresolved Go root refused the check: %v", err)
	}
}

// TestTheReadingHoldsLocale: the format check's cases start locale by name.
func TestTheReadingHoldsLocale(t *testing.T) {
	if !slices.Contains(PreflightPrograms, "locale") {
		t.Fatal("locale is not among the programs read by content")
	}
}

// TestTheReadingHoldsTheCCompilersAndSleep: the race stage's go starts the C
// compiler by name to build cgo, and the preflight's tests start sleep.
func TestTheReadingHoldsTheCCompilersAndSleep(t *testing.T) {
	for _, name := range []string{"cc", "clang", "gcc", "sleep"} {
		if !slices.Contains(PreflightPrograms, name) {
			t.Errorf("%s is not among the programs read by content", name)
		}
	}
}

// TestADirectoryOnPATHThatCannotBeListedIsSaid: a directory on PATH that can
// be searched but not listed holds names the reading cannot see, so the
// reading says so, as it says a Go root it could not resolve.
func TestADirectoryOnPATHThatCannotBeListedIsSaid(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a directory's mode does not bound what root lists")
	}
	unlisted := t.TempDir()
	if err := os.Chmod(unlisted, 0o311); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(unlisted, 0o755) })
	t.Setenv("PATH", unlisted+string(os.PathListSeparator)+os.Getenv("PATH"))
	if _, note := PreflightTools(context.Background(), Profile{Dir: t.TempDir()}, "", nil); !strings.Contains(note, filepath.Base(unlisted)) {
		t.Fatalf("a directory on PATH that cannot be listed is not said: %q", note)
	}
}

// TestAReadingCarriedAcrossAMoveIsComparedByItsDigest: a reading's digest
// matches an unchanged reading taken again and not one taken after a change,
// and a digest of another scheme is said to be not comparable.
func TestAReadingCarriedAcrossAMoveIsComparedByItsDigest(t *testing.T) {
	ahead, _, env := toolsWorld(t)
	snap := snapshotTools(env, []string{"make"}, nil, nil)
	carried := snap.Digest()
	if comparable, same := snapshotTools(env, []string{"make"}, nil, nil).Matches(carried); !comparable || !same {
		t.Fatalf("an unchanged reading does not match its digest (%v, %v)", comparable, same)
	}
	if err := os.WriteFile(filepath.Join(ahead, "make"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if comparable, same := snapshotTools(env, []string{"make"}, nil, nil).Matches(carried); !comparable || same {
		t.Fatalf("a changed reading matches the digest carried (%v, %v)", comparable, same)
	}
	if comparable, _ := snapshotTools(env, []string{"make", "git"}, nil, nil).Matches(carried); comparable {
		t.Fatal("a reading of other programs was compared with the digest carried")
	}
}
