package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/interview"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// planningTools are the tools the planning-interviewer's contract grants in a
// plain Terminal: it reads the record and edits it, as the host agent does
// (open question 4, decided (a)); Write is added by the loop for its receipt.
var planningTools = []string{"Read", "Edit", "Grep", "Glob"}

// planningSeed is what the planning interview opens from: the intent, where
// its record is, its folder, and the planning brief the pre-pass wrote, when
// there is one: the turn's copy of it, as each turn's seed names it.
type planningSeed struct {
	Intent        string `json:"intent"`
	Path          string `json:"path"`
	Bucket        string `json:"bucket"`
	PlanningBrief string `json:"planning_brief,omitempty"`
}

// planningOutcome is the planning interview's done: what the interview
// changed in the record.
type planningOutcome struct {
	Summary string `json:"summary"`
}

func parsePlanningOutcome(raw json.RawMessage) (planningOutcome, error) {
	var o planningOutcome
	if err := jsonstrict.Decode(raw, &o); err != nil {
		return o, err
	}
	if strings.TrimSpace(o.Summary) == "" {
		return o, errors.New("the summary is empty")
	}
	return o, nil
}

// planningInterviewResult is the verb's result: the record the role edited,
// what it says it changed, the answers record, and the readiness gate on the
// record as the interview left it.
type planningInterviewResult struct {
	Intent  string `json:"intent"`
	Path    string `json:"path"`
	Summary string `json:"summary"`
	// ChangedPaths are the paths the role changed, relative to the
	// repository's root: the intent's record, or none.
	ChangedPaths []string           `json:"changed_paths"`
	Record       string             `json:"answers_record"`
	Ready        intent.ReadyResult `json:"ready"`
}

// planningChangesRefusal is the verb's --json refusal when the role changed a
// path besides the intent's record: every path it changed, and the answers
// record kept.
type planningChangesRefusal struct {
	Intent       string   `json:"intent"`
	Refused      string   `json:"refused"`
	Message      string   `json:"message"`
	ChangedPaths []string `json:"changed_paths"`
	Record       string   `json:"answers_record,omitempty"`
}

