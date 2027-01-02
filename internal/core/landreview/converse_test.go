package landreview

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
)

// A connected model's review of one role (converse.go,
// itd-2612241131523235), against the Vertex stand-in.

// providerSetup is a branch to review and a home that declares a Vertex block
// and one of another protocol, both at the stand-in.
type providerSetup struct {
	root, base, head, home string
	s                      *standIn
}

// unchanged is a line only a file the change leaves alone holds.
const unchanged = "held-in-an-untouched-file"

func newProviderSetup(t *testing.T) *providerSetup {
	t.Helper()
	return newProviderSetupOn(t, nil, func(string) {})
}

// newProviderSetupOn is newProviderSetup whose base holds before besides, and
// whose branch also holds what change makes of it.
func newProviderSetupOn(t *testing.T, before map[string]string, change func(root string)) *providerSetup {
	t.Helper()
	held := map[string]string{".gitignore": ".abcd/.work.local/\n", "docs/rules.txt": "the project's " + unchanged + " rule\n"}
	maps.Copy(held, before)
	root := t.TempDir()
	gitAt(t, root, "init", "-q")
	writeFiles(t, root, map[string]string{"a.txt": "a\n"})
	writeFiles(t, root, held)
	gitAt(t, root, "add", "-A", "-f")
	gitAt(t, root, "commit", "-q", "-m", "base")
	base := gitAt(t, root, "rev-parse", "HEAD")
	gitAt(t, root, "checkout", "-q", "-b", "feat/x")
	change(root)
	writeFiles(t, root, map[string]string{"b.txt": "the change's line\n"})
	gitAt(t, root, "add", "-A", "-f")
	gitAt(t, root, "commit", "-q", "-m", "change")
	head := gitAt(t, root, "rev-parse", "HEAD")
	gitAt(t, root, "remote", "add", "origin", codexRemote)
	gitAt(t, root, "update-ref", "refs/remotes/origin/main", base)
	gitAt(t, root, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	home := t.TempDir()
	t.Setenv("HOME", home)
	s := newStandIn(t)
	cfg := `{"oracle":{"api":{"work-gemini":{"api":"vertex","base_url":"` + s.srv.URL +
		`/v1/projects/my-proj/locations/global","key":"work-gemini","models":["gemini-2.5-flash"]},` +
		`"other":{"base_url":"` + s.srv.URL + `/v1","key":"work-gemini","models":["m-1"]}}}}`
	writeFiles(t, home, map[string]string{strings.TrimPrefix(abcdhome.Path(home, "config.json"), home+"/"): cfg})
	if _, err := credential.SetMachine(home, "work-gemini", standInKey); err != nil {
		t.Fatal(err)
	}
	return &providerSetup{root: root, base: base, head: head, home: home, s: s}
}

// madeUpRates prices the model at made-up figures, in dollars a million tokens
// of input and output alike.
func madeUpRates(t *testing.T, price string) func(string) (spendlimit.Rate, error) {
	t.Helper()
	raw := `{"schema_version":1,"about":"made up","pages":{"pricing":"https://cloud.google.com/pricing","gemini-2.5-flash":"https://docs.cloud.google.com/9"},
	"entries":[{"model":"gemini-2.5-flash","kind":"fixed","prices":{"input":"` + price + `","cached_input":"` + price + `","output":"` + price + `"},
	"input_window":1000000,"largest_output":60000,"by_location":{"several":false},"thinking":true,"thinking_inside_output_limit":true,"read":{"pricing":"2026-12-02","gemini-2.5-flash":"2026-12-01"}}]}`
	table, err := spendlimit.ParseRates([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return func(model string) (spendlimit.Rate, error) {
		r, none := table.Entry(model)
		if none != "" {
			return spendlimit.Rate{}, errors.New(none)
		}
		return r, nil
	}
}

func (p *providerSetup) options(t *testing.T, role string) Options {
	return Options{Cwd: p.root, Provider: "work-gemini", Role: role, FirstByteWait: DefaultFirstByteWait,
		Creds: credential.Store(p.home), Price: madeUpRates(t, "0.10")}
}

// turn is one answer of the stand-in: the parts of the model's turn and the
// prompt tokens it counts, or a status alone.
type turn struct {
	parts  []string
	prompt int
	status int
	// model is the version reported, "" the usual one; noUsage reports no
	// counts; cut ends the answer with no finish reason; counted puts counts
	// into a status's body.
	model   string
	noUsage bool
	cut     bool
	counted bool
	// partUsage reports the prompt's tokens alone.
	partUsage bool
}

func calls(parts ...string) turn { return turn{parts: parts, prompt: 1000} }

// turns makes the stand-in answer the n-th request with turns[n], repeating the
// last.
func (p *providerSetup) turns(turns ...turn) {
	n := 0
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	p.s.serve = func(w http.ResponseWriter, _ *http.Request) {
		p.s.mu.Lock()
		next := turns[min(n, len(turns)-1)]
		n++
		p.s.mu.Unlock()
		usage := `,"usageMetadata":{"promptTokenCount":` + strconv.Itoa(next.prompt) +
			`,"candidatesTokenCount":100,"thoughtsTokenCount":0,"totalTokenCount":` + strconv.Itoa(next.prompt+100) + `}`
		if next.status != 0 {
			w.WriteHeader(next.status)
			extra := ""
			if next.counted {
				extra = usage
			}
			_, _ = io.WriteString(w, `{"error":{"message":"the stand-in says no"}`+extra+`}`)
			return
		}
		if next.partUsage {
			usage = `,"usageMetadata":{"promptTokenCount":` + strconv.Itoa(next.prompt) + `}`
		}
		if next.noUsage {
			usage = ""
		}
		finish := `,"finishReason":"STOP"`
		if next.cut {
			finish = ""
		}
		model := next.model
		if model == "" {
			model = "gemini-2.5-flash-001"
		}
		ev := `{"candidates":[{"content":{"role":"model","parts":[` + strings.Join(next.parts, ",") + `]}` + finish + `}],` +
			`"modelVersion":"` + model + `"` + usage + `}`
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: "+ev+"\r\n\r\n")
	}
}

func callPart(name, args string) string {
	return `{"functionCall":{"name":"` + name + `","args":` + args + `},"thoughtSignature":"c2ln"}`
}

func saying(text string) turn {
	b, _ := json.Marshal(text)
	return calls(`{"text":` + string(b) + `}`)
}

// passes is a return of the form the folder's request asks for, ending on word.
func (p *providerSetup) passes(word string) turn {
	return saying("Nothing critical or major.\n\n### Files read\n- What was read in file b.txt: the added line reads as meant\n\n" +
		"### Verdict\n\n**" + word + "** " + p.head + "\n")
}

// sentRequest is what a request to the stand-in carried.
type sentRequest struct {
	SystemInstruction struct {
		Parts []struct{ Text string } `json:"parts"`
	} `json:"systemInstruction"`
	Contents []struct {
		Parts []map[string]json.RawMessage `json:"parts"`
	} `json:"contents"`
	Tools []struct {
		FunctionDeclarations []struct{ Name string } `json:"functionDeclarations"`
	} `json:"tools"`
	ToolConfig       *json.RawMessage `json:"toolConfig"`
	GenerationConfig struct {
		MaxOutputTokens int `json:"maxOutputTokens"`
	} `json:"generationConfig"`
}

func (p *providerSetup) sent(t *testing.T, i int) sentRequest {
	t.Helper()
	var r sentRequest
	if err := json.Unmarshal([]byte(p.s.requests()[i]), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func (r sentRequest) instructions() string {
	var b strings.Builder
	for _, part := range r.SystemInstruction.Parts {
		b.WriteString(part.Text)
	}
	return b.String()
}

func (r sentRequest) material(t *testing.T) string {
	t.Helper()
	var text string
	if err := json.Unmarshal(r.Contents[0].Parts[0]["text"], &text); err != nil {
		t.Fatal(err)
	}
	return text
}

func (r sentRequest) toolNames() []string {
	var names []string
	for _, tool := range r.Tools {
		for _, f := range tool.FunctionDeclarations {
			names = append(names, f.Name)
		}
	}
	return names
}

var sentToken = regexp.MustCompile(`=== ([0-9a-f]{32}) `)

// The request is the folder's own request for the role, with nothing beside it,
// and the three tools read the project folder alone.
func TestARoleReviewSendsTheFoldersRequestAndReadsTheProjectWithTools(t *testing.T) {
	for role, word := range map[string]string{RoleCode: "SHIP", RoleSecurity: "APPROVE"} {
		p := newProviderSetup(t)
		scratch := t.TempDir()
		t.Setenv("TMPDIR", scratch)
		p.turns(calls(callPart("list_files", `{}`)), calls(callPart("read_file", `{"path":"docs/rules.txt"}`)), p.passes(word))
		res, err := Run(context.Background(), p.options(t, role))
		if err != nil {
			t.Fatalf("%s: %v", role, err)
		}
		requests := p.s.requests()
		if len(requests) != 3 {
			t.Fatalf("%s: %d requests", role, len(requests))
		}
		first := p.sent(t, 0)
		if want := []string{"read_file", "list_files", "search_text"}; !reflect.DeepEqual(first.toolNames(), want) {
			t.Fatalf("%s: tools %q", role, first.toolNames())
		}
		if first.GenerationConfig.MaxOutputTokens != 60000 {
			t.Fatalf("%s: output limit %d", role, first.GenerationConfig.MaxOutputTokens)
		}
		tok := sentToken.FindStringSubmatch(first.material(t))
		if tok == nil || res.Folder == "" {
			t.Fatalf("%s: no marker in the material, or no folder digest %q", role, res.Folder)
		}
		if want := folderInstructions(role, p.base, res.Folder)(p.head, tok[1]); first.instructions() != want {
			t.Fatalf("%s: the instructions are not the folder's request:\n%s", role, first.instructions())
		}
		if strings.Contains(requests[0], unchanged) || !strings.Contains(requests[2], unchanged) {
			t.Fatalf("%s: the untouched file did not travel by the tool alone", role)
		}
		c := res.Conversation
		if res.Verdict != word || res.Role != role || c == nil || c.Rounds != 3 || c.ToolCalls != 2 || c.Cut != "" ||
			!reflect.DeepEqual(c.FilesRead, []string{"docs/rules.txt"}) || c.CostMicroUSD <= 0 {
			t.Fatalf("%s: %+v %+v", role, res, c)
		}
		if res.Tokens == nil || res.Tokens.PromptTokens != 3000 || res.Tokens.CompletionTokens != 300 {
			t.Fatalf("%s: tokens %+v", role, res.Tokens)
		}
		text := mustRead(t, res.Path)
		for _, want := range []string{"\nFolder read: " + res.Folder + "\n", "\nRounds: 3\n", "\nTool calls: 2\n",
			"\nFiles read: \"docs/rules.txt\"\n", "\nCost over all rounds: $", "\nTokens: 3000 prompt, 300 completion, 0 reasoning\n",
			"\nFiles spoken of: 1 of 1\n"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: the return lacks %q:\n%s", role, want, text)
			}
		}
		if strings.Contains(text, "\nCut: ") {
			t.Errorf("%s: a whole review says it was cut:\n%s", role, text)
		}
		if left, err := os.ReadDir(scratch); err != nil || len(left) != 0 {
			t.Errorf("%s: the folder still stands: %v %v", role, left, err)
		}
	}
}

// The answer is judged as every model's answer to the folder's request is.
func TestAConnectedAnswerIsJudgedByTheFoldersForm(t *testing.T) {
	p := newProviderSetup(t)
	p.turns(saying("All good.\n\n### Verdict\n\n**SHIP** " + p.head + "\n"))
	_, err := Run(context.Background(), p.options(t, RoleCode))
	if refusalCode(err) != 1 || !strings.Contains(err.Error(), "### Files read") {
		t.Errorf("an approval that speaks of no file: %v", err)
	}
	p = newProviderSetup(t)
	p.turns(saying("DECLINED " + p.head))
	_, err = Run(context.Background(), p.options(t, RoleCode))
	var r *Refusal
	if !errors.As(err, &r) || !r.Declined {
		t.Errorf("the decline line: %v", err)
	}
}

// With no role the request is what it always was: one, with no tool.
func TestAReviewWithNoRoleIsUnchanged(t *testing.T) {
	p := newProviderSetup(t)
	p.turns(saying("Nothing.\n\n### Verdict\n\n**SHIP** " + p.head + "\n"))
	o := p.options(t, "")
	o.Price = nil
	res, err := Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	got := p.sent(t, 0)
	if len(p.s.requests()) != 1 || len(got.Tools) != 0 || got.ToolConfig != nil || got.GenerationConfig.MaxOutputTokens != 0 ||
		!strings.HasPrefix(got.instructions(), "You are a demanding senior reviewer.") || res.Conversation != nil || res.Folder != "" {
		t.Fatalf("tools %q, instructions %.200s, %+v", got.toolNames(), got.instructions(), res)
	}
}

func refusalCode(err error) int {
	var r *Refusal
	if errors.As(err, &r) {
		return r.Code
	}
	return 0
}

func TestARoleReviewThatCannotBeHadIsRefusedBeforeAnything(t *testing.T) {
	p := newProviderSetup(t)
	for name, c := range map[string]struct {
		change func(*Options)
		says   string
	}{
		"a cost no request fits": {func(o *Options) { o.MostCost = 1 }, "--max-cost"},
		"a cost over the most":   {func(o *Options) { o.MostCost = MostCostCeiling + 1 }, "--max-cost"},
		"a model with no price": {func(o *Options) {
			o.Price = func(string) (spendlimit.Rate, error) { return spendlimit.Rate{}, errors.New("no price is stored") }
		}, "no price is stored"},
		"a block offered no tool": {func(o *Options) { o.Provider = "other" }, "vertex"},
		"an unknown role":         {func(o *Options) { o.Role = "both" }, RoleSecurity},
		"a cost and no role":      {func(o *Options) { o.Role, o.MostCost = "", 5 }, "--role"},
		"a cost for the folder":   {func(o *Options) { o.Provider, o.MostCost = FolderProvider, 5 }, "--max-cost"},
		"a cost for codex":        {func(o *Options) { o.Provider, o.MostCost = CodexProvider, 5 }, "--max-cost"},
	} {
		o := p.options(t, RoleCode)
		c.change(&o)
		if _, err := Run(context.Background(), o); refusalCode(err) != 2 || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if n := len(p.s.requests()); n != 0 {
		t.Fatalf("%d requests were sent", n)
	}
	if traces, _ := filepath.Glob(filepath.Join(p.root, filepath.FromSlash(CallTracesRelDir), "*.md")); len(traces) != 0 {
		t.Errorf("a call never made is recorded: %q", traces)
	}
}

// Near each bound the model's tools go off and it answers once, from what it
// holds, and the return says Cut.
func TestAtABoundTheModelIsAskedOnceForItsReview(t *testing.T) {
	read := calls(callPart("read_file", `{"path":"b.txt"}`))
	// Dear enough that a third request would not fit.
	dear := read
	dear.prompt = 250_000
	for name, c := range map[string]struct {
		set  func(t *testing.T, o *Options)
		turn turn
		says string
		// at is which request is the last one.
		at int
	}{
		"cost":     {func(t *testing.T, o *Options) { o.Price, o.MostCost = madeUpRates(t, "10.00"), 3_500_000 }, dear, costCut, 1},
		"requests": {func(t *testing.T, _ *Options) { lower(t, &reviewRounds, 2) }, read, "2 requests", 1},
		"bytes":    {func(t *testing.T, _ *Options) { lower(t, &reviewBytes, 1) }, read, "bytes", 1},
		"time":     {func(t *testing.T, _ *Options) { lower(t, &wrapAfter, time.Duration(0)) }, read, "time", 0},
	} {
		t.Run(name, func(t *testing.T) {
			p := newProviderSetup(t)
			o := p.options(t, RoleCode)
			c.set(t, &o)
			if c.at == 0 {
				p.turns(p.passes("SHIP"))
			} else {
				p.turns(c.turn, p.passes("SHIP"))
			}
			res, err := Run(context.Background(), o)
			if err != nil {
				t.Fatal(err)
			}
			if n := len(p.s.requests()); n != c.at+1 {
				t.Fatalf("%d requests", n)
			}
			last := p.sent(t, c.at)
			if c.at == 0 && len(last.Tools) != 0 || c.at > 0 && last.ToolConfig == nil {
				t.Fatalf("the last request still offers a call: %+v %v", last.Tools, last.ToolConfig)
			}
			if got := res.Conversation; got == nil || !strings.Contains(got.Cut, c.says) || res.Verdict != "SHIP" {
				t.Fatalf("%+v %+v", res, got)
			}
			if o.MostCost != 0 && res.Conversation.CostMicroUSD > o.MostCost {
				t.Fatalf("spent %d of %d", res.Conversation.CostMicroUSD, o.MostCost)
			}
			if !strings.Contains(mustRead(t, res.Path), "\nCut: ") {
				t.Fatalf("the return does not say it was cut:\n%s", mustRead(t, res.Path))
			}
		})
	}
}

// lower sets a bound for one test.
func lower[T any](t *testing.T, bound *T, to T) {
	t.Helper()
	was := *bound
	*bound = to
	t.Cleanup(func() { *bound = was })
}

// A conversation that breaks keeps what it came to.
func TestABrokenConversationKeepsItsRoundsFilesAndCost(t *testing.T) {
	for _, status := range []int{500, 400} {
		p := newProviderSetup(t)
		p.turns(calls(callPart("read_file", `{"path":"b.txt"}`)), turn{status: status})
		res, err := Run(context.Background(), p.options(t, RoleCode))
		if refusalCode(err) != 1 || !strings.Contains(err.Error(), strconv.Itoa(status)) || !strings.Contains(err.Error(), "recorded at") {
			t.Fatalf("%d: %v", status, err)
		}
		c := res.Conversation
		if c == nil || c.Rounds != 2 || c.CostMicroUSD <= 0 {
			t.Fatalf("%d: %+v", status, c)
		}
		traces, _ := filepath.Glob(filepath.Join(p.root, filepath.FromSlash(CallTracesRelDir), "*.md"))
		if len(traces) != 1 {
			t.Fatalf("%d: records %q", status, traces)
		}
		text := mustRead(t, traces[0])
		for _, want := range []string{"Rounds: 2\n", "Files read: \"b.txt\"\n", "Cost over all rounds: $"} {
			if !strings.Contains(text, want) {
				t.Errorf("%d: the record lacks %q:\n%s", status, want, text)
			}
		}
	}
}
