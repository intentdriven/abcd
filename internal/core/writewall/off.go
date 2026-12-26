package writewall

import (
	"fmt"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// AccountHome is the home the account database names for this account, where
// the person's protect.off is read. A test names its own.
var AccountHome = gitutil.AccountHome

// OffKey is the person's own setting that turns the wall off.
const OffKey = "protect.off"

// Off reports whether the person has turned protection off. It is read from
// their machine configuration alone, never from a repository, which would
// otherwise unprotect the person's files for itself; and under the home the
// account database names, never HOME, since a drive's stage runs under a home
// of its own and a HOME pointed elsewhere holds files that are not the
// person's. A file that cannot be read, or a value that is not true or false,
// leaves protection on, and the note says so.
func Off() (bool, string) {
	home, err := AccountHome()
	if err != nil || home == "" {
		return false, "the account database names no home for this account, so " + OffKey + " is not read and protection stays on"
	}
	roots, _ := layered.MachineRoots(home)
	note := func(err error) string {
		return fmt.Sprintf("%s cannot be read for %s (%v), so protection stays on", layered.Config.MachineOrigin(), OffKey, err)
	}
	stack, err := layered.Load(layered.Config, roots)
	if err != nil {
		return false, note(err)
	}
	if err := stack.Claim("protect", "off"); err != nil {
		return false, note(err)
	}
	v, err := layered.Get(stack, OffKey, false, nil)
	if err != nil {
		return false, note(err)
	}
	return v.V && v.Layer == layered.Machine, ""
}
