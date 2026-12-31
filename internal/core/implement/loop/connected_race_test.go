package loop

import (
	"os"
	"testing"

	"github.com/intentdriven/abcd/internal/core/oracle"
)

// Two steps of one run may hold the same reading of a place at once. A step
// writes a held place only while it still carries the request that step read.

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
