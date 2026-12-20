// Package reviewsheet is the store and the writer of the fact sheet abcd keeps
// of how each change was reviewed (itd-2612181318193433, spc-2612181856357566,
// step 1): one sheet per branch abcd reviews, under abcd's home in a folder
// keyed on the repository's root commit as the worktree store is, so removing
// a worktree removes no sheet and nothing is committed or published.
//
// A sheet is a directory. Like the launch ledger it is written one file per
// write, never rewritten: the sheet's opening is a file (open.json), and each
// round, each set of dispositions and each event is a file of its own, named
// by its kind, its moment and its writer. The loop and a hand recording
// therefore never touch one file, and no round is lost to a race; what a sheet
// says is the fold of its files in name order (fold.go), which is how a round
// written twice is one round.
//
// The package is the writer's half of a seam (D2). It exports the writing, the
// vocabulary a record is made of and a count of what a call wrote, and nothing
// that returns a stored sheet's content; a test holds it to that. The reader,
// the join to landings and the summary belong to a package that imports this
// one and that neither the landings package nor the loop imports. A sheet
// holds no reviewer text (D7): a finding is its reviewer, location, severity
// and disposition, and a recorded return keeps only its digest.
package reviewsheet

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"time"
)

// StoreLeaf is the store's folder under abcd's home: StoreLeaf/<root-sha>/<sheet>/.
const StoreLeaf = "review-sheets"

// SchemaVersion is the version of the files this build writes.
const SchemaVersion = 1

// Keep is how long a sheet is kept, counted from the day it was last written
// (D1): long enough to compare two consecutive 90-day spans.
const Keep = 180 * 24 * time.Hour

// Route is how a lane was run: by the loop, or by hand through `abcd land`.
type Route string

const (
	RouteLoop Route = "loop"
	RouteHand Route = "hand"
)

// Cause is why a round was run (D3).
type Cause string

const (
	CauseFirst        Cause = "first"          // a first review
	CauseFix          Cause = "fix"            // a fix of the last round's findings
	CauseSync         Cause = "sync"           // a re-review after merging the default branch
	CauseFullCheckFix Cause = "full-check-fix" // a fix of a failed full check
	CauseCIFix        Cause = "ci-fix"         // a fix of a failed CI run
	CauseRecords      Cause = "records"        // a records review
	CauseDelta        Cause = "delta"          // a delta review
	CauseUnknown      Cause = "unknown"
)

// Status is how far a value is known: a model's status, a declared cause.
type Status string

const (
	StatusReported Status = "reported" // reported by the runner
	StatusAsked    Status = "asked"    // asked of the host
	StatusNamed    Status = "named"    // named by its return
	StatusDeclared Status = "declared" // declared by the author
	StatusCommit   Status = "commit"   // read from the commit
	StatusUnknown  Status = "unknown"
)

// Role is a reviewer's role.
type Role string

const (
	RoleRuthless Role = "ruthless"
	RoleSecurity Role = "security"
	RoleAuditor  Role = "auditor"
	RoleOther    Role = "other"
	RoleUnknown  Role = "unknown"
)

// Verdict is a reviewer's verdict on the head.
type Verdict string

const (
	VerdictPass    Verdict = "pass"
	VerdictFail    Verdict = "fail"
	VerdictUnknown Verdict = "unknown"
)

// Severity is a finding's severity as its reviewer gave it: one of abcd's four
// words, or blocking or note from a list's place, or unknown. It is never
// defaulted (D5).
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityMajor    Severity = "major"
	SeverityMinor    Severity = "minor"
	SeverityNitpick  Severity = "nitpick"
	SeverityBlocking Severity = "blocking"
	SeverityNote     Severity = "note"
	SeverityUnknown  Severity = "unknown"
)

// Disposition is what became of a finding (D9). The empty value, in a write,
// says nothing was declared and leaves what the sheet already holds; a finding
// with none ever given reads unknown.
type Disposition string

const (
	DispFixed   Disposition = "fixed"   // fixed in the change
	DispFiled   Disposition = "filed"   // filed as an issue
	DispLeft    Disposition = "left"    // left
	DispStruck  Disposition = "struck"  // struck by the judge
	DispUnknown Disposition = "unknown" // unknown or absent
)

// The unknowns a value falls back to.
const (
	// ModelUnknown is what an unrecorded or unusable model reads.
	ModelUnknown = "unknown"
	// LocationUnknown is a finding's location where the return names neither a
	// file nor a criterion.
	LocationUnknown = "unknown"
)

// Reviewer is one reviewer's entry in a round: its role, its model class tier,
// its model with the model's status, the model its return named where that
// differs from the one asked, its verdict, and the digest of the return, which
// is all a sheet keeps of it.
type Reviewer struct {
	// ID names the reviewer within its round; a finding names it. A write
	// that sets none takes the digest's first sixteen digits.
	ID          string  `json:"id"`
	Role        Role    `json:"role"`
	Tier        string  `json:"tier,omitempty"`
	Model       string  `json:"model"`
	ModelStatus Status  `json:"model_status"`
	NamedModel  string  `json:"named_model,omitempty"`
	Verdict     Verdict `json:"verdict"`
	Digest      string  `json:"digest,omitempty"`
}

