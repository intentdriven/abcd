package runner

// cellredact.go takes the key a cell was handed out of everything its launch
// leaves behind. The model under test can read its harness's environment and
// repeat what it finds, and a secret scanner knows only the shapes it was
// taught, so abcd, which holds the value, looks for that value.
//
// What a copy writes in its own clone is not this file's: that is screened by
// shape alone when it is handed back (iss-2612161502123022).

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// keyRedacted stands where the key was: plain, so an event stays an event.
const keyRedacted = "[key redacted]"

// minKeyRedacted is the shortest value taken out. A server on this machine that
// checks no key is commonly given a word for one ("ollama"), which is no secret
// and stands in paths and model names a transcript is checked for; a shorter
// value for any other address is handed to no cell (cellKey).
const minKeyRedacted = 8

// maxKeyedAnswerBytes bounds the answer's file as it is read for the key.
const maxKeyedAnswerBytes = 16 << 20

// quotedRe is a string as JSON writes one.
var quotedRe = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)

// forms are the key as it stands and as JSON writes it, with and without the
// characters HTML reserves escaped.
func (k *handedKey) forms() []string {
	out := []string{k.value}
	for _, html := range []bool{true, false} {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(html)
		if enc.Encode(k.value) == nil {
			out = append(out, strings.Trim(strings.TrimSpace(b.String()), `"`))
		}
	}
	return out
}

// clean is s with the key taken out.
func (k *handedKey) clean(s string) string {
	if len(k.value) < minKeyRedacted {
		return s
	}
	for _, form := range k.forms() {
		s = strings.ReplaceAll(s, form, keyRedacted)
	}
	return s
}

// left reports whether text, already cleaned, still holds the key to a reader
// of JSON: spelled with escapes JSON does not need, at any depth of one
// document quoted in another.
func (k *handedKey) left(text string) bool {
	if len(k.value) < minKeyRedacted {
		return false
	}
	if strings.Contains(text, k.value) {
		return true
	}
	if !strings.Contains(text, `\u`) && !strings.Contains(text, `\/`) {
		return false
	}
	for _, quoted := range quotedRe.FindAllString(text, -1) {
		var s string
		if strings.Contains(quoted, `\`) && json.Unmarshal([]byte(quoted), &s) == nil && k.left(s) {
			return true
		}
	}
	return false
}

// cleanAnswer is ans with the key taken out of every word the harness wrote.
func (k *handedKey) cleanAnswer(ans Answer) Answer {
	for _, s := range []*string{&ans.Text, &ans.Model, &ans.SessionID, &ans.ServedProvider, &ans.FinishReason, &ans.HarnessVersion} {
		*s = k.clean(*s)
	}
	ans.ServedModels = k.cleanAll(ans.ServedModels)
	return ans
}

func (k *handedKey) cleanAll(in []string) []string {
	if in == nil {
		return nil
	}
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = k.clean(s)
	}
	return out
}

// cleanedErr is an error the key was taken out of: its text, the failure it
// wrapped, cleaned too, nil for none, and what errors.Is reads of it as it was.
type cleanedErr struct {
	text string
	fl   *Failure
	was  error
}

func (e *cleanedErr) Error() string        { return e.text }
func (e *cleanedErr) Is(target error) bool { return errors.Is(e.was, target) }
func (e *cleanedErr) As(target any) bool {
	fl, ok := target.(**Failure)
	if ok && e.fl != nil {
		*fl = e.fl
	}
	return ok && e.fl != nil
}

// cleanErr is err with the key taken out of its text, a failure staying one,
// wrapped or not.
func (k *handedKey) cleanErr(err error) error {
	if err == nil {
		return nil
	}
	if fl, ok := err.(*Failure); ok {
		f := *fl
		f.Detail = k.clean(f.Detail)
		if fl.Seen != nil {
			seen := *fl.Seen
			seen.Shape, seen.Stderr, seen.APIStatus = k.cleanAll(seen.Shape), k.clean(seen.Stderr), k.clean(seen.APIStatus)
			f.Seen = &seen
		}
		return &f
	}
	if text := k.clean(err.Error()); text != err.Error() {
		out := &cleanedErr{text: text, was: err}
		var fl *Failure
		if errors.As(err, &fl) {
			out.fl, _ = k.cleanErr(fl).(*Failure)
		}
		return out
	}
	return err
}

// cleanFile takes the key out of the answer's file at path, replacing it, and
// reports whether it could not: one that still holds the key is removed, and
// one that cannot be read whole as a plain file is left for its reader to
// refuse. No file is no answer, which is the validator's to say.
func (k *handedKey) cleanFile(path string) (bad bool) {
	raw, err := fsutil.ReadGuarded(path, maxKeyedAnswerBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return false
	}
	if err != nil {
		return true
	}
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return true
	}
	defer root.Close()
	text := k.clean(string(raw))
	if k.left(text) {
		_ = root.Remove(filepath.Base(path))
		return true
	}
	return text != string(raw) && fsutil.WriteFileAtomicInRoot(root, filepath.Base(path), []byte(text), 0o600) != nil
}

// takeOut is what a launch of runner that was handed the key returned, with the
// key taken out of it and of the answer's file at req.Receipt. What would
// still show it is not kept, and an answer that came with it is the cell's
// failure: the model wrote it so.
func (k *handedKey) takeOut(runner string, req Request, ans Answer, transcript []byte, err error) (Answer, []byte, error) {
	ans, err = k.cleanAnswer(ans), k.cleanErr(err)
	text, what := k.clean(string(transcript)), ""
	if k.left(text) {
		text, what = "", "transcript"
	}
	if k.cleanFile(req.Receipt) {
		what = "answer"
	}
	if what != "" && err == nil {
		err = fail(runner, ReasonInvalid, "the key the cell was handed could not be taken out of its %s, so neither is kept", what)
	}
	return ans, []byte(text), err
}
