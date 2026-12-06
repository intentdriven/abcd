package cli

// barestate.go: what a bare group verb prints (Design labs, CLI output, F-17;
// cli-style rule 16). `abcd docs`, `abcd history` and the seven others printed
// their help page, 20 to 35 lines with a 242-column flag line. Each now shows
// the state it holds through the summary renderer: what it can read cheaply,
// offline and without writing, and, where a group holds no state of its own,
// its sub-verbs as a tree of a label and one command each. `--help` still
// prints the help; `--json` still prints it too, as it always did, because a
// bare verb's JSON is a contract (cli-style rule 12) and the bare verbs had
// none. Every path exits 0, as the help did: a state that cannot be read is a
// warning above the sub-verb tree, never a refusal.

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/docfidelity"
	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/core/history"
	"github.com/intentdriven/abcd/internal/core/ideate"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/positioning"
	coresession "github.com/intentdriven/abcd/internal/core/session"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
)

// stateRunE is a bare group verb's RunE: the model state builds, drawn by
// the summary renderer. Under --json it prints the help, as the bare verb
// always has.
func stateRunE(asJSON *bool, state func() summary.Model) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, _ []string) error {
		if asJSON != nil && *asJSON {
			return cmd.Help()
		}
		writeSummary(cmd.OutOrStdout(), state(), false)
		return nil
	}
}

// checkoutHere is the checkout the working directory is in, or "" outside one.
func checkoutHere() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	root, err := gitutil.CheckoutRoot(cwd, "the state")
	if err != nil {
		return ""
	}
	return root
}

// unreadable is a group's sub-verb tree under one warning, for a state that
// could not be read: the verbs still say what the group does.
func unreadable(m summary.Model, warning string) summary.Model {
	m.Warnings = append(m.Warnings, summary.Warning{Text: warning})
	m.Facts, m.Headlines = nil, nil
	return m
}

// ---- abcd docs -------------------------------------------------------------

// docsState is what bare `abcd docs` reads: the citation baseline the docs
// lint enforces (nil when the repository has not armed it) and the brief's
// coverage of the shipped surfaces with the saved review for HEAD (Armed
// false when the repository's brief does not describe a binary it ships).
type docsState struct {
	Citations   *docsCitations
	CiteBroken  bool // the citation gate is armed but its record cannot be read
	Fidelity    bool
	Surfaces    int
	Uncovered   int
	Review      docfidelity.ReviewStatus
	OutsideRepo bool
}

type docsCitations struct {
	Cited, Owed, Broken int
}

func readDocsState() docsState {
	root := checkoutHere()
	if root == "" {
		return docsState{OutsideRepo: true}
	}
	var st docsState
	switch sum, armed, err := citationSummary(root); {
	case err != nil:
		st.CiteBroken = true
	case armed:
		st.Citations = &docsCitations{Cited: sum.Cited, Owed: sum.Owed, Broken: sum.Broken}
	}
	if docfidelity.Armed(root) {
		if snap, err := SurfaceSnapshot(root); err == nil {
			if v, _, err := docfidelity.Gate(root, snap.Commands, nil, true); err == nil {
				st.Fidelity = true
				st.Surfaces = len(v.Coverage) + len(v.Uncovered)
				st.Uncovered = len(v.Uncovered)
				st.Review = docfidelity.ReviewNone
				if v.Review != nil {
					st.Review = v.Review.Status
				}
			}
		}
	}
	return st
}

var docsVerbs = []summary.Verb{
	{Label: "Refresh the citation baseline", Command: "abcd docs cite refresh"},
	{Label: "Judge the brief against the binary", Command: "abcd docs fidelity"},
}

