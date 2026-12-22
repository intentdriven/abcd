package loop

// brief.go is the brief renderer (spec piece 5; criterion 3): the one file a
// lane's implementer is handed. It is rendered from the lane's base — the
// worktree the worktree stage made, on the default branch — so the implementer
// reads exactly the record its branch builds on: the intent, the spec, the
// conventions section of AGENTS.md, and the decisions the intent cites. It
// names each source and where it was read, and tells the implementer where its
// report, the definition of done's output and its receipt go and what shape
// the receipt takes, because the receipt's verifier (piece 7) holds it to that.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/decide"
	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/core/frontmatter"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The files of a lane's directory, .abcd/.work.local/run/<run-id>/<lane-id>/.
// The loop writes the brief; the implementer writes the other three.
const (
	BriefFileName   = "brief.md"
	ReceiptFileName = "receipt.json"
	ReportFileName  = "report.md"
	DoDFileName     = "dod.log"
)

// ConventionsFile is the file a brief's conventions are read from.
const ConventionsFile = "AGENTS.md"

// conventionsRemedy is the remedy a brief refused for a base without
// ConventionsFile carries. The preparation that merges the conventions into
// ConventionsFile runs in the host agent from the ahoy page's install section,
// around the binary's install, which by default writes no ConventionsFile, so
// the remedy names the plugin command.
const conventionsRemedy = "write the repository's conventions into " + ConventionsFile +
	" on the default branch (`/abcd:ahoy install` sets one up)"

// The markers the working-conventions section sits between in a managed
// repository's AGENTS.md (commands/ahoy.md, the install section).
const (
	conventionsBegin = "<!-- working-conventions "
	conventionsEnd   = "<!-- /working-conventions -->"
)

// Read caps for the brief's sources.
const (
	maxRecordBytes    = 256 * 1024
	maxDecisionsBytes = 4 << 20
)

// adrCiteRe finds an ADR id cited in an intent.
var adrCiteRe = regexp.MustCompile(`\badr-[0-9]+\b`)

// laneRel is a lane's directory inside its run, relative to the checkout root.
// The lane id is held to the loop's shape before a path is built from it.
func laneRel(runID, laneID string, stage Stage) (string, error) {
	if !ValidRunID(runID) || !ValidLaneID(laneID) {
		return "", refuse(string(stage), "", "", fmt.Sprintf("the lane named (%s) of the run named (%s) is not a lane the loop opened, so no lane path is built from it", termsafe.DescribeRefused(laneID), termsafe.DescribeRefused(runID)),
			"the loop names its runs and lanes; restore the run's state file")
	}
	return runRel(runID) + "/" + laneID, nil
}

// laneFile is a file of a lane's directory, relative to the checkout root.
func laneFile(runID, laneID string, stage Stage, name string) (string, error) {
	dir, err := laneRel(runID, laneID, stage)
	if err != nil {
		return "", err
	}
	return dir + "/" + name, nil
}

// briefSources is what a brief is rendered from, each read from the lane's base.
type briefSources struct {
	intentPath, intentText string
	specPath, specText     string
	// conventions is the conventions text, and conventionsFrom says which part
	// of AGENTS.md it is.
	conventions, conventionsFrom string
	adrs                         []citedADR
	decisions                    namedDecisions
	// steps is the spec's build view at the base (spec.Steps): the steps it
	// lists, or its one implicit step.
	steps []spec.Step
}

// citedADR is one ADR the intent cites, as the lane's base holds it. Status is
// its standing in words (adrStanding).
type citedADR struct {
	ID, Title, Path, Status string
	Found                   bool
}

