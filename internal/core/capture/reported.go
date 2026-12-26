package capture

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/forgerepo"
	"github.com/intentdriven/abcd/internal/core/grounds"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/mdrecord"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// reported.go writes the `reported_in` field (itd-2612251109551385): the address
// of the outside report an issue came from, and the sentence that says its fix
// acknowledges the reporter. Capture writes it on a new issue and `abcd capture
// reported` adds one to an open issue. An address is written only from its
// checked parts and only where it lies in the repository origin names, and no
// refusal holds the value given: it may be a name or a mail address.

// groundsHeadingRe matches the record body's Grounds heading at any depth.
var groundsHeadingRe = regexp.MustCompile(`^#{1,6}\s+` + grounds.Heading + `\s*$`)

// errOriginUnread is the refusal where git gives no usable answer to where
// origin is, so the address cannot be checked against it. It is not the
// refusal for a checkout with no origin, which would then be untrue.
var errOriginUnread = errors.New("so the address could not be checked against it; run the command again once `git remote get-url origin` answers")

// originAskTimeout bounds asking git where origin is: a hook can reach a
// capture, and a hook runs on the host's clock. A test shortens it.
var originAskTimeout = 30 * time.Second

// originURL is the URL of the remote origin in repoRoot, "" where git answers
// that there is none.
func originURL(repoRoot string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), originAskTimeout)
	defer cancel()
	origin, err := gitutil.OriginURL(ctx, repoRoot)
	if err != nil {
		return "", fmt.Errorf("%w, %w", err, errOriginUnread)
	}
	return origin, nil
}

// refuseReport is the refusal of a write over a report address, naming the
// rule and never the value.
func refuseReport(rule error) error {
	return refused(fmt.Errorf("capture: the report address is refused: %w; nothing written", rule))
}

// carriedReports is the addresses of a validated record's reported_in that a
// promotion gives the intent: those in the repository origin names, written
// from their checked parts. Any other counts as none, as every one does where
// there is no origin. Where an address cannot be compared, because git gives no
// answer or origin's host is an ssh alias, the promotion is refused as a write
// is.
func carriedReports(repoRoot string, fm map[string]any) ([]string, error) {
	held := asStrList(fm[issueschema.ReportedInKey])
	if len(held) == 0 {
		return nil, nil
	}
	origin, unread := originURL(repoRoot)
	if unread != nil {
		return nil, refuseReport(unread)
	}
	here, err := forgerepo.ReportsHere(held, origin)
	if err != nil {
		return nil, refuseReport(err)
	}
	return here, nil
}

// reportsForWrite judges each address given at a write and returns them written
// from their checked parts, each once. The first refused address refuses them
// all, naming the rule it fails.
func reportsForWrite(repoRoot string, given []string) ([]string, error) {
	if len(given) == 0 {
		return nil, nil
	}
	origin, unread := originURL(repoRoot)
	var out []string
	for _, a := range given {
		checked, err := forgerepo.ReportHere(strings.TrimSpace(a), origin)
		// A rule on the text is named as ever; only the comparison with origin
		// needs git's answer.
		if unread != nil && errors.Is(err, forgerepo.ErrReportNoOrigin) {
			err = unread
		}
		if err != nil {
			return nil, refuseReport(err)
		}
		out = forgerepo.JoinReports(out, checked)
	}
	if len(out) > forgerepo.MaxReports {
		return nil, refuseReport(forgerepo.ErrReportTooMany)
	}
	return out, nil
}

// withReporterSentence adds issueschema.ReporterSentence to a record body that
// lacks it, as its last paragraph, ahead of the `## Grounds` section where the
// body carries one: that section holds grounds entries and nothing else.
func withReporterSentence(body string) string {
	if issueschema.HasReporterSentence(body) {
		return body
	}
	lines := strings.Split(body, "\n")
	at := len(lines)
	if start, _, ok := mdrecord.SectionLineRangeIn(lines, mdrecord.Mask(lines), groundsHeadingRe); ok {
		at = start - 1
	}
	head := strings.TrimRight(strings.Join(lines[:at], "\n"), "\n")
	if head != "" {
		head += "\n\n"
	}
	tail := strings.Join(lines[at:], "\n")
	if tail == "" {
		return head + issueschema.ReporterSentence + "\n"
	}
	return head + issueschema.ReporterSentence + "\n\n" + tail
}

