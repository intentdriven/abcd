package oracle

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/credential"
)

// A setup never leaves the machine's configuration in a state every later read
// refuses: what is about to be written is read first, as every command reads
// it, and a write the read refuses is not made.

const (
	earlierModel = "typesafe/jev-1.13"
	laterModel   = "typesafe/jev-2.0"
)

// connectedThenRemoved connects openrouter with earlierModel, gives it the
// cold readings and a hand-written shadow judgement, and takes its block out
// of the file again, as the refusal of a second setup says to: the routes
// stay, pointing at a provider that is not configured.
func connectedThenRemoved(t *testing.T) (*fx, *provFake) {
	t.Helper()
	p := newProvFake(t, 200, chat(earlierModel, "ok"))
	f := newFx(t)
	req := connectReq(f, p.base())
	if _, err := Connect(context.Background(), req); err != nil {
		t.Fatalf("the first Connect: %v", err)
	}
	if _, err := SetUses(f.roots, req.Provider, []string{"readings"}); err != nil {
		t.Fatalf("SetUses: %v", err)
	}
	// With the block still there a second setup is refused, whatever model
	// it names.
	req.Models = []string{laterModel}
	if _, err := Connect(context.Background(), req); err == nil || !strings.Contains(err.Error(), "already configured") {
		t.Fatalf("a second setup over a configured provider: %v", err)
	}
	editByHand(t, f, func(oracleObj map[string]any) {
		delete(oracleObj, "api")
		oracleObj["judgements"] = map[string]any{"duplicate-match": "shadow:openrouter/" + earlierModel}
	})
	if c := f.loadAPI(); len(c.Diagnostics) == 0 {
		t.Fatal("the routes left behind are not reported")
	}
	return f, p
}

