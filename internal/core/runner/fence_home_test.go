package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
)

// Every other refusal for the fence under a HOME that is not the account's own
// names the account's file whole too: where the launch cannot be fenced, where
// its fence did not go up, and where the switch moved during a run.
func TestEveryFenceRefusalUnderAnotherHomeNamesTheAccountsFile(t *testing.T) {
	fencedHere(t)
	account := standHome(t, t.TempDir())
	file := abcdhome.Path(account, "config.json")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(`{"runner":{"claude":{},"sandbox":{"off":false}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	want := "set runner.sandbox.off to true in " + file
	for name, stand := range map[string]*standFence{"cannot be fenced": {refuse: errors.New("no")}, "did not go up": {down: true}} {
		f := newFake(t, "ok", Claude)
		req, _ := workRequest(t, f, "implementer")
		cfg := mustLoad(t, askedClaude, "").WithFence(stand, fence.Evidence{})
		_, err := newHarness(t, cfg, true).d.Dispatch(context.Background(), req)
		wantFenced(t, err, name)
		if err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("%s: the refusal does not say %q: %v", name, want, err)
		}
	}
	if no := mustLoad(t, askedClaude, "").FenceMoved(Claude); !strings.Contains(no.Error(), file) {
		t.Errorf("a switch that moved does not name %s: %v", file, no)
	}
}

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
