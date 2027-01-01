package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// newIntentConsistencyCommand builds `abcd intent consistency`, Role 2 of the
// intent-auditor (itd-48): the cross-document consistency pass over the brief
// and every intent. The bare form (or one intent id) emits the request and the
// assembled corpus under the local tier; `ingest --findings-json` validates the
// host's findings and writes the dated report on the reviews shelf and one
// capture per finding. Both are front doors onto internal/core; every refusal
// exits 2 with nothing written.
//
// The emit measures the corpus against consistency.max_request_bytes
// (itd-2609291923559186, A4). A corpus over it is emitted as chunks: on a
// provider route they are sent one after another and ingested together; on the
// harness each chunk's request is listed for the host, and the ingest takes
// --findings-json once per chunk.
func newIntentConsistencyCommand(asJSON *bool) *cobra.Command {
	var emitRoute, ingestRoute *routeFlag
	var maxChunks int
	cmd := &cobra.Command{
		Use:  "consistency [<itd-N>]",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			route, err := emitRoute.resolve(cmd, "abcd intent consistency", auditAgent)
			if err != nil {
				return err
			}
			if err := emitRoute.admit("abcd intent consistency", route); err != nil {
				return err
			}
			id := ""
			if len(args) == 1 {
				id = args[0]
			}
			// The route resolved above has printed the layers' notes already.
			roots, _ := layered.RootsFor(repoRoot)
			cfg, err := intent.LoadConsistencyConfig(roots)
			if err != nil {
				return refused(2, refusal.IntentInvalidRequest, "abcd intent consistency: the request limit is refused: "+
					termsafe.Sanitize(fsutil.RedactHome(err.Error())))
			}
			if maxChunks < 1 {
				return refused(2, refusal.UsageInvalidFlagValue, fmt.Sprintf("abcd intent consistency: --max-chunks %d is not a chunk count (want 1 or more)", maxChunks))
			}
			opts := intent.ConsistencyEmitOptions{
				RoutingSection:  oracle.RenderRequestSection(route.Request()),
				MaxRequestBytes: cfg.MaxRequestBytes,
			}
			// Every chunk a provider route sends is a request paid for on its
			// own, so a plan of more than --max-chunks is refused there before
			// anything is written or sent. The host runs a harness emit's
			// chunks itself, and decides for itself how many.
			// A chunk an earlier run's kept answer serves is not sent, so it
			// does not count against the cap (judged once, shared with the send).
			var kept *keptChunks
			if route != nil && route.OnProvider() {
				opts.MaxChunks = maxChunks
				kept = newKeptChunks(emitRoute, route, repoRoot)
				opts.Answered = func(rcp string) bool { d, _ := kept.reuse(rcp); return d != nil }
			}
			// What a provider returns is filed and reported here, so the record
			// writers' rule is kept before the pass writes its request, and
			// before anything is sent and paid for.
			if route != nil && route.OnProvider() {
				if err := refuseSharedMainCheckout(cmd, "abcd intent consistency", repoRoot); err != nil {
					return err
				}
			}
			res, err := intent.EmitConsistency(repoRoot, id, opts)
			var capErr *intent.ConsistencySendCapError
			if errors.As(err, &capErr) {
				answered := ""
				if capErr.Answered > 0 {
					answered = fmt.Sprintf(" (%d more are answered by kept answers and not sent)", capErr.Answered)
				}
				return refused(2, refusal.IntentInvalidRequest, fmt.Sprintf("abcd intent consistency: the corpus overflows into %d chunks to send, %d bytes of requests and corpus files in all%s, "+
					"and the route sends each to %s as a request of its own, more than the %d --max-chunks allows; nothing was written or sent. "+
					"Run again with --max-chunks %d to send them all, raise consistency.max_request_bytes for fewer chunks, or route the auditor to the host",
					capErr.Chunks, capErr.Bytes, answered, termsafe.Sanitize(route.ConnectionUsed), capErr.Cap, capErr.Chunks))
			}
			if err != nil {
				e := exitWith(2, intentRefusalCode(err), "abcd intent consistency: "+fsutil.RedactHome(err.Error()))
				if id != "" {
					return peerHeldRefusal(repoRoot, "abcd intent consistency: ", id, refusal.IntentHeldByPeer, e)
				}
				return e
			}
			// The ingest that follows a provider's answers warns in its turn,
			// so this emit warns only when the host is handed the chunks.
			warnEmit := func() { warnUnreviewed(cmd.ErrOrStderr(), "abcd intent consistency", "reviews", res.Overflow) }
			if route != nil && route.OnProvider() {
				ds, fell, err := sendConsistency(cmd, emitRoute, route, kept, repoRoot, res)
				if err != nil {
					return err
				}
				if ds != nil {
					payloads := make([][]byte, len(ds))
					for i, d := range ds {
						payloads[i] = d.payload
					}
					return ingestConsistency(cmd, "abcd intent consistency", repoRoot, payloads, func(v any) any { return withDispatchReceipts(v, ds) },
						func(w io.Writer) {
							for _, d := range ds {
								renderDispatchLine(w, d)
							}
						}, *asJSON)
				}
				route = fell
			}
			warnEmit()
			return render(cmd.OutOrStdout(), *asJSON, withRequest(res, route), func(w io.Writer) {
				fmt.Fprintf(w, "abcd intent consistency — %s %s (receipt %s)\n", res.Scope, res.Status, res.ReceiptID)
				fmt.Fprintf(w, "  read: %d documents (%d brief pages, %d intents) at %s\n",
					res.Documents, res.BriefDocuments, res.IntentDocuments, res.ReviewOfCommit)
				if res.Dirty {
					fmt.Fprintf(w, "  dirty: %d corpus path(s) differ from that commit, and the report will say so: %s\n",
						len(res.DirtyPaths), termsafe.Sanitize(strings.Join(res.DirtyPaths, ", ")))
				}
				if res.Overflow == nil {
					fmt.Fprintf(w, "  request: %s\n  corpus: %s\n", res.RequestPath, res.CorpusPath)
				} else {
					renderConsistencyOverflow(w, res.Overflow)
					for _, ch := range res.Chunks {
						fmt.Fprintf(w, "  chunk %d of %d: request %s, corpus %s (%d documents)\n",
							ch.Index, len(res.Chunks), ch.RequestPath, ch.CorpusPath, ch.Documents)
					}
					fmt.Fprintf(w, "  run every chunk, then ingest them together: abcd intent consistency ingest "+
						"--findings-json <chunk 1> ... --findings-json <chunk %d>\n", len(res.Chunks))
				}
				renderRequestLine(w, route)
			})
		},
	}
	emitRoute = addRouteFlag(cmd, auditAgent)
	cmd.Flags().IntVar(&maxChunks, "max-chunks", defaultConsistencySendChunks,
		"on a provider route, the most chunks of an overflowing corpus sent in one run; a plan of more is refused, naming its count and bytes")

	var findingsJSON []string
	var ingestDryRun bool
	ingestCmd := &cobra.Command{
		Use:  "ingest --findings-json <path> [--findings-json <path>...] [--dry-run]",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd intent consistency ingest", repoRoot); err != nil {
				return err
			}
			if len(findingsJSON) == 0 {
				return refused(2, refusal.UsageMissingRequiredFlag, "abcd intent consistency ingest: --findings-json <path> is required")
			}
			route, err := ingestRoute.resolve(cmd, "abcd intent consistency ingest", auditAgent)
			if err != nil {
				return err
			}
			if err := hostPayloadOnProvider("abcd intent consistency ingest", route,
				"run `abcd intent consistency`, which sends the pass there and ingests the answer"); err != nil {
				return err
			}
			// Read once: the ingest validates these bytes and the receipt's
			// model_reported is read from them (the first chunk's, for a
			// chunk set).
			payloads := make([][]byte, 0, len(findingsJSON))
			for _, p := range findingsJSON {
				payload, err := intent.ReadConsistencyFindings(p)
				if err != nil {
					return refused(2, refusal.IntentInvalidFindings, "abcd intent consistency ingest: "+fsutil.RedactHome(err.Error()))
				}
				payloads = append(payloads, payload)
			}
			if ingestDryRun {
				return planConsistencyIngest(cmd, "abcd intent consistency ingest", repoRoot, payloads, func(v any) any { return withReceipt(v, route, payloads[0]) }, *asJSON)
			}
			return ingestConsistency(cmd, "abcd intent consistency ingest", repoRoot, payloads, func(v any) any { return withReceipt(v, route, payloads[0]) },
				func(w io.Writer) { renderReceiptLine(w, route, payloads[0]) }, *asJSON)
		},
	}
	ingestCmd.Flags().StringArrayVar(&findingsJSON, "findings-json", nil,
		"path to the consistency findings JSON the intent-auditor returned; give it once per chunk of an overflowing corpus")
	ingestCmd.Flags().BoolVar(&ingestDryRun, "dry-run", false, dryRunFlagUsage)
	ingestRoute = addRouteFlag(ingestCmd, auditAgent)
	cmd.AddCommand(ingestCmd)
	return cmd
}

