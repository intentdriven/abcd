// Package figures is abcd's one registry of figure definitions: every number
// or fact abcd shows about a project, defined once with what it counts, the
// basis it is counted on, the record or evidence it reads, the reader that
// reads it, and whether a person's verb stated it or abcd derived it.
//
// The dashboard's status tiles name their entries here and carry each entry's
// words to the page, so a tile can explain itself and a derived value can be
// drawn apart from a stated one (itd-2610032150577708, decision 95). The
// project page's figures and the landing-cost report read the same entries
// (itd-2612041215537886), so the registry holds plain data and no consumer's
// types: a consumer pairs an entry with the value it read.
//
// The words of Name, Definition, Basis and Source are plain words a product
// thinker reads: no command, path, record handle or code name. Reader names
// the code that reads the source, for the facilitator and for whoever adds a
// consumer.
package figures

// Kind says who a figure's value comes from.
type Kind string

const (
	// Stated is a value a record holds as a verb, a hook or a tool wrote it:
	// abcd reads it and shows it as found.
	Stated Kind = "stated"
	// Derived is a value abcd computes from records (a sum, a count, an
	// inference), drawn differently from a stated one, with a legend.
	Derived Kind = "derived"
)

// NotRecorded is what a figure with no value reads as: never zero and never
// a negation, since a record that does not hold a value says nothing about
// it.
const NotRecorded = "not recorded yet"

// Figure is one registry entry.
type Figure struct {
	// ID is the entry's stable key: dotted lower-case words.
	ID string `json:"id"`
	// Name is the figure's short name.
	Name string `json:"name"`
	// Definition says what the figure counts or names.
	Definition string `json:"definition"`
	// Basis says what the figure is counted on and what it leaves out.
	Basis string `json:"basis"`
	// Source names, in plain words, the record or evidence it reads.
	Source string `json:"source"`
	// Reader is the code that reads the source, package-qualified.
	Reader string `json:"reader"`
	// Kind is Stated or Derived.
	Kind Kind `json:"kind"`
}

// The registry's ids, for a consumer that names an entry in code.
const (
	CheckoutState      = "checkout.state"
	SessionModel       = "session.model"
	SessionContext     = "session.context"
	AccountUsageFive   = "account.usage.five_hour"
	AccountUsageSeven  = "account.usage.seven_day"
	LaunchesKeySpend   = "launches.key_spend"
	LaunchesEstimate   = "launches.estimate"
	ReleaseNext        = "release.next"
	ReleaseBlockingFor = "release.blocking_findings"
)

// registry is every entry, in the order a consumer lists them.
var registry = []Figure{
	{
		ID: CheckoutState, Name: "Checkout",
		Definition: "The repository, the branch checked out, and how many files hold changes not yet committed.",
		Basis:      "This checkout as git keeps it, at the time shown; files git ignores are not counted.",
		Source:     "git's own state of this checkout",
		Reader:     "gitutil.StatusContext", Kind: Stated,
	},
	{
		ID: SessionModel, Name: "Model",
		Definition: "The model and its effort in this project's newest session.",
		Basis:      "The last values the status line was handed for that session; a session of another project is not read.",
		Source:     "the status line's last record for each session on this computer",
		Reader:     "statusline.ReadLastPayloads", Kind: Stated,
	},
	{
		ID: SessionContext, Name: "Context",
		Definition: "The share of the newest session's context window in use.",
		Basis:      "The last share the status line was handed for this project's newest session.",
		Source:     "the status line's last record for each session on this computer",
		Reader:     "statusline.ReadLastPayloads", Kind: Stated,
	},
	{
		ID: AccountUsageFive, Name: "Usage, five hours",
		Definition: "The share of the account's five-hour window in use, and when the window starts again.",
		Basis:      "The account's window counts the sessions of every project, so it is the account's figure and not this project's.",
		Source:     "the status line's last record for this project's newest session",
		Reader:     "statusline.ReadLastPayloads", Kind: Stated,
	},
	{
		ID: AccountUsageSeven, Name: "Usage, seven days",
		Definition: "The share of the account's seven-day window in use, and when the window starts again.",
		Basis:      "The account's window counts the sessions of every project, so it is the account's figure and not this project's.",
		Source:     "the status line's last record for this project's newest session",
		Reader:     "statusline.ReadLastPayloads", Kind: Stated,
	},
	{
		ID: LaunchesKeySpend, Name: "Spend",
		Definition: "The money the configured keys spent on this project's agent launches.",
		Basis:      "The sum of the cost each launch on a key recorded, for the launches still kept; a cost is the harness's own estimate at its price table, and the provider's invoice is the final figure.",
		Source:     "the launch ledger on this computer, cut to this project's checkouts",
		Reader:     "runner.ReadLedger", Kind: Derived,
	},
	{
		ID: LaunchesEstimate, Name: "Estimate",
		Definition: "What this project's other agent launches would have cost; no money was spent on them.",
		Basis:      "The sum of the cost each launch not on a key recorded, for the launches still kept, at the harness's price table.",
		Source:     "the launch ledger on this computer, cut to this project's checkouts",
		Reader:     "runner.ReadLedger", Kind: Derived,
	},
	{
		ID: ReleaseNext, Name: "Next release",
		Definition: "The release the last check of a release would make, the release it is measured from, and whether that check was clear.",
		Basis:      "The newest check of a release kept in this project's checkouts, as old as that check; nothing is released to answer it.",
		Source:     "the report the last check of a release leaves in the checkout",
		Reader:     "launch.ReadLatestPreview", Kind: Stated,
	},
	{
		ID: ReleaseBlockingFor, Name: "Findings holding the release",
		Definition: "The open findings the release guard names as holding the next release, by severity.",
		Basis:      "The findings the guard named when the last check of a release read the open findings; one fixed since is still counted until the next check.",
		Source:     "the report the last check of a release leaves in the checkout",
		Reader:     "launch.ReadLatestPreview", Kind: Stated,
	},
}

// Lookup is the entry id names; ok is false for an id the registry does not
// hold.
func Lookup(id string) (Figure, bool) {
	for _, f := range registry {
		if f.ID == id {
			return f, true
		}
	}
	return Figure{}, false
}