// briefStage is the brief stage's body: it renders the brief from the lane's
// base into the lane's directory, replacing what an interrupted call wrote.
func briefStage(c Context, lane *Lane) (Outcome, error) {
	if err := loopWorktree(c, *lane, string(StageBrief)); err != nil {
		return Outcome{}, err
	}
	dirRel, err := laneRel(c.State.RunID, lane.ID, StageBrief)
	if err != nil {
		return Outcome{}, err
	}
	rel := dirRel + "/" + BriefFileName
	laneDir := filepath.Join(c.RepoRoot, filepath.FromSlash(dirRel))
	var body []byte
	var from string
	if c.State.Issue() != "" {
		src, err := readIssueBriefSources(c.RepoRoot, c.State, lane)
		if err != nil {
			return Outcome{}, err
		}
		body = renderIssueBrief(c.State, *lane, laneDir, src)
		from = fmt.Sprintf("%s and %s (%s)", c.State.Issue(), ConventionsFile, src.conventionsFrom)
	} else {
		src, err := readBriefSources(c.RepoRoot, c.State, lane)
		if err != nil {
			return Outcome{}, err
		}
		body = renderBrief(c.State, *lane, laneDir, src)
		from = fmt.Sprintf("%s, %s, %s (%s) and %d cited decision(s)", c.State.Intent, c.State.Spec, ConventionsFile, src.conventionsFrom, len(src.adrs)+src.decisions.count())
	}
	if err := fsutil.EnsureRealDirAll(c.RepoRoot, dirRel, dirPerm); err != nil {
		return Outcome{}, fmt.Errorf("creating the lane's directory: %w", err)
	}
	root, err := os.OpenRoot(c.RepoRoot)
	if err != nil {
		return Outcome{}, fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	if err := fsutil.WriteFileAtomicInRoot(root, rel, body, filePerm); err != nil {
		return Outcome{}, fmt.Errorf("writing %s: %w", rel, err)
	}
	lane.Brief = rel
	return Outcome{Note: fmt.Sprintf("rendered %s from %s at %s", rel, from, shortSHA(lane.BaseSHA))}, nil
}

// readBriefSources reads what a brief is rendered from out of the lane's base
// commit — git's objects, not the lane worktree's files — so the brief is the
// base it names however often it is rendered: an implementer's edit, commit,
// move or deletion in the worktree never reaches it. The lane is built off the
// default branch, so a record the base does not carry — an intent planned only
// on another branch, a spec not open there, no AGENTS.md — is refused rather
// than briefed from elsewhere.
func readBriefSources(repoRoot string, st State, lane *Lane) (briefSources, error) {
	var src briefSources
	if !gitutil.IsFullSHA(lane.BaseSHA) {
		return src, refuse(string(StageBrief), "", lane.ID, fmt.Sprintf("the lane records no base commit to read the record at (%s)", quoteOrNone(lane.BaseSHA)),
			"the worktree stage records it; restore the run's state file")
	}
	base := "the lane's base (" + lane.Branch + " at " + shortSHA(lane.BaseSHA) + ")"
	at := baseTree{root: repoRoot, sha: lane.BaseSHA}

	it, err := at.record(intent.IntentsRelDir, "itd", st.Intent)
	if err != nil {
		return src, fmt.Errorf("reading the intents at %s: %w", base, err)
	}
	if len(it) != 1 || it[0].folder != intent.BucketPlanned {
		where := "does not carry it"
		if len(it) > 0 {
			where = "holds it in " + folders(it)
		}
		return src, refuse(string(StageBrief), "", lane.ID,
			fmt.Sprintf("%s is not planned at %s: the default branch %s", st.Intent, base, where),
			"land the intent's planning on the default branch first; a lane is built off the default branch")
	}
	sp, err := at.record(spec.SpecsRelDir, "spc", st.Spec)
	if err != nil {
		return src, fmt.Errorf("reading the specs at %s: %w", base, err)
	}
	if len(sp) != 1 || sp[0].folder != spec.StatusOpen {
		return src, refuse(string(StageBrief), "", lane.ID,
			fmt.Sprintf("%s is not open at %s", st.Spec, base),
			"land the spec on the default branch first; a lane is built off the default branch")
	}

	read := func(e baseEntry, limit int64) ([]byte, error) {
		b, err := at.blob(e, limit)
		if err != nil {
			return nil, refuse(string(StageBrief), "", lane.ID, fmt.Sprintf("%s cannot be read at %s: %v", e.path, base, err),
				"the brief reads regular files within their caps; restore "+e.path+" on the default branch")
		}
		return b, nil
	}
	intentText, err := read(it[0], maxRecordBytes)
	if err != nil {
		return src, err
	}
	specText, err := read(sp[0], maxRecordBytes)
	if err != nil {
		return src, err
	}
	agentsEntry, found, err := at.file(ConventionsFile)
	if err != nil {
		return src, fmt.Errorf("reading %s at %s: %w", ConventionsFile, base, err)
	}
	if !found {
		return src, refuse(string(StageBrief), "", lane.ID, fmt.Sprintf("%s holds no %s, so the lane has no conventions to be briefed with", base, ConventionsFile),
			conventionsRemedy)
	}
	agents, err := read(agentsEntry, maxRecordBytes)
	if err != nil {
		return src, err
	}
	src.intentPath, src.intentText = it[0].path, string(intentText)
	src.specPath, src.specText = sp[0].path, string(specText)
	if src.steps, err = laneSteps(st, lane, base, src.specText); err != nil {
		return src, err
	}
	src.conventions, src.conventionsFrom = conventionsSection(string(agents))

	ids := adrCiteRe.FindAllString(src.intentText, -1)
	slices.Sort(ids)
	var adrs []baseEntry
	if len(ids) > 0 {
		if adrs, err = at.list(decide.ADRsRelDir+"/", false); err != nil {
			return src, fmt.Errorf("reading the ADRs at %s: %w", base, err)
		}
	}
	for _, id := range slices.Compact(ids) {
		src.adrs = append(src.adrs, at.describeADR(adrs, id))
	}
	if src.decisions, err = at.decisionsNaming(base, read, st.Intent, st.Spec); err != nil {
		return src, err
	}
	return src, nil
}

// laneSteps reads the spec's steps at the lane's base and holds the lane's own
// step to them: the lane was opened for a step as the spec listed it when the
// run started, and the brief names the steps before it, so a base whose spec
// lists that step under another title — reordered or rewritten since, which a
// run does not follow — or whose steps cannot be read is refused rather than
// briefed with the wrong predecessors (unrecognized-input-never-writes).
func laneSteps(st State, lane *Lane, base, specText string) ([]spec.Step, error) {
	steps, err := spec.Steps(specText)
	if err != nil {
		return nil, refuse(string(StageBrief), "", lane.ID, fmt.Sprintf("%s's steps cannot be read at %s: %v", st.Spec, base, err),
			"rewrite "+spec.StepsHeading+" on the default branch as `abcd intent ready "+st.Intent+"` describes")
	}
	remedy := "restore " + st.Spec + "'s steps on the default branch as the run started from them: a run does not follow steps reordered mid-run"
	if n := lane.SpecStep; n < 1 || n > len(steps) {
		return nil, refuse(string(StageBrief), "", lane.ID, fmt.Sprintf("%s at %s lists %d step(s), none numbered %d, the step this lane was opened for", st.Spec, base, len(steps), n), remedy)
	}
	if got := steps[lane.SpecStep-1]; got.Title != lane.StepTitle {
		return nil, refuse(string(StageBrief), "", lane.ID, fmt.Sprintf("%s at %s lists step %d as %q, not the %q this lane was opened for", st.Spec, base, got.Number, got.Title, lane.StepTitle), remedy)
	}
	return steps, nil
}

// baseTree reads the record out of one commit's objects through the isolated
// git environment, every listing and every blob under a cap.
type baseTree struct {
	root, sha string
}

// baseEntry is one file of the base commit as git's tree lists it.
type baseEntry struct {
	mode, kind, object, path string
	size                     int64
	// folder is the record's status folder, for an entry record found.
	folder string
}

// maxBaseListing caps one listing of the base commit's tree.
const maxBaseListing = 8 << 20

// list is `git ls-tree -l` of the base at path: a file names itself, and
// "dir/" names the directory's entries, one level deep unless recursive.
func (b baseTree) list(path string, recursive bool) ([]baseEntry, error) {
	return b.listPaths([]string{path}, recursive)
}

// listPaths is list over several paths, in one listing: a directory named
// without its trailing slash names itself.
func (b baseTree) listPaths(paths []string, recursive bool) ([]baseEntry, error) {
	args := []string{"ls-tree", "-l", "-z", "--full-tree"}
	if recursive {
		args = append(args, "-r")
	}
	out, err := gitutil.RunCappedAsStored(b.root, maxBaseListing, append(append(args, b.sha, "--"), paths...)...)
	if err != nil {
		return nil, err
	}
	var entries []baseEntry
	for _, rec := range strings.Split(out, "\x00") {
		if rec == "" {
			continue
		}
		meta, p, ok := strings.Cut(rec, "\t")
		f := strings.Fields(meta) // <mode> <type> <object> <size>
		if !ok || len(f) != 4 {
			return nil, fmt.Errorf("git ls-tree returned a record it does not document: %q", rec)
		}
		e := baseEntry{mode: f[0], kind: f[1], object: f[2], path: p, size: -1}
		if n, err := strconv.ParseInt(f[3], 10, 64); err == nil {
			e.size = n
		}
		entries = append(entries, e)
	}
	return entries, nil
}

// file is the base's entry at rel, and whether the base carries anything
// there.
func (b baseTree) file(rel string) (baseEntry, bool, error) {
	entries, err := b.list(rel, false)
	if err != nil || len(entries) == 0 {
		return baseEntry{}, false, err
	}
	for _, e := range entries {
		if e.path == rel {
			return e, true, nil
		}
	}
	return baseEntry{}, false, nil
}

// record finds id among the family's record files under dir at the base, by
// the id its filename claims (recordid.SplitRecordFilename, the one splitter
// the ledger and the record gates share), with the status folder each copy
// sits in.
func (b baseTree) record(dir, family, id string) ([]baseEntry, error) {
	entries, err := b.list(dir+"/", true)
	if err != nil {
		return nil, err
	}
	var found []baseEntry
	for _, e := range entries {
		rest, ok := strings.CutPrefix(e.path, dir+"/")
		folder, name, ok2 := strings.Cut(rest, "/")
		if !ok || !ok2 || strings.Contains(name, "/") {
			continue
		}
		if got, _, ok := recordid.SplitRecordFilename(family, name); ok && recordid.SameID(got, id) {
			e.folder = folder
			found = append(found, e)
		}
	}
	return found, nil
}

// blob is the content of a regular file the base carries, refused when the
// base holds a link or anything but a file there, or when it passes limit.
func (b baseTree) blob(e baseEntry, limit int64) ([]byte, error) {
	if err := b.readable(e, limit); err != nil {
		return nil, err
	}
	out, err := gitutil.RunCappedAsStored(b.root, int(limit), "cat-file", "blob", e.object)
	if err != nil {
		return nil, err
	}
	return []byte(out), nil
}

// readable is why blob refuses e, nil when it reads it: anything but a regular
// file, or one past limit.
func (b baseTree) readable(e baseEntry, limit int64) error {
	if e.kind != "blob" || (e.mode != "100644" && e.mode != "100755") {
		return fmt.Errorf("the base holds it as mode %s %s, not a regular file", e.mode, e.kind)
	}
	if e.size < 0 || e.size > limit {
		return fmt.Errorf("it is %d bytes, past the %d-byte cap", e.size, limit)
	}
	return nil
}

// describeADR is the cited ADR as the base holds it, routed by the id its
// filename claims and confirmed by its frontmatter id, as record.Describe
// routes and confirms one on disk; titled by its first heading.
func (b baseTree) describeADR(entries []baseEntry, id string) citedADR {
	canonical := recordid.CanonADRID(id)
	for _, e := range entries {
		name := strings.TrimPrefix(e.path, decide.ADRsRelDir+"/")
		if canonical == "" || strings.Contains(name, "/") || !strings.HasSuffix(name, ".md") || recordid.ADRFileID(name) != canonical {
			continue
		}
		data, err := b.blob(e, maxRecordBytes)
		if err != nil {
			continue
		}
		lines := strings.Split(string(data), "\n")
		if recordid.CanonADRID(strings.Trim(strings.TrimSpace(frontmatter.Fields(lines)["id"].Value), `"'`)) != canonical {
			continue
		}
		title := strings.TrimSuffix(name, ".md")
		for _, ln := range lines {
			if t, ok := strings.CutPrefix(ln, "# "); ok {
				title = strings.TrimSpace(t)
				break
			}
		}
		return citedADR{ID: canonical, Title: title, Path: e.path, Status: adrStanding(frontmatter.Fields(lines)), Found: true}
	}
	return citedADR{ID: id}
}

// adrStanding is a cited ADR's standing as its frontmatter gives it: its
// status, and the record that replaced it where one is named.
func adrStanding(fields map[string]frontmatter.Field) string {
	value := func(key string) string {
		v := strings.Trim(strings.TrimSpace(fields[key].Value), `"'`)
		if v == "null" {
			return ""
		}
		return v
	}
	status := value("status")
	if status == "" {
		status = "its record gives no status"
	}
	if by := value("superseded_by"); by != "" {
		status += ", by " + by
	}
	return status
}

// folders names the status folders a record's copies sit in.
func folders(entries []baseEntry) string {
	var fs []string
	for _, e := range entries {
		fs = append(fs, e.folder+"/")
	}
	return strings.Join(fs, " and ")
}

// conventionsSection returns the working-conventions section of an AGENTS.md
// when the file marks one, and the whole file when it does not: a repository
// whose conventions are the whole file (as this one's are) is briefed with all
// of it, and says so.
func conventionsSection(agents string) (text, from string) {
	if i := strings.Index(agents, conventionsBegin); i >= 0 {
		rest := agents[i:]
		if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
			if j := strings.Index(rest[nl+1:], conventionsEnd); j >= 0 {
				return strings.TrimSpace(rest[nl+1 : nl+1+j]), "its working-conventions section"
			}
		}
	}
	return strings.TrimSpace(agents), "the whole file: it marks no working-conventions section"
}