// defaultConsistencySendChunks is --max-chunks unset: the most chunks a
// provider route sends without the person naming the count. At the bundled
// 512 KiB limit eight chunks are about 4 MiB of requests; past that, the run
// states the count and the bytes and waits for --max-chunks to name them.
const defaultConsistencySendChunks = 8

// sendConsistency sends an emit's requests to the provider the route names:
// the one request of a corpus that fits, or every chunk of one that overflows,
// one after another. It returns one dispatch per request, or nil when the host
// runs the pass: the route is on the harness, or a send fell back to it, in
// which case every chunk is left to the host and the returned route is the
// harness.
//
// Each chunk's answer is kept under the local tier as it arrives
// (intent.KeepConsistencyAnswer), and a chunk whose answer an earlier run kept
// is not sent again, so a fallback part-way through a chunk set loses no
// answer already paid for: the host ingest takes the kept files beside the
// chunks it runs, and the next provider run sends only the chunks not yet
// answered. An answer is ingested only with the whole set, because the report
// covers every chunk or none.
func sendConsistency(cmd *cobra.Command, rf *routeFlag, route *oracle.Route, kept *keptChunks, repoRoot string, res intent.ConsistencyEmitResult) ([]*dispatched, *oracle.Route, error) {
	const verb = "abcd intent consistency"
	stderr := cmd.ErrOrStderr()
	if res.Overflow == nil {
		d, fell, err := rf.sendRequest(cmd, verb, route, auditAgent, repoRoot, res.RequestPath, res.CorpusPath)
		if err != nil || d == nil {
			return nil, fell, err
		}
		return []*dispatched{d}, fell, nil
	}
	ds := make([]*dispatched, len(res.Chunks))
	if kept == nil {
		kept = newKeptChunks(rf, route, repoRoot)
	}
	reused, sendBytes := 0, 0
	for i, ch := range res.Chunks {
		if d, why := kept.reuse(ch.ReceiptID); d != nil {
			ds[i] = d
			reused++
			continue
		} else if why != "" {
			fmt.Fprintf(stderr, "%s: the answer kept for chunk %d of %d is not reused, so the chunk is sent again: %s\n",
				verb, ch.Index, len(res.Chunks), why)
		}
		sendBytes += ch.Bytes
	}
	fmt.Fprintf(stderr, "%s: sending %d chunks, %d bytes of requests and corpus files in all, one after another to %s",
		verb, len(res.Chunks)-reused, sendBytes, termsafe.Sanitize(route.ConnectionUsed))
	if reused > 0 {
		fmt.Fprintf(stderr, " (%d answered on an earlier run, whose kept answers are reused)", reused)
	}
	fmt.Fprintln(stderr)
	for i, ch := range res.Chunks {
		if ds[i] != nil {
			continue
		}
		d, fell, err := rf.sendRequest(cmd, verb, route, auditAgent, repoRoot, ch.RequestPath, ch.CorpusPath)
		if err != nil {
			return nil, fell, err
		}
		if d == nil {
			var answered []string
			for j, a := range ds {
				if a != nil {
					answered = append(answered, intent.ConsistencyAnswerPath(res.Chunks[j].ReceiptID))
				}
			}
			fmt.Fprintf(stderr, "%s: chunk %d of %d was not sent, so all %d chunks are left to the host: "+
				"run each chunk's request and ingest every chunk's findings together", verb, ch.Index, len(res.Chunks), len(res.Chunks))
			if len(answered) > 0 {
				fmt.Fprintf(stderr, "; %d chunk(s) are answered already, kept at %s: give those files to the ingest for their chunks, "+
					"or run again to send only the chunks not yet answered", len(answered), strings.Join(answered, ", "))
			}
			fmt.Fprintln(stderr)
			return nil, fell, nil
		}
		rcpt, err := json.Marshal(d.receipt)
		if err == nil {
			_, err = intent.KeepConsistencyAnswer(repoRoot, ch.ReceiptID, d.payload, rcpt)
		}
		if err != nil {
			fmt.Fprintf(stderr, "%s: warning: chunk %d of %d's answer was not kept, so a later fallback would ask for it again: %s\n",
				verb, ch.Index, len(res.Chunks), termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		}
		ds[i] = d
	}
	return ds, route, nil
}

// keptChunks judges, once per chunk, whether the answer an earlier run kept
// for it is reused on this route: only when it still validates and the call
// that produced it went to the connection and the model the route sends to
// now. An answer from another provider or model is the answer to another
// question, so its chunk is sent again.
type keptChunks struct {
	kept   *intent.KeptConsistencyAnswers
	conn   string
	target oracle.Target
	judged map[string]keptJudgement
}

type keptJudgement struct {
	d   *dispatched
	why string // why a kept answer is not reused; "" when none is kept
}

func newKeptChunks(rf *routeFlag, route *oracle.Route, repoRoot string) *keptChunks {
	k := &keptChunks{kept: intent.NewKeptConsistencyAnswers(repoRoot), conn: route.ConnectionUsed, judged: map[string]keptJudgement{}}
	if rf.api != nil {
		if t, err := rf.api.Admitted(*route); err == nil {
			k.target = t
		}
	}
	return k
}

// reuse is the kept answer for chunk receipt rcp as a dispatch, or nil with
// the reason it is not reused ("" when nothing is kept).
func (k *keptChunks) reuse(rcp string) (*dispatched, string) {
	j, ok := k.judged[rcp]
	if !ok {
		j = k.judge(rcp)
		k.judged[rcp] = j
	}
	return j.d, j.why
}

func (k *keptChunks) judge(rcp string) keptJudgement {
	// With no target the route names (no provider configuration, or one
	// Admitted refuses, which refuses the send itself), there is nothing to
	// match a kept answer against: it is not judged, and no reason is given.
	if k.target.Model == "" {
		return keptJudgement{}
	}
	payload, raw, ok, err := k.kept.Get(rcp)
	if err != nil {
		return keptJudgement{why: termsafe.Sanitize(fsutil.RedactHome(err.Error()))}
	}
	if !ok {
		return keptJudgement{}
	}
	var rr oracle.ReceiptRoute
	if err := json.Unmarshal(raw, &rr); err != nil {
		return keptJudgement{why: "the record of the call that produced it is not readable"}
	}
	asked := ""
	if rr.ProviderCall != nil {
		asked = rr.ProviderCall.ModelAsked
	}
	if rr.ProviderCall == nil || rr.ConnectionUsed != k.conn ||
		rr.ProviderCall.Provider != k.target.Provider || asked != k.target.Model {
		return keptJudgement{why: termsafe.Sanitize(fmt.Sprintf("it was answered through %s by %s, and the route now sends to %s with %s",
			orUnknown(rr.ConnectionUsed), orUnknown(asked), k.conn, orUnknown(k.target.Model)))}
	}
	return keptJudgement{d: &dispatched{payload: payload, receipt: rr}}
}

func orUnknown(s string) string {
	if s == "" {
		return "an unrecorded one"
	}
	return s
}

// withDispatchReceipts joins the first send's receipt as the verb's route, as
// one send's is joined, and, for a chunked pass, every chunk's receipt in
// chunk order beside it.
func withDispatchReceipts(v any, ds []*dispatched) any {
	out := withDispatchReceipt(v, ds[0])
	if len(ds) == 1 {
		return out
	}
	all := make([]oracle.ReceiptRoute, len(ds))
	for i, d := range ds {
		all[i] = d.receipt
	}
	return withMember{v: out, key: "chunk_routes", val: all}
}

// renderConsistencyOverflow is an overflow's line in the emit's and the
// ingest's text: the corpus's size against the limit, the plan, and the
// documents no chunk could hold.
func renderConsistencyOverflow(w io.Writer, ov *intent.ConsistencyOverflow) {
	unreviewed := "none"
	if len(ov.Unreviewed) > 0 {
		parts := make([]string, len(ov.Unreviewed))
		for i, u := range ov.Unreviewed {
			parts[i] = fmt.Sprintf("%s (%d bytes)", termsafe.Sanitize(u.Path), u.Bytes)
		}
		unreviewed = strings.Join(parts, ", ")
	}
	fmt.Fprintf(w, "  overflow: the corpus is %d bytes, over the request limit of %d bytes: %d groups, %d chunks; unreviewed: %s\n",
		ov.CorpusBytes, ov.LimitBytes, ov.Groups, ov.Chunks, unreviewed)
}

// warnUnreviewed warns on stderr, naming each with its framed size, of every
// document an overflowing plan put in no chunk: the pass reads none of them,
// and a run that still succeeds would otherwise say so only in its report.
// reviews is the verb's tense ("reviews" before the pass, "reviewed" after).
func warnUnreviewed(w io.Writer, verb, reviews string, ov *intent.ConsistencyOverflow) {
	if ov == nil || len(ov.Unreviewed) == 0 {
		return
	}
	parts := make([]string, len(ov.Unreviewed))
	for i, u := range ov.Unreviewed {
		parts[i] = fmt.Sprintf("%s (%d bytes)", termsafe.Sanitize(u.Path), u.Bytes)
	}
	what, it := "1 document is", "it"
	if len(parts) > 1 {
		what, it = fmt.Sprintf("%d documents are", len(parts)), "them"
	}
	fmt.Fprintf(w, "%s: warning: %s too large for any chunk, so no chunk %s %s: %s; raise consistency.max_request_bytes to read %s\n",
		verb, what, reviews, it, strings.Join(parts, ", "), it)
}

// planConsistencyIngest is the ingest's practice run: the same checks the
// ingest makes, through the core's plan of it, and every record it would
// file and every report file it would write reported rather than written.
// The answers a provider run kept for the set's chunks, which the real
// ingest removes once the set is in the ledger, are named as an effect.
func planConsistencyIngest(cmd *cobra.Command, verb, repoRoot string, payloads [][]byte, receipt func(any) any, asJSON bool) error {
	if err := refuseSharedMainCheckout(cmd, verb, repoRoot); err != nil {
		return err
	}
	plan, err := capture.PlanConsistencyChunks(repoRoot, payloads, "")
	if err != nil {
		return refused(2, refusal.IntentInvalidFindings, verb+": "+fsutil.RedactHome(err.Error()))
	}
	res := plan.Result
	warnUnreviewed(cmd.ErrOrStderr(), verb, "reviewed", res.Overflow)
	if res.Status == "ingested" {
		for _, ch := range res.Chunks {
			rel := intent.ConsistencyAnswerPath(ch.ReceiptID)
			if _, err := os.Lstat(filepath.Join(repoRoot, filepath.FromSlash(rel))); err == nil {
				plan.Plan.Effects = append(plan.Plan.Effects, dryrun.Effect{Effect: "remove the answer kept for chunk " + strconv.Itoa(ch.Index), Target: rel})
			}
		}
	}
	return renderDryRun(cmd.OutOrStdout(), asJSON, verb, receipt(res), plan.Plan, func(w io.Writer) {
		fmt.Fprintf(w, "  would be %s (receipt %s, scope %s); report: %s\n", res.Status, res.ReceiptID, res.Scope, res.ReportPath)
		if res.Status == "ingested" {
			fmt.Fprintf(w, "  findings %d: would file %d · link to an open record %d · addressed by a closed record %d\n",
				res.Findings, len(res.Filed), len(res.Linked), len(res.Addressed))
		}
	})
}

// ingestConsistency validates a consistency pass's findings, files them, and
// renders the result with receipt joined to it and receiptLine closing its
// text, for the ingest verb and for a pass a provider ran. verb is the verb the
// person ran, which heads every refusal and warning. payloads is one
// findings payload, or one per chunk of an overflowing emit.
func ingestConsistency(cmd *cobra.Command, verb, repoRoot string, payloads [][]byte, receipt func(any) any, receiptLine func(io.Writer), asJSON bool) error {
	if err := refuseSharedMainCheckout(cmd, verb, repoRoot); err != nil {
		return err
	}
	// The filing-time match (itd-2609212137116617) on every record the
	// pass files, configured as the capture verb's is and never a
	// refusal: a refused configuration files unmatched and says why.
	mc, matchRefused := resolveMatch(cmd.ErrOrStderr(), "intent consistency ingest", repoRoot)
	var res intent.ConsistencyIngestResult
	var err error
	if len(payloads) == 1 {
		res, err = capture.IngestConsistency(repoRoot, payloads[0], "", mc)
	} else {
		res, err = capture.IngestConsistencyChunks(repoRoot, payloads, "", mc)
	}
	if err != nil {
		return refused(2, refusal.IntentInvalidFindings, verb+": "+fsutil.RedactHome(err.Error()))
	}
	warnUnreviewed(cmd.ErrOrStderr(), verb, "reviewed", res.Overflow)
	// The set is in the ledger (or was already): the answers kept for its
	// chunks have done their work, and a later run asks the model again.
	if len(res.Chunks) > 0 {
		rcps := make([]string, len(res.Chunks))
		for i, ch := range res.Chunks {
			rcps[i] = ch.ReceiptID
		}
		if err := intent.ForgetConsistencyAnswers(repoRoot, rcps); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "%s: warning: the answers kept for this set were not all removed, "+
				"so a later provider run on the same model may reuse them: %s\n", verb, termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		}
	}
	for i := range res.Rows {
		if res.Rows[i].Match == nil && res.Rows[i].State == intent.ConsistencyStateFiled {
			res.Rows[i].Match = matchRefused
		}
	}
	return render(cmd.OutOrStdout(), asJSON, receipt(res), func(w io.Writer) {
		fmt.Fprintf(w, "abcd intent consistency ingest — %s (receipt %s, scope %s)\n", res.Status, res.ReceiptID, res.Scope)
		dirty := ""
		if res.Dirty {
			dirty = ", dirty"
		}
		fmt.Fprintf(w, "  report: %s (read %s%s)\n", res.ReportPath, res.ReviewOfCommit, dirty)
		if res.Overflow != nil {
			renderConsistencyOverflow(w, res.Overflow)
		}
		if res.Status == "ingested" {
			fmt.Fprintf(w, "  findings %d: filed %d · linked to an open record %d · addressed by a closed record %d\n",
				res.Findings, len(res.Filed), len(res.Linked), len(res.Addressed))
			if res.SetAside > 0 {
				fmt.Fprintf(w, "  set aside: %d finding(s) a chunk reported on a pair another chunk owns\n", res.SetAside)
			}
			for _, r := range res.Rows {
				fmt.Fprintf(w, "  %d. %s (%s) — %s, key %s: %s\n", r.Number, r.ClassLabel(), r.Severity, r.LedgerCell(), r.Key,
					termsafe.Sanitize(r.Summary))
				renderMatch(w, r.Match)
			}
		}
		emitRedactionNote(w, res.Redacted, "")
		receiptLine(w)
	})
}
