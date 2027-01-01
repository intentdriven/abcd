package landreview

// converse.go is `abcd land review <provider> --role` (itd-2612241131523235):
// a connected model reviews as the host's own reviewer of that role does. It
// is given the request the folder holds for the role (folder.go), and reads
// the project folder through three tools abcd answers itself (foldertools),
// over as many requests as it takes, within bounds of requests, of bytes, of
// time and of cost.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/foldertools"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// DefaultMostCost is the most one role's review may cost, in millionths of a
// US dollar, where the person names no figure.
const DefaultMostCost = 10_000_000

// MostCostCeiling is the largest figure a person may name.
const MostCostCeiling = 1_000_000_000

// The bounds of one conversation besides its cost. They are variables so that
// a test of this package can cross them with little text.
var (
	// reviewRounds is the most requests, and reviewBytes the most bytes of
	// answers to the model's calls.
	reviewRounds = 30
	reviewBytes  = 1 << 20
	// reviewTime is the most time the whole conversation takes, and wrapAfter
	// the time after which the model is asked for its review.
	reviewTime = 30 * time.Minute
	wrapAfter  = 20 * time.Minute
)

const (
	// roleOutputLimit is the output limit of each request, lowered to the
	// model's largest.
	roleOutputLimit = 65536
	// capMargin is what is kept back under a size cap for the model's own
	// turns.
	capMargin = 8 << 10
	// roundGrowth is what one round of calls is taken to add to a request,
	// kept back so that the last request still fits the cost.
	roundGrowth = 64 << 10
	// maxFilesNamed is the most files read that a return names.
	maxFilesNamed = 200
)

// modelDeclined is the decline line from a connected model: the decline Codex's
// answer is (errDeclined), in words that name who gave it.
type modelDeclined struct{}

func (modelDeclined) Error() string        { return "the model declined to make this review" }
func (modelDeclined) Is(target error) bool { return target == errDeclined }

// judgeConnected holds a connected model's answer to the checks a Codex answer
// to the same request passes (judgeCodex): how many of the form's paths its
// section speaks of, and why it is no review whatever its verdict, nil where
// nothing says so. moved is asked here, so that it is not worded as Codex's.
func judgeConnected(head string, form []formLine, answer string, verdict func(string) (bool, error),
	moved func() error,
) (spoken int, fault error) {
	spoken = filesSpokenOf(answer, form)
	w := judgeCodex(head, form, runner.CodexReply{Text: []byte(answer)}, verdict, func() error { return nil })
	switch {
	case errors.Is(w.Fault, errDeclined):
		return spoken, modelDeclined{}
	case w.Declined:
		return spoken, w.Fault
	}
	// The material came from the commits, so an edited tree discards nothing.
	if err := moved(); err != nil {
		return spoken, fmt.Errorf("%w while the model reviewed it, so the answer is discarded", err)
	}
	return spoken, w.Fault
}

// reviewTalk is abcd's side of a role review's conversation: the folder's
// tools, and what the conversation has come to against its bounds.
type reviewTalk struct {
	*foldertools.Folder
	rate    spendlimit.Rate
	limit   int
	most    int64
	gateway bool
	wrapAt  time.Time

	// spent is the reckoned cost of the requests sent, sent the size of the
	// last, and added the bytes answered to its calls.
	spent       int64
	sent, added int
	rounds      int
	calls       int
	cut         string

	// sizeCap is the most bytes of the person's one request may hold, 0 for
	// none; content is what the first holds, and overhead what its encoding
	// and the tools add, taken from that request.
	sizeCap, content, overhead int
}

// ceiling is the most a request of size bytes can cost: no count of its tokens
// passes its bytes, and the answer is held to the output limit. An error is a
// price that cannot be worked out, which passes no bound.
func (t *reviewTalk) ceiling(size int) int64 {
	limit := t.limit
	n, err := t.rate.Cost(spendlimit.Reply{Usage: modelapi.Usage{PromptTokens: &size, CompletionTokens: &limit},
		OutputLimit: int64(limit), Gateway: t.gateway}, time.Now())
	if err != nil {
		return t.most + 1
	}
	return n
}

