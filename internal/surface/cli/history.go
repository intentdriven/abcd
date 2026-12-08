package cli

// The `history` sub-tree: the front door onto internal/core/history, abcd's
// native session-transcript store (adr-29).
//
// It lives in its own file because the store now has seven sub-verbs across
// three shapes — read (`list`, `show`, `staged`), redacting write (`capture`,
// `drain`, `ingest`) and repair (`migrate`) — and a sub-tree that size buried
// in the root command file is a file about several things.
//
// Everything here is formatting and operator interaction. The store's rules —
// what is redacted, which repository owns a transcript, whether an orphan is
// adopted — are core's, and the one thing this file must never do is decide any
// of them.

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/history"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// newHistoryCommand builds the `history` sub-tree over internal/core/history —
// the native session-transcript store (adr-29). `list`/`show` read; `capture`
// is the redacting write path. The per-repo store is keyed on the root-commit
// SHA resolved from cwd.
func newHistoryCommand(asJSON *bool) *cobra.Command {
	historyCmd := &cobra.Command{
		Use:  "history",
		Args: cobra.NoArgs,
		RunE: stateRunE(asJSON, bareHistory),
	}

	// capture — the redacting write path: read a raw transcript from a file
	// argument (or stdin with "-"/no arg), sanitise it through the scanner
	// (two-stage, fail-closed), and store the record. This is the ONLY path that
	// writes to the store; list/show never mutate.
	var session, kind, tool string
	var captureAll bool
	captureCmd := &cobra.Command{
		Use: "capture [<transcript-file> | - | --session <id> --all <path>...]",
		Args: func(cmd *cobra.Command, args []string) error {
			if captureAll {
				return nil // --all takes any number of source paths
			}
			return cobra.MaximumNArgs(1)(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if captureAll {
				return captureWholeSession(cmd, *asJSON, session, kind, tool, args)
			}
			repoRoot, rootSHA, err := historyStore(cmd)
			if err != nil {
				return err
			}
			src := "-"
			if len(args) == 1 {
				src = args[0]
			}
			res, err := captureTranscriptSource(cmd, repoRoot, rootSHA, src, session, kind, tool)
			if err != nil {
				return err
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				if !res.Wrote {
					fmt.Fprintf(w, "abcd history capture — %s already stored (no-op); redacted secrets=%d home=%d\n",
						res.Record.SessionID, res.Record.Secrets, res.Record.HomePaths)
					return
				}
				fmt.Fprintf(w, "abcd history capture — stored %s (%s)\n", res.Record.SessionID, recordSource(res.Record))
				fmt.Fprintf(w, "  path:     %s\n", termsafe.Sanitize(res.Record.Path))
				fmt.Fprintf(w, "  redacted: secrets=%d home=%d\n", res.Record.Secrets, res.Record.HomePaths)
				for _, l := range scanGapLines(res.ScanGap) {
					fmt.Fprintf(w, "  %s\n", l)
				}
			})
		},
	}
	captureCmd.Flags().StringVar(&session, "session", "", "session id for the record (default: transcript filename; required for stdin)")
	enumFlag(captureCmd.Flags(), &kind, "kind", "", "source route: ", history.Routes(),
		" (default native): native is abcd's own capture of the host's transcript, import another tool's export")
	captureCmd.Flags().StringVar(&tool, "tool", "", "source tool: the tool that produced the transcript, a lowercase slug (default host on a native capture; required on an import)")
	captureCmd.Flags().BoolVar(&captureAll, "all", false,
		"capture every transcript of the --session named — its main thread and each sub-agent — found under the paths given (default: ingest_roots)")
	historyCmd.AddCommand(captureCmd)

	// list — records newest-first for this repo, or one session's whole set.
	//
	// --session is ListForSession's front door (iss-2609091915475296). The core
	// could reach a session's main thread plus every sub-agent it spawned from
	// the session identifier alone, and nothing an operator could type did: the
	// only route was this verb's --json output plus hand-filtering on a field
	// the plugin page did not document. It belongs on `list` rather than on
	// `show` because `list` is the SET verb and `show` deliberately answers with
	// one record — a session names its spine there, and that is a decision, not
	// a gap.
	var listSession string
	listCmd := &cobra.Command{
		Use:  "list",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repoRoot, rootSHA, err := historyStore(cmd)
			if err != nil {
				return err
			}
			records, err := historyRecords(repoRoot, rootSHA, listSession)
			if err != nil {
				return err
			}
			// An empty store is an empty LIST in JSON, not bare `null`: the
			// command doc promises "an empty list means no transcripts", and a
			// consumer that iterates the value should get [], as every other
			// --json verb's collection does.
			if records == nil {
				records = []history.Record{}
			}
			// The path field is absolute and home-rooted; redact the home root to ~
			// in this success envelope (JSON and text) before it is marshalled.
			for k := range records {
				records[k].Path = fsutil.RedactHome(records[k].Path)
			}
			return render(cmd.OutOrStdout(), *asJSON, records, func(w io.Writer) {
				if len(records) == 0 {
					// An empty set for a NAMED session says which session, so a
					// mistyped identifier cannot read as a repo with no
					// transcripts.
					if listSession != "" {
						fmt.Fprintf(w, "abcd history — no transcript stored for session %s in this repo\n", termsafe.Sanitize(listSession))
						return
					}
					fmt.Fprintln(w, "abcd history — no transcripts stored for this repo")
					return
				}
				for _, r := range records {
					fmt.Fprintf(w, "%s  %s  %s  redacted secrets=%d home=%d\n",
						r.CapturedAt.Format("2006-01-02T15:04:05Z"), recordWho(r), recordSource(r), r.Secrets, r.HomePaths)
				}
				if listSession != "" {
					fmt.Fprintf(w, "\n%d record(s) for session %s — the main thread first, then every sub-agent it spawned.\n",
						len(records), termsafe.Sanitize(listSession))
				}
				// The session-separation line, over the whole store whatever the
				// listing selected: the property is the store's, not a session's
				// (adr-2609021016275803). The JSON stays an array, so it carries no
				// such line and a consumer of it is untouched.
				if rep, err := history.SessionSeparation(repoRoot, rootSHA); err == nil {
					fmt.Fprintf(w, "\n%s\n", termsafe.Sanitize(rep.Summary()))
				}
			})
		},
	}
	listCmd.Flags().StringVar(&listSession, "session", "",
		"list one session's whole set — its main-thread record and every sub-agent it spawned, main thread first")
	historyCmd.AddCommand(listCmd)

	// separation — the session-separation check (adr-2609021016275803,
	// spc-2609020626045177). Read-only, and reads record metadata only. A
	// retained transcript carrying the reading stamp and the scribe stamp of one
	// run is a finding, so the verb exits 1 after rendering it; the property held
	// for what was seen, and the property unobserved, both exit 0 and say which.
	historyCmd.AddCommand(&cobra.Command{
		Use:   "separation",
		Short: "Report whether any retained transcript held both a reading and the ledger of one run",
		Long: "Report whether any retained transcript held both a reading and the ledger of one run, from\n" +
			"record metadata alone. The store is resolved as every history read resolves it: a missing\n" +
			"store is created and a legacy corpus moved into it. A transcript that held both is a finding:\n" +
			"each is named and the verb exits 1. Outside a git checkout with a commit it refuses.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repoRoot, rootSHA, err := historyStore(cmd)
			if err != nil {
				return err
			}
			rep, err := history.SessionSeparation(repoRoot, rootSHA)
			if err != nil {
				return err
			}
			if err := render(cmd.OutOrStdout(), *asJSON, rep, func(w io.Writer) {
				fmt.Fprintf(w, "abcd history — %s\n", termsafe.Sanitize(rep.Summary()))
			}); err != nil {
				return err
			}
			if len(rep.Violations) > 0 {
				return &exitError{Code: 1}
			}
			return nil
		},
	})

	// staged — what ended but is not yet stored. This is the outcome axis the
	// store never had: before staging existed, "absent from the store" spanned
	// never-ended, ended-before-the-store-existed and ended-and-lost, and nothing
	// could tell them apart. A staged entry says exactly one thing.
	var stagedAllRepos bool
	var stagedRootSHA string
	stagedCmd := &cobra.Command{
		Use:  "staged",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// --all-repos answers the question no per-repo listing can
			// (iss-2609090722466403): the repository whose raw transcripts grow
			// without bound is the one nobody opens, so the verb that reports
			// the backlog must have a form that does not need the operator to
			// be standing in it. It is a survey — counts, sizes, names — and
			// never another repository's session ids or paths.
			//
			// It resolves no root SHA at all, which is deliberate: run from
			// anywhere, including outside a git repository, it still answers.
			if stagedAllRepos {
				if stagedRootSHA != "" {
					return fmt.Errorf("history staged: --all-repos and --root-sha name different views; pass one")
				}
				return renderBacklogSurvey(cmd, *asJSON)
			}
			repoRoot, rootSHA, err := historyStoreByRootSHA(cmd, "history staged", stagedRootSHA)
			if err != nil {
				return err
			}
			staged, err := history.ListStaged(repoRoot, rootSHA)
			if err != nil {
				return err
			}
			// Quarantined transcripts are raw bytes on the same disk under the
			// same 0o700, so a listing that omitted them would under-report
			// exactly the transcripts that will never leave on their own.
			quarantined, qerr := history.ListQuarantined(repoRoot, rootSHA)
			if qerr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(),
					"abcd history: the quarantine directory is unreadable (%s)\n",
					termsafe.Sanitize(fsutil.RedactHome(qerr.Error())))
			}
			for k := range quarantined {
				quarantined[k].Path = fsutil.RedactHome(quarantined[k].Path)
				quarantined[k].SidecarPath = fsutil.RedactHome(quarantined[k].SidecarPath)
				quarantined[k].ReasonPath = fsutil.RedactHome(quarantined[k].ReasonPath)
				quarantined[k].Reason = fsutil.RedactHome(quarantined[k].Reason)
			}
			// The gap marker is the answer to a question an empty listing
			// cannot: a harness that fires SubagentStop without an
			// agent_transcript_path stages nothing, and "no sub-agent
			// transcripts" then reads as "this session delegated nothing"
			// rather than "this harness cannot deliver them".
			gap, hasGap, gapErr := history.SubagentGap(repoRoot, rootSHA)
			if gapErr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(),
					"abcd history: the sub-agent payload marker is unreadable (%s)\n",
					termsafe.Sanitize(gapErr.Error()))
			}
			// The stage-miss marker counts transcripts a staging hook read and
			// could not stage (iss-2610051434156079): the hook exits 0, so this
			// is the only place the person can see such a loss.
			miss, hasMiss, missErr := history.StageMiss(repoRoot, rootSHA)
			if missErr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(),
					"abcd history: the stage-miss marker is unreadable (%s)\n",
					termsafe.Sanitize(missErr.Error()))
			}
			// The lines a sub-agent's stop kept, and its start hook's failures:
			// both hooks' stderr is seen by nobody (spc-2611251757228271).
			lines, hasLines, linesErr := history.ReadSubagentLines(repoRoot, rootSHA)
			if linesErr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(),
					"abcd history: the record of sub-agents' readings is unreadable (%s)\n",
					termsafe.Sanitize(fsutil.RedactHome(linesErr.Error())))
			}
			if staged == nil {
				staged = []history.Staged{}
			}
			// Every path in the envelope is absolute and home-rooted — the
			// staged copy, the sidecar beside it, and the harness file the
			// bytes were read from — so all three are redacted, not just the
			// one that existed when this verb was written.
			for k := range staged {
				staged[k].Path = fsutil.RedactHome(staged[k].Path)
				staged[k].SidecarPath = fsutil.RedactHome(staged[k].SidecarPath)
				staged[k].SourcePath = fsutil.RedactHome(staged[k].SourcePath)
			}
			// The JSON envelope stays the array it has always been: a
			// consumer that iterates it must keep working. The markers are
			// per-repo facts rather than staged entries, so the human render
			// carries them after the list, and under --json they go to stderr,
			// where an agent reading the array still sees a lost transcript
			// (iss-2610051434156079).
			// Transcripts session-end left pending belong to no repository
			// yet, so none of them is in the list; the count says they exist
			// (iss-2610241519088123).
			pending, _ := history.ListPending()
			notes := func(w io.Writer) {
				if len(pending) > 0 {
					fmt.Fprintf(w, "\nNOTE: %d ended session transcript(s) on this machine are not yet filed in any repository's store; `abcd history drain` or the next session start files each one it can, and names any it cannot, which `abcd history discard --pending <file> --dry-run`, then the same call with --yes, removes.\n", len(pending))
				}
				if hasGap {
					fmt.Fprintf(w, "\nNOTE: this harness fired %s %d time(s) without an agent_transcript_path (first %s). No sub-agent transcript can be captured on it, so an empty sub-agent corpus here is the harness, not the sessions.\n",
						termsafe.Sanitize(orDefault(gap.Event, "SubagentStop")), gap.Count,
						gap.FirstSeen.Format("2006-01-02T15:04:05Z"))
				}
				if hasMiss {
					fmt.Fprintf(w, "\nNOTE: %d transcript(s) were read but could not be staged, so they are not in this store (first %s, last %s, %s: %s).\n",
						miss.Count, miss.FirstSeen.Format("2006-01-02T15:04:05Z"), miss.LastSeen.Format("2006-01-02T15:04:05Z"),
						termsafe.Sanitize(miss.LastWho), termsafe.Sanitize(fsutil.RedactHome(miss.LastReason)))
					if !miss.EarlierLostAt.IsZero() {
						fmt.Fprintf(w, "NOTE: the count starts at %s, when an unreadable record of earlier misses was replaced; misses before then are not counted.\n",
							miss.EarlierLostAt.Format("2006-01-02T15:04:05Z"))
					}
				}
				if hasLines {
					fmt.Fprintf(w, "\nNOTE: %d sub-agent line(s) kept (first %s, last %s); the newest %d:\n",
						lines.Count, lines.FirstSeen.Format("2006-01-02T15:04:05Z"), lines.LastSeen.Format("2006-01-02T15:04:05Z"), len(lines.Lines))
					for _, l := range slices.Backward(lines.Lines) {
						fmt.Fprintf(w, "%s  %s\n", l.At.Format("2006-01-02T15:04:05Z"), subagentLineText(l))
					}
					if !lines.EarlierLostAt.IsZero() {
						fmt.Fprintf(w, "NOTE: the count starts at %s, when an unreadable record of earlier lines was replaced; lines before then are not counted.\n",
							lines.EarlierLostAt.Format("2006-01-02T15:04:05Z"))
					}
				}
			}
			if *asJSON {
				notes(cmd.ErrOrStderr())
			}
			return render(cmd.OutOrStdout(), *asJSON, staged, func(w io.Writer) {
				defer notes(w)
				if len(staged) == 0 && len(quarantined) == 0 {
					if hasMiss || len(pending) > 0 {
						fmt.Fprintln(w, "abcd history — nothing staged")
					} else {
						fmt.Fprintln(w, "abcd history — nothing staged; every ended session is stored")
					}
					return
				}
				for _, s := range staged {
					who := termsafe.Sanitize(s.SessionID)
					if s.AgentID != "" {
						who += " agent " + termsafe.Sanitize(s.AgentID)
						if s.AgentType != "" {
							who += " (" + termsafe.Sanitize(s.AgentType) + ")"
						}
					}
					state := "awaiting redaction"
					if s.Overdue {
						// The age is stated on the entry rather than only in
						// the summary, because the reader deciding what to do
						// needs to know WHICH file has been sitting there.
						state = "OVERDUE (staged more than " + history.StagedTTL.String() + " ago), awaiting redaction"
					}
					if s.Err != "" {
						state = "NOT DRAINABLE: " + termsafe.Sanitize(s.Err)
					}
					// The file name is the operand `history discard` takes, so the
					// listing names it, as the quarantine block below does.
					fmt.Fprintf(w, "%s  %s  %d bytes  %s  %s\n",
						s.StagedAt.Format("2006-01-02T15:04:05Z"), who, s.Bytes,
						termsafe.Sanitize(filepath.Base(s.Path)), state)
				}
				if len(staged) > 0 {
					fmt.Fprintf(w, "\n%d staged transcript(s) hold UNREDACTED text until drained; run `abcd history drain`.\n", len(staged))
				}
				if len(quarantined) == 0 {
					return
				}
				// Quarantine is reported as its own block and in its own
				// words. A quarantined transcript is NOT waiting for anything:
				// no drain will retry it, no age will clear it, and the only
				// thing that changes its state is a person deciding. Folding it
				// into the staged list above would file it under "awaiting
				// redaction", which is the one thing it is not.
				fmt.Fprintf(w, "\nQUARANTINED — these can never be redacted; nothing will retry them:\n")
				var qbytes int64
				for _, q := range quarantined {
					who := termsafe.Sanitize(q.SessionID)
					if q.AgentID != "" {
						who += " agent " + termsafe.Sanitize(q.AgentID)
					}
					reason := termsafe.Sanitize(orDefault(q.Reason, q.Err))
					fmt.Fprintf(w, "%s  %s  %d bytes  %s\n    %s\n",
						q.QuarantinedAt.Format("2006-01-02T15:04:05Z"), who, q.Bytes,
						termsafe.Sanitize(filepath.Base(q.Path)), reason)
					qbytes += q.Bytes
				}
				fmt.Fprintf(w, "\n%d quarantined transcript(s) hold %d bytes of UNREDACTED text indefinitely. Read one, then remove it deliberately: `abcd history discard <file> --dry-run` shows what goes, then `abcd history discard <file> --yes` deletes it.\n",
					len(quarantined), qbytes)
			})
		},
	}
	stagedCmd.Flags().BoolVar(&stagedAllRepos, "all-repos", false,
		"survey every repository in the store, not just this one")
	stagedCmd.Flags().StringVar(&stagedRootSHA, "root-sha", "",
		"list the pile of the repository with this root-commit SHA, with no checkout to stand in (one whose checkout is gone)")
	historyCmd.AddCommand(stagedCmd)

	// drain — finish the capture SessionStart bounded. Unbudgeted by design: the
	// interactive budget exists to protect a session start, and this verb is the
	// explicit ask, so it runs the backlog to completion.
	historyCmd.AddCommand(&cobra.Command{
		Use:  "drain",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repoRoot, rootSHA, err := historyStore(cmd)
			if err != nil {
				return err
			}
			// What session-end left pending is filed first, so a transcript
			// of this repository's that no start has placed yet is drained
			// too (iss-2610241519088123).
			for _, n := range placePendingNotices() {
				fmt.Fprintln(cmd.ErrOrStderr(), n)
			}
			res, err := drainEverything(repoRoot, rootSHA, history.DrainBudget{})
			if err != nil {
				return err
			}
			if res.Captured == nil {
				res.Captured = []history.Record{}
			}
			for k := range res.Captured {
				res.Captured[k].Path = fsutil.RedactHome(res.Captured[k].Path)
			}
			for k := range res.Failed {
				res.Failed[k].Path = fsutil.RedactHome(res.Failed[k].Path)
			}
			res.KeepFault = fsutil.RedactHome(res.KeepFault)
			// The drain streams (internal/core/surface/next.go): its report is
			// its closing summary only when everything staged was stored, and
			// otherwise the refusal below follows it, so it carries the next
			// steps only then (spc-2610301431108175 step 6).
			emit := renderFinal
			if len(res.Failed) > 0 {
				emit = render
			}
			renderErr := emit(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				if len(res.Captured) == 0 && len(res.Failed) == 0 {
					fmt.Fprintln(w, "abcd history — nothing staged; nothing to drain")
					// A fault keeping a part is said even then: the
					// entry it met may have been stored meanwhile.
					if l := keepFaultLine(res, false); l != "" {
						fmt.Fprintln(w, l)
					}
					return
				}
				for _, r := range res.Captured {
					fmt.Fprintf(w, "stored  %s  redacted secrets=%d home=%d\n",
						termsafe.Sanitize(r.SessionID), r.Secrets, r.HomePaths)
				}
				for _, f := range res.Failed {
					fmt.Fprintf(w, "FAILED  %s  %s\n  raw transcript kept (unredacted): %s\n",
						termsafe.Sanitize(f.SessionID), termsafe.Sanitize(f.Err), termsafe.Sanitize(f.Path))
				}
				for _, l := range scanGapLines(res.ScanGap) {
					fmt.Fprintln(w, l)
				}
				if l := keepFaultLine(res, false); l != "" {
					fmt.Fprintln(w, l)
				}
			})
			if renderErr != nil {
				return renderErr
			}
			// A drain that could not store something must not exit 0: this verb is
			// the remedy the SessionStart notice points at, and a silent success
			// here would leave the user believing the backlog cleared.
			if len(res.Failed) > 0 {
				return fmt.Errorf("history: %d staged transcript(s) could not be stored", len(res.Failed))
			}
			return nil
		},
	})

	// show <session-id-or-filename> — metadata + redacted body of one record.
	historyCmd.AddCommand(&cobra.Command{
		Use:  "show <session-id-or-filename>",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, rootSHA, err := historyStore(cmd)
			if err != nil {
				return err
			}
			rec, body, err := history.Read(repoRoot, rootSHA, args[0])
			if err != nil {
				return err
			}
			// Redact the home root out of the absolute stored path in this success
			// envelope (JSON and the text path line) before it is rendered.
			rec.Path = fsutil.RedactHome(rec.Path)
			out := struct {
				history.Record
				Body string `json:"body"`
			}{Record: rec, Body: string(body)}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				// The stored transcript body is untrusted (it may have ingested
				// hostile fetched pages or target-repo files); capture redacts
				// only secrets/home paths, so neutralise terminal-control bytes
				// here before they reach the terminal. SanitizeBlock keeps the
				// transcript's line structure. The metadata fields are validated
				// at write time but not re-validated on the read path, so pass
				// them through too.
				fmt.Fprintf(w, "session:    %s\n", termsafe.Sanitize(rec.SessionID))
				// A sub-agent's record names the agent and its KIND, so a reader
				// can tell what produced the transcript they are holding without
				// reading the JSON (iss-2609091915475296). A main-thread record
				// prints none of these lines: every lineage field is empty on
				// one, which is also exactly how a schema-1 record parses.
				if rec.AgentID != "" {
					fmt.Fprintf(w, "agent:      %s\n", agentWho(rec))
					if rec.ParentAgentID != "" {
						fmt.Fprintf(w, "parent:     %s\n", termsafe.Sanitize(rec.ParentAgentID))
					}
					if rec.SpawnDepth > 0 {
						fmt.Fprintf(w, "depth:      %d\n", rec.SpawnDepth)
					}
					// The whole session's set is one command away, and a reader
					// holding one branch is the reader who wants it.
					fmt.Fprintf(w, "siblings:   abcd history list --session %s\n", termsafe.Sanitize(rec.SessionID))
				}
				fmt.Fprintf(w, "captured:   %s\n", rec.CapturedAt.Format("2006-01-02T15:04:05Z"))
				fmt.Fprintf(w, "source:     %s\n", recordSource(rec))
				fmt.Fprintf(w, "path:       %s\n", termsafe.Sanitize(rec.Path))
				fmt.Fprintf(w, "redacted:   secrets=%d home=%d\n", rec.Secrets, rec.HomePaths)
				fmt.Fprintln(w, "---")
				fmt.Fprint(w, termsafe.SanitizeBlock(string(body)))
			})
		},
	})

	// discard — the ONE door in abcd that destroys a transcript nothing has
	// stored (iss-2609090722466403).
	//
	// It exists because quarantine without an exit is a room with no door: a
	// transcript the fail-closed scanner will never pass would otherwise sit
	// unredacted on disk forever with no legitimate way to be rid of it, and an
	// operator with no sanctioned removal reaches for `rm` on a directory whose
	// neighbouring files (the sidecar, the reason note, the lock) they have no
	// reason to know about.
	//
	// The confirmation lives HERE and not in core, and that is the whole shape
	// of the boundary: core.Discard deletes whatever it is told to delete and
	// neither prompts nor prints, and this verb is where the human decision is
	// taken and refused without --yes. Nothing in abcd calls Discard except a
	// person typing this.
	//
	// --root-sha names the repository by its root commit instead of the
	// working directory, so a pile whose checkout was deleted, which no drain
	// can ever redact, still has a way out (iss-2609091717146700). It is the
	// same per-file act under the same --yes; it only changes which store's
	// file is named.
	//
	// The real run follows a dry run (iss-2611281623098395): --dry-run names
	// every path the discard would delete and deletes nothing, needs no --yes,
	// and writes the receipt the real run consumes. A discard from a checkout
	// keeps it in that checkout's local tier; one by --root-sha or --pending
	// acts on no checkout and keeps it in abcd's home.
	var discardYes, discardDryRun bool
	var discardRootSHA string
	var discardPending bool
	discardCmd := &cobra.Command{
		Use:  "discard <staged-filename> --yes [--dry-run]",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if discardPending && discardRootSHA != "" {
				return fmt.Errorf("history discard: --pending names the machine's pending transcripts, which belong to no repository; --root-sha cannot apply")
			}
			var repoRoot, rootSHA string
			if !discardPending {
				var err error
				repoRoot, rootSHA, err = historyStoreByRootSHA(cmd, "history discard", discardRootSHA)
				if err != nil {
					return err
				}
			}
			if !discardYes && !discardDryRun {
				// Named, not merely refused: the operator is being asked to
				// confirm the destruction of the only copy of something, and a
				// refusal that did not say WHAT would be confirmed is not a
				// confirmation. It is named by its position on the command
				// line the operator typed, never by repeating the text.
				return errors.New("history discard: the staged file the first argument names (not repeated here) holds the only copy of an unredacted transcript and deleting it is irreversible; run it with --dry-run to see what it deletes, then pass --yes to confirm (`abcd history staged` shows what each file is)")
			}
			discard := func() (history.DiscardResult, error) { return history.Discard(repoRoot, rootSHA, args[0]) }
			plan := func() (history.DiscardResult, dryrun.Plan, error) {
				return history.PlanDiscard(repoRoot, rootSHA, args[0])
			}
			if discardPending {
				// A transcript session-end left pending that no start could
				// file (iss-2610241519088123).
				discard = func() (history.DiscardResult, error) { return history.DiscardPending(args[0]) }
				plan = func() (history.DiscardResult, dryrun.Plan, error) { return history.PlanDiscardPending(args[0]) }
			}
			planned, p, err := plan()
			if err != nil {
				return err
			}
			// A discard by --root-sha or --pending acts on no checkout.
			gateRoot := repoRoot
			if discardRootSHA != "" || discardPending {
				gateRoot = ""
			}
			gate, err := newPreviewGate(cmd, args, gateRoot, p)
			if err != nil {
				return err
			}
			// The file is named by its position, never repeated (see the
			// --yes refusal above).
			gate.again = strings.Replace(gate.again, " "+previewQuote(args[0]), " <staged-filename>", 1)
			if discardDryRun {
				r, err := gate.record()
				if err != nil {
					return err
				}
				redactDiscard(&planned)
				return renderPreview(cmd.OutOrStdout(), *asJSON, "", gate, planned, p, r, func(w io.Writer) {
					fmt.Fprintf(w, "  %d bytes of unredacted transcript would be deleted, unrecoverably; the real run takes --yes\n", planned.Bytes)
				})
			}
			if err := gate.admit(); err != nil {
				return err
			}
			res, err := discard()
			if err != nil {
				return err
			}
			redactDiscard(&res)
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				fmt.Fprintf(w, "abcd history discard — deleted %d bytes of unredacted transcript, unrecoverably\n", res.Bytes)
				for _, r := range res.Removed {
					fmt.Fprintf(w, "  removed: %s\n", termsafe.Sanitize(r))
				}
			})
		},
	}
	discardCmd.Flags().BoolVar(&discardYes, "yes", false, "confirm the irreversible deletion of an unredacted transcript")
	discardCmd.Flags().BoolVar(&discardDryRun, "dry-run", false, previewFlagUsage+"; it needs no --yes")
	discardCmd.Flags().StringVar(&discardRootSHA, "root-sha", "",
		"discard from the repository with this root-commit SHA, with no checkout to stand in (one whose checkout is gone)")
	discardCmd.Flags().BoolVar(&discardPending, "pending", false,
		"discard a transcript session-end left pending that no session start could file in a store")
	historyCmd.AddCommand(discardCmd)

	historyCmd.AddCommand(newHistoryMigrateCommand(asJSON))
	historyCmd.AddCommand(newHistoryResweepCommand(asJSON))
	historyCmd.AddCommand(newHistoryIngestCommand(asJSON))
	historyCmd.AddCommand(newHistoryReconstructCommand(asJSON))

	return historyCmd
}

