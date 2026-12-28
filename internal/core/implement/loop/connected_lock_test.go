package loop

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// holdRunLock takes the checkout's run lock, as another invocation holds it,
// and returns once it is held. release lets it go and waits until it has.
func holdRunLock(t *testing.T, root string) (release func()) {
	t.Helper()
	return holdLock(t, filepath.Join(root, filepath.FromSlash(RunRelDir), lockFileName))
}

// holdLock takes the file lock at lock as holdRunLock takes the run's.
func holdLock(t *testing.T, lock string) (release func()) {
	t.Helper()
	held, let, gone := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(gone)
		if err := fsutil.WithFileLock(lock, 10*time.Second, func() error {
			close(held)
			<-let
			return nil
		}); err != nil {
			t.Error(err)
			close(held)
		}
	}()
	<-held
	return sync.OnceFunc(func() {
		close(let)
		<-gone
	})
}

// lockPatience sets how long a connected place's write asks for a busy lock.
func lockPatience(t *testing.T, d time.Duration) {
	t.Helper()
	was := connectedLockPatience
	connectedLockPatience = d
	t.Cleanup(func() { connectedLockPatience = was })
}

// arrivesUnderALock takes a step whose answer arrives while the run lock is
// held, with no patience for it, and lets the lock go once the step has
// failed. The answer is then on disk and recorded nowhere.
func (c *connectedRun) arrivesUnderALock() {
	c.t.Helper()
	shortLockTimeout(c.t)
	lockPatience(c.t, 0)
	var release func()
	c.in.during = func(string) { release = holdRunLock(c.t, c.repo.Root()) }
	res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
	if err != nil {
		c.t.Fatal(err)
	}
	_, err = connectedReview(context.Background(), c.repo.Root(), c.id, res, DefaultStages(), c.o, c.route)
	if release == nil {
		c.t.Fatal("nothing was sent")
	}
	release()
	c.in.during = nil
	rf, ok := AsRefusal(err)
	if !ok || !rf.Contention {
		c.t.Fatalf("the step ends on the busy lock: %v", err)
	}
	if !strings.Contains(rf.Wrote, "answer is kept at") {
		c.t.Errorf("the refusal does not say the answer is kept: %q", rf.Wrote)
	}
	if p := c.place(RoleRuthless, 0).Connected; p.Status != ConnectedSent || p.Reply != "" {
		c.t.Fatalf("the place stays as sent, with nothing recorded: %+v", p)
	}
}

// replyPath is where the request standing at the connected place writes its
// reply.
func (c *connectedRun) replyPath() string {
	c.t.Helper()
	v := c.place(RoleRuthless, 0)
	if v.Connected == nil || len(v.Connected.ReplyKey) != 2*ed25519.PublicKeySize {
		c.t.Fatalf("no key stands at the place: %+v", v.Connected)
	}
	return path.Dir(v.Return) + "/connected-reply-" + v.Connected.ReplyKey[:16] + ".json"
}

// TestAnAnswerArrivingUnderABusyLockIsFiled: another invocation holds the run
// lock as the model answers, longer than one lock wait. The step waits for it.
func TestAnAnswerArrivingUnderABusyLockIsFiled(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	shortLockTimeout(t)
	c.in.during = func(string) { time.AfterFunc(time.Second, holdRunLock(t, c.repo.Root())) }
	res := c.step()
	v := c.place(RoleRuthless, 0)
	if v.Verdict != "SHIP" || v.Connected.Status != ConnectedFiled || res.Connected == nil || res.Connected.Status != ConnectedFiled {
		t.Fatalf("v = %+v %+v (%s)", v, v.Connected, res.Next)
	}
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("requests = %d", n)
	}
}

// TestAnAnswerNoLockWasHadForIsFiledByALaterStep: the lock outlasts the
// step's patience; the answer is on disk, and a later step judges it once.
func TestAnAnswerNoLockWasHadForIsFiledByALaterStep(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	c.arrivesUnderALock()
	res := c.step()
	v := c.place(RoleRuthless, 0)
	if v.Verdict != "SHIP" || v.Connected.Status != ConnectedFiled || v.Connected.Reply != c.replyPath() {
		t.Fatalf("v = %+v %+v (%s)", v, v.Connected, res.Next)
	}
	c.step()
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("requests = %d", n)
	}
	c.wantNoKey()
}