// namedDecisions is what a brief quotes of the decisions naming its key: the
// records in the decisions folder whose body names it, in id order; the files
// there that mention it but that the record reader refused, named rather than
// dropped; and the entries of a managed repository's frozen log that name it,
// where the base carries one (spc-2610110931381316, decision 7).
//
// later is, by the id of a quoted record, every later record whose text names
// it, in id order, and laterRefused the files naming it that the reader
// refused; laterUnread are the files holding a quoted record's id whose text
// could not be read at all. A quoted decision is as old as its date, and the
// one that changed it may not name the lane's key (iss-2612222313424910).
type namedDecisions struct {
	records      []decisions.Decision
	refused      []decisions.Skipped
	later        map[string][]decisions.Decision
	laterRefused map[string][]decisions.Skipped
	laterUnread  []decisions.Skipped
	frozen       []string
	hasFrozen    bool
}

// laterDecisionsRule tells the implementer what a named later decision is for.
// The brief states which records name a quoted decision and never judges from
// their prose which rule won.
const laterDecisionsRule = "Where a later decision is named under one of these, read it before you build on the one it\n" +
	"names: it may have changed or replaced it, and the later record says which.\n"

// withdrawnLine is said under a quoted decision a review answered keep.
const withdrawnLine = "Withdrawn on review: the earlier rule it would have changed stands, so do not build on it."

