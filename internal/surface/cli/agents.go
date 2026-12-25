package cli

import (
	"fmt"
	"io"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// agentsScope says whose launches a listing holds.
type agentsScope struct {
	Session string `json:"session,omitempty"`
	Name    string `json:"name,omitempty"`
	Run     string `json:"run,omitempty"`
	All     bool   `json:"all,omitempty"`
}

// agentsOutput is the verb's --json: the scope and the ledger's listing.
type agentsOutput struct {
	Scope agentsScope `json:"scope"`
	runner.LedgerListing
}

// newAgentsCommand builds the `agents` verb, the front door onto the launch
// ledger (itd-2611031342011261): it lists and totals what the runner's
// RecordLaunch wrote, and writes nothing.
func newAgentsCommand(asJSON *bool) *cobra.Command {
	var run, session string
	var all, list bool
	cmd := &cobra.Command{
		Use: "agents",
		Long: "List the agents abcd started and add them up, from the launch ledger on this\n" +
			"computer (`" + abcdhome.Display("agents/") + "`): the launches by how they ended, the money spent\n" +
			"per key, the estimate, the tokens and the API time. --list shows one row per launch\n" +
			"naming the session or run that asked for it, the work, the billing route, the model,\n" +
			"the tokens, the cost, the API time and how it ended.\n\n" +
			"Bare, it lists this session's launches; --run <id> lists one run's, --session <id>\n" +
			"one session's and --all every one. Money is counted for launches billed to a named\n" +
			"key alone: a subscription's or an unplaced launch's cost is shown as an estimate,\n" +
			"and may still be billed: a subscription's to usage credits past the plan's limit,\n" +
			"an unplaced launch's to a key abcd did not hand over. Every cost is the harness's\n" +
			"own estimate, and the provider's invoice is the final figure. An entry whose process\n" +
			"is gone with no end written reads as lost. An entry it cannot read is named, never dropped.\n\n" +
			"With nothing on record it says so, session or no session. It reads only. Exit 2 on a\n" +
			"refusal: launches on record and no session or scope to say whose, or two scopes at once.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const prefix = "abcd agents: "
			scopes := 0
			for _, on := range []bool{run != "", session != "", all} {
				if on {
					scopes++
				}
			}
			if scopes > 1 {
				return &exitError{Code: 2, Msg: prefix + "--run, --session and --all each name a whole listing; pass one"}
			}
			roots, note := layered.HomeRoots()
			if note != "" {
				fmt.Fprintln(cmd.ErrOrStderr(), "abcd: "+note)
			}
			if roots.Home == "" {
				return &exitError{Code: 2, Msg: prefix + "no home to read " + abcdhome.Display("agents/") + " from; nothing was read"}
			}
			q := runner.LedgerQuery{Run: run, Session: session, All: all}
			scope := agentsScope{Run: run, Session: session, All: all}
			noSession := false
			if scopes == 0 {
				if o, ok := runner.CurrentSession(roots.Home); ok {
					q.Session, scope.Session, scope.Name = o.ID, o.ID, o.Name
				} else {
					// Whether there is anything to say whose depends on what the
					// store holds, so a bare call always has a state to show.
					q.All, noSession = true, true
				}
			}
			listing, err := runner.ReadLedger(roots.Home, q)
			if err != nil {
				return &exitError{Code: 2, Msg: prefix + termsafe.Sanitize(fsutil.RedactHome(err.Error()))}
			}
			if noSession && (len(listing.Entries) > 0 || len(listing.Unreadable) > 0) {
				return &exitError{Code: 2, Msg: prefix + "this command runs under no session abcd can name, so there is no " +
					"\"this session\" to list; pass --run <id>, --session <id> or --all"}
			}
			out := agentsOutput{Scope: scope, LedgerListing: listing}
			current := scopes == 0 && !noSession
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				if list {
					writeSummary(w, agentsRowsSummary(out, current), false)
					return
				}
				writeSummary(w, agentsSummary(out, current), false)
			})
		},
	}
	cmd.Flags().StringVar(&run, "run", "", "list the launches of this run")
	cmd.Flags().StringVar(&session, "session", "", "list the launches this session asked for")
	cmd.Flags().BoolVar(&all, "all", false, "list every launch the ledger holds")
	cmd.Flags().BoolVar(&list, "list", false, "one row per launch: its id, how it ended, its work, route, model and figures; --json carries the same listing either way")
	cmd.AddCommand(newAgentsHeldCommand(asJSON))
	return cmd
}

func agentsRoute(e runner.LedgerEntry) string {
	if e.Route == runner.RouteKey && e.Key != "" {
		return "key " + e.Key
	}
	return e.Route
}

func agentsUSD(v float64) string { return fmt.Sprintf("$%.2f", v) }

func agentsDuration(ms int64) string {
	return (time.Duration(min(ms, 1<<62/int64(time.Millisecond))) * time.Millisecond).Round(time.Second).String()
}