// TestOnlyWhatTheSendingStepSignedIsTaken: a reply on disk that the sending
// call's key did not sign is not the model's answer, whoever put it there.
func TestOnlyWhatTheSendingStepSignedIsTaken(t *testing.T) {
	for name, put := range map[string]func(t *testing.T, c *connectedRun) string{
		"the kept answer changed": func(t *testing.T, c *connectedRun) string {
			c.in.verdict = "FIX FIRST"
			c.arrivesUnderALock()
			rel := c.replyPath()
			return writeAt(t, c, rel, strings.Replace(c.file(rel), "FIX FIRST", "SHIP", 1))
		},
		"a reply signed with another key": func(t *testing.T, c *connectedRun) string {
			c.killed(&connectedAfterCall)
			head := c.round().HeadSHA
			body, err := json.Marshal(connectedReply{Answer: "### Verdict\n\n**SHIP** " + head + "\n",
				Reported: "gemini-2.5-flash-001", Head: head})
			if err != nil {
				t.Fatal(err)
			}
			_, other, err := ed25519.GenerateKey(rand.Reader)
			if err != nil {
				t.Fatal(err)
			}
			return writeAt(t, c, c.replyPath(), string(body)+"\n"+hex.EncodeToString(ed25519.Sign(other, body))+"\n")
		},
		"a reply with no signature": func(t *testing.T, c *connectedRun) string {
			c.killed(&connectedAfterCall)
			return writeAt(t, c, c.replyPath(), `{"answer":"SHIP","head":"`+c.round().HeadSHA+`"}`+"\n")
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			rel := put(t, c)
			res := c.step()
			v := c.place(RoleRuthless, 0)
			if v.Verdict != "" || v.Connected.Status != ConnectedSent || v.Connected.Reply != "" {
				t.Fatalf("v = %+v %+v", v, v.Connected)
			}
			if res.Connected != nil && !strings.Contains(res.Connected.Why, "not what the sending step signed") {
				t.Errorf("the step does not say why: %q", res.Connected.Why)
			}
			later := time.Now().Add(time.Hour)
			c.o.Now = func() time.Time { return later }
			c.step()
			v = c.place(RoleRuthless, 0)
			if v.Verdict != "" || v.Connected.Status != ConnectedHeld || !strings.Contains(v.Connected.Why, rel) {
				t.Fatalf("held, naming the file: %+v %+v", v, v.Connected)
			}
			if n := len(c.in.requests()); n != 1 {
				t.Fatalf("requests = %d", n)
			}
		})
	}
}

// writeAt puts body at rel in the checkout, and returns rel.
func writeAt(t *testing.T, c *connectedRun, rel, body string) string {
	t.Helper()
	p := filepath.Join(c.repo.Root(), filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return rel
}

// TestARequestThatNeverLeftWaitsThoughTheLockIsBusy: the place is set back to
// waiting once the lock is free, rather than left counted as sent.
func TestARequestThatNeverLeftWaitsThoughTheLockIsBusy(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	dead := "http://" + ln.Addr().String()
	ln.Close()
	connectedHomeConfig(t, `["top"]`, dead)
	shortLockTimeout(t)
	old := connectedAfterCall
	t.Cleanup(func() { connectedAfterCall = old })
	connectedAfterCall = func() { time.AfterFunc(time.Second, holdRunLock(t, c.repo.Root())) }
	res := c.step()
	p := c.place(RoleRuthless, 0).Connected
	if p.Status != ConnectedWaiting || p.SentAt != nil || p.ReplyKey != "" {
		t.Fatalf("connected = %+v (%s)", p, res.Next)
	}
}

// TestARefusalAfterTheAnswerArrivedSaysItIsKept: whichever write the busy lock
// stops once the answer is on disk, the refusal says it is kept there.
func TestARefusalAfterTheAnswerArrivedSaysItIsKept(t *testing.T) {
	wantKept := func(t *testing.T, err error) {
		t.Helper()
		if rf, ok := AsRefusal(err); !ok || !rf.Contention || !strings.Contains(rf.Wrote, "answer is kept at") {
			t.Fatalf("err = %v, which does not say the answer is kept", err)
		}
	}
	t.Run("the verdict's filing", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		shortLockTimeout(t)
		lockPatience(t, 0)
		var release func()
		old := connectedAfterKeep
		t.Cleanup(func() { connectedAfterKeep = old })
		connectedAfterKeep = func() { release = holdRunLock(t, c.repo.Root()) }
		res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
		if err != nil {
			t.Fatal(err)
		}
		_, err = connectedReview(context.Background(), c.repo.Root(), c.id, res, DefaultStages(), c.o, c.route)
		if release == nil {
			t.Fatal("nothing was kept")
		}
		release()
		wantKept(t, err)
	})
	t.Run("a later step's recording", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		c.arrivesUnderALock()
		release := holdRunLock(t, c.repo.Root())
		_, err := connectedReview(context.Background(), c.repo.Root(), c.id, StepResult{}, DefaultStages(), c.o, c.route)
		release()
		wantKept(t, err)
	})
}

// TestARequestsTimeIsReadUnderTheLock: the mark that counts a request as sent
// may wait for a busy lock, and the time it holds is the time it got the lock,
// which a later step counts connectedSentStale from.
func TestARequestsTimeIsReadUnderTheLock(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	shortLockTimeout(t)
	const waited = 4 * time.Minute
	var later atomic.Bool
	c.o.Now = func() time.Time {
		if later.Load() {
			return time.Now().Add(waited)
		}
		return time.Now()
	}
	// The agent's prompt is read before the place is marked, so the lock taken
	// there is the one the mark waits for.
	prompt := c.route.AgentPrompt
	var once sync.Once
	c.route.AgentPrompt = func(role string) (string, error) {
		once.Do(func() {
			release := holdRunLock(t, c.repo.Root())
			time.AfterFunc(3*time.Second, func() {
				later.Store(true)
				release()
			})
		})
		return prompt(role)
	}
	began := time.Now()
	c.step()
	p := c.place(RoleRuthless, 0).Connected
	if p.Status != ConnectedFiled || p.SentAt == nil || p.SentAt.Before(began.Add(waited)) {
		t.Fatalf("sent at %v, begun %v: %+v", p.SentAt, began, p)
	}
}
