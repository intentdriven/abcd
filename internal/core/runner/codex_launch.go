package runner

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/tools"
)

// codex_launch.go is the one launch line and environment abcd starts Codex on
// (itd-2612090324132384), for a review and for the probe alike.

// codexBinary is the program abcd looks up on PATH.
const codexBinary = "codex"

// codexVersionTimeout bounds asking Codex its version.
const codexVersionTimeout = 30 * time.Second

// codexArgs is the launch line: the request on standard input, the final
// message written to answer, and nothing that changes what the profile's
// config.toml says.
func codexArgs(work, answer, model string) []string {
	return []string{"exec", "--json", "--ephemeral", "--strict-config", "--ignore-rules",
		"-C", work, "-o", answer, "-m", model, "-"}
}

// codexLocale are the locale variables a launch carries.
var codexLocale = []string{"LANG", "LC_ALL", "LC_COLLATE", "LC_CTYPE", "LC_MESSAGES", "LC_MONETARY", "LC_NUMERIC", "LC_TIME"}

// codexZone is the zone codex is started in. It prints the time an allowance is
// there again in its own process's zone, so both sides hold to this one
// (codexResetsAt).
const codexZone = "UTC"

// codexSearchPath is list without the relative entries and without every folder
// of the repository (SearchPathOutside), so that no program out of it runs
// beside the sign-in. The repository is each of repos, the checkouts above it
// and the working trees git's link files name for it, its main checkout
// included, on the list a program is admitted against (tools.GuardForms), so
// naming one tree of it is enough. Where that list is an error (a lane a fenced
// launch holds, or a tree's .git file that cannot be read), no entry is kept.
// The list is only as complete as those link files are readable: a damaged git
// folder can name fewer trees with no error.
func codexSearchPath(list string, repos []string) string {
	for _, r := range repos {
		if r == "" {
			continue
		}
		trees, err := tools.GuardForms(r)
		if err != nil {
			return ""
		}
		for _, tree := range trees {
			list = SearchPathOutside(list, tree)
		}
	}
	kept := slices.DeleteFunc(filepath.SplitList(list), func(d string) bool { return !filepath.IsAbs(d) })
	return strings.Join(kept, string(os.PathListSeparator))
}

// codexEnv is the whole environment of a launch, built from nothing: the search
// path held outside repos, the launch's own home, the profile, a folder for
// Codex's state databases, and the person's locale. No key, token or other
// variable of the parent's passes.
func codexEnv(parent []string, searchPath, home, profile, state string, repos ...string) []string {
	var locale []string
	for _, kv := range parent {
		name, value, _ := strings.Cut(kv, "=")
		switch {
		case name == "PATH" && searchPath == "":
			searchPath = value
		case slices.Contains(codexLocale, name):
			locale = append(locale, kv)
		}
	}
	return append([]string{"PATH=" + codexSearchPath(searchPath, repos), "HOME=" + home, "CODEX_HOME=" + profile, "CODEX_SQLITE_HOME=" + state,
		"TZ=" + codexZone}, locale...)
}

// startCodex runs the admitted binary in dir with env as its whole environment
// and stdin as its input.
func startCodex(ctx context.Context, l launcher, bin string, args, env []string, dir string, stdin io.Reader, timeout time.Duration) (procResult, error) {
	l.carry = func([]string) []string { return env }
	l.stdin = stdin
	l.heedStop = true
	return l.run(ctx, Codex, bin, args, nil, dir, timeout)
}

var codexVersionLine = regexp.MustCompile(`^codex-cli (\S+)\s*$`)

// codexVersion asks the admitted binary its version, in a folder of the launch
// that is neither the profile nor the launch home, since Codex writes into its
// CODEX_HOME as it starts.
func codexVersion(ctx context.Context, l launcher, bin string, parent []string, searchPath string, d codexDirs, repos ...string) (string, error) {
	env := codexEnv(parent, searchPath, d.scratch, d.scratch, d.scratch, repos...)
	l.gateWaiting = nil
	res, err := startCodex(ctx, l, bin, []string{"--version"}, env, d.scratch, nil, codexVersionTimeout)
	m := codexVersionLine.FindSubmatch(res.stdout)
	if err != nil || m == nil {
		return "", errors.New("codex --version did not answer with a version abcd can read")
	}
	return string(m[1]), nil
}