// docsModel draws the docs state: the citations and the brief's coverage as
// headlines, what is owed as groups by the command that clears them.
func docsModel(st docsState) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd docs"}, Verbs: docsVerbs}
	if st.OutsideRepo {
		return unreadable(m, "Not in a checkout")
	}
	if st.CiteBroken {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Citation baseline unreadable", Sub: "abcd lint docs"})
	}
	if st.Citations == nil && !st.Fidelity {
		return m
	}
	m.Verbs = nil
	if c := st.Citations; c != nil {
		m.Headlines = append(m.Headlines, summary.Headline{Mark: summary.MarkPositive, Label: "Citations current", Count: c.Cited - c.Owed})
		if c.Owed > 0 {
			m.Headlines = append(m.Headlines, summary.Headline{Mark: summary.MarkNegative, Label: "Citations owed", Count: c.Owed,
				Groups: []summary.Group{
					{Label: "Unrecorded or overdue", Count: c.Owed - c.Broken, Sub: "abcd docs cite refresh"},
					{Label: "Broken", Count: c.Broken, Sub: "abcd lint docs"},
				}})
			m.Run.Command = "abcd docs cite refresh"
		}
	}
	if st.Fidelity {
		m.Headlines = append(m.Headlines, summary.Headline{Mark: summary.MarkPositive, Label: "Surfaces in the brief",
			Count: st.Surfaces - st.Uncovered, Sub: reviewWords(st.Review)})
		if st.Uncovered > 0 {
			m.Headlines = append(m.Headlines, summary.Headline{Mark: summary.MarkNegative, Label: "Not in the brief", Count: st.Uncovered,
				Sub: "abcd docs fidelity"})
		}
		if st.Uncovered > 0 || st.Review != docfidelity.ReviewMatch {
			m.Run.Command = "abcd docs fidelity"
		}
	}
	return m
}

// reviewWords is the saved docs review for HEAD, in a few words.
func reviewWords(s docfidelity.ReviewStatus) string {
	switch s {
	case docfidelity.ReviewMatch:
		return "Docs review saved for this commit"
	case docfidelity.ReviewStale:
		return "Docs review is for an older commit"
	case docfidelity.ReviewHold:
		return "Docs review holds false sentences"
	case docfidelity.ReviewInvalid, docfidelity.ReviewInconclusive:
		return "Docs review is " + string(s)
	}
	return "No docs review for this commit"
}

// ---- abcd history ----------------------------------------------------------

func readHistoryState() (history.Peek, bool) {
	root := checkoutHere()
	if root == "" {
		return history.Peek{}, false
	}
	sha, err := gitutil.RootCommit(root)
	if err != nil || sha == "" {
		return history.Peek{}, false
	}
	p, err := history.PeekStore(root, sha)
	if err != nil {
		return history.Peek{}, false
	}
	return p, true
}

var historyVerbs = []summary.Verb{
	{Label: "Store what is staged", Command: "abcd history drain"},
	{Label: "List stored transcripts", Command: "abcd history list"},
	{Label: "Store a transcript file", Command: "abcd history capture <file>"},
}

// historyModel draws the transcript store: what is stored, and what is not
// yet, by the command that stores or clears it.
func historyModel(p history.Peek, ok bool) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd history"}, Verbs: historyVerbs}
	if !ok {
		return unreadable(m, "Store unreadable here")
	}
	m.Verbs = nil
	m.Facts = []summary.Fact{{Count: p.Stored, Noun: "transcripts stored", Sub: "Redacted, one per session or agent"}}
	waiting := p.Staged + p.Pending
	if waiting+p.Quarantined > 0 {
		m.Headlines = []summary.Headline{{Mark: summary.MarkNegative, Label: "Not yet stored", Count: waiting + p.Quarantined,
			Groups: []summary.Group{
				{Label: "Awaiting redaction", Count: waiting, Sub: "abcd history drain"},
				{Label: "Quarantined", Count: p.Quarantined, Sub: "abcd history staged"},
			}}}
	}
	if p.Legacy {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Old store not yet moved", Sub: "abcd history list"})
	}
	if p.Overdue > 0 {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Staged over a week ago", Sub: "abcd history drain"})
	}
	switch {
	case waiting > 0:
		m.Run.Command = "abcd history drain"
	case p.Quarantined > 0:
		m.Run.Command = "abcd history staged"
	}
	return m
}

// ---- abcd session ----------------------------------------------------------

