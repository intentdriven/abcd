// Package ahoy is abcd's install/update engine for `abcd ahoy`. It follows a
// detect -> contract -> apply architecture: a single detection pass builds an
// in-memory DetectionResult (the ahoy-state shape) and every sub-verb (install,
// dry-run, doctor, bare status) is a thin consumer of that one pass. Idempotency
// is a property of detection, never a version stamp: every check compares actual
// on-disk/registry state.
//
// The package performs I/O only under a caller-supplied cwd and the user-scope
// ~/.abcd.noindex/ store (and, on install, an owned PATH copy). It never writes to
// stdout, never calls os.Exit, and never imports a transport (cobra/MCP), so it
// is fully testable and reusable across surfaces. Interactive decisions are
// routed through the injected Prompter seam.
package ahoy

import "github.com/intentdriven/abcd/internal/core/tools"

// FolderKind is the classification of the folder ahoy runs in. There is no
// workspace layer: abcd manages exactly one kind of folder, a repository.
type FolderKind string

const (
	// ManagedRepo is a git repo abcd already manages (a strong marker fired).
	ManagedRepo FolderKind = "managed-repo"
	// UnmanagedRepo is a git repo with no abcd markers yet (adoptable).
	UnmanagedRepo FolderKind = "unmanaged-repo"
	// UnmanagedFolder is not a git repo and has no abcd markers.
	UnmanagedFolder FolderKind = "unmanaged-folder"
)

// GapCategory groups gaps for the one-approval-per-category apply protocol.
type GapCategory string

const (
	// SafeAutocreate covers artefacts written without a per-item prompt once
	// the category is approved (the .abcd/ skeleton, history-store dirs).
	SafeAutocreate GapCategory = "safe-autocreate"
	// ConfigChange covers transparent-confirm changes (visibility, symlink).
	ConfigChange GapCategory = "config-change"
	// PluginOwned covers the marker block and the (verify-only) hook manifest.
	PluginOwned GapCategory = "plugin-owned"
	// Dependency covers the external tools a capability uses (itd-63): each gap
	// carries the tool registry's explanation, and a tool is installed only on
	// an answer the front door's confirmation returns, never on the category
	// approval alone.
	Dependency GapCategory = "dependency"
	// UserState covers ~/.abcd.noindex/history registry state (guided, never auto-edited).
	UserState GapCategory = "user-state"
	// StatusLine covers the host harness's status-line wiring (spc-70). Its one
	// gap is advisory and is never written under --yes: the wiring rewrites a
	// harness-wide user setting and takes element choices, so only an answered
	// prompt writes it.
	StatusLine GapCategory = "status-line"
	// OracleRouting covers accepting abcd's proposed model-tier routing table,
	// at the machine and, offered separately, at the repository
	// (itd-2609170822093401). Its gaps are advisory and never written under
	// --yes: a routing table decides which model every delegated step asks
	// for, so only an answered prompt accepts one.
	OracleRouting GapCategory = "oracle-routing"
	// DrainRule (drain_rule.go) covers adding the repository's drain
	// eligibility record. Its gap is advisory and never written under --yes:
	// the record decides what an unattended agent may do in the repository, so
	// only an answered prompt adds one.
)

// Gap is one detected discrepancy between desired and actual state.
type Gap struct {
	ID         string      `json:"id"`
	Category   GapCategory `json:"category"`
	Scope      string      `json:"scope"` // "repo" | "machine"
	Title      string      `json:"title"`
	Detail     string      `json:"detail"`
	FixHint    string      `json:"fix_hint"`
	Required   bool        `json:"required"`   // advisory gaps set false
	Resolvable bool        `json:"resolvable"` // false => diagnostic only
	// Tool is the tool registry's explanation for a dependency gap (itd-63):
	// what the tool is, whether this capability needs it, what works without
	// it, and the exact install step. Absent on every other gap.
	Tool *tools.Explanation `json:"tool,omitempty"`
}

