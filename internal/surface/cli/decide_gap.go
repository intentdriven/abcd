package cli

// decide_gap.go is what `abcd decide` keeps beyond a decision's line
// (spc-2610040741034208, step 6): the door, risk, reversal and files a
// recording is given; the run, agent and intent stamped from the live run when
// there is one; a mark on a decision taken while the technical facilitator is
// on auto, and on auto a one-way door held for the facilitator (decision 53);
// and `abcd decide --reviewed <dcn-id>`, the review mark, which is a person's
// act typed at a terminal (D39).

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/core/identity"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// decideFlags are the recording's and the review's flags.
type decideFlags struct {
	door, risk, reverse string
	files               []string
	reviewed            string
}

// recording reports whether any of the recording's own flags was given.
func (f decideFlags) recording(cmd *cobra.Command) []string {
	var named []string
	for _, n := range []string{"door", "risk", "reverse", "file"} {
		if cmd.Flags().Changed(n) {
			named = append(named, "--"+n)
		}
	}
	return named
}

// decideReadTimeout bounds the reads a recording makes of the facilitator's
// mode and of the live run.
const decideReadTimeout = 10 * time.Second

// decideHeldLine is what a one-way door held on auto tells the agent that
// recorded it.
const decideHeldLine = "This one-way door is held: abcd takes no one-way door while the technical facilitator is on auto, so do not act on it: it waits for the technical facilitator, who answers it in their own session. Carry on with other work meanwhile."

// decideFacilitatorAuto reports whether facilitator.mode resolves to auto for
// the checkout at root, as the board reads it; a reading that fails is human,
// as every other reader takes it.
var decideFacilitatorAuto = func(ctx context.Context, root string) bool {
	f, err := landing.AutoForSessions(ctx, root)
	return err == nil && f.Mode == landing.ModeAuto
}

// stageRoleRe is the shape of a stage's role the agent stamp takes.
var stageRoleRe = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

// decideLiveRun is the run a recording is made inside, when there is one: in a
// lane's worktree, the run that names the lane, read from the checkout that
// started it; elsewhere, the one run in progress in this checkout. It answers
// the run, the intent it delivers (empty for an issue's run) and the agent: the
// lane, with the stage's role where abcd launched the agent, or else the stage's
// role, or else the host session. With no run, or more than one in progress,
// it answers nothing, and the recording is stamped with nothing.
func decideLiveRun(ctx context.Context, root string) (run, intent, agent string) {
	role := os.Getenv(runner.StageRoleEnv)
	if !stageRoleRe.MatchString(role) {
		role = ""
	}
	if sha, err := gitutil.RootCommitContext(ctx, root); err == nil && sha != "" {
		home, _ := abcdhome.MachineHome()
		if _, r, lane := findingsPlace(ctx, root, "", sha, home); r != "" {
			if common, err := gitutil.CommonDirContext(ctx, root); err == nil && filepath.Base(common) == ".git" {
				if st, err := loop.ReadState(filepath.Dir(common), r); err == nil {
					agent = lane
					if role != "" {
						agent += "/" + role
					}
					return r, st.Intent, agent
				}
			}
		}
	}
	id, err := loop.Resolve(root, "")
	if err != nil {
		return "", "", ""
	}
	st, err := loop.ReadState(root, id)
	if err != nil {
		return "", "", ""
	}
	switch session := os.Getenv(hostSessionIDEnv); {
	case role != "":
		agent = role
	case autonomy.ValidSessionID(session):
		agent = session
	}
	return id, st.Intent, agent
}

// decideMeta is the recording's fields: the flags' values, checked, and what
// the checkout says of the moment it is made in.
func decideMeta(cmd *cobra.Command, root string, f decideFlags) (decisions.Meta, error) {
	if f.door != "" && !containsString(decisions.Doors(), f.door) {
		return decisions.Meta{}, refused(2, refusal.UsageInvalidFlagValue, "decide: --door takes "+enumHelp(decisions.Doors())+" (nothing recorded)")
	}
	if f.risk != "" && !containsString(decisions.Risks(), f.risk) {
		return decisions.Meta{}, refused(2, refusal.UsageInvalidFlagValue, "decide: --risk takes "+enumHelp(decisions.Risks())+" (nothing recorded)")
	}
	for _, p := range f.files {
		if _, err := decisions.ValidFile(p); err != nil {
			return decisions.Meta{}, refused(2, refusal.UsageInvalidFlagValue, "decide: --file (the path is not repeated here): "+scrubPaths(err)+" (nothing recorded)")
		}
	}
	m := decisions.Meta{Door: f.door, Risk: f.risk, Reverse: f.reverse, Files: f.files}
	ctx, cancel := context.WithTimeout(owedContext(cmd), decideReadTimeout)
	defer cancel()
	m.Run, m.Intent, m.Agent = decideLiveRun(ctx, root)
	m.OnAuto = decideFacilitatorAuto(ctx, root)
	if m.OnAuto && m.Door == decisions.DoorOneWay {
		m.HeldFor = decisions.HeldForFacilitator
	}
	return m, nil
}

