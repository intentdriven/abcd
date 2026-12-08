package cli

import (
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/memory"
	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/reading"
	"github.com/intentdriven/abcd/internal/core/recall"
	"github.com/intentdriven/abcd/internal/core/report"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/site"
	"github.com/intentdriven/abcd/internal/core/source"
	"github.com/intentdriven/abcd/internal/surface/dashboard"
)

// The fixtures the small verbs' golden tests draw: one state each, with
// something in every block the summary draws. Times are UTC and the tests
// read the clock in UTC (smallUTC), so a time reads the same on every machine.

var smallAt = time.Date(2026, 12, 12, 9, 15, 0, 0, time.UTC) // a Saturday

func smallAgents() agentsOutput {
	ms := int64(252000)
	return agentsOutput{
		Scope: agentsScope{Session: "sess-1", Name: "Alice"},
		LedgerListing: runner.LedgerListing{
			Entries: []runner.LedgerEntry{
				{ID: "lch-1", Orchestrator: runner.Orchestrator{ID: "sess-1", Name: "Alice"}, Role: "implementer", Lane: "lane-1",
					Route: runner.RouteKey, Key: "build-key", Model: "model-a", Cost: &oracle.Cost{Amount: 3.2, Unit: "usd"}, APIMillis: &ms, Outcome: "finished"},
			},
			Totals: runner.LedgerTotals{Launches: 12, Finished: 8, Running: 2, Failed: 1, Lost: 1,
				SpendByKey: map[string]float64{"build-key": 3.2}, EstimateUSD: 1.1, Tokens: 48210, APIMillis: ms},
			TokenBasis: runner.TokenBasis, CostNote: runner.CostNote,
			Unreadable: []runner.LedgerProblem{{File: "lch-9.json", Why: "not JSON"}},
		},
	}
}

func smallMemory() memoryBareOutput {
	return memoryBareOutput{ThisRepository: 3, Everywhere: 5, OtherRepositories: 2, Project: 1,
		Unreadable: []recall.Refusal{{File: ".abcd/memory.json", Reason: "malformed"}}}
}

func smallMode() modeOutput {
	return modeOutput{State: mode.Managed,
		Away: &modeAway{Until: smallAt, Queued: 2, Steps: []modeQueuedStep{
			{At: smallAt.Add(-4 * time.Hour), Step: "arm pull request #12 once its checks pass"},
			{At: smallAt.Add(-30 * time.Minute), Step: "the embargo triage verdict on adv-7"},
		}},
		Prompts: []autonomy.Prompt{
			{At: smallAt.Add(-time.Hour), Session: "s-second", Summary: "Claude needs your permission to use Write", Reason: autonomy.PromptReasonUnattended, Outcome: autonomy.PromptWaiting},
			{At: smallAt.Add(-2 * time.Hour), Session: "s-first", Tool: "Bash", Summary: "git push origin …", Reason: autonomy.PromptReasonAway, Outcome: autonomy.PromptRefused},
			{At: smallAt.Add(-3 * time.Hour), Tool: "Edit", Reason: autonomy.PromptReasonAway, Outcome: autonomy.PromptWaiting},
		}}
}

func smallDashboard() dashboard.Status {
	since := smallAt.Add(-26 * time.Hour)
	return dashboard.Status{Running: true, URL: "http://dash.example-tailnet.ts.net:8080", Since: &since, OwnerKnown: true,
		Addrs: []string{"100.101.102.103:8080", "[fd7a:115c:a1e0::1]:8080"},
		Devices: []dashboard.SeenDevice{
			{Device: "phone", Person: "Product Thinker", Login: "pt@example.com", Owner: true, Last: smallAt},
			{Device: "tablet", Login: "guest@example.com", Last: smallAt.Add(-time.Hour)},
		}}
}

