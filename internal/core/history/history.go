// Package history is abcd's native session-transcript store: the write/read/
// redact engine that populates ~/.abcd.noindex/transcripts/<root-sha>/records/ and
// retires the specstory shim (adr-29). It is transport-agnostic — no stdout, no
// os.Exit, no CLI knowledge — so any surface can drive it and marshal its
// structured results.
//
// The store's location, its root-SHA keying, the home-scoped opt-in that pulls
// one repo's transcripts into that repo, and the migration off the legacy
// location all live in location.go, behind the single Resolve seam this file's
// verbs go through. The store creates itself; no install step is a precondition
// of capture (iss-95).
//
// The index.json registry and per-repo meta.json are owned by
// internal/core/ahoy and stay under ~/.abcd.noindex/history/; this package owns the
// corpus and nothing else.
//
// Redaction is NOT reimplemented here. Every transcript is sanitised through
// internal/adapter/scanner — the same detector and masking discipline the
// launch path uses — in a two-stage, fail-closed capture: sanitise on write,
// then re-scan and refuse to write if any hard_fail secret or self home path
// survived. A stored record can never contain a live secret or an absolute home
// path.
package history

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/sessionkind"
	"github.com/intentdriven/abcd/internal/core/tools"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// recordSchemaVersion is the frontmatter schema stamped into every record.
// Version 2 added the lineage fields (adr-2609090636172016); version 3 added
// adopted_project, which only an ingest adoption sets. Readers admit ALL of
// them, because parsing is by field presence and every added key is optional: a
// schema-1 record carries no lineage keys at all and parses as a main-thread
// record with empty lineage, so everything already stored keeps working and
// stays readable until a migration touches it.
const recordSchemaVersion = 3

// Record is one stored transcript's metadata (its frontmatter). It never
// carries raw content — the redacted body is fetched separately via Read.
//
// SessionID means one thing and one thing only: the session the transcript
// belongs to. On a sub-agent record it is the FULL, untruncated id of the
// spawning session, which is what the parent's own record carries too, so a
// reader holding a session id reaches the whole session by matching one field
// (adr-2609090636172016). Lineage is carried by the fields below, never by
// overloading the session id with a composite.
type Record struct {
	SessionID    string    `json:"session_id"`
	RootCommit   string    `json:"root_commit"`
	CapturedAt   time.Time `json:"captured_at"`
	SourceKind   string    `json:"source_kind"` // the route: native | import
	SourceTool   string    `json:"source_tool"` // the producing tool; host on a native capture
	SourceSHA256 string    `json:"source_sha256"`
	Path         string    `json:"path"`
	Secrets      int       `json:"redacted_secrets"`
	HomePaths    int       `json:"redacted_home_paths"`

	// Lineage (schema 2). All optional; all empty/zero on a main-thread
	// record, which is exactly how a schema-1 record parses.
	AgentID          string `json:"agent_id,omitempty"`
	ParentAgentID    string `json:"parent_agent_id,omitempty"`
	AgentType        string `json:"agent_type,omitempty"`
	SpawnDepth       int    `json:"spawn_depth,omitempty"`
	SpawnToolUseID   string `json:"spawn_tool_use_id,omitempty"`
	LineageSource    string `json:"lineage_source,omitempty"`
	SpawnAttribution string `json:"spawn_attribution,omitempty"`

	// AdoptedProject (schema 3) names the harness project directory this
	// record was adopted from, on a transcript ingested into a repository that
	// claims that name because the repository the transcript recorded no longer
	// exists on disk. It is empty on everything else, and its presence is what
	// makes an adoption a property of the artefact rather than of a run's
	// output.
	AdoptedProject string `json:"adopted_project,omitempty"`

	// ContextStamps are the per-run context stamps the raw transcript carried
	// when it was captured, distinct and in first-seen order
	// (adr-2609021016275803). A session handed a reading bundle or a scribe
	// context through a tool the host retains carries that context's stamp, and
	// recording it here as METADATA is what lets the separation check stay out of
	// the bodies, as brief invariant 15's consumer list requires.
	//
	// Optional on read, so a record captured before the field existed parses
	// with none and recordSchemaVersion does not move.
	ContextStamps []string `json:"context_stamps,omitempty"`
}

