package oracle

import (
	"context"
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
	if _, err := SetUses(f.roots, req.Provider, []string{"readings"}); err != nil {
		t.Fatal(err)
	}
	if err := UndoConnect(f.roots, "not-configured"); err != nil {
		t.Fatalf("UndoConnect of a provider not configured: %v", err)
	}
	if err := UndoConnect(f.roots, req.Provider); err != nil {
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
	if strings.Contains(string(raw), req.Provider+"/") {
		t.Errorf("a route to the provider is left:\n%s", raw)
	}
	if _, err := Connect(context.Background(), req); err != nil {
		t.Errorf("Connect after the undo: %v", err)
	}
}
