package cli

// previewgate.go is the front doors' half of the preview gate
// (iss-2611281623098395): a verb that moves, rewrites or deletes a record or a
// transcript — capture resolve, capture wontfix, spec close, history discard
// and embargo triage — takes --dry-run, which reports what its real run would do and
// writes only the receipt that admits that run, and its real run plans first,
// refusing as the dry run refused, then refuses unless a dry run of the same
// call over the same state ran within receipt.Bound. The core plans; this file
// keys the call, reads the state the plan touches, and renders.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/dryrun/receipt"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/shellquote"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// previewFlagUsage is --dry-run's help line on every gated verb.
const previewFlagUsage = "say exactly what the run would move, write and delete, and change nothing; the real run needs this dry run of the same call from within the last " + receipt.BoundText

// previewUnkeyed are the flags a call is keyed without: the dry run itself,
// the output form, and a confirmation the dry run does not need.
var previewUnkeyed = map[string]bool{"dry-run": true, "json": true, "yes": true}

// previewCall is the call cmd is running, as the gate keys it.
func previewCall(cmd *cobra.Command, args []string) receipt.Call {
	var flags []string
	cmd.Flags().Visit(func(f *pflag.Flag) {
		if !previewUnkeyed[f.Name] {
			flags = append(flags, "--"+f.Name+"="+f.Value.String())
		}
	})
	sort.Strings(flags)
	path := strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name()+" ")
	return receipt.Call{Command: path, Args: append(append([]string{}, args...), flags...)}
}

// previewAgain is the real run a dry run admits, as the person would type it:
// the same arguments and flags without --dry-run and --json, with --yes added
// where the verb takes it, each word quoted for a POSIX shell when it needs it.
func previewAgain(cmd *cobra.Command, args []string) string {
	words := []string{"abcd", strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name()+" ")}
	for _, a := range args {
		words = append(words, previewQuote(a))
	}
	cmd.Flags().Visit(func(f *pflag.Flag) {
		switch {
		case f.Name == "dry-run" || f.Name == "json" || f.Name == "yes":
		case f.Value.Type() == "bool" && f.Value.String() == "true":
			words = append(words, "--"+f.Name)
		case f.Value.Type() == "bool":
			// A false boolean takes its value in the same word: a separate
			// word would be read as a positional.
			words = append(words, "--"+f.Name+"="+f.Value.String())
		default:
			words = append(words, "--"+f.Name, previewQuote(f.Value.String()))
		}
	})
	if cmd.Flags().Lookup("yes") != nil {
		words = append(words, "--yes")
	}
	return strings.Join(words, " ")
}

// previewQuote quotes s for a POSIX shell unless it is made only of
// characters no shell treats specially.
func previewQuote(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./:,=+@") == "" {
		return s
	}
	return shellquote.Single(s)
}

// previewRun is a dry run's real_run: the run it admits and the instant its
// receipt lapses, provided what it read stands unchanged.
type previewRun struct {
	Command string    `json:"command"`
	Before  time.Time `json:"before"`
}

// previewGate is the gate for one call: where its receipt is kept, the state
// its plan reads, and the real run its dry run admits.
type previewGate struct {
	verb  string
	store receipt.Store
	call  receipt.Call
	state receipt.State
	again string
}

// newPreviewGate keys cmd's call over the state p touches. A verb acting on a
// checkout (repoRoot set) keeps its receipt in the checkout's local tier and
// keys on its HEAD; one acting on none keeps it in abcd's home.
func newPreviewGate(cmd *cobra.Command, args []string, repoRoot string, p dryrun.Plan) (previewGate, error) {
	g := previewGate{verb: cmd.CommandPath(), call: previewCall(cmd, args), again: previewAgain(cmd, args)}
	head := ""
	if repoRoot != "" {
		g.store = receipt.Checkout(repoRoot)
		if h, err := gitutil.Run(repoRoot, "rev-parse", "--verify", "--quiet", "HEAD"); err == nil {
			head = strings.TrimSpace(h)
		}
	} else {
		s, err := receipt.Home()
		if err != nil {
			return previewGate{}, err
		}
		g.store = s
	}
	home, _ := os.UserHomeDir()
	g.state = receipt.Observe(head, receipt.Targets(repoRoot, home, p.Paths()))
	return g, nil
}

// record writes the receipt the dry run leaves.
func (g previewGate) record() (receipt.Receipt, error) {
	r, err := receipt.Record(g.store, g.call, g.state)
	if err != nil {
		return receipt.Receipt{}, fmt.Errorf("%s --dry-run: %s", g.verb, scrubPaths(err))
	}
	return r, nil
}

// admit consumes the receipt the real run stands on, or refuses the run under
// refusal.DryRunRequired, naming the dry run to run. Nothing has been written
// when it refuses.
func (g previewGate) admit() error {
	err := receipt.Consume(g.store, g.call, g.state)
	var r *receipt.Refusal
	if errors.As(err, &r) {
		return refused(2, refusal.DryRunRequired, fmt.Sprintf(
			"%s: refused — %s; a run that moves, rewrites or deletes records follows a dry run of the same call over the same state. Run it with --dry-run added (`%s <the same arguments> --dry-run`), read what it would do, then run this command again (nothing was changed)",
			g.verb, r.Error(), g.verb))
	}
	if err != nil {
		return fmt.Errorf("%s: %s", g.verb, scrubPaths(err))
	}
	return nil
}

