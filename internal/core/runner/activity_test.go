package runner

// activity_test.go proves step 3 of spc-2611251805244246: the claude runner
// says what its agent last did as a kind from a closed list and a time, read
// as the stream arrives, and never carries a word the agent wrote.

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// activityStream is a recorded stream of the claude harness's events, written
// for this test: each line is paired with the kind it yields, "" for none.
var activityStream = []struct {
	line string
	want ActivityKind
}{
	{`{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model"}`, ""},
	{`{"type":"system","subtype":"thinking_tokens","estimated_tokens":50}`, ""},
	{`{"type":"assistant","message":{"id":"m1","content":[{"type":"thinking","thinking":"plan the change"}]}}`, ""},
	{`{"type":"assistant","message":{"id":"m1","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"go test ./..."}}]}}`, ActivityCommand},
	{`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]}}`, ""},
	{`{"type":"assistant","message":{"id":"m2","content":[{"type":"tool_use","id":"t2","name":"Read","input":{"file_path":"/repo/a.go"}}]}}`, ActivityRead},
	{`{"type":"assistant","message":{"id":"m3","content":[{"type":"tool_use","id":"t3","name":"Edit","input":{"file_path":"/repo/a.go"}}]}}`, ActivityEdit},
	{`{"type":"assistant","message":{"id":"m4","content":[{"type":"tool_use","id":"t4","name":"Write","input":{"file_path":"/repo/b.go"}}]}}`, ActivityEdit},
	{`{"type":"assistant","message":{"id":"m5","content":[{"type":"tool_use","id":"t5","name":"MultiEdit","input":{}}]}}`, ActivityEdit},
	{`{"type":"assistant","message":{"id":"m6","content":[{"type":"tool_use","id":"t6","name":"NotebookEdit","input":{}}]}}`, ActivityEdit},
	{`{"type":"assistant","message":{"id":"m7","content":[{"type":"tool_use","id":"t7","name":"Grep","input":{"pattern":"func"}}]}}`, ActivitySearch},
	{`{"type":"assistant","message":{"id":"m8","content":[{"type":"tool_use","id":"t8","name":"Glob","input":{"pattern":"**/*.go"}}]}}`, ActivitySearch},
	{`{"type":"assistant","message":{"id":"m9","content":[{"type":"tool_use","id":"t9","name":"WebSearch","input":{}}]}}`, ActivitySearch},
	{`{"type":"assistant","message":{"id":"m10","content":[{"type":"tool_use","id":"t10","name":"Task","input":{"prompt":"review"}}]}}`, ActivityAgent},
	{`{"type":"assistant","message":{"id":"m11","content":[{"type":"tool_use","id":"t11","name":"Agent","input":{}}]}}`, ActivityAgent},
	{`{"type":"assistant","message":{"id":"m12","content":[{"type":"tool_use","id":"t12","name":"TodoWrite","input":{}}]}}`, ActivityTool},
	{`{"type":"assistant","message":{"id":"m13","content":[{"type":"tool_use","id":"t13","name":"mcp__someserver__lookup","input":{}}]}}`, ActivityTool},
	{`{"type":"assistant","message":{"id":"m14","content":[{"type":"text","text":"The change is made."}]}}`, ActivityReply},
	{`{"type":"assistant","message":{"id":"m15","content":[{"type":"text","text":"   "}]}}`, ""},
	{`{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","rateLimitType":"five_hour"}}`, ""},
	{`{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"fake-session-1"}`, ""},
	{`not an event at all`, ""},
	{`{"type":"assistant","message":{"content":"a string, not blocks"}}`, ""},
}

// TestActivityKindOfEachRecordedEvent: each event that names a tool yields its
// kind from the closed list, a reply yields its kind, and every other event
// yields none.
func TestActivityKindOfEachRecordedEvent(t *testing.T) {
	for _, c := range activityStream {
		got, ok := claudeActivity([]byte(c.line))
		if ok != (c.want != "") || got != c.want {
			t.Errorf("claudeActivity(%s) = %q, %v; want %q", c.line, got, ok, c.want)
		}
	}
}

