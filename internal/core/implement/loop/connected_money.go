package loop

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/adapter/openaiapi"
	"github.com/intentdriven/abcd/internal/adapter/vertexai"
	"github.com/intentdriven/abcd/internal/core/landreview"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
)

// connected_money.go holds the money of a connected review
// (spc-2612281014127771 step 3, dcn-2612261157549652,
// dcn-2612280908258358): the most the request can cost is set aside on the
// spending ledger, under the key the provider's block names, before the request
// leaves, and the reservation is settled as soon as the call ends. No gate on
// the call's own path reserves anything today, so the review opens the
// reservation itself.
//
// The reservation is marked as released just before the request is sent. A step
// cut short therefore leaves the ledger to settle it once the process is gone:
// one made for a key at nothing before that mark and whole after it. A block
// with no key is reserved by block alone, and the ledger charges that one whole
// whenever it is left open.

// connectedLongest is the longest one call lasts: the adapters' own total limit,
// which a connected call does not change.
const connectedLongest = max(vertexai.DefaultTotalTimeout, openaiapi.DefaultTotalTimeout)

// connectedRates is the table a connected review is priced from and its model's
// largest listed output is read from; a test puts its own there.
var connectedRates = spendlimit.ShippedRates

// PriceConnectedForTest prices connected reviews from table in place of the one
// built into abcd, until restore is called. A test with made-up prices is the
// only caller.
func PriceConnectedForTest(table *spendlimit.RateTable) (restore func()) {
	old := connectedRates
	connectedRates = func() (*spendlimit.RateTable, error) { return table, nil }
	return func() { connectedRates = old }
}

// connectedSum is what is set aside for one request. A nil one is a call that
// costs nothing: every method does nothing on it.
type connectedSum struct {
	held    *spendlimit.Reservation
	rate    spendlimit.Rate
	asked   string
	ceiling int64
	// limit is the output limit the request states, and gateway says the reply
	// does not come from the provider's own address.
	limit   int64
	gateway bool
	now     func() time.Time
	// keyed says the sum was set aside for a key, and marked that it is marked
	// as released: what one left open is charged turns on both.
	keyed, marked bool
	// stays is what is said of the sum where it could not be written back, so
	// that it stays booked: "" where it was.
	stays string
}

// setAside holds the most a request of size bytes to model, asking for at most
// limit tokens of answer, can cost, against every day, week and month figure of
// the person's. An error says why nothing may be sent.
func (p *placeCall) setAside(provider oracle.Provider, model string, size int, limit int64) (*connectedSum, error) {
	ledger := &spendlimit.Ledger{Roots: p.cr.Roots, Now: p.o.now, Warn: func(w string) { p.warned = append(p.warned, p.reason(w)) }}
	switch {
	case !provider.Metered():
		// A block with no key that is not a Vertex block takes no money, unless
		// the person gave it a figure: the ledger says, and holds that one.
		if held, err := ledger.Holds(provider.Name); err != nil || !held {
			return nil, err
		}
	case provider.Key == "":
		return nil, fmt.Errorf("provider %s names no key, so what the review costs cannot be held against a key's limits: name one in its block", provider.Name)
	}
	table, err := connectedRates()
	if err != nil {
		return nil, err
	}
	ledger.UseTable(table)
	rate, err := ledger.Rate(model)
	if err != nil {
		return nil, err
	}
	// The sum rests on the request that is sent.
	ceiling, err := connectedCeiling(rate, size, limit, p.o.now())
	if err != nil {
		return nil, err
	}
	held, err := ledger.ReserveCall(spendlimit.Call{Block: provider.Name, Key: machineload.NewSecret(p.key),
		CeilingMicro: ceiling, Longest: connectedLongest})
	if err != nil {
		// A figure below the sum itself is waited on by raising it, not by any
		// period turning, so it is what is said.
		var reached *spendlimit.LimitReached
		var over *spendlimit.DoesNotFit
		var open *spendlimit.HeldByOpen
		if errors.As(err, &reached) || errors.As(err, &over) || errors.As(err, &open) {
			if low := ledger.TooLow(provider.Name, ceiling); low != nil {
				err = low
			}
		}
		return nil, err
	}
	return &connectedSum{held: held, rate: rate, asked: model, ceiling: ceiling, limit: limit,
		gateway: !provider.AtGoogle(), now: p.o.now, keyed: p.key != ""}, nil
}

// leaving records that the request is about to leave. Nothing is sent where it
// fails.
func (s *connectedSum) leaving() error {
	if s == nil {
		return nil
	}
	if err := s.held.MarkReleased(); err != nil {
		return err
	}
	s.marked = true
	return nil
}

// release gives the whole sum back: nothing was sent. One that cannot be
// written stays open, and the ledger settles it once the process is gone: at
// nothing where it was made for a key and is not marked as released, which says
// nothing, and whole otherwise, the one a block with no key holds among them,
// which is said.
func (s *connectedSum) release() string {
	if s == nil {
		return ""
	}
	if err := s.held.Settle(0, true); err != nil && (s.marked || !s.keyed) {
		s.stays = fmt.Sprintf("the whole %s"+chargedWhole+" once this step has ended, since it could not be given back (%v)",
			spendlimit.USD(s.ceiling), err)
	}
	return s.stays
}