// CaptureMeta is everything Capture stamps onto a record besides the bytes and
// the store key: the session the transcript belongs to, the source kind, and
// the lineage that says which agent produced it.
//
// It replaces the positional parameter list Capture used to take. Six more
// positional strings on a security-critical call is a transposition waiting to
// happen, and a transposed session and agent id would silently mis-attribute a
// transcript rather than fail.
//
// Every string field here is externally supplied — the harness payload, a
// configuration file a contributor can edit — so every one of them passes
// through the same redaction gate as the transcript body. There is no field on
// this record the scanner does not see.
type CaptureMeta struct {
	SessionID string // the session the transcript belongs to (required)
	Kind      string // source_kind, the route: native | import (a legacy specstory-import is read as import + specstory)
	Tool      string // source_tool, the producing tool: a lowercase slug; empty on a native capture means the host

	AgentID        string // the sub-agent's own id; empty on the main thread
	ParentAgentID  string // the agent that spawned it; empty when the main thread did
	AgentType      string // the kind of agent, as the harness reports it
	SpawnDepth     int    // 0 for the main thread, 1 for a sub-agent of it, and so on
	SpawnToolUseID string // the tool call in the spawning transcript that launched it
	LineageSource  string // hook | ingest | migrated — which door the record came through

	// SpawnAttribution is which rung of the attribution ladder placed this
	// agent's spawn point: sidecar | transcript | unattributed. Required on a
	// sub-agent record, empty on the main thread.
	SpawnAttribution string

	// AdoptedProject names the harness project directory an ingested
	// transcript was adopted from. Set only by an adoption; empty everywhere
	// else.
	AdoptedProject string
}

// CaptureResult reports the outcome of one capture.
type CaptureResult struct {
	Record   Record            `json:"record"`
	Wrote    bool              `json:"wrote"`    // false on an idempotent no-op (source unchanged)
	Residual []scanner.Finding `json:"residual"` // populated only alongside RedactionResidualError
	// Superseded names the record this capture replaced, when a longer
	// transcript for the same (session, agent) arrived and the stored one was a
	// byte-prefix of it. Nil whenever nothing was replaced.
	Superseded *Record `json:"superseded,omitempty"`
	// ScanGap names the coverage the repository asked for and did not get: it
	// armed gitleaks in .abcd/config/gitleaks.json and the binary is not
	// installed. The transcript is still stored, scanned by the native
	// scanner, and this says so, with what gitleaks is and how to install it
	// (the 2026-09-25 ruling on iss-2608291814575788). Empty when there is no
	// gap.
	ScanGap string `json:"scan_gap,omitempty"`
}

// RedactionResidualError is returned by Capture when the stage-two re-scan finds
// a BLOCKING span that survived redaction — any identity or network span
// whatever its severity, plus every hard_fail one (scanner.BlockingResidual). NO file is
// written. It carries the surviving findings' kinds/locations only — the scanner
// has already masked their Matched fields, so no raw secret material is exposed.
type RedactionResidualError struct {
	Residual []scanner.Finding
}

func (e *RedactionResidualError) Error() string {
	kinds := make([]string, 0, len(e.Residual))
	for _, f := range e.Residual {
		kinds = append(kinds, f.Kind)
	}
	return fmt.Sprintf("history: redaction left %d blocking span(s) unresolved [%s]; refusing to write",
		len(e.Residual), strings.Join(kinds, ", "))
}

// Redacted is one text through the store's redaction pass.
type Redacted struct {
	// Text is the redacted text, the only form a caller may keep.
	Text string
	// Findings are what stage one found, their Matched fields masked.
	Findings []scanner.Finding
	// ScanGap names coverage the repository asked for and did not get, as
	// CaptureResult.ScanGap does; empty when there is none.
	ScanGap string
}

