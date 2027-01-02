// Package gitutil holds the shared, isolated git queries. It is
// transport-agnostic: no stdout, no os.Exit, no CLI knowledge.
//
// Every git invocation here neutralises global and system config, so a
// developer's ~/.gitconfig or ~/.gitignore can never change what abcd reports
// about a repository. IgnoreRules is the exception on purpose: it asks what the
// person's own git would commit. Queries fail open — when git is unavailable or the
// directory is not a repository, nothing is claimed rather than an error
// raised, so a convention check degrades to "cannot tell" instead of asserting
// a violation it has no evidence for.
package gitutil

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/procgroup"
)

// CheckIgnored returns the subset of repo-relative candidates that git actually
// ignores, via a single isolated `git check-ignore -z -v --stdin`. Batching
// keeps one subprocess for an arbitrary number of paths.
//
// The index is consulted (no `--no-index`), so this mirrors git's real ignore
// decision: git never ignores a tracked file, even one force-added against a
// matching pattern — reporting such a path as ignored would invert the answer
// for callers asking "is this file committed-durable?" or "must this be excluded
// from the release bundle?".
//
// A negation record (a pattern beginning `!`) un-ignores its path and so does
// not count as ignored. When git is unavailable or root is not a repository the
// result is empty (fail open).
func CheckIgnored(root string, candidates []string) map[string]struct{} {
	out := map[string]struct{}{}
	if len(candidates) == 0 {
		return out
	}
	// Route through isolatedGit so the two exec pins it forces —
	// core.hooksPath=/dev/null and core.fsmonitor=false — apply here too. This
	// probe reads the index (no --no-index), and an index refresh consults
	// core.fsmonitor; a clone's own .git/config is fully trusted by git and
	// cannot be disabled by env, so a hostile repo-local core.fsmonitor would
	// otherwise be SPAWNED against an untrusted tree (GHSA-h2gm-w3hm-8xpq).
	cmd := isolatedGit(root, "-c", "core.excludesFile=",
		"check-ignore", "-z", "-v", "--stdin")
	cmd.Stdin = strings.NewReader(strings.Join(candidates, "\x00") + "\x00")
	data, err := cmd.Output()
	if err != nil {
		// exit 1 == no candidate is ignored; anything else (git absent, not a
		// repo) is likewise reported as "nothing ignored".
		return out
	}
	fields := strings.Split(string(data), "\x00")
	if len(fields) > 0 && fields[len(fields)-1] == "" {
		fields = fields[:len(fields)-1]
	}
	// -v -z emits four fields per record: source, linenum, pattern, pathname.
	for i := 0; i+3 < len(fields); i += 4 {
		pattern := fields[i+2]
		pathname := fields[i+3]
		if strings.HasPrefix(pattern, "!") {
			continue // negation → the path is NOT ignored
		}
		out[pathname] = struct{}{}
	}
	return out
}

// IgnoreRule is the rule that makes git ignore a path: the ignore file as git
// names it, the line in it and the pattern.
type IgnoreRule struct {
	File    string
	Line    int
	Pattern string
}

// fenceIgnoreFile is what IgnoreRules answers for an ignore file that lies in
// a launch's own folder of the fence store, whose path is never shown.
const fenceIgnoreFile = "an ignore file of this lane's own git directory"

// maxIgnoreAnswer caps what IgnoreRules reads of git's answers: a few paths
// with a file and a pattern each.
const maxIgnoreAnswer = 64 << 10