// Finding is one finding: its reviewer, location (a file and line, a
// criterion id, or unknown), severity and disposition. No reviewer text is
// kept. Ordinal is its place among its reviewer's findings, 1-based, set by
// the writer: it is what tells two findings of one reviewer apart when both
// locations read unknown.
type Finding struct {
	Reviewer          string      `json:"reviewer"`
	Ordinal           int         `json:"ordinal,omitempty"`
	Location          string      `json:"location"`
	Severity          Severity    `json:"severity"`
	Security          bool        `json:"security,omitempty"`
	Disposition       Disposition `json:"disposition,omitempty"`
	DispositionStatus Status      `json:"disposition_status,omitempty"`
}

// Target names the sheet a write is for: the branch, the route, and for a
// loop lane its run, since a loop lane opens a new sheet with each run. A
// hand-run author who abandons a change and begins again under its name sets
// NewSheet, and the write opens a sheet before it writes.
type Target struct {
	Branch   string
	Route    Route
	Run      string
	NewSheet bool
}

// RoundInput is one round's recording. A loop round carries the run state's
// number and its cause, which the loop derives; a hand round has no number
// (the writer gives it the next in the h series) and is known by its head, so
// the returns recorded at one head are one round whatever the order or the
// cause they were recorded under. Cause "" declares none: the round keeps the
// cause it has, or reads unknown. A hand round is full only for a declared
// cause that reads the lane's own change; a loop round's Full is the loop's.
type RoundInput struct {
	Target
	Number    int
	Head      string
	Cause     Cause
	Full      bool
	Started   time.Time
	Reviewers []Reviewer
	Findings  []Finding
}

// DispositionEntry sets the disposition of the findings it names: a reviewer
// and an ordinal, or a location, or both.
type DispositionEntry struct {
	Reviewer    string
	Ordinal     int
	Location    string
	Disposition Disposition
	Status      Status
}

// DispositionInput sets dispositions on a round of an open sheet.
type DispositionInput struct {
	Target
	// Round is the round's label as Written named it: "3", or "h2".
	Round   string
	Entries []DispositionEntry
}

// The events a sheet records beside its rounds.
const (
	// EventCapLanded marks a lane landed at its fix-round cap, with its route,
	// builder and changed-file count.
	EventCapLanded = "cap-landed"
	// EventFullCheckFailed records the full check's failure on a head, with
	// the path of its log.
	EventFullCheckFailed = "full-check-failed"
	// EventTierMove records that a failed round moved a role up a tier.
	EventTierMove = "tier-move"
	// EventBuilder records the lane's builder with its status.
	EventBuilder = "builder"
	// EventLanded records that the lane landed. It is data only: it closes
	// nothing, and no step of the writer reads it.
	EventLanded = "landed"
)

// Builder is the lane's first writer model, with the status of its naming.
type Builder struct {
	Model  string `json:"model"`
	Status Status `json:"status"`
}

// EventInput is one event of an open sheet.
type EventInput struct {
	Target
	Name string
	Head string
	// LogPath is the full check's log, for EventFullCheckFailed.
	LogPath string
	Builder Builder
	// ChangedFiles is the lane's changed-file count over the last full
	// round's range, for EventCapLanded.
	ChangedFiles int
}

// Returned names one return a call recorded, with its verdict: what a call
// wrote, never what the store held before.
type Returned struct {
	Reviewer string
	Role     Role
	Verdict  Verdict
	Digest   string
}

// Written is what one write did, and nothing the store held before: the
// sheet's name, whether this write opened it, the round's label, its head and
// the cause it now carries, and the returns this call recorded.
type Written struct {
	Sheet  string
	Opened bool
	Round  string
	Head   string
	Cause  Cause
	// Returns are the returns this call recorded.
	Returns []Returned
	// Notice is one line the caller may say: a stored sheet that could not be
	// read and was passed over.
	Notice string
}

// digestOf is the digest a recorded return is kept by: the SHA-256 of its
// text, in hex. The text itself goes no further than the caller.
func digestOf(returnText string) string {
	sum := sha256.Sum256([]byte(returnText))
	return hex.EncodeToString(sum[:])
}

// StatusFromRunState maps the status the loop's run state keeps for a
// reviewer's model onto the sheet's: unsent (the reviewer route answered and
// was sent no model) is named by its return; an unrecorded status is unknown.
func StatusFromRunState(s string) Status {
	switch s {
	case "unsent":
		return StatusNamed
	case "reported":
		return StatusReported
	case "asked":
		return StatusAsked
	}
	return StatusUnknown
}

// ValidModel reports whether m is a model's name a sheet can hold: a
// declaration naming anything else, or "unknown", would be read unknown.
func ValidModel(m string) bool { return m != ModelUnknown && modelRe.MatchString(m) }

var (
	digestRe   = regexp.MustCompile(`^[0-9a-f]{64}$`)
	commitRe   = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)
	modelRe    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/@+\[\]-]{0,99}$`)
	tokenRe    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,63}$`)
	locationRe = regexp.MustCompile(`^(?:[A-Za-z0-9_./@+-]{1,300}(?::[0-9]{1,7}(?:-[0-9]{1,7})?)?|criterion:[A-Za-z0-9_.-]{1,80})$`)
)