// sessionState is the live brief sessions this checkout is set up for: the
// stored answer (local, cloud, both or none; Answered false when none is
// stored) and whether the team's sign-in app is recorded.
type sessionState struct {
	Where       string
	Answered    bool
	App         bool
	Unreadable  bool
	OutsideRepo bool
}

func readSessionState() sessionState {
	root := checkoutHere()
	if root == "" {
		return sessionState{OutsideRepo: true}
	}
	where, answered, err := ahoy.LiveSessions(root)
	if err != nil {
		return sessionState{Unreadable: true}
	}
	id, err := coresession.ReadAppClientID(root)
	return sessionState{Where: where, Answered: answered, App: err == nil && id != ""}
}

var sessionVerbs = []summary.Verb{
	{Label: "Set up the team's sign-in app", Command: "abcd session setup"},
	{Label: "Start a session on this computer", Command: "abcd session start"},
	{Label: "Run the team's relay", Command: "abcd session serve"},
	{Label: "Write the relay's blueprint", Command: "abcd session blueprint"},
	{Label: "Write the session's page", Command: "abcd session page --out <dir>"},
}

// sessionModel draws where live sessions may run as the title's mode, a
// warning for what is not set up, and the sub-verbs, which hold no count.
func sessionModel(st sessionState) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd session"}, Verbs: sessionVerbs}
	switch {
	case st.OutsideRepo:
		m.Warnings = []summary.Warning{{Text: "Not in a checkout"}}
		return m
	case st.Unreadable:
		m.Warnings = []summary.Warning{{Text: "Setup unreadable"}}
		return m
	case !st.Answered:
		m.Warnings = []summary.Warning{{Text: "Live sessions not set up"}}
		m.Run.Command = "abcd session setup"
		return m
	case st.Where == ahoy.LiveSessionsNone:
		m.Title.Mode = "off"
		return m
	}
	m.Title.Mode = st.Where
	switch {
	case !st.App:
		m.Warnings = []summary.Warning{{Text: "No sign-in app recorded"}}
		m.Run.Command = "abcd session setup"
	case st.Where == "cloud":
		m.Run.Command = "abcd session blueprint"
	default:
		m.Run.Command = "abcd session start"
	}
	return m
}

// ---- abcd scribe -----------------------------------------------------------

// scribeState is the reading runs filed in the issue ledger and their items,
// answered (a disposition directory keyed on the item exists) or not.
type scribeState struct {
	Runs, Answered, Waiting int
	OutsideRepo             bool
}

func readScribeState() scribeState {
	root := checkoutHere()
	if root == "" {
		return scribeState{OutsideRepo: true}
	}
	ledger := filepath.Join(root, filepath.FromSlash(capture.LedgerRelPath))
	var st scribeState
	runs, _ := os.ReadDir(filepath.Join(ledger, issueschema.ReadingsDir))
	for _, run := range runs {
		if !run.IsDir() {
			continue
		}
		st.Runs++
		items, _ := os.ReadDir(filepath.Join(ledger, issueschema.ReadingsDir, run.Name()))
		for _, it := range items {
			id, isRecord := strings.CutSuffix(it.Name(), ".md")
			if it.IsDir() || !isRecord || !strings.HasPrefix(id, issueschema.ReadingItemFamily+"-") {
				continue
			}
			if fi, err := os.Lstat(filepath.Join(ledger, issueschema.DispositionsDir, id)); err == nil && fi.IsDir() {
				st.Answered++
			} else {
				st.Waiting++
			}
		}
	}
	return st
}

var scribeVerbs = []summary.Verb{
	{Label: "Build a scribe's context", Command: "abcd scribe assemble --run <id>"},
	{Label: "Ingest what it transcribed", Command: "abcd scribe ingest --scribe-json <f>"},
}

