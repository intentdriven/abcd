package vertexai

// converse.go is a conversation that offers the model tools
// (itd-2612241131523235): every request declares them as
// functionDeclarations, the model asks with a functionCall part, and the next
// request answers each with a functionResponse part, until the model answers
// in text. The model's own turn goes back part for part as it came, since a
// model that thinks puts a thought signature on a part and refuses a later
// request that does not carry it where it stood. Each request reports its own
// usage, the history it carries counted again, so what the conversation used
// is the sum. The reference this follows:
//   - function calling, and answering several calls of one turn:
//     https://docs.cloud.google.com/vertex-ai/generative-ai/docs/multimodal/function-calling
//   - the declarations' shapes:
//     https://docs.cloud.google.com/vertex-ai/generative-ai/docs/model-reference/function-calling
//   - thought signatures:
//     https://docs.cloud.google.com/vertex-ai/generative-ai/docs/thought-signatures
//   - the response, its finish reasons and usageMetadata:
//     https://docs.cloud.google.com/vertex-ai/generative-ai/docs/reference/rest/v1/GenerateContentResponse
//   - functionCallingConfig's modes, NONE predicting no call:
//     https://docs.cloud.google.com/gemini-enterprise-agent-platform/reference/rest/v1/projects.locations.cachedContents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/termsafe"
)

const (
	// maxRounds is the most requests of one conversation, whatever its caller
	// allows.
	maxRounds = 64
	// maxCallsPerTurn is the most calls of one turn that are served; a call
	// past it is answered with an error.
	maxCallsPerTurn = 32
	// lastNote asks for the answer where no tool can be called any more.
	lastNote = "This is your last turn and no tool can be called any more. Give your whole answer now, from what you have read."
)

// LastNoteBytes is the text a first request that is also the last holds besides
// what the caller sent, for a caller that bounds a request's size.
const LastNoteBytes = len(lastNote)

var _ modelapi.Converser = (*Client)(nil)

type declaration struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

type toolSet struct {
	FunctionDeclarations []declaration `json:"functionDeclarations"`
}

type toolConfig struct {
	FunctionCallingConfig struct {
		Mode string `json:"mode"`
	} `json:"functionCallingConfig"`
}

// conversation is one request of a conversation. Its turns are kept as they
// are sent, the model's own among them.
type conversation struct {
	SystemInstruction *turn                      `json:"systemInstruction,omitempty"`
	Contents          []json.RawMessage          `json:"contents"`
	Tools             []toolSet                  `json:"tools,omitempty"`
	ToolConfig        *toolConfig                `json:"toolConfig,omitempty"`
	GenerationConfig  map[string]json.RawMessage `json:"generationConfig,omitempty"`
}

type rawTurn struct {
	Role  string            `json:"role"`
	Parts []json.RawMessage `json:"parts"`
}

type functionResponse struct {
	FunctionResponse struct {
		ID       string          `json:"id,omitempty"`
		Name     string          `json:"name"`
		Response json.RawMessage `json:"response"`
	} `json:"functionResponse"`
}

