package landreview

// converse.go is `abcd land review <provider> --role` (itd-2612241131523235):
// a connected model reviews as the host's own reviewer of that role does. It
// is given the request the folder holds for the role (folder.go), and reads
// the project folder through three tools abcd answers itself (foldertools),
// over as many requests as it takes, within bounds of requests, of bytes, of
// time and of cost.

import (
	"cmp"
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
	"github.com/intentdriven/abcd/internal/adapter/vertexai"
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
	// maxProjectFiles is the most files of the folder the tools list, the most
	// the folder is laid with.
	maxProjectFiles = runner.MaxCodexProjectFiles
)

const (
	// roleOutputLimit is the output limit of each request, lowered to the
	// model's largest.
	roleOutputLimit = 65536
	// capMargin is what a round is taken to add to a request besides its
	// answers, until one is measured.
	capMargin = 8 << 10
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
	asked   string
	limit   int
	most    int64
	gateway bool
	wrapAt  time.Time
	// base is the block's base address, whose project no record names.
	base string

	// spent is the reckoned cost of the requests sent, and sent the size of the
	// last.
	spent  int64
	sent   int
	rounds int
	calls  int
	// cut is the bound that ended the reading, and refused the bound an
	// answer was refused at with none given since.
	cut, refused string
	// billed says a request was not free (freeRound), so the record of the
	// call is kept.
	billed bool
	// keep is what a round adds to a request besides the answers it hands
	// over: the model's own turn and a refusal of each call, as measured, and
	// capMargin until one was.
	keep int
	// measured is the last round whose turn keep was measured on.
	measured int
	// offered says a request offered the tools.
	offered bool
	// tokens sums what the requests counted, counted says any did, uncounted
	// how many reported no whole count, and atMost how many were charged the
	// most they could cost.
	tokens    oracle.Usage
	counted   bool
	uncounted int
	atMost    int
	// unopenable counts what of the folder the tools cannot open.
	unopenable int

	// sizeCap is the most bytes of the person's one request may hold, 0 for
	// none; content is what the first holds, and overhead what its encoding
	// and the tools add, taken from that request. The room a size keeps for a
	// last request is no part of overhead, so it counts against the cap.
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
		t.overhead = max(0, size-t.content-modelapi.LastRoom)
	}
	// The first request was held to the cap as it was assembled, with the line
	// it takes where it is the last too.
	if t.sizeCap > 0 && n > 1 && size-t.overhead > t.sizeCap {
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
	case t.sizeCap > 0 && size-t.overhead+t.keep > t.sizeCap:
		why = sizeCut
	case t.Spent():
		why = "the model was handed the most bytes a review reads"
	case !time.Now().Before(t.wrapAt):
		why = "the review's time was nearly up"
	case !t.fits(size, size+t.keep):
		why = costCut
	}
	if why == "" {
		t.offered = true
		return modelapi.StepTools, ""
	}
	if t.cut == "" {
		t.cut = why
	}
	return modelapi.StepLast, why
}

// Answer serves a call from the folder, its result cut until the request that
// carries it, measured as it will be sent, is within the size cap and the
// cost, and refused to the model, with the reason, where no cut is.
func (t *reviewTalk) Answer(ctx context.Context, name string, args json.RawMessage, size func(json.RawMessage) int) json.RawMessage {
	t.calls++
	// Measured on a turn's first call, before any of its answers stands.
	if t.measured != t.rounds {
		t.keep, t.measured = max(t.keep, size(nil)-t.sent), t.rounds
	}
	why := ""
	out, ok := t.Folder.AnswerWithin(ctx, name, args, func(answer json.RawMessage) bool {
		switch n := size(answer); {
		case t.sizeCap > 0 && n-t.overhead > t.sizeCap:
			why = sizeCut
		case !t.fits(n):
			why = costCut
		default:
			return true
		}
		return false
	})
	// An answer given, made smaller or not, ends no reading.
	if ok {
		t.refused = ""
		return out
	}
	t.refused = why
	bound := "cost bound"
	if why == sizeCut {
		bound = "size cap"
	}
	return json.RawMessage(`{"error":"this review's ` + bound + ` leaves no room for that answer; answer with what you have read"}`)
}

