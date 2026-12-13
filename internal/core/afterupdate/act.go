package afterupdate

// act.go is what the news says about each change that can need the person
// (iss-2612021704499060): for every breaking entry of the digest, one line
// written for the person and a check abcd runs against this machine and the
// repository at cwd. The line says needs you only where the check finds
// something to do, and names the file or command; otherwise it says the
// change is already fine here, and what the check found clean.
//
// The checks read only places abcd itself defines (abcd's home configuration,
// a repository's .abcd/config.json and record folders, and the files a
// repository runs as automation: Makefile, scripts/, .github/workflows/ and
// .githooks/), and a line names a place by abcd's own label for it, never by
// a file name or a line the repository holds, so the package's rule that no
// word of the repository's tracked files reaches a line still holds. Every
// check works for any repository abcd manages: none names abcd's own files.

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/releasedigest"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The states an act item takes: the check found something to do here, found
// nothing to do here, had nothing it could check here (a change that asks
// nothing of any file, or a place abcd passes over unread), or could not be
// run (an unreadable file, or the checks' budget spent).
const (
	ActNeedsYou       = "needs-you"
	ActFineHere       = "fine-here"
	ActNothingToCheck = "nothing-to-check"
	ActUnchecked      = "unchecked"
)

// ActItem is one change that can need the person, as checked here: the
// release and records it comes from, what the check found, the one thing the
// person does (Action, naming the file or command where the check found
// something), the places it found, and the line the news shows.
type ActItem struct {
	Release string   `json:"release"`
	Records []string `json:"records"`
	State   string   `json:"state"`
	Action  string   `json:"action"`
	Where   []string `json:"where,omitempty"`
	Line    string   `json:"line"`
}

// env is what a check runs against: the person's home directory, the
// repository at cwd, which ahoy reads its configuration from as well, and the
// budget every walk of the run shares.
type env struct {
	home, repo string
	budget     *budget
}

// act is one breaking change's action and check. what names the change; do is
// the action, with %s for the places the check found; clean says what the
// check found when there is nothing to do; reads names what the check reads,
// for the line saying it could not; at, where set, is what the action names
// when the check found nothing (a command), else reads. match is a check of
// the repository's automation, a line it accepts; probe any other check. An
// act with neither asks nothing of any file on a machine or in a repository,
// and clean says why.
type act struct {
	what, do, clean string
	reads, at       []string
	match           func(string) bool
	probe           func(env) ([]string, error)
}

// The seams the tests stand in for: the abcd on PATH, whether abcd installed
// it, and the notes the rules root resolution gives for a checkout.
var (
	lookPath      = exec.LookPath
	ownedPathCopy = ahoy.IsOwnedPathCopy
	rootNotes     = func(ctx context.Context, cwd string) ([]string, error) {
		r, err := rules.ResolveContext(ctx, cwd)
		return r.Notes, err
	}
)

// The caps on what a check reads. One file over maxCheckFileBytes, and a folder
// deeper than maxCheckDepth below its place, is passed over unread. Every walk
// of one run shares the rest: checkBudgetBytes read in all, checkMaxEntries
// entries (folders, files and links alike) and checkDeadline from the first
// read; once one is spent, what is not yet found is unchecked, never fine.
// The tests lower the shared ones.
const (
	maxCheckFileBytes = 1 << 20
	maxCheckDepth     = 6
)

var (
	checkBudgetBytes int64 = 32 << 20
	checkMaxEntries        = 20000
	checkDeadline          = 3 * time.Second
)

// The places a check reads, by abcd's own label for each.
var (
	machineConfig = abcdhome.Display("config.json")
	repoConfig    = ".abcd/config.json"
	// automation is each place a repository runs abcd from, its path and the
	// label a line names it by.
	automation = []struct{ path, label string }{
		{"Makefile", "Makefile"},
		{"scripts", "scripts/"},
		{".github/workflows", ".github/workflows/"},
		{".githooks", ".githooks/"},
	}
	automationNames = "Makefile, scripts/, .github/workflows/ or .githooks/"
	automationReads = []string{"Makefile", "scripts/", ".github/workflows/", ".githooks/"}
	recordPlaces    = []string{recordid.IssuesRelDir, ".abcd/development/intents"}
)

