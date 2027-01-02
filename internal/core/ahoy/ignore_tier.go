package ahoy

// abcd's local folder, .abcd/.work.local/, stays on this machine. Whether git
// keeps it out is git's own answer, and one judgement gives it
// (judgeLocalTier): detection reports the folder where git does not, and every
// install run that gets as far as its steps puts the folder's line where git
// obeys it (stepKeepLocalTier). The line only hides, so it needs nobody's yes,
// whatever the run does with abcd's block and the question about the /.abcd/
// line.

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// LocalTierShownGapID is git not keeping abcd's local folder out.
const LocalTierShownGapID = "visibility.local_tier_shown"

// tierReadTimeout bounds the detection's git reads of the local folder
// together: the hooks detect, so none of them may wait on a git that hangs.
const tierReadTimeout = 5 * time.Second

// tierIgnored reports whether git would keep abcd's local folder out were text
// the repository's .gitignore.
func tierIgnored(ctx context.Context, cwd string, text []byte) (bool, error) {
	ignored, err := ignoredWith(ctx, cwd, text, []string{localTier})
	return ignored[localTier], err
}

// judgeLocalTier reports whether git keeps abcd's local folder out as the
// repository stands, and gives the .gitignore it judged. kept is true too where
// there is nothing to keep: a folder git does not take for a repository, a
// .abcd abcd refuses to use, or neither abcd's block nor the folder. An error
// says it cannot be told: git did not answer before ctx ended, or it failed on
// the ignore question in a repository, or the .gitignore cannot be read.
func judgeLocalTier(ctx context.Context, cwd string) (raw []byte, kept bool, err error) {
	if !tierJudged(ctx, cwd) {
		return nil, true, nil
	}
	raw, err = fsutil.ReadGuarded(filepath.Join(cwd, ".gitignore"), gitignoreMaxBytes)
	if errors.Is(err, fs.ErrNotExist) {
		raw, err = nil, nil
	}
	if err != nil {
		return nil, false, err
	}
	kept, err = tierKept(ctx, cwd, raw, tierThere(cwd))
	return raw, kept, err
}

// tierJudged reports whether the local folder is one to judge in cwd: git
// takes it for a repository and abcd uses its .abcd.
func tierJudged(ctx context.Context, cwd string) bool {
	if gitutil.RepoShapedRoot(cwd) == "" || abcdDirHazard(cwd) != "" {
		return false
	}
	// A .git that git refuses is no repository; a git that ctx ended has not
	// said, and the ignore question then returns ctx's error.
	in, gitErr := gitutil.RunCappedContext(ctx, cwd, 64, "rev-parse", "--is-inside-work-tree")
	return ctx.Err() != nil || (gitErr == nil && strings.TrimSpace(in) == "true")
}

// tierThere reports whether something stands where the local folder goes.
func tierThere(cwd string) bool {
	_, err := os.Lstat(filepath.Join(cwd, filepath.FromSlash(localTier)))
	return !errors.Is(err, fs.ErrNotExist)
}

// tierKept reports whether git keeps the local folder out under the .gitignore
// raw, or there is nothing to keep: neither abcd's block nor the folder.
func tierKept(ctx context.Context, cwd string, raw []byte, folder bool) (bool, error) {
	if _, blocks := extractGitignoreBlock(raw); blocks == 0 && !folder {
		return true, nil
	}
	return tierIgnored(ctx, cwd, raw)
}

// tierLineAdded is raw with the local folder's line where git obeys it, and
// false where git obeys it in neither place.
func tierLineAdded(ctx context.Context, cwd string, raw []byte) ([]byte, bool) {
	for _, next := range withTierLine(raw) {
		if ok, err := tierIgnored(ctx, cwd, next); err == nil && ok {
			return next, true
		}
	}
	return nil, false
}