// redactDiscard puts a discard's paths in the home-relative form output
// carries.
func redactDiscard(res *history.DiscardResult) {
	res.Path = fsutil.RedactHome(res.Path)
	for k := range res.Removed {
		res.Removed[k] = fsutil.RedactHome(res.Removed[k])
	}
}

// captureWholeSession is `history capture --session <id> --all`: the
// write-side twin of `list --session`, so a run captures its own session — the
// main thread and every sub-agent it spawned — in one call instead of listing
// the harness's files by hand (iss-2609202046145653).
//
// It is an ingest scoped to one session, into THIS repository's store. The
// transcripts are found by what their lines say, never by where a host keeps
// them: the sources are the paths given, or the ingest_roots this repository
// declares, exactly as for ingest. Placement is ingest's too, so a transcript of
// the session that some other repository owns is reported, not stored here.
func captureWholeSession(cmd *cobra.Command, asJSON bool, session, kind, tool string, sources []string) error {
	if session == "" {
		return fmt.Errorf("history capture: --all captures one named session; pass --session <id>")
	}
	if kind != "" && kind != history.RouteNative {
		return errors.New("history capture: --all stores native transcripts only; a --kind other than native cannot apply (the value given is not repeated here)")
	}
	if tool != "" {
		return errors.New("history capture: --all stores the host's own transcripts; --tool cannot apply (the value given is not repeated here)")
	}
	repoRoot, rootSHA, err := historyStore(cmd)
	if err != nil {
		return err
	}
	cfg, err := history.LoadConfig(repoRoot)
	if err != nil {
		return err
	}
	if len(sources) == 0 {
		sources = cfg.IngestRoots
	}
	if len(sources) == 0 {
		return fmt.Errorf("history capture: --all needs the paths to look under; name them, or declare ingest_roots in %s", history.ConfigRelPath)
	}
	dest := history.Destination{RepoRoot: repoRoot, RootSHA: rootSHA}
	res, err := history.Ingest(dest, sources, history.IngestOptions{
		Adopt:   cfg.AdoptProjects,
		Lineage: harnessLineage(sources),
		Session: session,
	})
	if err != nil {
		return err
	}
	redactIngestPaths(&res)
	return render(cmd.OutOrStdout(), asJSON, res, func(w io.Writer) {
		renderHistoryIngest(w, "capture --all", dest, res)
		if len(res.Captured) == 0 && len(res.Failed) == 0 && len(res.Skipped) == 0 && len(res.Orphans) == 0 {
			fmt.Fprintf(w, "no transcript of session %s was found under the paths given\n", termsafe.Sanitize(session))
		}
	})
}

