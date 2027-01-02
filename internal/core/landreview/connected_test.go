package landreview

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/core/spendlimit"
)

// A role's review, its bounds, its money and its record (converse.go,
// itd-2612241131523235).

// review runs a role review of p and fails the test where it does.
func (p *providerSetup) review(t *testing.T, o Options) (Result, string) {
	t.Helper()
	res, err := Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	return res, mustRead(t, res.Path)
}

// record is the one record of a broken call.
func (p *providerSetup) record(t *testing.T) string {
	t.Helper()
	traces, _ := filepath.Glob(filepath.Join(p.root, filepath.FromSlash(CallTracesRelDir), "*.md"))
	if len(traces) != 1 {
		t.Fatalf("records %q", traces)
	}
	return mustRead(t, traces[0])
}

// A file whose path holds the connection's project is read under the name the
// listing shows, a word holding it is found, and no record names it.
func TestAPathHoldingTheProjectIsReadAndNoRecordNamesIt(t *testing.T) {
	p := newProviderSetupOn(t, map[string]string{"services/my-proj/run.txt": "word-my-proj-here\n"}, func(string) {})
	p.turns(calls(callPart("list_files", `{"path":"services"}`)),
		calls(callPart("search_text", `{"pattern":"word-my-proj"}`)),
		calls(callPart("read_file", `{"path":"services/my-proj/run.txt"}`)), p.passes("SHIP"))
	res, text := p.review(t, p.options(t, RoleCode))
	requests := p.s.requests()
	holds(t, requests[2], `"matches":[{"path":"services/my-proj/run.txt"`)
	holds(t, requests[3], `"content":"word-my-proj-here\n"`)
	if c := res.Conversation; len(c.FilesRead) != 1 || c.FilesRead[0] != "services/<redacted>/run.txt" {
		t.Errorf("files read %q", c.FilesRead)
	}
	if strings.Contains(text, "my-proj") {
		t.Errorf("the return names the project:\n%s", text)
	}
}

// angles is text that grows when a request encodes it.
var angles = strings.Repeat("<a&b>\n", 6000)

// Several reads in one turn of text that grows when encoded stay within the
// size cap, and the paid review ends in a return.
func TestSeveralAnswersOfOneTurnStayWithinTheSizeCap(t *testing.T) {
	p := newProviderSetupOn(t, map[string]string{"angles.txt": angles}, func(string) {})
	p.turns(p.passes("SHIP"))
	p.review(t, p.options(t, RoleCode))
	first := p.sent(t, 0)
	size := len(first.instructions()) + len(first.material(t))
	limit := size + 40_000
	before := len(p.s.requests())
	p.bundles(t, `{"cap_bytes":`+strconv.Itoa(limit)+`}`)
	read := callPart("read_file", `{"path":"angles.txt"}`)
	p.turns(calls(read, read, read, read), p.passes("SHIP"))
	o := p.options(t, RoleCode)
	o.Out = t.TempDir() + "/second.md"
	res, _ := p.review(t, o)
	requests := p.s.requests()[before:]
	overhead := len(requests[0]) - size
	for i, r := range requests {
		if len(r)-overhead > limit {
			t.Errorf("request %d holds %d bytes of a cap of %d", i+1, len(r)-overhead, limit)
		}
	}
	if !strings.Contains(res.Conversation.Cut, "size cap") || res.Verdict != "SHIP" || len(res.Conversation.FilesRead) != 1 {
		t.Errorf("%d requests, %+v", len(requests), res.Conversation)
	}
}

// Several reads in one turn never put the next request past the cost, so the
// paid review ends in a return.
func TestSeveralAnswersOfOneTurnStayWithinTheCost(t *testing.T) {
	p := newProviderSetupOn(t, map[string]string{"angles.txt": strings.Repeat(angles, 3)}, func(string) {})
	read := callPart("read_file", `{"path":"angles.txt"}`)
	p.turns(calls(read, read, read, read), p.passes("SHIP"))
	o := p.options(t, RoleCode)
	o.Price, o.MostCost = madeUpRates(t, "10.00"), 2_500_000
	res, text := p.review(t, o)
	if c := res.Conversation; res.Verdict != "SHIP" || c.CostMicroUSD > o.MostCost || c.Cut != costCut || c.CutAnswers == 0 {
		t.Errorf("%+v", c)
	}
	holds(t, text, "\nCut: "+costCut+"\n", "\nTool answers cut at a bound: ")
}

// ceilingOf is the most the i-th request could cost at price dollars a million
// tokens: every byte a token, and the answer at its output limit.
func (p *providerSetup) ceilingOf(i int, price float64) int64 {
	return int64(float64(len(p.s.requests()[i])+60000) * price)
}

