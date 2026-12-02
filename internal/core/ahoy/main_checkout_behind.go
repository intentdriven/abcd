package ahoy

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdrepo"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// MainCheckoutBehindGapID names a source checkout of abcd whose main working
// tree is more than a day behind origin's default branch as last fetched
// (iss-2612022220481334). scripts/abcd.sh builds the tree it lives in, so
// every verb run through the main checkout's script is an abcd that old. The
// script says so on stderr each time it runs; this gap says it where a person
// reviews the repository's state, from the main checkout or any worktree of
// it. Report-only: bringing the checkout up to date moves a working tree peers
// may be standing in, so abcd never does it.
const MainCheckoutBehindGapID = "source.main_checkout_behind"

// mainCheckoutBehindAfter is how long the default branch may have held
// changes the main checkout lacks before the gap is raised: the script's own
// bound.
const mainCheckoutBehindAfter = 24 * time.Hour

// maxBehindLog caps the first-parent log the gap reads: one Unix time a line,
// so tens of thousands of changes. A longer answer is refused, not cut.
const maxBehindLog = 1 << 20

// behindReadTimeout bounds the gap's four local git reads together: a git
// that hangs costs the pass this long, and the gap is then not raised.
const behindReadTimeout = 5 * time.Second

// behindClock is the seam onto now; a test moves it.
var behindClock = time.Now

// detectMainCheckoutBehind raises the gap for the repository cwd stands in
// when its main working tree is a source checkout of abcd (it holds
// cmd/abcd/main.go) and its HEAD lacks changes that landed on origin's
// default branch, as last fetched, the oldest of them more than a day ago. A
// change is a commit on the branch's first-parent line, so the age is when the
// branch first moved past the checkout, not when a merged branch's own
// commits were made. It reads only: no fetch, and nothing where git cannot
// say (no origin, a bare repository, a log past its cap, a read past its
// deadline).
func detectMainCheckoutBehind(cwd string) []Gap {
	ctx, cancel := context.WithTimeout(context.Background(), behindReadTimeout)
	defer cancel()
	top, err := gitutil.ToplevelContext(ctx, cwd)
	if err != nil || top == "" {
		return nil
	}
	common, err := gitutil.CommonDirContext(ctx, top)
	if err != nil || filepath.Base(common) != ".git" {
		return nil
	}
	main := filepath.Dir(common)
	if !abcdrepo.LooksLikeSourceTree(main) {
		return nil
	}
	def := gitutil.TrackedDefaultBranchContext(ctx, main, "origin")
	if def == "" {
		return nil
	}
	out, err := gitutil.RunCappedContext(ctx, main, maxBehindLog, "log", "--first-parent", "--format=%ct", "^HEAD", def, "--")
	if err != nil || out == "" {
		return nil
	}
	n, oldest := 0, int64(0)
	for _, line := range strings.Split(out, "\n") {
		ct, err := strconv.ParseInt(strings.TrimSpace(line), 10, 64)
		if err != nil {
			continue
		}
		n++
		if oldest == 0 || ct < oldest {
			oldest = ct
		}
	}
	if n == 0 {
		return nil
	}
	age := behindClock().Sub(time.Unix(oldest, 0))
	if age <= mainCheckoutBehindAfter {
		return nil
	}
	shown := displayPath(main)
	return []Gap{{
		ID: MainCheckoutBehindGapID, Category: UserState, Scope: "repo",
		Title: "main checkout behind origin's default branch",
		Detail: fmt.Sprintf("%s is %s behind %s as last fetched (%s landed there that it lacks), so scripts/abcd.sh run there builds an abcd that old.",
			shown, plural(int(age/(24*time.Hour)), "day", "days"), gitutil.ShortRef(def), plural(n, "change", "changes")),
		FixHint: "Run scripts/abcd.sh from an up-to-date worktree (`scripts/abcd.sh ahoy worktree add <name>` cuts one from origin's default branch), or bring " + shown + " up to date once no session works in it; abcd only reports it.",
	}}
}

// plural is n with its noun, one or many.
func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}