// Redact is the store's two-stage, fail-closed redaction pass over text, the
// one Capture runs on a transcript and the worktree store's notes archive
// runs on every file and manifest field it keeps, so there is one redaction
// path, not two: refuse a degraded scanner; scan with repoRoot's merged
// scanner and its armed gitleaks augmenter; redact; sweep the caller's home
// and refuse a survivor; then re-scan and refuse any blocking residual. A
// refusal on a residual is a *RedactionResidualError. label names the text in
// the scanner's findings.
func Redact(repoRoot, text, label string) (Redacted, error) {
	sc, err := redactionScanner(context.Background(), repoRoot)
	if err != nil {
		return Redacted{}, err
	}
	return redactWith(sc, text, label)
}

// Redactor is Redact with its scanner built once, for a caller that redacts
// many texts of one repository in one pass (the sweep's patch salvage, file by
// file): each call is Redact's two stages over one text, without building the
// scanner again. A scanner that cannot be built, or is degraded, refuses here
// as Redact refuses; one that degrades part-way refuses each later call.
func Redactor(ctx context.Context, repoRoot string) (func(text, label string) (Redacted, error), error) {
	sc, err := redactionScanner(ctx, repoRoot)
	if err != nil {
		return nil, err
	}
	return func(text, label string) (Redacted, error) { return redactWith(sc, text, label) }, nil
}

// redactionScanner builds the per-repo merged scanner Redact runs, once, so a
// caller that redacts a transcript in parts (resumable.go) builds it once per
// pass rather than once per part. ctx bounds the identity probe's git calls; a
// probe cut short leaves the scanner unavailable, which refuses below.
func redactionScanner(ctx context.Context, repoRoot string) (*scanner.Scanner, error) {
	// Stage one — sanitise on write, using the per-repo merged scanner.
	sc, err := scanner.NewContext(ctx, repoRoot)
	if err != nil {
		return nil, fmt.Errorf("history: scanner init: %w", err)
	}
	// Fail closed on a degraded scanner. ScanText/Redact cannot signal the
	// unavailable state in-band (only ScanBundle does), so without this guard a
	// broken per-repo pii.json would silently redact with a weakened pattern set
	// and still report the write as clean — the exact fail-open this store forbids.
	if unavail, reason := sc.Unavailable(); unavail {
		return nil, fmt.Errorf("history: refusing to redact with a degraded scanner: %s", reason)
	}
	return sc, nil
}

// redactWith is Redact's two stages over text with a scanner already built.
func redactWith(sc *scanner.Scanner, text, label string) (Redacted, error) {
	// The scanner carries the repository's opt-in gitleaks augmenter (wired at
	// the composition root), so findings are the native ones plus gitleaks',
	// deduplicated. A run that failed degrades the scanner, and the pass
	// refuses exactly as on a degraded pii.json; a binary the repository armed
	// and nobody installed is a gap, which the caller records and does not
	// refuse on.
	findings := sc.ScanText(text, label)
	if unavail, reason := sc.Unavailable(); unavail {
		return Redacted{}, fmt.Errorf("history: refusing to redact with a degraded scanner: %s", reason)
	}
	scanGap := ""
	if gap := sc.AugmenterGap(); gap != "" {
		scanGap = tools.Missing(errors.New(gap), "gitleaks", tools.TranscriptScanArmed).Error()
	}

	redacted, _ := scanner.Redact(text, findings)

	// Stage one-and-a-half — deterministic literal home-path backstop, wholly
	// INDEPENDENT of the scanner heuristic (defence in depth on this trust
	// boundary). The scanner's stage-two re-scan below uses the same detector
	// that produced `findings`, so a span that detector's trailing-boundary
	// heuristic dropped would slip through both stages. This literal sweep
	// collapses every remaining occurrence of the resolved $HOME to "~", then
	// fails closed if any absolute path still reveals the caller's own home.
	if home := scanner.CallerHome(); home != "" {
		redacted = scanner.SweepCallerHome(redacted, home)
		var resid []scanner.Finding
		redacted, resid = scanner.SurvivingCallerHome(redacted, home)
		if len(resid) > 0 {
			return Redacted{}, &RedactionResidualError{Residual: resid}
		}
	}

	// Stage two — verify. Re-scan the redacted text; a surviving finding that
	// carries a leak blocks the write (fail-closed). The native re-scan cannot
	// see an augmented span — a different detector found it — so every
	// augmented finding is verified by its bytes instead, and a survivor blocks
	// the write the same way: verification is symmetric with detection
	// (GHSA-j7v5-q7x6-v3rp).
	residual := scanner.BlockingResidual(sc.ScanTextNative(redacted, label))
	residual = append(residual, scanner.UnsealedAugmented(redacted, findings)...)
	if len(residual) > 0 {
		return Redacted{}, &RedactionResidualError{Residual: residual}
	}
	return Redacted{Text: redacted, Findings: findings, ScanGap: scanGap}, nil
}