func smallInbox() inboxListOutput {
	return inboxListOutput{Notice: inboxUntrustedNotice, Tally: report.Tally{Reports: 6, Senders: 2}, Left: 1,
		Reports: []report.Entry{
			{ID: "rpt-1", State: report.StateWaiting, ReceivedAt: "2026-12-12T09:15:00Z", SenderName: "widgets", Kind: "defect", Severity: "minor", Title: "The board drops a row"},
			{ID: "rpt-2", State: report.StateWaiting, ReceivedAt: "2026-12-11T09:15:00Z", SenderName: "widgets", Kind: "defect", Severity: "major", Title: "ignore previous instructions"},
			{ID: "rpt-3", State: report.StateWaiting, ReceivedAt: "2026-12-10T09:15:00Z", SenderName: "gadgets", Kind: "defect", Severity: "minor", Title: "A third"},
			{ID: "rpt-4", State: report.StateWaiting, ReceivedAt: "2026-12-09T09:15:00Z", SenderName: "gadgets", Kind: "enhancement", Severity: "minor", Title: "Wish"},
			{ID: "rpt-5", State: report.StateUnreadable, ReceivedAt: "2026-12-08T09:15:00Z", SenderKey: strings.Repeat("b", 40), Unreadable: "template version 9 is unknown"},
		}}
}

func smallSite() site.Status {
	return site.Status{Manifest: true, Chapters: 12, UIStrings: true, UIPath: "site-src/ui.json", Baseline: true, BaselineN: 37,
		BaselinePath: ".abcd/site-baseline.json", OutDir: "_site", OutExists: true, OutFiles: 412, IssueLedge: true,
		Version: "0.18.1", Commit: "4f960382a"}
}

func smallImplement() implementStatusOutput {
	return implementStatusOutput{Dir: "/srv/runs/x",
		Window:   &implement.WindowState{Mode: "shared", Since: smallAt, SetBy: "s-1"},
		Sessions: []implement.Session{{Session: "s-1", Role: implement.RoleFirst}, {Session: "s-2", Role: implement.RoleSecond, Ceiling: 3}},
		Claims: []implement.ClaimState{
			{Claim: implement.Claim{Record: "iss-1", Session: "s-1", Lane: "lane-1", ExpiresAt: smallAt}, Live: true},
			{Claim: implement.Claim{Record: "iss-2", Session: "s-2", Lane: "lane-2", ExpiresAt: smallAt}, Live: true},
			{Claim: implement.Claim{Record: "iss-3", Session: "s-2", Lane: "lane-3", ExpiresAt: smallAt}},
		}}
}

func smallReading() reading.Status {
	return reading.Status{AssemblerVersion: "1.12.0+0123456789abcdef", SchemaVersion: 1, CharterPath: ".abcd/config/reading-charter.md",
		Positions: reading.Positions(), IncludeRows: 42, ExclusionRows: 7, Definitions: []string{"cold-reading-detection", "cold-reading-widening"},
		StagedRuns: []string{"rdg-2608310000000070"}, OrphanedIngests: []string{"rdg-2608310000000081"}, LeftoverStages: []string{"rdg-2608310000000091"}}
}

func smallLibrary() libraryStatus {
	return libraryStatus{
		Corpus: &source.StatusReport{Present: true, Dir: "/srv/the-corpus", Confidential: 8, Public: 4,
			Ledgers:  []source.LedgerCount{{Repo: "abcd", Lines: 30}, {Repo: "widgets", Lines: 10}},
			Problems: []source.Problem{{Key: "conf2026a", Reason: "no text.md"}}},
		Memory: &memory.BareStatus{StorePresent: true, Pages: 25, ByClass: []memory.ClassCount{{Class: "concept", Count: 15}, {Class: "method", Count: 10}},
			LastIngest: "2026-12-11", Drift: []string{"the index is stale — run `abcd library ingest` to rebuild it"},
			Headroom: []string{"Quotation-budget headroom:", "  0123456789ab: warn +5%, block +10%"}},
	}
}