// Converse sends req with talk's tools and answers the model's calls through
// talk until it answers in text. The result is that answer, admitted as
// Complete admits one, with the usage of every request summed. A failure
// after the first request is not one Status, ErrNoAnswer or
// ErrRefusedBeforeCall reads: requests before it may be billed.
func (c *Client) Converse(ctx context.Context, req modelapi.Request, talk modelapi.Talk, contract func([]byte) error) (modelapi.Result, error) {
	refused := func(err error) (modelapi.Result, error) {
		return modelapi.Result{}, modelapi.RefusedBeforeCall(modelapi.OwnWords(err))
	}
	first, err := build(req)
	if err != nil {
		return refused(err)
	}
	body := conversation{SystemInstruction: first.SystemInstruction, GenerationConfig: first.GenerationConfig}
	var declared []declaration
	for _, t := range talk.Tools() {
		declared = append(declared, declaration(t))
	}
	var (
		// history is the turns sent so far; answers the parts of the user turn
		// that answers the model's last one.
		history []json.RawMessage
		answers []functionResponse
		used    usageSum
		model   string
	)
	for _, t := range first.Contents {
		raw, err := json.Marshal(t)
		if err != nil {
			return refused(err)
		}
		history = append(history, raw)
	}
	for n := 1; ; n++ {
		size, err := requestSize(body, history, answers, declared)
		if err != nil {
			return refused(err)
		}
		step, why := talk.Next(n, size)
		if n >= maxRounds && step == modelapi.StepTools {
			step = modelapi.StepLast
		}
		if step == modelapi.StepStop {
			stop := c.fail(fmt.Sprintf("the conversation was stopped before request %d: %s", n, why))
			if n == 1 {
				return refused(stop)
			}
			return modelapi.Result{}, modelapi.OwnWords(stop)
		}
		last := step == modelapi.StepLast
		body.Tools, body.ToolConfig = []toolSet{{FunctionDeclarations: declared}}, nil
		switch {
		case last && n == 1:
			body.Tools = nil
			note, err := json.Marshal(part{Text: lastNote})
			if err != nil {
				return refused(err)
			}
			if history, err = withPart(history, note); err != nil {
				return refused(err)
			}
		case last:
			body.ToolConfig = &toolConfig{}
			body.ToolConfig.FunctionCallingConfig.Mode = "NONE"
			noted(answers)
		}
		if len(answers) > 0 {
			raw, err := userTurn(answers)
			if err != nil {
				return modelapi.Result{}, c.broken(n, err)
			}
			history, answers = append(history, raw), nil
		}
		body.Contents = history
		sent, err := json.Marshal(body)
		if err != nil {
			return refused(err)
		}

		a := assembled{keep: true}
		err = c.exchange(ctx, req.Model, sent, &a)
		reported := modelapi.CleanModel(c.errs.Scrub(a.model))
		if err == nil && model != "" && a.model != "" && a.model != model {
			err = c.fail(c.host + " reported more than one model in one conversation, so what answered cannot be shown; the answer is refused rather than used")
		}
		model = a.model
		used.add(a.usage)
		// An answer with no finish reason was cut off, so what it counted is no
		// count of the whole request.
		ended := err
		if ended == nil && a.finish == "" {
			ended = c.fail(c.host + "'s answer ended before it was complete")
		}
		if derr := talk.Done(modelapi.Round{N: n, Bytes: len(sent), Model: reported, Usage: a.usage, Err: ended}); derr != nil {
			return modelapi.Result{}, c.broken(n, derr)
		}
		if err != nil {
			if n == 1 {
				return modelapi.Result{}, err
			}
			return modelapi.Result{}, c.broken(n, err)
		}

		if len(a.calls) == 0 {
			res, err := c.admit(&a, req.Model, contract)
			if err != nil {
				var rejected *modelapi.RejectedAnswer
				if errors.As(err, &rejected) {
					rejected.Usage = used.usage()
				} else if n > 1 {
					return modelapi.Result{}, c.broken(n, err)
				}
				return modelapi.Result{}, err
			}
			res.Usage = used.usage()
			return res, nil
		}
		var unserved string
		switch {
		case a.finish != "STOP":
			unserved = fmt.Sprintf("asked for a tool in a turn that did not finish (finishReason %s)", modelapi.CleanModel(c.errs.Scrub(a.finish)))
		case strings.TrimSpace(a.model) == "":
			unserved = "asked for a tool and reported no model version, so what asked cannot be shown"
		case last:
			unserved = "asked for a tool after it was told to answer"
		}
		if unserved != "" {
			return modelapi.Result{}, &modelapi.RejectedAnswer{Model: reported, Usage: used.usage(),
				Err: c.fail(c.host + " " + unserved + ", so there is no answer")}
		}
		turnRaw, err := json.Marshal(rawTurn{Role: "model", Parts: a.parts})
		if err != nil {
			return modelapi.Result{}, c.broken(n, err)
		}
		history = append(history, turnRaw)
		for i, call := range a.calls {
			if err := ctx.Err(); err != nil {
				return modelapi.Result{}, c.broken(n, err)
			}
			var r functionResponse
			r.FunctionResponse.ID, r.FunctionResponse.Name = call.ID, call.Name
			if i < maxCallsPerTurn {
				// The arguments keep this connection's project, which a
				// file's name or a word searched for may hold; they are
				// looked up, never recorded.
				r.FunctionResponse.Response = talk.Answer(ctx, c.scrubber.Answer(call.Name), json.RawMessage(c.scrubber.Answer(string(call.Args))),
					func(answer json.RawMessage) int {
						return sizeWith(body, history, answers, declared, a.calls[i:], answer)
					})
			} else {
				r.FunctionResponse.Response = json.RawMessage(fmt.Sprintf(`{"error":"one turn may make %d calls; this one was not served"}`, maxCallsPerTurn))
			}
			if !json.Valid(r.FunctionResponse.Response) {
				r.FunctionResponse.Response = json.RawMessage(`{"error":"the tool gave no answer"}`)
			}
			answers = append(answers, r)
		}
		// A stop while the last call was served ends it here: the next request
		// would not leave, and is neither asked for nor counted.
		if err := ctx.Err(); err != nil {
			return modelapi.Result{}, c.broken(n, err)
		}
	}
}

// WithoutOwnProject is text with the project base names removed, for text of
// the caller's own that enters a record or a message.
func WithoutOwnProject(text, base string) string {
	u, err := url.Parse(base)
	if err != nil {
		return text
	}
	if project := ownProject(u.Path); project != nil {
		text = project.ReplaceAllString(text, "<redacted>")
	}
	return text
}

// refusal stands for the answer of a call not yet served, at the most room a
// refusal takes.
var refusal = json.RawMessage(`{"error":"` + strings.Repeat("x", modelapi.RefusalRoom-len(`{"error":""}`)) + `"}`)

