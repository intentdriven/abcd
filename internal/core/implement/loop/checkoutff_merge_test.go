package loop

// checkoutff_merge_test.go holds the person's merge settings as a drive's
// fast-forward meets them: it reads and runs with the person's own git
// configuration, any branch.<default>.mergeOptions declines it, and
// merge.verifySignatures is left to git.

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestAFastForwardDeclinesWheneverTheDefaultBranchHasMergeOptions: a value of
// branch.main.mergeOptions that is not empty, whatever it holds, declines the
// fast-forward as merge-options with nothing changed, and the sentence does
// not repeat the value. The rows are every spelling an earlier reading of the
// words let through, each of which git's own merge reads differently from a
// split on white space, and two plain options.
func TestAFastForwardDeclinesWheneverTheDefaultBranchHasMergeOptions(t *testing.T) {
	for name, opts := range map[string]string{
		"a plain option":                          "--ff-only",
		"the signature option":                    "--verify-signatures",
		"a shortened option":                      "--ff-only --verify-sig",
		"a shortened option taken back":           "--verify-signatures --no-verify-sig",
		"a quoted shortened option":               "'--verify-s'",
		"a single quote":                          `--ver'ify-signatures'`,
		"a double quote":                          `--ver"ify-signatures"`,
		"a backslash":                             `--ve\rify-signatures`,
		"a later word after the paths' marker":    "--verify-signatures -- --no-verify-signatures",
		"a later word as a message":               "--verify-signatures -m --no-verify-signatures",
		"a later word as a strategy option":       "--verify-signatures -X --no-verify-signatures",
		"a later word as a branch name":           "--verify-signatures --into-name --no-verify-signatures",
		"a later word taken as a word of its own": "--verify-signatures --no-verify-signatures",
		"a vertical tab":                          "--verify-signatures -mx\v--no-verify-signatures",
		"a carriage return":                       "-mx\r--verify-signatures",
		"a line feed":                             "-mx\n--verify-signatures",
		"a tab":                                   "--ff-only\t--verify-signatures",
		"an option that stashes":                  "--autostash",
		"an option that makes a merge commit":     "--no-ff",
	} {
		t.Run(name, func(t *testing.T) {
			f := newFF(t)
			f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
			f.co.Git("config", "branch.main.mergeOptions", opts)
			if got := f.co.Git("config", "--get", "branch.main.mergeOptions"); got != strings.TrimSpace(opts) {
				t.Fatalf("the key reads back as written: %q", got)
			}
			ffDeclinedForMergeOptions(f)
		})
	}
}

// TestAFastForwardReadsThePersonsOwnConfiguration: under the environment a
// real drive sets for the commands that run a repository's hooks
// (runner.HookedEnv: the stage's home and global file), the start's
// fast-forward reads and runs with the person's own configuration, as their
// own pull does. A mergeOptions value in the person's .gitconfig in HOME, or
// in a file GIT_CONFIG_GLOBAL names, declines; merge.verifySignatures set in
// either has git refuse an unsigned tip; with neither, the checkout moves,
// and the person's core.autocrlf is applied to what the move writes.
func TestAFastForwardReadsThePersonsOwnConfiguration(t *testing.T) {
	const options = "[branch \"main\"]\n\tmergeOptions = --verify-signatures\n"
	const verify = "[merge]\n\tverifySignatures = true\n"
	t.Run("mergeOptions in HOME", func(t *testing.T) {
		f := ffBehindUnderTheDrive(t, options, false)
		ffDeclinedForMergeOptions(f)
	})
	t.Run("mergeOptions in a file GIT_CONFIG_GLOBAL names", func(t *testing.T) {
		f := ffBehindUnderTheDrive(t, options, true)
		ffDeclinedForMergeOptions(f)
	})
	t.Run("verifySignatures in HOME", func(t *testing.T) {
		f := ffBehindUnderTheDrive(t, verify, false)
		ffDeclinedForTheSignature(f)
	})
	t.Run("verifySignatures in a file GIT_CONFIG_GLOBAL names", func(t *testing.T) {
		f := ffBehindUnderTheDrive(t, verify, true)
		ffDeclinedForTheSignature(f)
	})
	t.Run("neither", func(t *testing.T) {
		f := ffBehindUnderTheDrive(t, "", false)
		f.moved(1)
	})
	t.Run("core.autocrlf in HOME", func(t *testing.T) {
		f := ffBehindUnderTheDrive(t, "[core]\n\tautocrlf = true\n", false)
		f.land(func(up *gittest.Repo) { up.Write("c.txt", "one\ntwo\n") })
		f.moved(2)
		if got := ffRead(t, filepath.Join(f.co.Root(), "c.txt")); got != "one\r\ntwo\r\n" {
			t.Fatalf("the move writes the file as the person's own merge would: %q", got)
		}
	})
}

