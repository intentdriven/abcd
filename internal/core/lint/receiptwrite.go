package lint

// receiptwrite.go — the receipt writer (iss-2612130843500460):
// `abcd launch receipts write`.
//
// A release's semantic receipts were assembled by hand at every cut: the VSA
// fields, the manifest hash computed with shasum, the policy's prompt hash,
// each finding with its disposition, and carriedFrom when the roll was made
// again; in the v0.19.0 cut they were rebuilt by hand after each re-roll, and
// `launch receipts` only checked them afterwards. The writer composes them
// from what only the cut can supply — each reviewer's return, the commit the
// reviewers read and the commits after it whose changes they read again — and
// computes the rest with the functions the gate judges with: the manifest
// hash is hashManifest over the manifest HEAD carries, the tier is held to
// requiredReleaseTier, each finding to the gate's deferral check, and the
// reads a carriedFrom spans to gateReads. A written receipt is then judged by
// checkReceiptGate itself, and one the gate would refuse is taken back out,
// so the writer never leaves a receipt the gate refuses.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// ReceiptReturnSchemaVersion is the version of the reviewer's return the
// writer reads.
const ReceiptReturnSchemaVersion = 1

// MaxReceiptReturnBytes caps one reviewer's return. A return is a list of
// findings; a larger one is refused rather than read.
const MaxReceiptReturnBytes = 1 << 20

// Bounds on what one return may carry.
const (
	maxReturnFindings   = 2000
	maxReturnWordBytes  = 64
	maxReturnWhereBytes = 1024
	maxReturnTextBytes  = 8 << 10
	maxProvenanceBytes  = 16 << 10
	// maxCoverageCommits bounds the commits between the commit the reviewers
	// read and HEAD that the writer reads one by one.
	maxCoverageCommits = 500
)

// noPinnedPromptHash is the policy's promptHash for a gate whose prompt no
// manifest pins: a host-run review whose prompt is the agent the host runs.
const noPinnedPromptHash = "sha256:host-run-agent-harness-review-no-pinned-prompt"

// returnWordRe is an id, a category or a severity: one word.
var returnWordRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ReceiptReturn is one reviewer's return, as the cut hands it to the writer:
// the judge that ran, the depth it ran at, and each finding with the
// disposition the cut gave it.
type ReceiptReturn struct {
	SchemaVersion int `json:"schema_version"`
	// JudgeModel is the pinned model snapshot (or snapshots, joined by +)
	// that produced the review.
	JudgeModel string `json:"judge_model"`
	// Tier is the depth the review ran at: full or shallow.
	Tier string `json:"tier"`
	// Provenance says how the review ran, in a sentence or two; it becomes
	// the receipt's _reviewProvenance.
	Provenance string `json:"provenance,omitempty"`
	// Checkers is how many checkers the review expected and how many
	// returned, when the review counts them; the two must be equal.
	Checkers *CheckerCount `json:"checkers,omitempty"`
	// Findings is every finding the review raised, [] when it raised none.
	Findings []ReturnFinding `json:"findings"`
}

// CheckerCount is a review's coverage: the brief and surface cross-check's
// result carries it.
type CheckerCount struct {
	Expected int `json:"expected"`
	Returned int `json:"returned"`
}

// ReturnFinding is one finding of a return.
type ReturnFinding struct {
	ID       string `json:"id,omitempty"`
	Category string `json:"category"`
	Severity string `json:"severity,omitempty"`
	Where    string `json:"where"`
	Summary  string `json:"summary"`
	// Disposition is fixed, invalid or deferred; a deferred finding names
	// its own open issue record in Record.
	Disposition string `json:"disposition"`
	Record      string `json:"record,omitempty"`
	Note        string `json:"note,omitempty"`
}

// ReceiptReturnType is the Go type a return decodes into.
var ReceiptReturnType = reflect.TypeOf(ReceiptReturn{})

// ReceiptReturnExample is one return that passes CheckReceiptReturn.
const ReceiptReturnExample = `{
  "schema_version": 1,
  "judge_model": "claude-opus-4-8",
  "tier": "full",
  "provenance": "Host-run review of the roll, full tier, in one pass.",
  "findings": [
    {"id": "dc-001", "category": "false-claim", "severity": "minor", "where": "docs/guide.md:12", "summary": "The page said the flag is optional; the verb refuses without it.", "disposition": "fixed", "note": "fixed before the roll"}
  ]
}`

