package loop

// drain_wordings.go is a hand-back's candidate wordings (spc-2610040741034208
// step 8): with a yes, the drain's judge may propose up to
// MaxCandidateWordings wordings for what the hand-back needs a person to
// word, and the drain keeps them for the dashboard to offer, so the person
// can answer by choosing one. A judge's text is model output: each wording is
// held to MaxCandidateWordingBytes and kept as one line, its control, bidi
// and zero-width runes masked.
//
// They are kept beside the drain's state, in DrainWordingsRel, each under its
// hand-back's issue and the time it was routed, and not in drain.json: the
// installed release reads that file too, strictly and to its own schema
// version, and a field it does not know would make it refuse the drain. The
// spot-check store's hand-back record, which is meant to reach origin, never
// carries them (spotcheckHandBack).

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// MaxCandidateWordings is the most wordings a judge may propose for one
// hand-back.
const MaxCandidateWordings = 3

// MaxCandidateWordingBytes caps one wording, in bytes.
const MaxCandidateWordingBytes = 200

// DrainWordingsRel is where the drain keeps its hand-backs' candidate
// wordings, beside its state.
const DrainWordingsRel = RunRelDir + "/drain-wordings.json"

// drainWordingsSchemaVersion is that file's shape.
const drainWordingsSchemaVersion = 1

// maxWordedHandBacks bounds the hand-backs the file keeps; the oldest go
// first.
const maxWordedHandBacks = 100

// maxDrainWordingsBytes caps the file's read. The file is written without
// HTML escaping, so a kept wording takes at most twice its bytes once JSON
// escapes its quotes and backslashes (its control runes are masked before),
// and every hand-back the file keeps, at both caps, fits with room for its
// keys: 100 x 3 x 400 bytes is 120 KiB.
const maxDrainWordingsBytes = 256 << 10

// drainWordings is the file: the drain the wordings belong to, by when it
// started, and each worded hand-back, oldest first.
type drainWordings struct {
	SchemaVersion int                `json:"schema_version"`
	Drain         time.Time          `json:"drain"`
	HandBacks     []handBackWordings `json:"hand_backs"`
}

// handBackWordings is one hand-back's wordings, under its issue and the time
// it was routed (DrainRoute.At).
type handBackWordings struct {
	Issue    string    `json:"issue"`
	At       time.Time `json:"at"`
	Wordings []string  `json:"wordings"`
}

// wordingsGap names what is wrong with the wordings an answer proposes, ""
// when nothing is. Wordings come only with a yes, at most
// MaxCandidateWordings, each present and within MaxCandidateWordingBytes. The
// values are the judge's, so a refused one is described, never quoted.
func wordingsGap(answer string, wordings []string) string {
	if len(wordings) == 0 {
		return ""
	}
	if answer != JudgementYes {
		return "no wordings with no: only a yes hands anything back to word"
	}
	if len(wordings) > MaxCandidateWordings {
		return fmt.Sprintf("wordings, at most %d (it proposes %d)", MaxCandidateWordings, len(wordings))
	}
	for _, w := range wordings {
		if strings.TrimSpace(w) == "" || len(w) > MaxCandidateWordingBytes {
			return fmt.Sprintf("wordings, each present and within %d bytes", MaxCandidateWordingBytes)
		}
	}
	return ""
}

// keptWordings are the wordings as the drain keeps them: each one line, its
// whitespace runs collapsed, every control, bidi or zero-width rune and line
// separator masked. nil for none.
func keptWordings(wordings []string) []string {
	if len(wordings) == 0 {
		return nil
	}
	out := make([]string, 0, len(wordings))
	for _, w := range wordings {
		out = append(out, strings.Join(strings.Fields(termsafe.SanitizeLine(w)), " "))
	}
	return out
}

// wordingsWritten reports whether ws are as the drain writes them: within the
// caps, each present and already as keptWordings leaves it.
func wordingsWritten(ws []string) bool {
	if len(ws) == 0 || len(ws) > MaxCandidateWordings {
		return false
	}
	for _, w := range ws {
		if w == "" || len(w) > MaxCandidateWordingBytes || keptWordings([]string{w})[0] != w {
			return false
		}
	}
	return true
}

