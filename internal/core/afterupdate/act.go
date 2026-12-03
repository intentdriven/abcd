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
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/releasedigest"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The states an act item takes: the check found something to do here, found
// nothing to do here, or could not be run.
const (
	ActNeedsYou  = "needs-you"
	ActFineHere  = "fine-here"
	ActUnchecked = "unchecked"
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

// env is what a check runs against: the person's home directory and the
// repository at cwd, which ahoy reads its configuration from as well.
type env struct{ home, repo string }

// act is one breaking change's action and check. what names the change; do is
// the action, with %s for the places the check found; clean says what the
// check found when there is nothing to do; reads names what the check reads,
// for the line saying it could not; at, where set, is what the action names
// when the check found nothing (a command), else reads. A nil probe is a
// change that asks nothing of any file on a machine or in a repository: clean
// says why.
type act struct {
	what, do, clean string
	reads, at       []string
	probe           func(env) ([]string, error)
}

// The seams the tests stand in for: the abcd on PATH, whether abcd installed
// it, and the notes the rules root resolution gives for a checkout.
var (
	lookPath      = exec.LookPath
	ownedPathCopy = ahoy.IsOwnedPathCopy
	rootNotes     = func(cwd string) []string { return rules.Resolve(cwd).Notes }
)

// Caps on what a check reads: one file, the files under one place, and the
// depth below it.
const (
	maxCheckFileBytes = 1 << 20
	maxCheckFiles     = 20000
	maxCheckDepth     = 6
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
	recordPlaces    = []string{".abcd/work/issues", ".abcd/development/intents"}
)

// abcdCall is the start of a command line that runs abcd: the binary under
// any name that begins with abcd (abcd, abcd.sh, a quoted plugin-root path).
const abcdCall = `(?:^|[\s/"'(])abcd\S*\s+`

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
)