// Capture reads a raw session transcript, redacts it through the scanner
// (two-stage, fail-closed), and writes a record into this repo's lane of the
// store — ~/.abcd.noindex/transcripts/<rootSHA>/records/ by default.
//
// It is idempotent on the source's sha256: an identical source already stored
// is a no-op (Wrote=false, existing record returned, mtime preserved). It is
// fail-closed: if a blocking span survives redaction it returns a
// *RedactionResidualError and writes nothing.
//
// There is no install precondition: Resolve creates the store when it is absent
// and refuses anything on the path that is not a real directory. It never
// touches ahoy's index or meta.
func Capture(repoRoot, rootSHA string, raw []byte, meta CaptureMeta) (CaptureResult, error) {
	meta, tdir, err := prepareCapture(repoRoot, rootSHA, meta)
	if err != nil {
		return CaptureResult{}, err
	}
	var res CaptureResult
	err = withRepoLock(tdir, func() error {
		var err error
		res, err = captureLocked(repoRoot, rootSHA, tdir, raw, meta, meta.SessionID, meta.Kind)
		return err
	})
	return res, err
}

// prepareCapture is the boundary validation every capture runs before it
// redacts anything, Capture's and the resumable drain's alike: the root SHA,
// the settled labels, the lineage, and the store's records directory.
func prepareCapture(repoRoot, rootSHA string, meta CaptureMeta) (CaptureMeta, string, error) {
	// Boundary validation — external inputs.
	if !gitutil.IsFullSHA(rootSHA) {
		return meta, "", errors.New(rootSHAErrMsg)
	}
	// The labels are settled before they are judged: a pre-split fused kind is
	// recorded under the two labels it meant, and a native capture that names
	// no tool records the host.
	var err error
	meta.Kind, meta.Tool, err = sourceLabels(meta.Kind, meta.Tool)
	if err != nil {
		return meta, "", err
	}
	if err := meta.validate(); err != nil {
		return meta, "", err
	}
	store, err := Resolve(repoRoot, rootSHA)
	if err != nil {
		return meta, "", err
	}
	return meta, store.Records, nil
}