// fits reports whether requests of these sizes can all be sent within the
// cost.
func (t *reviewTalk) fits(sizes ...int) bool {
	left := t.most - t.spent
	for _, size := range sizes {
		if left -= t.ceiling(size); left < 0 {
			return false
		}
	}
	return true
}

const (
	costCut = "the review reached the most it may cost"
	sizeCut = "the model was handed as much as your size cap leaves room for"
)

// Next holds the next request to the bounds: none is sent that could pass the
// cost or holds more than the size cap, and at any other bound, or where only one more request fits, the model
// is asked for its review.
func (t *reviewTalk) Next(n, size int) (modelapi.Step, string) {
	if n == 1 {
		t.overhead = max(0, size-t.content)
	}
	if t.sizeCap > 0 && size-t.overhead > t.sizeCap {
		if t.cut == "" {
			t.cut = sizeCut
		}
		return modelapi.StepStop, fmt.Sprintf("it would hold more than your size cap of %d bytes", t.sizeCap)
	}
	if !t.fits(size) {
		if t.cut == "" {
			t.cut = costCut
		}
		return modelapi.StepStop, fmt.Sprintf("it is %d bytes and could cost %s, which with %s already spent would pass the %s "+
			"this review may cost (--max-cost sets it)", size, spendlimit.USD(t.ceiling(size)), spendlimit.USD(t.spent), spendlimit.USD(t.most))
	}
	why := ""
	switch {
	case n >= reviewRounds:
		why = fmt.Sprintf("the review reached its %d requests", reviewRounds)
	case t.sizeCap > 0 && (t.Spent() || size-t.overhead+capMargin > t.sizeCap):
		why = sizeCut
	case t.Spent():
		why = "the model was handed the most bytes a review reads"
	case !time.Now().Before(t.wrapAt):
		why = "the review's time was nearly up"
	case !t.fits(size, size+roundGrowth):
		why = costCut
	}
	if why == "" {
		return modelapi.StepTools, ""
	}
	if t.cut == "" {
		t.cut = why
	}
	return modelapi.StepLast, why
}

// Answer serves a call from the folder, unless what it hands over would leave
// no room in the cost for the request that carries it.
func (t *reviewTalk) Answer(ctx context.Context, name string, args json.RawMessage) json.RawMessage {
	t.calls++
	if !t.fits(t.sent + t.added + roundGrowth) {
		t.cut = costCut
		return json.RawMessage(`{"error":"this review's cost bound leaves no room for more; answer with what you have read"}`)
	}
	out := t.Folder.Answer(ctx, name, args)
	t.added += len(out)
	return out
}

// Done counts one request. A request that drew no count is charged the most it
// could cost, unless the provider turned it down or it never arrived.
func (t *reviewTalk) Done(r modelapi.Round) error {
	t.rounds, t.sent, t.added = r.N, r.Bytes, 0
	if r.Usage != nil {
		n, err := t.rate.Cost(spendlimit.Reply{Usage: *r.Usage, OutputLimit: int64(t.limit), Gateway: t.gateway}, time.Now())
		if err == nil {
			t.spent += n
			return nil
		}
	}
	st, answered := modelapi.Status(r.Err)
	if (answered && st.Code >= 400 && st.Code < 500) || errors.Is(r.Err, modelapi.ErrNoAnswer) ||
		errors.Is(r.Err, modelapi.ErrRefusedBeforeCall) {
		return nil
	}
	t.spent += t.ceiling(r.Bytes)
	return nil
}

// conversation is what the review has come to so far, nil before a request
// was sent.
func (t *reviewTalk) conversation() *Conversation {
	if t.rounds == 0 {
		return nil
	}
	return &Conversation{Rounds: t.rounds, ToolCalls: t.calls, FilesRead: t.FilesRead(), CostMicroUSD: t.spent, Cut: t.cut}
}