// editByHand changes the oracle object of the machine's file as a person with
// an editor would.
func editByHand(t *testing.T, f *fx, edit func(oracleObj map[string]any)) {
	t.Helper()
	raw, err := os.ReadFile(machineFile(f, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}
	edit(root["oracle"].(map[string]any))
	out, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	f.machineConfig(string(out))
}

func fileBytes(t *testing.T, f *fx, name string) string {
	t.Helper()
	raw, err := os.ReadFile(machineFile(f, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// strandedRoutes are the routes connectedThenRemoved leaves behind.
var strandedRoutes = []string{
	"oracle.roles.cold-reading-comparative", "oracle.roles.cold-reading-detection",
	"oracle.roles.cold-reading-entailment", "oracle.roles.cold-reading-widening",
	"oracle.judgements.duplicate-match",
}

func TestConnectWritesNothingThatStrandsARoute(t *testing.T) {
	f, p := connectedThenRemoved(t)
	file, store := fileBytes(t, f, "config.json"), fileBytes(t, f, credential.StoreFileName)
	calls := p.calls.Load()
	req := connectReq(f, p.base())
	// A credential name of its own shows that no key is stored either.
	req.Models, req.KeyName = []string{laterModel}, "later"
	_, err := Connect(context.Background(), req)
	if _, lerr := LoadAPI(f.roots); lerr != nil {
		t.Fatalf("after the setup (which returned %v) the configuration cannot be read: %v", err, lerr)
	}
	if err == nil {
		t.Fatal("the setup succeeded, leaving routes to a model its block does not list")
	}
	for _, want := range append([]string{"openrouter/" + earlierModel, "--model " + earlierModel,
		"nothing was written", "no route was changed"}, strandedRoutes...) {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not say %q: %v", want, err)
		}
	}
	if p.calls.Load() != calls {
		t.Error("a verification call was made for a setup that cannot be written")
	}
	if fileBytes(t, f, "config.json") != file || fileBytes(t, f, credential.StoreFileName) != store {
		t.Error("a refused setup changed the configuration or the key store")
	}
	// CheckConnect, which a front door runs before it asks for the key,
	// refuses the same way.
	if err := CheckConnect(req); err == nil || !strings.Contains(err.Error(), strandedRoutes[0]) {
		t.Errorf("CheckConnect = %v", err)
	}
}

// Naming the earlier model beside the new one keeps every route as it is.
func TestConnectThatListsTheEarlierModelKeepsTheRoutes(t *testing.T) {
	f, p := connectedThenRemoved(t)
	req := connectReq(f, p.base())
	req.Models = []string{laterModel, earlierModel}
	if _, err := Connect(context.Background(), req); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	c := f.loadAPI()
	routes := c.Routes()
	if len(routes) != len(strandedRoutes) {
		t.Fatalf("routes = %+v", routes)
	}
	for _, r := range routes {
		if r.Target.String() != "openrouter/"+earlierModel {
			t.Errorf("%s %s was changed to %s", r.Kind, r.Name, r.Target)
		}
	}
}

// A model picked from the listing is judged the same way, before the call
// that would verify it.
func TestConnectJudgesAPickedModelBeforeVerifyingIt(t *testing.T) {
	f, _ := connectedThenRemoved(t)
	file := fileBytes(t, f, "config.json")
	svc := newListingFake(t, 200, []string{laterModel}, 200)
	req := connectReq(f, svc.base())
	req.Models = nil
	req.Pick = func(context.Context, []string) (string, error) { return laterModel, nil }
	var waits []string
	req.Progress = func(what string) func() { waits = append(waits, what); return nil }
	_, err := Connect(context.Background(), req)
	if err == nil || !strings.Contains(err.Error(), strandedRoutes[0]) || !strings.Contains(err.Error(), "nothing was written") {
		t.Fatalf("Connect = %v", err)
	}
	for _, w := range waits {
		if strings.Contains(w, "16 tokens") {
			t.Errorf("the picked model was verified before it was judged: %v", waits)
		}
	}
	if fileBytes(t, f, "config.json") != file {
		t.Error("a refused setup changed the configuration")
	}
}

// Every other rule of the read holds a setup too: a machine declares at most
// MaxProviders providers.
func TestConnectWritesNoProviderPastTheMost(t *testing.T) {
	p := newProvFake(t, 200, chat(earlierModel, "ok"))
	f := newFx(t)
	var blocks []string
	for i := range MaxProviders {
		blocks = append(blocks, fmt.Sprintf(`"p%d":{"base_url":%q,"models":["m"]}`, i, p.base()))
	}
	f.machineConfig(`{"oracle":{"api":{` + strings.Join(blocks, ",") + `}}}`)
	file := fileBytes(t, f, "config.json")
	_, err := Connect(context.Background(), connectReq(f, p.base()))
	if _, lerr := LoadAPI(f.roots); lerr != nil {
		t.Fatalf("after the setup (which returned %v) the configuration cannot be read: %v", err, lerr)
	}
	if err == nil || !strings.Contains(err.Error(), "at most") {
		t.Fatalf("Connect = %v", err)
	}
	if p.calls.Load() != 0 || fileBytes(t, f, "config.json") != file {
		t.Error("a refused setup made a call or changed the configuration")
	}
}

// The write itself judges what it is about to put in the file, under the
// file's lock, so what another writer added since the setup's check, and what
// any other writer here would add, is held to the read too.
func TestAWriteTheReadRefusesIsNotMade(t *testing.T) {
	f, p := connectedThenRemoved(t)
	file := fileBytes(t, f, "config.json")
	_, err := writeProviderBlock(f.roots.Home, "openrouter",
		map[string]any{"base_url": p.base(), "models": []string{laterModel}}, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "was not written") || !strings.Contains(err.Error(), strandedRoutes[0]) {
		t.Errorf("the block's write: %v", err)
	}
	f2 := newFx(t)
	f2.machineConfig(`{"oracle":{"api":{"desk":{"base_url":"http://127.0.0.1:1","models":["m"]}}}}`)
	before := fileBytes(t, f2, "config.json")
	err = editMachineOracle(f2.roots.Home, func(_ string, oracleObj, _ map[string]json.RawMessage) error {
		oracleObj["roles"] = json.RawMessage(`{"release-changelog-composer":"desk/other"}`)
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "was not written") {
		t.Errorf("a route to an unlisted model: %v", err)
	}
	if fileBytes(t, f, "config.json") != file || fileBytes(t, f2, "config.json") != before {
		t.Error("a write the read refuses changed the file")
	}
}

// A file already in that state is refused naming every such route and what to
// do, and either way out works.
func TestTheRefusalOfAStrandedRouteSaysWhatToDo(t *testing.T) {
	broken := `{"oracle":{"api":{"desk":{"base_url":"http://127.0.0.1:1","models":["new"]}},` +
		`"roles":{"release-changelog-composer":"desk/old"},"judgements":{"duplicate-match":"shadow:desk/older"}}}`
	f := newFx(t)
	f.machineConfig(broken)
	err := f.loadAPIErr()
	for _, want := range []string{"oracle.roles.release-changelog-composer points at desk/old",
		"oracle.judgements.duplicate-match points at desk/older", "oracle.api.desk.models",
		"remove the route", "by hand"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not say %q: %v", want, err)
		}
	}
	editByHand(t, f, func(o map[string]any) {
		o["api"].(map[string]any)["desk"].(map[string]any)["models"] = []string{"new", "old", "older"}
	})
	f.loadAPI()
	f.machineConfig(broken)
	editByHand(t, f, func(o map[string]any) { delete(o, "roles"); delete(o, "judgements") })
	f.loadAPI()
}