// previewText is a dry run's text render: a heading naming the verb, one line
// per planned write and effect, the verb's own lines, and the receipt's term.
func previewText(g previewGate, p dryrun.Plan, r receipt.Receipt, detail func(io.Writer)) func(io.Writer) {
	return func(w io.Writer) {
		fmt.Fprintf(w, "%s — dry run: nothing was moved, written or deleted\n", g.verb)
		if len(p.Writes) == 0 && len(p.Effects) == 0 {
			fmt.Fprintln(w, "  would write nothing")
		}
		for _, wr := range p.Writes {
			fmt.Fprintf(w, "  %s\n", dryRunWriteLine(wr))
		}
		for _, e := range p.Effects {
			fmt.Fprintf(w, "  would %s: %s\n", termsafe.Sanitize(e.Effect), termsafe.Sanitize(e.Target))
		}
		if detail != nil {
			detail(w)
		}
		fmt.Fprintf(w, "  the same command without --dry-run does this until %s, while what it read stands unchanged:\n    %s\n",
			r.At.Add(receipt.Bound).Local().Format("15:04"), termsafe.Sanitize(g.again))
	}
}

// renderTransitionPreview records the dry run of a capture transition and
// renders it: the move, the repoint, and the redaction note the real run's
// text would carry.
func renderTransitionPreview(cmd *cobra.Command, asJSON bool, repoRoot string, g previewGate, res capture.TransitionResult, p dryrun.Plan) error {
	r, err := g.record()
	if err != nil {
		return err
	}
	return renderPreview(cmd.OutOrStdout(), asJSON, repoRoot, g, res, p, r, func(w io.Writer) {
		fmt.Fprintf(w, "  %s  %s -> %s%s\n", res.ID, res.FromStatus, res.ToStatus, resolvedByNote(res.ResolvedBy))
		emitRedactionNote(w, res.Redacted, res.Degraded)
		if res.RelinkError != "" {
			fmt.Fprintf(w, "  WARNING: the repoint would fail part-way: %s\n", termsafe.Sanitize(res.RelinkError))
		}
	})
}

// withCloseRouting adds to a close's plan what the front door does after the
// core close: a review request still owed is rewritten with its routing
// section, and sent when the route names a provider (routeCloseRequest).
func withCloseRouting(p dryrun.Plan, res intent.ReconcileResult) dryrun.Plan {
	for _, r := range closeReviewResults(res) {
		if r.AuditEmitError == "" && (r.ReceiptStatus == "owed" || r.ReceiptStatus == "already_owed") {
			p.Effects = append(p.Effects, dryrun.Effect{
				Effect: "route the fidelity review of " + r.Intent.ID + " (its request gains the routing section; a provider the route names reviews it, and ingesting that verdict may file, resolve or mark wontfix issues, which this dry run does not plan)",
				Target: r.ReceiptID})
		}
	}
	return p
}

// renderClosePreview records a close's dry run and renders it: the spec's
// move, each intent the close-hook moves, and the review it would leave owed.
func renderClosePreview(cmd *cobra.Command, asJSON bool, g previewGate, res intent.ReconcileResult, p dryrun.Plan) error {
	r, err := g.record()
	if err != nil {
		return err
	}
	return renderPreview(cmd.OutOrStdout(), asJSON, "", g, res, p, r, func(w io.Writer) {
		fmt.Fprintf(w, "  %s %s -> %s\n", res.Spec.ID, spec.StatusOpen, res.Spec.Status)
		members := res.Members
		if len(members) == 0 {
			members = []intent.BundleMemberClose{{Intent: res.Intent, From: res.From, To: res.To,
				ReceiptID: res.ReceiptID, ReceiptStatus: res.ReceiptStatus}}
		}
		for _, m := range members {
			if m.From != m.To {
				fmt.Fprintf(w, "  close-hook: intent %s %s -> %s\n", m.Intent.ID, m.From, m.To)
			} else {
				fmt.Fprintf(w, "  intent %s stays %s\n", m.Intent.ID, m.To)
			}
			if m.ReceiptID != "" {
				fmt.Fprintf(w, "  fidelity review for %s: receipt %s (%s)\n", m.Intent.ID, m.ReceiptID, m.ReceiptStatus)
			}
		}
		if len(res.OpenSpecs) > 0 {
			fmt.Fprintf(w, "  still open on the intent: %s\n", strings.Join(res.OpenSpecs, ", "))
		}
		if res.RelinkError != "" {
			fmt.Fprintf(w, "  WARNING: the repoint would fail part-way: %s\n", termsafe.Sanitize(res.RelinkError))
		}
	})
}

// renderPreview renders a gated verb's dry run: its --json is the verb's own
// result as the real run would fill it, then dry_run, would_write and
// would_do; ledgerRoot, when set, adds the capture verbs' ledger member.
//
// It also carries real_run: the run this dry run admits, as it would be
// typed, and the instant its receipt lapses.
func renderPreview(w io.Writer, asJSON bool, ledgerRoot string, g previewGate, v any, p dryrun.Plan, r receipt.Receipt, detail func(io.Writer)) error {
	doc := withMember{v: dryRunResult(v, p), key: "real_run", val: previewRun{
		Command: g.again, Before: r.At.Add(receipt.Bound).UTC(),
	}}
	text := previewText(g, p, r, detail)
	if ledgerRoot != "" {
		return renderLedger(w, asJSON, ledgerRoot, doc, text)
	}
	return render(w, asJSON, doc, text)
}
