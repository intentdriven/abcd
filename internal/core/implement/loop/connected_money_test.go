package loop

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
)

// madeUpOutputCost is what the 65536 tokens of answer a request states cost at
// the made-up output price, in micro-dollars.
const madeUpOutputCost = 65536 * 10

// madeUpAnswerCost is what the stand-in's usual answer costs: 40 tokens in at
// the made-up input price and 10 out.
const madeUpAnswerCost = 40*2 + 10*10

// madeUpPrices prices connected reviews, for this test, from made-up prices read
// daysOld days ago.
func madeUpPrices(t *testing.T, daysOld int) *spendlimit.RateTable {
	t.Helper()
	return madeUpPricesRead(t, time.Now().AddDate(0, 0, -daysOld))
}

// madeUpPricesRead is madeUpPrices read on the day of when, for a run whose
// clock is its own.
func madeUpPricesRead(t *testing.T, when time.Time) *spendlimit.RateTable {
	t.Helper()
	day := when.UTC().Format(time.DateOnly)
	pages := map[string]string{"pricing": "https://cloud.google.com/made-up/pricing"}
	var entries []any
	for _, model := range []string{"gemini-2.5-flash", "gemini-2.5-pro"} {
		pages[model] = "https://docs.cloud.google.com/made-up/" + model
		entries = append(entries, map[string]any{"model": model, "kind": "fixed",
			"prices":       map[string]string{"input": "2.00", "cached_input": "0.20", "output": "10.00"},
			"input_window": 1000000, "largest_output": 100000, "thinking": false,
			"by_location": map[string]any{"several": false},
			"read":        map[string]string{"pricing": day, model: day}})
	}
	raw, err := json.Marshal(map[string]any{"schema_version": 1, "about": "made up for a test", "pages": pages, "entries": entries})
	if err != nil {
		t.Fatal(err)
	}
	table, err := spendlimit.ParseRates(raw)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(PriceConnectedForTest(table))
	return table
}

// connectedMoneyConfig writes the test home's configuration: a Vertex block at
// base, with its key member and its spending entry as given, "" for none.
func connectedMoneyConfig(t *testing.T, reviewers, base, key, spending string) {
	t.Helper()
	review := ""
	if reviewers != "" {
		review = `"review":{"reviewers":` + reviewers + `},`
	}
	if spending != "" {
		spending = `,"spending":{"work-gemini":` + spending + `}`
	}
	machineConfig(t, `{`+review+`"oracle":{"api":{"work-gemini":{"api":"vertex","base_url":"`+base+
		`/v1/projects/my-proj/locations/global",`+key+`"models":["gemini-2.5-flash","gemini-2.5-pro"]}}}`+spending+`}`)
}

const (
	connectedKeyMember = `"key":"work-gemini",`
	connectedSpending  = `{"weekly_limit_usd":100}`
)

// ledgerLine is what a test reads of one line of a spending ledger.
type ledgerLine struct {
	MicroUSD int64 `json:"micro_usd"`
	Open     bool  `json:"open"`
	Gated    bool  `json:"gated"`
	Released bool  `json:"released"`
}

func (c *connectedRun) ledgerFile() string {
	return filepath.Join(abcdhome.Path(c.home), "spend", "work-gemini.jsonl")
}

// ledger is the block's ledger as it stands; none yet is no line.
func (c *connectedRun) ledger() []ledgerLine {
	c.t.Helper()
	raw, err := os.ReadFile(c.ledgerFile())
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		c.t.Error(err)
		return nil
	}
	var out []ledgerLine
	for _, text := range bytes.Split(bytes.TrimSpace(raw), []byte("\n")) {
		if len(text) == 0 {
			continue
		}
		var line ledgerLine
		if err := json.Unmarshal(text, &line); err != nil {
			c.t.Errorf("ledger line %q: %v", text, err)
		}
		out = append(out, line)
	}
	return out
}

// charged is what the ledger's lines come to and how many are still open: a sum
// settled at nothing may leave no line.
func charged(lines []ledgerLine) (micro int64, open int) {
	for _, l := range lines {
		micro += l.MicroUSD
		if l.Open {
			open++
		}
	}
	return micro, open
}

