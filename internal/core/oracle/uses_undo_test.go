package oracle

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
)

// TestKeyUsedByAndUndoConnect: KeyUsedBy names the configured provider
// whose block reads a credential, "" for one none reads; UndoConnect takes
// back a provider's block and every route to it, leaving another
// provider's alone, and is no change for a provider not configured.
func TestKeyUsedByAndUndoConnect(t *testing.T) {
	svc := newListingFake(t, http.StatusOK, []string{"vendor/m"}, http.StatusOK)
	f := newFx(t)
	req := connectReq(f, svc.base())
	req.Models = []string{"vendor/m"}
	req.KeyName = "shared"
	if _, err := Connect(context.Background(), req); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if got := KeyUsedBy(f.roots, "shared"); got != req.Provider {
		t.Errorf("KeyUsedBy(shared) = %q, want %q", got, req.Provider)
	}
	if got := KeyUsedBy(f.roots, "unread"); got != "" {
		t.Errorf("KeyUsedBy(unread) = %q, want none", got)
	}
	set, err := SetUses(f.roots, req.Provider, []string{"readings"})
	if err != nil {
		t.Fatal(err)
	}
	// A route the run did not write, pointing at the provider: the
	// person's own, which the undo must leave.
	if err := editMachineOracle(f.roots.Home, func(origin string, o map[string]json.RawMessage) error {
		roles, err := routeTable(o, "roles", origin)
		if err != nil {
			return err
		}
		roles["custom-agent"], _ = json.Marshal(req.Provider + "/vendor/m")
		o["roles"], err = json.Marshal(roles)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := UndoConnect(f.roots, "not-configured", nil); err != nil {
		t.Fatalf("UndoConnect of a provider not configured: %v", err)
	}
	if err := UndoConnect(f.roots, req.Provider, set.Routes); err != nil {
		t.Fatalf("UndoConnect: %v", err)
	}
	cfg, err := LoadAPI(f.roots)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := cfg.Provider(req.Provider); ok {
		t.Error("the block is still configured")
	}
	raw, _ := os.ReadFile(machineFile(f, "config.json"))
	if strings.Contains(string(raw), "cold-reading") {
		t.Errorf("a route the run wrote is left:\n%s", raw)
	}
	if !strings.Contains(string(raw), `"custom-agent": "`+req.Provider+`/vendor/m"`) {
		t.Errorf("a route the run did not write was removed:\n%s", raw)
	}
	if _, err := Connect(context.Background(), req); err != nil {
		t.Errorf("Connect after the undo: %v", err)
	}
}