// withTierLine is raw with the local folder's line added, in the order to try
// them: before the end of abcd's block, then after the file's last line. Each
// moves nothing and changes no line. A block that holds neither /.abcd/ nor the
// folder's line is not given it: there it would read as a block that is narrow
// on purpose, and /.abcd/ would not be written to it again.
func withTierLine(raw []byte) [][]byte {
	eol := gitignoreEOL(raw)
	line := []byte(visibilityEntries["private"][0] + eol)
	var out [][]byte
	inner, count := extractGitignoreBlock(raw)
	if count == 1 && slices.ContainsFunc(ignorePatterns(string(inner)), func(p string) bool { return isFullLine(p) || isLocalTierLine(p) }) {
		if at := bytes.Index(raw, []byte(gitignoreEnd)); at > 0 && raw[at-1] == '\n' {
			out = append(out, slices.Concat(raw[:at], line, raw[at:]))
		}
	}
	end := slices.Clone(raw)
	if len(end) > 0 && end[len(end)-1] != '\n' {
		end = append(end, eol...)
	}
	return append(out, append(end, line...))
}

// keepLocalTier puts the local folder's line where git obeys it, where git does
// not keep the folder out, and reports whether it wrote. It writes nothing where
// git cannot be asked or obeys the line in neither place; detection then reports
// the folder.
func keepLocalTier(cwd string) (wrote bool, err error) {
	ctx := context.Background()
	if _, kept, err := judgeLocalTier(ctx, cwd); kept || err != nil {
		return false, nil
	}
	path := filepath.Join(cwd, ".gitignore")
	err = withRewriteLock(path, func() error {
		raw, kept, err := judgeLocalTier(ctx, cwd)
		if kept || err != nil {
			return nil
		}
		next, ok := tierLineAdded(ctx, cwd, raw)
		if !ok {
			return nil
		}
		wrote = true
		return fsutil.WriteFileAtomicPreserveMode(path, next)
	})
	return wrote && err == nil, err
}

// detectLocalTierShown reports abcd's local folder where git does not keep it
// out, or cannot say.
func detectLocalTierShown(cwd string) []Gap {
	ctx, cancel := context.WithTimeout(context.Background(), tierReadTimeout)
	defer cancel()
	_, kept, err := judgeLocalTier(ctx, cwd)
	if kept && err == nil {
		return nil
	}
	gap := Gap{
		ID: LocalTierShownGapID, Category: ConfigChange, Scope: "repo",
		Title: "git does not keep abcd's local folder " + localTier + "/ out",
		FixHint: "Run abcd ahoy install, which puts the line " + localTier + "/ in .gitignore; where git still lists the folder, " +
			"`git check-ignore -v --no-index " + localTier + " | cat -v` names the line that decides.",
		Required: true, Resolvable: true,
	}
	listed, ok := untrackedFiles(ctx, cwd, "--exclude-standard", "--", localTier)
	switch {
	case err != nil || !ok:
		gap.Title = "git did not say whether it keeps abcd's local folder " + localTier + "/ out"
		gap.Detail = "abcd could not tell whether git ignores " + localTier + "/, which is to stay on this machine: read git status before your next git add."
		gap.FixHint = "Read git status, and check that .gitignore is a readable file that lists " + localTier + "/."
	case len(listed) > 0:
		gap.Detail = "git now lists " + countOf(len(listed), "file") + " of abcd's local folder, which is to stay on this machine: " +
			fileNames(listed, 0) + "."
	default:
		gap.Detail = "git does not ignore " + localTier + "/, abcd's local folder, which is to stay on this machine."
	}
	return []Gap{gap}
}

// stepKeepLocalTier keeps abcd's local folder out of git after the steps that
// write abcd's block and make the folder, whatever they did.
func (a *applyCtx) stepKeepLocalTier() {
	wrote, err := keepLocalTier(a.cwd)
	if err != nil {
		a.refuse("could not put the line " + localTier + "/ into .gitignore: " + errText(err) + "; git is not told to keep abcd's local folder out")
		return
	}
	if !wrote {
		return
	}
	path := filepath.Join(a.cwd, ".gitignore")
	if !slices.Contains(a.writes, receiptPath(a.cwd, path)) {
		a.note(writeGitignore, path)
	}
	a.changes = append(a.changes, "put the line "+localTier+"/ in .gitignore: git would have listed abcd's local folder")
}