// IgnoreRules answers, for each of the repo-relative paths git ignores in the
// working tree at root, the rule that decides it. A path no rule matches, and
// one a `!` pattern takes back, is absent. The paths need not exist.
//
// Unlike CheckIgnored it answers what the person's own git does, their ignore
// file included (core.excludesFile, else git's default global file), since a
// record that file matches reaches no commit either; and a git that cannot
// answer is an error, never read as nothing ignored. Like CheckIgnored it
// consults the index, so a tracked path is not ignored. Every git it starts is
// killed when ctx ends.
func IgnoreRules(ctx context.Context, root string, paths []string) (map[string]IgnoreRule, error) {
	out := map[string]IgnoreRule{}
	if len(paths) == 0 {
		return out, nil
	}
	args, err := ownExcludesFile(ctx, root)
	if err != nil {
		return nil, err
	}
	args = append(args, "check-ignore", "-z", "-v", "--stdin")
	cmd := isolatedGitContext(ctx, root, args...)
	cmd.Stdin = strings.NewReader(strings.Join(paths, "\x00") + "\x00")
	data, overflowed, err := runBoundedCmd(ctx, cmd, maxIgnoreAnswer)
	var ee *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return nil, fmt.Errorf("git check-ignore: %w", ctx.Err())
	case errors.As(err, &ee) && ee.ExitCode() == 1:
		return out, nil // no path is ignored
	case err != nil && fencedTree(root):
		return nil, errors.New("git check-ignore failed in this lane")
	case err != nil:
		return nil, fmt.Errorf("git check-ignore: %w", err)
	case overflowed:
		return nil, errors.New("git check-ignore: its answer is longer than abcd reads")
	}
	// -v -z emits four fields per record: source, linenum, pattern, pathname.
	fields := strings.Split(string(data), "\x00")
	for i := 0; i+3 < len(fields); i += 4 {
		file, pattern, path := fields[i], fields[i+2], fields[i+3]
		if strings.HasPrefix(pattern, "!") {
			continue
		}
		line, err := strconv.Atoi(fields[i+1])
		if err != nil {
			return nil, fmt.Errorf("git check-ignore: a line number that is not one: %w", err)
		}
		if filepath.IsAbs(file) && inFence(file) {
			file = fenceIgnoreFile
		}
		out[path] = IgnoreRule{File: file, Line: line, Pattern: pattern}
	}
	return out, nil
}

// ownExcludesFile is the command-line setting that gives an isolated git the
// person's core.excludesFile, which gitEnv's blanked global and system
// configuration hides: nil where it is unset, so git's default global ignore
// file still applies. It is read as AliasDefinedContext reads an alias, with
// every variable that selects another repository or injects configuration
// scrubbed; `git config --get` runs nothing. The value is handed on as the
// configuration holds it, for git to expand (`~/`, `:(optional)`): asked to
// expand it, `git config` aborts on an optional file that is not there.
func ownExcludesFile(ctx context.Context, root string) ([]string, error) {
	const verb = "git config --get core.excludesFile"
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", verb, err)
	}
	root, err := RefuseHeldLane(root, []string{"config"})
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "git", "-C", root, "config", "--get", "core.excludesFile")
	cmd.Env = ScrubbedEnv()
	cmd.WaitDelay = contextWaitDelay
	out := &capWriter{remaining: maxIgnoreAnswer}
	errOut := &capWriter{remaining: 4096}
	err = procgroup.RunToEOF(ctx, cmd, out, errOut)
	var ee *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return nil, fmt.Errorf("%s: %w", verb, ctx.Err())
	case errors.As(err, &ee) && ee.ExitCode() == 1 && len(out.buf) == 0 && len(errOut.buf) == 0:
		return nil, nil
	case err != nil && fencedTree(root):
		// Git's own words name the launch's folder.
		return nil, fmt.Errorf("%s: %w", verb, err)
	case err != nil:
		return nil, fmt.Errorf("%s: %w (stderr: %q)", verb, err, strings.TrimSpace(string(errOut.buf)))
	case out.overflowed:
		return nil, fmt.Errorf("%s: its answer is longer than abcd reads", verb)
	}
	return []string{"-c", "core.excludesFile=" + strings.TrimSuffix(string(out.buf), "\n")}, nil
}

// IsIgnored reports whether a single repo-relative path is ignored by git. It is
// CheckIgnored for the one-path case; prefer CheckIgnored when asking about
// several paths, to keep it to one subprocess.
func IsIgnored(root, path string) bool {
	_, ok := CheckIgnored(root, []string{path})[path]
	return ok
}

