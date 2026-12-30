package loop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// A build's review given to a connected model (itd-2612241131523235,
// spc-2612281014127771 step 1). The provider is a stand-in on this computer
// speaking the Vertex protocol; admission is opened for the test alone, and
// every key and setting stands under the test's own home.

var connectedKey = "vk-" + testsecret.Synthetic(2612280201, 20)

// connectedStandIn answers Vertex's streamGenerateContent with answer, keeping
// each request.
type connectedStandIn struct {
	srv    *httptest.Server
	mu     sync.Mutex
	bodies []string
	// during runs while a request is being answered.
	during func(head string)
	// verdict is the word the answer states, on the head the request names.
	verdict string
	// model is the modelVersion reported; finish the finish reason; body,
	// when set, the whole answer's text in place of the usual one.
	model, finish string
	body          func(head string) string
	fail          func(w http.ResponseWriter)
	// noUsage leaves the token counts out of the answer, and zeroInput counts no
	// token in.
	noUsage, zeroInput bool
	// counts, when set, are the token counts in place of the usual ones.
	counts map[string]any
}

var headUnderReview = regexp.MustCompile("which is `([0-9a-f]{40})`")

func newConnectedStandIn(t *testing.T) *connectedStandIn {
	t.Helper()
	s := &connectedStandIn{verdict: "SHIP", model: "gemini-2.5-flash-001", finish: "STOP"}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		head := ""
		if m := headUnderReview.FindStringSubmatch(string(b)); m != nil {
			head = m[1]
		}
		s.mu.Lock()
		s.bodies = append(s.bodies, string(b))
		s.mu.Unlock()
		if s.during != nil {
			s.during(head)
		}
		if s.fail != nil {
			s.fail(w)
			return
		}
		text := "- none\n\n### Verdict\n\n**" + s.verdict + "** " + head + "\n"
		if s.body != nil {
			text = s.body(head)
		}
		answer := map[string]any{
			"candidates": []any{map[string]any{"content": map[string]any{"role": "model",
				"parts": []any{map[string]any{"text": text}}}, "finishReason": s.finish}},
			"usageMetadata": map[string]any{"promptTokenCount": 40, "candidatesTokenCount": 6, "thoughtsTokenCount": 4, "totalTokenCount": 50},
		}
		if s.model != "" {
			answer["modelVersion"] = s.model
		}
		if s.noUsage {
			delete(answer, "usageMetadata")
		}
		if s.zeroInput {
			answer["usageMetadata"] = map[string]any{"promptTokenCount": 0, "candidatesTokenCount": 6, "totalTokenCount": 6}
		}
		if s.counts != nil {
			answer["usageMetadata"] = s.counts
		}
		ev, _ := json.Marshal(answer)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: "+string(ev)+"\r\n\r\n")
	}))
	t.Cleanup(s.srv.Close)
	return s
}

func (s *connectedStandIn) requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.bodies...)
}

// connectedRun is a run at validate with the connected review set up under the
// test's home.
type connectedRun struct {
	t     *testing.T
	repo  *gittest.Repo
	id    string
	home  string
	in    *connectedStandIn
	route ConnectedRoute
	o     Options
}

// connectedHomeConfig writes the test home's configuration: the review set
// reviewers ("" leaves the package's pair), a Vertex block at base and a weekly
// figure, with its calls priced from made-up prices.
func connectedHomeConfig(t *testing.T, reviewers, base string) {
	t.Helper()
	madeUpPrices(t, 1)
	connectedMoneyConfig(t, reviewers, base, connectedKeyMember, connectedSpending)
}

func storeConnectedKey(t *testing.T, home string) {
	t.Helper()
	if _, err := credential.SetMachine(home, "work-gemini", connectedKey); err != nil {
		t.Fatal(err)
	}
}

// newConnectedRun starts a run with one reviewer per role, or with reviewers,
// and drives its lane to validate; commit, when set, adds the lane's own file.
func newConnectedRun(t *testing.T, reviewers, role, place string) *connectedRun {
	t.Helper()
	return newConnectedRunOn(t, briefRepo(t, agentsMarked), reviewers, role, place)
}

// newConnectedRunOn is newConnectedRun over repo, as it stands.
func newConnectedRunOn(t *testing.T, repo *gittest.Repo, reviewers, role, place string) *connectedRun {
	t.Helper()
	in := newConnectedStandIn(t)
	connectedHomeConfig(t, reviewers, in.srv.URL)
	home := testHome(t)
	storeConnectedKey(t, home)
	t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	start, err := Start(repo.Root(), "itd-10", Options{noReserve: true})
	if err != nil {
		t.Fatal(err)
	}
	implemented(t, repo, start.RunID, DefaultStages(), "built.txt")
	return (&connectedRun{t: t, repo: repo, id: start.RunID, home: home, in: in,
		route: ConnectedRoute{Roots: layered.Roots{Repo: repo.Root(), Home: home},
			AgentPrompt: func(role string) (string, error) { return "name: " + role + "\nRead the diff and judge it.\n", nil }},
		o: Options{Connected: &oracle.Connected{Role: role, Place: place, Provider: "work-gemini",
			Model: "gemini-2.5-flash", Admitted: true}}}).settingInMemory()
}

