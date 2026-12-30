package cli

// decide_gap.go is what `abcd decide` keeps beyond a decision's line
// (spc-2610040741034208, step 6): the door, risk, reversal and files a
// recording is given; the texts it changes on who may do an act, asked for
// where the repository arms record-lint's ruling_texts (iss-2612251255369938);
// the run, agent and intent stamped from the live run when there is one; a
// mark on a decision taken while the technical facilitator is on auto, and on
// auto a one-way door held for the facilitator (decision 53); and `abcd decide
// --reviewed <dcn-id>`, the review mark, which is a person's act typed at a
// terminal (D39).

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// decideFlags are the recording's and the review's flags.
type decideFlags struct {
	door, risk, reverse string
	files               []string
	ruleTexts           []string
	noRuleText          bool
	ruleIssue           string
	reviewed            string
	// keep answers the review keep rather than accept (iss-2612162232239900).
	keep bool
}

// recording reports whether any of the recording's own flags was given.
func (f decideFlags) recording(cmd *cobra.Command) []string {
	var named []string
	for _, n := range []string{"door", "risk", "reverse", "file", "rule-text", "no-rule-text", "rule-issue"} {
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
	switch {
	case f.noRuleText && (len(f.ruleTexts) > 0 || f.ruleIssue != ""):
		return decisions.Meta{}, refused(2, refusal.UsageFlagConflict, "decide: --no-rule-text says no text changes, so it goes without --rule-text and --rule-issue (nothing recorded)")
	case f.ruleIssue != "" && len(f.ruleTexts) == 0:
		return decisions.Meta{}, refused(2, refusal.UsageMissingRequiredFlag, "decide: --rule-issue rewords named texts: add --rule-text <path> for each (nothing recorded)")
	}
	given := decisions.Meta{Door: f.door, Risk: f.risk, Reverse: f.reverse, Files: f.files,
		NoRuleText: f.noRuleText, RuleTexts: f.ruleTexts, RuleIssue: f.ruleIssue}
	// The hold is worked out before the declaration is judged: what a held
	// decision is asked for never has its texts edited.
	autoCtx, cancelAuto := context.WithTimeout(owedContext(cmd), decideReadTimeout)
	defer cancelAuto()
	given.OnAuto = decideFacilitatorAuto(autoCtx, root)
	if given.OnAuto && given.Door == decisions.DoorOneWay {
		given.HeldFor = decisions.HeldForFacilitator
	}
	m, err := decisions.DeclareRuleTexts(root, given, ruleTextsAsked(cmd, root))
	if err != nil {
		return decisions.Meta{}, ruleTextsRefusal(root, err, given.HeldFor != "")
	}
	ctx, cancel := context.WithTimeout(owedContext(cmd), decideReadTimeout)
	defer cancel()
	m.Run, m.Intent, m.Agent = decideLiveRun(ctx, root)
	return m, nil
}

// ruleTextsAsked reports whether the repository at root asks a decision
// recorded now for its declaration. A lint configuration that cannot be loaded
// asks for nothing: the recording is made, the fault is said on standard
// error, and record-lint judges the record once the file loads.
func ruleTextsAsked(cmd *cobra.Command, root string) bool {
	asked, err := lint.RulingTextsAsked(root, time.Now())
	if err != nil {
		errw := cmd.ErrOrStderr()
		fmt.Fprintf(errw, "abcd decide: .abcd/record-lint.json cannot be read, so whether this repository asks for --rule-text is not known: %s\n",
			wholeField(summaryFrame(errw, false), scrubPaths(err)))
	}
	return asked
}

// ruleTextsRefusal is the refusal of a declaration made in the checkout at
// root, naming the flag to add. A held decision is never told to edit a text.
func ruleTextsRefusal(root string, err error, held bool) error {
	// The texts a refusal is about have passed the path checks and the secret
	// scanner, so they are named. The pass at the error boundary still says a
	// path that is not in the working directory by its argument's position.
	list := func(paths []string) string { return termsafe.Sanitize(strings.Join(paths, ", ")) }
	// Of the texts named, told are those git answers for, untold the others,
	// and cannot says so of them, with why and what to do.
	named, untold, cannot := "", "", ""
	var told []string
	var about *decisions.TextRefusal
	if errors.As(err, &about) {
		named, untold = list(about.Paths), list(about.Untold)
		for _, p := range about.Paths {
			if !slices.Contains(about.Untold, p) {
				told = append(told, p)
			}
		}
		if about.Cause != nil {
			cannot = untoldWhy(root, about.Cause)
		}
	}
	switch {
	case errors.Is(err, decisions.ErrUndeclared):
		return refused(2, refusal.UsageMissingRequiredFlag, "decide: say which texts on who approves or does an act this decision changes: "+
			"add --rule-text <path> for each, or --no-rule-text if it changes none (nothing recorded)")
	case errors.Is(err, decisions.ErrRuleTextHeld):
		return refused(2, refusal.UsageInvalidFlagValue, "decide: this decision is held for the facilitator and this branch already changes "+named+
			"; put each back as it was, or record from a branch that leaves it, with --rule-issue <iss-N> (nothing recorded)")
	case errors.Is(err, decisions.ErrRuleTextHeldUntold):
		return refused(2, refusal.UsageInvalidFlagValue, "decide: this decision is held for the facilitator, and whether this branch changes "+named+
			" cannot be told, so it is not recorded: "+cannot+"; then record it with --rule-issue <iss-N> (nothing recorded)")
	case held && errors.Is(err, decisions.ErrRuleIssueNeeded):
		return refused(2, refusal.UsageMissingRequiredFlag, "decide: this decision is held for the facilitator, so "+named+
			" stays as it is: add --rule-issue <iss-N> naming the open issue that lists each and will reword it once the decision is answered (`abcd capture` files one) (nothing recorded)")
	case held && errors.Is(err, decisions.ErrRuleIssueSilent):
		return refused(2, refusal.UsageInvalidFlagValue, "decide: --rule-issue: the issue does not list "+named+
			", which a held decision leaves as it is; name each path in the issue (nothing recorded)")
	case errors.Is(err, decisions.ErrRuleIssueNeeded):
		var said []string
		or := "; or "
		if len(told) > 0 {
			said, or = append(said, "not edited on this branch: "+list(told)), " — edit first, or "
		}
		if untold != "" {
			said = append(said, "whether this branch edits "+untold+" cannot be told: "+cannot)
		}
		return refused(2, refusal.UsageMissingRequiredFlag, "decide: "+strings.Join(said, "; ")+or+
			"add --rule-issue <iss-N> naming the open issue that lists each and will reword it (`abcd capture` files one) (nothing recorded)")
	case errors.Is(err, decisions.ErrRuleIssueSilent):
		why := ", which this branch leaves as it was; name each path in the issue, or edit the text first"
		if untold != "" {
			why = "; whether this branch edits " + untold + " cannot be told: " + cannot + "; name each path in the issue"
			if len(told) > 0 {
				why = "; this branch leaves " + list(told) + " as it was" + why
			}
		}
		return refused(2, refusal.UsageInvalidFlagValue, "decide: --rule-issue: the issue does not list "+named+why+" (nothing recorded)")
	case errors.Is(err, decisions.ErrRuleTextOutside):
		return refused(2, refusal.UsageInvalidFlagValue, "decide: --rule-text takes one of the repository's own files, not one reached through a link out of it or inside .git: "+
			named+" (nothing recorded)")
	case errors.Is(err, decisions.ErrRuleTextPattern):
		return refused(2, refusal.UsageInvalidFlagValue, "decide: --rule-text takes one file, not a pattern: "+named+
			"; give the flag once for each text (nothing recorded)")
	case errors.Is(err, decisions.ErrRuleTextFolder):
		return refused(2, refusal.UsageInvalidFlagValue, "decide: --rule-text takes one file, not a folder: "+named+
			"; give the flag once for each text in it (nothing recorded)")
	case errors.Is(err, decisions.ErrRuleTextRemovedLink):
		return refused(2, refusal.UsageInvalidFlagValue, "decide: --rule-text takes a file, not a link this branch removes: "+named+
			"; name the file it led to (nothing recorded)")
	case errors.Is(err, decisions.ErrRuleTextAbsent):
		point := ""
		if cannot != "" {
			point = "; a removed file is looked for where this branch left the default branch, which is not known here: " + cannot
		}
		return refused(2, refusal.UsageInvalidFlagValue, "decide: --rule-text names no file of this tree or of the branch point: "+
			named+"; check the spelling, and where a link leads"+point+" (nothing recorded)")
	case errors.Is(err, decisions.ErrRuleIssueNotOpen):
		return refused(2, refusal.UsageInvalidFlagValue, "decide: --rule-issue: "+termsafe.Sanitize(scrubPaths(err))+" (nothing recorded)")
	case errors.Is(err, decisions.ErrInvalidField):
		return refused(2, refusal.UsageInvalidFlagValue, "decide: --rule-text (the path is not repeated here): "+scrubPaths(err)+" (nothing recorded)")
	}
	return exitWith(1, refusal.None, "decide: "+termsafe.Sanitize(scrubPaths(err)))
}

// untoldWhy says why git cannot say whether a named text of the checkout at
// root is changed, and what to do about it.
func untoldWhy(root string, cause error) string {
	switch {
	case errors.Is(cause, decisions.ErrNoDefaultBranch):
		const why = "git can name no default branch to compare this one with: "
		const local = "keep the default branch as a local main, master, trunk or develop"
		// The default branch is looked for at origin and here, so a remote of
		// another name is copied into a local branch. A plain fetch of the remote
		// leaves that branch behind, and git refuses a fetch into a branch a
		// working tree has checked out, so the advice says how to refresh it
		// either way.
		if remote := remoteInsteadOfOrigin(root); remote != "" {
			return why + "run `git fetch " + remote + " HEAD:refs/heads/main`, which copies that remote's default branch here as a local main " +
				"(that main does not follow the remote by itself: after the remote gains commits, run that command again before recording, " +
				"or, where main is checked out, run `git pull --ff-only " + remote + " HEAD` in that working tree), " +
				"or, where the remote cannot be fetched, " + local
		}
		return why + "run `git remote set-branches --add origin '*'`, " +
			"`git fetch origin` and `git remote set-head origin --auto` (the first lets a clone of one branch fetch the others), " +
			"or, with no remote, " + local
	case errors.Is(cause, decisions.ErrNoCommonCommit):
		return "this branch shows no commit in common with the default branch: fetch the history the two share " +
			"(`git fetch --unshallow` in a shallow clone), or record from a branch cut from it"
	case errors.Is(cause, decisions.ErrTextUnlooked):
		return "git is told not to look at it (assume-unchanged or skip-worktree): take the flag off with " +
			"`git update-index --no-assume-unchanged <path>` or `git update-index --no-skip-worktree <path>` " +
			"(`git sparse-checkout disable` where a sparse checkout left it out)"
	case errors.Is(cause, decisions.ErrTextIgnored):
		return "git ignores it and keeps no history of it: have git track it on the default branch first"
	}
	return "git did not answer what is changed (" + termsafe.Sanitize(scrubPaths(cause)) + "): put that right first"
}

// plainRemoteRe is a remote's name that can be typed into a command as it
// stands.
var plainRemoteRe = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._/-]*$`)

// remoteInsteadOfOrigin is what advice names where the checkout at root has
// remotes and none is origin: the only one's name where it can be typed as it
// stands, else <remote>. It is "" where origin is one, where there is none, and
// where git does not list them.
func remoteInsteadOfOrigin(root string) string {
	out, err := gitutil.RunCapped(root, 64<<10, "remote")
	if err != nil || out == "" {
		return ""
	}
	names := strings.Split(out, "\n")
	switch {
	case slices.Contains(names, "origin"):
		return ""
	case len(names) == 1 && plainRemoteRe.MatchString(names[0]):
		return names[0]
	}
	return "<remote>"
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

// reviewDecision is `abcd decide --reviewed <dcn-id>`: the review mark, written
// only when every check D39 sets passes, in its order, and nothing written when
// one fails, the refusal naming it. First, the away record for this checkout
// does not hold, and a record the read cannot make refuses too. Second, the
// process is no part of a run and no agent abcd launched, and no host session
// marker is set. Third, standard input and standard output are both a terminal.
// Fourth, the decision's line is printed, made inert as the listing prints it,
// and the person types its id back. No flag supplies the answer, and --json
// changes only the output's form. The mark records the fixed words the
// person and the instant in UTC.
//
// keep answers the review keep rather than accept (iss-2612162232239900): the
// same checks, in the same order, guard it, and the person types the id back
// under an ask that names the answer. The mark then carries `verdict: kept`,
// the decision is withdrawn and the earlier rule it would have changed stands,
// and the output names every plan still citing it as in force, each owing
// rework before readiness passes, with the readiness command to run.
func reviewDecision(cmd *cobra.Command, asJSON bool, id string, keep bool) error {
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
	d, err := decisions.Find(root, id)
	if err != nil {
		if errors.Is(err, decisions.ErrUnknownDecision) {
			return refused(2, refusal.DecideUnknownDecision, verb+": "+termsafe.Sanitize(scrubPaths(err))+"; `abcd decide` lists them (nothing written)")
		}
		return exitWith(1, refusal.None, verb+": "+termsafe.Sanitize(scrubPaths(err)))
	}
	// Lines record-lint reports as no mark are written over: its finding asks
	// for the person's mark, and nothing is taken out before it.
	over := false
	if d.StrayMark() {
		dated, err := time.Parse(time.DateOnly, d.Date)
		if err == nil {
			over, err = lint.RulingTextsAsked(root, dated)
		}
		if err != nil {
			return exitWith(1, refusal.None, verb+": whether record-lint reports this record's review lines cannot be told ("+
				termsafe.Sanitize(scrubPaths(err))+") (nothing written)")
		}
	}
	if !over && (d.ReviewedBy != "" || d.ReviewedAt != "") {
		return refused(2, refusal.DecideAlreadyReviewed, fmt.Sprintf("%s: %s is already marked reviewed, by %s at %s, and a mark is never overwritten (nothing written)",
			verb, d.ID, termsafe.Sanitize(d.ReviewedBy), termsafe.Sanitize(d.ReviewedAt)))
	}
	w := cmd.OutOrStdout()
	if asJSON {
		w = cmd.ErrOrStderr()
	}
	question, answer, verdict := "Mark this decision reviewed?", "To mark it, type its id and press Enter: ", decisions.VerdictAccepted
	if keep {
		question, answer, verdict = "Keep the earlier rule and withdraw this decision?", "To keep the earlier rule, type its id and press Enter: ", decisions.VerdictKept
	}
	mark, note := decisions.Review, ""
	if over {
		mark, note = decisions.ReviewOverStray, "It carries lines that are not the mark; the mark takes their place.\n"
		if d.Verdict == decisions.VerdictKept {
			note = "It carries lines that are not the mark, which read as kept; the mark takes their place.\n"
		}
	}
	typed, err := ask.NewLines(cmd.InOrStdin()).Ask(w, fmt.Sprintf("%s\n  %s\n  %s\n%s%s",
		question, d.ID, wholeField(summaryFrame(w, false), d.Text), note, answer))
	fmt.Fprintln(w)
	switch {
	case errors.Is(err, io.EOF):
		return person("the input ended before an id was typed and Enter pressed")
	case err != nil:
		return exitWith(1, refusal.None, verb+": reading the answer: "+termsafe.Sanitize(err.Error())+" (nothing written)")
	case typed != d.ID:
		return person("what was typed is not the decision's id")
	}
	marked, err := mark(root, d.ID, d.Text, verdict, time.Now().UTC())
	if err != nil {
		switch {
		case errors.Is(err, decisions.ErrAlreadyReviewed):
			return refused(2, refusal.DecideAlreadyReviewed, verb+": "+termsafe.Sanitize(scrubPaths(err))+" (nothing written)")
		case errors.Is(err, decisions.ErrUnknownDecision):
			return refused(2, refusal.DecideUnknownDecision, verb+": "+termsafe.Sanitize(scrubPaths(err))+" (nothing written)")
		}
		return exitWith(1, refusal.None, verb+": "+termsafe.Sanitize(scrubPaths(err)))
	}
	// Standard output is a terminal here, and JSON escapes only C0 controls:
	// every recorded text in the document is made inert as the text form is.
	shown := marked
	shown.Text, shown.Reverse, shown.ReviewedBy = termsafe.Sanitize(marked.Text), termsafe.Sanitize(marked.Reverse), termsafe.Sanitize(marked.ReviewedBy)
	shown.Files = termsafe.SanitizeAll(marked.Files)
	if !keep {
		return render(cmd.OutOrStdout(), asJSON, shown, func(w io.Writer) {
			fmt.Fprintf(w, "decision marked reviewed — %s\n", marked.ID)
			fmt.Fprintf(w, "  record:      %s\n", marked.Path)
			fmt.Fprintf(w, "  reviewed by: %s\n", wholeField(summaryFrame(w, false), marked.ReviewedBy))
			fmt.Fprintf(w, "  reviewed at: %s\n", marked.ReviewedAt)
			fmt.Fprintf(w, "  verdict:     %s\n", marked.Verdict)
		})
	}
	// The mark is written; a plan that cannot be read is named on standard
	// error, and the answer stands.
	// root is decideStoreRoot's answer, the resolved checkout root the intent
	// store's own front door resolves too.
	repoRoot := root
	rework, err := intent.KeptCitationsOf(repoRoot, []string{marked.ID})
	if err != nil {
		errw := cmd.ErrOrStderr()
		fmt.Fprintf(errw, "%s: the plans citing %s could not be read (%s); `abcd intent ready <itd-N>` names what each owes\n",
			verb, marked.ID, wholeField(summaryFrame(errw, false), scrubPaths(err)))
	}
	if rework == nil {
		rework = []intent.KeptCitation{}
	}
	// A section's heading is the record's text: inert in either form.
	for i := range rework {
		rework[i].Sections = termsafe.SanitizeAll(rework[i].Sections)
	}
	return render(cmd.OutOrStdout(), asJSON, keptReview{Decision: shown, Rework: rework}, func(w io.Writer) {
		writeSummary(w, keptSummary(marked, rework), false)
	})
}

// keptReview is a keep answer's --json: the decision as marked, and every plan
// still citing it as in force.
type keptReview struct {
	decisions.Decision
	Rework []intent.KeptCitation `json:"rework"`
}

// keptSummary is the keep answer's end screen, as the review walk's mock ends
// (Design labs, Decide reviewed): the earlier rule kept, then each intent whose
// plan relied on the decision, where it did, that no build starts until it is
// reworked, and the readiness command for the first of them. A decision that
// named texts on who may do an act has them named, to go back to that rule.
func keptSummary(d decisions.Decision, rework []intent.KeptCitation) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd decide", Mode: "kept"}}
	m.Warnings = append(m.Warnings, summary.Warning{Text: "Earlier rule kept", Context: []string{d.ID}})
	if len(d.RuleTexts) > 0 {
		back := append(termsafe.SanitizeAll(d.RuleTexts), "each goes back to the earlier rule where it was changed")
		if d.RuleIssue != "" {
			back = append(back, termsafe.Sanitize(d.RuleIssue)+" asks for the withdrawn wording: close it or rewrite it")
		}
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Rule texts to put back", Context: back})
	}
	var order []string
	where := map[string][]string{}
	for _, c := range rework {
		if _, ok := where[c.Intent]; !ok {
			order = append(order, c.Intent)
		}
		place := termsafe.Sanitize(c.Where())
		if c.Record != c.Intent {
			place = c.Record + ": " + place
		}
		where[c.Intent] = append(where[c.Intent], place+" relied on it")
	}
	for _, itd := range order {
		m.Warnings = append(m.Warnings, summary.Warning{Text: itd + " plan needs rework",
			Context: append(where[itd], "no build starts until it is reworked")})
	}
	if len(order) > 0 {
		m.Run.Command = "abcd intent ready " + order[0]
	}
	return m
}

// decisionIDRe is a decision id's shape, judged before anything is read.
var decisionIDRe = regexp.MustCompile(`^` + decisions.Family + `-[0-9]{1,32}$`)

// renderHeld writes the held line where the agent reads it: in the text form on
// standard output, beside --json on standard error.
func renderHeld(cmd *cobra.Command, asJSON bool, d decisions.Decision) {
	if d.HeldFor == "" || !asJSON {
		return
	}
	fmt.Fprintln(cmd.ErrOrStderr(), "abcd decide: "+decideHeldLine)
}
