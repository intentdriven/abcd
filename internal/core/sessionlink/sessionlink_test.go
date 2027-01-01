package sessionlink

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

const (
	testSession = "2612300000001234"
	testBranch  = "session-2612300000001234-1"
	pushRequest = `{"kind":"push","branch":"session-2612300000001234-1"}`
)

// link is a server over a throwaway home.
func link(t *testing.T, ceiling int) *Server {
	t.Helper()
	s, err := create(t.TempDir(), testSession, ceiling)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func connect(t *testing.T, s *Server) *Client {
	t.Helper()
	c, err := dial(s.Dir())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

// plant writes a request file as a hostile session would, with no client.
func plant(t *testing.T, s *Server, name, content string) string {
	t.Helper()
	p := filepath.Join(s.RequestsDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

type handled struct{ got []Request }

func (h *handled) handle(r Request) Reply {
	h.got = append(h.got, r)
	return Reply{Outcome: Done, Message: "first " + string(r.Kind)}
}

func serve(t *testing.T, s *Server, h *handled) Turn {
	t.Helper()
	turn, err := s.ServeNext(h.handle)
	if err != nil {
		t.Fatalf("ServeNext: %v", err)
	}
	return turn
}

func storedReply(t *testing.T, s *Server, name string) Reply {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(s.Dir(), "replies", name))
	if err != nil {
		t.Fatal(err)
	}
	var r Reply
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatalf("reply %s: %v", name, err)
	}
	return r
}

// refused serves once and demands that number 1 was refused without the
// handler hearing of it.
func refused(t *testing.T, s *Server, want string) {
	t.Helper()
	h := &handled{}
	done := make(chan struct{})
	var turn Turn
	var err error
	go func() { defer close(done); turn, err = s.ServeNext(h.handle) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("serving blocked")
	}
	if err != nil {
		t.Fatalf("ServeNext: %v", err)
	}
	if len(h.got) != 0 {
		t.Fatalf("the handler was given %+v", h.got)
	}
	if turn.Number != 1 || turn.Refusal == nil {
		t.Fatalf("turn = %+v, want number 1 refused", turn)
	}
	r := storedReply(t, s, "1.json")
	if r.Outcome != Refused || r.Number != 1 || !strings.Contains(r.Message, want) {
		t.Fatalf("reply = %+v, want a refusal saying %q", r, want)
	}
}

// Step 6: a linked file is refused and nothing is read through it.
func TestALinkedRequestIsRefused(t *testing.T) {
	outside := func(t *testing.T) string {
		p := filepath.Join(t.TempDir(), "victim")
		if err := os.WriteFile(p, []byte(pushRequest), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	t.Run("symlink", func(t *testing.T) {
		s := link(t, 3)
		if err := os.Symlink(outside(t), filepath.Join(s.RequestsDir(), "1.json")); err != nil {
			t.Fatal(err)
		}
		refused(t, s, "ordinary file")
	})
	t.Run("second link", func(t *testing.T) {
		s := link(t, 3)
		if err := os.Link(outside(t), filepath.Join(s.RequestsDir(), "1.json")); err != nil {
			t.Fatal(err)
		}
		refused(t, s, "second link")
	})
}

// Step 6: a special file is refused, and a pipe does not block the read.
func TestASpecialFileIsRefused(t *testing.T) {
	t.Run("pipe", func(t *testing.T) {
		s := link(t, 3)
		if err := syscall.Mkfifo(filepath.Join(s.RequestsDir(), "1.json"), 0o600); err != nil {
			t.Fatal(err)
		}
		refused(t, s, "ordinary file")
	})
	t.Run("folder", func(t *testing.T) {
		s := link(t, 3)
		if err := os.Mkdir(filepath.Join(s.RequestsDir(), "1.json"), 0o700); err != nil {
			t.Fatal(err)
		}
		refused(t, s, "ordinary file")
	})
	t.Run("pipe swapped in after the judging", func(t *testing.T) {
		s := link(t, 3)
		p := plant(t, s, "1.json", pushRequest)
		vettedHook = func(string) {
			os.Remove(p)
			if err := syscall.Mkfifo(p, 0o600); err != nil {
				t.Error(err)
			}
		}
		t.Cleanup(func() { vettedHook = nil })
		// Refused as changed or as no ordinary file: a filesystem may give the
		// pipe the number the removed file had.
		refused(t, s, "not a request")
	})
}

// Step 6: an oversized file is refused.
func TestAnOversizedRequestIsRefused(t *testing.T) {
	s := link(t, 3)
	plant(t, s, "1.json", pushRequest+strings.Repeat(" ", MaxRequestBytes))
	refused(t, s, "too large")
}

// Step 6: a file that changes or is replaced while it is read is refused.
func TestARequestThatChangesWhileReadIsRefused(t *testing.T) {
	for name, act := range map[string]func(t *testing.T, p string){
		"grown in place": func(t *testing.T, p string) {
			f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			f.WriteString("   ")
		},
		"replaced": func(t *testing.T, p string) {
			other := p + ".other"
			if err := os.WriteFile(other, []byte(pushRequest), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(other, p); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := link(t, 3)
			p := plant(t, s, "1.json", pushRequest)
			readHook = func(string) { act(t, p) }
			t.Cleanup(func() { readHook = nil })
			refused(t, s, "changed")
		})
	}
}

// Step 6: a half-written file is refused once it stands under a number, and is
// left alone, costing no number, while it is still being written.
func TestAHalfWrittenRequest(t *testing.T) {
	t.Run("moved into place broken", func(t *testing.T) {
		for _, content := range []string{"", pushRequest[:20], pushRequest + "{}", "null", "[]", "\xff"} {
			s := link(t, 3)
			plant(t, s, "1.json", content)
			refused(t, s, "not a request")
		}
	})
	t.Run("still being written", func(t *testing.T) {
		s := link(t, 3)
		p := plant(t, s, ".abcd-tmp-0123456789abcdef", pushRequest[:20])
		h := &handled{}
		if turn := serve(t, s, h); turn.Number != 0 || len(turn.Strays) != 0 {
			t.Fatalf("turn = %+v, want nothing", turn)
		}
		if err := os.WriteFile(p, []byte(pushRequest), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(p, filepath.Join(s.RequestsDir(), "1.json")); err != nil {
			t.Fatal(err)
		}
		if turn := serve(t, s, h); turn.Number != 1 || turn.Refusal != nil || len(h.got) != 1 {
			t.Fatalf("turn = %+v, handled %+v", turn, h.got)
		}
	})
}

// Step 6: an oddly named file is refused and never opened.
func TestAnOddlyNamedFileIsNeverRead(t *testing.T) {
	s := link(t, 3)
	odd := []string{"01.json", "+1.json", "0.json", "-1.json", "1.json.bak", "1.JSON", "１.json", "1", "x\x1b[2J", "99999999999999999999.json"}
	for _, name := range odd {
		if name == "1.JSON" {
			continue
		}
		plant(t, s, name, pushRequest)
	}
	h := &handled{}
	turn := serve(t, s, h)
	if turn.Number != 0 || len(h.got) != 0 {
		t.Fatalf("turn = %+v, handled %+v", turn, h.got)
	}
	if len(turn.Strays) != len(odd)-1 {
		t.Fatalf("strays = %q", turn.Strays)
	}
	for _, name := range turn.Strays {
		if strings.ContainsFunc(name, func(r rune) bool { return r < 0x20 || r > 0x7e }) {
			t.Fatalf("a stray name is shown raw: %q", name)
		}
	}
	// A volume that folds case answers "1.json" with this file.
	t.Run("another case", func(t *testing.T) {
		s := link(t, 3)
		plant(t, s, "1.JSON", pushRequest)
		h := &handled{}
		if turn := serve(t, s, h); turn.Number != 0 || len(h.got) != 0 || len(turn.Strays) != 1 {
			t.Fatalf("turn = %+v, handled %+v", turn, h.got)
		}
	})
}

// Step 6: too many files at once serve nothing.
func TestTooManyFilesServeNothing(t *testing.T) {
	s := link(t, 3)
	plant(t, s, "1.json", pushRequest)
	for i := range maxEntries {
		plant(t, s, "junk"+strings.Repeat("x", i%7)+string(rune('a'+i%26))+"-"+time.Duration(i).String(), "")
	}
	h := &handled{}
	if _, err := s.ServeNext(h.handle); !errors.Is(err, ErrCrowded) || len(h.got) != 0 {
		t.Fatalf("err = %v, handled %d", err, len(h.got))
	}
}

// eachKind is one well-formed request of every kind, as the file's text and as
// the value it carries.
var eachKind = []struct {
	file string
	want Request
}{
	{`{"kind":"status"}`, Request{Kind: KindStatus}},
	{`{"kind":"peers"}`, Request{Kind: KindPeers}},
	{`{"kind":"checks","pr":2179}`, Request{Kind: KindChecks, PR: 2179}},
	{`{"kind":"reserve","record":"iss-235"}`, Request{Kind: KindReserve, Record: "iss-235"}},
	{`{"kind":"renew","record":"itd-2612261012278427"}`, Request{Kind: KindRenew, Record: "itd-2612261012278427"}},
	{`{"kind":"release","record":"iss-235"}`, Request{Kind: KindRelease, Record: "iss-235"}},
	{`{"kind":"worktree"}`, Request{Kind: KindWorktree}},
	{`{"kind":"worker","record":"itd-193","role":"implementer"}`, Request{Kind: KindWorker, Record: "itd-193", Role: "implementer"}},
	{`{"kind":"review","branch":"` + testBranch + `"}`, Request{Kind: KindReview, Branch: testBranch}},
	{`{"kind":"push","branch":"build/` + testBranch + `"}`, Request{Kind: KindPush, Branch: "build/" + testBranch}},
	{`{"kind":"pull-request","branch":"` + testBranch + `","title":"feat: a thing","text":"Line one\n\tline <two> & three"}`,
		Request{Kind: KindPullRequest, Branch: testBranch, Title: "feat: a thing", Text: "Line one\n\tline <two> & three"}},
	{`{"kind":"landing","branch":"` + testBranch + `"}`, Request{Kind: KindLanding, Branch: testBranch}},
	{`{"kind":"search","query":"go os.Root hard links"}`, Request{Kind: KindSearch, Query: "go os.Root hard links"}},
}

// Step 6: each kind is accepted with its own fields, planted by hand and sent
// by the client alike.
func TestEachKindIsAcceptedWithItsOwnFields(t *testing.T) {
	if len(eachKind) != len(kindFields) {
		t.Fatalf("%d kinds tested, %d listed", len(eachKind), len(kindFields))
	}
	for _, c := range eachKind {
		t.Run(string(c.want.Kind), func(t *testing.T) {
			if _, listed := kindFields[c.want.Kind]; !listed {
				t.Fatalf("%s is not listed", c.want.Kind)
			}
			s := link(t, 3)
			plant(t, s, "1.json", c.file)
			h := &handled{}
			turn := serve(t, s, h)
			want := c.want
			want.Number = 1
			if turn.Refusal != nil || len(h.got) != 1 || h.got[0] != want {
				t.Fatalf("turn = %+v, handled %+v, want %+v", turn, h.got, want)
			}

			client := connect(t, s)
			replies := make(chan error, 1)
			go func() {
				r, err := client.Send(context.Background(), c.want, time.Minute)
				if err == nil && (r.Number != 2 || r.Outcome != Done) {
					err = errors.New("wrong reply: " + r.Message)
				}
				replies <- err
			}()
			serveUntil(t, s, h, 2)
			if err := <-replies; err != nil {
				t.Fatal(err)
			}
			want.Number = 2
			if h.got[1] != want {
				t.Fatalf("sent %+v, served %+v", want, h.got[1])
			}
		})
	}
}

func serveUntil(t *testing.T, s *Server, h *handled, number int) {
	t.Helper()
	until := time.Now().Add(20 * time.Second)
	for time.Now().Before(until) {
		if serve(t, s, h).Number == number {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("request %d never arrived", number)
}

// Step 6: an extra field and an unlisted kind are refused, and so is every
// other departure from the form.
func TestAnExtraFieldAndAnUnlistedKindAreRefused(t *testing.T) {
	cases := map[string]string{
		"extra field":             `{"kind":"push","branch":"` + testBranch + `","remote":"other"}`,
		"a file for a kind":       `{"kind":"status","path":"/etc/hosts"}`,
		"another kind's field":    `{"kind":"reserve","record":"iss-1","branch":"` + testBranch + `"}`,
		"number inside":           `{"kind":"status","number":7}`,
		"unlisted kind":           `{"kind":"exec","command":"id"}`,
		"kind in another case":    `{"kind":"Status"}`,
		"key in another case":     `{"Kind":"status"}`,
		"field in another case":   `{"kind":"push","Branch":"` + testBranch + `"}`,
		"repeated key":            `{"kind":"status","kind":"peers"}`,
		"no kind":                 `{}`,
		"missing field":           `{"kind":"push"}`,
		"null field":              `{"kind":"push","branch":null}`,
		"number as text":          `{"kind":"checks","pr":"4"}`,
		"number with a point":     `{"kind":"checks","pr":4.0}`,
		"number below one":        `{"kind":"checks","pr":0}`,
		"not a record":            `{"kind":"reserve","record":"../../x"}`,
		"a release is no record":  `{"kind":"reserve","record":"rel-v1.0.0"}`,
		"role with a path":        `{"kind":"worker","record":"iss-1","role":"../x"}`,
		"the default branch":      `{"kind":"push","branch":"main"}`,
		"a branch with a refspec": `{"kind":"push","branch":"` + testBranch + `:main"}`,
		"a branch with more":      `{"kind":"push","branch":"` + testBranch + `\n"}`,
		"empty title":             `{"kind":"pull-request","branch":"` + testBranch + `","title":" ","text":"x"}`,
		"title of two lines":      `{"kind":"pull-request","branch":"` + testBranch + `","title":"a\nb","text":"x"}`,
		"title too long":          `{"kind":"pull-request","branch":"` + testBranch + `","title":"` + strings.Repeat("a", maxTitleBytes+1) + `","text":"x"}`,
		"text with an escape":     `{"kind":"pull-request","branch":"` + testBranch + `","title":"a","text":"\u001b[2J"}`,
		"text too long":           `{"kind":"pull-request","branch":"` + testBranch + `","title":"a","text":"` + strings.Repeat("a", maxTextBytes+1) + `"}`,
		"query too long":          `{"kind":"search","query":"` + strings.Repeat("a", maxQueryBytes+1) + `"}`,
		"query with a control":    `{"kind":"search","query":"a\u0000"}`,
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			s := link(t, 3)
			plant(t, s, "1.json", content)
			refused(t, s, "not a request")
		})
	}
}

// The client refuses before it writes what the outside would refuse.
func TestTheClientSendsOnlyWellFormedRequests(t *testing.T) {
	s := link(t, 3)
	c := connect(t, s)
	for _, r := range []Request{
		{Kind: "exec"},
		{Kind: KindStatus, Query: "a field status does not carry"},
		{Kind: KindPush, Branch: "main"},
		{Kind: KindSearch, Query: "bad \xff bytes"},
	} {
		if _, err := c.Send(context.Background(), r, time.Minute); !errors.Is(err, ErrBadRequest) {
			t.Errorf("%+v: err = %v", r, err)
		}
	}
	if entries, err := os.ReadDir(s.RequestsDir()); err != nil || slices.ContainsFunc(entries, func(e os.DirEntry) bool { return strings.HasSuffix(e.Name(), ".json") }) {
		t.Fatalf("something was written: %v %v", entries, err)
	}
}

// Step 6: a repeated number returns the first reply, and nothing is done.
func TestARepeatedNumberReturnsTheFirstReply(t *testing.T) {
	s := link(t, 5)
	c := connect(t, s)
	plant(t, s, "1.json", pushRequest)
	h := &handled{}
	serve(t, s, h)
	plant(t, s, "1.json", `{"kind":"status"}`)
	if turn := serve(t, s, h); turn.Number != 0 || len(h.got) != 1 {
		t.Fatalf("turn = %+v, handled %+v", turn, h.got)
	}
	os.Remove(filepath.Join(s.RequestsDir(), "1.json"))
	plant(t, s, "1.json", `{"kind":"peers"}`)
	serve(t, s, h)
	r, err := c.Await(context.Background(), 1, time.Minute)
	if err != nil || r.Message != "first push" || len(h.got) != 1 {
		t.Fatalf("reply = %+v, err = %v, handled %d", r, err, len(h.got))
	}
}

// Requests are served in number order, whatever order they arrive in.
func TestRequestsAreServedInNumberOrder(t *testing.T) {
	s := link(t, 5)
	plant(t, s, "3.json", `{"kind":"worktree"}`)
	plant(t, s, "2.json", `{"kind":"peers"}`)
	h := &handled{}
	if turn := serve(t, s, h); turn.Number != 0 {
		t.Fatalf("turn = %+v before number 1 arrived", turn)
	}
	plant(t, s, "1.json", `{"kind":"status"}`)
	for range 4 {
		serve(t, s, h)
	}
	var got []Kind
	for _, r := range h.got {
		got = append(got, r.Kind)
	}
	if !slices.Equal(got, []Kind{KindStatus, KindPeers, KindWorktree}) {
		t.Fatalf("served %v", got)
	}
}

// Requests are served one at a time, and commands sending at once each get a
// number of their own.
func TestOneAtATime(t *testing.T) {
	s := link(t, 50)
	const senders = 8
	var wg sync.WaitGroup
	numbers := make([]int, senders)
	for i := range senders {
		c := connect(t, s)
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := c.Send(context.Background(), Request{Kind: KindStatus}, time.Minute)
			if err != nil {
				t.Error(err)
				return
			}
			numbers[i] = r.Number
		}()
	}
	var mu sync.Mutex
	running, most, served := 0, 0, 0
	handle := func(Request) Reply {
		mu.Lock()
		running++
		most = max(most, running)
		served++
		mu.Unlock()
		time.Sleep(2 * time.Millisecond)
		mu.Lock()
		running--
		mu.Unlock()
		return Reply{Outcome: Done}
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	var servers sync.WaitGroup
	for range 3 {
		servers.Add(1)
		go func() {
			defer servers.Done()
			for {
				select {
				case <-done:
					return
				default:
					if _, err := s.ServeNext(handle); err != nil {
						t.Error(err)
						return
					}
					time.Sleep(time.Millisecond)
				}
			}
		}()
	}
	servers.Wait()
	slices.Sort(numbers)
	if most != 1 || served != senders || !slices.Equal(numbers, []int{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatalf("at once %d, served %d, numbers %v", most, served, numbers)
	}
}

// Step 6: the ceiling holds, on both sides.
func TestTheCeilingHolds(t *testing.T) {
	s := link(t, 2)
	c := connect(t, s)
	plant(t, s, "1.json", `{"kind":"exec"}`)
	plant(t, s, "2.json", pushRequest)
	plant(t, s, "3.json", pushRequest)
	h := &handled{}
	for range 4 {
		serve(t, s, h)
	}
	if len(h.got) != 1 || h.got[0].Number != 2 {
		t.Fatalf("handled %+v, want number 2 alone: a refused request counts", h.got)
	}
	if _, err := os.Lstat(filepath.Join(s.Dir(), "replies", "3.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a reply past the ceiling: %v", err)
	}
	os.Remove(filepath.Join(s.RequestsDir(), "3.json"))
	if _, err := c.Send(context.Background(), Request{Kind: KindStatus}, time.Minute); !errors.Is(err, ErrCeiling) {
		t.Fatalf("Send past the ceiling: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(s.RequestsDir(), "3.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a request past the ceiling was written")
	}
	for _, ceiling := range []int{0, -1, MaxCeiling + 1} {
		if _, err := create(t.TempDir(), testSession, ceiling); err == nil {
			t.Errorf("a ceiling of %d was taken", ceiling)
		}
	}
}

// testClock makes a client's time the test's: each wait moves it on, and then
// runs during, with the count of waits so far.
func testClock(c *Client, during func(waits int)) (waited *int) {
	at := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	waited = new(int)
	c.now = func() time.Time { return at }
	c.poll = time.Second
	c.wait = func(_ context.Context, d time.Duration) error {
		at = at.Add(d)
		*waited++
		if during != nil {
			during(*waited)
		}
		return nil
	}
	return waited
}

// Step 6: the deadline holds, and the outcome is then unknown.
func TestTheDeadlineHolds(t *testing.T) {
	t.Run("no answer", func(t *testing.T) {
		s := link(t, 3)
		c := connect(t, s)
		waited := testClock(c, nil)
		_, err := c.Send(context.Background(), Request{Kind: KindStatus}, 10*time.Second)
		var unknown *UnknownError
		if !errors.Is(err, ErrUnknownOutcome) || !errors.As(err, &unknown) || unknown.Number != 1 || *waited != 10 {
			t.Fatalf("err = %v after %d waits", err, *waited)
		}
		// The late answer is still the answer to that number.
		serve(t, s, &handled{})
		if r, err := c.Await(context.Background(), 1, time.Second); err != nil || r.Message != "first status" {
			t.Fatalf("late reply = %+v, %v", r, err)
		}
	})
	t.Run("answered at the deadline", func(t *testing.T) {
		s := link(t, 3)
		c := connect(t, s)
		testClock(c, func(waits int) {
			if waits == 10 {
				serve(t, s, &handled{})
			}
		})
		if r, err := c.Send(context.Background(), Request{Kind: KindStatus}, 10*time.Second); err != nil || r.Outcome != Done {
			t.Fatalf("reply = %+v, %v", r, err)
		}
	})
	t.Run("no time named", func(t *testing.T) {
		s := link(t, 3)
		c := connect(t, s)
		waited := testClock(c, nil)
		if _, err := c.Send(context.Background(), Request{Kind: KindStatus}, 0); !errors.Is(err, ErrUnknownOutcome) {
			t.Fatal(err)
		}
		if got := time.Duration(*waited) * time.Second; got != DefaultDeadline {
			t.Fatalf("waited %s", got)
		}
	})
	t.Run("stopped while waiting", func(t *testing.T) {
		s := link(t, 3)
		c := connect(t, s)
		ctx, cancel := context.WithCancel(context.Background())
		testClock(c, func(int) { cancel() })
		c.wait = func(ctx context.Context, _ time.Duration) error { cancel(); return ctx.Err() }
		_, err := c.Send(ctx, Request{Kind: KindStatus}, time.Minute)
		if !errors.Is(err, ErrUnknownOutcome) || !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	})
}

// The outside writes its reply over whatever stands at the name and follows
// nothing there.
func TestAReplyFollowsNoLink(t *testing.T) {
	s := link(t, 3)
	victim := filepath.Join(t.TempDir(), "victim")
	if err := os.WriteFile(victim, []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	reply := filepath.Join(s.Dir(), "replies", "1.json")
	if err := os.Symlink(victim, reply); err != nil {
		t.Fatal(err)
	}
	plant(t, s, "1.json", pushRequest)
	serve(t, s, &handled{})
	if got, err := os.ReadFile(victim); err != nil || string(got) != "kept" {
		t.Fatalf("victim = %q, %v", got, err)
	}
	if fi, err := os.Lstat(reply); err != nil || !fi.Mode().IsRegular() {
		t.Fatalf("reply = %v, %v", fi, err)
	}
}

// A folder swapped under the outside for a link leads it nowhere.
func TestASwappedFolderLeadsTheOutsideNowhere(t *testing.T) {
	s := link(t, 3)
	elsewhere := t.TempDir()
	plant(t, s, "1.json", pushRequest)
	for _, name := range []string{"requests", "replies"} {
		if err := os.Rename(filepath.Join(s.Dir(), name), filepath.Join(s.Dir(), name+"-moved")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(elsewhere, filepath.Join(s.Dir(), name)); err != nil {
			t.Fatal(err)
		}
	}
	serve(t, s, &handled{})
	if entries, err := os.ReadDir(elsewhere); err != nil || len(entries) != 0 {
		t.Fatalf("written through the link: %v %v", entries, err)
	}
	if _, err := os.Lstat(filepath.Join(s.Dir(), "replies-moved", "1.json")); err != nil {
		t.Fatal(err)
	}
}

// Nothing the outside does depends on a reply file, so one altered inside
// changes nothing done there; the inside takes no reply that is not an ordinary
// file of the right number.
func TestAReplyThatIsNotAbcdsIsNotTaken(t *testing.T) {
	for name, forge := range map[string]func(t *testing.T, p string){
		"symlink": func(t *testing.T, p string) {
			other := filepath.Join(t.TempDir(), "forged")
			os.WriteFile(other, []byte(`{"number":1,"outcome":"done"}`), 0o600)
			os.Symlink(other, p)
		},
		"second link": func(t *testing.T, p string) {
			other := filepath.Join(t.TempDir(), "forged")
			os.WriteFile(other, []byte(`{"number":1,"outcome":"done"}`), 0o600)
			os.Link(other, p)
		},
		"pipe":           func(_ *testing.T, p string) { syscall.Mkfifo(p, 0o600) },
		"another number": func(_ *testing.T, p string) { os.WriteFile(p, []byte(`{"number":2,"outcome":"done"}`), 0o600) },
		"no outcome":     func(_ *testing.T, p string) { os.WriteFile(p, []byte(`{"number":1}`), 0o600) },
		"oversized": func(_ *testing.T, p string) {
			os.WriteFile(p, []byte(`{"number":1,"outcome":"done"}`+strings.Repeat(" ", MaxReplyBytes)), 0o600)
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := link(t, 3)
			c := connect(t, s)
			testClock(c, nil)
			forge(t, filepath.Join(s.Dir(), "replies", "1.json"))
			r, err := c.Await(context.Background(), 1, time.Second)
			if !errors.Is(err, ErrUnknownOutcome) || !errors.Is(err, ErrBadReply) {
				t.Fatalf("reply = %+v, err = %v", r, err)
			}
		})
	}
}

// A reply that cannot be written is owed: it is written at a later turn, and
// the request it answers is never done again.
func TestAReplyThatCannotBeWrittenIsOwed(t *testing.T) {
	s := link(t, 3)
	blocker := filepath.Join(s.Dir(), "replies", "1.json")
	if err := os.MkdirAll(filepath.Join(blocker, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	plant(t, s, "1.json", pushRequest)
	h := &handled{}
	if _, err := s.ServeNext(h.handle); err == nil {
		t.Fatal("no error for a reply that could not be written")
	}
	if _, err := s.ServeNext(h.handle); err == nil || len(h.got) != 1 {
		t.Fatalf("err = %v, handled %d", err, len(h.got))
	}
	if err := os.RemoveAll(blocker); err != nil {
		t.Fatal(err)
	}
	serve(t, s, h)
	if r := storedReply(t, s, "1.json"); r.Message != "first push" || len(h.got) != 1 {
		t.Fatalf("reply = %+v, handled %d", r, len(h.got))
	}
}

// A reply stays within its bound and keeps its outcome.
func TestAnOversizedAnswerKeepsItsOutcome(t *testing.T) {
	s := link(t, 4)
	c := connect(t, s)
	for _, answer := range []Reply{
		{Outcome: Done, Data: json.RawMessage(`"` + strings.Repeat("a", MaxReplyBytes) + `"`)},
		{Outcome: Done, Data: json.RawMessage(`{`)},
		{Outcome: Refused, Message: strings.Repeat("\x01", MaxReplyBytes)},
		{},
	} {
		want := answer.Outcome
		if want == "" {
			want = Failed
		}
		done := make(chan struct{})
		var r Reply
		var err error
		go func() {
			defer close(done)
			r, err = c.Send(context.Background(), Request{Kind: KindStatus}, time.Minute)
		}()
		for {
			turn, serr := s.ServeNext(func(Request) Reply { return answer })
			if serr != nil {
				t.Fatal(serr)
			}
			if turn.Number != 0 {
				break
			}
			time.Sleep(time.Millisecond)
		}
		<-done
		if err != nil || r.Outcome != want || len(r.Data) != 0 || r.Message == "" {
			t.Fatalf("reply %d = %.80v, err = %v", r.Number, r, err)
		}
	}
}

// The link folder is new, private to the person, and gone when closed.
func TestTheLinkFolder(t *testing.T) {
	home := t.TempDir()
	s, err := create(home, testSession, 3)
	if err != nil {
		t.Fatal(err)
	}
	want := abcdhome.Path(home, "session-requests", testSession)
	if s.Dir() != want || s.RequestsDir() != filepath.Join(want, "requests") {
		t.Fatalf("dir = %s", s.Dir())
	}
	for _, d := range []string{want, s.RequestsDir(), filepath.Join(want, "replies")} {
		if fi, err := os.Lstat(d); err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
			t.Fatalf("%s: %v %v", d, fi, err)
		}
	}
	if _, err := create(home, testSession, 3); err == nil {
		t.Fatal("a link folder that stands was taken over")
	}
	outside := filepath.Join(t.TempDir(), "victim")
	os.WriteFile(outside, []byte("kept"), 0o600)
	os.Symlink(filepath.Dir(outside), filepath.Join(s.RequestsDir(), "out"))
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(want); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("still there: %v", err)
	}
	if _, err := os.Lstat(outside); err != nil {
		t.Fatalf("closing followed a link: %v", err)
	}
	for _, bad := range []string{"", "../x", "261230000000123", testSession + "0"} {
		if _, err := create(home, bad, 3); err == nil {
			t.Errorf("session %q was taken", bad)
		}
	}
	linked := t.TempDir()
	os.Symlink(t.TempDir(), abcdhome.Path(linked))
	if _, err := create(linked, testSession, 3); err == nil {
		t.Fatal("a linked home of abcd's was written through")
	}
}

// namingKeys are keys by which a session would name a file, a folder, a
// machine or a program for the outside to act on.
var namingKeys = []string{
	"file", "path", "footprint", "folder", "dir", "worktree", "cwd", "git_dir",
	"host", "machine", "url", "remote", "repo", "base", "command", "program", "args", "env",
}

// Step 6: no kind has a field that names a file, a folder, a machine or a
// program. The field does not exist, so a request bringing one is refused as
// one with an extra field, whatever its value, and the client has nowhere to
// put one.
func TestNoKindTakesANameOfAFileFolderMachineOrProgram(t *testing.T) {
	for _, c := range eachKind {
		t.Run(string(c.want.Kind), func(t *testing.T) {
			for _, key := range namingKeys {
				for _, value := range []string{`"x"`, `""`, `null`} {
					s := link(t, 1)
					plant(t, s, "1.json", strings.TrimSuffix(c.file, "}")+`,"`+key+`":`+value+`}`)
					refused(t, s, "does not have")
					s.Close()
				}
			}
		})
	}
	// The whole of what a request can carry. A field added here is one the
	// outside would act on: it takes the plan's list first.
	var fields []string
	for i := range reflect.TypeFor[Request]().NumField() {
		fields = append(fields, reflect.TypeFor[Request]().Field(i).Name)
	}
	if want := []string{"Number", "Kind", "PR", "Record", "Role", "Branch", "Title", "Text", "Query"}; !slices.Equal(fields, want) {
		t.Fatalf("a request carries %v, want %v", fields, want)
	}
}