// abcdCall is the start of a command line that runs abcd: the binary under
// any name that begins with abcd (abcd, abcd.sh, a quoted plugin-root path),
// or a variable whose name holds abcd in any case ($ABCD, ${ABCD_BIN},
// $(ABCD) in a Makefile), quoted or not ("$ABCD"). A variable of any other name is not read as abcd,
// so a $(GO) version is never taken for abcd's retired spelling.
const abcdCall = `(?:^|[\s/"'(;|&\x60])(?:abcd\S*|\$(?:` + abcdVar + `|\{` + abcdVar + `\}|\(` + abcdVar + `\)))["']?\s+`

// abcdVar is a variable name holding abcd in any case.
const abcdVar = `\w*(?i:abcd)\w*`

var (
	reMovingVerb    = regexp.MustCompile(abcdCall + `(?:capture\s+(?:resolve|wontfix)|spec\s+close|history\s+discard|embargo\s+triage|ahoy\s+worktree\s+prune)\b`)
	reApplyVerb     = regexp.MustCompile(abcdCall + `(?:capture\s+migrate|sweep|reserve\b.*--sweep)\b.*--apply\b`)
	reRecordReview  = regexp.MustCompile(`--record-review\b`)
	reIdeateRecord  = regexp.MustCompile(abcdCall + `ideate\s+record\b`)
	reRecordJSON    = regexp.MustCompile(`\brecord\.json\b`)
	reDecisionsMD   = regexp.MustCompile(`\bDECISIONS\.md\b`)
	reDecideBare    = regexp.MustCompile(abcdCall + `decide\s+["'$]`)
	reOutboundOld   = regexp.MustCompile(`--outbound-(?:hook|forge)\b`)
	reMergedVerbs   = regexp.MustCompile(abcdCall + `(?:source|memory|changelog)\b|/abcd:(?:source|memory|consult|ingest|prepare-this-repo|version)\b`)
	reOldHome       = regexp.MustCompile(`(?:~|\$HOME|\$\{HOME\})/\.abcd/`)
	reStageJSON     = regexp.MustCompile(`\.performed\b|\brefusal\.step\b|\blane\.step\b|` + abcdCall + `implement\s+(?:step|receipt|check)\b.*--json`)
	reOldSpellings  = regexp.MustCompile(abcdCall + `(?:ahoy\s+(?:dry-run|identity-check)|version\b|docs\s+lint|site\s+check)`)
	reOldIntentNew  = regexp.MustCompile(abcdCall + `intent\s+new\b`)
	reAbcdJSON      = regexp.MustCompile(abcdCall + `.*--json\b`)
	reReadingIngest = regexp.MustCompile(abcdCall + `reading\s+ingest\b`)
	rePromoted      = regexp.MustCompile(`(?m)^promoted_(?:to|from):`)
	reApproveID     = regexp.MustCompile(`\bapprove\.([a-z][a-z0-9-]*)`)
)

