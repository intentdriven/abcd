package cli

import (
	"fmt"
	"io"

	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/site"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// runOwedDrain is `abcd intent audit --owed [--max <n>]` (itd-53,
// spc-2609211930059886): the owed reviews from the one reader, ordered oldest
// shipped first and capped in internal/core/intent, with the oldest's request
// emitted through the single audit's own emit and its path printed (an entry
// whose emit fails is listed with its error and the next one is emitted), so a host
// without the plugin page drives the drain by hand: audit the request, ingest
// the verdict, run this again. It runs no reviewer itself, so every entry stays
// owed until its verdict is ingested, except that a head routed to a provider
// is sent there and its verdict ingested. The shipped day comes from the site package's
// one history walk; a history that cannot be read leaves every day unknown and
// the queue in mint order, said on stderr, rather than refusing the drain.
// The head is emitted the way `audit <itd-N>` emits it: the route is resolved
// first (so a refusal writes nothing), its section lands in the request, and
// the JSON next carries the routing member.
func runOwedDrain(cmd *cobra.Command, asJSON bool, max int, auditRoute *routeFlag) error {
	// The cap is refused before the history walk, the costliest step here.
	if err := intent.CheckOwedCap(max); err != nil {
		return refused(2, refusal.UsageInvalidFlagValue, "abcd intent audit --owed: "+err.Error())
	}
	repoRoot, err := intentStoreRoot(cmd)
	if err != nil {
		return err
	}
	if err := refuseSharedMainCheckout(cmd, "abcd intent audit --owed", repoRoot); err != nil {
		return err
	}
	route, err := auditRoute.resolve(cmd, "abcd intent audit --owed", auditAgent)
	if err != nil {
		return err
	}
	if err := auditRoute.admit("abcd intent audit --owed", route); err != nil {
		return err
	}
	var shippedOn intent.ShippedOn
	if h, herr := site.LoadHistory(repoRoot); herr != nil {
		// The walk's error carries git's own stderr, which can name an absolute
		// path inside the repository, so it is scrubbed as a refusal is before
		// the one print site masks it (iss-2609261327506636).
		diagnosticLine(cmd.ErrOrStderr(), "abcd intent audit --owed: the shipped days are unknown (%s); the queue falls to mint order",
			scrubPaths(herr))
	} else {
		shippedOn = h.EnteredBucket
	}
	step, err := intent.NextOwedAudit(repoRoot, max, shippedOn,
		intent.AuditEmitOptions{RoutingSection: oracle.RenderRequestSection(route.Request())})
	if err != nil {
		return exitWith(2, intentRefusalCode(err), "abcd intent audit --owed: "+err.Error())
	}
	// An emit error can carry an absolute path, and the host is told to report
	// it (commands/intent.md), so it leaves here with the home redacted, in the
	// text row and the JSON emit_error alike (iss-2609252127428538).
	for i := range step.Queue {
		step.Queue[i].EmitError = fsutil.RedactHome(step.Queue[i].EmitError)
	}
	view := drainView{ReviewQueue: step.ReviewQueue}
	// A head routed to a provider is sent there and its verdict ingested, so
	// this step ran one reviewer and the entry is no longer owed.
	var ran *dispatched
	if step.Next != nil && step.Next.RequestWritten && route.OnProvider() {
		d, fell, err := auditRoute.sendRequest(cmd, "abcd intent audit --owed", route, auditAgent, repoRoot, step.Next.RequestPath)
		if err != nil {
			return err
		}
		route = fell
		if d != nil {
			ing, err := intent.IngestVerdictBytes(cmd.Context(), repoRoot, d.payload)
			if err != nil {
				return refused(2, refusal.IntentInvalidVerdict, "abcd intent audit --owed: the answer from "+termsafe.Sanitize(d.receipt.ConnectionUsed)+
					": "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
			}
			ran = d
			view.Next = withDispatchReceipt(ing, d)
		}
	}
	if step.Next != nil && ran == nil {
		view.Next = withRequest(*step.Next, route)
	}
	return render(cmd.OutOrStdout(), asJSON, view, func(w io.Writer) {
		if step.Owed == 0 {
			fmt.Fprintln(w, "abcd intent audit --owed — 0 owed; nothing to drain")
			return
		}
		fmt.Fprintf(w, "abcd intent audit --owed — %d owed, oldest shipped first", step.Owed)
		if step.Remaining > 0 {
			fmt.Fprintf(w, "; %d listed (--max %d), %d remain", len(step.Queue), step.Max, step.Remaining)
		}
		fmt.Fprintln(w)
		for i, e := range step.Queue {
			day := "shipped " + e.Shipped
			switch e.ShippedState {
			case intent.ShippedUncommitted:
				day = "shipped (not yet committed)"
			case intent.ShippedUnknown:
				day = "shipped day unknown"
			}
			rcp := "receipt " + e.ReceiptID
			if e.ReceiptID == "" {
				rcp = "no receipt (one is minted on re-emit)"
			}
			fmt.Fprintf(w, "  %d. %s  %s  %s\n", i+1, e.IntentID, day, rcp)
			if e.EmitError != "" {
				fmt.Fprintf(w, "     not emitted: %s\n", termsafe.Sanitize(e.EmitError))
			}
		}
		if step.Next == nil {
			fmt.Fprint(w, "next: none — no listed entry could be emitted; each needs the hand fix its error names")
			if step.Remaining > 0 {
				fmt.Fprint(w, " (a larger --max reaches the entries behind them)")
			}
			fmt.Fprintln(w)
		} else if ran != nil {
			fmt.Fprintf(w, "ran: %s (receipt %s) — request: %s\n", step.Next.IntentID, step.Next.ReceiptID, step.Next.RequestPath)
			renderDispatchLine(w, ran)
			fmt.Fprintln(w, "  its verdict is ingested; run this again for the next")
		} else {
			fmt.Fprintf(w, "next: %s (receipt %s) — request: %s\n", step.Next.IntentID, step.Next.ReceiptID, step.Next.RequestPath)
			renderRequestLine(w, route)
			fmt.Fprintln(w, "  hand the whole request to the intent-auditor agent, ingest its verdict with "+
				"`abcd intent audit ingest --verdict-json <file>`, then run this again for the next")
			fmt.Fprintln(w, "  a NOT_MET verdict is captured (`abcd capture`, naming the receipt), never fixed by the drain")
		}
		if ran == nil {
			fmt.Fprintln(w, "this command runs no reviewer: every entry stays owed until its verdict is ingested")
		}
	})
}

// drainView is the drain step as the front door renders it: the queue, and the
// emitted entry's result joined with its routing member, as `audit <itd-N>`
// joins it.
type drainView struct {
	intent.ReviewQueue
	Next any `json:"next,omitempty"`
}