// freeRound says a request that ended with err cost nothing: it never arrived,
// or the provider turned it down, its whole refusal reporting no count. What a
// request is charged and whether its record stays are both decided by it.
func freeRound(err error) bool {
	st, answered := modelapi.Status(err)
	return errors.Is(err, modelapi.ErrNoAnswer) || errors.Is(err, modelapi.ErrRefusedBeforeCall) ||
		answered && st.Code >= 400 && st.Code < 500 && st.Whole && !st.Usage
}

// Done counts one request. It is charged its own counts where they can price it
// at the model asked, nothing where it was free, and otherwise the most it
// could cost.
func (t *reviewTalk) Done(r modelapi.Round) error {
	t.rounds, t.sent = r.N, r.Bytes
	var cost int64
	priced := false
	if u := r.Usage; u != nil {
		t.count(*u)
		if spendlimit.Priceable(t.asked, r.Model, u, true) {
			n, err := t.rate.Cost(spendlimit.Reply{Usage: *u, OutputLimit: int64(t.limit), Gateway: t.gateway}, time.Now())
			cost, priced = n, err == nil
		}
	}
	free := freeRound(r.Err)
	t.billed = t.billed || !free
	if u := r.Usage; !free && (r.Err != nil || u == nil || u.PromptTokens == nil || u.CompletionTokens == nil) {
		t.uncounted++
	}
	switch {
	case r.Err == nil && priced:
		t.spent += cost
	case !free:
		t.spent += max(cost, t.ceiling(r.Bytes))
		t.atMost++
	}
	return nil
}

// count adds what one request counted.
func (t *reviewTalk) count(u modelapi.Usage) {
	n := func(p *int) int {
		if p == nil {
			return 0
		}
		return *p
	}
	t.counted = true
	t.tokens.PromptTokens += n(u.PromptTokens)
	t.tokens.CompletionTokens += n(u.CompletionTokens)
	t.tokens.ReasoningTokens += n(u.ReasoningTokens)
	t.tokens.CacheReadTokens += n(u.CachedTokens)
}

// usage is what the requests counted in all, nil where none did.
func (t *reviewTalk) usage() *oracle.Usage {
	if !t.counted {
		return nil
	}
	u := t.tokens
	return &u
}

// conversation is what the review has come to so far, nil before a request
// was sent.
func (t *reviewTalk) conversation() *Conversation {
	if t.rounds == 0 {
		return nil
	}
	read := t.FilesRead()
	for i, path := range read {
		read[i] = vertexai.WithoutOwnProject(path, t.base)
	}
	return &Conversation{Rounds: t.rounds, ToolCalls: t.calls, FilesRead: read, CostMicroUSD: t.spent, Cut: cmp.Or(t.cut, t.refused),
		ToolsOffered: t.offered, CutAnswers: t.CutAnswers(), NotOpenable: t.unopenable,
		CountedAtMost: t.atMost, NotCounted: t.uncounted}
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
	cost := "abcd's reckoning from its stored price, not a bill"
	if c.CountedAtMost > 0 {
		cost += fmt.Sprintf("; %d request(s) counted at the most they could cost", c.CountedAtMost)
	}
	out := []string{
		fmt.Sprintf("Rounds: %d", c.Rounds),
		fmt.Sprintf("Tool calls: %d", c.ToolCalls),
		"Files read: " + files,
		"Cost over all rounds: " + spendlimit.USD(c.CostMicroUSD) + " (" + cost + ")",
	}
	if c.Cut != "" {
		out = append(out, "Cut: "+c.Cut)
	}
	if c.CutAnswers > 0 {
		out = append(out, fmt.Sprintf("Tool answers cut at a bound: %d", c.CutAnswers))
	}
	if c.NotOpenable > 0 {
		out = append(out, fmt.Sprintf("Files of the folder the tools cannot open: %d (%s)", c.NotOpenable, notOpenableWhy))
	}
	return out
}