// A request is charged what it may have cost: at another model's name, with no
// counts, cut off, or turned down with counts, the most it could cost.
func TestARequestThatCannotBePricedIsChargedTheMostItCouldCost(t *testing.T) {
	read := calls(callPart("read_file", `{"path":"b.txt"}`))
	for name, change := range map[string]func(turn) turn{
		"another model": func(n turn) turn { n.model = "gemini-2.5-flash-preview-05-20"; return n },
		"no counts":     func(n turn) turn { n.noUsage = true; return n },
	} {
		t.Run(name, func(t *testing.T) {
			p := newProviderSetup(t)
			p.turns(change(p.passes("SHIP")))
			res, text := p.review(t, p.options(t, RoleCode))
			if c := res.Conversation; c.CountedAtMost != 1 || c.CostMicroUSD < p.ceilingOf(0, 0.10) {
				t.Errorf("%+v, ceiling %d", c, p.ceilingOf(0, 0.10))
			}
			holds(t, text, "1 request(s) counted at the most they could cost)")
		})
	}
	for name, broken := range map[string]turn{
		"cut off":                 {parts: []string{`{"text":"half"}`}, prompt: 10, cut: true},
		"turned down with counts": {status: 400, prompt: 10, counted: true},
	} {
		t.Run(name, func(t *testing.T) {
			p := newProviderSetup(t)
			p.turns(read, broken)
			res, err := Run(context.Background(), p.options(t, RoleCode))
			if err == nil {
				t.Fatal("the run went on")
			}
			if c := res.Conversation; c.CountedAtMost != 1 || c.CostMicroUSD < p.ceilingOf(1, 0.10) {
				t.Errorf("%+v, ceiling %d", c, p.ceilingOf(1, 0.10))
			}
		})
	}
}

// A broken conversation's record keeps the folder's digest and what was
// counted, and marks counts that are not complete.
func TestABrokenConversationsRecordKeepsTheDigestAndTheCounts(t *testing.T) {
	p := newProviderSetup(t)
	p.turns(calls(callPart("read_file", `{"path":"b.txt"}`)), turn{status: 500})
	res, err := Run(context.Background(), p.options(t, RoleCode))
	if err == nil {
		t.Fatal("the run went on")
	}
	holds(t, p.record(t), "Folder read: "+res.Folder+"\n",
		"Tokens: 1000 prompt, 100 completion, 0 reasoning (not complete: 1 request(s) reported no whole count)\n")
	if res.Folder == "" || res.Tokens == nil || res.Tokens.PromptTokens != 1000 || res.Conversation.NotCounted != 1 {
		t.Errorf("%+v %+v", res.Tokens, res.Conversation)
	}
}

// A run stopped in mid-conversation removes the folder and keeps its figures.
func TestAStoppedRoleReviewRemovesTheFolderAndKeepsItsFigures(t *testing.T) {
	p := newProviderSetup(t)
	scratch := t.TempDir()
	t.Setenv("TMPDIR", scratch)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.turns(calls(callPart("read_file", `{"path":"b.txt"}`)))
	first := p.s.serve
	n := 0
	p.s.serve = func(w http.ResponseWriter, r *http.Request) {
		if n++; n == 1 {
			first(w, r)
			return
		}
		cancel()
		_, _ = io.Copy(io.Discard, r.Body)
		<-r.Context().Done()
	}
	res, err := Run(ctx, p.options(t, RoleCode))
	if err == nil || res.Conversation == nil || res.Conversation.Rounds != 2 {
		t.Fatalf("%v %+v", err, res.Conversation)
	}
	holds(t, p.record(t), "Rounds: 2\n", "Files read: \"b.txt\"\n", "Cost over all rounds: $", "Folder read: ")
	if left, err := os.ReadDir(scratch); err != nil || len(left) != 0 {
		t.Errorf("the folder still stands: %v %v", left, err)
	}
}

// The model and the return are told of files of the folder the tools cannot
// open.
func TestFilesTheToolsCannotOpenAreStated(t *testing.T) {
	p := newProviderSetupOn(t, map[string]string{"blob.bin": "a\x00b\n"}, func(string) {})
	p.turns(p.passes("SHIP"))
	res, text := p.review(t, p.options(t, RoleCode))
	holds(t, p.sent(t, 0).material(t), "The folder holds 1 file(s) the reading tools cannot open")
	holds(t, text, "\nFiles of the folder the tools cannot open: 1 (")
	if res.Conversation.NotOpenable != 1 {
		t.Errorf("%+v", res.Conversation)
	}
}

// A review whose tools were never offered does not say the model could read
// the project.
func TestTheReturnSaysWhenNoToolWasOffered(t *testing.T) {
	p := newProviderSetup(t)
	lower(t, &wrapAfter, 0)
	p.turns(p.passes("SHIP"))
	res, text := p.review(t, p.options(t, RoleCode))
	holds(t, text, "\nThe model was offered no reading tool")
	if res.Conversation.ToolsOffered || strings.Contains(text, "could read the project") {
		t.Errorf("%+v:\n%s", res.Conversation, text)
	}
}

// A file left out of the folder is named in both lines of the return that
// speak of it.
func TestARoleReturnsLinesOnLeftOutFilesAgree(t *testing.T) {
	key := masking()
	p := newProviderSetupOn(t, nil, func(root string) {
		writeFiles(t, root, map[string]string{"dir-" + key + "/new.txt": "a new line\n"})
	})
	p.turns(p.passes("SHIP"))
	res, err := Run(context.Background(), p.options(t, RoleCode))
	if res.Path == "" {
		t.Fatal(err)
	}
	text := mustRead(t, res.Path)
	holds(t, text, "\nLeft out of the folder: ", "save any named as left out", "Files not sent as text: 1 left out")
}