// TestActivityIsOnlyAKindAndATime: the value handed on has no field that could
// carry an argument, a path or text of the agent's.
func TestActivityIsOnlyAKindAndATime(t *testing.T) {
	typ := reflect.TypeFor[Activity]()
	var fields []string
	for i := range typ.NumField() {
		fields = append(fields, typ.Field(i).Name+" "+typ.Field(i).Type.String())
	}
	if want := []string{"At time.Time", "Kind runner.ActivityKind"}; !slices.Equal(fields, want) {
		t.Errorf("Activity's fields are %q, want %q", fields, want)
	}
}

// TestActivityCarriesNoWordOfTheAgent: a stream whose tool names, arguments
// and text carry control codes, a path or a secret-shaped string yields only
// words of the closed list, byte for byte.
func TestActivityCarriesNoWordOfTheAgent(t *testing.T) {
	secret := "sk-ant-api03-" + strings.Repeat("Q", 40)
	hostile := []string{
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash\u001b[2J\u001b[H","input":{"command":"cat /etc/passwd"}}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read; rm -rf /","input":{"file_path":"/home/someone/.ssh/id_ed25519"}}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"` + secret + `","input":{}}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Edit` + bidiOverride + `","input":{"file_path":"/repo/x"}}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"/usr/bin/env","input":{}}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"text","text":"\u001b]0;owned\u0007 ` + secret + ` /etc/shadow"}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"echo ` + secret + `\u001b[31m"}}]}}`,
	}
	rec := &activityRecorder{}
	tap := newActivityTap(rec.on, fixedClock(time.Unix(1_800_000_000, 0)))
	for _, line := range hostile {
		_, _ = tap.Write([]byte(line + "\n"))
	}
	tap.Close()
	got := rec.all()
	if len(got) != len(hostile) {
		t.Fatalf("got %d activities for %d events that name a tool or reply", len(got), len(hostile))
	}
	for _, a := range got {
		if !slices.Contains(ActivityKinds, a.Kind) {
			t.Errorf("kind %q is not a word of the closed list", a.Kind)
		}
		for _, b := range []byte(a.Kind) {
			if b < 0x20 || b > 0x7e {
				t.Errorf("kind %q carries byte %#x", a.Kind, b)
			}
		}
		for _, bad := range []string{"sk-ant", "/etc", "/home", ".ssh", "rm -rf", "owned", "env"} {
			if strings.Contains(string(a.Kind), bad) {
				t.Errorf("kind %q carries %q from the agent's stream", a.Kind, bad)
			}
		}
	}
	if got[0].Kind != ActivityTool || got[1].Kind != ActivityTool || got[6].Kind != ActivityCommand {
		t.Errorf("a tool name that is not exactly a known one must be an unknown tool: %+v", got)
	}
}