// CheckReceiptReturn parses and validates a return without a repository: its
// shape, its bounds, a pinned judge, a known tier and each finding's
// disposition vocabulary. The ledger and the tier a release needs are judged
// when the receipts are planned.
func CheckReceiptReturn(raw []byte) error {
	_, err := decodeReceiptReturn(raw)
	return err
}

// decodeReceiptReturn is the strict read of one return: one JSON document
// within MaxReceiptReturnBytes, valid UTF-8, no repeated or unknown key, and
// every value within its bounds.
func decodeReceiptReturn(raw []byte) (ReceiptReturn, error) {
	var r ReceiptReturn
	if len(raw) > MaxReceiptReturnBytes {
		return r, fmt.Errorf("the return is %d bytes, past the %d a return may carry", len(raw), MaxReceiptReturnBytes)
	}
	if !utf8.Valid(raw) {
		return r, errors.New("the return is not valid UTF-8")
	}
	if err := jsonstrict.Decode(raw, &r); err != nil {
		return r, fmt.Errorf("the return is not one strict JSON document: %s", clipText(err.Error()))
	}
	if r.SchemaVersion != ReceiptReturnSchemaVersion {
		return r, fmt.Errorf("schema_version is %d; this binary reads %d", r.SchemaVersion, ReceiptReturnSchemaVersion)
	}
	if strings.TrimSpace(r.JudgeModel) == "" {
		return r, errors.New("judge_model is empty; a receipt names the pinned judge that produced it")
	}
	if err := returnText("judge_model", r.JudgeModel, maxReturnWordBytes*4); err != nil {
		return r, err
	}
	if why := FloatingJudgeModel(r.JudgeModel); why != "" {
		return r, fmt.Errorf("judge_model %q is %s, not a pinned snapshot; a floating judge is not auditable", r.JudgeModel, why)
	}
	if r.Tier != releaseTierFull && r.Tier != releaseTierShallow {
		return r, fmt.Errorf("tier %s is not %s or %s", quoteClipped(r.Tier), releaseTierFull, releaseTierShallow)
	}
	if err := returnText("provenance", r.Provenance, maxProvenanceBytes); err != nil {
		return r, err
	}
	if c := r.Checkers; c != nil && (c.Expected < 1 || c.Returned != c.Expected) {
		return r, fmt.Errorf("checkers expected %d and returned %d; a review whose checkers did not all return is not complete", c.Expected, c.Returned)
	}
	if r.Findings == nil {
		return r, errors.New(`findings is missing; a review that raised nothing returns "findings": []`)
	}
	if len(r.Findings) > maxReturnFindings {
		return r, fmt.Errorf("the return carries %d findings, past the %d one return may carry", len(r.Findings), maxReturnFindings)
	}
	for i, f := range r.Findings {
		if err := checkReturnFinding(f); err != nil {
			return r, fmt.Errorf("findings[%d]: %w", i, err)
		}
	}
	return r, nil
}

// checkReturnFinding validates one finding's fields and its disposition's
// shape; whether a deferred record is open is the ledger's to say.
func checkReturnFinding(f ReturnFinding) error {
	words := []struct {
		name, v  string
		required bool
	}{{"id", f.ID, false}, {"category", f.Category, true}, {"severity", f.Severity, false}}
	for _, w := range words {
		if w.v == "" && !w.required {
			continue
		}
		if len(w.v) > maxReturnWordBytes || !returnWordRe.MatchString(w.v) {
			return fmt.Errorf("%s %s is not one word of letters, digits, '.', '_' or '-' within %d bytes", w.name, quoteClipped(w.v), maxReturnWordBytes)
		}
	}
	if strings.TrimSpace(f.Where) == "" || strings.TrimSpace(f.Summary) == "" {
		return errors.New("where and summary are both required")
	}
	if err := returnText("where", f.Where, maxReturnWhereBytes); err != nil {
		return err
	}
	if err := returnText("summary", f.Summary, maxReturnTextBytes); err != nil {
		return err
	}
	if err := returnText("note", f.Note, maxReturnTextBytes); err != nil {
		return err
	}
	switch f.Disposition {
	case dispositionFixed, dispositionInvalid:
		if f.Record != "" {
			return fmt.Errorf("is %s but names record %s; only a deferred finding names a record", f.Disposition, quoteClipped(f.Record))
		}
	case dispositionDeferred:
		if !deferredRecordRe.MatchString(f.Record) {
			return fmt.Errorf("is deferred, and record %s is not an issue id iss-<digits>; a deferred finding names its own open issue record", quoteClipped(f.Record))
		}
	default:
		return fmt.Errorf("disposition %s is not fixed, invalid or deferred", quoteClipped(f.Disposition))
	}
	return nil
}

