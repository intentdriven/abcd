package landreview

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/foldertools"
)

// What a role review's conversation counts, records and says of itself.

// A request that was charged leaves its record, and one that was not leaves
// none: one rule decides both.
func TestAFirstRequestThatWasChargedKeepsItsRecord(t *testing.T) {
	for name, c := range map[string]struct {
		serve func(p *providerSetup)
		kept  bool
	}{
		"turned down with counts": {func(p *providerSetup) { p.turns(turn{status: 400, prompt: 10, counted: true}) }, true},
		"its refusal cut off": {func(p *providerSetup) {
			p.s.mu.Lock()
			defer p.s.mu.Unlock()
			p.s.serve = func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Length", "200")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"error":`)
			}
		}, true},
		"turned down with nothing counted": {func(p *providerSetup) { p.turns(turn{status: 400}) }, false},
	} {
		t.Run(name, func(t *testing.T) {
			p := newProviderSetup(t)
			c.serve(p)
			res, err := Run(context.Background(), p.options(t, RoleCode))
			if err == nil || res.Conversation == nil {
				t.Fatalf("%+v, %v", res, err)
			}
			if got := res.Conversation.CostMicroUSD > 0; got != c.kept {
				t.Errorf("charged %d, want a charge: %v", res.Conversation.CostMicroUSD, c.kept)
			}
			records, _ := filepath.Glob(filepath.Join(p.root, filepath.FromSlash(CallTracesRelDir), "*.md"))
			if !c.kept {
				if len(records) != 0 || refusalCode(err) != 1 {
					t.Errorf("records %q, %v", records, err)
				}
				return
			}
			if len(records) != 1 || !strings.Contains(err.Error(), "recorded at") {
				t.Fatalf("a charged request left %q: %v", records, err)
			}
			holds(t, p.record(t), "Rounds: 1\n", "Cost over all rounds: $", "counted at the most")
		})
	}
}

// Usage that reaches abcd with one of its figures absent marks the count as not
// whole.
func TestATokenReportWithAPartMissingIsIncomplete(t *testing.T) {
	p := newProviderSetup(t)
	whole := p.passes("SHIP")
	whole.partUsage = true
	p.turns(whole)
	res, text := p.review(t, p.options(t, RoleCode))
	if res.Conversation.NotCounted != 1 {
		t.Errorf("%+v", res.Conversation)
	}
	holds(t, text, "(not complete: 1 request(s) reported no whole count)")
}

// A cut reading gives as its reason only a limit that did end it. An answer made
// to fit by shortening has its own tally and gives none; a refused answer gives
// one only until a later answer gets through; a limit met afterwards takes its
// place.
func TestTheCutReasonNamesOnlyABoundThatEndedTheReading(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "long.txt"), []byte(strings.Repeat("a line of text\n", 4000)), 0o600); err != nil {
		t.Fatal(err)
	}
	rate, err := madeUpRates(t, "0.10")("gemini-2.5-flash")
	if err != nil {
		t.Fatal(err)
	}
	read := json.RawMessage(`{"path":"long.txt"}`)
	size := func(answer json.RawMessage) int { return len(answer) }
	fresh := func(t *testing.T) *reviewTalk {
		t.Helper()
		tools, err := foldertools.Open(dir, foldertools.Limits{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { tools.Close() })
		return &reviewTalk{Folder: tools, rate: rate, limit: 100, most: DefaultMostCost, sizeCap: 4000, keep: 100, rounds: 1}
	}

	talk := fresh(t)
	talk.Answer(context.Background(), foldertools.ToolRead, read, size)
	if c := talk.conversation(); c.Cut != "" || c.CutAnswers != 1 {
		t.Errorf("an answer made smaller: %+v", c)
	}
	talk.sizeCap = 10
	talk.Answer(context.Background(), foldertools.ToolRead, read, size)
	if c := talk.conversation(); c.Cut != sizeCut || c.CutAnswers != 2 {
		t.Errorf("an answer refused: %+v", c)
	}
	talk.sizeCap = 4000
	talk.Answer(context.Background(), foldertools.ToolRead, read, size)
	if c := talk.conversation(); c.Cut != "" {
		t.Errorf("an answer given after a refusal: %+v", c)
	}
	talk.sizeCap = 10
	talk.Answer(context.Background(), foldertools.ToolRead, read, size)
	talk.sizeCap = 0
	talk.Next(reviewRounds, 100)
	if c := talk.conversation(); !strings.Contains(c.Cut, "requests") {
		t.Errorf("a bound that ended the reading later: %+v", c)
	}
}