// settingInMemory has the send read the setting the step was handed, which a
// test world keeps in no file.
func (c *connectedRun) settingInMemory() *connectedRun {
	c.route.Setting = func() (*oracle.Connected, error) { return c.o.Connected, nil }
	return c
}

// step is one `implement step`: the loop's move, then the connected review.
func (c *connectedRun) step() StepResult {
	c.t.Helper()
	res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
	if err != nil {
		c.t.Fatal(err)
	}
	res, err = connectedPass(context.Background(), c.repo.Root(), c.id, res, DefaultStages(), c.o, c.route)
	if err != nil {
		c.t.Fatal(err)
	}
	return res
}

// round is the lane's latest round as the state holds it.
func (c *connectedRun) round() ValidationRound {
	c.t.Helper()
	l := currentLane(c.t, c.repo, c.id)
	if len(l.Validation) == 0 {
		c.t.Fatal("the lane has no round")
	}
	return l.Validation[len(l.Validation)-1]
}

// place is the round's validator of role at index.
func (c *connectedRun) place(role string, index int) ValidatorRun {
	c.t.Helper()
	for _, v := range c.round().Validators {
		if v.Role == role && v.Reviewer == index {
			return v
		}
	}
	c.t.Fatalf("the round has no %s %d", role, index)
	return ValidatorRun{}
}

func (c *connectedRun) file(rel string) string {
	c.t.Helper()
	data, err := os.ReadFile(filepath.Join(c.repo.Root(), filepath.FromSlash(rel)))
	if err != nil {
		c.t.Fatal(err)
	}
	return string(data)
}

func (c *connectedRun) record() string {
	c.t.Helper()
	var b strings.Builder
	for _, e := range stateOnDisk(c.t, c.repo.Root(), c.id).Record {
		b.WriteString(e.Note + "\n")
	}
	return b.String()
}

// wantNoKey fails when the key stands in any file of the checkout.
func (c *connectedRun) wantNoKey() {
	c.t.Helper()
	err := filepath.WalkDir(c.repo.Root(), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !d.Type().IsRegular() {
			return err
		}
		data, err := os.ReadFile(p)
		if err == nil && strings.Contains(string(data), connectedKey) {
			c.t.Errorf("%s holds the key", p)
		}
		return err
	})
	if err != nil {
		c.t.Fatal(err)
	}
}

// wantHandOut takes one step and checks the host is handed role at index.
func (c *connectedRun) wantHandOut(role string, index int) Await {
	c.t.Helper()
	res := c.step()
	if res.Awaiting == nil || res.Awaiting.Role != role || res.Awaiting.Reviewer == nil || *res.Awaiting.Reviewer != index {
		c.t.Fatalf("want the host handed %s %d: %+v (%s)", role, index, res.Awaiting, res.Next)
	}
	return *res.Awaiting
}

