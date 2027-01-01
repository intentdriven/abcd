package cli

// decide.go is the front door onto the two decision stores
// (spc-2610110931381316, decision 17). `abcd decide "<text>"` records a decision
// through internal/core/decisions, one file in `.abcd/work/decisions/`; bare
// `abcd decide` lists those records newest first; and `abcd decide --adr
// "<title>"` mints an architecture decision record through internal/core/decide
// (the 2026-09-01 ruling dcn-2609010000000007). Decisions outnumber
// ADRs about eight to one, so the common act takes the short form. `abcd
// decide accept <adr-id>` is the one lifecycle move after the mint: it turns a
// proposed ADR accepted and stamps who accepted it and when
// (iss-2610040758569116).
//
// The verb is deliberately SMALL, for the reason ideate's is: everything an ADR
// is actually made of — the context, the decision, the alternatives, the
// consequences — is a human's to write, and `commands/decide.md` says so. The
// binary's whole job is the part a human does badly across branches: allocating
// an id that cannot collide, and laying the file in the right place.
//
// Exit codes follow the house shape: 0 when the record landed or the listing
// rendered, 2 for every operand refusal (a missing title for --adr, a text with
// nothing slug-able in it, a repository without the shared tier, no checkout,
// and for accept an id naming no ADR, a record not proposed), and 1 when the
// folder or a record could not be read or written.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/intentdriven/abcd/internal/core/decide"
	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// newDecideCommand builds the `decide` verb. It takes at most one operand: with