// count is how many decisions the brief quotes.
func (d namedDecisions) count() int { return len(d.records) + len(d.frozen) }

// decisionsNaming reads the decisions naming any of ids at the base. The folder
// may hold hundreds of records, so it is searched once with `git grep` for the
// ids, and only the files that mention one are read; each is parsed by the
// folder's own reader and quoted only when its body names an id as a whole
// word. read is the brief's refusing reader, used for the frozen log as it
// always was; a record that cannot be read is named in refused instead, so one
// bad file does not stop a brief the rest of the folder can serve.
func (b baseTree) decisionsNaming(base string, read func(baseEntry, int64) ([]byte, error), ids ...string) (namedDecisions, error) {
	var out namedDecisions
	if !slices.ContainsFunc(ids, func(id string) bool { return id != "" }) {
		return out, nil
	}
	mentions, err := b.decisionFilesMentioning(base, ids)
	if err != nil {
		return out, err
	}
	if len(mentions) > 0 {
		entries, err := b.list(decisions.RelDir+"/", false)
		if err != nil {
			return out, fmt.Errorf("reading %s at %s: %w", decisions.RelDir, base, err)
		}
		for _, e := range entries {
			if !mentions[e.path] {
				continue
			}
			data, err := b.blob(e, maxRecordBytes)
			if err != nil {
				out.refused = append(out.refused, decisions.Skipped{Path: e.path, Reason: err.Error()})
				continue
			}
			d, err := decisions.Parse(e.path, data)
			if err != nil {
				if decisions.Names(string(data), ids...) {
					out.refused = append(out.refused, decisions.Skipped{Path: e.path, Reason: err.Error()})
				}
				continue
			}
			if decisions.Names(d.Text, ids...) {
				out.records = append(out.records, d)
			}
		}
		slices.SortFunc(out.records, byDecisionID)
		if err := b.laterDecisions(base, entries, &out); err != nil {
			return out, err
		}
	}

	logEntry, found, err := b.file(decisions.FrozenLog)
	if err != nil {
		return out, fmt.Errorf("reading %s at %s: %w", decisions.FrozenLog, base, err)
	}
	if found {
		log, err := read(logEntry, maxDecisionsBytes)
		if err != nil {
			return out, err
		}
		out.hasFrozen = true
		for _, e := range decisions.FrozenEntries(string(log)) {
			if decisions.Names(e.Text, ids...) {
				out.frozen = append(out.frozen, e.Text)
			}
		}
	}
	return out, nil
}