// maxEchoBytes bounds how much of an untrusted value a refusal quotes.
const maxEchoBytes = maxReturnWordBytes

// quoteClipped quotes v for a refusal, cut to maxEchoBytes on a rune
// boundary with "..." after it, so a value of any length echoes short.
func quoteClipped(v string) string {
	if len(v) <= maxEchoBytes {
		return strconv.Quote(v)
	}
	cut := maxEchoBytes
	for cut > 0 && !utf8.RuneStart(v[cut]) {
		cut--
	}
	return strconv.Quote(v[:cut]) + "..."
}

// maxDecodeErrorBytes bounds the strict decode's refusal, which quotes the
// return's own key names: a key of any length echoes short.
const maxDecodeErrorBytes = 160

// clipText cuts v to maxDecodeErrorBytes on a rune boundary with "..." after
// it.
func clipText(v string) string {
	if len(v) <= maxDecodeErrorBytes {
		return v
	}
	cut := maxDecodeErrorBytes
	for cut > 0 && !utf8.RuneStart(v[cut]) {
		cut--
	}
	return v[:cut] + "..."
}

// returnText refuses a text field past max bytes or carrying a control
// character, a line or paragraph separator, or an invisible rune
// (invisibleRune): a receipt line is one line, read in a terminal and a
// review, and reads as its bytes.
func returnText(name, v string, max int) error {
	if len(v) > max {
		return fmt.Errorf("%s is %d bytes, past the %d it may carry", name, len(v), max)
	}
	for _, r := range v {
		if r < 0x20 || (r >= 0x7f && r < 0xa0) || r == '\u2028' || r == '\u2029' || invisibleRune(r) {
			return fmt.Errorf("%s carries the control or invisible character %U; write it on one line of plain text", name, r)
		}
	}
	return nil
}

// invisibleRune reports a rune that draws nothing or changes how its
// neighbours draw: the bidirectional and zero-width runes termsafe.IsHidden
// lists, every format control (Cf), the variation selectors, every other
// default-ignorable code point by its Unicode property (U+2065, the Hangul
// fillers, the Khmer inherent vowels, U+FFF0-U+FFF8 and the unassigned runs
// of the tag block), the tag and selector block U+E0000-U+E0FFF whole, the
// braille blank, which has width but no ink, and the object replacement
// character. termsafe.IsHidden has other callers and misses the rest of this
// set, and the predicate of the same name in landing is narrower; both wait
// on iss-2612131448014738.
func invisibleRune(r rune) bool {
	switch {
	case termsafe.IsHidden(r),
		unicode.Is(unicode.Cf, r),
		unicode.Is(unicode.Variation_Selector, r),
		unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r),
		r >= '\U000E0000' && r <= '\U000E0FFF':
		return true
	}
	switch r {
	case '\u2800', '\uFFFC':
		return true
	}
	return false
}

