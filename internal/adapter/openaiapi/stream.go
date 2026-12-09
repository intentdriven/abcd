package openaiapi

// stream.go reads a streamed chat completion (iss-2610030931521214): the
// protocol's server-sent events, one chunk per data line and data: [DONE] at
// the end, assembled into the answer a single body would have carried, under
// the call's three limits.

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
)

// limits is one call's bounds (modelapi.Limits): the total cap, the
// first-byte and idle limits, and on a stream the event limit, applied
// through the request's context, so whichever fires cancels the request and
// net/http closes the connection.
type limits = modelapi.Limits

// limit starts the call's total cap. The first-byte limit starts when the
// brief is sent (Limits.Send), so the checks made before it (size.go) are
// spent inside the total cap and never added to it.
func (c *Client) limit(parent context.Context) *limits {
	return modelapi.StartLimits(parent, c.timeout, c.idle)
}

// chunk is the part of a chat-completion chunk the adapter reads. A delta's
// other members (the role, a reasoning model's reasoning) are not the answer
// and are not read.
type chunk struct {
	Model   string `json:"model"`
	Choices []struct {
		Index int `json:"index"`
		Delta struct {
			Content *string `json:"content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
		// Logprobs is kept raw and read only by a call that asked
		// (logprobs.go).
		Logprobs json.RawMessage `json:"logprobs"`
	} `json:"choices"`
	servedBy
	Error json.RawMessage `json:"error"`
}

// readStream assembles an event stream into the answer and admits it. Each
// data line is one event (the servers that speak the protocol send one chunk
// per line); a comment (a keep-alive), a blank line and any other field are
// read past, and only an event re-arms the event limit. data: [DONE] ends the
// answer. A stream that closes before it still holds a complete answer when a
// chunk gave a finish reason; one with neither was cut off and is refused. One
// event, the assembled answer and the whole stream are each bounded.
func (c *Client) readStream(l *limits, body io.Reader, asked string, contract func([]byte) error) (Result, error) {
	l.WatchEvents(c.events)
	sc := bufio.NewScanner(modelapi.Capped(body, maxStreamBytes))
	sc.Buffer(make([]byte, 0, 64<<10), MaxResponseBytes)
	var (
		a      assembled
		chosen bool // a chunk carried the answer's choice
		done   bool
	)
	for !done && sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " ")
		if data == "[DONE]" {
			done = true
			continue
		}
		var ch chunk
		if err := json.Unmarshal([]byte(data), &ch); err != nil {
			// The decoder's message can quote the event; it is dropped.
			return Result{}, c.fail(c.host + " answered with a stream event that is not a chat completion chunk (not a JSON object of the protocol's shape)")
		}
		if isError(ch.Error) {
			return Result{}, c.reportedError([]byte(data))
		}
		l.Event()
		switch {
		case ch.Model == "":
		case a.model == "":
			a.model = ch.Model
		case ch.Model != a.model:
			// The denylist judges the model reported; an answer from two
			// models cannot show which one answered.
			return Result{}, c.fail(c.host + " reported more than one model in one answer, so what answered cannot be shown; the answer is refused rather than used")
		}
		// The usage arrives in a chunk of its own after the finish reason
		// when the request asked for it, which is why the stream is read to
		// [DONE] rather than to the finish reason.
		ch.servedBy.readInto(&a)
		for _, choice := range ch.Choices {
			if choice.Index != 0 {
				continue
			}
			chosen = true
			if p := choice.Delta.Content; p != nil {
				if a.content.Len()+len(*p) > MaxResponseBytes {
					return Result{}, c.fail(fmt.Sprintf("%s streamed an answer larger than %d bytes, so it is refused", c.host, MaxResponseBytes))
				}
				a.content.WriteString(*p)
			}
			if p := choice.FinishReason; p != nil && *p != "" {
				a.finish = *p
			}
			c.readLogprobs(choice.Logprobs, &a)
		}
	}
	if err := sc.Err(); err != nil {
		switch {
		case errors.Is(err, bufio.ErrTooLong):
			return Result{}, c.fail(fmt.Sprintf("%s streamed one event larger than %d bytes, so it is refused unread", c.host, MaxResponseBytes))
		case errors.Is(err, modelapi.ErrStreamTooLarge):
			return Result{}, c.fail(fmt.Sprintf("%s answered with a stream larger than %d bytes, so it is refused", c.host, maxStreamBytes))
		}
		return Result{}, c.callError(l, err)
	}
	if !done && a.finish == "" {
		return Result{}, c.fail(c.host + "'s stream ended before the answer was complete (no finish reason and no [DONE]), so it is refused rather than used")
	}
	if !chosen {
		return Result{}, c.noChoice()
	}
	return c.admit(&a, asked, contract)
}