func TestAConnectedReviewFillsTheReviewersPlace(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	res := c.step()
	if res.Awaiting != nil {
		t.Fatalf("the connected place was handed to the host: %+v", res.Awaiting)
	}
	got := c.in.requests()
	if len(got) != 1 {
		t.Fatalf("requests = %d, want one: %s", len(got), res.Next)
	}
	var req struct {
		System struct {
			Parts []struct{ Text string }
		} `json:"systemInstruction"`
		Contents []struct {
			Parts []struct{ Text string }
		}
		Tools  json.RawMessage
		Config struct {
			MaxOutput int `json:"maxOutputTokens"`
		} `json:"generationConfig"`
	}
	if err := json.Unmarshal([]byte(got[0]), &req); err != nil {
		t.Fatal(err)
	}
	ins, in := req.System.Parts[0].Text, req.Contents[0].Parts[0].Text
	for _, want := range []string{"name: ruthless-reviewer", "you have no tools", "[minor]", "### Verdict", "SHIP, FIX FIRST"} {
		if !strings.Contains(ins, want) {
			t.Errorf("the instructions lack %q:\n%s", want, ins)
		}
	}
	l := currentLane(t, c.repo, c.id)
	for _, want := range []string{l.Branch, l.StepTitle, "CONTEXT: the lane's brief", "Lane brief", "CONTEXT: the implementer's report",
		"built it", "lane: built.txt", "+built.txt", "FILE built.txt"} {
		if !strings.Contains(in, want) {
			t.Errorf("the request lacks %q:\n%s", want, in)
		}
	}
	if req.Tools != nil || req.Config.MaxOutput != 65536 {
		t.Errorf("tools %s, maxOutputTokens %d", req.Tools, req.Config.MaxOutput)
	}

	v := c.place(RoleRuthless, 0)
	if v.Verdict != "SHIP" || !v.Pass || v.Class != ClassTop || v.Connected == nil || v.Connected.Status != ConnectedFiled {
		t.Fatalf("the verdict at the place: %+v (%+v)", v, v.Connected)
	}
	if v.ReviewerModel != "gemini-2.5-flash-001" || v.ModelStatus != ModelReported || v.Route == nil || v.Route.Model != "gemini-2.5-flash-001" {
		t.Fatalf("the model judged and recorded is the reported one: %q %q %+v", v.ReviewerModel, v.ModelStatus, v.Route)
	}
	ret := c.file(v.Return)
	for _, want := range []string{"Reviewed head: " + l.HeadSHA, ReviewerModelPrefix + " gemini-2.5-flash-001", "Reviewer: connected provider work-gemini",
		"Model asked: gemini-2.5-flash", "Model reported: gemini-2.5-flash-001", "Tokens: 40 prompt",
		"The reviewer saw only what it was sent."} {
		if !strings.Contains(ret, want) {
			t.Errorf("the return lacks %q:\n%s", want, ret)
		}
	}
	for _, want := range []string{"work-gemini", "asked gemini-2.5-flash", "reported gemini-2.5-flash-001", "40 prompt",
		"saw only what it was sent"} {
		if !strings.Contains(c.record(), want) {
			t.Errorf("the record lacks %q:\n%s", want, c.record())
		}
	}
	if m := regexp.MustCompile(`(?m)^Redacted spans: ([0-9]+)$`).FindStringSubmatch(ret); m == nil || !strings.Contains(c.record(), " "+m[1]+" spans masked") {
		t.Errorf("the return and the record count the masked spans alike: %v\n%s", m, c.record())
	}
	if res.Connected == nil || res.Connected.Status != ConnectedFiled || res.Connected.Verdict != "SHIP" {
		t.Fatalf("the step reports the connected review: %+v", res.Connected)
	}
	c.wantNoKey()

	// The other role's reviewer is the host's, and the verdict counts.
	aw := c.wantHandOut(RoleSecurity, 0)
	returnAt(t, c.repo, c.id, DefaultStages(), aw, reviewerReturn("APPROVE"))
	res = c.step()
	if s := c.place(RoleSecurity, 0); !s.Pass || !c.place(RoleRuthless, 0).Pass {
		t.Fatalf("both verdicts pass: %+v", s)
	}
	if l := currentLane(t, c.repo, c.id); l.Stage != StageLand && (res.Awaiting == nil || res.Awaiting.Role != RoleAuditor) {
		t.Fatalf("the round goes on to its landing or its audit: %s %+v", l.Stage, res.Awaiting)
	}
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("requests = %d after the round", n)
	}
}

// TestTheConnectedModelTakesOneNamedPlaceOfTwo: a role with two reviewers
// keeps the other, and the verdict is filed at the class of the place taken.
func TestTheConnectedModelTakesOneNamedPlaceOfTwo(t *testing.T) {
	c := newConnectedRun(t, "", "security", "second")
	first, second := c.wantHandOut(RoleRuthless, 0), c.wantHandOut(RoleRuthless, 1)
	returnAt(t, c.repo, c.id, DefaultStages(), first, reviewerReturn("SHIP"))
	returnAt(t, c.repo, c.id, DefaultStages(), second, reviewerReturn("SHIP"))
	c.wantHandOut(RoleSecurity, 0)
	if n := len(c.in.requests()); n != 0 {
		t.Fatalf("requests = %d before the named place fell due", n)
	}
	c.in.verdict = "APPROVE"
	res := c.step()
	v := c.place(RoleSecurity, 1)
	if res.Connected == nil || res.Connected.Reviewer != 1 || (res.Awaiting != nil && res.Awaiting.Receipt == v.Return) {
		t.Fatalf("the second security reviewer's place is the connected model's: %+v %+v", res.Connected, res.Awaiting)
	}
	if v.Verdict != "APPROVE" || v.Class != ClassDefault || v.Connected == nil {
		t.Fatalf("the place's verdict at its class: %+v", v)
	}
	if first := c.place(RoleSecurity, 0); first.Connected != nil || first.Verdict != "" {
		t.Fatalf("the other reviewer of the role is kept: %+v", first)
	}
}

// TestAPlaceTheSettingCannotNameWaitsMidRun: with two reviewers of the role and
// no place named, or a place the role does not run, abcd does not guess: the
// review waits on the setting and no agent is handed it.
func TestAPlaceTheSettingCannotNameWaitsMidRun(t *testing.T) {
	for name, tc := range map[string]struct{ reviewers, place, want string }{
		"two and none named": {"", "", "names no place"},
		"one and the second": {`["top"]`, "second", "runs one"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, tc.reviewers, "code", tc.place)
			res := c.step()
			p := c.place(RoleRuthless, 0).Connected
			if res.Awaiting != nil || p == nil || p.Status != ConnectedWaiting || !strings.Contains(p.Why, tc.want) {
				t.Fatalf("the place: %+v, awaiting %+v", p, res.Awaiting)
			}
			if n := len(c.in.requests()); n != 0 {
				t.Fatalf("requests = %d", n)
			}
		})
	}
}

