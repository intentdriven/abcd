package source

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/intentdriven/abcd/internal/core/banlist"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The person's two answers to whether an item is confidential: the flags
// --private and --public, and the values of the class question. A private item
// is stored under the confidential class, whose folder and field keep that name
// (spc-2610100613109045, decision 9).
const (
	AnswerPrivate = "private"
	AnswerPublic  = "public"
	// AnswerLater is the class question's way to decide later: it files nothing.
	AnswerLater = "later"
)

// ClassFor resolves the person's answer to the stored class. ok is false for
// any other answer, deciding later included: the class is the person's to
// give, and nothing here supplies one in its place.
func ClassFor(answer string) (class string, ok bool) {
	switch answer {
	case AnswerPrivate:
		return ClassConfidential, true
	case AnswerPublic:
		return ClassPublic, true
	}
	return "", false
}

// ClassQuestion is the one question a front door puts when the person adding
// an item did not say whether it is confidential (A13 of itd-2610090831227812).
// It names neither the key nor the title: either may hold a confidential
// string, and the key has not been checked against the title yet.
func ClassQuestion() question.Question {
	return question.Question{
		ID:   "library.class",
		Chip: "Library",
		Material: []question.Block{
			{Kind: question.KindParagraph, Text: "This item has no class yet. abcd files each item private or public, once."},
			{Kind: question.KindList, Items: []string{
				"private: filed under confidential/, consulted but never cited",
				"public: filed under public/, citable once its permission allows",
			}},
		},
		Ask: "Is this item private or public?",
		Options: []question.Option{
			{Value: AnswerPrivate, Label: "Private",
				Meaning: "Filed under confidential/ and never cited. Its title and aliases become banned phrases in each repository you sync."},
			{Value: AnswerPublic, Label: "Public",
				Meaning: "Filed under public/. It may be cited once its permission allows."},
		},
		Later: question.Option{Value: AnswerLater, Label: question.Default.LaterLabels[0],
			Meaning: "Adds nothing. Run the command again with --private or --public."},
		Choice:      true,
		Now:         "nothing is added until you answer",
		ChangeLater: "library declassify makes a private item public once published",
	}
}

// AddRequest registers one source. Class is required and has no default: the
// classification is declared once, at ingestion, and a forgotten flag must not file
// a confidential document as public.
type AddRequest struct {
	Corpus string
	Key    string
	Title  string
	// Type is the CSL item type; "document" when empty.
	Type  string
	Class string
	// Permission is the permission_status; by class when empty (confidential:
	// no-public-citation, public: citable).
	Permission string
	Authors    []Name
	Year       int
	Venue      string
	URL        string
	Keywords   []string
	Aliases    []string
	BanAuthors bool
	// Original is the document to store (any format); Text is its extracted text.
	// A Markdown or plain-text original is its own text.
	Original string
	Text     string
}

// AddResult is what a registration or a declassification did, named by key.
type AddResult struct {
	Key        string   `json:"key"`
	Class      string   `json:"class"`
	Permission string   `json:"permission_status"`
	Folder     string   `json:"folder"`
	Files      []string `json:"files"`
}

// maxDocumentBytes caps a stored original or text (trust boundary).
const maxDocumentBytes = 512 << 20

var (
	cslTypeRe = regexp.MustCompile(`^[a-z][a-z_-]{0,39}$`)
	extRe     = regexp.MustCompile(`^\.[a-z0-9]{1,8}$`)
)

// textExts are originals that are their own extracted text.
var textExts = []string{".md", ".markdown", ".txt"}

// oneLine reports whether s is non-empty after trimming and holds no line break.
func oneLine(s string) bool {
	return strings.TrimSpace(s) != "" && !strings.ContainsAny(s, "\r\n")
}

