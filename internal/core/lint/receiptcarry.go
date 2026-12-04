package lint

// receiptcarry.go — the receipt carry (iss-2612022218233502,
// dcn-2612022235231317): `abcd launch receipts --carry <sha>`.
//
// A receipt names the commit its reviewer read, and the release job admits a
// release only on receipts naming its content commit. Every fix a review asked
// for therefore made a new content commit and left every receipt naming the
// old one, though most of what each gate reads had not changed: the v0.18.0
// cut rolled its release commit four times in 72 minutes and ran both reviews
// after each roll.
//
// The carry moves a gate's receipt from the commit its reviewer read to HEAD
// when no path that gate reads differs between the two commits as git stores
// them, and otherwise leaves it where it was and names the paths that did
// differ, which are all its reviewer has to read again. The release job's
// derivation, its gate and the receipts' shape are untouched: a carried
// receipt is a sha-keyed receipt naming HEAD, so `launch receipts` and the
// release job still read one receipt and cannot disagree, and a change to any
// path a gate reads still leaves that gate's receipt behind.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// The two gates abcd's own release requires, whose reads are narrower than
// the whole tree. A gate the carry does not know reads every path but the
// working tier, so a release workflow that names another gate loses nothing
// it read.
const (
	DocsCurrencyGate    = "docs-currency-reviewer"
	BriefCrosscheckGate = "iss35-brief-surface-crosscheck"
)

const (
	// workingTierPrefix is the shared working tier: the receipts, the
	// captures of deferred findings and the decisions a cut records. No
	// reviewer reads it, and the cut writes to it after the reviews.
	workingTierPrefix = ".abcd/work/"
	// designRecordPrefix is the design record: the brief the cross-check
	// judges, and the intents, decisions and plans behind it. The
	// docs-currency reviewer judges user-facing text, which is none of it.
	designRecordPrefix = ".abcd/development/"
	// userDocsPrefix is the user documentation the docs-currency reviewer
	// judges and the cross-check never reads.
	userDocsPrefix = "docs/"
)

// docsReadsInDesignRecord are the parts of the design record the
// docs-currency reviewer still reads: the archived release pages, which the
// cut writes from the release page it reviews, and the release-gate manifest,
// which every receipt echoes.
var docsReadsInDesignRecord = []string{".abcd/development/releases/", ".abcd/development/release-gate/"}

// maxCarryChanged bounds the changed paths a gate's outcome lists; the rest
// are counted.
const maxCarryChanged = 50

// ReceiptCarry is what `launch receipts --carry` did for each required gate.
type ReceiptCarry struct {
	// Gate is the release workflow's arming, read as `launch receipts` reads it.
	Gate ReleaseGate `json:"release_gate"`
	// From is the commit the receipts named, and To is HEAD, the commit a
	// carried receipt names.
	From string `json:"from"`
	To   string `json:"to"`
	// Gates is each required gate's outcome, in the workflow's order.
	Gates []GateCarry `json:"gates"`
}

// GateCarry is one gate's outcome.
type GateCarry struct {
	Gate string `json:"gate"`
	// Carried reports that the gate's receipt now names To, at Path.
	Carried bool   `json:"carried"`
	Path    string `json:"path,omitempty"`
	// Reason says why the receipt was left, or, beside Carried, what the
	// carry could not finish (the old receipt left in place).
	Reason string `json:"reason,omitempty"`
	// Changed is each path the gate reads that differs between From and To,
	// at most maxCarryChanged of them; MoreChanged counts the rest.
	Changed     []string `json:"changed,omitempty"`
	MoreChanged int      `json:"more_changed,omitempty"`
}

// Complete reports that no required gate's receipt was left behind: every
// one was carried, or the workflow requires none.
func (c ReceiptCarry) Complete() bool {
	for _, g := range c.Gates {
		if !g.Carried {
			return false
		}
	}
	return true
}

