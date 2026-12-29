package cli

// record_folders.go keeps a record from being written where git would drop it
// (iss-2612232149566399). Setup with visibility public ignores /.abcd/, while
// agents file from linked worktrees, so a record would be reported filed though
// no commit could pick it up and it went when the worktree did. The table
// recordFolders lists the files of each record verb. In a linked worktree the
// verb writes nothing if git ignores them as recordRow judges it, and the
// message says what a person can do; it writes nothing either if git gives no
// answer, and the message then carries git's reason. Builds and drains are
// stopped before they start.

import (
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/ideate"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/occupancy"
	"github.com/intentdriven/abcd/internal/core/reading"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/scribe"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// recordIgnoreDeadline bounds what one refusal asks of git. The guard hook
// reaches it, so it has a deadline; the reads of a settings file and of the
// ignore files take far less, on a busy machine too.
const recordIgnoreDeadline = 10 * time.Second

// recordFile is one file a verb writes, shaped as the real one is, so that a
// pattern for the file or for a folder below the store answers for it: dir is
// the store's folder relative to the working tree, name what stands under it.
type recordFile struct{ dir, name string }

// recordRow is what a verb writes in the tree. Any ignored file of writes
// refuses: the verb creates it, or moves a record to it. Each family of edits
// lists the places where one kind of record, changed where it already is, may be
// found. The family refuses only if git ignores all of those places: while one
// is left, the record may well be tracked, so the edit goes ahead.
type recordRow struct {
	writes []recordFile
	edits  [][]recordFile
}

// The names a probe stands in for a minted id, a run, an item, a repository and
// a day with. shownPlaces puts words in their place.
const (
	probeID         = "0000000000000000"
	probeRun        = "rdg-" + probeID
	probeItem       = "rdi-" + probeID
	probeRepository = "0000000000000000000000000000000000000000"
	probeDay        = "2000-01-01"
)

var shownPlaces = strings.NewReplacer(probeRepository, "<repository>", probeRun, "<run>",
	probeItem+".md", "rdi-<n>.md", probeItem, "<item>", probeDay, "<date>", probeID+"-probe", "<id>-<slug>", probeID, "<n>")

func intentFile(bucket string) recordFile {
	return recordFile{path.Join(intent.IntentsRelDir, bucket), "itd-" + probeID + "-probe.md"}
}

func specFile(status string) recordFile {
	return recordFile{path.Join(spec.SpecsRelDir, status), "spc-" + probeID + "-probe.md"}
}

func ledgerFile(folder, name string) recordFile {
	return recordFile{path.Join(recordid.IssuesRelDir, folder), name}
}

func issueFile(state capture.State) recordFile {
	return ledgerFile(string(state), "iss-"+probeID+"-probe.md")
}

func runFile(name string) recordFile {
	return recordFile{issueschema.ReadingsRecordDir, probeRun + "/" + name}
}

func reportFile(name string) recordFile {
	return recordFile{intent.ReviewsShelfRelDir, probeDay + "-consistency/" + name}
}

var (
	openIssue     = issueFile(capture.StateOpen)
	resolvedIssue = issueFile(capture.StateResolved)
	wontfixIssue  = issueFile(capture.StateWontfix)
	statusIssues  = []recordFile{openIssue, resolvedIssue, wontfixIssue}

	draftIntent    = intentFile(intent.BucketDrafts)
	plannedIntents = intentFile(intent.BucketPlanned)
	shippedIntent  = intentFile(intent.BucketShipped)
	openSpec       = specFile(spec.StatusOpen)
	closedSpec     = specFile(spec.StatusClosed)
	everyIntent    = func() (out []recordFile) {
		for _, b := range intent.Buckets {
			out = append(out, intentFile(b))
		}
		return out
	}()
	unshippedIntents = []recordFile{draftIntent, plannedIntents}

	readingItem  = ledgerFile(issueschema.ReadingsDir, probeRun+"/"+probeItem+".md")
	disposition  = ledgerFile(issueschema.DispositionsDir, probeItem+"/"+issueschema.DispositionFamily+"-"+probeID+".md")
	admission    = ledgerFile(issueschema.AdmissionsDir, probeRun+"/"+issueschema.AdmissionFamily+"-"+probeID+".md")
	surpriseFile = ledgerFile(issueschema.SurprisesDir, issueschema.SurpriseFamily+"-"+probeID+".md")
	reframeFile  = ledgerFile(issueschema.ReframesDir, issueschema.ReframeFamily+"-"+probeID+".md")

	decisionFile = recordFile{recordid.DecisionsRelDir, "dcn-" + probeID + "-probe.md"}
	adrFile      = recordFile{recordid.ADRsRelDir, probeID + "-probe.md"}
	ideaFile     = recordFile{ideate.ResearchRelDir, probeRepository + "/" + probeDay + "-ideate-probe.md"}

	// intentRun and issueRun are what the lanes of a build of an intent and of
	// an issue, or of a drain, write. A lane at its round cap files what is
	// left as open issues, and a landing resolves the issues the lane names.
	intentRun = writes(plannedIntents, shippedIntent, openSpec, closedSpec, openIssue, resolvedIssue)
	issueRun  = writes(openIssue, resolvedIssue)
)

// all is every file the row names.
func (r recordRow) all() []recordFile {
	return slices.Concat(append(slices.Clone(r.edits), r.writes)...)
}

func writes(files ...recordFile) recordRow { return recordRow{writes: files} }

func edits(families ...[]recordFile) recordRow { return recordRow{edits: families} }

// promoteRow is `capture promote`: the source record is stamped in place, and
// the intent is drafted, or an existing one named by --intent is changed.
func promoteRow(item, linked bool) recordRow {
	row := recordRow{}
	if item {
		row.writes = []recordFile{readingItem}
	} else {
		row.edits = [][]recordFile{statusIssues}
	}
	if linked {
		row.edits = append(row.edits, everyIntent)
	} else {
		row.writes = append(row.writes, draftIntent)
	}
	return row
}

// recordFolders is, for each verb passed to the record writers' guard, what it
// writes in the tree; an empty row writes nothing there.
var recordFolders = func() map[string]recordRow {
	readingRow := writes(readingItem, runFile(reading.RunFileName), runFile(reading.ManifestFileName),
		runFile(reading.RefusalFileName))
	reportRow := writes(reportFile("00-summary.md"), reportFile("01-findings.md"), openIssue)
	autoPlanRow := writes(plannedIntents, openSpec)
	return map[string]recordRow{
		"abcd intent":              writes(draftIntent),
		"abcd intent plan":         autoPlanRow,
		"abcd intent ready":        edits([]recordFile{draftIntent, plannedIntents, intentFile(intent.BucketDisciplines)}),
		"abcd intent link":         edits([]recordFile{plannedIntents}),
		"abcd intent edge":         edits(everyIntent),
		"abcd intent hold":         edits(unshippedIntents),
		"abcd intent unhold":       edits(unshippedIntents),
		"abcd intent target":       edits([]recordFile{plannedIntents}),
		"abcd intent reclassify":   edits(unshippedIntents),
		"abcd intent condition":    edits([]recordFile{shippedIntent}),
		"abcd intent audit":        edits([]recordFile{shippedIntent}),
		"abcd intent audit --owed": edits([]recordFile{shippedIntent}),
		// An audit that leaves a check owed files an issue, and one that clears
		// it resolves that issue and declines its duplicates.
		"abcd intent audit ingest": {writes: statusIssues, edits: [][]recordFile{{shippedIntent}}},
		"abcd intent interview":    edits(unshippedIntents),

		"abcd spec close":     writes(shippedIntent, closedSpec),
		"abcd implement step": autoPlanRow,
		// The verb's own row is the auto-plan's; a build that starts lanes is
		// judged as its run (refuseIgnoredBuild).
		"abcd build": autoPlanRow,
		"abcd drain": issueRun,

		"abcd capture":                 writes(openIssue),
		"abcd capture resolve":         writes(resolvedIssue),
		"abcd capture wontfix":         writes(wontfixIssue),
		"abcd capture link":            edits(statusIssues),
		"abcd capture defer":           edits([]recordFile{openIssue}),
		"abcd capture remedy":          edits([]recordFile{openIssue}),
		"abcd capture reported":        edits([]recordFile{openIssue}),
		"abcd capture promote":         promoteRow(false, false),
		"abcd capture migrate --apply": edits(append(slices.Clone(statusIssues), readingItem), everyIntent),
		"abcd capture disposition":     writes(disposition),
		"abcd capture admit":           writes(admission, disposition),
		"abcd capture surprise":        writes(surpriseFile),
		"abcd capture reframe":         writes(reframeFile),
		"abcd inbox promote":           writes(openIssue),

		"abcd reading ingest": readingRow,
		"reading ingest":      readingRow,
		"abcd scribe ingest":  writes(disposition, admission, surpriseFile, runFile(scribe.ManifestFileName)),

		"abcd intent consistency":        reportRow,
		"abcd intent consistency ingest": reportRow,

		"abcd decide":            writes(decisionFile),
		"abcd decide --reviewed": edits([]recordFile{decisionFile}),
		"abcd decide --adr":      writes(adrFile),
		"abcd decide accept":     edits([]recordFile{adrFile}),

		"abcd ideate record":          {}, // private: under abcd's home alone
		"abcd ideate record --public": writes(decisionFile, ideaFile),
	}
}()

// rowOf is verb's row as this run of it writes: some flags and arguments send
// the record elsewhere. cmd is nil where none can.
func rowOf(cmd *cobra.Command, verb, root string) (recordRow, bool) {
	row, ok := recordFolders[verb]
	if !ok || cmd == nil {
		return row, ok
	}
	flags := cmd.Flags()
	given := func(name string) string {
		v, _ := flags.GetString(name)
		return v
	}
	switch verb {
	case "abcd capture":
		if flags.Changed("fixed") {
			row = writes(resolvedIssue)
		}
	case "abcd spec close":
		if given("remainder") != "" {
			// The remainder leaves the intent planned.
			row = writes(closedSpec, openSpec)
		} else if shipsNothing(root, flags.Arg(0)) {
			row = writes(closedSpec)
		}
	case "abcd intent reclassify":
		if given("kind") == intent.KindSuperseded {
			row = writes(intentFile(intent.BucketSuperseded))
		}
	case "abcd capture promote":
		row = promoteRow(strings.HasPrefix(flags.Arg(0), issueschema.ReadingItemFamily+"-"), given("intent") != "")
	}
	return row, true
}

// shipsNothing reports that closing spec id moves no intent to shipped: another
// open spec still names each. Where the spec cannot be read, or is not open, it
// answers no.
func shipsNothing(repoRoot, id string) bool {
	store, err := spec.Load(repoRoot)
	if err != nil {
		return false
	}
	sp, ok := store.Lookup(id)
	return ok && sp.Status == spec.StatusOpen && len(store.Ships(sp)) == 0
}

// ignoredRecord is the first thing row writes that git would keep out of
// root's tree, as a refusal names it: the folder where git ignores the folder,
// the file where it matches the file alone. what is "" where there is none.
func ignoredRecord(ctx context.Context, root string, row recordRow) (what string, rule gitutil.IgnoreRule, err error) {
	// The folders on the way to a file below the store, the store's own first.
	// Git reads a path ending in a slash as a folder, there or not. It reports
	// no ignored folder that holds a tracked file, so the store's own is asked
	// by an empty folder in it, which no rule for record files matches.
	folders := func(f recordFile) []string {
		out := []string{f.dir + "/" + probeID + "/"}
		for d := path.Dir(f.name); d != "."; d = path.Dir(d) {
			out = slices.Insert(out, 1, f.dir+"/"+d+"/")
		}
		return out
	}
	file := func(f recordFile) string { return f.dir + "/" + f.name }
	var probes []string
	for _, f := range row.all() {
		probes = append(append(probes, file(f)), folders(f)...)
	}
	slices.Sort(probes)
	rules, err := gitutil.IgnoreRules(ctx, root, slices.Compact(probes))
	if err != nil {
		return "", gitutil.IgnoreRule{}, err
	}
	ignored := func(f recordFile) bool { _, ok := rules[file(f)]; return ok }
	name := func(f recordFile) (string, gitutil.IgnoreRule, error) {
		for i, d := range folders(f) {
			if r, ok := rules[d]; ok {
				if i == 0 {
					d = f.dir + "/"
				}
				return shownPlaces.Replace(d), r, nil
			}
		}
		return shownPlaces.Replace(file(f)), rules[file(f)], nil
	}
	for _, f := range row.writes {
		if ignored(f) {
			return name(f)
		}
	}
	for _, family := range row.edits {
		if !slices.ContainsFunc(family, func(f recordFile) bool { return !ignored(f) }) {
			return name(family[0])
		}
	}
	return "", gitutil.IgnoreRule{}, nil
}

// maxShown bounds one path or error text a refusal quotes from git.
const maxShown = 200

// shownText is a path or an error text as a refusal prints it. It is the
// repository's or git's, and a refusal is relayed by an agent, so it is kept
// to one line, short, and unable to close the message's quoting.
func shownText(s string) string {
	s = strings.ReplaceAll(termsafe.SanitizeLine(fsutil.RedactHome(s)), "`", "'")
	if r := []rune(s); len(r) > maxShown {
		return string(r[:maxShown]) + " [cut]"
	}
	return s
}

// plainPattern is an ignore pattern short and plain enough to print: a longer
// one, or one with a bracket or a space, can carry a sentence.
var plainPattern = regexp.MustCompile(`^[A-Za-z0-9._/*?!-]{1,80}$`)

// ruleText names the ignore file, the line and, where it is plain, the pattern.
func ruleText(r gitutil.IgnoreRule) string {
	at := fmt.Sprintf("%s line %d", shownText(r.File), r.Line)
	if !plainPattern.MatchString(r.Pattern) {
		return at + "; its pattern is left out of this message and can be read on that line"
	}
	return at + ", pattern `" + r.Pattern + "`"
}

// typedCommand is verb as a person types it in the repository root is a
// working tree of.
func typedCommand(root, verb string) string {
	return occupancy.Command(root) + " " + strings.TrimPrefix(verb, "abcd ")
}

// refuseIgnoredRecords refuses verb's write into root where git would ignore
// the record: in a linked worktree for anyone, and in a main checkout for an
// agent's session, which the record writers' rule refuses there already and
// would otherwise send to a worktree that refuses it too. It is nil where
// neither holds. Two further things refuse, in a linked worktree alone: a git
// that gives no answer, and a verb recordFolders has no row for, reported as a
// fault in abcd. A main checkout takes no notice of either.
func refuseIgnoredRecords(cmd *cobra.Command, verb, root string, exit int) error {
	main, linked := gitutil.LinkedWorktree(root)
	var agent *occupancy.AgentError
	if !linked && !errors.As(RefuseAgentMainCheckout(root), &agent) {
		return nil
	}
	row, ok := rowOf(cmd, verb, root)
	if !ok {
		if !linked {
			return nil
		}
		return exitWith(1, refusal.None, verb+": abcd's table of what each record verb writes has no row for this verb, "+
			"which is a fault in abcd. Nothing was written.")
	}
	ctx, cancel := context.WithTimeout(context.Background(), recordIgnoreDeadline)
	defer cancel()
	what, rule, err := ignoredRecord(ctx, root, row)
	switch {
	case err != nil && linked:
		return exitWith(exit, refusal.RecordsIgnoreUnreadable, verb+": git could not say whether it ignores the folder this record goes to "+
			"in this linked worktree: "+shownText(err.Error())+". Nothing was written.")
	case err != nil || what == "":
		return nil
	}
	types := "The person types `" + typedCommand(root, verb) + "` with the same arguments at their own terminal in "
	if !linked {
		return exitWith(exit, refusal.RecordsIgnored, verb+": an agent's session runs this ("+agent.Marker+" is set), and an agent writes records "+
			"only in a linked worktree, never in a repository's main checkout (dcn-2612111200395493); git ignores "+what+" here ("+
			ruleText(rule)+"), so a linked worktree cannot carry the record either. "+types+"this checkout, "+shownText(root)+
			", provided fewer than two live sessions are working in it. Nothing was written.")
	}
	checkout := "the repository's main checkout"
	if main != "" {
		checkout += ", " + shownText(main)
	}
	way := types + checkout
	switch {
	case strings.HasSuffix(verb, " ingest"):
		way = "Start that work again in " + checkout + ", from its first step: what was parked or asked for it stays in this worktree's local tier"
	case verb == "abcd implement step":
		way = "This run's state is in this worktree's local tier, so there is no command to type in another checkout"
	}
	// Asked only now that the write is refused. Where git cannot say, the words
	// for a repository with a main checkout stand.
	if bare, err := gitutil.SharedRepositoryBare(ctx, root); err == nil && bare {
		way = "This repository is bare, so there is no main checkout to turn to, and while the ignore line stands no worktree of it can hold on to the record"
	}
	return exitWith(exit, refusal.RecordsIgnored, verb+": git ignores "+what+" in this worktree ("+ruleText(rule)+
		"), so no commit from here can carry the record back. "+way+". Nothing was written.")
}

// sharedIgnoredRecords answers a person whose main checkout is shared by two or
// more live sessions when git ignores what the verb writes, since moving to a
// worktree would not get the write through. It returns nil if git ignores
// nothing of it or gives no answer.
func sharedIgnoredRecords(cmd *cobra.Command, verb, root string, shared *occupancy.SharedError) error {
	row, ok := rowOf(cmd, verb, root)
	if !ok {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), recordIgnoreDeadline)
	defer cancel()
	what, rule, err := ignoredRecord(ctx, root, row)
	if err != nil || what == "" {
		return nil
	}
	return refused(3, refusal.RecordsIgnored, fmt.Sprintf("%s: %d live sessions work in this main checkout, so a record written here lands under "+
		"all of them; git ignores %s here (%s), so a worktree of your own cannot carry it either: type `%s` with the same arguments "+
		"here, as soon as fewer than two live sessions are working in this checkout. Nothing was written.",
		verb, shared.Sessions, what, ruleText(rule), typedCommand(root, verb)))
}

