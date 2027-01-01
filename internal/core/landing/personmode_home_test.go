package landing

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/layered"
)

// The person's setting is read under the home the account database names, by
// that name, and under any other HOME no file of theirs is read at all.
func TestTheModesMachineFileIsTheAccountsOwnByName(t *testing.T) {
	account, other := t.TempDir(), t.TempDir()
	link := filepath.Join(t.TempDir(), "home")
	if err := os.Symlink(account, link); err != nil {
		t.Fatal(err)
	}
	prev := AccountHome
	t.Cleanup(func() { AccountHome = prev })
	AccountHome = func() (string, error) { return account, nil }

	for _, home := range []string{account, link} {
		if r, in := machineOf(layered.Roots{Home: home}); r.Home != account || r.HomeRefused || in.foreign {
			t.Errorf("HOME %s: read under %q, %+v; want the account's own %s", home, r.Home, in, account)
		}
	}
	if r, in := machineOf(layered.Roots{Home: other}); r.Home != "" || !r.HomeRefused || !in.foreign || in.homeOff != foreignHomeOrigin() {
		t.Errorf("another HOME: read under %q, refused %v, %+v", r.Home, r.HomeRefused, in)
	}
}
