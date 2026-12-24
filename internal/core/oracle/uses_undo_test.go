package oracle

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"reflect"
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
	if err := editMachineOracle(f.roots.Home, func(origin string, o, _ map[string]json.RawMessage) error {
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
	if err := UndoConnect(f.roots, "not-configured", nil, nil); err != nil {
		t.Fatalf("UndoConnect of a provider not configured: %v", err)
	}
	if err := UndoConnect(f.roots, req.Provider, set.Routes, nil); err != nil {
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

// TestUndoConnectPutsTheLimitsBackAsTheRunFoundThem: a setup taken back leaves
// no limits under a name that had none, and leaves the ones that stood before it
// as they were, whatever the run wrote over them.
func TestUndoConnectPutsTheLimitsBackAsTheRunFoundThem(t *testing.T) {
	for _, tc := range []struct{ name, stood string }{
		{"a new name", ""},
		{"limits that stood", `{"daily_limit_usd":1,"weekly_limit_usd":20}`},
	} {
		svc := newListingFake(t, http.StatusOK, []string{"vendor/m"}, http.StatusOK)
		f := newFx(t)
		req := connectReq(f, svc.base())
		req.Models = []string{"vendor/m"}
		if tc.stood != "" {
			f.machineConfig(`{"spending":{"` + req.Provider + `":` + tc.stood + `,"other":{"weekly_limit_usd":7}}}`)
			// The person was shown them and agreed.
			req.KeptLimits = json.RawMessage(tc.stood)
		}
		req.Limits = LimitFigures{WeeklyLimitKey: amount(3), RunLimitKey: amount(2)}
		res, err := Connect(context.Background(), req)
		if err != nil {
			t.Fatalf("%s: Connect: %v", tc.name, err)
		}
		if _, err := SetLimits(f.roots, req.Provider, LimitFigures{WeeklyLimitKey: amount(4)}); err != nil {
			t.Fatal(err)
		}
		if err := UndoConnect(f.roots, req.Provider, nil, res.LimitsBefore); err != nil {
			t.Fatalf("%s: UndoConnect: %v", tc.name, err)
		}
		b, raw := onDisk(t, f)
		if len(b.Oracle.API) != 0 {
			t.Errorf("%s: the block still stands:\n%s", tc.name, raw)
		}
		if tc.stood == "" {
			if b.Spending != nil {
				t.Errorf("%s: the setup left limits behind:\n%s", tc.name, raw)
			}
			continue
		}
		var want map[string]any
		if err := json.Unmarshal([]byte(tc.stood), &want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(b.Spending[req.Provider], want) || b.Spending["other"]["weekly_limit_usd"] != 7.0 {
			t.Errorf("%s: spending = %v, want %v back and the other entry as it was", tc.name, b.Spending, want)
		}
	}
	// Nothing configured under the name: limits kept there are no setup's to take
	// back.
	f := newFx(t)
	f.machineConfig(strayConfig(``, `{"old-gem":{"weekly_limit_usd":5}}`))
	if err := UndoConnect(f.roots, "old-gem", nil, nil); err != nil {
		t.Fatal(err)
	}
	if b, raw := onDisk(t, f); b.Spending["old-gem"]["weekly_limit_usd"] != 5.0 {
		t.Errorf("limits under a name no provider has were taken out:\n%s", raw)
	}
}