// TestActivityUnknownToolRanATool: a tool the list does not know is "ran a
// tool".
func TestActivityUnknownToolRanATool(t *testing.T) {
	got, ok := claudeActivity([]byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"FutureTool","input":{}}]}}`))
	if !ok || got != ActivityTool || string(got) != "ran a tool" {
		t.Errorf("an unknown tool gives %q, %v", got, ok)
	}
}

// TestActivityTapReadsTheStreamAsItArrives: the stream written in pieces that
// split lines and events at every odd place yields each activity once, in
// order, with the time it was read.
func TestActivityTapReadsTheStreamAsItArrives(t *testing.T) {
	var stream strings.Builder
	var want []ActivityKind
	for _, c := range activityStream {
		stream.WriteString(c.line + "\n")
		if c.want != "" {
			want = append(want, c.want)
		}
	}
	at := time.Date(2026, 12, 2, 20, 0, 0, 0, time.UTC)
	rec := &activityRecorder{}
	tap := newActivityTap(rec.on, fixedClock(at))
	raw := []byte(stream.String())
	for len(raw) > 0 {
		n := min(7, len(raw))
		if k, err := tap.Write(raw[:n]); k != n || err != nil {
			t.Fatalf("Write took %d of %d bytes: %v", k, n, err)
		}
		raw = raw[n:]
	}
	tap.Close()
	var kinds []ActivityKind
	for _, a := range rec.all() {
		kinds = append(kinds, a.Kind)
		if !a.At.Equal(at) {
			t.Errorf("activity %q is timed %v, want the time it was read, %v", a.Kind, a.At, at)
		}
	}
	if !slices.Equal(kinds, want) {
		t.Errorf("activities %q, want %q", kinds, want)
	}
}

// TestActivityTapSkipsALineTooLongToHold: a line past the bound yields
// nothing, and the next line is read as itself.
func TestActivityTapSkipsALineTooLongToHold(t *testing.T) {
	rec := &activityRecorder{}
	tap := newActivityTap(rec.on, time.Now)
	huge := `{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Write","input":{"content":"` +
		strings.Repeat("x", activityMaxLine) + `"}}]}}`
	_, _ = tap.Write([]byte(huge + "\n"))
	_, _ = tap.Write([]byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","input":{}}]}}` + "\n"))
	tap.Close()
	if got := rec.kinds(); !slices.Equal(got, []ActivityKind{ActivityRead}) {
		t.Errorf("activities %q, want only the read after the overlong line", got)
	}
}

// TestActivityBlockingCallbackDoesNotHoldTheRead: a callback that never
// returns holds neither a write of the stream nor the tap's close, and no
// call begins once Close has returned. The guards below are failure limits
// only; nothing waits on the wall clock to pass.
func TestActivityBlockingCallbackDoesNotHoldTheRead(t *testing.T) {
	release := make(chan struct{})
	entered := make(chan struct{}, 1)
	var calls atomic.Int32
	tap := newActivityTap(func(Activity) {
		calls.Add(1)
		select {
		case entered <- struct{}{}:
		default:
		}
		<-release
	}, time.Now)
	line := []byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{}}]}}` + "\n")
	wrote := make(chan struct{})
	go func() {
		defer close(wrote)
		for range 10 * activityQueue {
			_, _ = tap.Write(line)
		}
	}()
	within(t, wrote, "writing the stream waited on a callback that blocks")
	within(t, entered, "the callback was never called")
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		tap.Close()
	}()
	within(t, closed, "Close waited on a callback that blocks")
	// Close returned with the callback still blocked; once it returns, the
	// deliverer ends without beginning another call.
	close(release)
	within(t, tap.done, "the deliverer did not end once the blocked call returned")
	if n := calls.Load(); n != 1 {
		t.Errorf("the callback was called %d times; no call may begin once Close has returned", n)
	}
	// One was handed on; every other was counted, dropped as it overflowed
	// the queue or abandoned with the queue at Close. Where the split falls
	// depends on when the deliverer took the first.
	got := tap.loss()
	if writes := 10 * activityQueue; got.Panicked != 0 || got.Overflowed+got.Abandoned != writes-1 ||
		got.Abandoned < activityQueue-1 {
		t.Errorf("loss %+v, want the other %d activities counted as dropped", got, writes-1)
	}
}

// TestActivitySlowCallbackStillGetsEveryQueuedActivity: a callback slow on
// every call, but never stuck, is handed every activity that waited, though
// handing them all takes longer than activityDrain in total. A Close with one
// timer for the whole drain dropped the tail here.
func TestActivitySlowCallbackStillGetsEveryQueuedActivity(t *testing.T) {
	const each = 30 * time.Millisecond
	if activityQueue*each <= activityDrain {
		t.Fatalf("the test needs the whole drain (%v) to outlast activityDrain (%v)", activityQueue*each, activityDrain)
	}
	rec := &activityRecorder{}
	tap := newActivityTap(func(a Activity) {
		time.Sleep(each)
		rec.on(a)
	}, time.Now)
	line := []byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","input":{}}]}}` + "\n")
	for range activityQueue {
		_, _ = tap.Write(line)
	}
	tap.Close()
	if got := len(rec.all()); got != activityQueue {
		t.Errorf("the slow callback was handed %d of %d activities", got, activityQueue)
	}
	if loss := tap.loss(); loss != (ActivityLoss{}) {
		t.Errorf("loss %+v for a callback that was slow but never stuck", loss)
	}
}