// settle ends the reservation as the call ended. It says what the record says of
// the cost, and whether the call is charged anything.
func (s *connectedSum) settle(reply landreview.Reply, sendErr error) (said string, charged bool) {
	if s == nil {
		return "", false
	}
	cost, known := s.charge(reply, sendErr)
	if err := s.held.Settle(float64(cost)/1e6, known); err != nil {
		s.stays = fmt.Sprintf("the %s"+chargedWhole+" once this step has ended, since it could not be settled (%v)",
			spendlimit.USD(s.ceiling), err)
		return s.stays, true
	}
	return s.said(cost, known), !known || cost > 0
}

// chargedWhole stands in what is said of a sum that is, or will be, charged
// whole.
const chargedWhole = " set aside is charged"

// said is what the record says of a call charged cost.
func (s *connectedSum) said(cost int64, known bool) string {
	switch {
	case !known:
		return fmt.Sprintf("cost not known, so the whole %s"+chargedWhole+" (abcd's estimate)", spendlimit.USD(s.ceiling))
	case cost == 0:
		return "nothing charged"
	}
	return fmt.Sprintf("cost %s (abcd's estimate)", spendlimit.USD(cost))
}

// unsettled is what an answer's reply says of its cost as it is kept, which is
// before the sum is settled. A step that ends between the two leaves the whole
// sum charged, so a later step that files the reply says that too.
func (s *connectedSum) unsettled(reply landreview.Reply) string {
	if s == nil {
		return ""
	}
	cost, known := s.charge(reply, nil)
	if !known {
		return s.said(cost, known)
	}
	return fmt.Sprintf("%s; the whole %s set aside stays charged where the step could not settle it",
		s.said(cost, known), spendlimit.USD(s.ceiling))
}

// charge is what a call that ended as reply and err say is charged, known false
// where the whole sum stands. The rows are the ledger's, and what they give free
// is a closed list: a call whose name lookup or connection failed, one refused
// before any request, and a whole 4xx or 5xx reply with no usage. An answer
// that arrived whole and names the model asked is charged its own counts, and
// every other ending the whole sum, one where nothing was sent among them: a
// failed handshake, or a cancel or a deadline while connecting.
func (s *connectedSum) charge(reply landreview.Reply, err error) (micro int64, known bool) {
	var status *modelapi.StatusError
	var rejected *modelapi.RejectedAnswer
	switch {
	case err == nil:
		return s.priced(reply.Record.ModelReported, reply.Record.Counts, len(reply.Text) > 0)
	case errors.Is(err, modelapi.ErrUnreachable) || errors.Is(err, modelapi.ErrRefusedBeforeCall):
		return 0, true
	case errors.As(err, &status) && status.Code >= 400 && status.Whole && !status.Usage:
		return 0, true
	case errors.As(err, &rejected):
		return s.priced(rejected.Model, rejected.Usage, rejected.Text)
	}
	return 0, false
}

// priced is what an answer naming reported and counting usage cost, known false
// where its counts cannot price it at the model asked. A request that was sent
// had input, so a count of none in is no count, and so is a count of none out
// for an answer with text.
func (s *connectedSum) priced(reported string, usage *modelapi.Usage, text bool) (int64, bool) {
	if usage == nil || usage.PromptTokens != nil && *usage.PromptTokens == 0 || !pricedAs(s.asked, reported) {
		return 0, false
	}
	if text && outputCounted(*usage) <= 0 {
		return 0, false
	}
	cost, err := s.rate.Cost(spendlimit.Reply{Usage: *usage, OutputLimit: s.limit, Gateway: s.gateway}, s.now())
	if err != nil {
		return 0, false
	}
	return cost, true
}

// outputCounted is the output u counts beside the model's reasoning: the
// completion, or what the total holds over the input, less the reasoning.
func outputCounted(u modelapi.Usage) int {
	count := func(n *int) int {
		if n == nil {
			return 0
		}
		return *n
	}
	out := count(u.CompletionTokens)
	if u.TotalTokens != nil {
		out = max(out, *u.TotalTokens-count(u.PromptTokens))
	}
	return out - count(u.ReasoningTokens)
}

// versionTail is one dated or numbered version after a model's name.
var versionTail = regexp.MustCompile(`^(?:[-@][0-9]{3,}|-[0-9]{2}-[0-9]{2}|-[0-9]{2}-[0-9]{4}|-[0-9]{4}-[0-9]{2}(?:-[0-9]{2})?)$`)

// pricedAs reports whether an answer from reported is priced as asked: that
// name, or that name followed only by a dated or numbered version. It is
// narrower than the comparison that accepts a review, which also folds a
// preview into its model: another name may have another price.
func pricedAs(asked, reported string) bool {
	rest, ok := strings.CutPrefix(reported, asked)
	return ok && (rest == "" || versionTail.MatchString(rest))
}