// RepoIdentity is the deterministic identity of the repo under cwd.
type RepoIdentity struct {
	Name    string `json:"name"`
	Github  string `json:"github"`
	RootSHA string `json:"root_sha"`
	// rootErr is why RootSHA is "" when git did not answer for a repository
	// (gitutil.ErrNoRootAnswer): nil when RootSHA is
	// the answer, "" included. Unexported, so the JSON envelope is unchanged.
	rootErr error
}

// RootErr reports why the root commit is unknown when git did not answer for
// the repository, and nil when RootSHA is git's answer — an empty RootSHA with
// a nil RootErr is a directory outside any repository, or one with no commits.
// A caller that would key, create or refuse anything on an empty RootSHA asks
// this first, so a failed git call is never read as "no repository"
// (iss-2610051434156079).
func (id RepoIdentity) RootErr() error { return id.rootErr }

// DetectionResult is the canonical envelope. dry-run marshals exactly this
// (with Adopted=nil).
type DetectionResult struct {
	FolderKind       FolderKind     `json:"folder_kind"`
	Adopted          *bool          `json:"adopted"` // nil on detect/dry-run
	RootSHA          string         `json:"root_sha"`
	PluginRootStatus string         `json:"plugin_root_status"` // "resolved" | "missing"
	RepoIdentity     RepoIdentity   `json:"repo_identity"`
	Signals          map[string]any `json:"signals"`
	// Guard is the execution-time shell guard's health. It is reported on every
	// pass over a repo, healthy or not: a guard that fails open looks exactly like
	// a working one from inside a session, so the state has to be legible from
	// outside.
	//
	// A POINTER, omitted entirely for an unmanaged folder — like Banlist below and
	// for the same reason: its fields are definite booleans, so a never-computed
	// zero value would serialise four `false` facts (and no detail) that read as "a
	// broken guard" to a consumer that never asked about a repo, in a document that
	// simultaneously reports the plugin root resolved.
	Guard *GuardHealth `json:"guard,omitempty"`
	// Banlist is the two-layer name guard's state. Like Guard it is reported on
	// every pass over a repo — and it carries its own reach, because a private layer
	// that looks installed says nothing about what a pull request is checked against.
	//
	// A POINTER, omitted entirely for an unmanaged folder: the states it reports are
	// named strings ("absent", "foreign") and its ignore flag is warning-polarity, so
	// a zero value would serialise undeclared states and a false that reads as "the
	// store is trackable" to a consumer that never asked about a repo.
	Banlist *BanlistHealth `json:"banlist,omitempty"`
	Gaps    []Gap          `json:"gaps"`
	// Readme is the README question pair as the plugin page relays it, carried
	// by DryRun while the question is open (readme.offered) and omitted
	// otherwise (spc-2610031704338417).
	Readme *ReadmeView `json:"readme,omitempty"`
	// Sessions is the live brief session questions as the plugin page relays
	// them, carried by DryRun while they are open (sessions.offered) and
	// omitted otherwise (spc-2610141709430146 step 6).
	Sessions *SessionsView `json:"sessions,omitempty"`

	// pluginRoot is the resolved plugin root; not serialized.
	pluginRoot string
	// readmeUnoffered: this pass left the README question out because it
	// would offer no part at the stored visibility (detect); not serialized.
	readmeUnoffered bool
}

// InstallConfig is the four configuration values collected/loaded during install.
type InstallConfig struct {
	Visibility    string // private | public
	DocsTarget    string // claude_md | agents_md | both | skip
	OracleBackend string // host-delegated | native | cli | api | mcp
	ScanDeep      *bool  // nil = unset (gap not emitted)
}