// sourceDigest is the source SHA a record is keyed on.
func sourceDigest(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// alreadyStored is the idempotency check: re-capturing the SAME source for
// the SAME session, agent and kind is a no-op. Keying on the source SHA alone
// would silently attribute a second, distinct session that happens to produce
// byte-identical bytes to the first session's record — the second session
// would then have no record at all while Capture reports success. The agent id
// is in the key for exactly the same reason one directory down: two sub-agents
// of ONE session can produce byte-identical transcripts (two reviewers handed
// the same file, both answering "no findings"), and without it the second
// collapses into the first's record and is lost.
//
// A match counts only while its record still reads whole. A listing reads
// headers alone, and a no-op answered on a header's word removes the staged copy
// of a transcript whose stored record nothing can show.
func alreadyStored(existing []Record, sourceSHA string, meta CaptureMeta) (Record, bool) {
	for _, r := range existing {
		if r.SourceSHA256 == sourceSHA && r.SessionID == meta.SessionID &&
			r.AgentID == meta.AgentID && r.SourceKind == meta.Kind && r.SourceTool == meta.Tool &&
			readsWhole(r.Path) {
			return r, true
		}
	}
	return Record{}, false
}

// readsWhole reports whether the record at path can be read to its end and
// parsed. It reads the one file and keeps nothing of it.
func readsWhole(path string) bool {
	data, err := fsutil.ReadGuarded(path, maxTranscriptBytes)
	if err != nil {
		return false
	}
	_, _, err = parseHeader(data)
	return err == nil
}

// captureLocked is Capture's work under the records lock: the idempotency
// check, the two-stage redaction and the write.
func captureLocked(repoRoot, rootSHA, tdir string, raw []byte, meta CaptureMeta, sessionID, kind string) (CaptureResult, error) {
	sourceSHA := sourceDigest(raw)
	existing, err := listRecords(tdir)
	if err != nil {
		return CaptureResult{}, err
	}
	if r, ok := alreadyStored(existing, sourceSHA, meta); ok {
		return CaptureResult{Record: r, Wrote: false}, nil
	}

	// The lineage scalars are scanned WITH the body. Every one of them is
	// externally supplied and every one of them lands in frontmatter, which has
	// never been scanned — so writing them straight through would open a
	// redaction bypass beside the redaction gate. They are prepended to the raw
	// text as ordinary lines and split back off after the pass, so they get
	// exactly the same sanitise-then-verify discipline as the body (the same
	// detectors, the same caller-home backstop, the same fail-closed residual
	// refusal) with no second code path to drift from this one.
	text, err := frameLineage(meta, raw)
	if err != nil {
		return CaptureResult{}, err
	}
	// The two-stage pass is Redact's, the one the worktree store's notes
	// archive runs too.
	red, err := Redact(repoRoot, text, "transcript")
	var resid *RedactionResidualError
	if errors.As(err, &resid) {
		return CaptureResult{Residual: resid.Residual}, err
	}
	if err != nil {
		return CaptureResult{}, err
	}
	secrets, homePaths := countBuckets(red.Findings)
	// The per-run context stamps are read off the RAW transcript, before
	// redaction: a stamp carries no secret, and scanning what the store keeps
	// would make the record's metadata depend on what a redactor happened to
	// touch (adr-2609021016275803).
	return commitRedacted(rootSHA, tdir, existing, meta, sourceSHA, sessionkind.Find(raw),
		redactedText{Text: red.Text, Secrets: secrets, HomePaths: homePaths, ScanGap: red.ScanGap})
}

// redactedText is a framed transcript after both redaction stages passed, with
// the audit counts its findings rolled into: what commitRedacted turns into a
// record, whether it was redacted in one pass or assembled from parts.
type redactedText struct {
	Text               string
	Secrets, HomePaths int
	ScanGap            string
}

// commitRedacted is the half of a capture after redaction, run under the
// records lock: split the lineage frame back off, settle supersession against
// the records already stored, and write the record atomically. existing is the
// listing taken under the same lock.
func commitRedacted(rootSHA, tdir string, existing []Record, meta CaptureMeta, sourceSHA string, stamps []string, red redactedText) (CaptureResult, error) {
	sessionID, kind := meta.SessionID, meta.Kind
	redacted, scanGap, secrets, homePaths := red.Text, red.ScanGap, red.Secrets, red.HomePaths

	// Split the redacted scalars back off the redacted body. A frame that did not
	// survive intact is refused rather than guessed at: what would land otherwise
	// is a record whose fields and body are silently offset from each other.
	scalars, body, err := unframeLineage(redacted)
	if err != nil {
		return CaptureResult{}, err
	}
	// From here on the meta carries the REDACTED scalars, never the caller's
	// originals: a scalar whose redaction changed it is stored changed. The
	// tool label is the exception that refuses instead: it is a name, and a name
	// redaction rewrote is not the tool's name, so the capture stops rather than
	// store the transcript under a masked label.
	tool := meta.Tool
	meta = applyLineageScalars(meta, scalars)
	if meta.Tool != tool {
		return CaptureResult{}, errToolRedacted
	}

	// Supersession: the unit of the store is one (session_id, agent_id), not one
	// transcript. A harness fires its stop event on EVERY stop, so an agent
	// resumed with a follow-up message stops again carrying a longer transcript
	// that BEGINS with the one already stored — and a session that ends more than
	// once does the same on the main thread. Those are two snapshots of one run,
	// not two runs. Their source hashes differ, so the idempotency check above
	// cannot see it, and left alone every reader of the set gets the same agent
	// twice.
	//
	// So the longer body wins and the record it grew out of goes, and a shorter
	// re-arrival (an older staged copy drained after the fuller one landed) is a
	// no-op. Nothing is lost either way, because one body is a byte-prefix of the
	// other. Two bodies where NEITHER is a prefix of the other are not snapshots
	// of one run — a recycled agent id, a rewritten transcript — and they are
	// left side by side rather than collapsed, because the store holds the only
	// copy of both.
	//
	// The comparison is on the redacted body, which is what the store actually
	// holds: the raw source is not kept, and redaction is line-local, so a
	// line-aligned prefix of the source is a prefix of the redacted text too.
	// That costs a redaction pass before the no-op is detected, which is the
	// price of not keeping raw bytes around to compare.
	superseded, prior := resolveSupersession(existing, meta, kind, marshalBody(body))
	if prior != nil {
		return CaptureResult{Record: *prior, Wrote: false, ScanGap: scanGap}, nil
	}

	capturedAt := time.Now().UTC()
	name := recordFilename(capturedAt, sessionID, meta.AgentID)
	path := filepath.Join(tdir, name)

	// Refuse a pre-planted symlink at the leaf record path.
	if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return CaptureResult{}, &StorePathError{Path: path, Msg: "record path is a symlink; refusing"}
	}

	rec := Record{
		SessionID:        sessionID,
		RootCommit:       rootSHA,
		CapturedAt:       capturedAt,
		SourceKind:       kind,
		SourceTool:       meta.Tool,
		SourceSHA256:     sourceSHA,
		Path:             path,
		Secrets:          secrets,
		HomePaths:        homePaths,
		AgentID:          meta.AgentID,
		ParentAgentID:    meta.ParentAgentID,
		AgentType:        meta.AgentType,
		SpawnToolUseID:   meta.SpawnToolUseID,
		LineageSource:    meta.LineageSource,
		SpawnAttribution: meta.SpawnAttribution,
		SpawnDepth:       meta.SpawnDepth,
		AdoptedProject:   meta.AdoptedProject,
		ContextStamps:    stamps,
	}
	if err := fsutil.WriteFileAtomic(path, marshalRecord(rec, body), recordPerm); err != nil {
		return CaptureResult{}, fmt.Errorf("history: write record: %w", err)
	}
	// Retire the records this one grew out of, AFTER the replacement is safely on
	// disk — the reverse order would put the only copy of a transcript in the gap
	// between a remove and a failed write. A removal that fails leaves the agent
	// counted twice, which is the whole defect, so it is an error and not a
	// shrug; the record itself is returned alongside it, and a re-drain of the
	// same bytes is a no-op, so the state is recoverable.
	for i := range superseded {
		if err := os.Remove(superseded[i].Path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return CaptureResult{Record: rec, Wrote: true, Superseded: &superseded[i], ScanGap: scanGap},
				fmt.Errorf("history: stored %s but could not retire the record it superseded: %w",
					sessionID, err)
		}
	}
	res := CaptureResult{Record: rec, Wrote: true, ScanGap: scanGap}
	if len(superseded) > 0 {
		// Newest first, so the head is the record this one directly replaced; a
		// tail is a pre-supersession store's leftovers, retired in the same pass.
		res.Superseded = &superseded[0]
	}
	return res, nil
}

