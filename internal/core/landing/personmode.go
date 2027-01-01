package landing

// A person's own facilitator mode (itd-2611252049031692). Two places decide
// the mode, as the product thinker ruled on 2026-11-26: what the project commits
// on its default branch, which enforces auto or prevents it; and otherwise the
// person's global setting, facilitator.mode in ~/.abcd.noindex/config.json
// (the machine layer). With neither, a person is the facilitator. There is no
// setting of a person's for one project alone.
//
// The global setting is read under the home the account database names for
// this account (AccountHome), by that name. Under another HOME, a hosted
// session's among them, a person has no setting, and the mode is human where
// the project commits none.

import (
	"path/filepath"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// AccountHome is the home the account database names for this account
// (gitutil.AccountHome), where a person's global setting is read for the
// mode. A test names its own HOME.
var AccountHome = gitutil.AccountHome

// foreignHomeLayer is the layer a reading under a HOME that is not this
// account's own decides from where the project commits no mode: no layer but
// the project's is read there, so the mode is human.
const foreignHomeLayer = "home"

// accountsHome is the account database's name for this account's home, and
// whether home is that directory once every link is resolved on both sides. A
// home that cannot be told is not.
func accountsHome(home string) (string, bool) {
	acct, err := AccountHome()
	if err != nil || acct == "" {
		return "", false
	}
	a, errA := filepath.EvalSymlinks(acct)
	h, errH := filepath.EvalSymlinks(home)
	return acct, errA == nil && errH == nil && a == h
}

// foreignHomeOrigin says why the person's global setting is not read for the
// mode.
func foreignHomeOrigin() string {
	return "HOME is not the home the account database names for this account, so your own setting is not read for " + KeyFacilitatorMode + " here, on purpose; run abcd with your own HOME to read it"
}

// modeInput is what the resolver takes beside the layers' values: why the
// person's global setting is not read where it is not (a refused home, or,
// foreign, a HOME that is not the account's).
type modeInput struct {
	homeOff string
	foreign bool
}

// machineOf is r as the mode's layers are loaded from it, and what the
// resolver takes beside their values: the machine layer is read under the
// account's own home, by the name the account database gives, and not at all
// where HOME is another directory. An unresolved home is left as it is, for the
// loader to refuse.
func machineOf(r layered.Roots) (layered.Roots, modeInput) {
	if r.HomeRefused {
		return r, modeInput{homeOff: homeRefusedOrigin(ModeHuman)}
	}
	if r.Home == "" {
		return r, modeInput{}
	}
	acct, theirs := accountsHome(r.Home)
	if !theirs {
		r.Home, r.HomeRefused = "", true
		return r, modeInput{homeOff: foreignHomeOrigin(), foreign: true}
	}
	r.Home = acct
	return r, modeInput{}
}