// acts is every breaking entry's action, keyed by the sorted record ids the
// entry cites as breaking (entryKey). TestEveryBreakingChangeInTheDigestHasAnAction
// holds the digest to it: a release cut that adds a breaking entry adds its
// action here in the same change.
var acts = map[string]act{
	// v0.18.0
	"iss-2611291649315321": {
		what:  "dry runs first for the verbs that move, rewrite or delete",
		do:    "make each script in %s that runs capture resolve, capture wontfix, spec close, history discard, embargo triage or ahoy worktree prune run the same command with --dry-run first, and capture migrate, sweep or reserve --sweep without --apply first",
		clean: "no " + automationNames + " file here runs one of them",
		reads: automationReads,
		probe: scripts(func(l string) bool {
			return (reMovingVerb.MatchString(l) && !strings.Contains(l, "--dry-run")) || reApplyVerb.MatchString(l)
		}),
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
		probe: scripts(reRecordReview.MatchString),
	},
	// v0.16.0
	"iss-2610141647304982,iss-2610141647307807,iss-2610141647313018,itd-2610141646454347": {
		what:  "version-2 ideate verdicts",
		do:    "move %s to the version-2 verdict shape the ideate command page shows",
		clean: "no " + automationNames + " file here runs abcd ideate record",
		reads: automationReads,
		probe: scripts(reIdeateRecord.MatchString),
	},
	"iss-2610141647308358,iss-2610141647315880,iss-2610262154123870": {
		what:  "reframed and split ideate verdicts",
		do:    "have %s say so in a reframed or split ideate verdict, as the ideate command page shows",
		clean: "no " + automationNames + " file here runs abcd ideate record",
		reads: automationReads,
		probe: scripts(reIdeateRecord.MatchString),
	},
	"iss-2610291028185585": {
		what:  "no person's name on the sites abcd builds",
		do:    "stop reading author names or profile links from record.json in %s",
		clean: "no " + automationNames + " file here reads record.json",
		reads: automationReads,
		probe: scripts(reRecordJSON.MatchString),
	},
	// v0.15.0
	"iss-2609100507439414,itd-2609151138388536": {
		what:  "one file per decision",
		do:    "point %s at each decision's own file under .abcd/work/decisions/ instead of DECISIONS.md",
		clean: "no " + automationNames + " file here reads DECISIONS.md",
		reads: automationReads,
		probe: scripts(reDecisionsMD.MatchString),
	},
	"itd-2609151138388536": {
		what:  "decide --adr for an ADR",
		do:    "add --adr where %s runs abcd decide to mint an ADR",
		clean: "no " + automationNames + " file here runs abcd decide",
		reads: automationReads,
		probe: scripts(func(l string) bool { return reDecideBare.MatchString(l) && !strings.Contains(l, "--adr") }),
	},
	"iss-2610152024327989": {
		what:  "the one --outbound flag",
		do:    "pass --outbound in place of --outbound-hook and --outbound-forge in %s",
		clean: "no " + automationNames + " file here passes --outbound-hook or --outbound-forge",
		reads: automationReads,
		probe: scripts(reOutboundOld.MatchString),
	},
	// v0.14.0
	"itd-2610090831227812": {
		what:  "the shorter /abcd: menu",
		do:    "ask the agent for a command the menu no longer lists",
		clean: "nothing on a machine or in a repository changes, since the commands only agents run left the menu and the agent still runs them",
	},
	"iss-2610090831317531": {
		what:  "the merged and retired commands",
		do:    "call the new names in %s: abcd library for source and memory, abcd launch --dry-run for changelog, /abcd:ahoy install for /abcd:prepare-this-repo and abcd --version for /abcd:version",
		clean: "no " + automationNames + " file here calls a merged or retired command",
		reads: automationReads,
		probe: scripts(reMergedVerbs.MatchString),
	},
	// v0.13.0
	"itd-2610030720038073": {
		what:  "abcd's home folder, now " + abcdhome.Display(),
		do:    "change the old home folder's path to " + abcdhome.Display() + "/ in %s",
		clean: "this computer's abcd home is already " + abcdhome.Display() + " and no " + automationNames + " file here names the old one",
		reads: automationReads,
		probe: scripts(reOldHome.MatchString),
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
		do:    "move each roles.<role>.runner from %s into your machine's " + machineConfig + " to keep that route",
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
		probe: scripts(reStageJSON.MatchString),
	},
	"iss-2609251324599468": {
		what:  "the retired command spellings",
		do:    "use the new spellings in %s: abcd ahoy --dry-run, abcd ahoy --identity, abcd --version, abcd update --check, abcd lint docs and abcd lint site",
		clean: "no " + automationNames + " file here calls an old spelling",
		reads: automationReads,
		probe: scripts(reOldSpellings.MatchString),
	},
	// v0.11.0
	"itd-2609212130136102": {
		what:  "one check, and modes as flags",
		do:    "use the new spellings in %s: abcd lint docs, abcd lint site, abcd ahoy --dry-run, abcd ahoy --identity, abcd --version, abcd update --check and abcd intent \"<text>\"",
		clean: "no " + automationNames + " file here calls an old spelling",
		reads: automationReads,
		probe: scripts(func(l string) bool { return reOldSpellings.MatchString(l) || reOldIntentNew.MatchString(l) }),
	},
	// v0.10.0
	"iss-2609091642508005,itd-2609111003026787": {
		what:  "a Delivers: trailer ships its intent",
		do:    "close the intent's spec in the change that carries its Delivers: trailer",
		clean: "nothing on a machine or in a repository changes, since the rule judges the next change that carries the trailer",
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
		clean: "nothing on a machine or in a repository changes, since the rule judges the next spec close",
	},
	"iss-2609100519128005": {
		what:  "a refusal in --json mode on standard output",
		do:    "make %s read every JSON document abcd prints, the refusal last, rather than exactly one",
		clean: "no " + automationNames + " file here reads abcd's --json output",
		reads: automationReads,
		probe: scripts(reAbcdJSON.MatchString),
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
		clean: "nothing on a machine or in a repository changes, since the rule judges the next spec close",
	},
	// v0.7.0
	"iss-2608311725218136": {
		what:  "abcd reading ingest takes --reading-json",
		do:    "pass --reading-json with the path to one reading's output where %s runs abcd reading ingest",
		clean: "no " + automationNames + " file here runs abcd reading ingest",
		reads: automationReads,
		probe: scripts(reReadingIngest.MatchString),
	},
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
// release in the summary's order, once per entry key within a release.
func actItems(cwd string, sum releasedigest.Summary) []ActItem {
	e := env{repo: cwd}
	e.home, _ = homeDir()
	out := []ActItem{}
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
			ids := strings.Split(key, ",")
			a, ok := acts[key]
			if !ok {
				out = append(out, ActItem{Release: r.Tag, Records: ids, State: ActUnchecked,
					Line: "  - abcd has no check for this change, so read it with " + FullCommand + " (" + strings.Join(ids, ", ") + ")"})
				continue
			}
			out = append(out, a.item(r.Tag, ids, e))
		}
	}
	return out
}

