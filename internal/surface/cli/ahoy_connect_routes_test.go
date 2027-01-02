package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

// A setup that would leave a route of the person's own pointing at a model the
// new block does not list writes nothing, and says which routes, on screen and
// in --json (internal/core/oracle holds the read it is judged by).

// routeLeftBehind is a machine configuration with a route to a provider that
// has no block: what is left when a block is taken out by hand.
const routeLeftBehind = `{"oracle":{"roles":{"release-changelog-composer":"local-server/earlier-model"}}}`

func TestConnectNamesTheRoutesItWouldStrand(t *testing.T) {
	for _, jsonOut := range []bool{false, true} {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		writeMachineConfig(t, routeLeftBehind)
		base, calls, _ := fakeProvider(t, 200, completionReply("later-model"))
		args := []string{"ahoy", "connect", "local-server", "--base-url", base, "--model", "later-model", "--home", "none"}
		if jsonOut {
			args = append(args, "--json")
		}
		var out, errb strings.Builder
		code := run(args, strings.NewReader(""), &out, &errb)
		said := errb.String()
		if jsonOut {
			var env struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal([]byte(out.String()), &env); err != nil {
				t.Fatalf("--json: %v\n%s", err, out.String())
			}
			said = env.Error
		}
		said = strings.Join(strings.Fields(said), " ")
		for _, want := range []string{"oracle.roles.release-changelog-composer", "earlier-model", "--model earlier-model",
			"no route was changed", "nothing was written"} {
			if !strings.Contains(said, want) {
				t.Errorf("json=%v: the refusal does not say %q:\n%s", jsonOut, want, said)
			}
		}
		if code != 2 || calls.Load() != 0 || machineConfig(t) != routeLeftBehind {
			t.Errorf("json=%v: exit %d, %d call(s), config %q", jsonOut, code, calls.Load(), machineConfig(t))
		}
	}
}

// --use on a file the read already refuses says what is wrong with it at once,
// asking nothing first; doing what it says works.
func TestConnectUseOnAFileTheReadRefusesSaysWhatToDo(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	const broken = `{"oracle":{"api":{"desk":{"base_url":"http://127.0.0.1:1","models":["new"]}},` +
		`"roles":{"release-changelog-composer":"desk/old"}}}`
	writeMachineConfig(t, broken)
	f := atTerminal(t, "unused", nil)
	stdout, stderr, err, code := runConnect(t, "", "desk", "--use", "readings")
	if code != 2 || err == nil {
		t.Fatalf("exit %d, %v\n%s%s", code, err, stdout, stderr)
	}
	for _, want := range []string{"oracle.roles.release-changelog-composer", "oracle.api.desk.models",
		"changing a provider's uses"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not say %q: %v", want, err)
		}
	}
	if f.reads != 0 || stdout != "" || machineConfig(t) != broken {
		t.Errorf("something was asked or written: %d read(s), %q", f.reads, stdout)
	}
	writeMachineConfig(t, strings.Replace(broken, `["new"]`, `["new","old"]`, 1))
	if _, stderr, err, _ := runConnect(t, "", "desk", "--use", "readings"); err != nil {
		t.Fatalf("after doing what the refusal says: %v\n%s", err, stderr)
	}
}