func (c *connectedRun) spendLedger() *spendlimit.Ledger {
	l := &spendlimit.Ledger{Roots: c.route.Roots}
	l.UseTable(madeUpPrices(c.t, 1))
	return l
}

// ownerGone rewrites the ledger's open entries as a process that no longer runs
// left them.
func (c *connectedRun) ownerGone() {
	c.t.Helper()
	raw, err := os.ReadFile(c.ledgerFile())
	if err != nil {
		c.t.Fatal(err)
	}
	mine := []byte(`"pid":` + strconv.Itoa(os.Getpid()))
	if !bytes.Contains(raw, mine) {
		c.t.Fatalf("no entry of this process: %s", raw)
	}
	if err := os.WriteFile(c.ledgerFile(), bytes.ReplaceAll(raw, mine, []byte(`"pid":2147483000`)), 0o600); err != nil {
		c.t.Fatal(err)
	}
}

// sentSize is the bytes of the instructions and the input a request carried.
func sentSize(t *testing.T, body string) int64 {
	t.Helper()
	type turn struct {
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	}
	var req struct {
		System   turn   `json:"systemInstruction"`
		Contents []turn `json:"contents"`
	}
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		t.Fatal(err)
	}
	var n int64
	for _, tn := range append(req.Contents, req.System) {
		for _, p := range tn.Parts {
			n += int64(len(p.Text))
		}
	}
	return n
}

// TestARequestLeavesOnlyAfterItsWorstCostIsSetAside: while the request is out,
// its worst cost stands open on the ledger, reckoned from the request as sent
// and the answer limit it states; once it ends the sum is settled, and the
// record says the cost as abcd's estimate.
func TestARequestLeavesOnlyAfterItsWorstCostIsSetAside(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	var out []ledgerLine
	c.in.during = func(string) { out = c.ledger() }
	c.step()
	if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" {
		t.Fatalf("v = %+v %+v", v, v.Connected)
	}
	got := c.in.requests()
	if len(got) != 1 {
		t.Fatalf("requests = %d", len(got))
	}
	want := ledgerLine{MicroUSD: 2*sentSize(t, got[0]) + madeUpOutputCost, Open: true, Gated: true, Released: true}
	if len(out) != 1 || out[0] != want {
		t.Fatalf("on the ledger while the request was out: %+v, want %+v", out, want)
	}
	after := c.ledger()
	if len(after) != 1 || after[0] != (ledgerLine{MicroUSD: madeUpAnswerCost, Gated: true}) {
		t.Fatalf("settled: %+v", after)
	}
	if !strings.Contains(c.record(), "cost $0.00018 (abcd's estimate)") {
		t.Fatalf("the record lacks the cost:\n%s", c.record())
	}
	files, err := os.ReadDir(filepath.Dir(c.ledgerFile()))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(filepath.Join(filepath.Dir(c.ledgerFile()), f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(raw, []byte(connectedKey)) {
			t.Fatalf("%s holds the key", f.Name())
		}
	}
}