// TestNothingSentLeavesTheReviewWaiting: the place stays the connected model's
// and the next step sends once the cause is gone.
func TestNothingSentLeavesTheReviewWaiting(t *testing.T) {
	for name, tc := range map[string]struct {
		cause func(c *connectedRun) (fix func())
		why   string
	}{
		"no key stored": {func(c *connectedRun) func() {
			if err := os.Remove(abcdhome.Path(c.home, "credentials.json")); err != nil {
				c.t.Fatal(err)
			}
			return func() { storeConnectedKey(c.t, c.home) }
		}, "work-gemini"},
		"nothing listening": {func(c *connectedRun) func() {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				c.t.Fatal(err)
			}
			dead := "http://" + ln.Addr().String()
			ln.Close()
			connectedHomeConfig(c.t, "", dead)
			return func() { connectedHomeConfig(c.t, "", c.in.srv.URL) }
		}, "could not reach"},
		"no such provider block": {func(c *connectedRun) func() {
			c.o.Connected.Provider = "absent"
			return func() { c.o.Connected.Provider = "work-gemini" }
		}, "absent"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			fix := tc.cause(c)
			res := c.step()
			v := c.place(RoleRuthless, 0)
			if v.Verdict != "" || v.Connected == nil || v.Connected.Status != ConnectedWaiting || !strings.Contains(v.Connected.Why, tc.why) {
				t.Fatalf("the review waits with its reason: %+v (%s)", v.Connected, res.Next)
			}
			if res.Connected == nil || res.Connected.Status != ConnectedWaiting || !strings.Contains(res.Next, tc.why) {
				t.Fatalf("the step says what it waits for: %+v %q", res.Connected, res.Next)
			}
			// The next step hands the host the other role, never this place.
			c.wantHandOut(RoleSecurity, 0)
			if got := c.place(RoleRuthless, 0); got.Connected == nil || got.Connected.Status != ConnectedWaiting {
				t.Fatalf("still waiting: %+v", got.Connected)
			}
			if n := len(c.in.requests()); n != 0 {
				t.Fatalf("requests = %d while the cause stood", n)
			}
			c.wantNoKey()
			fix()
			c.step()
			if got := c.place(RoleRuthless, 0); got.Verdict != "SHIP" {
				t.Fatalf("sent once the cause was gone: %+v %+v", got, got.Connected)
			}
			if n := len(c.in.requests()); n != 1 {
				t.Fatalf("requests = %d", n)
			}
		})
	}
}

// TestEachWayOfNoUsableReviewHoldsIt: a request that left and brought back no
// usable review is held, never a pass, and no ordinary step sends it again.
func TestEachWayOfNoUsableReviewHoldsIt(t *testing.T) {
	other := strings.Repeat("a", 40)
	for name, tc := range map[string]struct {
		make func(in *connectedStandIn)
		why  string
	}{
		"a server error": {func(in *connectedStandIn) {
			in.fail = func(w http.ResponseWriter) {
				http.Error(w, `{"error":{"message":"boom `+connectedKey+`"}}`, http.StatusInternalServerError)
			}
		}, "500"},
		"a refused key": {func(in *connectedStandIn) {
			in.fail = func(w http.ResponseWriter) { http.Error(w, `{"error":{"message":"denied"}}`, http.StatusUnauthorized) }
		}, "401"},
		"a dropped call": {func(in *connectedStandIn) {
			in.fail = func(w http.ResponseWriter) {
				if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
					conn.Close()
				}
			}
		}, "work-gemini"},
		"an answer cut short": {func(in *connectedStandIn) { in.finish = "MAX_TOKENS" }, "cut"},
		"no verdict":          {func(in *connectedStandIn) { in.body = func(string) string { return "Looks fine.\n" } }, "Verdict"},
		"another commit": {func(in *connectedStandIn) {
			in.body = func(string) string { return "### Verdict\n\n**SHIP** " + other + "\n" }
		}, "names"},
		"two verdicts": {func(in *connectedStandIn) {
			in.body = func(head string) string {
				return "### Verdict\n\n**SHIP** " + head + "\n\n### Verdict\n\n**SHIP** " + head + "\n"
			}
		}, "Verdict"},
		"the security words": {func(in *connectedStandIn) { in.verdict = "APPROVE" }, "SHIP or FIX FIRST"},
		"no model reported":  {func(in *connectedStandIn) { in.model = "" }, "model"},
		"another model":      {func(in *connectedStandIn) { in.model = "gemini-2.5-pro-001" }, "gemini-2.5-pro-001"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			tc.make(c.in)
			res := c.step()
			v := c.place(RoleRuthless, 0)
			if v.Verdict != "" || v.Pass || v.Connected == nil || v.Connected.Status != ConnectedHeld || !strings.Contains(v.Connected.Why, tc.why) {
				t.Fatalf("held with its reason: %+v (%s)", v.Connected, res.Next)
			}
			if _, err := os.Stat(filepath.Join(c.repo.Root(), filepath.FromSlash(v.Return))); !os.IsNotExist(err) {
				t.Fatalf("a return stands at %s: %v", v.Return, err)
			}
			c.wantHandOut(RoleSecurity, 0)
			if got := c.place(RoleRuthless, 0).Connected; got.Status != ConnectedHeld {
				t.Fatalf("still held: %+v", got)
			}
			if n := len(c.in.requests()); n != 1 {
				t.Fatalf("requests = %d, want the one", n)
			}
			c.wantNoKey()
			if strings.Contains(res.Next, connectedKey) || strings.Contains(c.record(), connectedKey) {
				t.Fatal("the key is in a message")
			}
		})
	}
}

