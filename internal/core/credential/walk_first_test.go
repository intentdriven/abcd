package credential

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// A walkthrough that could not store what it verifies makes no verification
// call: every reason the write has before a value is sent anywhere is met
// first, so nobody pays for a call whose credential is then not kept.

func TestWalkRefusesWhatItCouldNotStoreBeforeTheCall(t *testing.T) {
	abcd := Choice{Home: HomeABCD, Value: secretValue}
	keychain := Choice{Home: HomeKeychain, Value: secretValue}
	external := Choice{Home: HomeExternal, Pointer: Pointer{Env: "ABCD_TEST_TOKEN_A"}}
	link := func(t *testing.T, home string) {
		if err := os.Symlink(t.TempDir(), abcdhome.Path(home)); err != nil {
			t.Fatal(err)
		}
	}
	for name, tc := range map[string]struct {
		choices []Choice
		prepare func(t *testing.T, home string) string // returns the home to use
		want    string
	}{
		"no home": {[]Choice{abcd, keychain, external}, func(*testing.T, string) string { return "" }, "unresolved"},
		"~/.abcd.noindex is a link": {[]Choice{abcd, keychain, external}, func(t *testing.T, home string) string {
			link(t, home)
			return home
		}, "symlink"},
		"the index's lock is a link": {[]Choice{abcd, keychain, external}, func(t *testing.T, home string) string {
			if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(t.TempDir(), "x"), abcdhome.Path(home, indexLockFileName)); err != nil {
				t.Fatal(err)
			}
			return home
		}, "not a regular file"},
		"the index's lock cannot be opened": {[]Choice{abcd, keychain, external}, func(t *testing.T, home string) string {
			if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(abcdhome.Path(home, indexLockFileName), nil, 0o400); err != nil {
				t.Fatal(err)
			}
			return home
		}, "cannot be opened"},
		"others can write in the folder": {[]Choice{abcd, keychain, external}, func(t *testing.T, home string) string {
			if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(abcdhome.Path(home), 0o777); err != nil {
				t.Fatal(err)
			}
			return home
		}, "can be written by every account"},
		"the home is read-only": {[]Choice{abcd, keychain, external}, func(t *testing.T, home string) string {
			if err := os.Chmod(home, 0o500); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(home, 0o700) })
			return home
		}, "cannot be written"},
		"the abcd home is in a working tree": {[]Choice{abcd}, func(t *testing.T, home string) string {
			if err := os.MkdirAll(filepath.Join(home, ".git"), 0o700); err != nil {
				t.Fatal(err)
			}
			return home
		}, "git working tree"},
		"no keychain tool": {[]Choice{keychain}, func(t *testing.T, home string) string {
			withNoKeychain(t)
			return home
		}, "keychain home needs"},
		"the keychain holds another value": {[]Choice{keychain}, func(t *testing.T, home string) string {
			if err := keychainStore("svc", "another-value-0123456789"); err != nil {
				t.Fatal(err)
			}
			return home
		}, "already holds a value"},
		"a value too long for the keychain": {[]Choice{{Home: HomeKeychain, Value: strings.Repeat("k", 2100)}}, func(t *testing.T, home string) string {
			return home
		}, "too long"},
		"a pointer the index refuses": {[]Choice{{Home: HomeExternal, Pointer: Pointer{Env: scannedName}}}, func(t *testing.T, home string) string {
			t.Setenv(scannedName, secretValue)
			return home
		}, "secret scanner"},
	} {
		for _, c := range tc.choices {
			t.Run(name+", "+c.Home, func(t *testing.T) {
				withFakeKeychain(t, keychainMacOS)
				t.Setenv("ABCD_TEST_TOKEN_A", secretValue)
				home := tc.prepare(t, t.TempDir())
				calls := 0
				_, err := Walk(context.Background(), home, testService(func(context.Context, string) error {
					calls++
					return nil
				}), c)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("Walk = %v, want a refusal saying %q", err, tc.want)
				}
				if calls != 0 {
					t.Errorf("the value was verified %d time(s) for a credential that cannot be stored", calls)
				}
				if err != nil && strings.Contains(err.Error(), secretValue) {
					t.Error("the refusal carries the value")
				}
			})
		}
	}
}

// scannedName is a variable's name the index's scanner reads as a secret.
var scannedName = "AKIA" + strings.Repeat("Q", 16)