// InstallOptions encodes the non-interactive prompt-protocol flags.
type InstallOptions struct {
	Adopt              *bool                // --adopt / --refuse-adopt / nil
	Yes                bool                 // approve every resolvable category
	ApprovedCategories map[GapCategory]bool // nil => interactive; explicit => partial subset
	ValueOverrides     map[string]string    // visibility/docs_target/oracle_backend/scan_deep
	// Dev requests the track-latest dogfood mode: the PATH entry becomes a shim
	// that rebuilds abcd from the source tip on every call and execs the fresh
	// binary (failing loudly on a broken build), instead of a symlink to the
	// pinned built binary. --dev.
	Dev bool
	// BinDir is an explicit directory for the PATH entry (--bin-dir), the only
	// way to reach a system-wide location. Empty means the default single-user
	// location (~/.local/bin), or an existing owned install adopted in place.
	// abcd NEVER escalates privileges: a BinDir it cannot write to is a loud
	// error, never a silent skip and never a re-run under sudo.
	BinDir string
	// Attribution opts this repo into the committed prepare-commit-msg prompt that
	// asks every commit to declare whether a tool assisted it. --attribution.
	//
	// Opt-IN, never a default: the hook stamps a convention onto every commit
	// message, which is an opinion a repo adopts rather than one abcd may assume.
	// The choice is PERSISTED (`attribution.hook` in config.json), so a later plain
	// install keeps the hook instead of making the maintainer re-pass the flag to
	// keep something they already chose.
	Attribution bool
	// Outbound is the one outbound switch: it opts this repo into both outbound
	// checks at once, the committed commit-msg hook that runs `abcd lint
	// outbound` over every commit message and the shell guard's check of the
	// title, body and body file a posting gh command hands the forge. --outbound.
	//
	// Opt-IN, never a default: a hook that refuses a commit and a guard that
	// refuses a post each change how work in the repository goes, which is the
	// repository's choice (iss-2609250834251447, iss-2610142210511831). One
	// switch turns on both, by the product thinker's ruling of 2026-10-15
	// (iss-2610152024327989); it replaced --outbound-hook and --outbound-forge.
	// The choice is PERSISTED as `outbound.hook` and `outbound.forge` in
	// config.json, so a later plain install keeps both. On this explicit opt-in
	// alone, install also writes this clone's `git config --local abcd.binary`
	// to the PATH copy whose provenance it verified (iss-2610152024267547).
	Outbound bool
	// AllowStaleBinary overrides the itd-111 staleness refusal: an install run
	// through a binary that is stale against its source tip, or whose vintage
	// cannot be determined, otherwise refuses before any write. The override is
	// the documented escape when a rebuild is not an option. --allow-stale-binary.
	AllowStaleBinary bool
	// ConfirmTool is asked, once per missing tool, whether to run the tool
	// registry's install step (itd-63). The front door supplies it: the CLI
	// asks at a terminal, or answers yes for a tool the person named with
	// --install-tool. Nil is a no for every tool, so a caller that asks nothing
	// installs nothing. The category approval never stands in for it.
	ConfirmTool tools.Confirm
	// ReadmeParts is --readme-parts as given: a comma-separated list of the
	// README parts abcd keeps current, or none; "" is the flag not given. It
	// answers the README question in any run, --yes included, and is stored as
	// readme.parts (readme_apply.go); a value ParseReadmeParts refuses refuses
	// the install before any write.
	ReadmeParts string
	// LiveSessions is --live-sessions as given: local, cloud, both or none;
	// "" is the flag not given. It answers the live brief session questions
	// in any run, --yes included, and is stored as sessions.live
	// (sessions_ask.go); a value ParseLiveSessions refuses refuses the
	// install before any write.
	LiveSessions string
	// ApproveDependency answers the dependency category's question yes without
	// asking it: the front door sets it when the person named a tool to
	// install (--install-tool), which is that answer given in advance. Every
	// other category is still asked, or pre-answered, as before.
	ApproveDependency bool
	// VerifyProvenance verifies a release artefact's SLSA build provenance by
	// its sha256, for the release tag the cache attestation names (the
	// provenance must name the commit that tag resolves to), returning the
	// verified signer identity. Promoting the
	// plugin's cached release binary to the PATH copy runs it before anything
	// is written, and any failure refuses (iss-2610120617515834): the cache
	// was checked against checksums.txt from the same release page as the
	// binary, which whoever can change that page can change too. The front
	// door supplies abcd update's own in-process check
	// (update.ReleaseProvenance), one primitive for both verbs; this package
	// cannot import it, because update imports ahoy. Nil refuses every
	// promotion: there is no unverified path.
	VerifyProvenance ProvenanceCheck
	// DownloadAbcd fetches and verifies a release binary for the download
	// question setup asks where abcd is not on the PATH (abcd_download.go):
	// the front door supplies abcd update's checked fetch, since update
	// imports this package. Nil offers no download.
	DownloadAbcd DownloadRelease
	// OnlyWaiting is the setup the yes to the after-update offer runs
	// (spc-2610170635097509, step 7): only the questions and changed
	// defaults Waiting returns for this repository are put to the prompter,
	// and every other question is left unanswered, as deciding later leaves
	// it. The yes approved the run, so every kind of change is approved up
	// front and no approval is put. With Yes no question is answered at all,
	// waiting or not: --yes is never a person's answer to a value question.
	// --only-waiting.
	OnlyWaiting bool
}