// acts is every breaking entry's action, keyed by the sorted record ids the
// entry cites as breaking (entryKey). TestEveryBreakingChangeInTheDigestHasAnAction
// holds the digest to it, and the cut's practice run and ingest hold the
// release they append (ActionGaps): a release cut that adds a breaking entry
// adds its action here in the same change.
var acts = map[string]act{
	// v0.19.0
	"itd-2610240823055889": {
		what:  "the plan screen's one approval in setup answers",
		do:    "answer approve.plan with proceed, customise or cancel in place of each approve.<category> id in %s",
		clean: "no " + automationNames + " file here answers an approve.<category> setup question",
		reads: automationReads,
		match: oldApproveID,
	},
	// v0.18.0
	"iss-2611291649315321": {
		what:  "dry runs first for the verbs that move, rewrite or delete",
		do:    "make each script in %s that runs capture resolve, capture wontfix, spec close, history discard, embargo triage or ahoy worktree prune run the same command with --dry-run first, and capture migrate, sweep or reserve --sweep without --apply first",
		clean: "no " + automationNames + " file here runs one of them",
		reads: automationReads,
		match: func(l string) bool {
			return (reMovingVerb.MatchString(l) && !strings.Contains(l, "--dry-run")) || reApplyVerb.MatchString(l)
		},
	},
	// v0.17.0
	"itd-2611101419006280": {
		what:  "the renamed model classes",
		do:    "write the new class names in %s: middle is now top, below is default and smallest is small, and a class map that sets top sets research too",
		clean: "neither " + machineConfig + " nor " + repoConfig + " names an old class",
		reads: []string{machineConfig, repoConfig},
		probe: oldModelClasses,
	},
	"iss-2611060104145956": {
		what:  "the full head in a review's verdict",
		do:    "have %s write each review's verdict as the line under ### Verdict that opens with the verdict word and names the full head",
		clean: "agents write the review files, and no " + automationNames + " file here records one with --record-review",
		reads: automationReads,
		match: reRecordReview.MatchString,
	},
	// v0.16.0
	"iss-2610141647304982,iss-2610141647307807,iss-2610141647313018,itd-2610141646454347": {
		what:  "version-2 ideate verdicts",
		do:    "move %s to the version-2 verdict shape the ideate command page shows",
		clean: "no " + automationNames + " file here runs abcd ideate record",
		reads: automationReads,
		match: reIdeateRecord.MatchString,
	},
	"iss-2610141647308358,iss-2610141647315880,iss-2610262154123870": {
		what:  "reframed and split ideate verdicts",
		do:    "have %s say so in a reframed or split ideate verdict, as the ideate command page shows",
		clean: "no " + automationNames + " file here runs abcd ideate record",
		reads: automationReads,
		match: reIdeateRecord.MatchString,
	},
	"iss-2610291028185585": {
		what:  "no person's name on the sites abcd builds",
		do:    "stop reading author names or profile links from record.json in %s",
		clean: "no " + automationNames + " file here reads record.json",
		reads: automationReads,
		match: reRecordJSON.MatchString,
	},
	// v0.15.0
	"iss-2609100507439414,itd-2609151138388536": {
		what:  "one file per decision",
		do:    "point %s at each decision's own file under .abcd/work/decisions/ instead of DECISIONS.md",
		clean: "no " + automationNames + " file here reads DECISIONS.md",
		reads: automationReads,
		match: reDecisionsMD.MatchString,
	},
	"itd-2609151138388536": {
		what:  "decide --adr for an ADR",
		do:    "add --adr where %s runs abcd decide to mint an ADR",
		clean: "no " + automationNames + " file here runs abcd decide",
		reads: automationReads,
		match: func(l string) bool { return reDecideBare.MatchString(l) && !strings.Contains(l, "--adr") },
	},
	"iss-2610152024327989": {
		what:  "the one --outbound flag",
		do:    "pass --outbound in place of --outbound-hook and --outbound-forge in %s",
		clean: "no " + automationNames + " file here passes --outbound-hook or --outbound-forge",
		reads: automationReads,
		match: reOutboundOld.MatchString,
	},
	// v0.14.0
	"itd-2610090831227812": {
		what:  "the shorter /abcd: menu",
		do:    "ask the agent for a command the menu no longer lists",
		clean: "the commands only agents run left the menu, and the agent still runs them when asked",
	},
	"iss-2610090831317531": {
		what:  "the merged and retired commands",
		do:    "call the new names in %s: abcd library for source and memory, abcd launch --dry-run for changelog, /abcd:ahoy install for /abcd:prepare-this-repo and abcd --version for /abcd:version",
		clean: "no " + automationNames + " file here calls a merged or retired command",
		reads: automationReads,
		match: reMergedVerbs.MatchString,
	},
	// v0.13.0
	"itd-2610030720038073": {
		what:  "abcd's home folder, now " + abcdhome.Display(),
		do:    "change the old home folder's path to " + abcdhome.Display() + "/ in %s",
		clean: "this computer's abcd home is already " + abcdhome.Display() + " and no " + automationNames + " file here names the old one",
		reads: automationReads,
		match: reOldHome.MatchString,
	},
	"itd-2610030814013772": {
		what:  "AGENTS.md as the one conventions file",
		do:    "run %s, since " + repoConfig + " saves a docs target abcd no longer writes (or --docs-target skip for no block)",
		clean: repoConfig + " saves no claude_md or both docs target",
		reads: []string{repoConfig},
		at:    []string{docsTargetCommand},
		probe: oldDocsTarget,
	},
	"iss-2610020723185314": {
		what:  "runner routes only from your own configuration",
		do:    "if you set a roles.<role>.runner in %s yourself and still want that route, move it into your machine's " + machineConfig + "; a route that came with a repository you did not write stays where it is, and abcd ignores it",
		clean: repoConfig + " routes no role to a runner",
		reads: []string{repoConfig},
		probe: repoRunnerRoutes,
	},
	// v0.12.0
	"iss-2609291313276243,iss-2609292359485570": {
		what:  "stage, not step, in the build loop's JSON",
		do:    "read stage where %s reads step from the build loop's JSON, and performed_stage for performed",
		clean: "no " + automationNames + " file here reads the build loop's JSON",
		reads: automationReads,
		match: reStageJSON.MatchString,
	},
	"iss-2609251324599468": {
		what:  "the retired command spellings",
		do:    "use the new spellings in %s: abcd ahoy --dry-run, abcd ahoy --identity, abcd --version, abcd update --check, abcd lint docs and abcd lint site",
		clean: "no " + automationNames + " file here calls an old spelling",
		reads: automationReads,
		match: reOldSpellings.MatchString,
	},
	// v0.11.0
	"itd-2609212130136102": {
		what:  "one check, and modes as flags",
		do:    "use the new spellings in %s: abcd lint docs, abcd lint site, abcd ahoy --dry-run, abcd ahoy --identity, abcd --version, abcd update --check and abcd intent \"<text>\"",
		clean: "no " + automationNames + " file here calls an old spelling",
		reads: automationReads,
		match: func(l string) bool { return reOldSpellings.MatchString(l) || reOldIntentNew.MatchString(l) },
	},
	// v0.10.0
	"iss-2609091642508005,itd-2609111003026787": {
		what:  "a Delivers: trailer ships its intent",
		do:    "close the intent's spec in the change that carries its Delivers: trailer",
		clean: "the rule judges the next change that carries the trailer",
	},
	"iss-2609231553391212,itd-4": {
		what:  "the two-sided promote join",
		do:    "run %s once here, after the same command without --apply",
		clean: "no record here still carries promoted_to or promoted_from",
		reads: recordPlaces,
		at:    []string{migrateCommand},
		probe: promotedRecords,
	},
	// v0.9.0
	"iss-2609100508566552": {
		what:  "an intent ships when its last spec closes",
		do:    "close the last open spec to ship an intent",
		clean: "the rule judges the next spec close",
	},
	"iss-2609100519128005": {
		what:  "a refusal in --json mode on standard output",
		do:    "make %s read every JSON document abcd prints, the refusal last, rather than exactly one",
		clean: "no " + automationNames + " file here reads abcd's --json output",
		reads: automationReads,
		match: reAbcdJSON.MatchString,
	},
	// v0.8.0
	"iss-2609012039107700": {
		what:  "a hook runs an abcd from PATH only when you own it",
		do:    "run %s again, which records the abcd on your PATH as yours in " + abcdhome.Display("path-entry"),
		clean: "the abcd on your PATH is recorded as yours, or there is none",
		reads: []string{abcdhome.Display("path-entry")},
		at:    []string{installOneLiner},
		probe: unownedPathCopy,
	},
	"iss-2609020259564193": {
		what:  "a checkout owned by another account",
		do:    "declare this checkout in %s if you trust it, since abcd reads none of its configuration until then",
		clean: "abcd reads this checkout's configuration",
		reads: []string{abcdhome.Display("trusted-roots")},
		probe: refusedRoot,
	},
	"iss-126": {
		what:  "abcd spec close states the shipping judgement",
		do:    "pass --impact to abcd spec close where the intent declares none",
		clean: "the rule judges the next spec close",
	},
	// v0.7.0
	"iss-2608311725218136": {
		what:  "abcd reading ingest takes --reading-json",
		do:    "pass --reading-json with the path to one reading's output where %s runs abcd reading ingest",
		clean: "no " + automationNames + " file here runs abcd reading ingest",
		reads: automationReads,
		match: reReadingIngest.MatchString,
	},
}