// releaseGatePromptHash is the release-gate manifest's promptHash definition:
// sha256 over the prompt's context and its two direction templates joined by
// blank lines, before any fill. TestReleaseGateManifestIsCurrent holds the
// committed promptHash to it, and the writer computes a receipt's with it.
func releaseGatePromptHash(context, directionA, directionB string) string {
	sum := sha256.Sum256([]byte(context + "\n\n" + directionA + "\n\n" + directionB))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// ReceiptWriteRequest is what the cut supplies.
type ReceiptWriteRequest struct {
	// Returns maps each required gate to its reviewer's return, raw.
	Returns map[string][]byte
	// Read is the full sha of the commit the reviewers read; "" is HEAD.
	Read string
	// Fixes are the commits after Read whose changes the reviewers read
	// again: the fixes their findings asked for, and the roll once the
	// changelog review has read what it wrote. Each is a full sha, which
	// every gate written takes, or <gate>=<sha>, which that gate alone takes
	// (dcn-2612131359386557).
	Fixes []string
	// Now is the receipts' timeVerified.
	Now time.Time
}

// PlannedReceipt is one receipt the writer composes.
type PlannedReceipt struct {
	Gate       string         `json:"gate"`
	Path       string         `json:"path"`
	Findings   int            `json:"findings"`
	Categories map[string]int `json:"categories"`
	Content    []byte         `json:"-"`
}

// ReceiptWrite is the writer's plan and, once written, its outcome.
type ReceiptWrite struct {
	Gate ReleaseGate `json:"release_gate"`
	// Commit is HEAD, the roll every receipt names.
	Commit string `json:"commit"`
	// Version is the release CHANGELOG.md names at Commit.
	Version string `json:"version"`
	// CarriedFrom is the commit the reviewers read, when it is not Commit.
	CarriedFrom string `json:"carried_from,omitempty"`
	// Fixes is each written gate's fix commits, the ones its receipt names.
	Fixes        map[string][]string `json:"fixes,omitempty"`
	ManifestHash string              `json:"manifest_hash,omitempty"`
	Receipts     []PlannedReceipt    `json:"receipts"`
	// Problems is every reason the gate would refuse the receipts, or the
	// writer refuses to write them; nothing is written while it is non-empty.
	Problems []ReceiptProblem `json:"problems"`
	// Written reports that every receipt was written and the gate admits it.
	Written bool `json:"written"`
}

// receiptOut is the receipt the writer writes, in the order a reader meets
// its fields. Every field the gate reads is the gate's own name for it.
type receiptOut struct {
	Subject struct {
		Digest struct {
			GitCommit string `json:"gitCommit"`
		} `json:"digest"`
	} `json:"subject"`
	Verifier struct {
		ID string `json:"id"`
	} `json:"verifier"`
	TimeVerified       string `json:"timeVerified"`
	VerificationResult string `json:"verificationResult"`
	JudgeModel         string `json:"judgeModel"`
	Tier               string `json:"tier"`
	ManifestHash       string `json:"manifestHash,omitempty"`
	// Checkers is absent from a receipt whose return gave no counts.
	Checkers *CheckerCount `json:"checkers,omitempty"`
	Policy   struct {
		Detector     string `json:"detector"`
		Version      string `json:"version"`
		PromptHash   string `json:"promptHash"`
		BriefVersion string `json:"briefVersion"`
	} `json:"policy"`
	CarriedFrom      string          `json:"carriedFrom,omitempty"`
	FixCommits       []string        `json:"fixCommits,omitempty"`
	Categories       map[string]int  `json:"categories"`
	Failing          []ReturnFinding `json:"failing"`
	ReviewProvenance string          `json:"_reviewProvenance,omitempty"`
	WrittenBy        string          `json:"writtenBy"`
}

// receiptWrittenBy is the receipt's writtenBy: the verb that composed it.
const receiptWrittenBy = "abcd launch receipts write"

// PlanReceiptWrite composes the receipts for HEAD from req, writing nothing.
// cutOutputs names the paths the release cut writes (release.CutOutputsAt),
// which the cross-check does not read.
//
// It returns an error, composing nothing, when the input is malformed or does
// not answer the release workflow's gates one for one, when HEAD is not an
// untagged roll, when Read or a fix is not a full sha on HEAD's first-parent
// line, or when the repository cannot be read. Everything the gate would
// refuse is a Problem.
func PlanReceiptWrite(root string, req ReceiptWriteRequest, cutOutputs CutOutputsAt) (ReceiptWrite, error) {
	w := ReceiptWrite{Receipts: []PlannedReceipt{}, Problems: []ReceiptProblem{}}
	head, err := gitutil.RunCappedAsStored(root, maxGitAnswerBytes, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return w, fmt.Errorf("reading HEAD: %w", err)
	}
	w.Commit = head
	gate, err := readReleaseGateAt(root, head)
	if err != nil {
		return w, err
	}
	w.Gate = gate
	if !gate.Armed {
		return w, fmt.Errorf("%s at HEAD arms no semantic gate, so no receipt is required and none is written", gate.Workflow)
	}
	if err := matchReturns(gate.Gates, req.Returns); err != nil {
		return w, err
	}
	returns := map[string]ReceiptReturn{}
	for _, g := range gate.Gates {
		if _, ok := req.Returns[g]; !ok {
			continue
		}
		r, err := decodeReceiptReturn(req.Returns[g])
		if err != nil {
			return w, fmt.Errorf("the return for %s: %w", g, err)
		}
		returns[g] = r
	}

	version, tagged, err := VersionTagged(root, head)
	if err != nil {
		return w, err
	}
	w.Version = version
	if tagged {
		return w, fmt.Errorf("HEAD is no roll: v%s, the newest release CHANGELOG.md names, is already tagged; the receipts are written for the roll of the release being cut", version)
	}

	read := req.Read
	if read == "" {
		read = head
	}
	if !receiptShaRe.MatchString(read) {
		return w, fmt.Errorf("--read %q is not a full commit sha", read)
	}
	var written []string
	for _, g := range gate.Gates {
		if _, ok := returns[g]; ok {
			written = append(written, g)
		}
	}
	fixes, err := fixesByGate(req.Fixes, written)
	if err != nil {
		return w, err
	}
	if read != head {
		w.CarriedFrom = read
		w.Fixes = fixes
	} else if len(req.Fixes) > 0 {
		return w, errors.New("--fix names a commit after the one the reviewers read, and they read HEAD; name the commit they read with --read")
	}

	manifest, inEra, err := committedBlob(root, head, releaseGateManifestPath, maxReceiptBytes)
	if err != nil {
		return w, err
	}
	closed := false
	crossPrompt := noPinnedPromptHash
	if inEra {
		w.ManifestHash = hashManifest(manifest)
		v, err := manifestSchemaVersion(manifest)
		if err != nil {
			return w, fmt.Errorf("reading the schemaVersion of %s at HEAD: %w", releaseGateManifestPath, err)
		}
		closed = v >= closedDispositionsSchemaVersion
		if crossPrompt, err = manifestPromptHash(manifest); err != nil {
			return w, err
		}
	}

	if w.CarriedFrom != "" {
		var outputs []string
		if cutOutputs != nil {
			if outputs, err = cutOutputs(head); err != nil {
				return w, err
			}
		}
		// Only the gates written are held to the commits since the read
		// one: a gate given no return keeps a receipt this run never wrote.
		problems, err := unreadSinceReview(root, read, head, w.Fixes, written, outputs)
		if err != nil {
			return w, err
		}
		w.Problems = append(w.Problems, problems...)
	}

	r, err := os.OpenRoot(root)
	if err != nil {
		return w, err
	}
	defer r.Close()
	required := ""
	if inEra {
		required = requiredReleaseTier(root)
	}
	deferrals := newDeferralCheck(root, r, recordid.IssuesRelDir, nil)
	for _, g := range gate.Gates {
		if !receiptGateRe.MatchString(g) {
			return w, fmt.Errorf("the required gate name %q is not a safe path component", g)
		}
		ret, given := returns[g]
		rel := reviewsSubdir + "/" + head + "/" + g + ".json"
		_, statErr := r.Lstat(rel)
		if statErr != nil && !os.IsNotExist(statErr) {
			return w, fmt.Errorf("reading %s: %s", rel, bareCause(statErr))
		}
		if !given {
			// A gate with no return keeps the receipt that already names
			// HEAD, a carried one; with none, the release gate would refuse.
			if statErr != nil {
				w.Problems = append(w.Problems, ReceiptProblem{Gate: g, Path: rel,
					Message: "no return for " + g + ", and no receipt names HEAD for it; give its reviewer's return with --return-json " + g + "=<file>"})
			}
			continue
		}
		if statErr == nil {
			w.Problems = append(w.Problems, ReceiptProblem{Gate: g, Path: rel,
				Message: "a receipt already names HEAD at " + rel + ", and the writer never replaces one; remove it if it is yours and uncommitted, then write again"})
		}
		if inEra && !tierSufficient(ret.Tier, required) {
			w.Problems = append(w.Problems, ReceiptProblem{Gate: g, Path: rel,
				Message: "the return's tier '" + ret.Tier + "' is insufficient for a " + required + "-tier release; run the review at " + required + " depth"})
		}
		if inEra && g == BriefCrosscheckGate {
			if msg := checkerCountProblem(manifest, ret); msg != "" {
				w.Problems = append(w.Problems, ReceiptProblem{Gate: g, Path: rel, Message: msg})
			}
		}
		if closed {
			for i, f := range ret.Findings {
				if msg := deferrals.judge(g, rel, i, ReceiptFinding{Disposition: f.Disposition, Record: f.Record}); msg != "" {
					w.Problems = append(w.Problems, ReceiptProblem{Gate: g, Path: rel, Message: "findings[" + strconv.Itoa(i) + "] " + msg})
				}
			}
		}
		prompt := noPinnedPromptHash
		if g == BriefCrosscheckGate {
			prompt = crossPrompt
		}
		content, cats, err := composeReceipt(g, head, version, w.ManifestHash, prompt, w.CarriedFrom, w.Fixes[g], ret, req.Now)
		if err != nil {
			return w, err
		}
		w.Receipts = append(w.Receipts, PlannedReceipt{Gate: g, Path: rel, Findings: len(ret.Findings), Categories: cats, Content: content})
	}
	for _, s := range deferrals.shared() {
		w.Problems = append(w.Problems, ReceiptProblem{Path: s.rel, Message: s.msg})
	}
	return w, nil
}

// matchReturns refuses no return at all, and a return for a gate the
// release workflow does not require. A required gate with no return is the
// plan's to judge: its receipt may already name HEAD, carried there.
func matchReturns(gates []string, returns map[string][]byte) error {
	if len(returns) == 0 {
		return fmt.Errorf("no return given; the release workflow requires a receipt for each of %s", strings.Join(gates, ", "))
	}
	want := map[string]bool{}
	for _, g := range gates {
		want[g] = true
	}
	var extra []string
	for g := range returns {
		if !want[g] {
			extra = append(extra, g)
		}
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		return fmt.Errorf("a return names %s, which the release workflow does not require (it requires %s)", strings.Join(extra, ", "), strings.Join(gates, ", "))
	}
	return nil
}

// checkerCountProblem holds the cross-check's return to the number of checkers
// the manifest names for its tier: every brief doc and surface for a full run,
// the surfaces alone for a shallow one. A manifest naming none has no number to
// hold a return to.
func checkerCountProblem(manifest []byte, ret ReceiptReturn) string {
	var m struct {
		BriefDocs []json.RawMessage `json:"briefDocs"`
		Surfaces  []json.RawMessage `json:"surfaces"`
	}
	if err := json.Unmarshal(manifest, &m); err != nil {
		return "the manifest's briefDocs and surfaces cannot be read, so the return's checkers cannot be held to them"
	}
	want := len(m.Surfaces)
	if ret.Tier == releaseTierFull {
		want += len(m.BriefDocs)
	}
	switch {
	case want == 0:
		return ""
	case ret.Checkers == nil:
		return fmt.Sprintf("the return gives no checkers; a %s cross-check expects %d, and its result's checkers object goes in the return", ret.Tier, want)
	case ret.Checkers.Expected != want:
		return fmt.Sprintf("checkers expected %d; the manifest names %d for a %s cross-check", ret.Checkers.Expected, want, ret.Tier)
	}
	return ""
}

// manifestPromptHash is the prompt hash the manifest pins, computed by its
// definition and refused when the committed value says otherwise. A manifest
// with no prompt pins none.
func manifestPromptHash(manifest []byte) (string, error) {
	var m struct {
		PromptHash string `json:"promptHash"`
		Prompt     *struct {
			Context    string `json:"context"`
			DirectionA string `json:"directionA"`
			DirectionB string `json:"directionB"`
		} `json:"prompt"`
	}
	if err := json.Unmarshal(manifest, &m); err != nil {
		return "", fmt.Errorf("reading %s at HEAD: %w", releaseGateManifestPath, err)
	}
	if m.Prompt == nil {
		return noPinnedPromptHash, nil
	}
	h := releaseGatePromptHash(m.Prompt.Context, m.Prompt.DirectionA, m.Prompt.DirectionB)
	if m.PromptHash != h {
		return "", fmt.Errorf("%s at HEAD records promptHash %q, and its prompt hashes to %s; correct the manifest before writing the receipts", releaseGateManifestPath, m.PromptHash, h)
	}
	return h, nil
}

// composeReceipt renders one receipt and its category tally.
func composeReceipt(gate, head, version, manifestHash, promptHash, carriedFrom string, fixes []string, ret ReceiptReturn, now time.Time) ([]byte, map[string]int, error) {
	var out receiptOut
	out.Subject.Digest.GitCommit = head
	out.Verifier.ID = gate + "@release"
	out.TimeVerified = now.UTC().Format(time.RFC3339)
	out.VerificationResult = "PROMOTE"
	out.JudgeModel = ret.JudgeModel
	out.Tier = ret.Tier
	out.ManifestHash = manifestHash
	out.Checkers = ret.Checkers
	out.Policy.Detector = gate
	out.Policy.Version = "1"
	out.Policy.PromptHash = promptHash
	out.Policy.BriefVersion = version
	out.CarriedFrom = carriedFrom
	out.FixCommits = fixes
	out.Categories = map[string]int{}
	for _, f := range ret.Findings {
		out.Categories[f.Category]++
	}
	out.Failing = ret.Findings
	out.ReviewProvenance = ret.Provenance
	out.WrittenBy = receiptWrittenBy
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		return nil, nil, err
	}
	return buf.Bytes(), out.Categories, nil
}