// newIntentInterviewCommand is `abcd intent interview <itd-N>`: the planning
// interview in a plain Terminal (spc-2610030911534855). The
// planning-interviewer, on the runner the person routed it to, writes each
// question and edits the record with its contract's tools after each answer,
// as the host agent does; abcd draws each question and records each answer,
// then reports the readiness gate on the record. The role may change the
// intent's record and nothing else: a dispatch that changes any other path
// stops the interview, exit 1, naming each. The plan act stays the product
// thinker's, at the command line.
func newIntentInterviewCommand(asJSON *bool) *cobra.Command {
	var flags writtenFlags
	cmd := &cobra.Command{
		Use: "interview <itd-N> [--answers <file>] [--answered-in <place>]",
		Long: "Run the planning interview in a plain Terminal, with no host session: the planning-interviewer,\n" +
			"on the runner the person routed it to in their own machine's config, writes each question and edits\n" +
			"the intent record with the tools its contract grants; abcd draws each question, takes the answer,\n" +
			"and reports the readiness gate when the interview ends. With no route of the person's to a runner it\n" +
			"refuses before anything runs, writing nothing. Off a terminal the questions are answered from\n" +
			"--answers, by ordinal (Q1, Q2, ...). The plan act stays the product thinker's: `abcd intent plan`.",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 1 {
				return exitWith(2, argCountCode(len(args), 1), "abcd intent interview: one intent is expected — abcd intent interview <itd-N>")
			}
			if !recordid.ValidIntentID(args[0]) {
				return refused(2, refusal.IntentUnknownIntent, "abcd intent interview: the argument is not an intent id (itd-N) (it is not repeated here; nothing was run)")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd intent interview", repoRoot); err != nil {
				return err
			}
			id := args[0]
			corpus, err := intent.Load(repoRoot)
			if err != nil {
				return refused(2, refusal.IntentInvalidRequest, "abcd intent interview: "+termsafe.Sanitize(scrubPaths(err))+" (nothing was run)")
			}
			it, ok := corpus.Lookup(id)
			if !ok {
				return refused(2, refusal.IntentUnknownIntent, fmt.Sprintf("abcd intent interview: %s is not in any folder of the intent store (nothing was run)", id))
			}
			if it.Bucket != intent.BucketDrafts && it.Bucket != intent.BucketPlanned {
				return refused(2, refusal.IntentInvalidRequest, fmt.Sprintf("abcd intent interview: %s is %s; the planning interview runs on a draft or a planned intent (nothing was run)",
					id, termsafe.Sanitize(it.Bucket)))
			}
			seed := planningSeed{Intent: id, Path: it.Path, Bucket: it.Bucket}
			seedJSON, err := json.Marshal(seed)
			if err != nil {
				return err
			}
			// Only a brief that is not there is none: one abcd cannot read
			// would have its questions skipped without a word.
			brief := path.Join(intent.PlanningBriefsRelDir, id+".md")
			switch ok, err := interview.HasBrief(repoRoot, brief); {
			case err != nil:
				return refused(2, refusal.IntentInvalidRequest, "abcd intent interview: "+termsafe.Sanitize(scrubPaths(err))+
					"; its questions are never skipped, so make it readable, or move it away to run without it (nothing was run)")
			case !ok:
				brief = ""
			}
			var outcome *planningOutcome
			w := &interview.Written{
				Name: interview.Planning, Verb: "abcd intent interview", Role: interview.RolePlanningInterviewer,
				Target: id, Repo: repoRoot, Task: interview.PlanningTask, Done: interview.PlanningDone,
				Seed: seedJSON, PlanningBrief: brief,
				SeedWith: func(given string) (json.RawMessage, error) {
					s := seed
					s.PlanningBrief = given
					return json.Marshal(s)
				},
				SeedFiles: []string{filepath.ToSlash(it.Path), path.Dir(filepath.ToSlash(it.Path))},
				Tools:     planningTools, MayChange: []string{filepath.ToSlash(it.Path)},
				CheckDone: func(raw json.RawMessage) error {
					_, err := parsePlanningOutcome(raw)
					return err
				},
				Finish: func(raw json.RawMessage) (string, error) {
					o, err := parsePlanningOutcome(raw)
					if err != nil {
						return "", &finishError{err}
					}
					outcome = &o
					return "", nil
				},
			}
			res, err := runWrittenInterview(cmd, w, flags)
			recordRel := ""
			if res.Record != "" {
				recordRel = path.Join(interview.RecordsRel, filepath.Base(res.Record))
			}
			if err != nil {
				var fin *finishError
				if errors.As(err, &fin) {
					return exitWith(1, refusal.None, "abcd intent interview: "+termsafe.Sanitize(fin.err.Error()))
				}
				var ee *exitError
				if *asJSON && errors.As(err, &ee) && slices.ContainsFunc(res.Changed, func(p string) bool { return !slices.Contains(w.MayChange, p) }) {
					ref := planningChangesRefusal{Intent: id, Refused: "unexpected_changes", Message: ee.Msg, ChangedPaths: res.Changed, Record: recordRel}
					if rerr := renderRefused(cmd.OutOrStdout(), true, ref, nil); rerr != nil {
						return rerr
					}
					return exitWith(ee.Code, ee.ref, "")
				}
				return err
			}
			if outcome == nil {
				return exitWith(1, refusal.None, "abcd intent interview: the interview ended without an outcome")
			}
			// abcd's validation after the role's edits is the gate the host
			// path has: the readiness report on the record as it now stands,
			// judged as `abcd intent ready` and the build judge it, open
			// questions included, so READY here means the build will start
			// (iss-2610111759340919).
			ready, err := intent.ReadyWithQuestions(repoRoot, id)
			if err != nil {
				return refused(2, refusal.IntentInvalidRequest, "abcd intent interview: the record no longer reads after the interview: "+termsafe.Sanitize(scrubPaths(err)))
			}
			out := planningInterviewResult{Intent: id, Path: ready.Path, Summary: outcome.Summary, ChangedPaths: res.Changed, Record: recordRel, Ready: ready}
			if out.ChangedPaths == nil {
				out.ChangedPaths = []string{}
			}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				verdict := "READY"
				if !ready.Ready {
					verdict = "NOT READY"
				}
				fmt.Fprintf(w, "abcd intent interview — %s: the interview ended; the record is %s (%s)\n", id, verdict, termsafe.Sanitize(ready.Bucket))
				fmt.Fprintf(w, "  changed: %s\n", termsafe.Sanitize(outcome.Summary))
				for _, c := range ready.Checks {
					if !c.OK {
						fmt.Fprintf(w, "  %s: %s\n", c.Name, termsafe.Sanitize(c.Detail))
					}
				}
				if ready.Bucket == intent.BucketDrafts {
					fmt.Fprintf(w, "  next: read the changes in %s; the sign-off is the product thinker's: abcd intent plan %s\n", termsafe.Sanitize(ready.Path), id)
				} else {
					fmt.Fprintf(w, "  next: read the changes in %s\n", termsafe.Sanitize(ready.Path))
				}
			})
		},
	}
	flags.register(cmd, interview.Planning)
	return cmd
}