// the operand it records a decision, with --adr it mints an ADR from the operand
// as the title, and with neither it lists the decisions folder, which is the
// verb's bare render. It registers one sub-command, `accept`, the lifecycle move
// the mint leaves to a person or an agent (iss-2610040758569116).
func newDecideCommand(asJSON *bool) *cobra.Command {
	var adr, list, all bool
	var f decideFlags
	cmd := &cobra.Command{
		Use: `decide ["<text>" [--door <door>] [--risk <risk>] [--reverse "<steps>"] [--file <path>]... [--rule-text <path>]... [--rule-issue <iss-N>] [--no-rule-text] | --adr "<title>" | --list [--all] | --reviewed <dcn-id> [--keep]]`,
		Long: "Record a decision, list the decisions recorded, or mint an architecture decision record.\n\n" +
			"abcd decide \"<text>\" records a decision: one new file, .abcd/work/decisions/dcn-<id>-<slug>.md,\n" +
			"whose id is minted through the shared record-id seam and whose body is `<date> — <text>`.\n" +
			"Nothing is appended anywhere, so two branches that each record a decision merge with nothing\n" +
			"to reconcile. It needs the shared tier .abcd/work/, which `abcd ahoy install` lays.\n\n" +
			"abcd decide with no operand counts the decisions recorded, read from the folder each time, by\n" +
			"period (this week, this month, last month, earlier), counts the ADRs, and shows the newest\n" +
			"decision. abcd decide --list counts the decisions and lists the newest 20, one row each: the id,\n" +
			"then the decision cut to the width; --all lists every one. Where a frozen .abcd/work/DECISIONS.md\n" +
			"also exists, the list ends by naming it as earlier history it does not list. None writes\n" +
			"anything, and --json is the same listing, every decision, with or without --list or --all.\n\n" +
			"abcd decide --adr \"<title>\" mints an architecture decision record: its id is\n" +
			"`adr-<yymmddHHMMSS><rrrr>` and the store's skeleton lands under\n" +
			".abcd/development/decisions/adrs/, with the filename ordered by the stamp, so two branches\n" +
			"deciding on the same day cannot allocate the same number. The hand-numbered records\n" +
			"0001-0058 keep their ids and their filenames. The ADR is EMPTY: the verb owns the id, the\n" +
			"date, the filename and the four sections, and states nothing; it lands `proposed` until\n" +
			"`abcd decide accept <adr-id>` accepts it.\n\n" +
			"A recording may also keep the decision's door (--door one-way|two-way: whether it can be\n" +
			"undone), its risk (--risk high|low), the steps that reverse it (--reverse) and the files it\n" +
			"touched (--file, repeatable, each a path relative to the repository's root). One recorded\n" +
			"inside a run in progress is stamped with the run, its intent and the agent; one recorded\n" +
			"while facilitator.mode is auto is marked as taken on auto, and on auto a one-way door is\n" +
			"held for the technical facilitator rather than acted on.\n\n" +
			"Where the repository arms record-lint's ruling_texts rule, a recording also says which texts on\n" +
			"who approves or does an act the decision changes: --rule-text <path> for each (repeatable), or\n" +
			"--no-rule-text for none. A named text this branch leaves as it was, or one git cannot say it\n" +
			"edits, needs --rule-issue <iss-N>, the open issue that lists it and will reword it. A decision\n" +
			"held for the facilitator changes no text: it names the issue, and is refused while this branch\n" +
			"changes a named text or git cannot say that it leaves one as it was. Elsewhere the three flags\n" +
			"may be given.\n\n" +
			"abcd decide --reviewed <dcn-id> marks a decision reviewed. It is a person's act, typed at a\n" +
			"terminal: it refuses while the away record holds or cannot be read, inside a run, an agent\n" +
			"abcd launched or an agent host's session, and when standard input or output is not a\n" +
			"terminal; it shows the decision's line and writes the mark only once its id is typed back.\n" +
			"No flag answers for the person. Lines record-lint reports as not the mark are written over.\n" +
			"The mark records the fixed words the person, the instant and the\n" +
			"verdict, accepted. With --keep the answer is keep instead, behind the same checks and the\n" +
			"same typed id: the verdict is kept, the decision is withdrawn and the earlier rule it would\n" +
			"have changed stands. An intent or open spec still citing it is named as needing rework, and\n" +
			"abcd intent ready and the build refuse it until each mention is reworked or written\n" +
			"`<dcn-id> (kept)`.",
		Args: func(cmd *cobra.Command, args []string) error {
			// --all is the listing with every row, so it asks for --list.
			list = list || all
			recording := f.recording(cmd)
			if f.keep && !cmd.Flags().Changed("reviewed") {
				return refused(2, refusal.UsageFlagConflict, "decide: --keep answers a decision's review and goes with --reviewed — abcd decide --reviewed <dcn-id> --keep (nothing written)")
			}
			if cmd.Flags().Changed("reviewed") {
				switch {
				case adr || list || len(recording) > 0:
					return refused(2, refusal.UsageFlagConflict, "decide: --reviewed marks one decision reviewed and takes no --adr, --list or recording flag (nothing written)")
				case len(args) > 0:
					return refused(2, refusal.UsageExtraArgument, "decide: --reviewed takes the decision's id as its value and no operand — abcd decide --reviewed <dcn-id> (nothing written)")
				}
				return nil
			}
			if len(recording) > 0 {
				switch {
				case adr:
					return refused(2, refusal.UsageFlagConflict, "decide: "+strings.Join(recording, ", ")+" belong to a decision's recording, not to --adr (nothing written)")
				case list:
					return refused(2, refusal.UsageFlagConflict, "decide: "+strings.Join(recording, ", ")+" belong to a decision's recording, not to --list (nothing written)")
				case len(args) == 0:
					return refused(2, refusal.UsageMissingArgument, "decide: "+strings.Join(recording, ", ")+" belong to a decision's recording; give the decision too — abcd decide \"<text>\" with those flags, and --no-rule-text unless --rule-text is among them (nothing written)")
				}
			}
			if !adr {
				// A mistyped sub-verb (`decide acept`, `decide acept adr-N`) is
				// named with a did-you-mean rather than refused as a lone word
				// or an extra operand, so the caller learns the verb it meant.
				// The shared shape check knows only the ledger's ids, so an adr
				// id after the token is set aside here and the token judged
				// alone. The token is not repeated: it is the caller's text.
				word := args
				if len(args) == 2 && recordid.CanonADRID(args[1]) != "" {
					word = args[:1]
				}
				if sug, refuse := unrecognizedSubverb(cmd, word); len(word) == 1 && refuse && sug != "" {
					return refused(2, refusal.UsageUnknownCommand, fmt.Sprintf(
						"unknown decide subcommand (the first argument, not repeated here); did you mean %q? (nothing recorded — write the decision as a sentence if you meant to record one)",
						sug))
				}
			}
			switch {
			case list && (adr || len(args) > 0):
				return refused(2, refusal.UsageFlagConflict, `decide --list: --list lists the decisions and takes no operand and no --adr; abcd decide --list (nothing recorded)`)
			case adr && len(args) != 1:
				return exitWith(2, argCountCode(len(args), 1), `decide --adr: one quoted title is required — abcd decide --adr "<title>"`)
			case len(args) > 1:
				return refused(2, refusal.UsageExtraArgument, `decide: one quoted operand at most — abcd decide "<text>" --no-rule-text records a decision, abcd decide lists them`)
			case !adr && loneBareToken(args):
				// One bare word reads as a mistyped sub-verb (`abcd decide list`),
				// and a decision is a sentence, so it is refused rather than
				// recorded, as capture and intent refuse one.
				return refused(2, refusal.UsageUnknownCommand, `decide: a single word is not a decision — record one as a sentence with abcd decide "<text>" --no-rule-text; bare abcd decide lists them, abcd decide --adr "<title>" mints an ADR (nothing recorded)`)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("reviewed") {
				return reviewDecision(cmd, *asJSON, f.reviewed, f.keep)
			}
			if adr {
				return mintADR(cmd, *asJSON, args[0])
			}
			if len(args) == 0 {
				return listDecisions(cmd, *asJSON, list, all)
			}
			return recordDecision(cmd, *asJSON, args[0], f)
		},
	}
	cmd.Flags().BoolVar(&adr, "adr", false, "mint an architecture decision record from the operand as its title, instead of recording a decision")
	cmd.Flags().BoolVar(&list, "list", false, "count the decisions and list the newest 20, one row each; writes nothing")
	cmd.Flags().BoolVar(&all, "all", false, "with --list, or alone, list every decision, newest first, one row each; writes nothing")
	enumFlag(cmd.Flags(), &f.door, "door", "", "whether the decision can be undone: ", decisions.Doors(), "; on auto a one-way door is held for the technical facilitator")
	enumFlag(cmd.Flags(), &f.risk, "risk", "", "the decision's risk: ", decisions.Risks(), "")
	cmd.Flags().StringVar(&f.reverse, "reverse", "", "the steps that reverse the decision, in one line")
	cmd.Flags().StringArrayVar(&f.files, "file", nil, "a file the decision touched, a path relative to the repository's root (repeatable)")
	cmd.Flags().StringArrayVar(&f.ruleTexts, "rule-text", nil, "a text on who approves or does an act that the decision changes, a path relative to the repository's root (repeatable)")
	cmd.Flags().BoolVar(&f.noRuleText, "no-rule-text", false, "the decision changes no text on who approves or does an act")
	cmd.Flags().StringVar(&f.ruleIssue, "rule-issue", "", "the open issue that rewords the named rule texts, where this branch is not shown to edit one")
	cmd.Flags().StringVar(&f.reviewed, "reviewed", "", "mark the decision this id names reviewed: a person's act, typed at a terminal, never an agent's")
	cmd.Flags().BoolVar(&f.keep, "keep", false, "with --reviewed, answer keep: the decision is withdrawn and the earlier rule stands; plans citing it owe rework")
	cmd.AddCommand(newDecideAcceptCommand(asJSON))
	return cmd
}

// newDecideAcceptCommand builds `decide accept <adr-id>`: the proposed →
// accepted move, stamped with the fixed words the person and the instant: never
// a git author name or login, since the commit that lands it already names its
// author. An agent
// may run it too: the commit's Assisted-by trailer is the disclosure, so
// the guard does not hold it as the person's own act (the product thinker's
// ruling of 2026-10-09, dcn-2610090000000001). Exit 0 when the record was
// accepted, 2 on every refusal, 1 on a fault reading or writing it; nothing is
// written on either.
func newDecideAcceptCommand(asJSON *bool) *cobra.Command {
	return &cobra.Command{
		Use: "accept <adr-id>",
		Long: "Accept a proposed architecture decision record: set `status: accepted` and stamp\n" +
			"`accepted_by` (the fixed words the person, never a git name or login) and `accepted_at` (the instant, UTC)\n" +
			"beneath it. Both id vintages resolve: adr-<yymmddHHMMSS><rrrr> and the hand-numbered adr-N.\n\n" +
			"Only a proposed record is accepted. A record that is already accepted, superseded or\n" +
			"deprecated is refused, so the stamp that says who accepted a decision is never\n" +
			"overwritten. Every byte of the record other than those three lines is left as it was.\n" +
			"An agent may run it; the commit's Assisted-by trailer discloses that it did.",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 1 {
				return exitWith(2, argCountCode(len(args), 1), "decide accept: one adr id is required — abcd decide accept <adr-id>")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := decideStoreRoot(cmd, decide.ADRsRelDir, "decision store")
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd decide accept", repoRoot); err != nil {
				return err
			}
			a, err := decide.Accept(repoRoot, args[0])
			if err != nil {
				code := acceptRefusalCode(err)
				exit := 2
				if code == refusal.None {
					exit = 1
				}
				return exitWith(exit, code, "decide accept: "+termsafe.Sanitize(scrubPaths(err)))
			}
			return render(cmd.OutOrStdout(), *asJSON, a, func(w io.Writer) {
				fmt.Fprint(w, renderAcceptance(a))
			})
		},
	}
}