// fixesByGate reads each --fix, a full sha every written gate takes or
// <gate>=<sha> that gate alone takes, into each written gate's fix commits,
// in the order given and each once. A gate-named fix for a gate not written
// is refused.
func fixesByGate(specs, written []string) (map[string][]string, error) {
	out := map[string][]string{}
	isWritten := map[string]bool{}
	for _, g := range written {
		isWritten[g] = true
	}
	add := func(g, sha string) {
		for _, have := range out[g] {
			if have == sha {
				return
			}
		}
		out[g] = append(out[g], sha)
	}
	for _, spec := range specs {
		g, sha, named := strings.Cut(spec, "=")
		if !named {
			g, sha = "", spec
		}
		if !receiptShaRe.MatchString(sha) {
			return nil, fmt.Errorf("--fix %s is not a full commit sha, or <gate>=<full sha>", quoteClipped(spec))
		}
		if !named {
			for _, w := range written {
				add(w, sha)
			}
			continue
		}
		if !isWritten[g] {
			return nil, fmt.Errorf("--fix names the gate %s, which this run writes no receipt for", quoteClipped(g))
		}
		add(g, sha)
	}
	return out, nil
}

// unreadSinceReview is a problem for each written gate and each commit
// between read and head, along head's first-parent line, that changes a path
// the gate reads and is not one of that gate's fixes the reviewers read again. A carriedFrom
// receipt attests that its reviewer read the commit it names and every change
// since that the gate reads; this is what holds it to that. It returns an
// error when read is not on head's first-parent line, when a fix is not one
// of the commits between, or when git cannot answer.
func unreadSinceReview(root, read, head string, fixes map[string][]string, gates, outputs []string) ([]ReceiptProblem, error) {
	if typ, err := gitutil.RunCappedAsStored(root, maxGitAnswerBytes, "cat-file", "-t", read); err != nil || typ != "commit" {
		return nil, fmt.Errorf("--read %s names no commit this clone holds", read)
	}
	listing, err := gitutil.RunCappedAsStored(root, maxReceiptStatusBytes, "rev-list", "--first-parent", "--parents", read+".."+head)
	if err != nil {
		return nil, fmt.Errorf("listing the commits after %s: %w", read, err)
	}
	type step struct{ commit, parent string }
	var chain []step
	for _, line := range strings.Split(listing, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		chain = append(chain, step{commit: f[0], parent: f[1]})
	}
	if len(chain) == 0 || chain[len(chain)-1].parent != read {
		return nil, fmt.Errorf("--read %s is not on HEAD's first-parent line: the receipts carry a review forward along the release branch, never across to another", read)
	}
	if len(chain) > maxCoverageCommits {
		return nil, fmt.Errorf("%d commits lie between %s and HEAD, past the %d the writer reads", len(chain), read, maxCoverageCommits)
	}
	inChain := map[string]bool{}
	for _, s := range chain {
		inChain[s.commit] = true
	}
	named := map[string]map[string]bool{}
	for _, g := range gates {
		named[g] = map[string]bool{}
		for _, f := range fixes[g] {
			if !inChain[f] {
				return nil, fmt.Errorf("--fix %s is not a commit between %s and HEAD on HEAD's first-parent line", f, read)
			}
			named[g][f] = true
		}
	}
	var problems []ReceiptProblem
	for i := len(chain) - 1; i >= 0; i-- {
		s := chain[i]
		var changed []string
		diffed := false
		for _, g := range gates {
			if named[g][s.commit] {
				continue
			}
			if !diffed {
				var err error
				if changed, err = changedBetween(root, s.parent, s.commit); err != nil {
					return nil, err
				}
				diffed = true
			}
			reads := gateReads(g, reviewsSubdir, outputs)
			var paths []string
			n := 0
			for _, p := range changed {
				if !reads(p) {
					continue
				}
				if n++; len(paths) < maxNamedUnreviewed {
					paths = append(paths, p)
				}
			}
			if n == 0 {
				continue
			}
			list := strings.Join(paths, ", ")
			if n > len(paths) {
				list += " and " + strconv.Itoa(n-len(paths)) + " more"
			}
			problems = append(problems, ReceiptProblem{Gate: g, Path: path.Join(reviewsSubdir, head, g+".json"),
				Message: "commit " + s.commit + " changes " + strconv.Itoa(n) + " path(s) " + g + " reads after " + read +
					", the commit its reviewer read, and is not one of its fixes: " + list +
					"; have the reviewer read them and name the commit with --fix " + g + "=<sha>, or --fix <sha> when every gate written read it"})
		}
	}
	return problems, nil
}