// ReportRequest adds the address of an outside report to one open record.
type ReportRequest struct {
	RepoRoot   string
	IssuesRoot string
	ID         string
	Address    string
}

// ReportResult reports the addresses the record now holds. AlreadyThere is true
// when it held the address already, so nothing was written.
type ReportResult struct {
	ID           string   `json:"id"`
	Path         string   `json:"path"`
	Status       State    `json:"status"`
	ReportedIn   []string `json:"reported_in"`
	AlreadyThere bool     `json:"already_there,omitempty"`
}

// AddReport adds an address to the `reported_in` of an open record. It refuses,
// with nothing written, a malformed id, an address that fails the rule or names
// another repository, and a record that is not open. An address the record
// already holds is a no-op.
func AddReport(req ReportRequest) (ReportResult, error) {
	repoRoot, issuesRoot, err := resolveRoots(req.RepoRoot, req.IssuesRoot)
	if err != nil {
		return ReportResult{}, err
	}
	// The id is not echoed: the two arguments swapped put an address, or a
	// name, where the id stands.
	if !reIssID.MatchString(req.ID) {
		return ReportResult{}, refused(fmt.Errorf("reported: the first argument is not an iss-N identifier (not repeated here); nothing written"))
	}
	added, err := reportsForWrite(repoRoot, []string{req.Address})
	if err != nil {
		return ReportResult{}, err
	}
	if err := requireHeld(issuesRoot, req.ID); err != nil {
		return ReportResult{}, err
	}
	if err := mutationPreamble(repoRoot, issuesRoot); err != nil {
		return ReportResult{}, err
	}

	var result ReportResult
	err = withLedgerLock(repoRoot, issuesRoot, func() error {
		src, status, err := findIssue(issuesRoot, req.ID)
		if err != nil {
			return err
		}
		if status != StateOpen {
			return fmt.Errorf("%w: %s is not open (it is in %s) — a report address is added to an open issue; nothing written",
				ErrTransitionConflict, req.ID, status)
		}
		content, checksum, err := readWithChecksum(src)
		if err != nil {
			return err
		}
		fm, body, err := parseFrontmatterAndBody(content)
		if err != nil {
			return err
		}
		if err := validateStrict(fm); err != nil {
			return err
		}
		have := asStrList(fm[issueschema.ReportedInKey])
		list := forgerepo.JoinReports(have, added...)
		rel := fsutil.RepoRel(repoRoot, src)
		if len(list) == len(have) {
			result = ReportResult{ID: req.ID, Path: rel, Status: StateOpen, ReportedIn: have, AlreadyThere: true}
			return nil
		}
		if len(list) > forgerepo.MaxReports {
			return refuseReport(forgerepo.ErrReportTooMany)
		}
		newContent, err := setListField(content, issueschema.ReportedInKey, list)
		if err != nil {
			return err
		}
		// The body is what follows the frontmatter, byte for byte, so it is
		// rewritten only where the sentence is missing.
		if !issueschema.HasReporterSentence(body) {
			newContent = strings.TrimSuffix(newContent, body) + withReporterSentence(body)
		}
		newFM, _, err := parseFrontmatterAndBody(newContent)
		if err != nil {
			return err
		}
		if err := validateStrict(newFM); err != nil {
			return err
		}
		if err := validateInvariants(newFM, StateOpen, src); err != nil {
			return err
		}
		if err := refuseUnrenderableBody(rel, newContent); err != nil {
			return err
		}
		_, current, err := readWithChecksum(src)
		if err != nil {
			return err
		}
		if current != checksum {
			return fmt.Errorf("%w: %s changed since it was read", ErrChecksumMismatch, src)
		}
		if err := writeLedgerFile(repoRoot, issuesRoot, src, []byte(newContent)); err != nil {
			return err
		}
		result = ReportResult{ID: req.ID, Path: rel, Status: StateOpen, ReportedIn: list}
		return nil
	})
	if err != nil {
		return ReportResult{}, err
	}
	return result, nil
}
