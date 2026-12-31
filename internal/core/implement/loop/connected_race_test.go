package loop

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/core/oracle"
)

// Two steps of one run may hold the same reading of a place at once. A step
// writes a held place, or one that is out, only while it still carries the
// request that step read.

// beforeRetiring runs change once, as a step is about to retire a request it
// read as out past its time.
func beforeRetiring(t *testing.T, change func()) {
	t.Helper()
	old := connectedBeforeRetire
	t.Cleanup(func() { connectedBeforeRetire = old })
	connectedBeforeRetire = func() {
		connectedBeforeRetire = old
		change()
	}
}

// TestRetiringAnOldRequestLeavesANewerOneOut: a step that read a request out
// past its time writes nothing once a newer request is out on the place.
func TestRetiringAnOldRequestLeavesANewerOneOut(t *testing.T) {
	t.Run("connected", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		c.killed(&connectedAfterCall)
		later := time.Now().Add(time.Hour)
		c.o.Now = func() time.Time { return later }
		newer := ""
		beforeRetiring(t, func() {
			// Another step holds the place, and a step naming it asks again.
			c.held()
			c.route.Again = currentLane(t, c.repo, c.id).ID
			c.killed(&connectedAfterCall)
			c.route.Again = ""
			newer = c.place(RoleRuthless, 0).Connected.ReplyKey
		})
		c.step()
		got := c.place(RoleRuthless, 0).Connected
		if newer == "" || len(c.in.requests()) != 2 {
			t.Fatalf("premise: a newer request went out: %d requests", len(c.in.requests()))
		}
		if got.Status != ConnectedSent || got.ReplyKey != newer {
			t.Fatalf("the newer request was taken off the place: %+v", got)
		}
	})
	t.Run("codex", func(t *testing.T) {
		c := newCodexRun(t, RoleRuthless)
		codextest.Failed(t, c.fake, "You've hit your usage limit.")
		now := c.clock()
		c.step()
		sent := *now
		c.onPlace(RoleRuthless, func(v *ValidatorRun) {
			v.Connected.Status, v.Connected.SentAt, v.Connected.ReplyKey, v.Connected.NotBefore = ConnectedSent, &sent, "gone", nil
		})
		*now = sent.Add(3 * time.Hour)
		again := *now
		beforeRetiring(t, func() {
			c.onPlace(RoleRuthless, func(v *ValidatorRun) { v.Connected.SentAt, v.Connected.ReplyKey = &again, "newer" })
		})
		c.step()
		got := c.place(RoleRuthless, 0).Connected
		if got.Status != ConnectedSent || got.ReplyKey != "newer" || len(c.fallbacks()) != 0 {
			t.Fatalf("the newer launch was taken off the place: %+v %+v", got, c.fallbacks())
		}
	})
}

// heldBack moves the reply kept for the ruthless place's request out of sight
// and returns what puts it back, as the sending step would have just then.
func (c *connectedRun) heldBack() (putBack func()) {
	c.t.Helper()
	v := c.place(RoleRuthless, 0)
	name := filepath.Join(c.repo.Root(), filepath.FromSlash((&placeCall{at: connectedAt{ret: v.Return}}).replyName(v.Connected.ReplyKey)))
	move := func(from, to string) {
		if err := os.Rename(from, to); err != nil {
			c.t.Fatal(err)
		}
	}
	move(name, name+".later")
	return func() { move(name+".later", name) }
}