// item runs the act's check here and words what it found.
func (a act) item(tag string, ids []string, e env) ActItem {
	it := ActItem{Release: tag, Records: ids}
	cite := " (" + strings.Join(ids, ", ") + ")"
	var where []string
	var err error
	if a.probe != nil {
		if e.home == "" || e.repo == "" {
			err = errors.New("no home or repository to check")
		} else {
			where, err = a.probe(e)
		}
	}
	at := a.at
	if at == nil {
		at = a.reads
	}
	switch {
	case err != nil:
		it.State = ActUnchecked
		it.Action = action(a.do, at)
		it.Line = "  - abcd could not read " + joinAnd(a.reads) + " to check " + a.what + ", so read it with " + FullCommand + cite
	case len(where) > 0:
		it.State, it.Where = ActNeedsYou, where
		it.Action = action(a.do, where)
		it.Line = "  - needs you: " + it.Action + cite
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

// scripts is a check of the repository's automation: the label of each place
// holding a file with a line match accepts.
func scripts(match func(string) bool) func(env) ([]string, error) {
	return func(e env) ([]string, error) {
		root, err := os.OpenRoot(e.repo)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		var found []string
		for _, p := range automation {
			hit, err := placeHolds(root, p.path, func(data []byte) bool {
				for _, l := range strings.Split(string(data), "\n") {
					if match(l) {
						return true
					}
				}
				return false
			})
			if err != nil {
				return nil, err
			}
			if hit {
				found = append(found, p.label)
			}
		}
		return found, nil
	}
}

// placeHolds reports whether the file at rel, or any regular file below the
// folder at rel, holds what match accepts. Links are never followed, a file
// over the cap is passed over, and an absent place holds nothing.
func placeHolds(root *os.Root, rel string, match func([]byte) bool) (bool, error) {
	fi, err := root.Lstat(rel)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	read := func(p string) (bool, error) {
		data, err := fsutil.ReadGuardedInRoot(root, p, maxCheckFileBytes)
		if errors.Is(err, fsutil.ErrTooBig) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		return match(data), nil
	}
	switch {
	case fi.Mode().IsRegular():
		return read(rel)
	case !fi.IsDir():
		return false, nil
	}
	hit, files := false, 0
	err = fs.WalkDir(root.FS(), rel, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if strings.Count(p, "/")-strings.Count(rel, "/") >= maxCheckDepth {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if files++; files > maxCheckFiles {
			return fs.SkipAll
		}
		ok, err := read(p)
		if err != nil {
			return err
		}
		if ok {
			hit = true
			return fs.SkipAll
		}
		return nil
	})
	return hit, err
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
		hit, err := placeHolds(root, p, rePromoted.Match)
		if err != nil {
			return nil, err
		}
		if hit {
			return []string{migrateCommand}, nil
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

// refusedRoot finds a checkout whose root the rules resolution refused.
func refusedRoot(e env) ([]string, error) {
	if len(rootNotes(e.repo)) > 0 {
		return []string{abcdhome.Display("trusted-roots")}, nil
	}
	return nil, nil
}
