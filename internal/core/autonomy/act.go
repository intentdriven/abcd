package autonomy

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Acts is the set of classes of act reserved to the person, the ones the away
// block lists. While facilitator.mode is auto a step is queued only under one
// of them (iss-2612201903496156): a technical or product question is the
// session's to settle with `abcd decide`, not the person's to be handed.
var Acts = []string{
	"embargo-approve", "publish", "outward", "delete", "own-settings", "secret",
	"money", "ruleset", "browser", "dependency", "release-signoff", "decision-review",
	"held-push",
}

var (
	// ErrActRequired is a step queued with no act class while the technical
	// facilitator is on auto.
	ErrActRequired = errors.New("autonomy: the technical facilitator is on auto, so a step is queued only for an act reserved to the person, named with --act (" + strings.Join(Acts, ", ") + "); a technical or product question is settled with `abcd decide`, not queued")
	// ErrActUnknown is an act class outside Acts.
	ErrActUnknown = errors.New("autonomy: the act class is not one of the person's")
)

// CheckAct judges the act class a step is queued under: "" is allowed unless
// required (facilitator.mode auto), and any other value must be in Acts.
func CheckAct(act, step string, required bool) error {
	switch {
	case act == "" && required:
		return ErrActRequired
	case act == "":
		return nil
	case !slices.Contains(Acts, act):
		return fmt.Errorf("%w: %q; the classes are %s", ErrActUnknown, act, strings.Join(Acts, ", "))
	}
	return nil
}