// project sets the Google Cloud project of the connection's base address.
func (p *providerSetup) project(t *testing.T, name string) {
	t.Helper()
	path := abcdhome.Path(p.home, "config.json")
	cfg, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	with := strings.Replace(string(cfg), "/projects/my-proj/", "/projects/"+name+"/", 1)
	if err := os.WriteFile(path, []byte(with), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Taking the project out of what is shown never touches the name on a tool
// call, so a project that is a word of that name leaves the tool working.
func TestAProjectNamedAsAToolLeavesTheToolWorking(t *testing.T) {
	p := newProviderSetup(t)
	p.project(t, "search")
	p.turns(calls(callPart("search_text", `{"pattern":"held-in"}`)), p.passes("SHIP"))
	p.review(t, p.options(t, RoleCode))
	if requests := p.s.requests(); len(requests) != 2 || !strings.Contains(requests[1], unchanged) {
		t.Fatalf("the search found nothing: %s", requests[len(requests)-1])
	}
}

// A folder that cannot be laid is refused as any other refusal is, naming no
// project of the connection.
func TestAFolderThatCannotBeLaidIsRefusedWithNoProject(t *testing.T) {
	p := newProviderSetup(t)
	writeFiles(t, p.root, map[string]string{"held/my-proj.txt": "x\n"})
	if _, err := os.Lstat(filepath.Join(p.root, "held", "MY-PROJ.txt")); err != nil {
		t.Skip("this volume tells the two names apart")
	}
	blob := gitAt(t, p.root, "hash-object", "-w", "held/my-proj.txt")
	for _, name := range []string{"held/MY-PROJ.txt", "held/my-proj.txt"} {
		gitAt(t, p.root, "-c", "core.ignorecase=false", "update-index", "--add", "--cacheinfo", "100644,"+blob+","+name)
	}
	gitAt(t, p.root, "commit", "-q", "-m", "two names of one file")
	gitAt(t, p.root, "update-index", "--refresh")
	_, err := Run(context.Background(), p.options(t, RoleCode))
	if refusalCode(err) != 2 || !strings.Contains(err.Error(), "one file on this volume") ||
		strings.Contains(strings.ToLower(err.Error()), "my-proj") || len(p.s.requests()) != 0 {
		t.Fatalf("%d requests, %v", len(p.s.requests()), err)
	}
}

// The answer is judged as the model gave it, and what abcd stores of it holds
// no project of the connection.
func TestTheStoredAnswerHoldsNoProject(t *testing.T) {
	answer := func(p *providerSetup, project string) string {
		return "The " + project + " settings read " + strings.ToUpper(project) + " twice.\n\n### Files read\n" +
			"- What was read in file b.txt: the added line reads as meant, unlike " + project + "\n\n" +
			"### Verdict\n\n**SHIP** " + p.head + "\n"
	}
	for _, project := range []string{"my-proj", "verdict", "ship"} {
		t.Run(project, func(t *testing.T) {
			p := newProviderSetup(t)
			p.project(t, project)
			p.turns(saying(answer(p, project)))
			res, text := p.review(t, p.options(t, RoleCode))
			_, body, _ := strings.Cut(text, "\n\nThe ")
			before, _, _ := strings.Cut(body, "### Verdict")
			if res.Verdict != "SHIP" || !strings.Contains(before, "<redacted> settings read <redacted> twice") ||
				strings.Contains(strings.ToLower(before), project) {
				t.Errorf("%s:\n%s", res.Verdict, text)
			}
			holds(t, text, "### Verdict\n\n**SHIP** "+p.head)
		})
	}
	t.Run("an answer that is no return", func(t *testing.T) {
		p := newProviderSetup(t)
		p.turns(saying("my-proj holds no verdict."))
		_, err := Run(context.Background(), p.options(t, RoleCode))
		r, ok := err.(*Refusal)
		if !ok || len(r.Own) != 1 {
			t.Fatalf("%v", err)
		}
		if text := mustRead(t, r.Own[0]); strings.Contains(text, "my-proj") || !strings.Contains(text, "<redacted> holds no verdict.") {
			t.Errorf("the kept answer:\n%s", text)
		}
	})
}

// A path a role review's refusal names is shown with the project removed, as
// the rest of the message is, and stays marked as abcd's own text.
func TestARefusalsPathHoldsNoProject(t *testing.T) {
	refused := func(t *testing.T, p *providerSetup, o Options) *Refusal {
		t.Helper()
		_, err := Run(context.Background(), o)
		r, ok := err.(*Refusal)
		if !ok || len(r.Own) != 1 || !strings.Contains(r.Msg, r.Own[0]) {
			t.Fatalf("%v", err)
		}
		return r
	}
	t.Run("the kept answer", func(t *testing.T) {
		p := newProviderSetup(t)
		p.turns(saying("No verdict here."))
		o := p.options(t, RoleCode)
		o.Out = filepath.Join(t.TempDir(), "my-proj-answer.md")
		if r := refused(t, p, o); strings.Contains(r.Msg, "my-proj") || !strings.HasSuffix(r.Own[0], "<redacted>-answer.unusable.md") {
			t.Errorf("%s", r.Msg)
		}
	})
	t.Run("the call's record", func(t *testing.T) {
		p := newProviderSetup(t)
		p.project(t, "land")
		p.turns(turn{status: 400, prompt: 10, counted: true})
		// The record's own folder holds the word and names nothing of the
		// connection, so the path keeps it and the file can be found.
		if r := refused(t, p, p.options(t, RoleCode)); !strings.HasPrefix(r.Own[0], "<main checkout>/"+CallTracesRelDir+"/") {
			t.Errorf("%s", r.Msg)
		}
	})
}