// TestAnAnswerKeptAsItsRequestIsRetiredIsFiled: a step that found no answer to
// a request past its time, and whose answer is kept before it writes, files
// that answer in place of retiring the request.
func TestAnAnswerKeptAsItsRequestIsRetiredIsFiled(t *testing.T) {
	// retire takes the step that would retire the request, its answer arriving
	// just before the write, and wants the answer filed.
	retire := func(t *testing.T, c *connectedRun, arrives func()) {
		t.Helper()
		came := false
		beforeRetiring(t, func() { came = true; arrives() })
		c.step()
		if !came {
			t.Fatal("premise: the step came to retire the request")
		}
		v := c.place(RoleRuthless, 0)
		if v.Connected.Status != ConnectedFiled || v.Verdict != "SHIP" {
			t.Fatalf("the kept answer was set aside: %+v %+v\n%s", v.Connected, v, c.record())
		}
	}
	later := func(c *connectedRun) {
		then := time.Now().Add(time.Hour)
		c.o.Now = func() time.Time { return then }
	}
	t.Run("connected, on disk", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		c.killed(&connectedBeforeSettle)
		arrives := c.heldBack()
		later(c)
		retire(t, c, arrives)
		if n := len(c.in.requests()); n != 1 {
			t.Fatalf("requests = %d", n)
		}
	})
	t.Run("connected, recorded", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		c.killed(&connectedAfterKeep)
		kept := *c.place(RoleRuthless, 0).Connected
		putBack := c.heldBack()
		c.onPlace(RoleRuthless, func(v *ValidatorRun) { v.Connected.Reply, v.Connected.ReplySHA256 = "", "" })
		later(c)
		retire(t, c, func() {
			putBack()
			c.onPlace(RoleRuthless, func(v *ValidatorRun) { v.Connected.Reply, v.Connected.ReplySHA256 = kept.Reply, kept.ReplySHA256 })
		})
	})
	t.Run("codex", func(t *testing.T) {
		c := newCodexRun(t, RoleRuthless)
		codextest.Failed(t, c.fake, "You've hit your usage limit.")
		now := c.clock()
		c.step()
		sent := *now
		c.keep(RoleRuthless, sent, &codexKept{Body: "Reviewed head: " + c.head() + "\n\n" + ReviewerModelPrefix +
			" gpt-5.1-codex\n\n" + c.says("SHIP")})
		arrives := c.heldBack()
		*now = sent.Add(3 * time.Hour)
		retire(t, c.connectedRun, arrives)
		if fbs := c.fallbacks(); len(fbs) != 0 {
			t.Fatalf("fallbacks = %+v", fbs)
		}
	})
}

// heldThenRenamed leaves the ruthless place held after one request that brought
// back no verdict, and the person's setting naming another model.
func heldThenRenamed(t *testing.T) *connectedRun {
	t.Helper()
	c := newConnectedRun(t, `["top"]`, "code", "")
	noVerdict(c)
	c.held()
	c.o.Connected = &oracle.Connected{Role: "code", Provider: "work-gemini", Model: "gemini-2.5-pro", Admitted: true}
	return c
}

// wantOneRequestForTheChange fails unless the one change of the setting cost one
// request and the place is held for it.
func (c *connectedRun) wantOneRequestForTheChange() {
	c.t.Helper()
	if n := len(c.in.requests()); n != 2 {
		c.t.Fatalf("requests = %d, want the held one and one for the change of model", n)
	}
	if lines := c.ledger(); len(lines) != 2 {
		c.t.Fatalf("ledger = %+v", lines)
	}
	if _, open := charged(c.ledger()); open != 0 {
		c.t.Fatalf("a sum is left open: %+v", c.ledger())
	}
	got := c.place(RoleRuthless, 0).Connected
	if got.Status != ConnectedHeld || got.Model != "gemini-2.5-pro" || got.SentAt == nil {
		c.t.Fatalf("connected = %+v", got)
	}
}

// TestOneChangeOfModelSendsAHeldReviewOnce: a step that read the hold before
// another step sent it, and held it again, writes nothing on the newer hold.
func TestOneChangeOfModelSendsAHeldReviewOnce(t *testing.T) {
	t.Run("the older step goes on to send", func(t *testing.T) {
		c := heldThenRenamed(t)
		old := connectedAfterSetAside
		t.Cleanup(func() { connectedAfterSetAside = old })
		connectedAfterSetAside = func() {
			connectedAfterSetAside = old
			c.step()
		}
		c.step()
		c.wantOneRequestForTheChange()
	})
	t.Run("the older step goes on to wait", func(t *testing.T) {
		c := heldThenRenamed(t)
		prompt := c.route.AgentPrompt
		var ledger []byte
		c.route.AgentPrompt = func(role string) (string, error) {
			c.route.AgentPrompt = prompt
			c.step()
			// The older step then meets a cause to wait: its sum cannot be set
			// aside in a ledger that cannot be read.
			var err error
			if ledger, err = os.ReadFile(c.ledgerFile()); err != nil {
				t.Error(err)
			}
			if err := os.WriteFile(c.ledgerFile(), []byte("not a line\n"), 0o600); err != nil {
				t.Error(err)
			}
			return prompt(role)
		}
		c.step()
		if err := os.WriteFile(c.ledgerFile(), ledger, 0o600); err != nil {
			t.Fatal(err)
		}
		c.step()
		c.wantOneRequestForTheChange()
	})
}