// ProvenanceCheck verifies a release artefact's build provenance by its
// sha256 digest, as the build of release tag, and returns the verified signer
// identity.
type ProvenanceCheck func(tag string, digest []byte) (signer string, err error)

// InstallResult is the outcome of Install.
type InstallResult struct {
	Status string `json:"status"` // already_up_to_date | clean | partial | aborted | refused
	// Warnings names what keeps abcd's rules from reaching an agent tool in
	// this project and only the person can end: a tool's own conventions file
	// holding the person's words, which that tool reads in place of AGENTS.md
	// and abcd never edits or removes, then what hides AGENTS.md from outside
	// the project's own files: a personal file at the root, a file in a folder
	// above it, an old host (host_reach.go) (itd-2610030814013772). Each is one
	// line; a front door prints them first, before the headline.
	Warnings           []string `json:"warnings"`
	Writes             []string `json:"writes"`
	Changes            []string `json:"changes,omitempty"`   // value overwrites an explicit override forced ("visibility: private -> public")
	Remaining          []string `json:"remaining"`           // required+resolvable gap ids left
	DeclinedCategories []string `json:"declined_categories"` // sorted category wire values
	// Notes carries an apply step's loud refusal — a thing abcd deliberately did
	// not do, and why. A refusal that only shows up as a still-open gap reads as a
	// silent failure, so the reason travels with the result.
	Notes []string `json:"notes,omitempty"`
	// OptionalSkipped names the optional gaps a --yes run deliberately did not
	// apply: the person's own identity record (and moving a pin the
	// repository still stores), the status-line offer and the two model-tier
	// routing offers (which accept a table only on an answer). --yes approves
	// every resolvable CATEGORY, but it never records who a person commits as,
	// because that captures whatever git identity happens to be configured and
	// an unattended run would record a sandbox or agent identity; and it never
	// wires the status line, because that rewrites a harness-wide user setting
	// and takes element choices only a prompt can carry. The exclusion is
	// reported rather than assumed: a run that says "already up to date" while
	// leaving optional work on the table has to say so (iss-166).
	OptionalSkipped []string `json:"optional_skipped,omitempty"`
	// Headline says in one plain sentence what the run amounted to, and Summary
	// explains every reported item (each write, each declined kind of change,
	// the required work still outstanding, the optional steps left undone) as
	// what it is, why it matters and what, if anything, to do. They are for
	// the person who ran the install; the fields above stay the exact record
	// (iss-164).
	Headline string        `json:"headline"`
	Summary  []SummaryItem `json:"summary"`
	// Report is the three-part report setup ends on (setup_report.go): done,
	// needs you and next, or one line for a repository already set up.
	Report SetupReport `json:"report"`
	// needs is the needs-you checklist the run found in its last detection.
	needs []ReportStep
	// noted is the report's noted sentences.
	noted []string
	// limitsUnread is why a question-limits layer was not read, when one was
	// not: the run's questions were measured at abcd's defaults
	// (LimitsUnread).
	limitsUnread string
	// writeKinds runs parallel to Writes: what each write is, which the summary
	// explains. Unexported, so the wire shape is unchanged.
	writeKinds []writeKind
	// unverifiedCheck is the hand check for the owned copy whose provenance
	// failed, which the summary gives under UnverifiedCopyGapID.
	unverifiedCheck string
	// unverifiedWhy names why that copy was not verified when a fact other
	// than the check says so (its release is older than the mark).
	unverifiedWhy string
	// readmeAwaitsConfig is set when the run reports the README question
	// skipped and ends with no .abcd/config.json to keep its answer in, so the
	// summary names the starter files first (iss-2610120505551170).
	readmeAwaitsConfig bool
	// sessionsAwaitsConfig is the same for the live brief session question.
	sessionsAwaitsConfig bool
	// heldByHooks is the status the run would have had but for committed
	// hooks git does not run, which make it partial (iss-2610241134315056);
	// "" when they did not.
	heldByHooks string
	// owed is the kinds of change the repository still lacks something in
	// (owedCategories).
	owed map[GapCategory]bool
}