// acceptRefusalCode is the code of an accept the core refused, refusal.None for
// a fault reading or writing the store, which exits 1.
func acceptRefusalCode(err error) refusal.Code {
	switch {
	case errors.Is(err, decide.ErrMalformedID), errors.Is(err, decide.ErrNotFound):
		return refusal.DecideUnknownADR
	case errors.Is(err, decide.ErrNotProposed):
		return refusal.DecideNotProposed
	case errors.Is(err, decide.ErrMalformedRecord):
		return refusal.DecideMalformedADR
	}
	return refusal.None
}

// renderAcceptance is the human view of an accepted decision. The acceptor's
// name is git configuration, not a value this binary built, so it is sanitised
// before it reaches a terminal.
func renderAcceptance(a decide.Acceptance) string {
	out := fmt.Sprintf("decision accepted — %s\n", a.ID)
	out += fmt.Sprintf("  record:      %s\n", a.Path)
	out += fmt.Sprintf("  accepted by: %s\n", termsafe.Sanitize(a.AcceptedBy))
	out += fmt.Sprintf("  accepted at: %s\n", a.AcceptedAt)
	return out
}

// mintADR is `abcd decide --adr "<title>"`: the ADR mint, unchanged from the
// bare form it had before decision 17.
func mintADR(cmd *cobra.Command, asJSON bool, title string) error {
	repoRoot, err := decideStoreRoot(cmd, decide.ADRsRelDir, "decision store")
	if err != nil {
		return err
	}
	if err := refuseSharedMainCheckout(cmd, "abcd decide --adr", repoRoot); err != nil {
		return err
	}
	d, err := decide.Create(repoRoot, title)
	if err != nil {
		return refused(2, refusal.DecideInvalidText, "decide: "+scrubPaths(err))
	}
	return render(cmd.OutOrStdout(), asJSON, d, func(w io.Writer) {
		fmt.Fprint(w, renderDecision(d))
		emitRedactionNote(w, d.Redacted, "")
	})
}