// TestAHeldAnswerIsKeptWithItsReason: the answer that was no review is kept.
func TestAHeldAnswerIsKeptWithItsReason(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	c.in.body = func(string) string { return "I would ship this, " + connectedKey + ".\n" }
	c.step()
	p := c.place(RoleRuthless, 0).Connected
	if p == nil || p.Kept == "" {
		t.Fatalf("no kept answer: %+v", p)
	}
	kept := c.file(p.Kept)
	if !strings.Contains(kept, "I would ship this") || !strings.Contains(kept, "Unusable answer: ") || strings.Contains(kept, connectedKey) {
		t.Fatalf("kept = %s", kept)
	}
}

// TestAWriterNotKnownHandsTheLaneBackWithNothingSent.
func TestAWriterNotKnownHandsTheLaneBackWithNothingSent(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	setWriterModel(t, c.repo.Root(), c.id, "")
	res := c.step()
	if res.HandBack == nil || !strings.Contains(res.HandBack.Reason, noOtherModel) {
		t.Fatalf("the lane is handed back: %+v", res)
	}
	if n := len(c.in.requests()); n != 0 {
		t.Fatalf("requests = %d", n)
	}
}

// TestAModelThatWroteTheChangeIsNotAsked: the connected model's name against a
// writer's holds the review with nothing sent.
func TestAModelThatWroteTheChangeIsNotAsked(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	setWriterModel(t, c.repo.Root(), c.id, "gemini-2.5-flash")
	c.step()
	p := c.place(RoleRuthless, 0).Connected
	if p == nil || p.Status != ConnectedHeld || !strings.Contains(p.Why, "wrote") {
		t.Fatalf("connected = %+v", p)
	}
	if n := len(c.in.requests()); n != 0 {
		t.Fatalf("requests = %d", n)
	}
}

// TestAPrivateKeyGivesTheReviewToTheHost: a rule that keeps the change from
// being sent gives the place back, and the record names the rule.
func TestAPrivateKeyGivesTheReviewToTheHost(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	l := currentLane(t, c.repo, c.id)
	dir := filepath.Join(c.repo.Root(), filepath.FromSlash(RunRelDir), c.id, l.ID)
	report := filepath.Join(dir, ReportFileName)
	if err := os.WriteFile(report, []byte("-----BEGIN "+"OPENSSH PRIVATE KEY-----\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c.step()
	p := c.place(RoleRuthless, 0).Connected
	if p == nil || p.Status != ConnectedHost || !strings.Contains(p.Why, "private key") {
		t.Fatalf("connected = %+v", p)
	}
	if n := len(c.in.requests()); n != 0 {
		t.Fatalf("requests = %d", n)
	}
	if !strings.Contains(c.record(), "private key") || strings.Contains(c.record(), "BEGIN OPENSSH") {
		t.Fatalf("record:\n%s", c.record())
	}
	c.wantHandOut(RoleRuthless, 0)
}

// TestASettingThatNoLongerNamesThePlaceGivesAWaitingReviewBack: the person's
// own settings are the other way to the host.
func TestASettingThatNoLongerNamesThePlaceGivesAWaitingReviewBack(t *testing.T) {
	for name, change := range map[string]func(c *connectedRun){
		"removed":    func(c *connectedRun) { c.o.Connected = nil },
		"other role": func(c *connectedRun) { c.o.Connected.Role = "security" },
		"not admitted any more": func(c *connectedRun) {
			c.t.Cleanup(oracle.AdmitConnectedForTest(""))
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			c.o.Connected.Provider = "absent"
			c.step()
			c.o.Connected.Provider = "work-gemini"
			change(c)
			c.step()
			if p := c.place(RoleRuthless, 0).Connected; p == nil || p.Status != ConnectedHost {
				t.Fatalf("connected = %+v", p)
			}
			for _, req := range c.in.requests() {
				if name != "other role" || strings.Contains(req, "name: "+RoleRuthless) {
					t.Fatalf("a request was sent for the place given back:\n%s", req)
				}
			}
		})
	}
}

// TestTheHostCannotFillAConnectedPlaceWhileTheRequestIsOut: a host return
// handed in while the model is still answering is refused, and a file placed
// at the awaited path neither counts nor displaces the connected answer.
func TestTheHostCannotFillAConnectedPlaceWhileTheRequestIsOut(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	var refusal error
	var placed string
	c.in.during = func(head string) {
		v := c.place(RoleRuthless, 0)
		placed = v.Return
		path := filepath.Join(c.repo.Root(), filepath.FromSlash(v.Return))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Error(err)
		}
		body := "Reviewed head: " + head + "\n" + testReviewerModelLine + "HOST-WROTE-THIS\n\n### Verdict\n\n**FIX FIRST** " + head + "\n"
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Error(err)
		}
		_, refusal = Receipt(c.repo.Root(), c.id, path, DefaultStages(), Options{})
	}
	res := c.step()
	rf, ok := AsRefusal(refusal)
	if !ok || !strings.Contains(rf.Reason, "connected model's") {
		t.Fatalf("the host's return was not refused plainly: %v", refusal)
	}
	v := c.place(RoleRuthless, 0)
	if v.Verdict != "SHIP" || strings.Contains(c.file(placed), "HOST-WROTE-THIS") {
		t.Fatalf("the connected verdict is the one recorded: %+v", v)
	}
	// The placed file is kept, and said.
	m := regexp.MustCompile(`set aside at (\S+?),`).FindStringSubmatch(c.record())
	if m == nil || !strings.Contains(c.record(), placed) {
		t.Fatalf("the record does not say what became of the file:\n%s", c.record())
	}
	if kept := c.file(m[1] + "/" + filepath.Base(placed)); !strings.Contains(kept, "HOST-WROTE-THIS") {
		t.Fatalf("the placed file is lost: %s", kept)
	}
	if !strings.Contains(res.Next, "set aside") {
		t.Errorf("the step does not say it: %q", res.Next)
	}

	// Once filed, the place is still the connected model's.
	_, err := Receipt(c.repo.Root(), c.id, filepath.Join(c.repo.Root(), filepath.FromSlash(placed)), DefaultStages(), Options{})
	if rf, ok := AsRefusal(err); !ok || !strings.Contains(rf.Reason, "connected model's") {
		t.Fatalf("a hand-in of a filed place: %v", err)
	}
}

