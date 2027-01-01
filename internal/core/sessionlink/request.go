// Package sessionlink carries numbered requests from inside a fenced session to
// the abcd that started it, and the replies back (spc-2612261243535264, "The
// parent and the requests").
//
// It is a trust boundary. The asking side is an agent held in a fence, and all
// it writes is read here with the person's rights, so every request is read as
// hostile. The link is one folder under abcd's home holding two: requests,
// which is the only one a session's fence may open for writes, and replies,
// which it may only read. The outside never reads a reply back, follows no link
// in either folder, and keeps in memory which numbers it has answered, so
// nothing written inside changes what it does about a number.
//
// A request is the file requests/<number>.json: one JSON object holding "kind"
// and exactly that kind's fields. It is complete once it stands under that
// name, so it is written under another and moved into place.
//
// Nothing in abcd calls this package yet.
package sessionlink

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
)

// Kind names what a request asks for.
type Kind string

// The closed list of kinds. A kind added here widens what a fenced session can
// have done outside its fence, so it takes the intent's list first
// (itd-2612261012278427, "Requests, a closed list").
const (
	KindStatus      Kind = "status"
	KindPeers       Kind = "peers"
	KindChecks      Kind = "checks"
	KindReserve     Kind = "reserve"
	KindRenew       Kind = "renew"
	KindRelease     Kind = "release"
	KindWorktree    Kind = "worktree"
	KindWorker      Kind = "worker"
	KindReview      Kind = "review"
	KindPush        Kind = "push"
	KindPullRequest Kind = "pull-request"
	KindLanding     Kind = "landing"
	KindSearch      Kind = "search"
)

// Request is one request: its number, its kind, and the fields of that kind.
// A field its kind does not carry is zero.
type Request struct {
	Number int
	Kind   Kind
	PR     int    // checks: the pull request's number
	Record string // reserve, renew, release, worker: an issue or intent id
	Role   string // worker: the role asked for
	Branch string // review, push, pull-request, landing: a session branch
	Title  string // pull-request
	Text   string // pull-request
	Query  string // search
}

const (
	// MaxRequestBytes bounds a request file: the longest text, doubled by
	// JSON's escapes, fits.
	MaxRequestBytes = 128 << 10

	// The forge takes a title of 256 characters and a body of 65536, and abcd
	// adds lines of its own to the body. The search service takes a query of
	// 400 characters.
	maxTitleBytes = 256
	maxTextBytes  = 60_000
	maxQueryBytes = 400
	maxPR         = 1_000_000_000
)

// ErrBadRequest is wrapped by every refusal of a request's content.
var ErrBadRequest = errors.New("not a request abcd takes")

var (
	recordRe = regexp.MustCompile(`^(iss|itd)-[1-9][0-9]{0,19}$`)
	// A role is judged here by its form alone: whether abcd has a worker of
	// that name is the server's to say.
	roleRe = regexp.MustCompile(`^[a-z]{1,20}(-[a-z]{1,20}){0,3}$`)
	// A session's branch, or a worker's, as abcd names them. No other branch
	// can be named, the default branch among them.
	branchRe = regexp.MustCompile(`^(build/)?session-[0-9]{16}-[1-9][0-9]{0,3}$`)
)

// field is one field a kind carries: its key, how it is read from a request
// file and how it is written to one.
type field struct {
	key    string
	decode func(*Request, json.RawMessage) error
	value  func(Request) any
}

// text is a field holding a JSON string that valid accepts.
func text(key string, at func(*Request) *string, valid func(string) bool) field {
	return field{
		key: key,
		decode: func(r *Request, raw json.RawMessage) error {
			// Unmarshal reads null into a string as nothing said.
			if len(raw) == 0 || raw[0] != '"' || json.Unmarshal(raw, at(r)) != nil || !valid(*at(r)) {
				return fmt.Errorf("%w: field %q does not have its form", ErrBadRequest, key)
			}
			return nil
		},
		value: func(r Request) any { return *at(&r) },
	}
}

// line accepts one line of at most limit bytes that says something and carries
// no control character.
func line(limit int) func(string) bool {
	return func(s string) bool {
		return len(s) <= limit && strings.TrimSpace(s) != "" && !strings.ContainsFunc(s, unicode.IsControl)
	}
}