// IgnoredUnder lists the untracked paths git ignores beneath the repo-relative
// directory rel, in ONE isolated `git ls-files --others --ignored
// --exclude-standard --directory` call. A wholly ignored directory is reported
// once, as its own path with a trailing slash, rather than file by file, so a
// caller walking the tree can prune it without descending. Only untracked paths
// are listed: git never ignores a tracked file, so a committed file a pattern
// happens to match is not reported and stays the caller's to read. Paths are
// relative to root, slash-separated, and sorted.
//
// Like CheckIgnored it neutralises core.excludesFile, so a developer's personal
// ignore file cannot change what abcd reads, and it fails open: when git is
// unavailable or root is not a repository the result is empty and the error
// nil. Two refusals are RETURNED instead, so a caller that prunes by this list
// can say it did not rather than read the ignored tree as unpruned: the
// lazy-fetch floor's, wrapping ErrLazyFetchFloor, since below git 2.44 a
// partial clone refuses the listing (reading the ignore rules can fetch a
// skip-worktree .gitignore, iss-2610091935324732), and the look's at a lane a
// fenced launch holds (HeldLane).
func IgnoredUnder(root, rel string) ([]string, error) {
	cmd := isolatedGit(root, "-c", "core.excludesFile=",
		"ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory",
		"--", rel)
	data, err := cmd.Output()
	if err != nil {
		if errors.Is(err, ErrLazyFetchFloor) || laneRefused(err) {
			return nil, err
		}
		return nil, nil
	}
	var out []string
	for _, p := range strings.Split(string(data), "\x00") {
		if p != "" {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out, nil
}

// OwnExcludesArgs is the command-line setting that gives an isolated git the
// person's core.excludesFile (ownExcludesFile), for a listing that must answer
// what their own git does. It is nil where the setting is unset. The git it
// starts is killed when ctx ends.
func OwnExcludesArgs(ctx context.Context, root string) ([]string, error) {
	return ownExcludesFile(ctx, root)
}

// CheckIgnoredInTree is CheckIgnored's answer were the ignore files those of
// workTree: the repository's index is consulted, so a tracked path is not
// ignored, and the person's own ignore file is not read. A git that cannot
// answer is an error. Every git it starts is killed when ctx ends.
func CheckIgnoredInTree(ctx context.Context, root, workTree string, paths []string) (map[string]bool, error) {
	if len(paths) == 0 {
		return map[string]bool{}, nil
	}
	return ignoredInTree(ctx, root, paths, "-c", "core.excludesFile=", "--work-tree="+workTree, "check-ignore", "-z", "--stdin")
}

// IgnoredInTree answers which of paths git, run in the repository at root,
// would ignore were workTree its work tree: the ignore files are read there,
// while the repository's settings, its info/exclude and the person's own ignore
// file stay root's. The index is not consulted. A git that cannot answer is an
// error. Every git it starts is killed when ctx ends.
func IgnoredInTree(ctx context.Context, root, workTree string, paths []string) (map[string]bool, error) {
	if len(paths) == 0 {
		return map[string]bool{}, nil
	}
	args, err := OwnExcludesArgs(ctx, root)
	if err != nil {
		return nil, err
	}
	args = append(args, "--work-tree="+workTree, "check-ignore", "-z", "--no-index", "--stdin")
	return ignoredInTree(ctx, root, paths, args...)
}

// ignoredInTree runs the check-ignore args say over paths.
func ignoredInTree(ctx context.Context, root string, paths []string, args ...string) (map[string]bool, error) {
	out := map[string]bool{}
	cmd := isolatedGitContext(ctx, root, args...)
	cmd.Stdin = strings.NewReader(strings.Join(paths, "\x00") + "\x00")
	data, err := cmd.Output()
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee) && ee.ExitCode() == 1:
		return out, nil // no path is ignored
	case err != nil:
		return nil, fmt.Errorf("git check-ignore: %w", err)
	}
	for _, p := range strings.Split(string(data), "\x00") {
		if p != "" {
			out[p] = true
		}
	}
	return out, nil
}