// killed takes one step that stops at the hook, as a killed one does.
func (c *connectedRun) killed(hook *func()) {
	c.t.Helper()
	old := *hook
	*hook = func() { panic("the step is killed") }
	defer func() { *hook = old }()
	stopped := false
	func() {
		defer func() { stopped = recover() != nil }()
		c.step()
	}()
	if !stopped {
		c.t.Fatal("the step did not reach the hook")
	}
}

// refusesTheHost puts a passing return where the connected place's verdict is
// expected and hands it in, which is refused.
func (c *connectedRun) refusesTheHost(mark string) string {
	c.t.Helper()
	v := c.place(RoleRuthless, 0)
	path := filepath.Join(c.repo.Root(), filepath.FromSlash(v.Return))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		c.t.Fatal(err)
	}
	head := c.round().HeadSHA
	body := "Reviewed head: " + head + "\n" + testReviewerModelLine + mark + "\n\n### Verdict\n\n**SHIP** " + head + "\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		c.t.Fatal(err)
	}
	_, err := Receipt(c.repo.Root(), c.id, path, DefaultStages(), Options{})
	if rf, ok := AsRefusal(err); !ok || !strings.Contains(rf.Reason, "connected model's") {
		c.t.Fatalf("the host's return was not refused plainly: %v", err)
	}
	return path
}

// TestAStepKilledBeforeJudgingFilesTheKeptReply: the reply is kept before it is
// judged, so a later step files it and asks nothing again; a file left where
// the verdict is expected neither counts nor is lost.
func TestAStepKilledBeforeJudgingFilesTheKeptReply(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	c.killed(&connectedAfterKeep)
	if v := c.place(RoleRuthless, 0); v.Verdict != "" || v.Connected.Status != ConnectedSent || v.Connected.Reply == "" {
		t.Fatalf("connected = %+v", v.Connected)
	}
	path := c.refusesTheHost("LEFT-BEHIND")
	res := c.step()
	v := c.place(RoleRuthless, 0)
	if v.Verdict != "SHIP" || v.Connected.Status != ConnectedFiled || strings.Contains(c.file(v.Return), "LEFT-BEHIND") {
		t.Fatalf("v = %+v %+v", v, v.Connected)
	}
	if !strings.Contains(c.record(), "set aside at") || !strings.Contains(res.Next, "set aside") {
		t.Fatalf("not said: %q\n%s", res.Next, c.record())
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("requests = %d, want the one the killed step sent", n)
	}
	c.wantNoKey()
}

// TestALostReplyIsHeld: a step killed with no reply kept leaves the request
// counted as sent; once no answer can still be coming it is held, and nothing
// is asked twice.
func TestALostReplyIsHeld(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	c.killed(&connectedAfterCall)
	v := c.place(RoleRuthless, 0)
	if v.Connected == nil || v.Connected.Status != ConnectedSent || v.Connected.Reply != "" {
		t.Fatalf("connected = %+v", v.Connected)
	}
	path := c.refusesTheHost("LEFT-BEHIND")
	res := c.step() // hands the host the other role
	v = c.place(RoleRuthless, 0)
	if v.Verdict != "" || v.Connected.Status != ConnectedSent {
		t.Fatalf("v = %+v %+v", v, v.Connected)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("the file still stands: %v", err)
	}
	if !strings.Contains(c.record(), "set aside at") || !strings.Contains(res.Next, "set aside") {
		t.Fatalf("not said: %q\n%s", res.Next, c.record())
	}
	// Past the longest a call lasts, no answer is coming.
	later := time.Now().Add(time.Hour)
	c.o.Now = func() time.Time { return later }
	c.step()
	if got := c.place(RoleRuthless, 0).Connected; got.Status != ConnectedHeld || !strings.Contains(got.Why, "billed") {
		t.Fatalf("connected = %+v", got)
	}
	c.refusesTheHost("WHILE-HELD")
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("requests = %d after it was held", n)
	}
}

