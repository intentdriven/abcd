package vertexai

// stream.go reads a streamed Vertex answer: server-sent events, one
// GenerateContentResponse per data line, assembled into the answer one
// generateContent body would have carried, under the call's limits. Vertex
// sends no end marker, so an answer is complete only when an event gave a
// finish reason. A body that is not an event stream is read as a JSON array
// of responses, or as one response (a gateway answering as generateContent).

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// response is the part of a GenerateContentResponse the adapter reads. The
// usage is read leniently (readUsage): a member of another type than the
// protocol's is a count not reported, never a refusal of the answer.
type response struct {
	Candidates     []candidate `json:"candidates"`
	PromptFeedback *struct {
		BlockReason        string `json:"blockReason"`
		BlockReasonMessage string `json:"blockReasonMessage"`
	} `json:"promptFeedback"`
	UsageMetadata json.RawMessage `json:"usageMetadata"`
	ModelVersion  string          `json:"modelVersion"`
	ResponseID    string          `json:"responseId"`
	Error         json.RawMessage `json:"error"`
}

type candidate struct {
	Index   int `json:"index"`
	Content struct {
		Parts []candidatePart `json:"parts"`
	} `json:"content"`
	FinishReason string `json:"finishReason"`
}

// candidatePart is what the adapter reads of one part of an answer, and the
// part as it came: a conversation sends a model's turn back unchanged, since a
// thought signature stands on the part it was sent with.
type candidatePart struct {
	Text         *string       `json:"text"`
	Thought      bool          `json:"thought"`
	FunctionCall *functionCall `json:"functionCall"`
	raw          json.RawMessage
}

// functionCall is a model's ask for a tool. ID is sent by some models and
// goes back with the answer.
type functionCall struct {
	ID   string          `json:"id"`
	Name string          `json:"name"`
	Args json.RawMessage `json:"args"`
}

func (p *candidatePart) UnmarshalJSON(b []byte) error {
	type plain candidatePart
	if err := json.Unmarshal(b, (*plain)(p)); err != nil {
		return err
	}
	p.raw = bytes.Clone(b)
	return nil
}

// assembled is an answer as read, from one body or from a stream's events.
type assembled struct {
	model     string
	id        string
	finish    string
	content   strings.Builder
	usage     *modelapi.Usage
	candidate bool // an event carried the first candidate
	// keep is set for a request of a conversation: the first candidate's
	// parts are kept as they came, with the calls among them.
	keep  bool
	parts []json.RawMessage
	kept  int
	calls []functionCall
}

// readSSE assembles an event stream into a. Each data
// line is one event; a comment, a blank line and any other field are read
// past, and only an event re-arms the event limit. One event, the assembled
// answer and the whole stream are each bounded.
func (c *Client) readSSE(l *modelapi.Limits, body io.Reader, a *assembled) error {
	l.WatchEvents(c.events)
	sc := bufio.NewScanner(modelapi.Capped(body, maxStreamBytes))
	sc.Buffer(make([]byte, 0, 64<<10), MaxResponseBytes)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " ")
		var r response
		if err := json.Unmarshal([]byte(data), &r); err != nil {
			// The decoder's message can quote the event; it is dropped.
			return c.fail(c.host + " answered with a stream event that is not a GenerateContentResponse (not a JSON object of the protocol's shape)")
		}
		l.Event()
		if err := c.absorb(a, r, []byte(data)); err != nil {
			return err
		}
	}
	if err := sc.Err(); err != nil {
		switch {
		case errors.Is(err, bufio.ErrTooLong):
			return c.fail(fmt.Sprintf("%s streamed one event larger than %d bytes, so it is refused unread", c.host, MaxResponseBytes))
		case errors.Is(err, modelapi.ErrStreamTooLarge):
			return c.fail(fmt.Sprintf("%s answered with a stream larger than %d bytes, so it is refused", c.host, maxStreamBytes))
		}
		return c.wire().CallError(l, err)
	}
	return nil
}

