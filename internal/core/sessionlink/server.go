package sessionlink

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// Outcome is what a reply says happened.
type Outcome string

const (
	Done    Outcome = "done"
	Refused Outcome = "refused" // nothing was done
	Failed  Outcome = "failed"
)

// Reply answers one numbered request. The handler gives Outcome, Message and
// Data; the server gives Number.
type Reply struct {
	Number  int             `json:"number"`
	Outcome Outcome         `json:"outcome"`
	Message string          `json:"message,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

const (
	// MaxReplyBytes bounds a reply file.
	MaxReplyBytes = 512 << 10
	// DefaultCeiling is the requests a session may make: far past a day's
	// reading, claiming and sending, and it bounds what one session can have
	// abcd do and write.
	DefaultCeiling = 500
	// MaxCeiling is the highest a ceiling is set, well inside what a folder's
	// listing takes.
	MaxCeiling = 1000

	maxMessageBytes = 8 << 10
	maxStrays       = 16
)

// The link's folders, below abcd's home.
const (
	linksDir    = "session-requests"
	requestsDir = "requests"
	repliesDir  = "replies"
)

// A session is named by its sixteen digits, as its worktrees are.
var sessionRe = regexp.MustCompile(`^[0-9]{16}$`)

type limits struct {
	Ceiling int `json:"ceiling"`
}

// Turn is what one call of ServeNext did.
type Turn struct {
	// Number is the request answered in this turn, 0 when none was.
	Number int
	// Refusal is why it was refused unread by the handler, nil when the
	// handler answered it.
	Refusal error
	// Strays is the names in the requests folder that are no request's and are
	// never opened, a few at most, each quoted.
	Strays []string
}

// Server is the outside end of a link. It is the one writer of replies and the
// only thing that says which numbers are answered.
type Server struct {
	mu       sync.Mutex
	dir      string
	session  string
	links    *os.Root // the folder of all links, for Close
	requests *os.Root // held open, so a folder swapped under the path leads nowhere
	replies  *os.Root
	ceiling  int
	next     int    // the lowest number not yet taken
	owed     *Reply // an answer whose file could not be written
}

// create makes a session's link folder under abcd's home, private to the
// person, and refuses one that already stands. No level of the way to it may be
// a link.
func create(home, session string, ceiling int) (*Server, error) {
	if !sessionRe.MatchString(session) {
		return nil, fmt.Errorf("sessionlink: a session is named by sixteen digits, not %s", quoted(session))
	}
	if ceiling < 1 || ceiling > MaxCeiling {
		return nil, fmt.Errorf("sessionlink: the ceiling is 1 to %d, not %d", MaxCeiling, ceiling)
	}
	links, err := fsutil.EnsureHomeScope(home, abcdhome.Rel(linksDir), abcdhome.DirMode)
	if err != nil {
		return nil, err
	}
	if err := links.Mkdir(session, abcdhome.DirMode); err != nil {
		links.Close()
		return nil, err
	}
	s := &Server{dir: abcdhome.Path(home, linksDir, session), session: session, links: links, ceiling: ceiling, next: 1}
	if err := s.fill(); err != nil {
		_ = s.Close()
		return nil, err
	}
	return s, nil
}

// fill makes the two folders of a new link and says the ceiling in replies.
func (s *Server) fill() error {
	for _, f := range []struct {
		name string
		root **os.Root
	}{{requestsDir, &s.requests}, {repliesDir, &s.replies}} {
		rel := s.session + "/" + f.name
		if err := s.links.Mkdir(rel, abcdhome.DirMode); err != nil {
			return err
		}
		root, err := s.links.OpenRoot(rel)
		if err != nil {
			return err
		}
		*f.root = root
	}
	data, err := json.Marshal(limits{Ceiling: s.ceiling})
	if err != nil {
		return err
	}
	return fsutil.WriteRebuildableInRoot(s.replies, limitsName, data, abcdhome.FileMode)
}

// Dir is the link folder.
func (s *Server) Dir() string { return s.dir }

// RequestsDir is the only folder of the link a session may write. Neither the
// link folder nor replies may be opened to it for writes.
func (s *Server) RequestsDir() string { return filepath.Join(s.dir, requestsDir) }

// ServeNext answers the next request in number order, when it is there, and
// does nothing otherwise: one request at a time, whoever calls. A number is
// taken before handle runs, so no request is handled twice; a request past the
// ceiling is left alone. A request whose file or content is refused is answered
// so, takes its number, and never reaches handle.
func (s *Server) ServeNext(handle func(Request) Reply) (Turn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.owed != nil {
		if err := s.write(*s.owed); err != nil {
			return Turn{}, err
		}
		s.owed = nil
	}
	names, err := listNames(s.requests)
	if err != nil {
		return Turn{}, err
	}
	var turn Turn
	there := false
	for _, name := range names {
		switch {
		case numberedRe.MatchString(name):
			// By the listed name, exactly: a volume that folds case would
			// answer the plain name with another spelling of it.
			there = there || name == fileName(s.next)
		case name == lockName || writingRe.MatchString(name):
		default:
			if len(turn.Strays) < maxStrays {
				turn.Strays = append(turn.Strays, quoted(name))
			}
		}
	}
	slices.Sort(turn.Strays)
	if !there || s.next > s.ceiling {
		return turn, nil
	}
	data, err := readFile(s.requests, fileName(s.next), MaxRequestBytes)
	var request Request
	switch {
	case errors.Is(err, os.ErrNotExist):
		return turn, nil
	case isRefusedFile(err):
		turn.Refusal = fmt.Errorf("%w: %w", ErrBadRequest, err)
	case err != nil:
		return turn, err
	default:
		request, turn.Refusal = parseRequest(data)
	}
	turn.Number = s.next
	s.next++
	var reply Reply
	if turn.Refusal != nil {
		reply = Reply{Outcome: Refused, Message: turn.Refusal.Error()}
	} else {
		request.Number = turn.Number
		reply = handle(request)
	}
	reply.Number = turn.Number
	if err := s.write(reply); err != nil {
		s.owed = &reply
		return turn, err
	}
	return turn, nil
}

// write moves a reply into place under its number. The move replaces whatever
// stands at the name and follows nothing there.
func (s *Server) write(reply Reply) error {
	data, err := encodeReply(reply)
	if err != nil {
		return err
	}
	return fsutil.WriteRebuildableInRoot(s.replies, fileName(reply.Number), data, abcdhome.FileMode)
}

// encodeReply is a reply's file, held within its bound. The outcome is kept
// whatever else must go, since what was done was done.
func encodeReply(reply Reply) ([]byte, error) {
	switch reply.Outcome {
	case Done, Refused, Failed:
	default:
		reply = Reply{Number: reply.Number, Outcome: Failed, Message: "abcd gave no outcome"}
	}
	if len(reply.Message) > maxMessageBytes {
		reply.Message = strings.ToValidUTF8(reply.Message[:maxMessageBytes], "")
	}
	marshal := func() ([]byte, error) {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		err := enc.Encode(reply)
		return buf.Bytes(), err
	}
	if len(reply.Data) > 0 && (len(reply.Data) > MaxReplyBytes || !json.Valid(reply.Data) || jsonstrict.NoDuplicateKeys(reply.Data) != nil) {
		reply.Data, reply.Message = nil, "the answer's data could not be carried"
	}
	data, err := marshal()
	if err == nil && len(data) > MaxReplyBytes {
		reply.Data, reply.Message = nil, "the answer's data could not be carried"
		data, err = marshal()
	}
	return data, err
}

// Close removes the link folder and everything in it, following no link.
func (s *Server) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, root := range []*os.Root{s.requests, s.replies} {
		if root != nil {
			_ = root.Close()
		}
	}
	if s.links == nil {
		return nil
	}
	err := s.links.RemoveAll(s.session)
	_ = s.links.Close()
	s.links = nil
	return err
}
