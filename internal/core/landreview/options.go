package landreview

import (
	"context"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// options.go is the door a caller other than `abcd land review` comes through
// to the one assembly, screening and send (dcn-2612280908058985): a build's
// connected review hands in the commits to read, the role's instructions, the
// lane's context and the size limit, and judges the answer by its own verdict
// form. Nothing is assembled, screened or sent anywhere else.

// Part is one text of the caller's own, sent before the commit messages in a
// section of its own, under Name.
type Part struct{ Name, Text string }

// Given is what a caller hands the assembly and the screening.
type Given struct {
	// Root is the checkout the commits are read in; Base and Head are the
	// commits, by their full object names.
	Root, Base, Head string
	// Trusted is the commit the scan settings are compared with, and the
	// declared fixture paths and the .gitattributes that marks generated files
	// are read from, by its full object name, where the range starts at a
	// commit the change itself made; "" is Base.
	Trusted string
	// Instructions is the request's instructions for head, naming tok, the
	// token this run's section markers carry.
	Instructions func(head, tok string) string
	// Context is the caller's own texts, screened as the change is.
	Context []Part
	// Limit is the most bytes the instructions and the material hold together.
	Limit int
	// Allow names advisory ids of other projects, already public.
	Allow []string
	// Allowed, where set, is what of the change the person lets this provider
	// have (allowed.go); nil is all of it.
	Allowed *Allowed
	// LeftOut names what the caller kept out of Context, for the model to be
	// told.
	LeftOut []string
}

// frame is what of a run its caller sets: nothing for `abcd land review`.
type frame struct {
	trusted      string
	instructions func(head, tok string) string
	// fixed is instructions of this package's own for one run, read as its
	// fixed text is and not scanned as a caller's are.
	fixed func(head, tok string) string
	// form writes into the material a section for the reviewer to fill in, a
	// line for each path the change touches.
	form bool
	// apart leaves the touched files out of the material, whole, for a folder
	// the reader is given with it (folder.go).
	apart   bool
	context []Part
	limit   int
	allowed *Allowed
	leftOut []string
	// found, where set, asks for each refusal's kind (kinds.go), and spare is
	// how far under the limit the files are cut, for what masking adds. It
	// refuses nothing by itself.
	found *tally
	spare int
}

func (f frame) instruct(head, tok string) string {
	if f.instructions != nil {
		return f.instructions(head, tok)
	}
	if f.fixed != nil {
		return f.fixed(head, tok)
	}
	return instructions(head, tok)
}

// trustedAt is the commit whose word on what may be sent counts, base where the
// caller named none.
func (f frame) trustedAt(base string) string {
	if f.trusted != "" {
		return f.trusted
	}
	return base
}

func (f frame) most() int {
	if f.limit > 0 {
		return min(f.limit, materialLimit)
	}
	return materialLimit
}

// Screened is material assembled and cleared for sending, with nothing sent.
type Screened struct {
	root string
	res  Result
}

// Screen assembles and clears what g names. Every refusal is a *Refusal, made
// before anything is sent, and says which kind it is (kinds.go).
func Screen(ctx context.Context, g Given) (*Screened, error) { return screenGiven(ctx, g, false) }

// screenGiven is Screen, with form writing into the material the section for a
// reviewer to fill in.
func screenGiven(ctx context.Context, g Given, form bool) (*Screened, error) {
	if !gitutil.IsFullSHA(g.Base) || !gitutil.IsFullSHA(g.Head) || g.Instructions == nil ||
		(g.Trusted != "" && !gitutil.IsFullSHA(g.Trusted)) {
		return nil, refuse(2, "a review is given the commits to read, by their full names, and its instructions; nothing was sent")
	}
	tok, err := newMarkerToken()
	if err != nil {
		return nil, refuse(2, "no random token could be made for the section markers (%s); nothing was sent", termsafe.Sanitize(err.Error()))
	}
	res, err := fitted(ctx, Result{Head: g.Head, Base: g.Base}, g.Root, g.Allow, tok,
		frame{trusted: g.Trusted, instructions: g.Instructions, context: g.Context, limit: g.Limit,
			allowed: g.Allowed, leftOut: g.LeftOut, form: form})
	if err != nil {
		return nil, err
	}
	return &Screened{root: g.Root, res: res}, nil
}

// Redacted is how many secrets were blanked in what would be sent.
func (s *Screened) Redacted() int { return s.res.Redacted }

// MaskedIn names where they were blanked, or is "".
func (s *Screened) MaskedIn() string { return s.res.maskedIn }

// InPart is the touched files sent in part.
func (s *Screened) InPart() []string { return s.res.InPart }

// Bytes is the size of what Send sends: the instructions and the material, as
// screened.
func (s *Screened) Bytes() int { return len(s.res.instr) + len(s.res.clean) }

// Dispatch is the call's part of a send.
type Dispatch struct {
	Config *oracle.APIConfig
	Target oracle.Target
	// Creds resolves the key by name; nil is the person's own store.
	Creds credential.Source
	// FirstByteWait is how long to wait for the answer to begin; 0 is
	// DefaultFirstByteWait.
	FirstByteWait time.Duration
	// Settings are the request's settings, as the provider's kind names them.
	Settings oracle.Settings
}

// Reply is what one send came to.
type Reply struct {
	// Text is the answer, cleaned of control runes.
	Text []byte
	// Record is the call's record: the model reported, the tokens.
	Record oracle.CallRecord
	// Sent says the material may have left this machine, which counts as sent.
	Sent bool
	// Unfinished says why the answer is not a whole one, or is "".
	Unfinished string
	// Trace is the record a call without an answer leaves, or "".
	Trace string
}

// Send sends the screened material once. With an error, Reply.Sent says
// whether the material may have left.
func (s *Screened) Send(ctx context.Context, d Dispatch) (Reply, error) {
	if d.Creds == nil {
		d.Creds = credential.UserStore()
	}
	if d.FirstByteWait == 0 {
		d.FirstByteWait = DefaultFirstByteWait
	}
	if d.FirstByteWait < 0 || d.FirstByteWait > MaxFirstByteWait {
		return Reply{}, modelapi.RefusedBeforeCall(modelapi.OwnWords(refuse(2,
			"the wait for an answer to begin must be over 0 and at most %s; nothing was sent", MaxFirstByteWait)))
	}
	res := s.res
	res.Provider, res.Model = d.Target.Provider, d.Target.Model
	payload, rec, out, err := send(ctx, res, s.root, d)
	if err != nil {
		return Reply{Sent: out.sent, Trace: out.kept}, err
	}
	return Reply{Text: []byte(strings.TrimSpace(termsafe.SanitizeBlock(string(payload)))), Record: rec, Sent: true,
		Unfinished: cutShort(rec)}, nil
}