// lines are the lines a return, or the record of a broken call, states of the
// conversation.
func (c *Conversation) lines() []string {
	var named []string
	for _, f := range c.FilesRead[:min(len(c.FilesRead), maxFilesNamed)] {
		named = append(named, strconv.Quote(termsafe.SanitizeLine(f)))
	}
	files := strings.Join(named, ", ")
	if more := len(c.FilesRead) - len(named); more > 0 {
		files += fmt.Sprintf(" and %d more", more)
	}
	if files == "" {
		files = "none"
	}
	out := []string{
		fmt.Sprintf("Rounds: %d", c.Rounds),
		fmt.Sprintf("Tool calls: %d", c.ToolCalls),
		"Files read: " + files,
		"Cost over all rounds: " + spendlimit.USD(c.CostMicroUSD) + " (abcd's reckoning from its stored price, not a bill)",
	}
	if c.Cut != "" {
		out = append(out, "Cut: "+c.Cut)
	}
	return out
}

// priceOf is model's price.
func priceOf(o Options, root, model string) (spendlimit.Rate, error) {
	if o.Price != nil {
		return o.Price(model)
	}
	roots, _ := layered.RootsFor(o.Cwd)
	if roots.Repo == "" {
		roots.Repo = root
	}
	return (&spendlimit.Ledger{Roots: roots}).Rate(model)
}

