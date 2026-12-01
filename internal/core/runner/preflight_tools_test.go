package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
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
// what it gained, and that the way on is to check the change and start the
// drive again, which reads afresh.
func TestTheRefusalSaysWhatChangedAndHowToGoOn(t *testing.T) {
	ahead, _, env := toolsWorld(t)
	snap := snapshotTools(env, []string{"make"}, nil, nil)
	if err := os.WriteFile(filepath.Join(ahead, "jq"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := snap.Check(env)
	if err == nil {
		t.Fatal("the check passed a directory that gained a name")
	}
	for _, want := range []string{filepath.Base(ahead), "gained jq", "start the drive again"} {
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

// goRootWorld is a Go root's bin and tool directories, each holding programs.
func goRootWorld(t *testing.T) (bin, tool string) {
	t.Helper()
	root := t.TempDir()
	bin, tool = filepath.Join(root, "bin"), filepath.Join(root, "pkg", "tool", "os_arch")
	for _, dir := range []string{bin, tool} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{filepath.Join(bin, "go"), filepath.Join(bin, "gofmt"), filepath.Join(tool, "vet"), filepath.Join(tool, "compile")} {
		if err := os.WriteFile(path, []byte("tool"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return bin, tool
}

// TestAGoRootFileChangedAfterTheReadingIsRefused: each file in the Go root's
// bin and tool directories is held by content, and each directory by its names.
func TestAGoRootFileChangedAfterTheReadingIsRefused(t *testing.T) {
	for name, change := range map[string]func(bin, tool string) error{
		"vet rewritten": func(_, tool string) error {
			return os.WriteFile(filepath.Join(tool, "vet"), []byte("other"), 0o755)
		},
		"gofmt rewritten": func(bin, _ string) error {
			return os.WriteFile(filepath.Join(bin, "gofmt"), []byte("other"), 0o755)
		},
		"a tool added": func(_, tool string) error {
			return os.WriteFile(filepath.Join(tool, "asm"), []byte("tool"), 0o755)
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, env := toolsWorld(t)
			bin, tool := goRootWorld(t)
			snap := snapshotTools(env, []string{"make"}, nil, []string{bin, tool})
			if err := snap.Check(env); err != nil {
				t.Fatalf("an unchanged Go root was refused: %v", err)
			}
			if err := change(bin, tool); err != nil {
				t.Fatal(err)
			}
			var changed *ToolChangedError
			if err := snap.Check(env); !errors.As(err, &changed) || !strings.Contains(err.Error(), "Go") {
				t.Fatalf("the check passed a changed Go root: %v", err)
			}
		})
	}
}

// TestTheGoRootIsTheOneThePinnedResolverSelects: the Go root is asked of the go
// PATH finds with GOTOOLCHAIN set to the version dir's go.mod declares, as
// scripts/pinned-toolchain.sh asks it, and its bin and tool directories are
// what it names.
func TestTheGoRootIsTheOneThePinnedResolverSelects(t *testing.T) {
	_, found, env := toolsWorld(t)
	script := "#!/bin/sh\n[ \"$GOTOOLCHAIN\" = go1.31.4 ] || exit 3\nprintf '%s\\n%s\\n' /pinned/root /pinned/root/pkg/tool/os_arch\n"
	if err := os.WriteFile(filepath.Join(found, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.invalid/m\n\ngo 1.31.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", lastEnvValue(env, "PATH"))
	dirs, note := goRootDirs(context.Background(), env, dir)
	want := []string{"/pinned/root/bin", "/pinned/root/pkg/tool/os_arch"}
	if !slices.Equal(dirs, want) {
		t.Fatalf("the Go root's directories are %q (%s), want %q", dirs, note, want)
	}
}

// TestTheReadingHoldsLocale: the format check's cases start locale by name.
func TestTheReadingHoldsLocale(t *testing.T) {
	if !slices.Contains(PreflightPrograms, "locale") {
		t.Fatal("locale is not among the programs read by content")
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