// recordDecision is `abcd decide "<text>"`: one decision record, written by
// the folder's one writer.
func recordDecision(cmd *cobra.Command, asJSON bool, text string, f decideFlags) error {
	repoRoot, err := decideStoreRoot(cmd, decisions.RelDir, "decisions folder")
	if err != nil {
		return err
	}
	if err := refuseSharedMainCheckout(cmd, "abcd decide", repoRoot); err != nil {
		return err
	}
	m, err := decideMeta(cmd, repoRoot, f)
	if err != nil {
		return err
	}
	d, err := decisions.RecordWith(repoRoot, text, m)
	if err != nil {
		if errors.Is(err, decisions.ErrInvalidField) {
			return refused(2, refusal.UsageInvalidFlagValue, "decide: "+scrubPaths(err)+" (nothing recorded)")
		}
		return exitWith(2, decideRefusalCode(err), "decide: "+scrubPaths(err))
	}
	renderHeld(cmd, asJSON, d)
	return render(cmd.OutOrStdout(), asJSON, d, func(w io.Writer) {
		fmt.Fprint(w, renderRecorded(d))
		emitRedactionNote(w, d.Redacted, "")
	})
}

// listDecisions is bare `abcd decide`: the folder counted by period, or with
// rows the folder newest first, one row each (decide_summary.go). A file the
// reader skipped is named on stderr, so a malformed record is never dropped in
// silence.
func listDecisions(cmd *cobra.Command, asJSON, rows, all bool) error {
	repoRoot, err := decideStoreRoot(cmd, decisions.RelDir, "decisions folder")
	if err != nil {
		return err
	}
	l, err := decisions.ReadListing(repoRoot)
	if err != nil {
		return exitWith(1, refusal.None, "decide: "+scrubPaths(err))
	}
	f := summaryFrame(cmd.ErrOrStderr(), false)
	for _, s := range l.Skipped {
		fmt.Fprintf(cmd.ErrOrStderr(), "abcd decide: skipped %s: %s\n", wholeField(f, s.Path), wholeField(f, s.Reason))
	}
	return render(cmd.OutOrStdout(), asJSON, l.Entries(), func(w io.Writer) {
		if rows {
			writeSummary(w, decideRowsSummary(l, all), false)
			return
		}
		adrs, err := decide.Count(repoRoot)
		if err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "abcd decide: the ADRs could not be counted: %s\n", wholeField(f, scrubPaths(err)))
		}
		writeSummary(w, decideSummary(l.Decisions, adrs, decideNow()), false)
	})
}