// historyRecords reads the whole repo's records, or one session's whole set when
// a session was named.
//
// The branch lives here rather than in the RunE body so the verb has one result
// to render either way, and so the choice between the store's two read seams is
// stated once: List is every record, ListForSession is the main thread plus every
// sub-agent of one session, main thread first.
func historyRecords(repoRoot, rootSHA, sessionID string) ([]history.Record, error) {
	if sessionID != "" {
		return history.ListForSession(repoRoot, rootSHA, sessionID)
	}
	return history.List(repoRoot, rootSHA)
}

// recordSource renders where one record's transcript came from: the route it
// reached the store by, then the tool that produced it. A record whose
// frontmatter names no tool renders the route alone.
func recordSource(r history.Record) string {
	if r.SourceTool == "" {
		return termsafe.Sanitize(r.SourceKind)
	}
	return termsafe.Sanitize(r.SourceKind) + " (" + termsafe.Sanitize(r.SourceTool) + ")"
}

// recordWho renders WHO produced one record: the session, and on a sub-agent's
// record the agent and its kind too.
//
// It mirrors the `staged` listing's idiom deliberately — a staged entry and the
// stored record it becomes must not describe the same sub-agent in two different
// shapes.
func recordWho(r history.Record) string {
	who := termsafe.Sanitize(r.SessionID)
	if r.AgentID == "" {
		return who
	}
	return who + " " + agentWho(r)
}

