package loop

// checkoutff_merge_test.go holds the person's merge settings as a drive's
// fast-forward meets them: any branch.<default>.mergeOptions declines it,
// wherever git would read the key, and merge.verifySignatures is left to git.

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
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

// TestAFastForwardReadsMergeOptionsWhereTheMergeReadsThem: a value kept only
// in the person's global file (a file GIT_CONFIG_GLOBAL names, and the
// .gitconfig in HOME) declines as one in the repository's file does, since
// the judge reads the key in the merge's own environment.
func TestAFastForwardReadsMergeOptionsWhereTheMergeReadsThem(t *testing.T) {
	const global = "[branch \"main\"]\n\tmergeOptions = --verify-signatures\n"
	t.Run("a file GIT_CONFIG_GLOBAL names", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		file := filepath.Join(t.TempDir(), "global.gitconfig")
		ffWriteFile(t, file, global)
		t.Setenv("GIT_CONFIG_GLOBAL", file)
		t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
		ffDeclinedForMergeOptions(f)
	})
	t.Run("the .gitconfig in HOME", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		home := t.TempDir()
		ffWriteFile(t, filepath.Join(home, ".gitconfig"), global)
		t.Setenv("HOME", home)
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
		t.Setenv("GIT_CONFIG_GLOBAL", "")
		os.Unsetenv("GIT_CONFIG_GLOBAL") // put back by t.Setenv's cleanup
		t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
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
// merge.verifySignatures true in the repository's file, or in a global file
// GIT_CONFIG_GLOBAL names, an unsigned tip is declined by git, as the
// person's own merge declines it, with nothing changed.
func TestTheFastForwardKeepsTheSignatureCheckThePersonSet(t *testing.T) {
	t.Run("in the repository's file", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		f.co.Git("config", "merge.verifySignatures", "true")
		ffDeclinedForTheSignature(f)
	})
	t.Run("in a global file", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		file := filepath.Join(t.TempDir(), "global.gitconfig")
		ffWriteFile(t, file, "[merge]\n\tverifySignatures = true\n")
		t.Setenv("GIT_CONFIG_GLOBAL", file)
		t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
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