func containsString(set []string, v string) bool {
	for _, s := range set {
		if s == v {
			return true
		}
	}
	return false
}

// agentOrStageMarker names the first variable that says the process is an
// agent's: a host session marker (owedSessionMarkers), or a variable a stage of
// a run sets for the agent abcd launched in it (every ABCD_STAGE_ variable).
// It answers "" when none is set. Like owedAtTerminal, whose test it is, it
// filters a cooperating agent's mistakes; an agent of the same account that
// clears the variables is not told apart by any check a process can make.
func agentOrStageMarker() (name string, stage bool) {
	for _, k := range owedSessionMarkers {
		if os.Getenv(k) != "" {
			return k, false
		}
	}
	for _, kv := range os.Environ() {
		k, v, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(k, "ABCD_STAGE_") && v != "" {
			return k, true
		}
	}
	return "", false
}

// decideReviewIDBytes bounds the line the person types back.
const decideReviewIDBytes = 256

// reviewDecision is `abcd decide --reviewed <dcn-id>`: the review mark, written
// only when every check D39 sets passes, in its order, and nothing written when
// one fails, the refusal naming it. First, the away record for this checkout
// does not hold, and a record the read cannot make refuses too. Second, the
// process is no part of a run and no agent abcd launched, and no host session
// marker is set. Third, standard input and standard output are both a terminal.
// Fourth, the decision's line is printed, made inert as the listing prints it,
// and the person types its id back. No flag supplies the answer, and --json
// changes only the output's form. The mark records the checkout's git author
// name and the instant in UTC.
func reviewDecision(cmd *cobra.Command, asJSON bool, id string) error {
	const verb = "abcd decide --reviewed"
	if !decisionIDRe.MatchString(id) {
		return refused(2, refusal.DecideUnknownDecision, verb+": the id given is not a decision id (dcn-<digits>); `abcd decide` lists them (nothing written)")
	}
	root, err := decideStoreRoot(cmd, decisions.RelDir, "decisions folder")
	if err != nil {
		return err
	}
	person := func(why string) error {
		return refused(2, refusal.DecidePersonOnly, verb+": marking a decision reviewed is a person's act, typed at a terminal, and "+why+" (nothing written)")
	}
	// A checkout with no commit has no key for the away store, so no away
	// record can hold for it; that one error is not a read that failed.
	_, holds, err := autonomy.AwayAt(root, autonomy.Options{})
	switch {
	case err != nil && !errors.Is(err, autonomy.ErrNoRootCommit):
		return person("the away record could not be read (" + termsafe.Sanitize(scrubPaths(err)) + "), so whether the person is away is not known; once you are back, run `abcd mode back`, then mark it")
	case holds:
		return person("the away record holds: the person is away, and the session working meanwhile does not mark its own decisions reviewed; once you are back, run `abcd mode back`, then mark it")
	}
	if name, stage := agentOrStageMarker(); name != "" {
		if stage {
			return person("this process runs in a stage of a run, as an agent abcd launched (" + name + " is set); run it yourself in your own terminal")
		}
		return person("an agent host's session marker is set (" + name + "), so an agent's session runs it; run it yourself in your own terminal, outside any session")
	}
	if !connectIsTerminal(cmd.InOrStdin()) || !connectIsTerminal(cmd.OutOrStdout()) {
		return person("standard input and standard output are not both a terminal; run it yourself in your own terminal, with neither piped")
	}
	if asJSON && !connectIsTerminal(cmd.ErrOrStderr()) {
		return person("beside --json the decision's line is shown on standard error, which is not a terminal; run it with standard error at your terminal, or without --json")
	}
	if err := refuseSharedMainCheckout(cmd, verb, root); err != nil {
		return err
	}
	who, err := identity.EffectiveIdentity(root)
	if err != nil {
		return exitWith(1, refusal.None, verb+": reading the git author identity: "+scrubPaths(err)+" (nothing written)")
	}
	if strings.TrimSpace(who.Name) == "" {
		return refused(2, refusal.DecideNoAcceptor, verb+": git has no author name here, so there is no one to record as reviewing the decision; set user.name and run it again (nothing written)")
	}
	d, err := decisions.Find(root, id)
	if err != nil {
		if errors.Is(err, decisions.ErrUnknownDecision) {
			return refused(2, refusal.DecideUnknownDecision, verb+": "+termsafe.Sanitize(scrubPaths(err))+"; `abcd decide` lists them (nothing written)")
		}
		return exitWith(1, refusal.None, verb+": "+termsafe.Sanitize(scrubPaths(err)))
	}
	if d.ReviewedBy != "" || d.ReviewedAt != "" {
		return refused(2, refusal.DecideAlreadyReviewed, fmt.Sprintf("%s: %s is already marked reviewed, by %s at %s, and a mark is never overwritten (nothing written)",
			verb, d.ID, termsafe.Sanitize(d.ReviewedBy), termsafe.Sanitize(d.ReviewedAt)))
	}
	ask := cmd.OutOrStdout()
	if asJSON {
		ask = cmd.ErrOrStderr()
	}
	fmt.Fprintf(ask, "Mark this decision reviewed?\n  %s\n  %s\nTo mark it, type its id and press Enter: ", d.ID, wholeField(summaryFrame(ask, false), d.Text))
	typed, ended, err := readTypedLine(cmd.InOrStdin(), decideReviewIDBytes)
	fmt.Fprintln(ask)
	switch {
	case err != nil:
		return exitWith(1, refusal.None, verb+": reading the answer: "+termsafe.Sanitize(err.Error())+" (nothing written)")
	case ended:
		return person("the input ended before an id was typed and Enter pressed")
	case typed != d.ID:
		return person("what was typed is not the decision's id")
	}
	marked, err := decisions.MarkReviewed(root, d.ID, d.Text, who.Name, time.Now().UTC())
	if err != nil {
		switch {
		case errors.Is(err, decisions.ErrAlreadyReviewed):
			return refused(2, refusal.DecideAlreadyReviewed, verb+": "+termsafe.Sanitize(scrubPaths(err))+" (nothing written)")
		case errors.Is(err, decisions.ErrUnknownDecision):
			return refused(2, refusal.DecideUnknownDecision, verb+": "+termsafe.Sanitize(scrubPaths(err))+" (nothing written)")
		case errors.Is(err, decisions.ErrNoReviewer):
			return refused(2, refusal.DecideNoAcceptor, verb+": "+termsafe.Sanitize(scrubPaths(err))+" (nothing written)")
		}
		return exitWith(1, refusal.None, verb+": "+termsafe.Sanitize(scrubPaths(err)))
	}
	// Standard output is a terminal here, and JSON escapes only C0 controls:
	// every recorded text in the document is made inert as the text form is.
	shown := marked
	shown.Text, shown.Reverse, shown.ReviewedBy = termsafe.Sanitize(marked.Text), termsafe.Sanitize(marked.Reverse), termsafe.Sanitize(marked.ReviewedBy)
	shown.Files = termsafe.SanitizeAll(marked.Files)
	return render(cmd.OutOrStdout(), asJSON, shown, func(w io.Writer) {
		fmt.Fprintf(w, "decision marked reviewed — %s\n", marked.ID)
		fmt.Fprintf(w, "  record:      %s\n", marked.Path)
		fmt.Fprintf(w, "  reviewed by: %s\n", wholeField(summaryFrame(w, false), marked.ReviewedBy))
		fmt.Fprintf(w, "  reviewed at: %s\n", marked.ReviewedAt)
	})
}