// TestAChangedKeptReplyIsNotFiled: only what abcd wrote there is judged.
func TestAChangedKeptReplyIsNotFiled(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	c.in.verdict = "FIX FIRST"
	c.killed(&connectedAfterKeep)
	kept := c.place(RoleRuthless, 0).Connected.Reply
	changed := strings.Replace(c.file(kept), "FIX FIRST", "SHIP", 1)
	if err := os.WriteFile(filepath.Join(c.repo.Root(), filepath.FromSlash(kept)), []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	c.step()
	v := c.place(RoleRuthless, 0)
	if v.Verdict != "" || v.Connected.Status != ConnectedHeld || !strings.Contains(v.Connected.Why, "not what abcd wrote") {
		t.Fatalf("v = %+v %+v", v, v.Connected)
	}
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("requests = %d", n)
	}
}

// TestTheRequestCarriesTheResolutionNotesAndTheFixReports: what an earlier
// round was told and what the landing will record go with the request, and each
// round's place is sent once.
func TestTheRequestCarriesTheResolutionNotesAndTheFixReports(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	c.in.verdict = "FIX FIRST"
	c.in.body = func(head string) string {
		return "- built.txt:1 [minor] the line says nothing.\n\n### Verdict\n\n**FIX FIRST** " + head + "\n"
	}
	c.step()
	if v := c.place(RoleRuthless, 0); v.Verdict != "FIX FIRST" || v.Pass {
		t.Fatalf("v = %+v %+v", v, v.Connected)
	}
	aw := c.wantHandOut(RoleSecurity, 0)
	returnAt(t, c.repo, c.id, DefaultStages(), aw, reviewerReturn("APPROVE"))
	// The auditor, where the lane closes the spec, then the fix round.
	for range 3 {
		res := c.step()
		if res.Awaiting == nil {
			t.Fatalf("nothing handed out: %s", res.Next)
		}
		if res.Awaiting.Role == RoleImplementer {
			break
		}
		returnAt(t, c.repo, c.id, DefaultStages(), *res.Awaiting, "MET")
	}
	l := currentLane(t, c.repo, c.id)
	sha := laneCommit(t, c.repo, l, "fixed.txt")
	dir := filepath.Join(c.repo.Root(), filepath.FromSlash(RunRelDir), c.id, l.ID)
	fixDir := filepath.Join(c.repo.Root(), filepath.Dir(filepath.FromSlash(l.awaiting().Receipt)))
	rc := goodReceipt(t, c.id, l, dir, sha)
	rc.Report = "fix-report.md"
	if err := os.WriteFile(filepath.Join(dir, rc.Report), []byte("FIX-REPORT-TEXT: applied\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Receipt(c.repo.Root(), c.id, writeReceipt(t, fixDir, rc), DefaultStages(), Options{}); err != nil {
		t.Fatal(err)
	}
	editState(t, c.repo.Root(), c.id, func(doc map[string]any) {
		doc["lanes"].([]any)[0].(map[string]any)["resolves"] = []map[string]string{{"issue": "iss-2601010000000001",
			"commit": sha, "note": "RESOLUTION-NOTE-TEXT", "impact": "fix", "grounds": "it does"}}
	})
	c.in.body = nil
	c.in.verdict = "SHIP"
	c.step()
	got := c.in.requests()
	if len(got) != 2 {
		t.Fatalf("requests = %d, want one a round", len(got))
	}
	for _, want := range []string{"RESOLUTION-NOTE-TEXT", "What the landing will record as resolved", "round 1's fix report", "FIX-REPORT-TEXT", "lane: fixed.txt"} {
		if !strings.Contains(got[1], want) {
			t.Errorf("round 2's request lacks %q:\n%s", want, got[1])
		}
	}
	// The notes are the implementer's, so they stand between the markers, and
	// only abcd's sentence on how to judge them is an instruction.
	var req struct {
		System struct {
			Parts []struct{ Text string }
		} `json:"systemInstruction"`
		Contents []struct {
			Parts []struct{ Text string }
		}
	}
	if err := json.Unmarshal([]byte(got[1]), &req); err != nil {
		t.Fatal(err)
	}
	ins, in := req.System.Parts[0].Text, req.Contents[0].Parts[0].Text
	if strings.Contains(ins, "RESOLUTION-NOTE-TEXT") || !strings.Contains(ins, "a commit that does not fix its issue is a finding") {
		t.Errorf("the instructions hold the note, or lack abcd's sentence:\n%s", ins)
	}
	section := regexp.MustCompile(`(?s)=== [0-9a-f]+ CONTEXT: what the landing will record as resolved ===\n(.*?)\n=== [0-9a-f]+ END CONTEXT`).FindStringSubmatch(in)
	if section == nil || !strings.Contains(section[1], "RESOLUTION-NOTE-TEXT") {
		t.Errorf("the note does not stand between the markers:\n%s", in)
	}
}

// TestAConnectedPlaceIsStateVersion37: a file of an earlier version carrying
// one is not one its version wrote.
func TestAConnectedPlaceIsStateVersion37(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	c.step()
	stateAtVersion(t, c.repo.Root(), c.id, 36)
	_, err := ReadState(c.repo.Root(), c.id)
	if rf, ok := AsRefusal(err); !ok || !strings.Contains(rf.Reason, "`connected`") {
		t.Fatalf("a version-36 file carrying a connected place: %v", err)
	}
}

// TestTheOutputLimitNeverPassesTheModelsLargest: the request asks for 65536,
// or the model's largest listed output where that is less.
func TestTheOutputLimitNeverPassesTheModelsLargest(t *testing.T) {
	if got := outputWithin(&spendlimit.RateTable{}, "another"); got != 65536 {
		t.Errorf("a model the table leaves out is asked for %d", got)
	}
	for name, tc := range map[string]struct {
		listed int64
		want   int
	}{
		"a model listed with less": {8192, 8192},
		"a model listed with more": {1 << 20, 65536},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			table := madeUpPrices(t, 1)
			for i := range table.Rates {
				table.Rates[i].LargestOutput = tc.listed
			}
			c.step()
			got := c.in.requests()
			if len(got) != 1 {
				t.Fatalf("requests = %d", len(got))
			}
			var req struct {
				Config struct {
					MaxOutput int `json:"maxOutputTokens"`
				} `json:"generationConfig"`
			}
			if err := json.Unmarshal([]byte(got[0]), &req); err != nil {
				t.Fatal(err)
			}
			if req.Config.MaxOutput != tc.want {
				t.Fatalf("maxOutputTokens = %d, want %d", req.Config.MaxOutput, tc.want)
			}
		})
	}
}

