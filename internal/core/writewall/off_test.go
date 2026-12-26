package writewall

import (
	"errors"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

func TestOnlyThePersonsOwnSettingTurnsProtectionOff(t *testing.T) {
	for _, c := range []struct {
		name, config string
		off, noted   bool
	}{
		{"no file", "", false, false},
		{"off", `{"protect":{"off":true}}`, true, false},
		{"on", `{"protect":{"off":false}}`, false, false},
		{"not true or false", `{"protect":{"off":"yes"}}`, false, true},
		{"a key nothing reads", `{"protect":{"off":true,"of":true}}`, false, true},
		{"not JSON", `{`, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			// HOME names another folder, whose file counts for nothing.
			home := standIn(t)
			accountIs(t, home, nil)
			other := standIn(t)
			t.Setenv("HOME", other)
			put(t, abcdhome.Path(other, "config.json"), `{"protect":{"off":true}}`)
			if c.config != "" {
				put(t, abcdhome.Path(home, "config.json"), c.config)
			}
			off, note := Off()
			if off != c.off || (note != "") != c.noted {
				t.Errorf("off %v note %q, want off %v, a note %v", off, note, c.off, c.noted)
			}
		})
	}
}

// accountIs names home as the account database's answer.
func accountIs(t *testing.T, home string, err error) {
	t.Helper()
	prev := AccountHome
	AccountHome = func() (string, error) { return home, err }
	t.Cleanup(func() { AccountHome = prev })
}

func TestProtectionStaysOnWithNoAccountHome(t *testing.T) {
	accountIs(t, "", errors.New("no entry"))
	if off, note := Off(); off || note == "" {
		t.Errorf("off %v note %q, want protection on and a note", off, note)
	}
}