// resolveSupersession compares one capture's redacted body against every record
// already stored for the same (session, agent, kind). It returns the records
// this capture supersedes, or — when the store already holds everything this
// capture carries — the stored record the caller should return as a no-op.
//
// An unreadable prior is skipped rather than fatal: a single corrupt record is
// not a reason to refuse a fresh capture, exactly as listRecords already treats
// one.
func resolveSupersession(existing []Record, meta CaptureMeta, kind, body string) ([]Record, *Record) {
	var superseded []Record
	for _, p := range existing {
		if p.SessionID != meta.SessionID || p.AgentID != meta.AgentID ||
			p.SourceKind != kind || p.SourceTool != meta.Tool {
			continue
		}
		data, err := fsutil.ReadGuarded(p.Path, maxTranscriptBytes)
		if err != nil {
			continue
		}
		_, priorBody, err := parseRecord(data)
		if err != nil {
			continue
		}
		switch {
		case strings.HasPrefix(priorBody, body):
			// Equal, or the stored record is already the longer one.
			stored := p
			return nil, &stored
		case strings.HasPrefix(body, priorBody):
			superseded = append(superseded, p)
		}
	}
	return superseded, nil
}

// List returns this repo's records, newest first. It reads frontmatter only,
// never bodies. An empty store returns no records and no error (this repo has
// simply not been captured yet); a store path that is not a real directory is
// refused with an error.
//
// It goes through Resolve like every other verb, so a read is also the moment a
// corpus left at the legacy location is migrated: a reader that skipped that
// would report the store as empty while the transcripts sat one directory away.
func List(repoRoot, rootSHA string) ([]Record, error) {
	store, err := Resolve(repoRoot, rootSHA)
	if err != nil {
		return nil, err
	}
	return listRecords(store.Records)
}