// agentWho renders a sub-agent's identity: the agent id and its type.
//
// An agent id with no type is reported as unknown rather than left blank. That
// is a real state and not an omission — a record captured with no sidecar to
// attribute it carries `spawn_attribution: unattributed` — and a blank would read
// as a record nobody bothered to label.
func agentWho(r history.Record) string {
	kind := "type unknown"
	if r.AgentType != "" {
		kind = termsafe.Sanitize(r.AgentType)
	}
	return "agent " + termsafe.Sanitize(r.AgentID) + " (" + kind + ")"
}

// historyStoreByRootSHA is historyStore, or, given a root SHA, that
// repository's store in the user-level corpus with no checkout at all: the
// way to reach a pile whose checkout was deleted (iss-2609091717146700). The
// key must already hold something staged or quarantined, so a mistyped SHA is
// refused rather than creating an empty store for it.
func historyStoreByRootSHA(cmd *cobra.Command, verb, rootSHA string) (string, string, error) {
	if rootSHA == "" {
		return historyStore(cmd)
	}
	repos, err := history.SurveyBacklog()
	if err != nil {
		return "", "", err
	}
	for _, b := range repos {
		if b.RootSHA == rootSHA {
			if err := printStoreNotes(cmd, "", rootSHA); err != nil {
				return "", "", err
			}
			return "", rootSHA, nil
		}
	}
	return "", "", fmt.Errorf("%s: no repository in this machine's store with the --root-sha given (not repeated here) holds a staged or quarantined transcript; `abcd history staged --all-repos` lists the ones that do",
		verb)
}