// byDecisionID is the order a brief lists decision records in: their ids'.
func byDecisionID(x, y decisions.Decision) int { return strings.Compare(x.ID, y.ID) }

// decisionFilesMentioning is every file under the decisions folder at the base
// that holds one of ids as a substring, by repo-relative path: one `git grep`
// over the folder, whose hits the caller reads and judges by whole word. Empty
// ids are ignored; the caller passes at least one that is not.
func (b baseTree) decisionFilesMentioning(base string, ids []string) (map[string]bool, error) {
	args := []string{"grep", "-z", "-l", "-F"}
	for _, id := range ids {
		if id != "" {
			// The pattern is -e's own word (-e<id>), so an id that starts
			// with a dash is never read as an option, by git or by abcd.
			args = append(args, "-e"+id)
		}
	}
	hits, none, err := gitutil.RunCappedExitOne(b.root, maxBaseListing, append(args, b.sha, "--", decisions.RelDir+"/")...)
	if err != nil {
		return nil, fmt.Errorf("searching %s at %s: %w", decisions.RelDir, base, err)
	}
	mentions := map[string]bool{}
	if !none {
		for _, hit := range strings.Split(string(hits), "\x00") {
			if _, rel, ok := strings.Cut(hit, ":"); ok {
				mentions[rel] = true
			}
		}
	}
	return mentions, nil
}

// laterDecisions fills out's later, laterRefused and laterUnread for the
// records it quotes: the folder is searched once more, for the quoted records' own ids,
// and each file that mentions one is read as decisionsNaming reads its own. A
// record is later than another when its id sorts after it. A file the reader
// refuses has no id to order by, so it is kept wherever its text names a
// quoted record.
func (b baseTree) laterDecisions(base string, entries []baseEntry, out *namedDecisions) error {
	if len(out.records) == 0 {
		return nil
	}
	quoted := map[string]decisions.Decision{}
	ids := make([]string, len(out.records))
	for i, d := range out.records {
		quoted[d.Path], ids[i] = d, d.ID
	}
	mentions, err := b.decisionFilesMentioning(base, ids)
	if err != nil {
		return err
	}
	out.later, out.laterRefused = map[string][]decisions.Decision{}, map[string][]decisions.Skipped{}
	for _, e := range entries {
		if !mentions[e.path] {
			continue
		}
		d, ok := quoted[e.path]
		if !ok {
			data, err := b.blob(e, maxRecordBytes)
			if err != nil {
				// Unread, so which quoted record it names is unknown.
				out.laterUnread = append(out.laterUnread, decisions.Skipped{Path: e.path, Reason: err.Error()})
				continue
			}
			if d, err = decisions.Parse(e.path, data); err != nil {
				for _, id := range ids {
					if decisions.Names(string(data), id) {
						out.laterRefused[id] = append(out.laterRefused[id], decisions.Skipped{Path: e.path, Reason: err.Error()})
					}
				}
				continue
			}
		}
		for _, id := range ids {
			if d.ID > id && decisions.Names(d.Text, id) {
				out.later[id] = append(out.later[id], d)
			}
		}
	}
	for _, l := range out.later {
		slices.SortFunc(l, byDecisionID)
	}
	return nil
}

// summary is the brief's opening line for the decisions it quotes.
func (d namedDecisions) summary(naming string) string {
	s := fmt.Sprintf("%d decision record(s) in `%s/`", len(d.records), decisions.RelDir)
	if d.hasFrozen {
		s += fmt.Sprintf(" and %d entr%s of the frozen log `%s`", len(d.frozen), plural(len(d.frozen), "y", "ies"), decisions.FrozenLog)
	}
	return s + " naming " + naming
}

// renderStanding writes, under the quoted record r, what the folder at the base
// says of its standing: that a review withdrew it, the later records naming it
// (each quoted in this brief or at its path), and the files naming it that the
// reader refused. A record none of these is true of gets no line.
func (d namedDecisions) renderStanding(b *bytes.Buffer, r decisions.Decision) {
	if r.Verdict == decisions.VerdictKept {
		b.WriteString("  " + withdrawnLine + "\n")
	}
	if later := d.later[r.ID]; len(later) > 0 {
		names := make([]string, len(later))
		for i, l := range later {
			where := "`" + l.Path + "`"
			if slices.ContainsFunc(d.records, func(q decisions.Decision) bool { return q.ID == l.ID }) {
				where = "quoted here"
			}
			if l.Verdict == decisions.VerdictKept {
				where += ", withdrawn on review"
			}
			names[i] = l.ID + " (" + where + ")"
		}
		fmt.Fprintf(b, "  Later decisions name %s, and one may have changed it: %s.\n", r.ID, strings.Join(names, ", "))
	}
	for _, s := range d.laterRefused[r.ID] {
		fmt.Fprintf(b, "  `%s` names %s but is not read as a record: %s\n", s.Path, r.ID, s.Reason)
	}
}

