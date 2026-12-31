package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// A launch point that refuses under a HOME that is not the account's own names
// the account's file whole, and says to run with one's own HOME.
func TestALaunchPointRefusalUnderAnotherHomeNamesTheAccountsFile(t *testing.T) {
	account := t.TempDir()
	file := abcdhome.Path(account, "config.json")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(`{"runner":{"claude":{},"sandbox":{"off":false}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	accountIs(t, account)
	c := mustLoad(t, `{"runner":{"claude":{}}}`, "")
	no := c.word().refuse(Claude)
	if no == nil {
		t.Fatal("nothing was refused")
	}
	for _, want := range []string{
		"runner.sandbox.off is false in " + file,
		"set runner.sandbox.off to true in " + file,
		"with your own HOME",
	} {
		if !strings.Contains(no.Error(), want) {
			t.Errorf("the refusal does not say %q: %s", want, no.Error())
		}
	}
}