// ActsFile is where the acts table lives, slash-separated and relative to the
// root of abcd's own repository: the file a cut names when a breaking change
// has no action in it.
const ActsFile = "internal/core/afterupdate/act.go"

// ActionGap is one breaking entry of a release the acts table cannot speak
// to: the release, the entry's key (entryKey), its line, and whether the table
// holds no action for it (Missing) or one that is incomplete.
type ActionGap struct {
	Release string
	Key     string
	Line    string
	Missing bool
}

// ActionGaps is every breaking entry of r with no complete action in the
// acts table (iss-2612130843481342). The release cut reads it over the
// release it is about to append to the digest, so a breaking change with no
// update-news action stops the cut before the roll, and
// TestEveryBreakingChangeInTheDigestHasAnAction reads it over the whole
// digest the binary embeds.
func ActionGaps(r releasedigest.Release) []ActionGap {
	var gaps []ActionGap
	for _, e := range r.Entries {
		if !e.NeedsAction() {
			continue
		}
		key := entryKey(e)
		a, ok := acts[key]
		if !ok || !a.complete() {
			gaps = append(gaps, ActionGap{Release: r.Tag, Key: key, Line: e.Line, Missing: !ok})
		}
	}
	return gaps
}

// complete reports whether the act can be told: it names the change, the
// action and what a clean check found; its action takes at most one place,
// exactly one where a check finds places; and it has at most one check.
func (a act) complete() bool {
	places := strings.Count(a.do, "%s")
	checks := a.probe != nil || a.match != nil
	return a.what != "" && a.do != "" && a.clean != "" && places <= 1 &&
		(!checks || places == 1) && (a.probe == nil || a.match == nil)
}