// TestWhatTheSpendingGateRefusesSendsNothingAndWaits: every refusal of the
// ledger leaves the place the connected model's, holds no money and says why,
// and the next step sends once the cause is gone.
func TestWhatTheSpendingGateRefusesSendsNothingAndWaits(t *testing.T) {
	figures := func(spending string) func(*connectedRun) func() {
		return func(c *connectedRun) func() {
			connectedMoneyConfig(c.t, `["top"]`, c.in.srv.URL, connectedKeyMember, spending)
			return func() {
				connectedMoneyConfig(c.t, `["top"]`, c.in.srv.URL, connectedKeyMember, connectedSpending)
			}
		}
	}
	// spent is a week's figure of one dollar with usd of it recorded already.
	spent := func(usd float64) func(*connectedRun) func() {
		return func(c *connectedRun) func() {
			fix := figures(`{"weekly_limit_usd":1}`)(c)
			if err := c.spendLedger().Record("work-gemini", usd); err != nil {
				c.t.Fatal(err)
			}
			return fix
		}
	}
	for name, tc := range map[string]struct {
		cause func(c *connectedRun) (fix func())
		why   []string
		not   string
	}{
		"no weekly figure": {cause: figures(""), why: []string{"weekly"}},
		"a week's figure below the sum": {cause: figures(`{"weekly_limit_usd":0.5}`),
			why: []string{"weekly limit of $0.50", "is smaller than", "no week lets it through"}},
		"a day's figure below the sum": {cause: figures(`{"weekly_limit_usd":100,"daily_limit_usd":0.5}`),
			why: []string{"daily limit of $0.50", "is smaller than", "no day lets it through"}},
		"a figure reached":       {cause: spent(1), why: []string{"week"}, not: "is smaller than"},
		"more than what is left": {cause: spent(0.5), why: []string{"week"}, not: "is smaller than"},
		"held by a call still open": {cause: func(c *connectedRun) func() {
			fix := figures(`{"weekly_limit_usd":1}`)(c)
			if _, err := c.spendLedger().ReserveCall(spendlimit.Call{Block: "work-gemini", Key: machineload.NewSecret(connectedKey),
				CeilingMicro: 500_000, Longest: time.Minute}); err != nil {
				c.t.Fatal(err)
			}
			return fix
		}, why: []string{"open"}, not: "is smaller than"},
		"a model with no price": {cause: func(c *connectedRun) func() {
			table := madeUpPrices(c.t, 1)
			all := table.Rates
			table.Rates = all[1:]
			return func() { table.Rates = all }
		}, why: []string{"priced"}},
		"a price too old": {cause: func(c *connectedRun) func() {
			madeUpPrices(c.t, 200)
			return func() { madeUpPrices(c.t, 1) }
		}, why: []string{"trusted for"}},
		"a ledger that cannot be read": {cause: func(c *connectedRun) func() {
			if err := os.MkdirAll(filepath.Dir(c.ledgerFile()), 0o700); err != nil {
				c.t.Fatal(err)
			}
			if err := os.WriteFile(c.ledgerFile(), []byte("not a line\n"), 0o600); err != nil {
				c.t.Fatal(err)
			}
			return func() {
				if err := os.Remove(c.ledgerFile()); err != nil {
					c.t.Fatal(err)
				}
			}
		}, why: []string{"not an entry"}},
		"a block with no key": {cause: func(c *connectedRun) func() {
			connectedMoneyConfig(c.t, `["top"]`, c.in.srv.URL, "", connectedSpending)
			return func() {
				connectedMoneyConfig(c.t, `["top"]`, c.in.srv.URL, connectedKeyMember, connectedSpending)
			}
		}, why: []string{"names no key"}},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			fix := tc.cause(c)
			before, _ := os.ReadFile(c.ledgerFile())
			res := c.step()
			v := c.place(RoleRuthless, 0)
			if v.Verdict != "" || v.Connected == nil || v.Connected.Status != ConnectedWaiting {
				t.Fatalf("the review waits: %+v (%s)", v.Connected, res.Next)
			}
			for _, want := range tc.why {
				if !strings.Contains(v.Connected.Why, want) || !strings.Contains(res.Next, want) {
					t.Errorf("the wait does not say %q: %q / %q", want, v.Connected.Why, res.Next)
				}
			}
			if tc.not != "" && strings.Contains(v.Connected.Why, tc.not) {
				t.Errorf("a figure that has room for the sum is called too low: %q", v.Connected.Why)
			}
			if n := len(c.in.requests()); n != 0 {
				t.Fatalf("requests = %d while the cause stood", n)
			}
			if after, _ := os.ReadFile(c.ledgerFile()); !bytes.Equal(before, after) {
				t.Fatalf("the ledger was written: %q -> %q", before, after)
			}
			c.wantNoKey()
			fix()
			c.step()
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

// refuseWith answers the stand-in's request with code and body.
func refuseWith(code int, body string) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = io.WriteString(w, body)
	}
}