// gateReads reports, for gate, whether it reads the repository-relative path
// p. The receipts directory and the working tier are read by no gate; the
// docs-currency reviewer reads no design record but the archived release
// pages and the release-gate manifest; the cross-check reads no user page and
// none of the cut's own outputs (cutOutputs, a trailing slash naming a
// directory). Every other path is read by every gate.
func gateReads(gate, receiptsDir string, cutOutputs []string) func(string) bool {
	under := func(p, dir string) bool {
		dir = strings.TrimSuffix(dir, "/")
		return p == dir || strings.HasPrefix(p, dir+"/")
	}
	anyGate := func(p string) bool { return !under(p, workingTierPrefix) && !under(p, receiptsDir) }
	switch gate {
	case DocsCurrencyGate:
		return func(p string) bool {
			if !anyGate(p) {
				return false
			}
			if !under(p, designRecordPrefix) {
				return true
			}
			for _, d := range docsReadsInDesignRecord {
				if under(p, d) {
					return true
				}
			}
			return false
		}
	case BriefCrosscheckGate:
		return func(p string) bool {
			if !anyGate(p) || under(p, userDocsPrefix) {
				return false
			}
			for _, o := range cutOutputs {
				if under(p, o) {
					return false
				}
			}
			return true
		}
	}
	return anyGate
}

// CutOutputsAt names the paths the release cut writes as commit's tree
// declares them (release.CutOutputsAt), a trailing slash naming a directory:
// the cross-check reads none of them. A nil CutOutputsAt names none, so the
// cross-check is held to every path but the working tier.
type CutOutputsAt func(commit string) ([]string, error)

// CarryReceipts carries the receipts naming from to HEAD in root, gate by gate
// (see the file comment). cutOutputs names the paths the release cut writes,
// which the cross-check does not read.
//
// Everything that decides which paths a gate reads is read from HEAD's tree,
// the commit the carried receipts will name, never from the working tree: the
// release workflow's required gates, the record-lint config's receipts
// directory and the release digest .abcd/config.json declares. The
// comparison is between two commits, so an uncommitted edit to any of them
// cannot narrow what a gate is held to.
//
// It returns an error, moving nothing, when from is not the full sha of a
// commit this clone holds, when from is HEAD itself or not on HEAD's history
// (a carry moves a review forward along one line, never across to another),
// or when the workflow, the record-lint config or git cannot be read. A gate
// whose receipt is absent, unreadable, names another commit or another gate,
// whose reads changed, or for which a receipt naming HEAD already exists, is
// left and says why; the carry never replaces a receipt.
func CarryReceipts(root, from string, cutOutputs CutOutputsAt) (ReceiptCarry, error) {
	c := ReceiptCarry{Gates: []GateCarry{}}
	if !receiptShaRe.MatchString(from) {
		return c, fmt.Errorf("%q is not a full commit sha; carry from the sha the receipts name, the directory under %s", from, reviewsSubdir)
	}
	if typ, err := gitutil.RunCappedAsStored(root, maxGitAnswerBytes, "cat-file", "-t", from); err != nil || typ != "commit" {
		return c, fmt.Errorf("%s names no commit this clone holds, so what its reviewer read cannot be compared", from)
	}
	head, err := gitutil.RunCappedAsStored(root, maxGitAnswerBytes, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return c, err
	}
	if head == from {
		return c, fmt.Errorf("HEAD is %s, which the receipts already name; there is nothing to carry", from)
	}
	earlier, err := gitutil.IsAncestorAsStored(root, from, head)
	if err != nil {
		return c, fmt.Errorf("reading whether %s is an ancestor of HEAD: %w", from, err)
	}
	if !earlier {
		return c, fmt.Errorf("%s is not an ancestor of HEAD (%s): a carry moves a review forward to a later commit on the same line, "+
			"never across to another; carry from the commit the receipts name on HEAD's own history", from, head)
	}
	gate, err := readReleaseGateAt(root, head)
	if err != nil {
		return c, err
	}
	c.Gate, c.From, c.To = gate, from, head
	if !gate.Armed {
		return c, nil
	}
	cfg, err := loadConfigAt(root, head, recordLintConfigPath)
	if err != nil {
		return c, errors.New(ErrReceiptConfig.Error() + ": " + pathFree(err))
	}
	dir, err := receiptsDirOf(root, ArmReceiptGate(cfg, head, gate.Gates).Rules["receipt_gate"])
	if err != nil {
		return c, err
	}
	var outputs []string
	if cutOutputs != nil {
		if outputs, err = cutOutputs(head); err != nil {
			return c, err
		}
	}
	changed, err := changedBetween(root, from, head)
	if err != nil {
		return c, err
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return c, err
	}
	defer r.Close()
	for _, g := range gate.Gates {
		c.Gates = append(c.Gates, carryGate(r, dir, g, from, head, changed, gateReads(g, dir, outputs)))
	}
	return c, nil
}