// runRole is Run for a provider asked for one role's review, from the point
// where the branch is known to have a change to review.
func runRole(ctx context.Context, o Options, root, branch string, res Result) (Result, error) {
	agent, known := codexAgents[o.Role]
	if !known {
		return res, refuse(2, "a reviewer is asked for the %s review or the %s review; %s is neither; nothing was sent",
			RoleCode, RoleSecurity, termsafe.Sanitize(layered.BoundKey(o.Role)))
	}
	if o.MostCost < 0 || o.MostCost > MostCostCeiling {
		return res, refuse(2, "--max-cost must be over 0 and at most %s; nothing was sent", spendlimit.USD(MostCostCeiling))
	}
	cfg, target, err := pickTarget(o, root)
	if err != nil {
		return res, err
	}
	p, _ := cfg.Provider(target.Provider)
	if p.Kind() != oracle.KindVertex {
		return res, refuse(2, "--role gives the reviewer the project folder to read with tools, which abcd offers over a vertex "+
			"block alone, and %s is none; without --role it reviews the change in one request; nothing was sent", target.Provider)
	}
	rate, err := priceOf(o, root, target.Model)
	if err != nil {
		return res, refuse(2, "abcd cannot price %s, so a review of many requests cannot be held to a cost: %s; nothing was sent",
			target.Model, termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	res.Provider, res.Model = target.Provider, target.Model
	if o.Out != "" {
		if _, err := os.Lstat(o.Out); err == nil {
			return res, refuse(2, "%s already exists; a return is never replaced, so name another path; nothing was sent",
				termsafe.Sanitize(fsutil.RedactHome(o.Out)))
		}
	}
	if err := provable(root, branch, res, o.Out); err != nil {
		return res, refuse(2, "%s; nothing was sent", termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	list, err := listFor(o, root, o.Role, res.Base)
	if err != nil {
		return res, err
	}

	folder, err := prepareFolder(ctx, o)
	if err != nil {
		return res, err
	}
	res = folder.res
	res.Provider, res.Model, res.Role = target.Provider, target.Model, o.Role
	res.reviewer = "provider " + target.Provider + ", " + o.Role + " review"
	res.words = roleVerdicts[o.Role]
	instructions, material := folder.Request(o.Role)
	res.instr, res.clean = instructions, material

	// The folder stands only while the review runs, outside every checkout.
	tmp, err := os.MkdirTemp("", "abcd-review-")
	if err != nil {
		return res, refuse(2, "the project folder has nowhere to stand (%s); nothing was sent",
			termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	dir := filepath.Join(tmp, runner.CodexProjectFolder)
	if err := folder.project.Lay(ctx, dir); err != nil {
		return res, refuse(2, "%s; nothing was sent", termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	// A size cap holds what the tools hand over to the room the request itself
	// leaves.
	limits := foldertools.Limits{Total: reviewBytes}
	size := len(instructions) + len(material)
	if err := underCap(list, size); err != nil {
		return res, err
	}
	if list.Cap > 0 {
		room := max(2, list.Cap-size-capMargin)
		limits.Result = min(64<<10, max(1, room/4))
		limits.Total = min(reviewBytes, max(1, room-limits.Result))
	}
	tools, err := foldertools.Open(dir, limits)
	if err != nil {
		return res, refuse(2, "the project folder cannot be read (%s); nothing was sent",
			termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	defer tools.Close()
	if err := listAllows(list, tools.Files(), res.over, res.LeftOut); err != nil {
		return res, err
	}

	limit := roleOutputLimit
	if rate.LargestOutput > 0 && rate.LargestOutput < int64(limit) {
		limit = int(rate.LargestOutput)
	}
	most := o.MostCost
	if most == 0 {
		most = DefaultMostCost
	}
	talk := &reviewTalk{Folder: tools, rate: rate, limit: limit, most: most, gateway: !p.AtGoogle(), wrapAt: time.Now().Add(wrapAfter),
		sizeCap: list.Cap, content: size}

	creds := o.Creds
	if creds == nil {
		creds = credential.UserStore()
	}
	trace, err := openTrace(mainCheckout(root), res, len(instructions)+len(material))
	if err != nil {
		return res, refuse(2, "the record a given-up call leaves cannot be written (%s); nothing was sent",
			termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	bounded, cancel := context.WithTimeout(ctx, reviewTime)
	defer cancel()
	sentCtx, wentOut := watchSend(bounded, len(material))
	payload, rec, err := cfg.Converse(sentCtx, creds, oracle.CallRequest{Target: target,
		Brief:    modelapi.Brief{Instructions: instructions, Input: material},
		Settings: oracle.Settings{"max_tokens": json.RawMessage(strconv.Itoa(limit))}}, talk,
		modelapi.WithFirstByteTimeout(o.FirstByteWait))
	res.Conversation = talk.conversation()
	if err != nil {
		why := termsafe.Sanitize(fsutil.RedactHome(err.Error()))
		if errors.Is(err, modelapi.ErrFirstByteLimit) {
			why += fmt.Sprintf("; --first-byte-wait <duration> sets how long an answer is waited for, at most %s", MaxFirstByteWait)
		}
		if res.Conversation != nil {
			trace.note(res.Conversation.lines())
		}
		if !trace.close(err, wentOut(), errors.Is(ctx.Err(), context.Canceled)) {
			code := 1
			if errors.Is(err, modelapi.ErrRefusedBeforeCall) {
				code = 2
			}
			return res, refuse(code, "%s", why)
		}
		at := termsafe.Sanitize(fsutil.RedactHome(trace.path()))
		r := refuse(1, "%s; the call is recorded at %s", why, at)
		r.Own = []string{at}
		return res, r
	}
	trace.close(nil, true, false)
	res.ModelReported, res.Tokens = rec.ModelReported, rec.Usage

	answer := strings.TrimSpace(termsafe.SanitizeBlock(string(payload)))
	spoken, fault := judgeConnected(res.Head, res.form, answer,
		func(answer string) (bool, error) {
			verdict, err := checkReturn(returnText(res, "", answer), res.Head, res.words...)
			return verdict == res.words[0], err
		}, func() error { return Unmoved(root, branch, res.Head) })
	// An answer the provider did not finish is no review, whatever it holds.
	if cut := cutShort(rec); cut != "" {
		fault = errors.New(cut)
	}
	res.unspoken = spoken == 0
	res.facts = []string{
		"Role: " + o.Role + ", on the page the host's own " + agent + " runs on",
		"The model could read the project with the change in it through abcd's three reading tools: the files of commit " +
			res.Project + " as git stores them, neither screened nor masked, with the files the change touches laid over them " +
			"as cleared",
		"Folder read: " + res.Folder,
	}
	if list.ListKey != "" || list.CapKey != "" {
		res.facts = append(res.facts, "List and cap: sent "+list.Applied())
	}
	if res.Conversation != nil {
		res.facts = append(res.facts, res.Conversation.lines()...)
	}
	res.facts = append(res.facts, fmt.Sprintf("%s%d of %d", landing.SpokenLabel, spoken, len(res.form)))
	return settle(root, branch, o.Out, target.String(), res, answer, fault)
}
