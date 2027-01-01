package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// Under a HOME that is not the account's own, "~" names another file than the
// one that asks for the fence. The refusal names the account's file whole, and
// says to run with one's own HOME.
func TestARefusalUnderAnotherHomeNamesTheAccountsFile(t *testing.T) {
	seamFence(t, "darwin")
	buildRepo(t)
	writeMachineConfig(t, fenceMachine("implementer", ""))
	account := t.TempDir()
	file := abcdhome.Path(account, "config.json")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(fenceRunners("false")), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return account, nil }))
	code, text := runText("build", "itd-10")()
	if code != 2 {
		t.Fatalf("exit %d, want 2:\n%s", code, text)
	}
	for _, want := range []string{
		"runner.sandbox.off is false in " + file,
		"set runner.sandbox.off to true in " + file,
		"with your own HOME",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, text)
		}
	}
}