// scribeModel draws the reading runs and their items, answered and waiting.
func scribeModel(st scribeState) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd scribe"}, Verbs: scribeVerbs}
	if st.OutsideRepo {
		return unreadable(m, "Not in a checkout")
	}
	m.Facts = []summary.Fact{{Count: st.Runs, Noun: "reading runs filed in the issue ledger"}}
	if st.Runs == 0 {
		m.Facts[0].Sub = "abcd reading"
		return m
	}
	m.Verbs = nil
	m.Headlines = []summary.Headline{{Mark: summary.MarkPositive, Label: "Items answered", Count: st.Answered}}
	if st.Waiting > 0 {
		m.Headlines = append(m.Headlines, summary.Headline{Mark: summary.MarkNegative, Label: "Items waiting", Count: st.Waiting,
			Sub: "abcd scribe assemble --run <id>"})
		m.Run.Command = "abcd scribe assemble --run <id>"
	}
	return m
}

// ---- abcd guard ------------------------------------------------------------

// guardState is the hazard registry in force here: its rules by tier, whether
// it is switched off, and whether the repository's own layer was dropped.
type guardState struct {
	Refused, Warned int
	Disabled        bool
	LayerDropped    bool
}

func readGuardState() guardState {
	root := checkoutHere()
	var reg guard.Registry
	var err error
	if root == "" {
		reg = guard.Defaults()
	} else {
		reg, err = guard.Load(root)
	}
	st := guardState{Disabled: reg.Disabled, LayerDropped: err != nil}
	for _, e := range reg.Entries {
		switch e.Tier {
		case guard.TierBlocker:
			st.Refused++
		case guard.TierWarn:
			st.Warned++
		}
	}
	return st
}

// guardModel draws the rules in force, refused and warned, and the command
// that lists every one.
func guardModel(st guardState) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd guard"}}
	if st.Disabled {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Guard switched off", Sub: guard.RepoRelPath})
	}
	if st.LayerDropped {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Repo rules dropped", Sub: guard.RepoRelPath})
	}
	m.Facts = []summary.Fact{
		{Count: st.Refused, Noun: "hazards the guard refuses"},
		{Count: st.Warned, Noun: "hazards it warns about"},
	}
	m.Run.Command = "abcd rules SHELL"
	return m
}

// ---- abcd ideate -----------------------------------------------------------

// ideateState is the verdicts recorded about this repository, in the
// person's private store and in the repository's research store.
type ideateState struct {
	Private, Public int
	OutsideRepo     bool
}

func readIdeateState() ideateState {
	root := checkoutHere()
	if root == "" {
		return ideateState{OutsideRepo: true}
	}
	sha, err := gitutil.RootCommit(root)
	if err != nil || sha == "" {
		return ideateState{OutsideRepo: true}
	}
	st := ideateState{Public: countRecords(filepath.Join(root, filepath.FromSlash(ideate.ResearchRelDir), sha))}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		st.Private = countRecords(filepath.Join(home, filepath.FromSlash(ideate.PrivateRel), sha))
	}
	return st
}

// countRecords is the markdown files in dir, none when it cannot be read.
func countRecords(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if e.Type().IsRegular() && strings.HasSuffix(e.Name(), ".md") {
			n++
		}
	}
	return n
}

// ideateModel draws the verdicts recorded, private and public.
func ideateModel(st ideateState) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd ideate"}}
	if st.OutsideRepo {
		m.Verbs = []summary.Verb{{Label: "Record a gauntlet's verdict", Command: "abcd ideate record <slug>"}}
		return unreadable(m, "Not in a checkout")
	}
	m.Facts = []summary.Fact{
		{Count: st.Private, Noun: "verdicts kept private", Sub: "In your home folder"},
		{Count: st.Public, Noun: "verdicts public", Sub: "In the repository's research store"},
	}
	return m
}

// ---- abcd identity ---------------------------------------------------------

// identityState is the identity block and the registered surfaces checked
// against it.
type identityState struct {
	Recorded               bool
	InStep, Adrift, Absent int
	Unreadable             bool
	OutsideRepo            bool
}