// TestEachEndingIsChargedAsTheLedgerSays: nothing for a whole refusal that
// reports no counts, the answer's own counts where it arrived whole from the
// model asked, and the whole sum for every ending that cannot show what it cost.
func TestEachEndingIsChargedAsTheLedgerSays(t *testing.T) {
	const (
		nothing = iota
		counted
		whole
	)
	for name, tc := range map[string]struct {
		set    func(in *connectedStandIn)
		charge int
	}{
		"a whole refusal": {func(in *connectedStandIn) { in.fail = refuseWith(500, `{"error":{"message":"boom"}}`) }, nothing},
		"a key refused":   {func(in *connectedStandIn) { in.fail = refuseWith(401, `{"error":{"message":"no"}}`) }, nothing},
		"a refusal with counts": {func(in *connectedStandIn) {
			in.fail = refuseWith(500, `{"error":{"message":"boom"},"usageMetadata":{"promptTokenCount":3}}`)
		}, whole},
		"a refusal too long to read": {func(in *connectedStandIn) { in.fail = refuseWith(500, strings.Repeat("x", 1<<20)) }, whole},
		"a dropped call": {func(in *connectedStandIn) {
			in.fail = func(w http.ResponseWriter) {
				if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
					conn.Close()
				}
			}
		}, whole},
		"a redirect": {func(in *connectedStandIn) {
			in.fail = func(w http.ResponseWriter) {
				w.Header().Set("Location", "/elsewhere")
				w.WriteHeader(http.StatusFound)
			}
		}, whole},
		"another model":        {func(in *connectedStandIn) { in.model = "gemini-9-other" }, whole},
		"no model named":       {func(in *connectedStandIn) { in.model = "" }, whole},
		"no counts":            {func(in *connectedStandIn) { in.noUsage = true }, whole},
		"an empty answer":      {func(in *connectedStandIn) { in.body = func(string) string { return "" } }, counted},
		"a cut-off answer":     {func(in *connectedStandIn) { in.finish = "MAX_TOKENS" }, counted},
		"an answer, no ruling": {func(in *connectedStandIn) { in.body = func(string) string { return "I could not say." } }, counted},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			tc.set(c.in)
			c.step()
			got := c.in.requests()
			if len(got) != 1 {
				t.Fatalf("requests = %d", len(got))
			}
			ceiling := 2*sentSize(t, got[0]) + madeUpOutputCost
			micro := map[int]int64{nothing: 0, counted: madeUpAnswerCost, whole: ceiling}[tc.charge]
			said := map[int]string{nothing: "nothing charged", counted: "cost $0.00018 (abcd's estimate)",
				whole: "cost not known, so the whole " + spendlimit.USD(ceiling) + " set aside is charged"}[tc.charge]
			lines := c.ledger()
			if got, open := charged(lines); got != micro || open != 0 || len(lines) > 1 {
				t.Fatalf("ledger = %+v, want %d settled", lines, micro)
			}
			// An answer that counted no tokens is still a review, so it is
			// filed; every other ending here holds the place.
			wantStatus := ConnectedHeld
			if c.in.noUsage {
				wantStatus = ConnectedFiled
			}
			if v := c.place(RoleRuthless, 0); v.Connected.Status != wantStatus {
				t.Fatalf("connected = %+v", v.Connected)
			}
			if !strings.Contains(c.record(), said) {
				t.Fatalf("the record does not say %q:\n%s", said, c.record())
			}
		})
	}
}