// notOpenableWhy says what keeps a file from the tools.
const notOpenableWhy = "not UTF-8 text, over 2 MiB, or a name that is not UTF-8"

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
func runRole(ctx context.Context, o Options, root, branch string, res Result) (out Result, rerr error) {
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

	// own is text of abcd's with this connection's project removed: a path the
	// change touches may hold its name.
	own := func(text string) string { return vertexai.WithoutOwnProject(text, p.BaseURL) }
	ownRefusal := func(err error) error {
		var r *Refusal
		if errors.As(err, &r) {
			ownMessage(r, own, termsafe.Sanitize(fsutil.RedactHome(mainCheckout(root))), o.Out != "")
		}
		return err
	}
	folder, err := prepareFolder(ctx, o, root, res)
	if err != nil {
		return res, ownRefusal(err)
	}
	res = folder.res
	res.Provider, res.Model, res.Role = target.Provider, target.Model, o.Role
	res.reviewer = "provider " + target.Provider + ", " + o.Role + " review"
	res.words = roleVerdicts[o.Role]
	instructions, material := folder.Request(o.Role)

	// The folder stands only while the review runs, outside every checkout.
	tmp, done, err := makeReviewDir()
	// Deferred first, so the folder goes after what holds it open.
	defer func() { out, rerr = sayNotRemoved(out, rerr, done(), own) }()
	if err != nil {
		return res, err
	}
	dir := filepath.Join(tmp, runner.CodexProjectFolder)
	if err := folder.project.RemovableOnceLaid(); err != nil {
		return res, refuse(2, "%s; nothing was sent", err)
	}
	if err := folder.project.Lay(ctx, dir); err != nil {
		return res, ownRefusal(refuse(2, "%s; nothing was sent", termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
	}
	// Under a size cap one result takes no more than a quarter of the room the
	// request itself leaves; each answer is then also measured as it will be
	// sent.
	limits := foldertools.Limits{Total: reviewBytes, Files: maxProjectFiles}
	if list.Cap > 0 {
		limits.Result = min(64<<10, max(1, (list.Cap-len(instructions)-len(material)-capMargin)/4))
	}
	tools, err := foldertools.Open(dir, limits)
	if err != nil {
		return res, ownRefusal(refuse(2, "the project folder cannot be read (%s); nothing was sent",
			termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
	}
	defer tools.Close()
	if tools.Partial() {
		return res, refuse(2, "the project folder holds more than %d files, or a part of it cannot be listed, so the "+
			"reviewer could not be shown all of it; nothing was sent", maxProjectFiles)
	}
	unopenable, err := tools.Unopenable(ctx)
	if err != nil {
		return res, stopped(err)
	}
	if unopenable > 0 {
		material += fmt.Sprintf("=== %s NOT OPENABLE WITH THE TOOLS ===\nThe folder holds %d file(s) the reading tools cannot open (%s).\n",
			folder.tok, unopenable, notOpenableWhy)
	}
	res.instr, res.clean = instructions, material
	size := len(instructions) + len(material)
	// A cap with no room for a second request makes the first the last, which
	// adds the line that asks for the answer.
	if err := underCap(list, size+vertexai.LastNoteBytes); err != nil {
		return res, err
	}
	if err := listAllows(list, tools.Files(), res.over, res.shownName); err != nil {
		return res, ownRefusal(err)
	}
	// What the record says of the change's paths from here names no project.
	for i, path := range res.LeftOut {
		res.LeftOut[i] = own(path)
	}
	for i, path := range res.InPart {
		res.InPart[i] = own(path)
	}
	res.maskedIn = own(res.maskedIn)

	limit := roleOutputLimit
	if rate.LargestOutput > 0 && rate.LargestOutput < int64(limit) {
		limit = int(rate.LargestOutput)
	}
	most := o.MostCost
	if most == 0 {
		most = DefaultMostCost
	}
	talk := &reviewTalk{Folder: tools, rate: rate, asked: target.Model, base: p.BaseURL, limit: limit, most: most,
		gateway: !p.AtGoogle(), wrapAt: time.Now().Add(wrapAfter), sizeCap: list.Cap, content: size, keep: capMargin,
		unopenable: unopenable}

	creds := o.Creds
	if creds == nil {
		creds = credential.UserStore()
	}
	trace, err := openTrace(mainCheckout(root), res, size)
	if err != nil {
		return res, refuse(2, "the record a given-up call leaves cannot be written (%s); nothing was sent",
			termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	// A head that moved while the run got ready is not the one that was checked.
	if err := Unmoved(root, branch, res.Head); err != nil {
		trace.close(err, false, false)
		return res, refuse(2, "%s before anything was sent; nothing was sent", err)
	}
	bounded, cancel := context.WithTimeout(ctx, reviewTime)
	defer cancel()
	sentCtx, wentOut := watchSend(bounded, len(material))
	payload, rec, err := cfg.Converse(sentCtx, creds, oracle.CallRequest{Target: target,
		Brief:    modelapi.Brief{Instructions: instructions, Input: material},
		Settings: oracle.Settings{"max_tokens": json.RawMessage(strconv.Itoa(limit))}}, talk,
		modelapi.WithFirstByteTimeout(o.FirstByteWait))
	res.Conversation = talk.conversation()
	// noteTalk adds what the conversation came to, to the call's record.
	noteTalk := func() {
		c := res.Conversation
		if c == nil {
			return
		}
		res.Tokens = talk.usage()
		lines := []string{"Folder read: " + res.Folder}
		if tokens := tokensLine(res.Tokens, c.NotCounted); tokens != "" {
			lines = append(lines, tokens)
		}
		trace.note(append(lines, c.lines()...))
	}
	if err != nil {
		why := termsafe.Sanitize(fsutil.RedactHome(err.Error()))
		if errors.Is(err, modelapi.ErrFirstByteLimit) {
			why += fmt.Sprintf("; --first-byte-wait <duration> sets how long an answer is waited for, at most %s", MaxFirstByteWait)
		}
		noteTalk()
		trace.billed = talk.billed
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
		return res, ownRefusal(r)
	}
	res.ModelReported, res.Tokens = rec.ModelReported, rec.Usage

	answer := strings.TrimSpace(termsafe.SanitizeBlock(string(payload)))
	var malformed error
	spoken, fault := judgeConnected(res.Head, res.form, answer,
		func(answer string) (bool, error) {
			verdict, err := checkReturn(returnText(res, "", answer), res.Head, res.words...)
			malformed = err
			return verdict == res.words[0], err
		}, func() error { return Unmoved(root, branch, res.Head) })
	// An answer the provider did not finish is no review, whatever it holds.
	if cut := cutShort(rec); cut != "" {
		fault = errors.New(cut)
	}
	res.unspoken = spoken == 0
	// What the model could read is said as it was: tools that were never
	// offered read nothing.
	read := "The model was offered no reading tool, so it judged from the request alone"
	if res.Conversation != nil && res.Conversation.ToolsOffered {
		read = "The model could read the project with the change in it through abcd's three reading tools: the files of commit " +
			res.Project + " as git stores them, neither screened nor masked, with the files the change touches laid over them " +
			"as cleared, save any named as left out"
	}
	res.facts = []string{
		"Role: " + o.Role + ", on the page the host's own " + agent + " runs on",
		read,
		"Folder read: " + res.Folder,
	}
	if len(res.LeftOut) > 0 {
		res.facts = append(res.facts, "Left out of the folder: "+strings.Join(res.LeftOut, ", "))
	}
	if list.ListKey != "" || list.CapKey != "" {
		res.facts = append(res.facts, "List and cap: sent "+list.Applied())
	}
	if res.Conversation != nil {
		res.facts = append(res.facts, res.Conversation.lines()...)
	}
	res.facts = append(res.facts, fmt.Sprintf("%s%d of %d", landing.SpokenLabel, spoken, len(res.form)))
	// The return is carried into records and pull requests, so what is stored
	// of the answer names no project. It is held to a return's form both as the
	// model gave it and as stored.
	res.asGiven = malformed
	answer = ownBeforeVerdict(answer, own)
	res, err = settle(root, branch, o.Out, target.String(), res, answer, fault)
	// The call's record goes only once the answer stands in a file.
	if !res.lost {
		trace.close(nil, true, false)
		return res, ownRefusal(err)
	}
	noteTalk()
	trace.unkept()
	var r *Refusal
	if errors.As(err, &r) {
		at := termsafe.Sanitize(fsutil.RedactHome(trace.path()))
		r.Msg += "; the call is recorded at " + at
		r.Own = append(r.Own, at)
	}
	return res, ownRefusal(err)
}

// ownMessage applies own to r's message. A path of abcd's own in it is shown
// so that the file can still be found: as it stands where own leaves it whole,
// and under the checkout rooted at main, from there.
func ownMessage(r *Refusal, own func(string) string, main string, named bool) {
	mark := func(i int) string { return "\x00" + strconv.Itoa(i) + "\x00" }
	msg := r.Msg
	for i, at := range r.Own {
		msg = strings.ReplaceAll(msg, at, mark(i))
	}
	msg = own(msg)
	for i, at := range r.Own {
		shown, said := own(at), ""
		rest, under := strings.CutPrefix(at, main+"/")
		switch {
		case shown == at:
		case under:
			// abcd's own folders name nothing of the connection.
			fixed := ""
			for _, dir := range []string{ReturnsRelDir + "/", CallTracesRelDir + "/"} {
				if strings.HasPrefix(rest, dir) {
					fixed = dir
				}
			}
			shown = "<main checkout>/" + fixed + own(rest[len(fixed):])
		case named:
			said = " (beside the --out path you named)"
		}
		r.Own[i] = shown
		msg = strings.ReplaceAll(msg, mark(i), shown+said)
	}
	r.Msg = msg
}

// sayNotRemoved adds to a run's result, and to the error it ended in, the
// review folders that could not be removed.
func sayNotRemoved(res Result, err error, left []string, own func(string) string) (Result, error) {
	if len(left) == 0 {
		return res, err
	}
	for _, dir := range left {
		res.NotRemoved = append(res.NotRemoved, own(shownPath(dir)))
	}
	if err == nil {
		return res, nil
	}
	note := "; a review's folder could not be removed, and is yours to remove: " + strings.Join(res.NotRemoved, ", ")
	var r *Refusal
	if !errors.As(err, &r) {
		return res, fmt.Errorf("%w%s", err, note)
	}
	r.Msg += note
	r.Own = append(r.Own, res.NotRemoved...)
	return res, err
}

// ownBeforeVerdict is answer with own applied to what stands before its verdict
// section. The section stays as the model wrote it: the answer was judged with
// it, and a project's name may be a word of the heading or of the verdict. An
// answer that does not end on one verdict line has own applied to all of it.
func ownBeforeVerdict(answer string, own func(string) string) string {
	at := strings.LastIndex(answer, verdictHeading)
	if at < 0 || !answerVerdict.MatchString(strings.TrimSpace(answer[at+len(verdictHeading):])) {
		return own(answer)
	}
	return own(answer[:at]) + answer[at:]
}
