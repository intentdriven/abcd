package intent

// keptcite.go is the rework a kept decision leaves on a plan
// (iss-2612162232239900). The person's review answers a held decision keep
// when the earlier rule it would have changed is to stand; an intent or a spec
// whose text still cites that decision as in force was planned on the change
// and owes rework. Until it is reworked, `abcd intent ready` reports the intent
// not ready and the build refuses to start it, an auto-plan of a draft
// included, all through keptRow, the one statement of the check.
//
// A citation is reconciled when the record writes the kept decision's id
// followed by the marker " (kept)" (dcn-2612170000000000 (kept)), or no longer
// names it at all. The marker is the record's own text saying the decision is
// not in force, so a reader of the plan sees it where the decision is named,
// and the check is a plain reading of the text: every other mention of the id
// is a citation of the decision as in force.

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/core/frontmatter"
	"github.com/intentdriven/abcd/internal/core/mdrecord"
	"github.com/intentdriven/abcd/internal/core/spec"
)

// StartCheckKeptDecisions names the check that refuses a plan still citing a
// kept decision as in force; CheckKeptDecisions is the same row as
// `abcd intent ready` reports it.
const (
	StartCheckKeptDecisions = "kept_decisions"
	CheckKeptDecisions      = StartCheckKeptDecisions
)

// KeptMarker is what follows a kept decision's id in a record that has
// reconciled it.
const KeptMarker = " (kept)"

// KeptCitation is one kept decision a record still cites as in force: the
// decision, the record that cites it (an intent or a spec), the intent whose
// readiness it holds, and where in the record the citations sit — the
// criteria by their number in `## Acceptance Criteria`, and every other
// section by its heading ("## Decisions").
type KeptCitation struct {
	Decision string   `json:"decision"`
	Record   string   `json:"record"`
	Intent   string   `json:"intent"`
	Criteria []int    `json:"criteria,omitempty"`
	Sections []string `json:"sections,omitempty"`
}

// Where is the citation's places in one phrase: "criteria 3 and 18,
// ## Decisions".
func (k KeptCitation) Where() string {
	var parts []string
	switch len(k.Criteria) {
	case 0:
	case 1:
		parts = append(parts, "criterion "+strconv.Itoa(k.Criteria[0]))
	default:
		nums := make([]string, len(k.Criteria))
		for i, n := range k.Criteria {
			nums[i] = strconv.Itoa(n)
		}
		parts = append(parts, "criteria "+strings.Join(nums[:len(nums)-1], ", ")+" and "+nums[len(nums)-1])
	}
	parts = append(parts, k.Sections...)
	return strings.Join(parts, ", ")
}

// inForce reports where content's body still cites id as in force: each
// mention of the id, read whole, that the marker does not follow. A mention
// inside `## Acceptance Criteria` is placed by the criterion it sits in, any
// other by the heading of its section ("" before the first heading reads as
// "the opening text"). The frontmatter is not read: the rule is the body's.
func inForce(content, id string) (criteria []int, sections []string) {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	first := 0
	if end := frontmatter.Close(lines); end >= 0 {
		first = end + 1
	}
	acStart, acEnd, acOK := mdrecord.SectionLineRange(lines, acHeadingRe)
	heading, criterion := "", 0
	for i := first; i < len(lines); i++ {
		ln := lines[i]
		if strings.HasPrefix(ln, "## ") {
			heading = strings.TrimSpace(strings.TrimPrefix(ln, "## "))
		}
		inAC := acOK && i >= acStart && i < acEnd
		if inAC && mdrecord.IsTopLevelBullet(ln) {
			criterion++
		}
		if !citesInForce(ln, id) {
			continue
		}
		switch {
		case inAC && criterion > 0:
			if !slices.Contains(criteria, criterion) {
				criteria = append(criteria, criterion)
			}
		default:
			name := "the opening text"
			if heading != "" {
				name = "## " + heading
			}
			if !slices.Contains(sections, name) {
				sections = append(sections, name)
			}
		}
	}
	return criteria, sections
}

// citesInForce reports whether line names id, read whole, anywhere the marker
// does not follow it.
func citesInForce(line, id string) bool {
	for from := 0; ; {
		i := strings.Index(line[from:], id)
		if i < 0 {
			return false
		}
		end := from + i + len(id)
		whole := end == len(line) || line[end] < '0' || line[end] > '9'
		if whole && !strings.HasPrefix(line[end:], KeptMarker) {
			return true
		}
		from = end
	}
}

