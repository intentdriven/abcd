package cli

// drain_drive_landgate.go is the start's read of the make file a drive's lanes
// will land through (iss-2612231233281485,
// dcn-2612231240371273-a-drive-refuses-its-start-only-where-the). A drive lands
// every lane through `make preflight`, and no lane may change the make files,
// so a drive over a repository that cannot hold that target pays for lanes that
// never land.

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// driveLandReadCap bounds the listing of the tree's root, and each make file
// read from it. Past it the start cannot tell, and goes on.
const driveLandReadCap = 1 << 20

// driveLandMakeFiles is the most entries under a make file's name the start
// reads. A root with more lets it go on.
const driveLandMakeFiles = 8

// A false refusal costs a person the whole drive, so each mark below lets the
// start go on.
var (
	// driveLandWord is the word preflight, anywhere, a comment included: the
	// target itself, on its own rule line or a shared one, and the person's way
	// past a wrong refusal.
	driveLandWord = regexp.MustCompile(`\bpreflight\b`)
	// driveLandElsewhere is what may bring the target in without the word:
	//
	//   - a line starting with include, -include or sinclude: the target may
	//     come from the file read in (make also takes these indented with
	//     blanks);
	//   - a rule whose target is a lone percent sign: it makes any target,
	//     preflight among them (%.o makes only its own kind);
	//   - .DEFAULT: its recipe runs for a target with no rule (.DEFAULT_GOAL is
	//     another thing, and does not match);
	//   - a call of eval: it can write the rule as make reads the file.
	driveLandElsewhere = regexp.MustCompile(`(?m)` +
		`^[ \t]*(?:-include|sinclude|include)\b` +
		`|^(?:[^:#=\n]*[ \t])?%(?:[ \t][^:#=\n]*)?:` +
		`|\.DEFAULT\b` +
		`|\$[({]eval\b`)
)

// driveLandGate answers two questions of a start. First, whether git ignores
// the records the drive's lanes would write: such a drive is refused
// (ignoredStart). Then whether a lane can land: for that it refuses a drive only
// where the make file lanes start from cannot hold a preflight target: the root
// of the default branch as this checkout last fetched it, never the working
// folder. A lane is cut from the tip origin reports as it opens, which may be
// ahead of that, so the refusal names git fetch. Anything it cannot read or
// cannot tell lets the start go on, and unchecked then says why, for the plan;
// it is "" where a make file holds the word. Make itself is not asked, since
// make runs shell calls while it reads a file. Where ctx ends, a read under way
// ends with it and nothing is refused: the start says itself that it was
// interrupted.
func driveLandGate(ctx context.Context, repoRoot string) (unchecked string, err error) {
	if why := ignoredStart(ctx, repoRoot, issueRun); why != "" && ctx.Err() == nil {
		return "", driveRefusal("%s", why)
	}
	ref := gitutil.DefaultRefContext(ctx, repoRoot)
	if ref == "" {
		return "there is no default branch to read, or git did not answer", nil
	}
	// Quoted wherever it is said, so no branch name reads as abcd's own words.
	branch := strconv.Quote(termsafe.Sanitize(gitutil.ShortRef(ref)))
	noAnswer := "git did not answer for " + branch
	read := func(maxBytes int, args ...string) (string, error) {
		out, err := gitutil.RunCappedBytesAsStoredContext(ctx, repoRoot, "", maxBytes, args...)
		return string(out), err
	}
	sha, err := read(4096, "rev-parse", "--verify", "--quiet", ref+"^{commit}", "--")
	sha = strings.TrimSpace(sha)
	if err != nil || !gitutil.IsFullSHA(sha) {
		return noAnswer, nil
	}
	// --full-tree lists the root of the tree from whatever folder git runs in.
	listing, err := read(driveLandReadCap, "ls-tree", "-z", "--full-tree", sha)
	if err != nil {
		return noAnswer, nil
	}
	makefiles := 0
	for _, entry := range strings.Split(listing, "\x00") {
		if entry == "" {
			continue
		}
		// <mode> <type> <object>\t<name>
		meta, name, ok := strings.Cut(entry, "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 3 {
			return noAnswer, nil
		}
		// make reads any of the three names, and a checkout that ignores letter
		// case finds them however they are spelt.
		if !strings.EqualFold(name, "GNUmakefile") && !strings.EqualFold(name, "makefile") {
			continue
		}
		if makefiles++; makefiles > driveLandMakeFiles {
			return "there are more make files at the root of " + branch + " than the start reads", nil
		}
		// The first reason stands; a later make file may still hold the word.
		file := strconv.Quote(termsafe.Sanitize(name)) + " on " + branch
		because := func(why string) {
			if unchecked == "" {
				unchecked = file + " " + why
			}
		}
		if fields[0] != "100644" && fields[0] != "100755" {
			because("is a link, a folder or a submodule")
			continue
		}
		body, err := read(driveLandReadCap, "cat-file", "blob", fields[2])
		if ctx.Err() != nil {
			return "", nil
		}
		switch {
		case err != nil:
			because("is past 1 MiB or could not be read")
		case driveLandWord.MatchString(body):
			return "", nil
		case driveLandElsewhere.MatchString(body):
			because("brings rules in through an include, a catch-all rule or eval, so the target may come from there")
		}
	}
	if unchecked != "" {
		return unchecked, nil
	}
	found, named := "has no make file at its root (GNUmakefile, makefile or Makefile)", ""
	if makefiles > 0 {
		found = "has a make file at its root with no preflight target and no include line"
		named = ". If make already has the target under a name it works out, put the word preflight in a comment in that file"
	}
	// git fetch leaves a stale origin/HEAD where it is, so a branch read under
	// origin has a third way on.
	setHead := ""
	if strings.HasPrefix(ref, "refs/remotes/origin/") {
		setHead = ", or run `git remote set-head origin --auto` if that is not origin's default branch"
	}
	return "", driveRefusal("the default branch %s, read as this checkout last fetched it, %s. A drive lands every lane through `make preflight`, "+
		"so that target must run the repository's checks and write a preflight receipt for the commit it checked: "+
		"the file %s/<commit id>, whose first line is `commit <commit id>`. "+
		"Add the target on %s, or run `git fetch` if it is already there%s, then start the drive again%s",
		branch, found, landing.ReceiptsRelDir, branch, setHead, named)
}