// render writes the decisions the brief quotes: the folder's records, each with
// what is known of its standing (renderStanding), then the frozen log's entries
// where the base carries one.
func (d namedDecisions) render(b *bytes.Buffer, naming string) {
	fmt.Fprintf(b, "### Decision records in `%s/` naming %s\n\n", decisions.RelDir, naming)
	if len(d.records) == 0 && len(d.refused) == 0 {
		b.WriteString("None.\n")
	}
	if len(d.later) > 0 || len(d.laterRefused) > 0 || len(d.laterUnread) > 0 {
		b.WriteString(laterDecisionsRule + "\n")
	}
	for _, r := range d.records {
		fmt.Fprintf(b, "- %s: %s\n", r.ID, strings.ReplaceAll(r.Text, "\n", "\n  "))
		d.renderStanding(b, r)
	}
	for _, r := range d.refused {
		fmt.Fprintf(b, "- `%s` names it but is not read as a record: %s\n", r.Path, r.Reason)
	}
	for _, r := range d.laterUnread {
		fmt.Fprintf(b, "- `%s` holds the id of a decision quoted here but could not be read: %s\n", r.Path, r.Reason)
	}
	if !d.hasFrozen {
		return
	}
	fmt.Fprintf(b, "\n### Entries of the frozen log `%s` naming %s\n\n", decisions.FrozenLog, naming)
	if len(d.frozen) == 0 {
		b.WriteString("None.\n")
	}
	for _, e := range d.frozen {
		fmt.Fprintf(b, "%s\n", e)
	}
}

// lostConnectionRule is the implementer's half of a lost connection
// (iss-2610080620372731, ruling Q1 of 2026-10-09): the run waits the outage
// out on one shared probe, so an agent cut off mid-task neither retries nor
// commits; it yields with the one line `implement step --restart --yielded`
// takes, and the fresh agent starts from the lane's last commit with the
// uncommitted edits saved aside for review. The rule never says "aside": the
// brief never names the aside (restart.go).
const lostConnectionRule = "## A lost connection\n\n" +
	"If the network (git, gh, a download) or the model service fails you (a connection error, an API\n" +
	"error, overloaded, a timed-out request): do not retry, and do not commit what you have. Stop, and\n" +
	"end your hand-back with exactly one line, `" + NetworkLinePrefix + " <the failing command>`, and no receipt.\n" +
	"The run waits the outage out and restarts the lane from its last commit; your uncommitted edits are\n" +
	"kept for review, never built on. A usage or rate limit is not a lost connection.\n\n"

// narrowTestFlags are the go test flags a brief names as narrow: every one a
// released gate reads as narrow (machineload's narrow flags), -trimpath named
// apart because v0.16.2's gate reads it as a whole run.
var narrowTestFlags = []string{"-run", "-skip", "-v", "-short", "-failfast", "-json", "-timeout", "-count=1"}

// narrowGiveWay is how long one narrow wait gives way, in all, to an overdue
// earlier whole run (implement.WaitNarrowYieldCap), in words. The brief says
// "gives way", never "stands aside": it never names the aside a restart saves
// a lane's edits to (restart.go).
func narrowGiveWay() string {
	return fmt.Sprintf("%g minutes", implement.WaitNarrowYieldCap.Minutes())
}