// renderRecorded is the human view of a recorded decision.
func renderRecorded(d decisions.Decision) string {
	out := fmt.Sprintf("decision recorded — %s\n", d.ID)
	out += fmt.Sprintf("  date:   %s\n", d.Date)
	out += fmt.Sprintf("  record: %s\n", d.Path)
	out += fmt.Sprintf("  %s\n", termsafe.Sanitize(d.Text))
	for _, kv := range [][2]string{
		{"door:   ", d.Door}, {"risk:   ", d.Risk}, {"reverse: ", d.Reverse}, {"files:  ", strings.Join(d.Files, ", ")},
		{"rule texts: ", ruleTextsShown(d)}, {"rule issue: ", d.RuleIssue},
		{"run:    ", d.Run}, {"intent: ", d.Intent}, {"agent:  ", d.Agent},
	} {
		if kv[1] != "" {
			out += fmt.Sprintf("  %s%s\n", kv[0], termsafe.Sanitize(kv[1]))
		}
	}
	if d.OnAuto {
		out += "  taken while the technical facilitator was on auto\n"
	}
	if d.HeldFor != "" {
		out += decideHeldLine + "\n"
	}
	return out
}

// ruleTextsShown is a recording's declaration as its own render says it.
func ruleTextsShown(d decisions.Decision) string {
	switch {
	case d.NoRuleText:
		return "none"
	case d.RuleTextsEdited:
		return strings.Join(d.RuleTexts, ", ") + " (edited on this branch)"
	}
	return strings.Join(d.RuleTexts, ", ")
}

// decideStoreRoot is the front door's first step: the checkout whose decision
// store the mint writes into, resolved from the working directory rather than
// taken to BE it.
//
// The verb used to hand os.Getwd() straight to decide.Create, which joins the
// store's relative directory onto whatever it is given and creates the tree. Run
// from a subdirectory that laid a SECOND store beneath it; run outside every
// repository it exited 0 and laid a complete ADR store in a plain directory,
// reporting a repo-relative path that reads exactly like the checkout store's
// (iss-2609091707224329). A decision filed either way reaches no gate, no
// release cut and no reader, and the durable record is the family where that
// costs most: the decision the record holds was never written anywhere else.
//
// gitutil.CheckoutRoot owns the resolution and both refusals — the same one the
// capture verbs resolve their ledger through, with only the store's noun
// differing. Refusing is the whole point outside a checkout: there is no
// decision store to address, and laying one where the caller stood is the defect
// rather than a lenient fallback. Nothing is written on a refusal, because the
// core is never reached.
//
// The stray-store note rides the same step, on stderr, exactly as the ledger's
// does: a resolution that silently steps over a store the defect already laid
// would leave those decisions where nothing will ever look again. It REPORTS and
// moves nothing.
func decideStoreRoot(cmd *cobra.Command, storeRel, noun string) (string, error) {
	wf := summaryFrame(cmd.ErrOrStderr(), false)
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, err := gitutil.CheckoutRoot(cwd, "the "+noun)
	if err != nil {
		return "", refused(2, refusal.DecideOutsideCheckout, "abcd decide: "+err.Error()+" (nothing written)")
	}
	for _, note := range strayStoreNotes(cwd, root, storeRel, noun) {
		fmt.Fprintf(cmd.ErrOrStderr(), "abcd decide: %s\n", wholeField(wf, note))
	}
	return root, nil
}

// renderDecision is the human view of a minted decision. Every value in it is
// core-owned — a validated slug, a minted id, a date derived from that id, and a
// path this binary built — except the title, which the core already passed
// through the canonical redactor before it reached the file.
func renderDecision(d decide.Decision) string {
	out := fmt.Sprintf("decision record minted — %s\n", d.ID)
	out += fmt.Sprintf("  title:  %s\n", d.Title)
	out += fmt.Sprintf("  date:   %s\n", d.Date)
	out += fmt.Sprintf("  record: %s\n", d.Path)
	out += fmt.Sprintf("  status: proposed — write the four sections, then run `abcd decide accept %s` when the decision is in force\n", d.ID)
	return out
}

// decideRefusalCode is the code of a decision record the core refused: a
// repository with no shared working tier, or a text with nothing to name the
// record by.
func decideRefusalCode(err error) refusal.Code {
	if errors.Is(err, decisions.ErrNoSharedTier) {
		return refusal.DecideMissingSharedTier
	}
	return refusal.DecideInvalidText
}