// prose accepts a text of several lines, at most limit bytes, whose only
// control characters are the tab and the line's end.
func prose(limit int) func(string) bool {
	return func(s string) bool {
		return len(s) <= limit && strings.TrimSpace(s) != "" && !strings.ContainsFunc(s, func(r rune) bool {
			return unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t'
		})
	}
}

var (
	recordField = text("record", func(r *Request) *string { return &r.Record }, recordRe.MatchString)
	roleField   = text("role", func(r *Request) *string { return &r.Role }, roleRe.MatchString)
	branchField = text("branch", func(r *Request) *string { return &r.Branch }, branchRe.MatchString)
	titleField  = text("title", func(r *Request) *string { return &r.Title }, line(maxTitleBytes))
	textField   = text("text", func(r *Request) *string { return &r.Text }, prose(maxTextBytes))
	queryField  = text("query", func(r *Request) *string { return &r.Query }, line(maxQueryBytes))
	prField     = field{
		key: "pr",
		decode: func(r *Request, raw json.RawMessage) error {
			n, err := strconv.Atoi(string(raw))
			if err != nil || n < 1 || n > maxPR {
				return fmt.Errorf("%w: field \"pr\" is not a pull request's number", ErrBadRequest)
			}
			r.PR = n
			return nil
		},
		value: func(r Request) any { return r.PR },
	}
)

// kindFields is each kind's fields, all of them required. No field names a
// file, a machine or a program.
var kindFields = map[Kind][]field{
	KindStatus:      nil,
	KindPeers:       nil,
	KindChecks:      {prField},
	KindReserve:     {recordField},
	KindRenew:       {recordField},
	KindRelease:     {recordField},
	KindWorktree:    nil,
	KindWorker:      {recordField, roleField},
	KindReview:      {branchField},
	KindPush:        {branchField},
	KindPullRequest: {branchField, titleField, textField},
	KindLanding:     {branchField},
	KindSearch:      {queryField},
}

// parseRequest reads a request file's content: the object, then its kind, then
// exactly that kind's keys, spelt as written here. Number is the caller's, from
// the file's name.
func parseRequest(data []byte) (Request, error) {
	bad := func(format string, a ...any) (Request, error) {
		return Request{}, fmt.Errorf("%w: "+format, append([]any{ErrBadRequest}, a...)...)
	}
	// encoding/json would read a bad byte as U+FFFD, and act on a text nobody
	// wrote.
	if !utf8.Valid(data) {
		return bad("it is not UTF-8")
	}
	var object map[string]json.RawMessage
	if err := jsonstrict.Decode(data, &object); err != nil {
		return bad("it is not one JSON object with each key once")
	}
	var r Request
	var kind string
	if raw := object["kind"]; len(raw) == 0 || raw[0] != '"' || json.Unmarshal(raw, &kind) != nil {
		return bad("it names no kind")
	}
	r.Kind = Kind(kind)
	fields, listed := kindFields[r.Kind]
	if !listed {
		return bad("kind %s is not listed", quoted(kind))
	}
	for _, f := range fields {
		raw, there := object[f.key]
		if !there {
			return bad("kind %q lacks its field %q", kind, f.key)
		}
		if err := f.decode(&r, raw); err != nil {
			return Request{}, err
		}
	}
	if len(object) != len(fields)+1 {
		return bad("kind %q carries a field it does not have", kind)
	}
	return r, nil
}

// encodeRequest is the file's content for r, refused where parseRequest would
// refuse it or would read it as anything but r.
func encodeRequest(r Request) ([]byte, error) {
	object := map[string]any{"kind": r.Kind}
	for _, f := range kindFields[r.Kind] {
		object[f.key] = f.value(r)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(object); err != nil {
		return nil, err
	}
	if buf.Len() > MaxRequestBytes {
		return nil, fmt.Errorf("%w: it is too large", ErrBadRequest)
	}
	read, err := parseRequest(buf.Bytes())
	if err != nil {
		return nil, err
	}
	read.Number = r.Number
	if read != r {
		return nil, fmt.Errorf("%w: kind %s does not carry what was given", ErrBadRequest, quoted(string(r.Kind)))
	}
	return buf.Bytes(), nil
}

// quoted shows an untrusted string: short, ASCII and escaped.
func quoted(s string) string {
	const most = 40
	if len(s) > most {
		s = s[:most] + "..."
	}
	return strconv.QuoteToASCII(s)
}