// orphanedPileNotice names one pile whose checkout is gone: what it is, how
// much, why nothing will clear it, and the exact commands that remove it. It
// carries the repository's name and root SHA and no session id or path from
// it, like every cross-repository notice. Nothing is deleted here: a checkout
// that only moved reads as gone too, and the judgement is the person's.
func orphanedPileNotice(b history.RepoBacklog) string {
	name := termsafe.Sanitize(b.Name)
	if name == "" {
		name = "(unnamed)"
	}
	return fmt.Sprintf(
		"abcd: repository %s (root %s) is gone from this machine: its recorded checkout no longer exists, and it left %s of UNREDACTED transcript text (%d staged, %d quarantined) that no drain can ever redact, because the drain needs that repository's own redaction settings. If the checkout only moved, open a session in it and the drain runs. Otherwise list the pile with `abcd history staged --root-sha %s`, then remove each file: `abcd history discard --root-sha %s <file> --dry-run` shows what goes, then `abcd history discard --root-sha %s <file> --yes` deletes it.",
		name, b.RootSHA[:12], humanBytes(int(b.Total())), b.Staged, b.Quarantined, b.RootSHA, b.RootSHA, b.RootSHA)
}

// renderBacklogSurvey renders `history staged --all-repos`: every repository in
// the store that is holding unredacted transcript text.
//
// It reports COUNTS, SIZES and repository NAMES and nothing else. The reader is
// standing in one repository and being told about others, and a store whose
// premise is that transcripts are redacted before they are readable should not
// spill one repository's session ids into another repository's terminal to make
// a summary richer. Whoever needs the detail runs the verb in that repository.
func renderBacklogSurvey(cmd *cobra.Command, asJSON bool) error {
	repos, err := history.SurveyBacklog()
	if err != nil {
		return err
	}
	if repos == nil {
		repos = []history.RepoBacklog{}
	}
	return render(cmd.OutOrStdout(), asJSON, repos, func(w io.Writer) {
		if len(repos) == 0 {
			fmt.Fprintln(w, "abcd history — no repository in this store is holding unredacted transcript text")
			return
		}
		var total int64
		var overdue, quarantined int
		for _, b := range repos {
			name := termsafe.Sanitize(b.Name)
			if name == "" {
				name = "(unregistered)"
			}
			line := fmt.Sprintf("%s  %s  %d staged (%s)", b.RootSHA[:12], name, b.Staged, humanBytes(int(b.StagedBytes)))
			if b.Overdue > 0 {
				line += fmt.Sprintf("  %d OVERDUE", b.Overdue)
			}
			if b.Quarantined > 0 {
				line += fmt.Sprintf("  %d quarantined (%s)", b.Quarantined, humanBytes(int(b.QuarantinedBytes)))
			}
			if !b.OldestStagedAt.IsZero() {
				line += "  oldest " + b.OldestStagedAt.Format("2006-01-02")
			}
			if b.Orphaned {
				line += "  ORPHANED (checkout gone)"
			}
			fmt.Fprintln(w, line)
			total += b.Total()
			overdue += b.Overdue
			quarantined += b.Quarantined
		}
		fmt.Fprintf(w, "\n%d repositor(y/ies) hold %s of UNREDACTED transcript text.\n", len(repos), humanBytes(int(total)))
		if overdue > 0 {
			fmt.Fprintf(w, "%d staged transcript(s) are past the %s limit. A drain only runs in the repository that owns them: open a session there, or run `abcd history drain` from it.\n",
				overdue, history.StagedTTL)
		}
		if quarantined > 0 {
			fmt.Fprintf(w, "%d transcript(s) can never be redacted and will never leave on their own; `abcd history discard` is the only thing that removes them.\n", quarantined)
		}
		for _, b := range repos {
			if b.Orphaned {
				fmt.Fprintf(w, "%s\n", strings.TrimPrefix(orphanedPileNotice(b), "abcd: "))
			}
		}
	})
}