// entryKey is the key acts holds an entry's action under: the record ids it
// cites as breaking, sorted and joined with commas.
func entryKey(e releasedigest.Entry) string {
	var ids []string
	for _, r := range e.Records {
		if r.Impact == releasedigest.ImpactBreaking {
			ids = append(ids, r.ID)
		}
	}
	slices.Sort(ids)
	return strings.Join(ids, ",")
}

// actItems checks each change in sum that can need the person, release by
// release in the summary's order, once per entry key within a release. The
// repository's automation is walked once for every act that reads it, each
// file read once with every matcher applied, under one budget.
func actItems(cwd string, sum releasedigest.Summary) []ActItem {
	e := env{repo: cwd, budget: newBudget()}
	e.home, _ = homeDir()
	type due struct {
		tag string
		ids []string
		key string
	}
	var dues []due
	matchers := map[string]func(string) bool{}
	for _, r := range sum.Releases {
		seen := map[string]bool{}
		for _, en := range r.Entries {
			if !en.NeedsAction() {
				continue
			}
			key := entryKey(en)
			if seen[key] {
				continue
			}
			seen[key] = true
			dues = append(dues, due{r.Tag, strings.Split(key, ","), key})
			if a, ok := acts[key]; ok && a.match != nil {
				matchers[key] = a.match
			}
		}
	}
	var auto automationResult
	if len(matchers) > 0 {
		auto = scanAutomation(e, matchers)
	}
	out := []ActItem{}
	for _, d := range dues {
		a, ok := acts[d.key]
		if !ok {
			out = append(out, ActItem{Release: d.tag, Records: d.ids, State: ActUnchecked,
				Line: "  - abcd has no check for this change, so read it with " + FullCommand + " (" + strings.Join(d.ids, ", ") + ")"})
			continue
		}
		var f found
		switch {
		case a.match != nil:
			f = found{where: auto.hits[d.key], passed: auto.passed, err: auto.err}
		case a.probe != nil:
			if e.home == "" || e.repo == "" {
				f.err = errors.New("no home or repository to check")
			} else {
				f.where, f.err = a.probe(e)
			}
		default:
			f.nothing = true
		}
		out = append(out, a.item(d.tag, d.ids, f))
	}
	return out
}