// Add registers a document: the CSL-JSON entry with its custom block, the original
// and its extracted text under <class>/<key>/, committed in the corpus repository.
// Every check runs before the first write, and no refusal quotes a title, alias or
// author.
func Add(req AddRequest) (AddResult, error) {
	c, err := loadCorpus(req.Corpus)
	if err != nil {
		return AddResult{}, err
	}
	entry, text, ext, err := validateAdd(c, req)
	if err != nil {
		return AddResult{}, err
	}

	res := AddResult{Key: entry.ID, Class: req.Class, Permission: entry.Custom.PermissionStatus,
		Folder: req.Class + "/" + entry.ID, Files: []string{}}
	err = withLock(c.Dir, func() error {
		// Re-read under the lock: a concurrent add of the same key loses here.
		fresh, err := loadCorpus(c.Dir)
		if err != nil {
			return err
		}
		if _, dup := fresh.Lookup(entry.ID); dup || len(fresh.folders[entry.ID]) > 0 {
			return fmt.Errorf("%w: %q", ErrDuplicateSource, entry.ID)
		}
		before, err := os.ReadFile(filepath.Join(c.Dir, SourcesFile))
		if err != nil {
			return err
		}
		folder := filepath.Join(c.Dir, req.Class, entry.ID)
		rollback := func() {
			_ = os.RemoveAll(folder)
			_ = fsutil.WriteFileAtomic(filepath.Join(c.Dir, SourcesFile), before, 0o600)
			_, _ = corpusGit(c.Dir, "reset", "-q", "--", SourcesFile, res.Folder)
		}
		if err := os.MkdirAll(folder, 0o700); err != nil {
			return fmt.Errorf("%w: cannot create %s: %v", ErrCorpusInvalid, res.Folder, err)
		}
		if req.Original != "" {
			name := "original" + ext
			if err := copyFile(req.Original, filepath.Join(folder, name)); err != nil {
				rollback()
				return err
			}
			res.Files = append(res.Files, res.Folder+"/"+name)
		}
		body := "---\nkey: " + entry.ID + "\n---\n\n" + text
		if text != "" && !strings.HasSuffix(body, "\n") {
			body += "\n"
		}
		if err := fsutil.WriteFileAtomic(filepath.Join(folder, TextFile), []byte(body), 0o600); err != nil {
			rollback()
			return err
		}
		res.Files = append(res.Files, res.Folder+"/"+TextFile)
		raw, err := json.Marshal(entry)
		if err != nil {
			rollback()
			return err
		}
		if err := writeSources(c.Dir, append(fresh.raw, raw)); err != nil {
			rollback()
			return err
		}
		if err := commit(c.Dir, "source: add "+entry.ID+" ("+req.Class+")", SourcesFile, res.Folder); err != nil {
			rollback()
			return err
		}
		return nil
	})
	if err != nil {
		return AddResult{}, err
	}
	return res, nil
}