// TestAStepCutShortLeavesNoSumForEver: killed before the request leaves, the
// ledger charges nothing once the process is gone; killed after, the whole sum;
// killed after the sum was settled, it is charged once.
func TestAStepCutShortLeavesNoSumForEver(t *testing.T) {
	t.Run("before the request", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		c.killed(&connectedAfterSetAside)
		if got := c.ledger(); len(got) != 1 || !got[0].Open || got[0].Released {
			t.Fatalf("ledger = %+v", got)
		}
		if n := len(c.in.requests()); n != 0 {
			t.Fatalf("requests = %d", n)
		}
		c.ownerGone()
		if spent, err := c.spendLedger().Spent("work-gemini"); err != nil || spent != 0 {
			t.Fatalf("spent = %d, %v", spent, err)
		}
		c.step()
		if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" {
			t.Fatalf("v = %+v %+v", v, v.Connected)
		}
		if got, open := charged(c.ledger()); got != madeUpAnswerCost || open != 0 {
			t.Fatalf("ledger = %+v", c.ledger())
		}
	})
	t.Run("with the request out", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		c.killed(&connectedAfterCall)
		got := c.in.requests()
		if len(got) != 1 {
			t.Fatalf("requests = %d", len(got))
		}
		ceiling := 2*sentSize(t, got[0]) + madeUpOutputCost
		if lines := c.ledger(); len(lines) != 1 || !lines[0].Open || !lines[0].Released || lines[0].MicroUSD != ceiling {
			t.Fatalf("ledger = %+v", lines)
		}
		c.ownerGone()
		later := time.Now().Add(time.Hour)
		c.o.Now = func() time.Time { return later }
		c.step()
		c.step()
		if held := c.place(RoleRuthless, 0).Connected; held.Status != ConnectedHeld {
			t.Fatalf("connected = %+v", held)
		}
		if spent, err := c.spendLedger().Spent("work-gemini"); err != nil || spent != ceiling {
			t.Fatalf("spent = %d, %v; want the whole %d once", spent, err, ceiling)
		}
		if n := len(c.in.requests()); n != 1 {
			t.Fatalf("requests = %d", n)
		}
	})
	t.Run("after the sum is settled", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		c.killed(&connectedAfterKeep)
		c.step()
		if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" {
			t.Fatalf("v = %+v %+v", v, v.Connected)
		}
		if lines := c.ledger(); len(lines) != 1 || lines[0].Open || lines[0].MicroUSD != madeUpAnswerCost {
			t.Fatalf("ledger = %+v", lines)
		}
		if !strings.Contains(c.record(), "cost $0.00018 (abcd's estimate)") {
			t.Fatalf("the record lacks the cost:\n%s", c.record())
		}
	})
}

// TestASumHeldForARequestThatDoesNotLeaveIsGivenBack: where another step took
// the place first, or the sum cannot be marked as leaving, nothing is sent.
func TestASumHeldForARequestThatDoesNotLeaveIsGivenBack(t *testing.T) {
	t.Run("another step sent it", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		old := connectedAfterSetAside
		t.Cleanup(func() { connectedAfterSetAside = old })
		connectedAfterSetAside = func() {
			connectedAfterSetAside = old
			c.step()
		}
		c.step()
		if n := len(c.in.requests()); n != 1 {
			t.Fatalf("requests = %d", n)
		}
		if got, open := charged(c.ledger()); got != madeUpAnswerCost || open != 0 {
			t.Fatalf("ledger = %+v", c.ledger())
		}
	})
	t.Run("it cannot be marked", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		old := connectedAfterSetAside
		t.Cleanup(func() { connectedAfterSetAside = old })
		connectedAfterSetAside = func() {
			connectedAfterSetAside = old
			if err := os.WriteFile(c.ledgerFile(), []byte("not a line\n"), 0o600); err != nil {
				t.Error(err)
			}
		}
		c.step()
		v := c.place(RoleRuthless, 0)
		if v.Connected.Status != ConnectedWaiting || !strings.Contains(v.Connected.Why, "not an entry") {
			t.Fatalf("connected = %+v", v.Connected)
		}
		if n := len(c.in.requests()); n != 0 {
			t.Fatalf("requests = %d", n)
		}
	})
}

// TestOnlyTheModelAskedOrAVersionOfItIsPricedAsIt: another name may have another
// price, so only a dated or numbered version of the model asked is priced at it.
func TestOnlyTheModelAskedOrAVersionOfItIsPricedAsIt(t *testing.T) {
	const asked = "gemini-2.5-flash"
	for reported, want := range map[string]bool{
		asked: true, asked + "-001": true, asked + "@002": true, asked + "-05-20": true,
		asked + "-09-2025": true, asked + "-2025-09": true, asked + "-2025-09-25": true,
		asked + "-preview-05-20": false, asked + "-exp": false, asked + "-lite": false, asked + "-8b": false,
		asked + "1": false, "gemini-2.5-pro": false, "": false,
	} {
		if got := pricedAs(asked, reported); got != want {
			t.Errorf("pricedAs(%q, %q) = %v, want %v", asked, reported, got, want)
		}
	}
}