// scanGapLines renders a capture's or a drain's ScanGap: the repository armed
// gitleaks and the binary is not installed, so the transcripts were stored
// masked by the native scanner alone. The gap is the tool registry's
// explanation (what gitleaks is, the install step, the way back), one
// sanitised line each, under a heading that says what it means. Nothing when
// there is no gap (iss-2608291814575788).
func scanGapLines(gap string) []string {
	gap = strings.TrimSpace(gap)
	if gap == "" {
		return nil
	}
	out := []string{"scan gap: stored with the native scanner only, without the coverage this repository armed:"}
	for _, l := range strings.Split(gap, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, "  "+termsafe.Sanitize(fsutil.RedactHome(l)))
		}
	}
	return out
}

// captureTranscriptSource is `history capture <path>`'s write, one transcript
// from one source: read within the transcript cap, a session id derived from
// the file's base name when none is given, redacted and stored through
// history.Capture. `implement record --transcript` captures each path through
// it, so the run's transcripts are stored exactly as this verb stores them.
// The stored paths come back home-redacted.
func captureTranscriptSource(cmd *cobra.Command, repoRoot, rootSHA, src, session, kind, tool string) (history.CaptureResult, error) {
	// The transcript cap, not the JSON-operand cap: this verb recovers
	// what the hooks store, so it must accept what they accept.
	raw, err := readSourceCapped(cmd, src, maxTranscriptBytes)
	if err != nil {
		return history.CaptureResult{}, fmt.Errorf("history capture: cannot read transcript: %w", err)
	}
	sess := session
	if sess == "" && src != "-" {
		// Derive a session id from the file basename (sans extension).
		base := filepath.Base(src)
		sess = strings.TrimSuffix(base, filepath.Ext(base))
	}
	if sess == "" {
		return history.CaptureResult{}, fmt.Errorf("history capture: --session <id> is required when reading from stdin")
	}
	res, err := history.Capture(repoRoot, rootSHA, raw,
		history.CaptureMeta{SessionID: sess, Kind: orDefault(kind, history.RouteNative), Tool: tool})
	if err != nil {
		return history.CaptureResult{}, err
	}
	// The stored path is absolute and home-rooted; this is a success
	// envelope the CLI error scrub never sees, so redact the home root to
	// ~ before it is rendered or marshalled. Callers re-derive the file
	// handle from disk, never from this rendered value. A superseded
	// record's path is the same absolute path from the same store.
	res.Record.Path = fsutil.RedactHome(res.Record.Path)
	if res.Superseded != nil {
		res.Superseded.Path = fsutil.RedactHome(res.Superseded.Path)
	}
	return res, nil
}

// drainEverything is the drain verb's unbounded drain; a test replaces it to
// stand in for one that meets a fault.
var drainEverything = history.Drain
