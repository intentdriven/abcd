package modelapi

// tools.go is the seam for a call that offers the model tools
// (itd-2612241131523235): the model asks for a tool, abcd answers it itself,
// and the conversation goes round until the model answers. What a tool does
// and how far a conversation may go are the caller's (Talk); how a call and
// its answer travel is a protocol's adapter's (Converser). A call made
// through Client.Complete offers no tool.

import (
	"context"
	"encoding/json"
)

// Tool is one function a conversation offers the model.
type Tool struct {
	Name        string
	Description string
	// Parameters is the object schema of its arguments, in the subset of
	// OpenAPI the protocols share, its type names in upper case.
	Parameters json.RawMessage
}

// RefusalRoom is the room a refusal of a call takes at most: the text of the
// answer that says a call is not served.
const RefusalRoom = 256

// LastRoom is the room a request's size keeps, beside the request with its
// tools offered, for what a last one adds: the words that turn the calls off and
// ask for the answer.
const LastRoom = 256

// Step is what a conversation's next request may do.
type Step int

const (
	// StepTools offers the tools: the model may ask again.
	StepTools Step = iota
	// StepLast asks the model once for its answer, with no further tool call.
	StepLast
	// StepStop sends nothing more.
	StepStop
)

// Round is one request of a conversation as it ended.
type Round struct {
	// N counts the requests from 1, and Bytes is the size of the one sent,
	// which no count of its tokens passes.
	N     int
	Bytes int
	// Model is the model the provider reported, cleaned as Result's is;
	// empty when it reported none.
	Model string
	// Usage is what the provider counted for this request alone.
	Usage *Usage
	// Err is why the request drew no usable answer, nil where it did.
	Err error
}

// Talk is the caller's side of a conversation that offers tools.
type Talk interface {
	// Tools is what the model is offered.
	Tools() []Tool
	// Answer answers one call with a JSON object, holding an "error" member
	// where the call cannot be served. name and args are the model's own text
	// and untrusted. size is the size of the next request, as Next is asked
	// about it, where this call is answered with answer, the answers of the
	// turn so far stand as they are and every later call of the turn is
	// refused in RefusalRoom bytes; a nil answer is such a refusal of this
	// call. It never ends the conversation.
	Answer(ctx context.Context, name string, args json.RawMessage, size func(answer json.RawMessage) int) json.RawMessage
	// Next is asked before each request, with a size in bytes no form of it
	// passes, and says what the request may do and, for a step that is not
	// StepTools, why.
	Next(round, bytes int) (Step, string)
	// Done is told of each request that was sent. An error ends the
	// conversation there, before anything more is handed over.
	Done(r Round) error
}

// Converser is a client whose protocol lets a model ask for tools. Its result
// is the final answer, held to contract as Complete holds one, with the
// counts of every request summed in Usage.
type Converser interface {
	Converse(ctx context.Context, req Request, talk Talk, contract func([]byte) error) (Result, error)
}
