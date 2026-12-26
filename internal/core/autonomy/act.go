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

// Matters is the two classes that queue a matter rather than an act: asked-for,
// where the person wished to be consulted, and critical. The question check
// takes them beside Acts (core/question's AskedFor and Critical), so while the
// person is away the queue takes them too.
var Matters = []string{"asked-for", "critical"}

// matterWords is the fewest words a matter's step gives its reason in.
const matterWords = 3

// Classes is every class a step may be queued under: Acts, then Matters.
func Classes() []string { return append(slices.Clone(Acts), Matters...) }

var (
	// ErrActRequired is a step queued with no act class while the technical
	// facilitator is on auto.
	ErrActRequired = errors.New("autonomy: the technical facilitator is on auto, so a step is queued only for an act reserved to the person, named with --act (" + strings.Join(Classes(), ", ") + "); a technical or product question is settled with `abcd decide`, not queued")
	// ErrActUnknown is a class outside Classes.
	ErrActUnknown = errors.New("autonomy: the act class is not one of the person's")
	// ErrActOtherUnnamed is a step queued as other-reserved whose words name
	// neither a command page nor a brief invariant.
	ErrActOtherUnnamed = errors.New("autonomy: an other-reserved step must name the command page or the brief invariant that makes the act the person's")
	// ErrActMatterUnsaid is a matter's step that does not give its reason.
	ErrActMatterUnsaid = errors.New("autonomy: the step does not give its reason: an asked-for step says what the person wanted a say in, and a critical step names the harm, as in \"the harm is lost work\", each in three words or more")
)

// namesAuthority matches a step's words that name a command page (a .md path,
// or the word page) or a brief invariant.
var namesAuthority = regexp.MustCompile(`(?i)\.md\b|\bpage\b|\binvariants?\b`)

// namesHarm matches the word a critical step names the harm with.
var namesHarm = regexp.MustCompile(`(?i)\bharm(s|ed|ful)?\b`)

// checkAct judges the act class a step is queued under: "" is allowed unless
// required (facilitator.mode auto), and any other value must be in Classes. A
// matter's step gives its reason, and a critical one names the harm. The
// catch-all class other-reserved is the act a command page or a brief
// invariant names as the person's, so its step must name that page or
// invariant.
func checkAct(act, step string, required bool) error {
	switch {
	case act == "" && required:
		return ErrActRequired
	case act == "":
		return nil
	case !slices.Contains(Classes(), act):
		return fmt.Errorf("%w: %q; the classes are %s", ErrActUnknown, act, strings.Join(Classes(), ", "))
	case slices.Contains(Matters, act) && len(strings.Fields(step)) < matterWords,
		act == "critical" && !namesHarm.MatchString(step):
		return ErrActMatterUnsaid
	case act == "other-reserved" && !namesAuthority.MatchString(step):
		return ErrActOtherUnnamed
	}
	return nil
}