// No review starts on a folder the tools did not list whole.
func TestNoRoleReviewStartsOnAFolderNotListedWhole(t *testing.T) {
	p := newProviderSetup(t)
	lower(t, &maxProjectFiles, 1)
	p.turns(p.passes("SHIP"))
	_, err := Run(context.Background(), p.options(t, RoleCode))
	if refusalCode(err) != 2 || !strings.Contains(err.Error(), "nothing was sent") || len(p.s.requests()) != 0 {
		t.Fatalf("%v, %d requests", err, len(p.s.requests()))
	}
}

// One reading of the checkout serves the whole run, and a branch that moved
// since is not sent.
func TestABranchThatMovedBeforeTheFirstRequestSendsNothing(t *testing.T) {
	p := newProviderSetup(t)
	o := p.options(t, RoleCode)
	price := o.Price
	o.Price = func(model string) (spendlimit.Rate, error) {
		writeFiles(t, p.root, map[string]string{"late.txt": "a line nobody checked\n"})
		gitAt(t, p.root, "add", "-A")
		gitAt(t, p.root, "commit", "-q", "-m", "a late commit")
		return price(model)
	}
	p.turns(p.passes("SHIP"))
	_, err := Run(context.Background(), o)
	if refusalCode(err) != 2 || !strings.Contains(err.Error(), "moved") || len(p.s.requests()) != 0 {
		t.Fatalf("%v, %d requests", err, len(p.s.requests()))
	}
}

// The temporary folder of a role review stands outside every checkout.
func TestARoleReviewsFolderIsNeverInsideACheckout(t *testing.T) {
	p := newProviderSetup(t)
	inside := filepath.Join(p.root, ".abcd", ".work.local", "tmp")
	if err := os.MkdirAll(inside, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", inside)
	p.turns(p.passes("SHIP"))
	_, err := Run(context.Background(), p.options(t, RoleCode))
	if refusalCode(err) != 2 || !strings.Contains(err.Error(), "checkout") || len(p.s.requests()) != 0 {
		t.Fatalf("%v, %d requests", err, len(p.s.requests()))
	}
	if left, err := os.ReadDir(inside); err != nil || len(left) != 0 {
		t.Errorf("left %v %v", left, err)
	}
}

// A later review removes the folder a killed one left behind, and never the
// folder of a run that is alive.
func TestALaterRoleReviewRemovesWhatAKilledOneLeft(t *testing.T) {
	p := newProviderSetup(t)
	scratch := t.TempDir()
	t.Setenv("TMPDIR", scratch)
	dead := filepath.Join(scratch, reviewDirPrefix+"killed")
	alive := filepath.Join(scratch, reviewDirPrefix+"alive")
	other := filepath.Join(scratch, "not-a-review")
	// A folder of the prefix abcd did not make, with a lock of its own.
	foreign := filepath.Join(scratch, reviewDirPrefix+"notes")
	for _, dir := range []string{dead, alive, other} {
		writeFiles(t, dir, map[string]string{reviewLock: reviewMark, "project/a.txt": "a\n"})
	}
	writeFiles(t, foreign, map[string]string{reviewLock: "a file of the person's own\n", "project/a.txt": "a\n"})
	held, err := os.Open(filepath.Join(alive, reviewLock))
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if err := syscall.Flock(int(held.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	p.turns(p.passes("SHIP"))
	p.review(t, p.options(t, RoleCode))
	if _, err := os.Stat(dead); !os.IsNotExist(err) {
		t.Errorf("the killed run's folder still stands: %v", err)
	}
	for _, dir := range []string{alive, other, foreign} {
		if _, err := os.Stat(filepath.Join(dir, "project", "a.txt")); err != nil {
			t.Errorf("%s was removed: %v", dir, err)
		}
	}
}

// A temporary folder inside a checkout is refused before anything in it is
// removed.
func TestNoFolderIsSweptFromATemporaryFolderInsideACheckout(t *testing.T) {
	p := newProviderSetup(t)
	scratch := filepath.Join(p.root, ".abcd", ".work.local", "tmp")
	dead := filepath.Join(scratch, reviewDirPrefix+"killed")
	writeFiles(t, dead, map[string]string{reviewLock: reviewMark, "project/a.txt": "a\n"})
	t.Setenv("TMPDIR", scratch)
	p.turns(p.passes("SHIP"))
	if _, err := Run(context.Background(), p.options(t, RoleCode)); refusalCode(err) != 2 || !strings.Contains(err.Error(), "TMPDIR") {
		t.Fatalf("%v", err)
	}
	if _, err := os.Stat(filepath.Join(dead, "project", "a.txt")); err != nil {
		t.Errorf("a folder was removed from a temporary folder inside a checkout: %v", err)
	}
}