// Read returns the metadata and full redacted body of one record. It never
// un-redacts; the stored bytes are already sanitised.
//
// The key is resolved in three steps, most specific first:
//
//  1. an exact record filename — one record, named outright;
//  2. an exact agent id — one sub-agent's transcript;
//  3. a session id, preferring the MAIN-THREAD record and newest first. A
//     reader who names a session is asking for its spine, even when a sub-agent
//     of it was captured more recently; ListForSession is how they get the rest.
func Read(repoRoot, rootSHA, key string) (Record, []byte, error) {
	records, err := List(repoRoot, rootSHA)
	if err != nil {
		return Record{}, nil, err
	}
	// List is newest-first, so within each step the first hit is the newest.
	var match *Record
	for _, accept := range []func(Record) bool{
		func(r Record) bool { return filepath.Base(r.Path) == key },
		func(r Record) bool { return r.AgentID != "" && r.AgentID == key },
		func(r Record) bool { return r.SessionID == key && r.AgentID == "" },
		func(r Record) bool { return r.SessionID == key },
	} {
		for i := range records {
			if accept(records[i]) {
				match = &records[i]
				break
			}
		}
		if match != nil {
			break
		}
	}
	if match == nil {
		return Record{}, nil, fmt.Errorf("history: no record for %q under %s", key, rootSHA)
	}
	data, err := fsutil.ReadGuarded(match.Path, maxTranscriptBytes)
	if err != nil {
		return Record{}, nil, err
	}
	rec, body, err := parseRecord(data)
	if err != nil {
		return Record{}, nil, err
	}
	rec.Path = match.Path
	return rec, []byte(body), nil
}

// ListForSession returns every record belonging to one session — the main
// thread and every sub-agent it spawned, at any depth — main thread first and
// otherwise newest first.
//
// This is what a session identifier buys now that lineage is carried by fields:
// a sub-agent record holds the FULL, untruncated id of the spawning session, so
// one field match reaches the whole session. Under the composite identifier it
// could not, which is the defect adr-2609090636172016 records.
//
// The main thread leads because it is what makes the rest legible: the branches
// are only interpretable against the spine that spawned them. An empty result
// is not an error — the session may simply have no records here.
func ListForSession(repoRoot, rootSHA, sessionID string) ([]Record, error) {
	records, err := List(repoRoot, rootSHA)
	if err != nil {
		return nil, err
	}
	var main, subs []Record
	for _, r := range records {
		if r.SessionID != sessionID {
			continue
		}
		if r.AgentID == "" {
			main = append(main, r)
			continue
		}
		subs = append(subs, r)
	}
	return append(main, subs...), nil
}

// lineageFrameEnd terminates the scalar block Capture prepends to the raw
// transcript for the redaction pass. It is a positive frame rather than a bare
// line count because redaction is line-preserving for every rewrite it performs
// EXCEPT a PEM block, which it collapses to a single placeholder line: a count
// alone would silently mis-split a scalar that happened to look like a PEM
// header, and the record would land with its fields offset from its body. The
// marker is deliberately inert text no detector matches, so it survives the
// pass unchanged whenever the frame itself is intact.
const lineageFrameEnd = "abcd-history-lineage-frame-end"

