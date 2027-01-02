package cli

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
)

// A route of the same name in the repository's settings leaves the machine's
// route still seen by the setup: the key is not read, nothing is asked of the
// service and nothing is kept.
func TestConnectInACheckoutThatRoutesTheSameNameIsRefusedBeforeTheKey(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	const machine = `{"oracle":{"judgements":{"duplicate-match":"shadow:local-server/earlier-model"}}}`
	writeMachineConfig(t, machine)
	if err := os.MkdirAll(".abcd", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(".abcd", "config.json"), []byte(`{"oracle":{"judgements":{"duplicate-match":"host"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	base, calls, _ := fakeProvider(t, 200, completionReply("later-model"))
	f := atTerminal(t, connectKey, nil)
	_, stderr, err, code := runConnect(t, "", "local-server", "--base-url", base, "--model", "later-model", "--home", "abcd")
	if code != 2 || err == nil {
		t.Fatalf("exit %d, %v\n%s", code, err, stderr)
	}
	if calls.Load() != 0 || f.reads != 0 || machineConfig(t) != machine {
		t.Errorf("%d call(s), %d key read(s), config %q", calls.Load(), f.reads, machineConfig(t))
	}
	if _, serr := os.Lstat(abcdhome.Path(os.Getenv("HOME"), credential.StoreFileName)); !errors.Is(serr, fs.ErrNotExist) {
		t.Errorf("a key store was written: %v", serr)
	}
}

// With a home abcd will not use (one inside a working tree that is not the
// person's), a setup is refused with no key read and no request sent,
// whatever the key's home.
func TestConnectWithNoUsableHomeAsksAndCallsNothing(t *testing.T) {
	for _, home := range []string{"abcd", "keychain", "external", "none"} {
		t.Run(home, func(t *testing.T) {
			hermeticEnv(t)
			tree := t.TempDir()
			inside := filepath.Join(tree, "h")
			for _, d := range []string{filepath.Join(tree, ".git"), inside} {
				if err := os.MkdirAll(d, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			t.Chdir(tree)
			t.Setenv("HOME", inside)
			t.Setenv("ABCD_TEST_PROVIDER_KEY", connectKey)
			base, calls, _ := fakeProvider(t, 200, completionReply("m"))
			f := atTerminal(t, connectKey, nil)
			args := []string{"local-server", "--base-url", base, "--model", "m", "--home", home}
			if home == "external" {
				args = append(args, "--env", "ABCD_TEST_PROVIDER_KEY")
			}
			_, stderr, err, code := runConnect(t, "", args...)
			if code != 2 || err == nil || !strings.Contains(err.Error(), "HOME") {
				t.Fatalf("exit %d, %v\n%s", code, err, stderr)
			}
			if calls.Load() != 0 || f.reads != 0 {
				t.Errorf("%d call(s), %d key read(s) for a setup that cannot be kept", calls.Load(), f.reads)
			}
			if left, _ := os.ReadDir(inside); len(left) != 0 {
				t.Errorf("something was written under the refused home: %v", left)
			}
		})
	}
}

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