// receiptsDirOf is the armed gate's receipts directory, slash-separated and
// clean, refused when it would leave root.
func receiptsDirOf(root string, rc RuleConfig) (string, error) {
	dir := rc.ReceiptsDir
	if dir == "" {
		dir = reviewsSubdir
	}
	dir = path.Clean(filepath.ToSlash(dir))
	if err := containedRepoPath(dir); err != nil {
		return "", fmt.Errorf("receipt_gate receipts_dir %s %s", quote(dir), err.Error())
	}
	if err := resolvedInsideRoot(root, filepath.Join(root, filepath.FromSlash(dir))); err != nil {
		return "", fmt.Errorf("receipt_gate receipts_dir %s %s", quote(dir), err.Error())
	}
	return dir, nil
}

// changedBetween is every path that differs between the trees of from and to,
// read as git stores them, in git's order. Renames are two paths, the old and
// the new, so a moved file a gate reads is named on either side.
// --ignore-submodules=none overrides an ignore setting in .gitmodules or the
// config, which would otherwise drop a submodule bumped between the two from
// the list.
func changedBetween(root, from, to string) ([]string, error) {
	out, err := gitutil.RunCappedAsStored(root, maxReceiptStatusBytes,
		"diff", "--name-only", "-z", "--no-renames", "--no-ext-diff", "--no-textconv", "--ignore-submodules=none", from, to, "--")
	if err != nil {
		return nil, fmt.Errorf("comparing %s with HEAD: %w", from, err)
	}
	var paths []string
	for _, p := range strings.Split(out, "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	return paths, nil
}

// beforeCarryWrite, when set by a test, runs between a carry's decision to
// write dst and the write.
var beforeCarryWrite func(dst string)

// carryGate carries one gate's receipt, or says why it was left.
func carryGate(r *os.Root, dir, gate, from, to string, changed []string, reads func(string) bool) GateCarry {
	out := GateCarry{Gate: gate}
	if !receiptGateRe.MatchString(gate) {
		out.Reason = "the gate name is not a safe path component"
		return out
	}
	for _, p := range changed {
		if !reads(p) {
			continue
		}
		if len(out.Changed) < maxCarryChanged {
			out.Changed = append(out.Changed, p)
		} else {
			out.MoreChanged++
		}
	}
	src := dir + "/" + from + "/" + gate + ".json"
	dst := dir + "/" + to + "/" + gate + ".json"
	data, err := fsutil.ReadGuardedInRoot(r, src, maxReceiptBytes)
	switch {
	case os.IsNotExist(err):
		out.Reason = "no receipt at " + src
		return out
	case err != nil:
		out.Reason = src + " cannot be read safely (" + guardedReason(err) + ")"
		return out
	}
	if n := len(out.Changed) + out.MoreChanged; n > 0 {
		out.Reason = "it reads " + strconv.Itoa(n) + " path(s) that changed since " + from +
			"; its reviewer reads them and records its receipt for " + to
		return out
	}
	carried, err := carriedReceipt(data, gate, from, to)
	if err != nil {
		out.Reason = "the receipt at " + src + " " + err.Error()
		return out
	}
	if err := r.MkdirAll(path.Dir(dst), 0o755); err != nil {
		out.Reason = "creating " + path.Dir(dst) + ": " + bareCause(err)
		return out
	}
	if beforeCarryWrite != nil {
		beforeCarryWrite(dst)
	}
	// One exclusive create: the name appears only whole, and never over a
	// receipt that is there, whenever that one was written, so the check and
	// the write cannot be split by another writer.
	if err := fsutil.CreateExclusiveIn(r, dst, carried, 0o644); err != nil {
		if errors.Is(err, fs.ErrExist) {
			out.Reason = "a receipt already names " + to + " at " + dst + ", and a carry never replaces one"
			return out
		}
		out.Reason = "writing " + dst + ": " + bareCause(err)
		return out
	}
	out.Carried, out.Path = true, dst
	if err := r.Remove(src); err != nil {
		out.Reason = "the receipt for " + from + " could not be removed (" + bareCause(err) + "); remove " + src + " by hand"
		return out
	}
	// The directory goes with its last receipt; one still holding another
	// gate's receipt, or anything else, stays.
	_ = r.Remove(dir + "/" + from)
	return out
}

// carriedReceipt is the receipt data rewritten to name to: its subject's
// gitCommit is to, and carriedFrom names the commit its reviewer read — the
// first one, when the receipt was carried before. The receipt must parse
// under the gate's own reading (no repeated key), name from, and attest gate;
// every other field is kept as it was.
func carriedReceipt(data []byte, gate, from, to string) ([]byte, error) {
	if err := jsonstrict.NoDuplicateKeys(data); err != nil {
		return nil, errors.New("is refused: " + err.Error())
	}
	var rc receipt
	if err := json.Unmarshal(data, &rc); err != nil {
		return nil, errors.New("is malformed JSON: " + err.Error())
	}
	if rc.Subject.Digest.GitCommit != from {
		return nil, fmt.Errorf("names %s, not %s, so it is no review of %s", quote(rc.Subject.Digest.GitCommit), from, from)
	}
	if strings.TrimSpace(rc.Policy.Detector) != gate {
		return nil, fmt.Errorf("attests detector %s, not %s", quote(rc.Policy.Detector), gate)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil {
		return nil, errors.New("is malformed JSON: " + err.Error())
	}
	subjectKey := foldKey(top, "subject")
	var subject map[string]json.RawMessage
	if err := json.Unmarshal(top[subjectKey], &subject); err != nil {
		return nil, errors.New("has a subject that is not an object")
	}
	digestKey := foldKey(subject, "digest")
	var digest map[string]json.RawMessage
	if err := json.Unmarshal(subject[digestKey], &digest); err != nil {
		return nil, errors.New("has a subject digest that is not an object")
	}
	digest[foldKey(digest, "gitCommit")] = json.RawMessage(strconv.Quote(to))
	var err error
	if subject[digestKey], err = json.Marshal(digest); err != nil {
		return nil, err
	}
	if top[subjectKey], err = json.Marshal(subject); err != nil {
		return nil, err
	}
	if _, ok := top[foldKey(top, "carriedFrom")]; !ok {
		top["carriedFrom"] = json.RawMessage(strconv.Quote(from))
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(top); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// foldKey is the key of m equal to name under Unicode case folding, as
// encoding/json binds one, or name itself when m has none. The receipt has
// passed the duplicate-key check, so there is at most one.
func foldKey(m map[string]json.RawMessage, name string) string {
	for k := range m {
		if strings.EqualFold(k, name) {
			return k
		}
	}
	return name
}