// validateAdd checks a registration and builds its entry, the text to store, and
// the original's extension.
func validateAdd(c *Corpus, req AddRequest) (Entry, string, string, error) {
	bad := func(format string, a ...any) error {
		return fmt.Errorf("%w: "+format, append([]any{ErrInvalidEntry}, a...)...)
	}
	if !keyRe.MatchString(req.Key) {
		return Entry{}, "", "", bad("the key is not a source key (lowercase letters, digits, '.', '_' or '-', at most 64; the value is withheld)")
	}
	if req.Class != ClassConfidential && req.Class != ClassPublic {
		return Entry{}, "", "", bad("declare the class — private or public; it is decided once, here, and never defaulted")
	}
	if !oneLine(req.Title) {
		return Entry{}, "", "", bad("the title is empty or spans lines")
	}
	typ := req.Type
	if typ == "" {
		typ = "document"
	}
	if !cslTypeRe.MatchString(typ) {
		return Entry{}, "", "", bad("the CSL type %q is not a CSL type name", typ)
	}
	conf := req.Class == ClassConfidential
	perm := req.Permission
	if perm == "" {
		perm = PermissionCitable
		if conf {
			perm = PermissionNoPublicCitation
		}
	}
	if !validPermission(perm) {
		return Entry{}, "", "", bad("permission status %q is not one of %s", perm, strings.Join(Permissions, ", "))
	}
	if conf && perm == PermissionCitable {
		return Entry{}, "", "", bad("a confidential source cannot be citable; register it public, or declassify it when it is published")
	}
	for i, a := range req.Aliases {
		if !oneLine(a) {
			return Entry{}, "", "", bad("alias %d is empty or spans lines", i+1)
		}
	}
	for i, k := range req.Keywords {
		if !oneLine(k) {
			return Entry{}, "", "", bad("keyword %d is empty or spans lines", i+1)
		}
	}
	for i, n := range req.Authors {
		if nameText(n) == "" || strings.ContainsAny(n.Family+n.Given+n.Literal, "\r\n") {
			return Entry{}, "", "", bad("author %d is empty or spans lines", i+1)
		}
	}
	if req.URL != "" && !oneLine(req.URL) {
		return Entry{}, "", "", bad("the URL spans lines")
	}
	if req.Venue != "" && !oneLine(req.Venue) {
		return Entry{}, "", "", bad("the venue spans lines")
	}
	if req.Year != 0 && (req.Year < 1000 || req.Year > 9999) {
		return Entry{}, "", "", bad("the year %d is not a four-digit year", req.Year)
	}
	if req.BanAuthors && !conf {
		return Entry{}, "", "", bad("ban-authors applies to a confidential source only")
	}

	entry := Entry{ID: req.Key, Type: typ, Title: strings.TrimSpace(req.Title), Author: req.Authors,
		ContainerTitle: req.Venue, URL: req.URL,
		Custom: Custom{Confidential: conf, PermissionStatus: perm, Keywords: trimAll(req.Keywords),
			Aliases: trimAll(req.Aliases), BanAuthors: req.BanAuthors}}
	if req.Year != 0 {
		entry.Issued = &Date{DateParts: [][]int{{req.Year}}}
	}
	if conf {
		// Every string the ban will carry must project now: a phrase the guard cannot
		// hold would otherwise surface at the next sync as a refusal of the whole corpus.
		if _, err := projectEntry(entry); err != nil {
			return Entry{}, "", "", err
		}
		if field := identifyingKey(entry); field != "" {
			return Entry{}, "", "", fmt.Errorf("%w: the key contains the source's %s (the key is withheld here for that reason), and the key is the one handle every refusal and scan prints; choose an opaque key such as conf2026a",
				ErrIdentifyingKey, field)
		}
	}
	if _, dup := c.Lookup(req.Key); dup || len(c.folders[req.Key]) > 0 {
		return Entry{}, "", "", fmt.Errorf("%w: %q", ErrDuplicateSource, req.Key)
	}

	var text, ext string
	if req.Original != "" {
		fi, err := os.Stat(req.Original)
		if err != nil || !fi.Mode().IsRegular() {
			return Entry{}, "", "", bad("the document is not a readable regular file")
		}
		if fi.Size() > maxDocumentBytes {
			return Entry{}, "", "", bad("the document is over %d bytes", maxDocumentBytes)
		}
		if e := strings.ToLower(filepath.Ext(req.Original)); extRe.MatchString(e) {
			ext = e
		}
		entry.Custom.File = "original" + ext
	}
	switch {
	case req.Text != "":
		b, err := fsutil.ReadGuarded(req.Text, maxDocumentBytes)
		if err != nil {
			return Entry{}, "", "", bad("the extracted text is not a readable regular file")
		}
		text = string(b)
	case req.Original != "" && slices.Contains(textExts, ext):
		b, err := fsutil.ReadGuarded(req.Original, maxDocumentBytes)
		if err != nil {
			return Entry{}, "", "", bad("the document cannot be read as text")
		}
		text = string(b)
	case req.Original != "":
		return Entry{}, "", "", bad("a %q original needs its extracted text (pass the text file); abcd converts nothing itself", ext)
	case req.URL == "":
		return Entry{}, "", "", bad("nothing to store: give the document, its extracted text, or its URL")
	}
	return entry, text, ext, nil
}

// trimAll trims each value.
func trimAll(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = strings.TrimSpace(s)
	}
	return out
}

// nameText is a CSL name as one string.
func nameText(n Name) string {
	if n.Literal != "" {
		return strings.TrimSpace(n.Literal)
	}
	return strings.TrimSpace(strings.TrimSpace(n.Given) + " " + strings.TrimSpace(n.Family))
}

// letterSpellings holds a lowercase Latin letter's usual plain spellings, the forms an
// ASCII key writes it in, the first first: the letters with no Unicode decomposition,
// and the composed letters with a second spelling, read before a decomposition strips
// the mark it comes from.
var letterSpellings = map[rune][]string{
	'\u00f8': {"o", "oe"}, '\u0142': {"l"}, '\u0111': {"d", "dj"}, '\u00f0': {"d"},
	'\u00fe': {"th"}, '\u00e6': {"ae"}, '\u0153': {"oe"}, '\u00df': {"ss"},
	'\u0131': {"i"}, '\u0127': {"h"}, '\u0167': {"t"}, '\u014b': {"ng", "n"},
	'\u0259': {"a", "e"}, '\u0192': {"f"},
	'\u00fc': {"u", "ue"}, '\u00f6': {"o", "oe"}, '\u00e4': {"a", "ae"}, '\u00e5': {"a", "aa"},
	'\u0151': {"o", "oe"}, '\u0171': {"u", "ue"}, '\u0161': {"s", "sh"}, '\u017e': {"z", "zh"},
	'\u010d': {"c", "ch"}, '\u0107': {"c", "ch"},
}