// ReadmeAwaitsConfig reports whether the run left the README question
// unanswered with no .abcd/config.json to keep the answer in: until abcd's
// starter files exist, the question is not asked and --readme-parts is
// refused, so the way to answer it starts with creating them.
func (r InstallResult) ReadmeAwaitsConfig() bool { return r.readmeAwaitsConfig }

// SessionsAwaitsConfig is ReadmeAwaitsConfig for the live brief session
// question, whose answer is kept in the same file and whose --live-sessions is
// refused there too.
func (r InstallResult) SessionsAwaitsConfig() bool { return r.sessionsAwaitsConfig }

// ApplyResult is the outcome of one apply step.
type ApplyResult struct {
	Category     GapCategory
	GapsResolved []string
	GapsSkipped  []string
	Notes        []string
}

// MarkerReceipt records the per-target outcome of the uninstall marker removal.
type MarkerReceipt struct {
	Removed []string `json:"removed"` // relative filenames a block was stripped from
	Skipped []string `json:"skipped"` // relative filenames left untouched
}

// SymlinkReceipt records the outcome of the uninstall symlink removal.
type SymlinkReceipt struct {
	Target  string `json:"target"`
	Removed bool   `json:"removed"`
	Note    string `json:"note"`
}

// StatusLineReceipt records the outcome of the uninstall status-line restore:
// whether the harness's status line was handed back to the command recorded
// before abcd took the row, and — restored or not — why. The note is rendered
// for a human and carries no home path.
type StatusLineReceipt struct {
	Restored bool   `json:"restored"`
	Note     string `json:"note"`
}

// ShellPathReceipt is what uninstall did with the PATH line abcd added to the
// person's shell settings.
type ShellPathReceipt struct {
	Removed bool   `json:"removed"`
	Note    string `json:"note"`
}

// UninstallReceipt is the outcome of Uninstall.
type UninstallReceipt struct {
	Marker     MarkerReceipt     `json:"marker"`
	Readme     ReadmeReceipt     `json:"readme"`
	Symlink    SymlinkReceipt    `json:"symlink"`
	StatusLine StatusLineReceipt `json:"status_line"`
	ShellPath  ShellPathReceipt  `json:"shell_path"`
	// Tools is what became of each tool copy abcd installed and recorded in
	// ~/.abcd.noindex/tools.json: removed while still the bytes abcd wrote,
	// left untouched otherwise (itd-2610240918594138, criterion 4).
	Tools []tools.Removal `json:"tools"`
	// ToolsNote is set when the record could not be read or rewritten.
	ToolsNote string `json:"tools_note,omitempty"`
}

// DoctorReport is the outcome of Doctor: the detection envelope plus read-only
// cross-machine reconciliation gaps.
type DoctorReport struct {
	Detection DetectionResult `json:"detection"`
	AuditGaps []Gap           `json:"audit_gaps"`
}

// Prompter is the interactive seam. The CLI supplies interactive impls;
// non-interactive modes supply refusing impls that auto-decline rather than
// block on stdin.
type Prompter interface {
	// Confirm asks a yes/no question and returns the answer.
	Confirm(question string) bool
	// Prompt asks the user to pick one of choices, defaulting to def.
	Prompt(key string, choices []string, def string) string
}

// RefusingPrompter auto-declines every confirm and returns the default for
// every prompt. It is the safe default for non-interactive callers.
type RefusingPrompter struct{}

// Confirm always declines.
func (RefusingPrompter) Confirm(string) bool { return false }

// Prompt always returns the supplied default.
func (RefusingPrompter) Prompt(_ string, _ []string, def string) string { return def }