// readJSON reads a body that is not an event stream: a JSON array of
// responses, or one response.
func (c *Client) readJSON(l *modelapi.Limits, body io.Reader, a *assembled) error {
	raw, err := io.ReadAll(io.LimitReader(body, MaxResponseBytes+1))
	if err != nil {
		return c.wire().CallError(l, err)
	}
	if len(raw) > MaxResponseBytes {
		return c.fail(fmt.Sprintf("%s answered with a body larger than %d bytes, so it is refused unread", c.host, MaxResponseBytes))
	}
	notOurs := c.fail(c.host + " answered with a body that is not a GenerateContentResponse or a list of them (not JSON of the protocol's shape)")
	var events []json.RawMessage
	switch t := bytes.TrimSpace(raw); {
	case len(t) > 0 && t[0] == '[':
		if json.Unmarshal(t, &events) != nil {
			return notOurs
		}
	case len(t) > 0 && t[0] == '{':
		events = []json.RawMessage{t}
	default:
		return notOurs
	}
	for _, e := range events {
		var r response
		if json.Unmarshal(e, &r) != nil {
			return notOurs
		}
		if err := c.absorb(a, r, e); err != nil {
			return err
		}
	}
	return nil
}

// absorb adds one response to the answer: an error member or a blocked
// prompt refuses it, the model version and the response id must not change
// between events, the first candidate's text is appended with its thought
// parts skipped, its finish reason kept, and the last usage read wins.
func (c *Client) absorb(a *assembled, r response, raw []byte) error {
	if len(r.Error) > 0 && string(r.Error) != "null" {
		msg := c.host + " reported an error in its answer"
		if said := c.errs.ProviderSaid(raw); said != "" {
			msg += ": " + said
		}
		return c.fail(msg)
	}
	if pf := r.PromptFeedback; pf != nil && pf.BlockReason != "" {
		msg := fmt.Sprintf("%s blocked the prompt (blockReason %s), so there is no answer", c.host, modelapi.CleanModel(c.errs.Scrub(pf.BlockReason)))
		if said := strings.TrimSpace(pf.BlockReasonMessage); said != "" {
			msg += ": " + termsafe.Sanitize(modelapi.Bound(c.errs.Scrub(said)))
		}
		return c.fail(msg)
	}
	switch {
	case r.ModelVersion == "":
	case a.model == "":
		a.model = r.ModelVersion
	case r.ModelVersion != a.model:
		// The denylist judges the model reported; an answer from two models
		// cannot show which one answered.
		return c.fail(c.host + " reported more than one model in one answer, so what answered cannot be shown; the answer is refused rather than used")
	}
	switch {
	case r.ResponseID == "":
	case a.id == "":
		a.id = r.ResponseID
	case r.ResponseID != a.id:
		return c.fail(c.host + " named more than one response id in one answer, so it is not one answer; it is refused rather than used")
	}
	for _, cand := range r.Candidates {
		if cand.Index != 0 {
			continue
		}
		a.candidate = true
		for _, p := range cand.Content.Parts {
			if a.keep {
				if a.kept += len(p.raw); a.kept > MaxResponseBytes {
					return c.fail(fmt.Sprintf("%s streamed a turn larger than %d bytes, so it is refused", c.host, MaxResponseBytes))
				}
				a.parts = append(a.parts, p.raw)
				if p.FunctionCall != nil {
					a.calls = append(a.calls, *p.FunctionCall)
				}
			}
			if p.Thought || p.Text == nil {
				continue
			}
			if a.content.Len()+len(*p.Text) > MaxResponseBytes {
				return c.fail(fmt.Sprintf("%s streamed an answer larger than %d bytes, so it is refused", c.host, MaxResponseBytes))
			}
			a.content.WriteString(*p.Text)
		}
		if cand.FinishReason != "" {
			a.finish = cand.FinishReason
		}
	}
	if u := readUsage(r.UsageMetadata); u != nil {
		a.usage = u
	}
	return nil
}

