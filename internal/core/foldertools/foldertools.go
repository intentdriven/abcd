// Package foldertools is the three tools a connected model is offered over one
// folder while it reviews (itd-2612241131523235): read a file or a range of
// its lines, list files, and search their text. Nothing writes, runs or
// reaches a network.
//
// Every name and argument a model gives is untrusted. The folder is listed
// once, when it is opened, without following a link; a path a model gives is
// only ever looked up in that list, so no spelling of one reaches the
// filesystem; and a listed file is read through fsutil's guarded reader inside
// the folder's own root. A wrong call is answered with a plain error and never
// ends the conversation, and every answer is bounded and says when it is cut.
package foldertools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The tools' names.
const (
	ToolRead   = "read_file"
	ToolList   = "list_files"
	ToolSearch = "search_text"
)

// Limits bound what a folder hands over; a zero field is its default.
type Limits struct {
	Result  int // bytes of file text in one answer
	File    int // bytes of one file read
	Entries int // paths in one listing
	Matches int // lines in one search
	Total   int // bytes of every answer together
	Files   int // files of the folder that are listed
}

const (
	defaultResult  = 64 << 10
	defaultFile    = 2 << 20
	defaultEntries = 2000
	defaultMatches = 200
	defaultTotal   = 1 << 20
	// defaultFiles is the most files of a folder that are listed.
	defaultFiles = 50_000
	// minResult is the least an answer is cut to before it is refused.
	minResult = 256
	// maxPattern is the longest search pattern, and maxMatchText the most of
	// a matching line that is handed over.
	maxPattern   = 500
	maxMatchText = 300
	// maxEcho is the most of a model's own word an error repeats.
	maxEcho = 120
)

// Folder is one folder open for reading. It serves one conversation and is not
// safe for use by two.
type Folder struct {
	root   *os.Root
	limits Limits
	files  []string // sorted
	isFile map[string]bool
	isDir  map[string]bool
	// partial says the folder holds more than was listed.
	partial bool
	// unnamed counts the files and folders whose name is not UTF-8, which no
	// call can name.
	unnamed int
	read    map[string]bool
	bytes   int
	// cut counts the answers cut at a bound, and exhausted says no further
	// answer fits what is left of the total.
	cut       int
	exhausted bool
}

// Open lists dir, which must be a directory and no link to one.
func Open(dir string, limits Limits) (*Folder, error) {
	root, err := fsutil.OpenRealDir(dir)
	if err != nil {
		return nil, err
	}
	for _, l := range []struct {
		v *int
		d int
	}{{&limits.Result, defaultResult}, {&limits.File, defaultFile}, {&limits.Entries, defaultEntries},
		{&limits.Matches, defaultMatches}, {&limits.Total, defaultTotal}, {&limits.Files, defaultFiles}} {
		if *l.v <= 0 {
			*l.v = l.d
		}
	}
	f := &Folder{root: root, limits: limits, isFile: map[string]bool{}, isDir: map[string]bool{}, read: map[string]bool{}}
	if err := f.list(); err != nil {
		root.Close()
		return nil, err
	}
	return f, nil
}

// list takes the folder's regular files and directories by name, whatever
// characters the name holds: a path is only ever looked up in the list. A
// link, a special file and git's own directory are not taken, and a name that
// is not UTF-8, which no call can hold, is counted.
func (f *Folder) list() error {
	err := fs.WalkDir(f.root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if path == "." {
			return err
		}
		if err != nil {
			// What cannot be listed is not part of what can be read.
			f.partial = true
			return nil
		}
		named := utf8.ValidString(path)
		if !named {
			f.unnamed++
		}
		if !named || strings.EqualFold(d.Name(), ".git") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		switch {
		case d.IsDir():
			f.isDir[path] = true
		case d.Type().IsRegular():
			if len(f.files) >= f.limits.Files {
				f.partial = true
				return fs.SkipAll
			}
			f.isFile[path] = true
			f.files = append(f.files, path)
		}
		return nil
	})
	slices.Sort(f.files)
	return err
}

// Close ends the reading.
func (f *Folder) Close() { _ = f.root.Close() }