// sizeWith is the size of the next request where calls[0] is answered with
// answer, or with a refusal where it is nil, and every later call is refused.
func sizeWith(body conversation, history []json.RawMessage, answers []functionResponse, declared []declaration,
	calls []functionCall, answer json.RawMessage,
) int {
	all := slices.Clone(answers)
	for j, call := range calls {
		var r functionResponse
		r.FunctionResponse.ID, r.FunctionResponse.Name, r.FunctionResponse.Response = call.ID, call.Name, refusal
		if j == 0 && answer != nil {
			r.FunctionResponse.Response = answer
		}
		all = append(all, r)
	}
	size, err := requestSize(body, history, all, declared)
	if err != nil {
		return math.MaxInt
	}
	return size
}

// ownProject matches the project a base address's path names, or is nil.
func ownProject(basePathOf string) *regexp.Regexp {
	if m := basePath.FindStringSubmatch(basePathOf); m != nil && len(m[1]) >= 3 {
		return regexp.MustCompile(`(?i)` + regexp.QuoteMeta(m[1]))
	}
	return nil
}

// brokenConversation is a failure after a request that was answered. It is
// not unwrapped to a status or to a refusal made before a call, which would
// read as nothing having been billed.
type brokenConversation struct {
	msg   string
	cause error
}

func (e *brokenConversation) Error() string { return e.msg }

// Is reads the causes a caller words its own advice by.
func (e *brokenConversation) Is(target error) bool {
	return (target == modelapi.ErrFirstByteLimit || target == context.Canceled || target == context.DeadlineExceeded) &&
		errors.Is(e.cause, target)
}

func (c *Client) broken(n int, cause error) error {
	return &brokenConversation{cause: cause, msg: termsafe.Sanitize(fmt.Sprintf(
		"the conversation broke at request %d: %s", n, c.errs.Scrub(cause.Error())))}
}

// requestSize is a size in bytes no form of the next request passes: the
// request with the tools declared and the turns as they stand, and
// modelapi.LastRoom for the note and the mode a last request adds.
func requestSize(body conversation, history []json.RawMessage, answers []functionResponse, declared []declaration) (int, error) {
	body.Contents, body.Tools = history, []toolSet{{FunctionDeclarations: declared}}
	raw, err := json.Marshal(body)
	if err != nil {
		return 0, err
	}
	size := len(raw) + modelapi.LastRoom
	if len(answers) > 0 {
		next, err := userTurn(answers)
		if err != nil {
			return 0, err
		}
		size += len(next) + 1
	}
	return size, nil
}

// userTurn is the turn that answers a model's calls, in the order it made
// them.
func userTurn(answers []functionResponse) (json.RawMessage, error) {
	t := rawTurn{Role: "user"}
	for _, a := range answers {
		raw, err := json.Marshal(a)
		if err != nil {
			return nil, err
		}
		t.Parts = append(t.Parts, raw)
	}
	return json.Marshal(t)
}

// noted puts the last turn's note into the last answer, so it travels as the
// tool's own word beside what was read.
func noted(answers []functionResponse) {
	if len(answers) == 0 {
		return
	}
	r := &answers[len(answers)-1].FunctionResponse
	var members map[string]json.RawMessage
	if json.Unmarshal(r.Response, &members) != nil || members == nil {
		members = map[string]json.RawMessage{}
	}
	members["note"], _ = json.Marshal(lastNote)
	if raw, err := json.Marshal(members); err == nil {
		r.Response = raw
	}
}

// withPart is history with p added to its last turn.
func withPart(history []json.RawMessage, p json.RawMessage) ([]json.RawMessage, error) {
	if len(history) == 0 {
		return nil, errors.New("there is no turn to add to")
	}
	var t rawTurn
	if err := json.Unmarshal(history[len(history)-1], &t); err != nil {
		return nil, err
	}
	t.Parts = append(t.Parts, p)
	raw, err := json.Marshal(t)
	if err != nil {
		return nil, err
	}
	return append(history[:len(history)-1:len(history)-1], raw), nil
}

// usageSum adds the counts of every request. A count no request reported
// stays nil.
type usageSum struct {
	sum  modelapi.Usage
	read bool
}

func (s *usageSum) add(u *modelapi.Usage) {
	if u == nil {
		return
	}
	s.read = true
	for _, f := range []struct {
		into **int
		n    *int
	}{{&s.sum.PromptTokens, u.PromptTokens}, {&s.sum.CompletionTokens, u.CompletionTokens},
		{&s.sum.TotalTokens, u.TotalTokens}, {&s.sum.CachedTokens, u.CachedTokens},
		{&s.sum.ReasoningTokens, u.ReasoningTokens}} {
		if f.n == nil {
			continue
		}
		total := *f.n
		if *f.into != nil {
			total += **f.into
		}
		*f.into = &total
	}
}

func (s *usageSum) usage() *modelapi.Usage {
	if !s.read {
		return nil
	}
	u := s.sum
	return &u
}