// keyLetter is one letter of a value as the key check reads it: the spellings it may
// take in a key, or, for a Latin letter with none known, a short gap that holds it.
// spellings[0] is the first spelling; a letter of another script keeps itself there,
// which an ASCII key can never hold.
type keyLetter struct {
	spellings []string
	gap       bool
}

// keyLetters reads s letter by letter for the key check: lowercase, with symbols,
// format characters and modifier letters gone, one answer for either Unicode form,
// and compatibility forms such as ligatures taken apart.
func keyLetters(s string) []keyLetter {
	var kept strings.Builder
	for _, r := range s {
		if (unicode.IsLetter(r) && !unicode.Is(unicode.Lm, r)) || unicode.IsMark(r) || unicode.IsDigit(r) {
			kept.WriteRune(r)
		}
	}
	var out []keyLetter
	read := func(r rune) bool {
		if spellings, ok := letterSpellings[r]; ok {
			out = append(out, keyLetter{spellings: spellings})
			return true
		}
		if r < utf8.RuneSelf {
			out = append(out, keyLetter{spellings: []string{string(r)}})
			return true
		}
		return false
	}
	for _, r := range strings.ToLower(norm.NFC.String(kept.String())) {
		if read(r) {
			continue
		}
		for _, d := range norm.NFKD.String(string(r)) {
			d = unicode.ToLower(d)
			if unicode.Is(unicode.Lm, d) || (!unicode.IsLetter(d) && !unicode.IsDigit(d)) || read(d) {
				continue
			}
			out = append(out, keyLetter{spellings: []string{string(d)}, gap: unicode.Is(unicode.Latin, d)})
		}
	}
	return out
}

// fold is s in the first spelling of each of its letters, for the key check.
func fold(s string) string {
	var b strings.Builder
	for _, l := range keyLetters(s) {
		b.WriteString(l.spellings[0])
	}
	return b.String()
}

// keyHolds reports that key holds s in any mix of its letters' usual spellings. A value
// counts only by the letters it can be spelt in, at least min of them, so a gap never
// makes a short value match most keys.
func keyHolds(key, s string, min int) bool {
	letters := keyLetters(s)
	var pattern strings.Builder
	spelt := 0
	for _, l := range letters {
		if l.gap {
			pattern.WriteString("[a-z]{0,2}")
			continue
		}
		spelt += utf8.RuneCountInString(l.spellings[0])
		quoted := make([]string, len(l.spellings))
		for i, spelling := range l.spellings {
			quoted[i] = regexp.QuoteMeta(spelling)
		}
		pattern.WriteString("(?:" + strings.Join(quoted, "|") + ")")
	}
	if spelt < min {
		return false
	}
	re, err := regexp.Compile(pattern.String())
	if err != nil {
		// Only a value too long to compile lands here; its first spelling still counts.
		return strings.Contains(key, fold(s))
	}
	return re.MatchString(key)
}

// identifyingKey names the field a confidential entry's key would reveal, or "".
// The key is printed by the guard and by cite-check, so it must not carry an alias,
// the title or one of its longer words, an author's name, or a word of three or
// more runes from an author's name, however the name was entered.
func identifyingKey(e Entry) string {
	key := fold(e.ID)
	has := func(s string, min int) bool { return keyHolds(key, s, min) }
	for _, a := range e.Custom.Aliases {
		if has(a, 3) {
			return "alias"
		}
	}
	if has(e.Title, 3) {
		return "title"
	}
	for _, w := range keyWords(e.Title) {
		if has(w, 5) {
			return "title"
		}
	}
	for _, n := range e.Author {
		if has(nameText(n), 3) || has(n.Family+" "+n.Given, 3) {
			return "author"
		}
		for _, part := range []string{n.Family, n.Given, n.Literal} {
			if has(part, 3) {
				return "author"
			}
			for _, word := range keyWords(part) {
				if !allDigits(word) && has(word, 3) {
					return "author"
				}
			}
		}
	}
	return ""
}

// keyWords splits a title or one field of an author's name into the words a key
// could carry on their own. Whitespace and punctuation separate, so each half of a
// hyphenated word and the part after an apostrophe count. A combining mark does not
// separate, so a decomposed word stays one word, as fold reads it.
func keyWords(field string) []string {
	return strings.FieldsFunc(strings.Map(func(r rune) rune {
		if r == '\u200b' {
			return ' '
		}
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, field), func(r rune) bool {
		return unicode.Is(unicode.Lm, r) || (!unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r))
	})
}

// allDigits reports a word made only of digits: a year in an organisation's name
// says nothing of who it is, and an opaque key is likely to hold one.
func allDigits(word string) bool {
	return strings.IndexFunc(word, func(r rune) bool { return !unicode.IsDigit(r) }) < 0
}