// found is what one act's check found: the places with something to do, the
// places it passed over unread, an error that stopped it, or that the act
// has nothing to check.
type found struct {
	where, passed []string
	err           error
	nothing       bool
}

// item words what the act's check found. A place found stands even when the
// check was cut short; otherwise an error makes the item unchecked, a place
// passed over makes it nothing to check here, and only a whole clean read is
// fine here.
func (a act) item(tag string, ids []string, f found) ActItem {
	it := ActItem{Release: tag, Records: ids}
	cite := " (" + strings.Join(ids, ", ") + ")"
	at := a.at
	if at == nil {
		at = a.reads
	}
	switch {
	case len(f.where) > 0:
		it.State, it.Where = ActNeedsYou, f.where
		it.Action = action(a.do, f.where)
		it.Line = "  - needs you: " + it.Action + cite
	case f.err != nil:
		it.State = ActUnchecked
		it.Action = action(a.do, at)
		it.Line = "  - abcd could not read " + joinAnd(a.reads) + " to check " + a.what + ", so read it with " + FullCommand + cite
	case f.nothing:
		it.State = ActNothingToCheck
		it.Action = action(a.do, at)
		it.Line = "  - nothing to check here: " + a.what + ": " + a.clean + cite
	case len(f.passed) > 0:
		it.State = ActNothingToCheck
		it.Action = action(a.do, at)
		it.Line = "  - nothing to check here: " + a.what + ": abcd does not read " + joinAnd(f.passed) +
			" (a link, a file over 1 MiB or a folder more than six levels down), so read it with " + FullCommand + cite
	default:
		it.State = ActFineHere
		it.Action = action(a.do, at)
		it.Line = "  - already fine here: " + a.what + ": " + a.clean + cite
	}
	return it
}

// action is do with the places put in.
func action(do string, places []string) string {
	if !strings.Contains(do, "%s") {
		return do
	}
	return strings.Replace(do, "%s", joinAnd(places), 1)
}

// joinAnd joins places as a list read aloud: a, b and c.
func joinAnd(places []string) string {
	switch len(places) {
	case 0:
		return ""
	case 1:
		return places[0]
	}
	return strings.Join(places[:len(places)-1], ", ") + " and " + places[len(places)-1]
}

// errBudgetSpent is a walk's stop once the run's shared budget is spent.
var errBudgetSpent = errors.New("the checks' budget of bytes, entries or time is spent")

// budget is what every walk of one run shares: the bytes still to read, the
// entries still to visit, and the moment the checks stop.
type budget struct {
	bytes    int64
	entries  int
	deadline time.Time
}

func newBudget() *budget {
	return &budget{bytes: checkBudgetBytes, entries: checkMaxEntries, deadline: time.Now().Add(checkDeadline)}
}

// visit takes one entry from the budget, or reports it spent.
func (b *budget) visit() error {
	if b.entries <= 0 || !time.Now().Before(b.deadline) {
		return errBudgetSpent
	}
	b.entries--
	return nil
}

// automationResult is the one walk of the automation: for each act key the
// labels of the places holding a line its matcher accepts, the places passed
// over unread, and the error that cut the walk short, if any.
type automationResult struct {
	hits   map[string][]string
	passed []string
	err    error
}