// keepWordings keeps wordings, as keptWordings left them, for the hand-back r
// the drain st routed, beside the drain's state; none keeps nothing. A file
// another drain left, or one the drain cannot read back, is started afresh.
// It never fails the move: what it could not keep, or a file it started
// afresh because it could not read it back, is said in the clause it
// returns, "" when all is kept.
func keepWordings(repoRoot string, st DrainState, r DrainRoute, wordings []string) string {
	if len(wordings) == 0 || r.At == nil {
		return ""
	}
	var notes []string
	f, err := readWordings(repoRoot)
	if err != nil {
		notes = append(notes, "the candidate wordings file could not be read back, so it was started afresh and the drain's earlier hand-backs' wordings are gone")
	}
	if err != nil || !f.Drain.Equal(st.StartedAt) {
		f = drainWordings{}
	}
	f.SchemaVersion, f.Drain = drainWordingsSchemaVersion, st.StartedAt
	f.HandBacks = append(f.HandBacks, handBackWordings{Issue: r.Issue, At: *r.At, Wordings: wordings})
	if over := len(f.HandBacks) - maxWordedHandBacks; over > 0 {
		f.HandBacks = slices.Delete(f.HandBacks, 0, over)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err = enc.Encode(f)
	if err == nil {
		err = func() error {
			root, err := os.OpenRoot(repoRoot)
			if err != nil {
				return err
			}
			defer root.Close()
			return fsutil.WriteFileAtomicInRoot(root, DrainWordingsRel, buf.Bytes(), filePerm)
		}()
	}
	if err != nil {
		notes = append(notes, "the judge's candidate wordings were not kept: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	return strings.Join(notes, "; ")
}

// readWordings reads the file strictly; an absent one is empty. A file git
// tracks, one past maxDrainWordingsBytes, one that does not parse, or one
// holding a hand-back or a wording the drain never writes is an error.
func readWordings(repoRoot string) (drainWordings, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return drainWordings{}, err
	}
	defer root.Close()
	data, err := localtier.ReadInRoot(root, DrainWordingsRel, maxDrainWordingsBytes)
	if errors.Is(err, os.ErrNotExist) {
		return drainWordings{}, nil
	}
	if err != nil {
		return drainWordings{}, err
	}
	var f drainWordings
	if err := jsonstrict.Decode(data, &f); err != nil || f.SchemaVersion != drainWordingsSchemaVersion {
		return drainWordings{}, fmt.Errorf("%s does not parse as the drain's candidate wordings", DrainWordingsRel)
	}
	if len(f.HandBacks) > maxWordedHandBacks || slices.ContainsFunc(f.HandBacks, func(h handBackWordings) bool {
		return !validIssueKey(h.Issue) || h.At.IsZero() || !wordingsWritten(h.Wordings)
	}) {
		return drainWordings{}, fmt.Errorf("%s holds a hand-back's wordings the drain never writes", DrainWordingsRel)
	}
	return f, nil
}

// handBackWordingsOf is the candidate wordings kept for the hand-back r of
// the drain st, nil when none were kept. A file the drain never writes is an
// error.
func handBackWordingsOf(repoRoot string, st DrainState, r DrainRoute) ([]string, error) {
	f, err := readWordings(repoRoot)
	if err != nil || r.At == nil || !f.Drain.Equal(st.StartedAt) {
		return nil, err
	}
	for i := len(f.HandBacks) - 1; i >= 0; i-- {
		if h := f.HandBacks[i]; h.Issue == r.Issue && h.At.Equal(*r.At) {
			return h.Wordings, nil
		}
	}
	return nil, nil
}

// wordingDigest is a kept wording's digest, as the answers log binds a chosen
// wording to it (autonomy.Answer.Digest): the first 16 hex digits of the
// SHA-256 of the wording's stored text.
func wordingDigest(w string) string {
	sum := sha256.Sum256([]byte(w))
	return hex.EncodeToString(sum[:8])
}

// chosenWording is the wording numbered n (from 1) among those kept for the
// hand-back r of the drain st, refused unless the hand-back kept wordings,
// n is one of them, and the wording there is still the one digest names: a
// choice recorded against a list that has since changed, or that was never
// offered, is never read back as another wording.
func chosenWording(repoRoot string, st DrainState, r DrainRoute, n int, digest string) (string, error) {
	ws, err := handBackWordingsOf(repoRoot, st, r)
	if err != nil {
		return "", err
	}
	if n < 1 || n > len(ws) {
		return "", fmt.Errorf("the hand-back over %s kept %d candidate wording(s), so wording %d was never offered", r.Issue, len(ws), n)
	}
	if wordingDigest(ws[n-1]) != digest {
		return "", fmt.Errorf("wording %d of the hand-back over %s is not the one chosen: it changed after the choice", n, r.Issue)
	}
	return ws[n-1], nil
}