// ffBehindUnderTheDrive is a checkout one commit behind an unsigned tip, with
// the person's global configuration holding global (in HOME's .gitconfig, or,
// with named, in a file GIT_CONFIG_GLOBAL names) and the narrowing a real
// drive sets for the commands that run a repository's hooks in force: a
// stage whose home is its own and whose global file holds an identity alone.
func ffBehindUnderTheDrive(t *testing.T, global string, named bool) *ffFix {
	t.Helper()
	f := newFF(t)
	f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", "")
	os.Unsetenv("GIT_CONFIG_GLOBAL") // put back by t.Setenv's cleanup
	if named {
		file := filepath.Join(t.TempDir(), "global.gitconfig")
		ffWriteFile(t, file, global)
		t.Setenv("GIT_CONFIG_GLOBAL", file)
	} else if global != "" {
		ffWriteFile(t, filepath.Join(home, ".gitconfig"), global)
	}
	stage := t.TempDir()
	if err := os.MkdirAll(filepath.Join(stage, "home"), 0o700); err != nil {
		t.Fatal(err)
	}
	ffWriteFile(t, filepath.Join(stage, "gitconfig"), "[user]\n\tname = Stage\n\temail = stage@example.invalid\n")
	gitutil.SetHookedEnv(runner.HookedEnv(runner.Profile{StageRoot: stage, ShellHome: filepath.Join(stage, "home"), PersonHome: home}))
	t.Cleanup(func() { gitutil.SetHookedEnv(nil) })
	return f
}

// TestAFastForwardDeclinesALaterValueOfMergeOptions: with the key given
// more than one value, the first of them empty, a later value that is not
// empty declines as merge-options with nothing changed, whether the values
// stand in one file or in two (the person's .gitconfig in HOME, then the
// repository's own, under the narrowing a real drive sets); so does a value
// in the person's file under an empty one in the repository's.
func TestAFastForwardDeclinesALaterValueOfMergeOptions(t *testing.T) {
	t.Run("in one file", func(t *testing.T) {
		f := ffBehindUnderTheDrive(t, "", false)
		f.co.Git("config", "branch.main.mergeOptions", "")
		f.co.Git("config", "--add", "branch.main.mergeOptions", "--ff-only")
		if got := f.co.Git("config", "--get-all", "branch.main.mergeOptions"); got != "--ff-only" {
			t.Fatalf("the key holds an empty value, then one: %q", got)
		}
		ffDeclinedForMergeOptions(f)
	})
	t.Run("in two files, the later set", func(t *testing.T) {
		f := ffBehindUnderTheDrive(t, "[branch \"main\"]\n\tmergeOptions =\n", false)
		f.co.Git("config", "branch.main.mergeOptions", "--ff-only")
		ffDeclinedForMergeOptions(f)
	})
	t.Run("in two files, the earlier set", func(t *testing.T) {
		f := ffBehindUnderTheDrive(t, "[branch \"main\"]\n\tmergeOptions = --ff-only\n", false)
		f.co.Git("config", "branch.main.mergeOptions", "")
		ffDeclinedForMergeOptions(f)
	})
}

// TestAFastForwardMovesWithNoMergeOptions: with the key unset, or set to an
// empty value, the checkout is fast-forwarded, and the merge's command line
// never names a signature option of its own.
func TestAFastForwardMovesWithNoMergeOptions(t *testing.T) {
	t.Run("unset", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		f.moved(1)
	})
	t.Run("empty", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		f.co.Git("config", "branch.main.mergeOptions", "")
		f.moved(1)
	})
	t.Run("the argument vector", func(t *testing.T) {
		tip := strings.Repeat("a", 40)
		argv := ffMergeArgv("main", tip)
		if slices.Contains(argv, "--verify-signatures") || !slices.Contains(argv, "branch.main.mergeOptions=") || argv[len(argv)-1] != tip {
			t.Fatalf("the merge empties the key, names no signature option and ends with the object: %q", argv)
		}
	})
}

// TestTheFastForwardKeepsTheSignatureCheckThePersonSet: with
// merge.verifySignatures true in the repository's file, an unsigned tip is
// declined by git, as the person's own merge declines it, with nothing
// changed, both outside a drive and under the narrowing a drive sets.
func TestTheFastForwardKeepsTheSignatureCheckThePersonSet(t *testing.T) {
	t.Run("outside a drive", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		f.co.Git("config", "merge.verifySignatures", "true")
		ffDeclinedForTheSignature(f)
	})
	t.Run("under a drive", func(t *testing.T) {
		f := ffBehindUnderTheDrive(t, "", false)
		f.co.Git("config", "merge.verifySignatures", "true")
		ffDeclinedForTheSignature(f)
	})
}

// ffDeclinedForMergeOptions runs the fast-forward, which must decline as
// merge-options with nothing changed and a sentence naming no option.
func ffDeclinedForMergeOptions(f *ffFix) {
	f.t.Helper()
	res := f.declined(ffMergeOptions, "")
	if strings.Contains(res.Sentence, "--") {
		f.t.Fatalf("the sentence does not repeat the setting's words: %+v", res)
	}
}

// ffDeclinedForTheSignature runs the fast-forward, which git must refuse for
// the missing signature, with nothing changed.
func ffDeclinedForTheSignature(f *ffFix) {
	f.t.Helper()
	res := f.declined(ffGitRefused, "")
	if !strings.Contains(res.Sentence, "signature") {
		f.t.Fatalf("git's own words say why: %+v", res)
	}
}

// ffWriteFile writes body to path, or fails the test.
func ffWriteFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}