// scanAutomation walks each automation place once, applying every matcher
// to each line of each file it reads.
func scanAutomation(e env, matchers map[string]func(string) bool) automationResult {
	res := automationResult{hits: map[string][]string{}}
	root, err := os.OpenRoot(e.repo)
	if err != nil {
		res.err = err
		return res
	}
	defer root.Close()
	for _, p := range automation {
		hit := map[string]bool{}
		passed, err := walkPlace(root, e.budget, p.path, func(data []byte) bool {
			for _, l := range strings.Split(string(data), "\n") {
				for key, m := range matchers {
					if !hit[key] && m(l) {
						hit[key] = true
					}
				}
				if len(hit) == len(matchers) {
					return true
				}
			}
			return false
		})
		for key := range matchers {
			if hit[key] {
				res.hits[key] = append(res.hits[key], p.label)
			}
		}
		if passed {
			res.passed = append(res.passed, p.label)
		}
		if err != nil {
			res.err = err
			return res
		}
	}
	return res
}

// walkPlace hands each regular file at rel, or below the folder at rel, to
// read until read reports it has all it needs. It reports passed where it
// left something unread: rel itself a link, a file over maxCheckFileBytes, a
// folder deeper than maxCheckDepth. Links and other entries inside a folder
// are never followed, though each counts against the budget; an absent place
// holds nothing; a spent budget is errBudgetSpent.
func walkPlace(root *os.Root, b *budget, rel string, read func([]byte) bool) (passed bool, err error) {
	fi, err := root.Lstat(rel)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	readFile := func(p string) (bool, error) {
		if b.bytes <= 0 {
			return false, errBudgetSpent
		}
		data, err := fsutil.ReadGuardedInRoot(root, p, min(maxCheckFileBytes, b.bytes))
		if errors.Is(err, fsutil.ErrTooBig) {
			if b.bytes < maxCheckFileBytes {
				return false, errBudgetSpent
			}
			passed = true
			return false, nil
		}
		if err != nil {
			return false, err
		}
		b.bytes -= int64(len(data))
		return read(data), nil
	}
	if err := b.visit(); err != nil {
		return false, err
	}
	switch {
	case fi.Mode().IsRegular():
		_, err := readFile(rel)
		return passed, err
	case !fi.IsDir():
		return true, nil
	}
	err = fs.WalkDir(root.FS(), rel, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == rel {
			return nil
		}
		if err := b.visit(); err != nil {
			return err
		}
		if d.IsDir() {
			if strings.Count(p, "/")-strings.Count(rel, "/") >= maxCheckDepth {
				passed = true
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		done, err := readFile(p)
		if err != nil {
			return err
		}
		if done {
			return fs.SkipAll
		}
		return nil
	})
	return passed, err
}

// readConfigs reads abcd's machine configuration and the repository's, each
// decoded, or nil where the file is absent. A file that cannot be read or is
// not JSON is an error: the check cannot say it is clean.
func readConfigs(e env) (machine, repo map[string]any, err error) {
	if home, herr := fsutil.OpenHomeScope(e.home, abcdhome.Rel()); herr == nil {
		data, rerr := fsutil.ReadGuardedInRoot(home, "config.json", maxCheckFileBytes)
		home.Close()
		if machine, err = decodeConfig(data, rerr); err != nil {
			return nil, nil, err
		}
	} else if !errors.Is(herr, fs.ErrNotExist) {
		return nil, nil, herr
	}
	root, err := os.OpenRoot(e.repo)
	if err != nil {
		return nil, nil, err
	}
	defer root.Close()
	data, rerr := fsutil.ReadGuardedInRoot(root, path.Join(".abcd", "config.json"), maxCheckFileBytes)
	if repo, err = decodeConfig(data, rerr); err != nil {
		return nil, nil, err
	}
	return machine, repo, nil
}

func decodeConfig(data []byte, err error) (map[string]any, error) {
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// retiredClasses are the model class names no class takes since v0.17.0.
var retiredClasses = []string{"middle", "below", "smallest"}

// oldModelClasses finds a retired class name, as a key or a value, under a
// configuration's models or review settings, and a machine class map that
// sets top without research.
func oldModelClasses(e env) ([]string, error) {
	machine, repo, err := readConfigs(e)
	if err != nil {
		return nil, err
	}
	var found []string
	if namesRetired(machine["models"]) || namesRetired(machine["review"]) || topWithoutResearch(machine) {
		found = append(found, machineConfig)
	}
	if namesRetired(repo["models"]) || namesRetired(repo["review"]) {
		found = append(found, repoConfig)
	}
	return found, nil
}

func namesRetired(v any) bool {
	switch x := v.(type) {
	case string:
		return slices.Contains(retiredClasses, x)
	case []any:
		return slices.ContainsFunc(x, namesRetired)
	case map[string]any:
		for k, val := range x {
			if slices.Contains(retiredClasses, k) || namesRetired(val) {
				return true
			}
		}
	}
	return false
}

func topWithoutResearch(cfg map[string]any) bool {
	models, _ := cfg["models"].(map[string]any)
	classes, _ := models["classes"].(map[string]any)
	_, top := classes["top"]
	_, research := classes["research"]
	return top && !research
}

// docsTargetCommand is the command that sets the docs target abcd writes.
const docsTargetCommand = "abcd ahoy install --docs-target agents_md"

// oldDocsTarget finds a saved docs target of claude_md or both.
func oldDocsTarget(e env) ([]string, error) {
	_, repo, err := readConfigs(e)
	if err != nil {
		return nil, err
	}
	docs, _ := repo["docs"].(map[string]any)
	if t, _ := docs["target"].(string); t == "claude_md" || t == "both" {
		return []string{docsTargetCommand}, nil
	}
	return nil, nil
}

// repoRunnerRoutes finds a role the repository's configuration routes to a
// runner.
func repoRunnerRoutes(e env) ([]string, error) {
	_, repo, err := readConfigs(e)
	if err != nil {
		return nil, err
	}
	roles, _ := repo["roles"].(map[string]any)
	for _, r := range roles {
		if role, _ := r.(map[string]any); role != nil {
			if runner, _ := role["runner"].(string); runner != "" {
				return []string{repoConfig}, nil
			}
		}
	}
	return nil, nil
}

// migrateCommand is the command that rewrites the retired promote links.
const migrateCommand = "abcd capture migrate --apply"

// promotedRecords finds a record still carrying promoted_to or
// promoted_from.
func promotedRecords(e env) ([]string, error) {
	root, err := os.OpenRoot(e.repo)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	for _, p := range recordPlaces {
		hit := false
		passed, err := walkPlace(root, e.budget, p, func(data []byte) bool {
			hit = rePromoted.Match(data)
			return hit
		})
		if hit {
			return []string{migrateCommand}, nil
		}
		if err != nil {
			return nil, err
		}
		if passed {
			return nil, errors.New("a record was passed over unread")
		}
	}
	return nil, nil
}

// installOneLiner names the install command a person re-runs; it is in abcd's
// README, under Install.
const installOneLiner = "abcd's install one-liner (README.md, Install)"

// unownedPathCopy finds an abcd on PATH that abcd did not record as installed.
func unownedPathCopy(env) ([]string, error) {
	p, err := lookPath("abcd")
	if err != nil {
		return nil, nil
	}
	if ownedPathCopy(p) {
		return nil, nil
	}
	return []string{installOneLiner}, nil
}

// refusedRoot finds a checkout whose root the rules resolution refused. The
// resolution runs git, bound to the checks' deadline, so a git that never
// answers leaves the item unchecked rather than holding the news.
func refusedRoot(e env) ([]string, error) {
	ctx, cancel := context.WithDeadline(context.Background(), e.budget.deadline)
	defer cancel()
	notes, err := rootNotes(ctx, e.repo)
	if err != nil {
		return nil, err
	}
	if len(notes) > 0 {
		return []string{abcdhome.Display("trusted-roots")}, nil
	}
	return nil, nil
}

// oldApproveID reports a line that names a setup approval id other than
// approve.plan, the one approval the plan screen takes since v0.19.0; an
// answers file that still names a per-category id is refused with exit 2.
func oldApproveID(l string) bool {
	for _, m := range reApproveID.FindAllStringSubmatch(l, -1) {
		if m[1] != "plan" {
			return true
		}
	}
	return false
}
