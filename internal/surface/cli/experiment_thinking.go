package cli

// experiment_thinking.go is the Thinking step (itd-2612141509467149,
// spc-2612160118357936 step 23): a row for each model the experiment runs, the
// reviewer first, each with the level it thinks at. The levels a route takes are
// the runner's table, asked through core/experiment; this keeps what the person
// set and words it.

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/intentdriven/abcd/internal/core/experiment"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// thinker is one row of the Thinking step: a model in a role.
type thinker struct {
	role   matrix.Role
	name   string
	answer experiment.ModelAnswer
}

// thinkers are the models the experiment runs, the reviewer first, then each
// builder in the order the models are listed.
func (x *experimentScreens) thinkers() []thinker {
	var out []thinker
	pick := func(role matrix.Role, models []string) {
		for _, m := range x.models {
			if !slices.Contains(models, m.Model) {
				continue
			}
			if a, err := experiment.ChosenModel(m, role); err == nil {
				out = append(out, thinker{role: role, name: m.Name, answer: a})
			}
		}
	}
	if !x.unreviewed() {
		pick(matrix.RoleReviewer, x.answer[expReviewer].chosen)
	}
	pick(matrix.RoleBuilder, x.answer[expBuilders].chosen)
	return out
}

// levelKey is the key a level is kept under: a model's level belongs to its role.
func levelKey(t thinker) string { return string(t.role) + "|" + t.answer.Model }

// levelsOf is the levels t's route takes, read once.
func (x *experimentScreens) levelsOf(t thinker) []string {
	key := t.answer.Runner + "|" + t.answer.Model
	if l, ok := x.levelsFor[key]; ok {
		return l
	}
	if x.levelsFor == nil {
		x.levelsFor = map[string][]string{}
	}
	x.levelsFor[key] = x.host.Levels(t.answer)
	return x.levelsFor[key]
}

// levelFor is the level t thinks at: the one set for it where its route still
// takes it, else the level its role starts on.
func (x *experimentScreens) levelFor(t thinker) string {
	levels := x.levelsOf(t)
	if l, ok := x.levels[levelKey(t)]; ok && slices.Contains(levels, l) {
		return l
	}
	return experiment.StartLevel(levels, t.role)
}

// askThinking asks the Thinking step.
func (x *experimentScreens) askThinking(step string) error {
	rows := x.thinkers()
	l := ask.LevelsList{Title: "How much should each model think?", Strong: "think"}
	for _, t := range rows {
		role := "builder"
		if t.role == matrix.RoleReviewer {
			role = "reviewer"
		}
		l.Rows = append(l.Rows, ask.LevelRow{Label: termsafe.SanitizeLine(t.name) + " (" + role + ")", Levels: x.levelsOf(t), At: x.levelFor(t)})
	}
	was := x.answer[step]
	l.Cursor, _ = strconv.Atoi(was.at)
	levels, cur, err := x.terminal(step).PutLevels(l)
	if err == nil || err == ask.ErrBack {
		if x.levels == nil {
			x.levels = map[string]string{}
		}
		for i, t := range rows {
			x.levels[levelKey(t)] = levels[i]
		}
		x.keep(step, stepAnswer{chosen: levels, at: strconv.Itoa(cur), given: was.given || err == nil})
	}
	return err
}

// thinkingWords is the level of each model in a plan: "reviewer high, builders
// medium" where the builders think alike, "set per model" where they do not.
func (x *experimentScreens) thinkingWords() string {
	var reviewer string
	var builders []string
	var some, all = false, true
	for _, t := range x.thinkers() {
		l := x.levelFor(t)
		some, all = some || l != "", all && l != ""
		if t.role == matrix.RoleReviewer {
			reviewer = l
		} else if !slices.Contains(builders, l) {
			builders = append(builders, l)
		}
	}
	switch {
	case !some:
		return "none to set"
	case !all || len(builders) > 1:
		return "set per model"
	case reviewer == "":
		return fmt.Sprintf("builders %s", builders[0])
	}
	return fmt.Sprintf("reviewer %s, builders %s", reviewer, builders[0])
}