// TestActivityCallbackPanicIsRecovered: a panic in the callback costs only the
// activity it was handed; the process lives and the later ones arrive.
func TestActivityCallbackPanicIsRecovered(t *testing.T) {
	rec := &activityRecorder{}
	first := true // touched only by the tap's deliverer, one call at a time
	tap := newActivityTap(func(a Activity) {
		if first {
			first = false
			panic("a bug in the consumer")
		}
		rec.on(a)
	}, time.Now)
	for _, name := range []string{"Bash", "Read", "Edit"} {
		_, _ = tap.Write([]byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"` + name + `","input":{}}]}}` + "\n"))
	}
	tap.Close()
	if got := rec.kinds(); !slices.Equal(got, []ActivityKind{ActivityRead, ActivityEdit}) {
		t.Errorf("after a panic on the first, got %q, want the read and the edit", got)
	}
	if loss := tap.loss(); loss != (ActivityLoss{Panicked: 1}) {
		t.Errorf("loss %+v, want the one panic counted", loss)
	}
}

// TestActivityNilCallbackIsNoTap: a request with no OnActivity gets no tap, so
// the launch reads its stream as it always has.
func TestActivityNilCallbackIsNoTap(t *testing.T) {
	if tap := newActivityTap(nil, time.Now); tap != nil {
		t.Errorf("a nil callback made a tap")
	}
	var tap *activityTap
	tap.Close() // a nil tap's close is a no-op
}

// TestActivityReachesOnActivityFromAClaudeRun: a claude launch whose request
// names OnActivity hands it each activity of the stream its harness writes,
// and the answer and transcript are what they are without it.
func TestActivityReachesOnActivityFromAClaudeRun(t *testing.T) {
	f := newFake(t, "stream", Claude)
	var stream strings.Builder
	var want []ActivityKind
	for _, c := range activityStream {
		if !strings.HasPrefix(c.line, "{") || strings.Contains(c.line, `"content":"a string`) {
			continue // the run's parse refuses a line that is no event
		}
		stream.WriteString(c.line + "\n")
		if c.want != "" {
			want = append(want, c.want)
		}
	}
	p := filepath.Join(t.TempDir(), "stream.jsonl")
	if err := os.WriteFile(p, []byte(stream.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeStreamEnv, p)
	rec := &activityRecorder{}
	req := f.request("implementer")
	req.OnActivity = rec.on
	lost := ActivityLoss{Panicked: -1} // overwritten as Run returns
	req.ActivityLost = &lost
	ans, transcript, err := unfencedClaude("").Run(context.Background(), req)
	if lost != (ActivityLoss{}) {
		t.Errorf("ActivityLost %+v, want it written with nothing lost", lost)
	}
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if ans.Text != "done" || string(transcript) != stream.String() {
		t.Errorf("answer %+v or transcript changed under OnActivity", ans)
	}
	// Run's close waited for the deliverer, which a callback that returns
	// never makes give up, so every activity is in before Run returned.
	if got := rec.kinds(); !slices.Equal(got, want) {
		t.Errorf("OnActivity got %q, want %q", got, want)
	}
}

// bidiOverride is the right-to-left override, built from its code point so no
// literal one sits in this source.
var bidiOverride = string(rune(0x202e))

// activityRecorder keeps the activities a tap hands on, under a lock, for a
// test to read from its own goroutine.
type activityRecorder struct {
	mu  sync.Mutex
	got []Activity
}

func (r *activityRecorder) on(a Activity) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.got = append(r.got, a)
}

func (r *activityRecorder) all() []Activity {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.got)
}

func (r *activityRecorder) kinds() []ActivityKind {
	var k []ActivityKind
	for _, a := range r.all() {
		k = append(k, a.Kind)
	}
	return k
}

// within fails the test when ch has not closed or sent within a generous
// limit: a failure guard, never a wait the test relies on.
func within(t *testing.T, ch <-chan struct{}, failure string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(30 * time.Second):
		t.Fatal(failure)
	}
}

// fixedClock is a clock that always reads at.
func fixedClock(at time.Time) func() time.Time { return func() time.Time { return at } }