// decisionIDRe is a decision id's shape, judged before anything is read.
var decisionIDRe = regexp.MustCompile(`^` + decisions.Family + `-[0-9]{1,32}$`)

// readTypedLine reads one line, at most limit bytes, from in, one byte at a
// time so nothing past the line is taken from a terminal. ended reports that
// the input ended before a newline; the line comes back trimmed.
func readTypedLine(in io.Reader, limit int) (line string, ended bool, err error) {
	var b strings.Builder
	one := make([]byte, 1)
	for b.Len() <= limit {
		n, err := in.Read(one)
		if n == 1 {
			if one[0] == '\n' {
				return strings.TrimSpace(b.String()), false, nil
			}
			b.WriteByte(one[0])
			continue
		}
		if errors.Is(err, io.EOF) {
			return strings.TrimSpace(b.String()), true, nil
		}
		if err != nil {
			return "", false, err
		}
	}
	return "", false, nil
}

// renderHeld writes the held line where the agent reads it: in the text form on
// standard output, beside --json on standard error.
func renderHeld(cmd *cobra.Command, asJSON bool, d decisions.Decision) {
	if d.HeldFor == "" || !asJSON {
		return
	}
	fmt.Fprintln(cmd.ErrOrStderr(), "abcd decide: "+decideHeldLine)
}