// admit holds an answer as read to the adapter's rules and the caller's
// output contract, and returns the result a caller records.
func (c *Client) admit(a *assembled, asked string, contract func([]byte) error) (modelapi.Result, error) {
	switch {
	case !a.candidate:
		return modelapi.Result{}, c.fail(c.host + " answered with no candidate, so there is no answer to read")
	case a.finish == "":
		return modelapi.Result{}, c.fail(c.host + "'s answer ended before the answer was complete (no finishReason), so it is refused rather than used")
	case strings.TrimSpace(a.model) == "":
		// An answer that names no model cannot show what answered, and no
		// oracle.denylist entry could match it (iss-2609300805371434).
		return modelapi.Result{}, c.fail(c.host + " reported no model version with its answer, so what answered cannot be shown; the answer is refused rather than used")
	}
	text := a.content.String()
	// A verification call asks for a few tokens alone, and a model may spend
	// them all thinking: a cap reached with no text still proves the key and
	// the model. Any other call with no text has no answer. The verification
	// call is the one with no contract (dcn-2612100802417067).
	// From here the answer arrived whole and names a model, so a refusal of it
	// carries what it is charged by.
	rejected := func(err error) (modelapi.Result, error) {
		return modelapi.Result{}, &modelapi.RejectedAnswer{Model: modelapi.CleanModel(c.errs.Scrub(a.model)), Usage: a.usage,
			Text: strings.TrimSpace(text) != "", Err: err}
	}
	if strings.TrimSpace(text) == "" && (a.finish != "MAX_TOKENS" || contract != nil) {
		return rejected(c.fail(fmt.Sprintf("%s answered with no text (finishReason %s), so there is no answer to use",
			c.host, modelapi.CleanModel(c.errs.Scrub(a.finish)))))
	}
	// The model version, the finish reason and the response id are Vertex's
	// own text, recorded, and the model quoted in a denylist refusal, so they
	// are scrubbed, bounded and cleaned of hidden runes. Vertex names no
	// upstream provider, so Provider stays empty: not reported.
	res := modelapi.Result{ModelAsked: asked, ModelReported: modelapi.CleanModel(c.errs.Scrub(a.model)),
		FinishReason: modelapi.CleanModel(c.errs.Scrub(a.finish)), GenerationID: modelapi.CleanModel(c.errs.Scrub(a.id)),
		Usage: a.usage}
	res.Content = []byte(c.scrubber.Answer(modelapi.Unfence(text)))
	if contract != nil {
		if err := contract(res.Content); err != nil {
			return rejected(c.fail("the answer does not satisfy the output contract, so it is refused rather than used: " +
				termsafe.Sanitize(modelapi.Bound(c.errs.Scrub(err.Error())))))
		}
	}
	return res, nil
}

// readUsage reads Vertex's usageMetadata into the seam's counts, field by
// field: prompt from promptTokenCount, completion from candidatesTokenCount
// plus thoughtsTokenCount (the thoughts are billed as output), reasoning from
// thoughtsTokenCount, total from totalTokenCount and cached from
// cachedContentTokenCount. Vertex reports no cache write and no cost, so both
// stay nil (dcn-2612081302100738). A field of another type, a null or a
// negative count is left unread; nil when nothing reads.
func readUsage(raw json.RawMessage) *modelapi.Usage {
	var m map[string]json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &m) != nil || m == nil {
		return nil
	}
	count := func(raw json.RawMessage) *int {
		var n int
		if len(raw) == 0 || string(bytes.TrimSpace(raw)) == "null" || json.Unmarshal(raw, &n) != nil || n < 0 {
			return nil
		}
		return &n
	}
	u := &modelapi.Usage{
		PromptTokens:    count(m["promptTokenCount"]),
		TotalTokens:     count(m["totalTokenCount"]),
		CachedTokens:    count(m["cachedContentTokenCount"]),
		ReasoningTokens: count(m["thoughtsTokenCount"]),
	}
	if cand := count(m["candidatesTokenCount"]); cand != nil {
		n := *cand
		if u.ReasoningTokens != nil {
			n += *u.ReasoningTokens
		}
		u.CompletionTokens = &n
	}
	if u.PromptTokens == nil && u.TotalTokens == nil && u.CachedTokens == nil && u.ReasoningTokens == nil && u.CompletionTokens == nil {
		return nil
	}
	return u
}