// FilesRead is the files some of whose text was handed over, in name order.
func (f *Folder) FilesRead() []string {
	out := make([]string, 0, len(f.read))
	for p := range f.read {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

// Files is the files the tools can open, in name order.
func (f *Folder) Files() []string { return slices.Clone(f.files) }

// Bytes is the size of the answers given.
func (f *Folder) Bytes() int { return f.bytes }

// Spent says the bytes a conversation may be handed are spent.
func (f *Folder) Spent() bool { return f.exhausted || f.bytes >= f.limits.Total }

// Partial says the folder holds more than was listed.
func (f *Folder) Partial() bool { return f.partial }

// CutAnswers is how many answers a bound cut short or refused.
func (f *Folder) CutAnswers() int { return f.cut }

// Unopenable counts what of the folder no call can open: a file that is not
// UTF-8 text or is over the size read, and a file or folder whose name is not
// UTF-8.
func (f *Folder) Unopenable(ctx context.Context) (int, error) {
	n := f.unnamed
	for _, path := range f.files {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if _, err := f.whole(path); err != nil {
			n++
		}
	}
	return n, nil
}

// Tools is the three tools, as a conversation declares them.
func (f *Folder) Tools() []modelapi.Tool {
	return []modelapi.Tool{
		{Name: ToolRead, Description: "Read one file of the project folder, whole or a range of its lines.",
			Parameters: json.RawMessage(`{"type":"OBJECT","properties":{` +
				`"path":{"type":"STRING","description":"The file's path inside the project folder, without the folder's name, as list_files gives it."},` +
				`"first_line":{"type":"INTEGER","description":"The first line to read, counted from 1."},` +
				`"last_line":{"type":"INTEGER","description":"The last line to read."}},"required":["path"]}`)},
		{Name: ToolList, Description: "List the files of the project folder, or of one folder inside it.",
			Parameters: json.RawMessage(`{"type":"OBJECT","properties":{` +
				`"path":{"type":"STRING","description":"A folder inside the project folder; without it, the whole of it."}}}`)},
		{Name: ToolSearch, Description: "Search the text of the project folder's files, line by line, with an RE2 regular expression.",
			Parameters: json.RawMessage(`{"type":"OBJECT","properties":{` +
				`"pattern":{"type":"STRING","description":"The RE2 regular expression a line must match."},` +
				`"path":{"type":"STRING","description":"A file or folder inside the project folder; without it, the whole of it."}},` +
				`"required":["pattern"]}`)},
	}
}

type failure struct {
	Error string `json:"error"`
}

type readResult struct {
	Path    string `json:"path"`
	First   int    `json:"first_line"`
	Last    int    `json:"last_line"`
	Total   int    `json:"total_lines"`
	Content string `json:"content"`
	Cut     bool   `json:"cut,omitempty"`
}

type listResult struct {
	Files []string `json:"files"`
	Cut   bool     `json:"cut,omitempty"`
}

type match struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
	Cut  bool   `json:"cut,omitempty"`
}

type searchResult struct {
	Matches []match `json:"matches"`
	Cut     bool    `json:"cut,omitempty"`
	// Skipped counts the files that are not text or are too large, which no
	// pattern changes.
	Skipped int `json:"files_not_searched,omitempty"`
}

// Answer answers one call with a JSON object.
func (f *Folder) Answer(ctx context.Context, name string, args json.RawMessage) json.RawMessage {
	raw, _ := f.AnswerWithin(ctx, name, args, nil)
	return raw
}

// answered is one call's answer: what it says, the files some of whose text it
// holds, and whether a bound cut it.
type answered struct {
	out  any
	read []string
	cut  bool
}

// AnswerWithin is Answer whose answer also passes fits, its result cut shorter
// until it does. Where no cut does, it is nil and false, and nothing is counted
// as handed over. No answer passes what is left of the total.
func (f *Folder) AnswerWithin(ctx context.Context, name string, args json.RawMessage,
	fits func(json.RawMessage) bool,
) (json.RawMessage, bool) {
	spent := func() json.RawMessage {
		return encode(failure{"the bytes this review may be handed are spent; answer with what you have read"})
	}
	if f.Spent() {
		f.cut++
		return spent(), true
	}
	for limit := f.limits.Result; ; limit /= 2 {
		a, err := f.call(ctx, name, args, limit)
		if err != nil {
			a = answered{out: failure{err.Error()}}
		}
		raw := encode(a.out)
		left := len(raw) <= f.limits.Total-f.bytes
		if left && (fits == nil || fits(raw)) {
			f.bytes += len(raw)
			for _, path := range a.read {
				f.read[path] = true
			}
			if a.cut {
				f.cut++
			}
			return raw, true
		}
		if err == nil && limit > minResult {
			continue
		}
		f.cut++
		if !left {
			f.exhausted = true
			return spent(), true
		}
		return nil, false
	}
}

func encode(v any) json.RawMessage {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if enc.Encode(v) != nil {
		return json.RawMessage(`{"error":"the answer could not be written"}`)
	}
	return bytes.TrimRight(b.Bytes(), "\n")
}

// call serves one call whose result holds at most limit bytes of file text.
func (f *Folder) call(ctx context.Context, name string, args json.RawMessage, limit int) (answered, error) {
	var takes []string
	switch name {
	case ToolRead:
		takes = []string{"path", "first_line", "last_line"}
	case ToolList:
		takes = []string{"path"}
	case ToolSearch:
		takes = []string{"pattern", "path"}
	default:
		return answered{}, fmt.Errorf("there is no tool %s; the tools are %s, %s and %s", echo(name), ToolRead, ToolList, ToolSearch)
	}
	given, err := members(args, takes)
	if err != nil {
		return answered{}, fmt.Errorf("%s: %w", name, err)
	}
	switch name {
	case ToolRead:
		return f.readFile(given, limit)
	case ToolList:
		return f.listFiles(given, limit)
	}
	return f.search(ctx, given, limit)
}

// members is args as an object holding none but takes. A call that gives no
// arguments, or null ones, gives none.
func members(args json.RawMessage, takes []string) (map[string]json.RawMessage, error) {
	var given map[string]json.RawMessage
	t := bytes.TrimSpace(args)
	if len(t) == 0 || string(t) == "null" {
		return given, nil
	}
	if t[0] != '{' || json.Unmarshal(t, &given) != nil {
		return nil, errors.New("the arguments are not a JSON object")
	}
	for k := range given {
		if !slices.Contains(takes, k) {
			return nil, fmt.Errorf("it takes no argument %s; it takes %s", echo(k), strings.Join(takes, ", "))
		}
	}
	return given, nil
}

// text is the string argument key, and whether it was given.
func text(given map[string]json.RawMessage, key string) (string, bool, error) {
	raw, ok := given[key]
	if !ok {
		return "", false, nil
	}
	var s *string
	if json.Unmarshal(raw, &s) != nil || s == nil {
		return "", false, fmt.Errorf("%s is not a string", key)
	}
	return *s, true, nil
}

// number is the line argument key, or otherwise when it was not given.
func number(given map[string]json.RawMessage, key string, otherwise int) (int, error) {
	raw, ok := given[key]
	if !ok {
		return otherwise, nil
	}
	var n *float64
	if json.Unmarshal(raw, &n) != nil || n == nil || *n != math.Trunc(*n) || *n < 1 || *n > math.MaxInt32 {
		return 0, fmt.Errorf("%s is not a line number of 1 or more", key)
	}
	return int(*n), nil
}

// echo is a model's own word as an error repeats it: bounded and quoted.
func echo(s string) string {
	if len(s) > maxEcho {
		s = s[:maxEcho] + "..."
	}
	return strconv.QuoteToASCII(s)
}

// whole is the text of a listed file.
func (f *Folder) whole(path string) (string, error) {
	data, err := fsutil.ReadGuardedInRoot(f.root, path, int64(f.limits.File))
	switch {
	case errors.Is(err, fsutil.ErrTooBig):
		return "", fmt.Errorf("the file is over %d bytes and is not read", f.limits.File)
	case err != nil:
		// The error names where the folder stands, which no answer says.
		return "", errors.New("the file cannot be read")
	case bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data):
		return "", errors.New("the file is not UTF-8 text")
	}
	return string(data), nil
}

