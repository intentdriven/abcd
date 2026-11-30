package docfidelity

// apply.go — draft and apply, review after (itd-60 ruling). The judge returns
// a verdict and the edits the reviewer drafted; this is the distinct writer
// that applies them to the brief in the shipping change's working tree and
// records a review flag the product thinker reads. A judge that writes is a
// judge whose output depends on who ran it, so nothing here is reached by
// Judge, and nothing in Judge writes.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// FlagsPath is the review-flag ledger: every drafted edit the gate applied,
// kept until the product thinker has read it and removes its entry. It is in
// the shared working tier, so the flag travels in the change's own diff.
const FlagsPath = ".abcd/work/brief-review-flags.json"

// chapterNameRe is a chapter's file name: one path component, no traversal.
var chapterNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*\.md$`)

// chapterFile is the one parse of a brief chapter named by a verdict, shared
// by Record, by Apply and by the gate's reading of a saved review, so a verdict
// the recorder accepts is one the applier can write (iss-2609302306153318). It
// admits the chapter's file name (`17-guard.md`), the same name under the
// surfaces directory (`04-surfaces/17-guard.md`) and under its repo-relative
// path (ChaptersDir + `/17-guard.md`), and returns the file name; anything
// else, a traversal or a nested path included, is refused.
func chapterFile(chapter string) (string, error) {
	name := chapter
	for _, dir := range []string{ChaptersDir, path.Base(ChaptersDir)} {
		if rest, ok := strings.CutPrefix(name, dir+"/"); ok {
			name = rest
			break
		}
	}
	if !chapterNameRe.MatchString(name) {
		return "", fmt.Errorf("the chapter %q is not a chapter file under %s: name it as `17-guard.md` or `%s/17-guard.md`",
			chapter, ChaptersDir, path.Base(ChaptersDir))
	}
	return name, nil
}

type flagFile struct {
	SchemaVersion int    `json:"schema_version"`
	Flags         []Flag `json:"flags"`
}

// readFlags reads the flag ledger inside an os.Root on root.
func readFlags(root string) ([]Flag, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", FlagsPath, err)
	}
	defer r.Close()
	data, err := fsutil.ReadGuardedInRoot(r, FlagsPath, maxPayloadBytes)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", FlagsPath, err)
	}
	var f flagFile
	if err := jsonstrict.Decode(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", FlagsPath, err)
	}
	if f.SchemaVersion != 1 {
		return nil, fmt.Errorf("%s: schema_version %d, want 1", FlagsPath, f.SchemaVersion)
	}
	return f.Flags, nil
}

// Apply writes each edit into its chapter and records one flag per edit,
// naming the reviewed commit. Every edit is checked before anything is
// written: a chapter outside the surfaces directory, a sentence or replacement
// that is not one bounded line, or a sentence the chapter does not carry
// exactly once, refuses the whole apply and writes nothing. Every chapter and
// the flag ledger are read and written inside an os.Root on root, so a
// directory on the way that links out of the repository is an error, not a
// file read or written elsewhere.
//
// Apply is idempotent (iss-2611040337050157): an edit the chapter already
// carries (carriesEdit, the rule the gate's applied reads by too) is not
// written again, and a flag the ledger already holds for the same chapter,
// sentence, replacement and commit is not recorded twice. A replacement that
// begins with its sentence still carries that sentence once applied, so
// without the first rule a second run doubles the clause. The replacement is
// part of a flag's identity, so every edit Apply writes has a flag naming it,
// a second, different edit to the same sentence included. An apply with
// nothing left writes nothing, and the flags it returns are the ones it added.
func Apply(root string, edits []Edit, commit string, at time.Time) ([]Flag, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	next := map[string]string{}
	changed := map[string]bool{}
	edits = append([]Edit(nil), edits...)
	for i := range edits {
		name, err := chapterFile(edits[i].Chapter)
		if err != nil {
			return nil, fmt.Errorf("the edit's chapter: %w", err)
		}
		edits[i].Chapter = name
	}
	for _, e := range edits {
		if e.Sentence == "" || e.Replacement == "" {
			return nil, fmt.Errorf("the edit to %s carries no sentence or no replacement", e.Chapter)
		}
		for what, text := range map[string]string{"sentence": e.Sentence, "replacement": e.Replacement} {
			if err := checkLine(what, text); err != nil {
				return nil, fmt.Errorf("the edit to %s: %w", e.Chapter, err)
			}
		}
		text, ok := next[e.Chapter]
		if !ok {
			data, err := fsutil.ReadGuardedInRoot(r, ChaptersDir+"/"+e.Chapter, maxChapterBytes)
			if err != nil {
				return nil, fmt.Errorf("reading %s/%s: %w", ChaptersDir, e.Chapter, err)
			}
			text = string(data)
			next[e.Chapter] = text
		}
		if carriesEdit(text, e.Sentence, e.Replacement) {
			continue
		}
		switch n := strings.Count(text, e.Sentence); n {
		case 1:
		case 0:
			return nil, fmt.Errorf("%s does not carry the sentence %q, so the drafted edit has nothing to replace", e.Chapter, e.Sentence)
		default:
			return nil, fmt.Errorf("%s carries the sentence %q %d times, so which one is false is not known", e.Chapter, e.Sentence, n)
		}
		next[e.Chapter] = strings.Replace(text, e.Sentence, e.Replacement, 1)
		changed[e.Chapter] = true
	}
	existing, err := readFlags(root)
	if err != nil {
		return nil, err
	}
	type flagKey struct{ chapter, sentence, replacement, commit string }
	held := map[flagKey]bool{}
	for _, f := range existing {
		held[flagKey{f.Chapter, f.Sentence, f.Replacement, f.Commit}] = true
	}
	var added []Flag
	for _, e := range edits {
		k := flagKey{e.Chapter, e.Sentence, e.Replacement, commit}
		if held[k] {
			continue
		}
		held[k] = true
		added = append(added, Flag{Chapter: e.Chapter, Sentence: e.Sentence, Replacement: e.Replacement,
			Evidence: e.Evidence, Commit: commit, Applied: at.UTC().Format(time.RFC3339)})
	}
	if len(changed) == 0 && len(added) == 0 {
		return nil, nil
	}
	data, err := json.MarshalIndent(flagFile{SchemaVersion: 1, Flags: append(existing, added...)}, "", "  ")
	if err != nil {
		return nil, err
	}
	for chapter := range changed {
		if err := fsutil.WriteFileAtomicPreserveModeInRoot(r, ChaptersDir+"/"+chapter, []byte(next[chapter])); err != nil {
			return nil, err
		}
	}
	if len(added) > 0 {
		if err := fsutil.WriteFileAtomicInRoot(r, FlagsPath, append(data, '\n'), 0o644); err != nil {
			return nil, err
		}
	}
	return added, nil
}

// carriesEdit reports whether a chapter's text carries an edit already: the
// replacement stands in it, and every instance of the sentence lies inside an
// instance of the replacement. A sentence standing outside every replacement
// is still to be replaced (or is ambiguous, which Apply's count refuses). It
// is the one rule both Apply's skip and the gate's applied read, so the gate
// never points at an apply that has nothing left to do.
func carriesEdit(text, sentence, replacement string) bool {
	spans := occurrences(text, replacement)
	if len(spans) == 0 {
		return false
	}
	for _, at := range occurrences(text, sentence) {
		inside := false
		for _, r := range spans {
			if at >= r && at+len(sentence) <= r+len(replacement) {
				inside = true
				break
			}
		}
		if !inside {
			return false
		}
	}
	return true
}

// occurrences returns the offset of every instance of sub in text, overlapping
// instances included.
func occurrences(text, sub string) []int {
	var at []int
	for i := 0; ; {
		j := strings.Index(text[i:], sub)
		if j < 0 {
			return at
		}
		at = append(at, i+j)
		i += j + 1
	}
}

// Request is what an unattended routine hands the delegated reviewer, the way
// `launch ship` hands the changelog composer its request block: the commit to
// review, the population whose delivery is judged, the chapters to read, and
// the verb that saves the verdict.
type Request struct {
	Commit     string   `json:"commit"`
	Population []string `json:"population"`
	Chapters   []string `json:"chapters"`
	RecordWith string   `json:"record_with"`
	Shape      string   `json:"verdict_shape"`
}

// VerdictShape is the payload `abcd docs fidelity record` accepts.
const VerdictShape = `{"verificationResult": "PROMOTE|HOLD|INCONCLUSIVE", "judgeModel": "<pinned model id>", ` +
	`"tier": "full|shallow", "failing": [{"doc": "brief|public", "chapter": "<04-surfaces file or public doc>", ` +
	`"sentence": "<the false sentence, verbatim, from one line>", "replacement": "<drafted correction, optional>", ` +
	`"evidence": "<file:line showing the divergence>", "disposition": "confirmed"}]}`

// NewRequest composes the reviewer's request for commit.
func NewRequest(commit string, in Inputs) Request {
	chapters := make([]string, 0, len(in.Chapters))
	for name := range in.Chapters {
		chapters = append(chapters, ChaptersDir+"/"+name)
	}
	sort.Strings(chapters)
	return Request{Commit: commit, Population: append([]string{}, in.Population...), Chapters: chapters,
		RecordWith: "abcd docs fidelity record --verdict-json <file|->", Shape: VerdictShape}
}

// replacementKeyRe finds each flag's "replacement" key in the flags file. A
// quote inside a JSON string is escaped, so the pattern matches keys only, in
// the order the flags decode in.
var replacementKeyRe = regexp.MustCompile(`"replacement"\s*:`)

// UnlandedFlags reports each review flag whose replacement no line of its
// chapter contains (iss-2610050259233425): Apply flags the drafted
// replacement, and a sentence tidied by hand before the commit leaves the flag
// naming text the brief does not carry, so the record of what the product
// thinker must read is wrong. A flag records the sentence as committed; one
// that does not is returned, on its replacement's line in the flags file, for
// record-lint's brief_flag_landed rule (registered through
// lint.SetBriefFlagCheck). No flags file is no flag; a flags file that cannot
// be read is an error, never an empty report.
func UnlandedFlags(root string) ([]lint.BriefFlagMiss, error) {
	flags, err := readFlags(root)
	if err != nil || len(flags) == 0 {
		return nil, err
	}
	data, err := fsutil.ReadGuarded(filepath.Join(root, FlagsPath), maxPayloadBytes)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", FlagsPath, err)
	}
	keys := replacementKeyRe.FindAllIndex(data, -1)
	chapters := map[string][]string{}
	var misses []lint.BriefFlagMiss
	for i, fl := range flags {
		line := 1
		if len(keys) == len(flags) {
			line += strings.Count(string(data[:keys[i][0]]), "\n")
		}
		why := ""
		name, err := chapterFile(fl.Chapter)
		switch {
		case fl.Replacement == "":
			why = "is empty, so it names no sentence of the brief"
		case err != nil:
			why = "sits in no chapter: " + err.Error()
		default:
			lines, ok := chapters[name]
			if !ok {
				text, err := fsutil.ReadGuarded(filepath.Join(root, ChaptersDir, name), maxChapterBytes)
				if err != nil && !errors.Is(err, os.ErrNotExist) {
					return nil, fmt.Errorf("reading %s/%s: %w", ChaptersDir, name, err)
				}
				lines = strings.Split(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n")
				if err != nil {
					lines = nil
				}
				chapters[name] = lines
			}
			if lines == nil {
				why = "sits in no chapter: " + ChaptersDir + "/" + name + " does not exist"
				break
			}
			landed := false
			for _, l := range lines {
				if strings.Contains(l, fl.Replacement) {
					landed = true
					break
				}
			}
			if !landed {
				why = "no line of " + ChaptersDir + "/" + name + " contains"
			}
		}
		if why != "" {
			misses = append(misses, lint.BriefFlagMiss{File: FlagsPath, Line: line, Chapter: fl.Chapter,
				Replacement: fl.Replacement, Why: why})
		}
	}
	return misses, nil
}