// copyFile copies a document into the corpus, creating the destination exclusively
// at 0600.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("%w: the document cannot be opened", ErrInvalidEntry)
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, io.LimitReader(in, maxDocumentBytes)); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// Declassify is the visible move of a published confidential source: the folder
// moves confidential/<key> → public/<key> by `git mv`, the entry's confidential flag
// and permission_status follow, and the corpus commits both as one change. The next
// banlist sync drops the key's strings, and its ledger lines become flippable when
// the permission set here grants citation (citable, the default).
func Declassify(corpus, key, permission string) (AddResult, error) {
	c, err := loadCorpus(corpus)
	if err != nil {
		return AddResult{}, err
	}
	e, ok := c.Lookup(key)
	if !ok {
		return AddResult{}, fmt.Errorf("%w: %q", ErrUnknownSource, key)
	}
	if c.Class(key) != ClassConfidential || !e.Custom.Confidential {
		return AddResult{}, fmt.Errorf("%w: %q is not a confidential source in confidential/", ErrInvalidEntry, key)
	}
	if permission == "" {
		permission = PermissionCitable
	}
	if !validPermission(permission) {
		return AddResult{}, fmt.Errorf("%w: permission status %q is not one of %s", ErrInvalidEntry, permission, strings.Join(Permissions, ", "))
	}
	res := AddResult{Key: key, Class: ClassPublic, Permission: permission, Folder: ClassPublic + "/" + key, Files: []string{}}
	err = withLock(c.Dir, func() error {
		fresh, err := loadCorpus(c.Dir)
		if err != nil {
			return err
		}
		idx := -1
		for i, en := range fresh.Entries {
			if en.ID == key {
				idx = i
			}
		}
		if idx < 0 || fresh.Class(key) != ClassConfidential {
			return fmt.Errorf("%w: %q changed underneath the declassification", ErrInvalidEntry, key)
		}
		var m map[string]any
		if err := json.Unmarshal(fresh.raw[idx], &m); err != nil {
			return fmt.Errorf("%w: the entry does not read as a JSON object", ErrCorpusInvalid)
		}
		custom, _ := m["custom"].(map[string]any)
		if custom == nil {
			custom = map[string]any{}
		}
		custom["confidential"] = false
		custom["permission_status"] = permission
		m["custom"] = custom
		raw, err := json.Marshal(m)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Join(c.Dir, ClassPublic), 0o700); err != nil {
			return err
		}
		from, to := ClassConfidential+"/"+key, ClassPublic+"/"+key
		if _, err := corpusGit(c.Dir, "mv", "--", from, to); err != nil {
			return fmt.Errorf("%w: moving the folder failed (is it committed?): %v", ErrCorpusInvalid, err)
		}
		fresh.raw[idx] = raw
		if err := writeSources(c.Dir, fresh.raw); err != nil {
			return err
		}
		// git mv staged the rename already; the old path no longer exists to name.
		return commit(c.Dir, "source: declassify "+key+" ("+permission+")", SourcesFile, to)
	})
	if err != nil {
		return AddResult{}, err
	}
	return res, nil
}

// projectEntry is one confidential entry's patterns: title and aliases always,
// authors only under ban_authors.
func projectEntry(e Entry) ([]banlist.KeyedPattern, error) {
	var out []banlist.KeyedPattern
	add := func(suffix, field string, phrases ...string) error {
		p, err := banlist.PhrasePattern(phrases...)
		if err != nil {
			return fmt.Errorf("%w: %s of %q cannot be banned: %v", ErrInvalidEntry, field, e.ID, err)
		}
		out = append(out, banlist.KeyedPattern{Key: "sources/" + e.ID + "/" + suffix, Pattern: p})
		return nil
	}
	if err := add("title", "the title", e.Title); err != nil {
		return nil, err
	}
	for i, a := range e.Custom.Aliases {
		if err := add(fmt.Sprintf("alias-%d", i+1), fmt.Sprintf("alias %d", i+1), a); err != nil {
			return nil, err
		}
	}
	if e.Custom.BanAuthors {
		for i, n := range e.Author {
			phrases := []string{nameText(n)}
			if n.Literal == "" && n.Given != "" && n.Family != "" {
				phrases = append(phrases, strings.TrimSpace(n.Family)+", "+strings.TrimSpace(n.Given))
			}
			if err := add(fmt.Sprintf("author-%d", i+1), fmt.Sprintf("author %d", i+1), phrases...); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}