// narrowTestText is how a brief tells its implementer to run a Go package's
// tests: through abcd's load gate in its narrow form, spelt out, since a gated
// test the gate reads as a whole run (-race, a wildcard, more than
// machineload.MaxNarrowPackages packages, a flag outside narrowTestFlags, or no
// mark) waits behind every whole preflight on the machine, an hour or more on a
// busy evening. The form carries no flag a released gate does not read as
// narrow; a repository whose conventions spell their own form (abcd's adds
// -trimpath) keeps it, and one whose pre-push gate runs no race detector runs
// its race tests as a gated run of their own rather than dropping them. Each
// line is indented by indent, blank lines left empty.
func narrowTestText(indent string) string {
	n := machineload.MaxNarrowPackages
	flags := make([]string, len(narrowTestFlags))
	for i, f := range narrowTestFlags {
		flags[i] = "`" + f + "`"
	}
	lines := []string{
		"Run a Go package's tests through abcd's load gate in its narrow form, which waits behind other",
		"narrow runs and gives way to a whole preflight for " + narrowGiveWay() + " at most (where the",
		"conventions below spell the narrow form for this repository, use theirs, still without `-race`):",
		"",
		"`abcd implement load --wait " + machineload.NarrowMark + " --timeout 6h -- go test -count=1 -timeout 40m ./<package>`",
		"",
		fmt.Sprintf("One run names at most %d packages outright, so run it once for each %d you changed. The gate", n, n),
		"reads " + strings.Join(flags[:len(flags)-1], ", ") + " and " + flags[len(flags)-1] + " as narrow (a gate newer than",
		"v0.16.2 reads `-trimpath` as narrow too); any other flag, a wildcard such as `./...` or more",
		"packages makes it a whole run, which waits behind every preflight on the machine.",
		"",
		"Leave out `-race`: the gate reads a race run as a whole run whatever its size. Where the",
		"repository's pre-push gate, which the landing waits for, runs the race detector, it runs there.",
		"Where it runs none and the conventions ask for race tests, run them as a whole run of their own:",
		"",
		"`abcd implement load --wait --timeout 6h -- go test -race -count=1 -timeout 40m ./<package>`",
	}
	var b strings.Builder
	for _, l := range lines {
		if l != "" {
			b.WriteString(indent)
			b.WriteString(l)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// renderBrief writes the brief. laneDir is the lane's directory as the
// implementer, working in another checkout, must address it: absolute.
func renderBrief(st State, lane Lane, laneDir string, src briefSources) []byte {
	var b bytes.Buffer
	p := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	at := func(name string) string { return filepath.Join(laneDir, name) }

	p("# Lane brief: %s of %s\n\n", lane.ID, st.RunID)
	p("You are the implementer of %s in the run `abcd build %s` started. You did not write this brief and\n", lane.ID, st.Key)
	p("no one will answer a question about it: what the record below does not settle, you settle and say so in\n")
	p("your report.\n\n")
	p("Rendered from, at the lane's base (%s, %s):\n\n", lane.Branch, lane.BaseSHA)
	p("- the intent: %s, `%s`\n", st.Intent, src.intentPath)
	p("- the spec: %s, `%s`\n", st.Spec, src.specPath)
	p("- the conventions: `%s`, %s\n", ConventionsFile, src.conventionsFrom)
	p("- the decisions the intent cites: %d ADR(s), and %s\n\n",
		len(src.adrs), src.decisions.summary(st.Intent+" or "+st.Spec))

	p("## Your lane\n\n")
	p("- Build spec step %d, %q, and nothing else of the spec.\n", lane.SpecStep, lane.StepTitle)
	p("- Work only in the worktree `%s`.\n", lane.Worktree)
	p("- Commit on its branch, `%s`, cut from the default branch at `%s`. Never push, never switch\n", lane.Branch, lane.BaseSHA)
	p("  branch, and never commit anywhere else.\n\n")

	// The steps before the lane's (itd-2609212103565953, criterion 4): what the
	// spec's author ordered ahead of this step, and what landed each, so the
	// implementer builds on them rather than again.
	p("## The spec's steps before yours\n\n")
	renderEarlierSteps(&b, st, lane, src.steps)

	p("## What you hand back\n\n")
	p("Write these three files, then stop:\n\n")
	p("1. Your report, `%s`: what you built, what you did not, and what a reviewer should look at.\n", at(ReportFileName))
	p("   It carries no verdict: only the loop records a verdict, from the validators it runs after you.\n")
	p("2. The definition of done's output, `%s`: run the definition of done the conventions below\n", at(DoDFileName))
	p("   state, in your worktree, scoped to what you changed: its format and static checks, and the tests\n")
	p("   of the packages you changed. Do not run\n")
	p("   the repository's whole pre-push gate (its full preflight): the landing waits for that gate's\n")
	p("   own receipt before it pushes, so it runs once, there. Write the scoped run's whole output there,\n")
	p("   and name what you ran as the receipt's definition_of_done command.\n\n")
	p("%s", narrowTestText("   "))
	p("3. Your receipt, `%s`, in exactly this shape (strict JSON: any other field refuses it):\n\n", at(ReceiptFileName))
	p("```json\n")
	p("{\n")
	p("  \"schema_version\": %d,\n", ReceiptSchemaVersion)
	p("  \"run_id\": %q,\n", st.RunID)
	p("  \"lane\": %q,\n", lane.ID)
	p("  \"branch\": %q,\n", lane.Branch)
	p("  \"commits\": [\"<the full object name of every commit you made on the branch>\"],\n")
	p("  \"definition_of_done\": {\"command\": \"<what you ran>\", \"exit_code\": 0, \"output\": %q},\n", DoDFileName)
	p("  \"report\": %q,\n", ReportFileName)
	p("  \"model\": \"<the model id your harness reports; required: the landing's Assisted-by: trailer names it>\",\n")
	p("  \"resolves\": [{\"issue\": \"iss-<N>\", \"commit\": \"<the commit of yours that fixed it>\", \"note\": \"<the resolution>\",\n")
	p("                \"impact\": \"additive|breaking|fix|internal\", \"grounds\": \"pursued: <what is expected, and what would show it wrong>\"}]\n")
	p("}\n")
	p("```\n\n")
	p("`resolves` names each capture your lane fixed, or is left out when it fixed none. Do not resolve\n")
	p("a capture yourself: the landing runs `capture resolve` for each one named here, with its commit.\n\n")
	p("`output` and `report` are paths inside `%s`. The loop verifies the receipt before anything else\n", laneDir)
	p("runs: every commit exists on the branch past its base, the definition of done's output exists and\n")
	p("its exit code is 0, and the report exists. A receipt short of any of these is refused, naming what\n")
	p("is missing, and the lane waits for a corrected one.\n\n")

	// The outbound policy (itd-152): the harness stamps a session URL and an
	// attribution footer onto what an agent posts, outside the agent's own
	// output, so the prompt that starts the agent is where the rule has to be.
	// It is quoted from scanner.OutboundPolicy, the one value the scanner, the
	// lint rules and the commit gates quote, never restated here, and it is the
	// brief's own instruction: a managed repository's conventions need not
	// carry it.
	p("## Outward-facing text\n\n")
	p("A pull-request body, an issue, a comment, a commit message and a release note are public the moment\n")
	p("they exist. This holds whatever the conventions below say:\n\n")
	p("> %s\n\n", scanner.OutboundPolicy)

	p("%s", lostConnectionRule)

	p("%s", fenceQuoteNote)
	p("---\n\n## The intent: %s\n\n<!-- begin %s -->\n\n%s\n\n<!-- end %s -->\n\n", st.Intent, src.intentPath, fenceQuote(strings.TrimSpace(src.intentText)), src.intentPath)
	p("## The spec: %s\n\n<!-- begin %s -->\n\n%s\n\n<!-- end %s -->\n\n", st.Spec, src.specPath, fenceQuote(strings.TrimSpace(src.specText)), src.specPath)
	p("## The conventions: %s\n\n<!-- begin %s -->\n\n%s\n\n<!-- end %s -->\n\n", ConventionsFile, ConventionsFile, fenceQuote(src.conventions), ConventionsFile)

	p("## The decisions the intent cites\n\n")
	if len(src.adrs) == 0 {
		p("The intent cites no ADR.\n")
	}
	for _, a := range src.adrs {
		if a.Found {
			p("- %s — %s (`%s`): %s\n", a.ID, a.Title, a.Path, a.Status)
		} else {
			p("- %s — not found at the lane's base\n", a.ID)
		}
	}
	p("\n")
	src.decisions.render(&b, st.Intent+" or "+st.Spec)
	return b.Bytes()
}

// renderEarlierSteps writes the brief's steps section: the lane's step among
// the spec's, and each step before it with what landed it — the `landed:` the
// spec at the base records, and the lane of this run that built it.
func renderEarlierSteps(b *bytes.Buffer, st State, lane Lane, steps []spec.Step) {
	if len(steps) == 1 && steps[0].Implicit {
		fmt.Fprintf(b, "%s lists no steps, so this lane builds the whole spec: no step comes before it.\n\n", st.Spec)
		return
	}
	fmt.Fprintf(b, "This lane builds step %d of the %d %s lists", lane.SpecStep, len(steps), st.Spec)
	if lane.SpecStep <= 1 {
		fmt.Fprintf(b, ": no step comes before it.\n\n")
		return
	}
	fmt.Fprintf(b, ". The steps before it, and what landed each:\n\n")
	for _, s := range steps[:lane.SpecStep-1] {
		var what []string
		if s.Landed != "" {
			what = append(what, "landed: "+s.Landed+" (the spec at the lane's base)")
		}
		for _, l := range st.Lanes {
			if l.ID == lane.ID || l.SpecStep != s.Number {
				continue
			}
			built := "built by " + l.ID + " of this run"
			if l.Branch != "" {
				built += fmt.Sprintf(": branch `%s` at %s", l.Branch, l.HeadSHA)
			}
			if l.PR > 0 {
				built += fmt.Sprintf(", pull request #%d", l.PR)
			}
			what = append(what, built)
		}
		if len(what) == 0 {
			what = append(what, "not marked landed at the lane's base, and no lane of this run built it")
		}
		fmt.Fprintf(b, "%d. %q — %s\n", s.Number, s.Title, strings.Join(what, "; "))
	}
	b.WriteString("\n")
}

// relabel re-labels a refusal made for another stage as this stage's, so the
// caller is told the stage it asked for.
func relabel(err error, stage Stage) error {
	if r, ok := AsRefusal(err); ok {
		c := *r
		c.Stage = string(stage)
		return &c
	}
	return err
}

func quoteOrNone(s string) string {
	if s == "" {
		return "none"
	}
	return fmt.Sprintf("%q", s)
}

func shortSHA(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// fenceMarkerEscaper writes an HTML comment opener or closer inside quoted text
// with its second hyphen as the entity `&#45;` (`<!-&#45;`, `-&#45;>`): a
// markdown view still shows the text as written, and the raw text holds no
// marker, so no quote can close its `<!-- end -->` fence or open another.
var fenceMarkerEscaper = strings.NewReplacer("<!--", "<!-&#45;", "-->", "-&#45;>")

// fenceQuote is text quoted between a brief's `<!-- begin/end -->` markers,
// with every comment marker in it escaped (fenceMarkerEscaper). Every quote a
// brief fences goes through it: the intent, the spec, the issue, its remedy
// and the conventions.
func fenceQuote(s string) string { return fenceMarkerEscaper.Replace(s) }

// fenceQuoteNote tells a brief's reader the one substitution fenceQuote makes.
const fenceQuoteNote = "The records below are quoted as the lane's base holds them, save one substitution: an HTML\n" +
	"comment opener or closer inside a quote has its second hyphen written `&#45;`, so no quote can end\n" +
	"its fence early.\n\n"