func readIdentityState() identityState {
	root := checkoutHere()
	if root == "" {
		return identityState{OutsideRepo: true}
	}
	cfg, ok, err := positioning.LoadConfig(root)
	switch {
	case err != nil:
		return identityState{Unreadable: true}
	case !ok:
		return identityState{}
	}
	rep, err := positioning.Check(root, cfg)
	if err != nil {
		return identityState{Unreadable: true}
	}
	st := identityState{Recorded: true}
	for _, s := range rep.Surfaces {
		switch s.Status {
		case positioning.StatusOK:
			st.InStep++
		case positioning.StatusDrifted, positioning.StatusUnlocatable:
			st.Adrift++
		default:
			st.Absent++
		}
	}
	return st
}

var identityVerbs = []summary.Verb{
	{Label: "Record the identity block", Command: "abcd identity init"},
	{Label: "Show each drifted surface's fix", Command: "abcd identity render"},
}

// identityModel draws the surfaces in step with the block and those adrift.
func identityModel(st identityState) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd identity"}}
	switch {
	case st.OutsideRepo:
		m.Verbs = identityVerbs
		return unreadable(m, "Not in a checkout")
	case st.Unreadable:
		m.Verbs = identityVerbs
		return unreadable(m, "Identity block unreadable")
	case !st.Recorded:
		m.Warnings = []summary.Warning{{Text: "No identity block recorded"}}
		m.Verbs = identityVerbs
		m.Run.Command = "abcd identity init"
		return m
	}
	m.Headlines = []summary.Headline{{Mark: summary.MarkPositive, Label: "In step with the block", Count: st.InStep}}
	if st.Adrift > 0 {
		m.Headlines = append(m.Headlines, summary.Headline{Mark: summary.MarkNegative, Label: "Adrift from the block", Count: st.Adrift,
			Sub: "abcd identity render"})
		m.Run.Command = "abcd identity render"
	}
	if st.Absent > 0 {
		m.Headlines = append(m.Headlines, summary.Headline{Label: "Absent from the repo", Count: st.Absent})
	}
	return m
}

// ---- abcd embark, abcd disembark -------------------------------------------

// A lifeboat is a directory anywhere the person packed it, and nothing records
// where, so neither verb has a state it can read: each shows its sub-verbs.

var embarkVerbs = []summary.Verb{
	{Label: "See what a lifeboat would write", Command: "abcd embark probe <lifeboat>"},
	{Label: "Unpack its record families", Command: "abcd embark from <lifeboat>"},
	{Label: "Rank its lessons for this brief", Command: "abcd embark lessons <lifeboat>"},
}

func embarkModel() summary.Model {
	return summary.Model{Title: summary.Title{Name: "abcd embark"}, Verbs: embarkVerbs,
		Run: summary.Run{Command: "abcd embark probe <lifeboat>"}}
}

var disembarkVerbs = []summary.Verb{
	{Label: "See what a lifeboat could ground", Command: "abcd disembark probe ."},
	{Label: "See the files a pack writes", Command: "abcd disembark plan ."},
	{Label: "Pack a lifeboat", Command: "abcd disembark pack . <dest>"},
	{Label: "Review it against the repository", Command: "abcd disembark review <lifeboat> ."},
	{Label: "Distil its principles", Command: "abcd disembark principles <lifeboat>"},
	{Label: "Compose its press release", Command: "abcd disembark press-release <lb>"},
	{Label: "Check its graveyard lessons", Command: "abcd disembark graveyard <lifeboat>"},
	{Label: "Tabulate saved probe reports", Command: "abcd disembark coverage <report>"},
}

func disembarkModel() summary.Model {
	return summary.Model{Title: summary.Title{Name: "abcd disembark"}, Verbs: disembarkVerbs,
		Run: summary.Run{Command: "abcd disembark probe ."}}
}

// The nine bare group verbs' states, each read and drawn.
func bareDocs() summary.Model     { return docsModel(readDocsState()) }
func bareHistory() summary.Model  { return historyModel(readHistoryState()) }
func bareSession() summary.Model  { return sessionModel(readSessionState()) }
func bareScribe() summary.Model   { return scribeModel(readScribeState()) }
func bareGuard() summary.Model    { return guardModel(readGuardState()) }
func bareIdeate() summary.Model   { return ideateModel(readIdeateState()) }
func bareIdentity() summary.Model { return identityModel(readIdentityState()) }
