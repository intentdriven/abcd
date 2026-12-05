package implement

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// A preflight mints its receipt only when its checkout's tree matched HEAD,
// at the same HEAD, when the run began and when it ended
// (scripts/preflight-receipt.sh). A run whose HEAD moved, or whose tree went
// dirty, while it was queued can therefore never mint one, yet its waiter
// kept its place at the first gate and then at the race gate for hours,
// holding every later waiter behind it (iss-2612050806308979). So `make
// preflight` passes the state it recorded as the run began to both of its
// waiters (`--preflight-state`), and each reads the checkout again at every
// look: HEAD (git rev-parse) and the status (gitutil.StatusContext), both
// read-only through the isolated environment, which runs no hook, reads no
// global or system config, blanks the repository's content filters and
// fsmonitor, and fetches nothing. Once HEAD differs from the recorded one, or
// the status lists a path, the waiter gives up its place at once (WaitGaveUp)
// and the front door exits 1 with a line starting `LOAD GATE: GAVE UP`.
//
// Only a run that began clean is watched: one that began dirty mints no
// receipt either, but a person may run it for the gates' verdict alone, and
// that run's waiters wait as before. A read that fails proves nothing and
// gives up nothing; the next look reads again. A narrow run, and a command
// form whose command is not the preflight's stages, ignore the state.

// PreflightStateEnv carries the state `make preflight` recorded as it began
// from its make to the stages' make it starts (the Makefile exports it for
// preflight), so the stages' race gate line and cmd/check-tests can pass it
// on as --preflight-state. abcd's gate never reads it from the environment:
// the flag alone arms the watch, and only the recipe's race gate line and
// cmd/check-tests' race gate, both inside a preflight's stages, turn the
// variable into the flag, so any other test or tool that inherits it is not
// armed by it.
const PreflightStateEnv = "ABCD_PREFLIGHT_BEGAN"

// preflightTreeTimeout bounds one look's reads of the checkout.
const preflightTreeTimeout = 20 * time.Second

// preflightTreeMaxBytes caps the status listing a look reads. A listing past
// it is refused, which reads as a look that could not read the checkout, so
// such a tree is caught by the receipt's own check at the end instead.
const preflightTreeMaxBytes = 1 << 20

// preflightTree is a waiter's watch on its preflight's checkout; the zero
// value watches nothing.
type preflightTree struct {
	dir  string
	head string
	read func(string) (TreeState, error)
}

// preflightTreeFor is the watch req asks for: armed only for a preflight's
// waiter (the race gate, or the first gate's command form running the
// stages, never a narrow run) whose PreflightState names a commit and clean.
func preflightTreeFor(req WaitRequest) preflightTree {
	head, state, ok := strings.Cut(strings.TrimSpace(req.PreflightState), " ")
	if !ok || state != "clean" || !isFullHex(head) || req.Narrow {
		return preflightTree{}
	}
	if !req.Race && !(req.Command && machineload.IsPreflightStagesCommand(req.Words)) {
		return preflightTree{}
	}
	read := req.ReadTree
	if read == nil {
		read = readPreflightTree
	}
	return preflightTree{dir: req.Dir, head: head, read: read}
}

// changed says what changed in the checkout since the run began, or "" when
// nothing did, the watch is unarmed, or the checkout could not be read.
func (w preflightTree) changed() string {
	if w.read == nil {
		return ""
	}
	now, err := w.read(w.dir)
	if err != nil || now.Head == "" {
		return ""
	}
	if now.Head != w.head {
		return fmt.Sprintf("the checkout's HEAD moved from %s to %s since the run began", shortSHA(w.head), shortSHA(termsafe.Sanitize(now.Head)))
	}
	if now.Dirty != "" {
		return fmt.Sprintf("the checkout's tree no longer matches HEAD %s (first differing path: %s)", shortSHA(w.head), termsafe.Sanitize(now.Dirty))
	}
	return ""
}

// readPreflightTree reads dir's HEAD and its first path that differs from
// HEAD, staged, unstaged or untracked, through the isolated environment.
func readPreflightTree(dir string) (TreeState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), preflightTreeTimeout)
	defer cancel()
	out, err := gitutil.RunLimitedContext(ctx, dir, 4096, "rev-parse", "--verify", "--quiet", "HEAD^{commit}", "--")
	if err != nil {
		return TreeState{}, err
	}
	st := TreeState{Head: strings.TrimSpace(out)}
	entries, err := gitutil.StatusContext(ctx, dir, preflightTreeMaxBytes, gitutil.StatusOptions{})
	if err != nil {
		return TreeState{}, err
	}
	if len(entries) > 0 {
		st.Dirty = entries[0].Path
	}
	return st, nil
}

// isFullHex reports whether s is a full object name, SHA-1 or SHA-256.
func isFullHex(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !strings.ContainsRune("0123456789abcdef", c) {
			return false
		}
	}
	return true
}

// shortSHA is the first twelve characters of a commit's name.
func shortSHA(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}