// ignoredStart returns the reason no build or drain may begin in root's tree, or
// "" where there is none. The reason is that git ignores what the lanes would
// write, or that in a linked worktree git gave no answer. The only command the
// text ever offers is the one that drops a reservation, as starting the build
// from the main checkout would be turned away too.
func ignoredStart(ctx context.Context, root string, run recordRow) string {
	ctx, cancel := context.WithTimeout(ctx, recordIgnoreDeadline)
	defer cancel()
	what, rule, err := ignoredRecord(ctx, root, run)
	switch {
	case err != nil:
		if _, linked := gitutil.LinkedWorktree(root); linked {
			return "git could not say whether it ignores this repository's records in this linked worktree: " + shownText(err.Error())
		}
		return ""
	case what == "":
		return ""
	}
	return "git ignores " + what + " here (" + ruleText(rule) + "), so no build or drain can run in this repository until git stops " +
		"ignoring its records; `" + typedCommand(root, "abcd build <id> --release") + "` drops a reservation"
}

// refuseIgnoredStart turns ignoredStart's reason into a verb's refusal. The
// exit code is 2, since no amount of waiting lifts it.
func refuseIgnoredStart(verb, root string, run recordRow) error {
	why := ignoredStart(context.Background(), root, run)
	if why == "" {
		return nil
	}
	return refused(2, refusal.RecordsIgnoredStart, verb+": "+why+". Nothing was started, nothing reserved.")
}

// refuseIgnoredBuild is the start of `abcd build <key>`. Auto-planning an intent
// that is not yet planned puts records in the very tree the command runs in, so
// the record verbs' judgement applies and a person may still do it from the main
// checkout. Any other build opens lanes, and what a lane writes has to be
// committable. A key that names neither an intent nor an issue is left for the
// loop to refuse.
func refuseIgnoredBuild(root, key string, autoPlan bool) error {
	switch {
	case recordid.ValidIntentID(key):
		if autoPlan && !plannedIntent(root, key) {
			return refuseIgnoredRecords(nil, "abcd build", root, 2)
		}
		return refuseIgnoredStart("abcd build", root, intentRun)
	case strings.HasPrefix(key, "iss-"):
		return refuseIgnoredStart("abcd build", root, issueRun)
	}
	return nil
}

// plannedIntent reports whether key is an intent in planned/, on which
// --auto-plan has nothing to plan and the run builds it (loop.Start).
func plannedIntent(repoRoot, key string) bool {
	corpus, err := intent.Load(repoRoot)
	if err != nil {
		return false
	}
	it, ok := corpus.Lookup(key)
	return ok && it.Bucket == intent.BucketPlanned
}
