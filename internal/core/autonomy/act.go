package autonomy

import (
	"errors"
	"fmt"
	"regexp"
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
	"held-push", "other-reserved",
}

var (
	// ErrActRequired is a step queued with no act class while the technical
	// facilitator is on auto.
	ErrActRequired = errors.New("autonomy: the technical facilitator is on auto, so a step is queued only for an act reserved to the person, named with --act (" + strings.Join(Acts, ", ") + "); a technical or product question is settled with `abcd decide`, not queued")
	// ErrActUnknown is an act class outside Acts.
	ErrActUnknown = errors.New("autonomy: the act class is not one of the person's")
	// ErrActOtherUnnamed is a step queued as other-reserved whose words name
	// neither a command page nor a brief invariant.
	ErrActOtherUnnamed = errors.New("autonomy: an other-reserved step must name the command page or the brief invariant that makes the act the person's")
)

// namesAuthority matches a step's words that name a command page (a .md path,
// or the word page) or a brief invariant.
var namesAuthority = regexp.MustCompile(`(?i)\.md\b|\bpage\b|\binvariants?\b`)

// checkAct judges the act class a step is queued under: "" is allowed unless
// required (facilitator.mode auto), and any other value must be in Acts. The
// catch-all class other-reserved is the act a command page or a brief
// invariant names as the person's, so its step must name that page or
// invariant.
func checkAct(act, step string, required bool) error {
	switch {
	case act == "" && required:
		return ErrActRequired
	case act == "":
		return nil
	case !slices.Contains(Acts, act):
		return fmt.Errorf("%w: %q; the classes are %s", ErrActUnknown, act, strings.Join(Acts, ", "))
	case act == "other-reserved" && !namesAuthority.MatchString(step):
		return ErrActOtherUnnamed
	}
	return nil
}
