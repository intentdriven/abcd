package runner

import (
	"errors"
	"os"
	"path/filepath"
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
	snap := snapshotTools(env, []string{"make"})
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
			snap := snapshotTools(env, []string{"make"})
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
	snap := snapshotTools(env, []string{"make", "no-such-program-here"})
	if err := snap.Check(env); err != nil {
		t.Fatalf("an unchanged PATH was refused: %v", err)
	}
}

// TestAPreflightPATHOtherThanTheSnapshotsIsRefused: the check reads the PATH
// it is handed, and one other than the snapshot's refuses it.
func TestAPreflightPATHOtherThanTheSnapshotsIsRefused(t *testing.T) {
	ahead, found, env := toolsWorld(t)
	snap := snapshotTools(env, []string{"make"})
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
	snap := snapshotTools(env, []string{"bash"})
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
	snap := snapshotTools(env, []string{"make"})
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
	snap := snapshotTools(env, PreflightPrograms)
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
	snap := snapshotTools(env, []string{"make"})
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
	snap := snapshotTools(env, []string{"make"})
	again := []string{"PATH=" + ahead + string(os.PathListSeparator) + ahead + string(os.PathListSeparator) + found}
	if err := snap.Check(again); err != nil {
		t.Fatalf("a PATH that only repeats a directory was refused: %v", err)
	}
}