// WriteReceipts writes a plan PlanReceiptWrite composed with no problem, each
// receipt by one exclusive create, then judges what it wrote with the
// release's own receipt gate (checkReceiptGate, armed as ArmReceiptGate arms
// it for HEAD). A receipt the gate refuses is never left behind: every
// receipt this call wrote is removed, and the problems say why.
func WriteReceipts(root string, w ReceiptWrite) (ReceiptWrite, error) {
	if len(w.Problems) > 0 {
		return w, errors.New("the plan carries problems, so nothing is written")
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return w, err
	}
	defer r.Close()
	var written []string
	undo := func() {
		for _, rel := range written {
			_ = r.Remove(rel)
		}
		if len(written) > 0 {
			_ = r.Remove(path.Dir(written[0]))
		}
	}
	for _, p := range w.Receipts {
		if err := r.MkdirAll(path.Dir(p.Path), 0o755); err != nil {
			undo()
			return w, fmt.Errorf("creating %s: %s", path.Dir(p.Path), bareCause(err))
		}
		if err := fsutil.CreateExclusiveIn(r, p.Path, p.Content, 0o644); err != nil {
			undo()
			if errors.Is(err, fs.ErrExist) {
				w.Problems = append(w.Problems, ReceiptProblem{Gate: p.Gate, Path: p.Path,
					Message: "a receipt appeared at " + p.Path + " while the writer ran, and the writer never replaces one"})
				return w, nil
			}
			return w, fmt.Errorf("writing %s: %s", p.Path, bareCause(err))
		}
		written = append(written, p.Path)
	}
	cfg, err := LoadConfig(filepath.Join(root, filepath.FromSlash(recordLintConfigPath)))
	if err != nil {
		undo()
		return w, errors.New(ErrReceiptConfig.Error() + ": " + pathFree(err))
	}
	rc := ArmReceiptGate(cfg, w.Commit, w.Gate.Gates).Rules["receipt_gate"]
	findings, err := checkReceiptGate(root, rc)
	if err != nil {
		undo()
		return w, err
	}
	for _, f := range findings {
		w.Problems = append(w.Problems, ReceiptProblem{Gate: gateOfReceiptPath(f.File, w.Commit), Path: filepath.ToSlash(f.File), Message: f.Message})
	}
	if len(w.Problems) > 0 {
		undo()
		return w, nil
	}
	w.Written = true
	return w, nil
}