// TestAnAnswerTheVerifierRefusesIsHeld: an answer whose verdict reads but that
// the loop's verifier refuses is held, and a file put where the verdict is
// expected while the request was out is still named.
func TestAnAnswerTheVerifierRefusesIsHeld(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	c.in.body = func(head string) string {
		return "Reviewed delta: all of it\n\n### Verdict\n\n**SHIP** " + head + "\n"
	}
	c.in.during = func(string) {
		path := filepath.Join(c.repo.Root(), filepath.FromSlash(c.place(RoleRuthless, 0).Return))
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o700), os.WriteFile(path, []byte("LEFT-BEHIND\n"), 0o600)); err != nil {
			t.Error(err)
		}
	}
	res := c.step()
	v := c.place(RoleRuthless, 0)
	if v.Verdict != "" || v.Connected.Status != ConnectedHeld || !strings.Contains(v.Connected.Why, "head it read") {
		t.Fatalf("v = %+v %+v", v, v.Connected)
	}
	if !strings.Contains(c.record(), "set aside at") || !strings.Contains(res.Next, "set aside") {
		t.Fatalf("the file is lost without a word: %q\n%s", res.Next, c.record())
	}
}

// TestFilesSentInPartOrMaskedAreNamed: the return and the run record name each
// file the reviewer was sent in part and each place text was masked, as `abcd
// land review` names them.
func TestFilesSentInPartOrMaskedAreNamed(t *testing.T) {
	long := func(changed string) string {
		var b strings.Builder
		for i := range 600 {
			if i == 300 {
				b.WriteString(changed + "\n")
				continue
			}
			fmt.Fprintf(&b, "line %d of a long generated file\n", i)
		}
		return b.String()
	}
	repo := briefRepo(t, agentsMarked)
	repo.Write(".gitattributes", "long.txt linguist-generated\n")
	repo.Write("long.txt", long("as it was"))
	repo.Commit("a long generated file")
	c := newConnectedRunOn(t, repo, `["top"]`, "code", "")
	secret := testsecret.SyntheticHex(2612280202, 64)
	l := currentLane(t, c.repo, c.id)
	sha := laneCommitAt(t, c.repo, l, "long.txt", long("as it is now"))
	sha = laneCommitAt(t, c.repo, l, "tried.txt", "I used sk-or-v1-"+secret+" to try it.\n")
	editState(t, c.repo.Root(), c.id, func(doc map[string]any) {
		doc["lanes"].([]any)[0].(map[string]any)["head_sha"] = sha
	})
	res := c.step()
	v := c.place(RoleRuthless, 0)
	if v.Verdict != "SHIP" {
		t.Fatalf("v = %+v %+v (%s)", v, v.Connected, res.Next)
	}
	ret := c.file(v.Return)
	for name, text := range map[string]string{"the return": ret, "the run record": c.record()} {
		if !strings.Contains(text, `Files sent to the reviewer in part: "long.txt"`) {
			t.Errorf("%s does not name the file sent in part:\n%s", name, text)
		}
		if !regexp.MustCompile(`by place: .*tried\.txt`).MatchString(text) {
			t.Errorf("%s does not name where text was masked:\n%s", name, text)
		}
		if strings.Contains(text, secret) {
			t.Errorf("%s holds the secret", name)
		}
	}
	if got := c.in.requests(); len(got) != 1 || strings.Contains(got[0], secret) {
		t.Fatalf("requests = %d, or the secret left", len(got))
	}
}