// lines is text cut at its line ends, each kept.
func lines(text string) []string {
	out := strings.SplitAfter(text, "\n")
	if out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

// upTo is s cut to at most n bytes, never inside a character.
func upTo(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func (f *Folder) readFile(given map[string]json.RawMessage, limit int) (answered, error) {
	var none answered
	path, ok, err := text(given, "path")
	if err != nil || !ok {
		return none, errors.Join(err, missing(ok, "path"))
	}
	if !f.isFile[path] {
		if f.isDir[path] {
			return none, fmt.Errorf("%s is a folder; %s lists it", echo(path), ToolList)
		}
		return none, fmt.Errorf("the folder holds no file %s; %s gives the files it holds", echo(path), ToolList)
	}
	whole, err := f.whole(path)
	if err != nil {
		return none, err
	}
	all := lines(whole)
	first, err := number(given, "first_line", 1)
	if err != nil {
		return none, err
	}
	last, err := number(given, "last_line", max(len(all), first))
	if err != nil {
		return none, err
	}
	switch {
	case last < first:
		return none, errors.New("last_line is before first_line")
	case first > max(len(all), 1):
		return none, fmt.Errorf("the file has %d lines", len(all))
	}
	res := readResult{Path: path, First: first, Total: len(all), Last: first - 1}
	var b strings.Builder
	for i := first - 1; i < min(last, len(all)); i++ {
		line := all[i]
		if b.Len()+len(line) > limit {
			res.Cut = true
			// A line longer than an answer holds is given as far as it fits.
			if b.Len() == 0 {
				b.WriteString(upTo(line, limit))
				res.Last = i + 1
			}
			break
		}
		b.WriteString(line)
		res.Last = i + 1
	}
	res.Content = b.String()
	return answered{out: res, read: []string{path}, cut: res.Cut}, nil
}

func missing(given bool, key string) error {
	if given {
		return nil
	}
	return fmt.Errorf("%s is missing", key)
}

// selected is the listed files at or below the path a call names; all of them
// where it names none.
func (f *Folder) selected(given map[string]json.RawMessage) ([]string, error) {
	path, _, err := text(given, "path")
	if err != nil {
		return nil, err
	}
	path, slashed := strings.CutSuffix(path, "/")
	switch {
	case path == "" || path == ".":
		return f.files, nil
	case f.isFile[path] && !slashed:
		return []string{path}, nil
	case f.isDir[path]:
		var out []string
		for _, p := range f.files {
			if strings.HasPrefix(p, path+"/") {
				out = append(out, p)
			}
		}
		return out, nil
	}
	return nil, fmt.Errorf("the folder holds nothing at %s", echo(path))
}

func (f *Folder) listFiles(given map[string]json.RawMessage, limit int) (answered, error) {
	paths, err := f.selected(given)
	if err != nil {
		return answered{}, err
	}
	res := listResult{Files: []string{}, Cut: f.partial}
	size := 0
	for _, p := range paths {
		if len(res.Files) == f.limits.Entries || size+len(p) > limit {
			res.Cut = true
			break
		}
		size += len(p)
		res.Files = append(res.Files, p)
	}
	return answered{out: res, cut: res.Cut}, nil
}

// around is line as a match of it is handed over: whole, or, where it is longer
// than that may be, the part that holds the match at found, and true.
func around(line string, found int) (string, bool) {
	if len(line) <= maxMatchText {
		return line, false
	}
	start := max(0, found-maxMatchText/3)
	start = min(start, len(line)-maxMatchText)
	for start < found && !utf8.RuneStart(line[start]) {
		start++
	}
	return upTo(line[start:], maxMatchText), true
}

// longLine is the longest line matched in one piece. A longer one is read rune
// by rune, so that a stop ends the match inside it: a pattern of many states
// over a long line runs for as long as their product.
const longLine = 1 << 10

// stoppedLine reads a line rune by rune and ends it early once ctx is done,
// which is looked at every 256 runes.
type stoppedLine struct {
	ctx  context.Context
	rest string
	n    int
}

func (l *stoppedLine) ReadRune() (rune, int, error) {
	if l.n++; l.n%256 == 0 && l.ctx.Err() != nil {
		return 0, 0, io.EOF
	}
	if l.rest == "" {
		return 0, 0, io.EOF
	}
	r, size := utf8.DecodeRuneInString(l.rest)
	l.rest = l.rest[size:]
	return r, size, nil
}

// matchLine is where re first matches line. It ends with ctx, whose error the
// caller asks for: what it returns then is no answer.
func matchLine(ctx context.Context, re *regexp.Regexp, line string) []int {
	if len(line) <= longLine {
		return re.FindStringIndex(line)
	}
	return re.FindReaderIndex(&stoppedLine{ctx: ctx, rest: line})
}

// errSearchStopped answers a search a stop or the review's time ended.
var errSearchStopped = errors.New("the search was stopped, by the person or because its time was up")

// search matches the files' text line by line.
func (f *Folder) search(ctx context.Context, given map[string]json.RawMessage, limit int) (answered, error) {
	var none answered
	pattern, ok, err := text(given, "pattern")
	if err != nil || !ok {
		return none, errors.Join(err, missing(ok, "pattern"))
	}
	if pattern == "" || len(pattern) > maxPattern {
		return none, fmt.Errorf("the pattern is to be 1 to %d bytes", maxPattern)
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return none, errors.New("the pattern is not an RE2 regular expression")
	}
	paths, err := f.selected(given)
	if err != nil {
		return none, err
	}
	res := searchResult{Matches: []match{}, Cut: f.partial}
	var read []string
	size := 0
	for _, p := range paths {
		if ctx.Err() != nil {
			return none, errSearchStopped
		}
		whole, err := f.whole(p)
		if err != nil {
			res.Skipped++
			continue
		}
		for i, line := range lines(whole) {
			if ctx.Err() != nil {
				return none, errSearchStopped
			}
			line = strings.TrimRight(line, "\r\n")
			found := matchLine(ctx, re, line)
			// A line cut off by the stop says nothing of what it holds.
			if ctx.Err() != nil {
				return none, errSearchStopped
			}
			if found == nil {
				continue
			}
			if len(res.Matches) == f.limits.Matches || size >= limit {
				res.Cut = true
				return answered{out: res, read: read, cut: true}, nil
			}
			m := match{Path: p, Line: i + 1}
			m.Text, m.Cut = around(line, found[0])
			size += len(m.Path) + len(m.Text)
			res.Matches = append(res.Matches, m)
			if len(read) == 0 || read[len(read)-1] != p {
				read = append(read, p)
			}
		}
	}
	return answered{out: res, read: read, cut: res.Cut}, nil
}