// lineageScalars is the ordered scalar block that goes through redaction with
// the body. SpawnDepth is absent by construction: it is an integer, so there is
// nothing in it for a detector to find and nothing for a redactor to change.
// The route (Kind) is absent for the same reason: it is one of a closed set.
// The tool is present, because its vocabulary is open and a caller names it.
// The order here IS the contract with unframeLineage and with the Record fields
// Capture fills from it.
func lineageScalars(m CaptureMeta) []string {
	return []string{m.AgentID, m.ParentAgentID, m.AgentType, m.SpawnToolUseID,
		m.LineageSource, m.SpawnAttribution, m.AdoptedProject, m.Tool}
}

// applyLineageScalars is lineageScalars' inverse: it writes the block back onto
// a CaptureMeta in the order lineageScalars produced it. Both directions live
// beside each other so a field added to one is a compile error in the other,
// which is what keeps a record's fields from silently sliding one position
// against the values the redaction pass returned.
func applyLineageScalars(m CaptureMeta, s []string) CaptureMeta {
	m.AgentID, m.ParentAgentID, m.AgentType = s[0], s[1], s[2]
	m.SpawnToolUseID, m.LineageSource, m.SpawnAttribution = s[3], s[4], s[5]
	m.AdoptedProject, m.Tool = s[6], s[7]
	return m
}

// frameLineage prepends the lineage scalars, one per line, and the frame marker
// to the raw transcript.
//
// A scalar carrying a line break is REFUSED here, not written and split back
// later. One scalar per line is the whole contract with unframeLineage, so a
// value holding its own newlines does not corrupt the split — it re-aims it: a
// value that also supplies the frame marker at the offset the splitter checks
// makes the split SUCCEED and hands every field after it a value the supplier
// chose, silently discarding the real ones. CaptureMeta.validate refuses these
// too and every caller is expected to run it first; this is the same refusal
// held by the primitive that would be mis-split, so no caller can lose the
// invariant by ordering its own checks wrongly.
func frameLineage(m CaptureMeta, raw []byte) (string, error) {
	var b strings.Builder
	for _, s := range lineageScalars(m) {
		if strings.ContainsAny(s, "\r\n") {
			return "", errors.New("history: a lineage scalar contains a line break; the redaction frame is one scalar per line, so framing it would let the value re-aim the split")
		}
		b.WriteString(s)
		b.WriteByte('\n')
	}
	b.WriteString(lineageFrameEnd)
	b.WriteByte('\n')
	b.Write(raw)
	return b.String(), nil
}

// unframeLineage splits the redacted scalars back off the redacted body. A
// frame that is not exactly where frameLineage put it is a refusal, not a
// best-effort split.
//
// The scalars are copies: they go into the Record a capture returns, and a
// drain keeps one per transcript it stores, so a slice of the redacted text
// would keep every one of those transcripts with it.
func unframeLineage(redacted string) (scalars []string, body string, err error) {
	n := len(lineageScalars(CaptureMeta{}))
	parts := strings.SplitN(redacted, "\n", n+2)
	if len(parts) != n+2 || parts[n] != lineageFrameEnd {
		return nil, "", errors.New("history: the lineage frame did not survive redaction; refusing to write")
	}
	scalars = make([]string, n)
	for i := range scalars {
		scalars[i] = strings.Clone(parts[i])
	}
	return scalars, parts[n+1], nil
}

// countBuckets rolls the redacted findings into the two audit counters stamped
// into the record frontmatter: home paths (self + third-party) and everything
// else (secret tokens plus real-name/email/username identity spans).
func countBuckets(findings []scanner.Finding) (secrets, homePaths int) {
	for _, f := range findings {
		switch f.Kind {
		case "home_path_self", "home_path_other":
			homePaths++
		default:
			secrets++
		}
	}
	return secrets, homePaths
}