// keptCitations is every kept decision record's content cites as in force,
// for the record named record whose readiness belongs to intentID.
func keptCitations(repoRoot, record, intentID, content string) ([]KeptCitation, error) {
	kept, err := decisions.Kept(repoRoot, decisions.Cited(content))
	if err != nil {
		return nil, err
	}
	var out []KeptCitation
	for _, d := range kept {
		crit, secs := inForce(content, d.ID)
		if len(crit) == 0 && len(secs) == 0 {
			continue
		}
		out = append(out, KeptCitation{Decision: d.ID, Record: record, Intent: intentID, Criteria: crit, Sections: secs})
	}
	return out, nil
}

// keptRow judges an intent's record and its open spec against the kept
// decisions: it passes when neither cites one as in force, and otherwise names
// each kept decision and where it is cited. specID is "" when the intent has
// no open spec.
func keptRow(repoRoot, intentID, content, specID, specContent string) (StartRow, error) {
	row := StartRow{Name: StartCheckKeptDecisions}
	cites, err := keptCitations(repoRoot, intentID, intentID, content)
	if err != nil {
		return row, err
	}
	if specID != "" {
		more, err := keptCitations(repoRoot, specID, intentID, specContent)
		if err != nil {
			return row, err
		}
		cites = append(cites, more...)
	}
	if len(cites) == 0 {
		row.OK = true
		row.Detail = "no kept decision is cited as in force"
		return row, nil
	}
	parts := make([]string, len(cites))
	for i, c := range cites {
		parts[i] = c.Decision + " (" + c.Record + ": " + c.Where() + ")"
	}
	row.Detail = fmt.Sprintf("%s still relies on %d kept decision(s), each an earlier rule the person kept: %s", intentID, len(cites), strings.Join(parts, "; "))
	row.Remedy = "rework the plan as planning does: narrow or strike each criterion that relied on the kept decision and drop the amending ADR it owed, put the changed criteria to the product thinker as a planning question, then write each remaining mention as `<dcn-id>" + KeptMarker + "`, and run `abcd intent ready " + intentID + "`"
	return row, nil
}

// keptCheck is keptRow as a readiness check, exempting the buckets that are
// never built, as openQuestionsCheck does.
func keptCheck(repoRoot string, store spec.Store, r ReadyResult, content string) (ReadyCheck, error) {
	c := ReadyCheck{Name: CheckKeptDecisions}
	switch r.Bucket {
	case BucketShipped, BucketSuperseded, BucketDisciplines:
		c.OK = true
		c.Detail = "not applicable — a " + r.Bucket + " record is never built"
		return c, nil
	}
	sp, specContent, err := linkedSpecContent(repoRoot, store, r)
	if err != nil {
		return c, err
	}
	row, err := keptRow(repoRoot, r.IntentID, content, sp.ID, specContent)
	if err != nil {
		return c, err
	}
	c.OK, c.Detail, c.Remedy = row.OK, row.Detail, row.Remedy
	return c, nil
}

// KeptCitationsOf is every record still to be built — a draft or planned
// intent, an open spec — that cites one of ids as in force, ids being kept
// decisions. It is what the review names once a decision is kept: the plans
// that need rework, and the intent whose readiness to run for each. It writes
// nothing.
func KeptCitationsOf(repoRoot string, ids []string) ([]KeptCitation, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	corpus, err := Load(repoRoot)
	if err != nil {
		return nil, err
	}
	store, err := spec.Load(repoRoot)
	if err != nil {
		return nil, err
	}
	var out []KeptCitation
	place := func(record, intentID, rel string) error {
		data, err := readRepoFile(filepath.Join(repoRoot, filepath.FromSlash(rel)), rel)
		if err != nil {
			return err
		}
		content := string(data)
		for _, id := range ids {
			crit, secs := inForce(content, id)
			if len(crit) > 0 || len(secs) > 0 {
				out = append(out, KeptCitation{Decision: id, Record: record, Intent: intentID, Criteria: crit, Sections: secs})
			}
		}
		return nil
	}
	for _, it := range corpus.Intents {
		if it.Bucket != BucketDrafts && it.Bucket != BucketPlanned {
			continue
		}
		if err := place(it.ID, it.ID, it.Path); err != nil {
			return nil, err
		}
	}
	for _, sp := range store.Specs {
		if sp.Status == spec.StatusClosed {
			continue
		}
		if err := place(sp.ID, sp.Intent, sp.Path); err != nil {
			return nil, err
		}
	}
	return out, nil
}
