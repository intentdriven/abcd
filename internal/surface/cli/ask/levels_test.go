package ask

import (
	"errors"
	"slices"
	"testing"

	"github.com/intentdriven/abcd/internal/term"
)

func putLevels(t *testing.T, l LevelsList) *put {
	t.Helper()
	return putAt(t, 80, 24, Terminal{Mode: term.Ansi16}, func(tm Terminal) ([]string, string, error) {
		levels, at, err := tm.PutLevels(l)
		return levels, string(rune('0' + at)), err
	})
}

func twoModels() LevelsList {
	return LevelsList{Title: "How much should each model think?", Strong: "think", Rows: []LevelRow{
		{Label: "Opus 5.5", Levels: []string{"low", "medium", "high", "max"}, At: "high"},
		{Label: "Plain", Levels: nil},
		{Label: "Ornith", Levels: []string{"off", "on"}, At: "on"},
	}}
}

const keyRight, keyLeft = "\x1b[C", "\x1b[D"

const levelKeys = "  ESC back   ↑↓ choose   ←→ level   ENTER done"

// TestTheLevelsListCyclesOnlyWhatARowTakesAndSkipsARowWithNone: the cursor's level
// is in arrows, LEFT and RIGHT cycle the row's own levels and wrap, a row with no
// control says so and is passed over, and ENTER answers every row's level.
func TestTheLevelsListCyclesOnlyWhatARowTakesAndSkipsARowWithNone(t *testing.T) {
	p := putLevels(t, twoModels())
	p.shows("  How much should each model think?", "", "  › Opus 5.5   ‹ high ›", "    Plain      not available", "    Ornith     on", "", levelKeys)
	p.press(keyRight)
	p.shows("  How much should each model think?", "", "  › Opus 5.5   ‹ max ›", "    Plain      not available", "    Ornith     on", "", levelKeys)
	p.press(keyRight)
	p.shows("  How much should each model think?", "", "  › Opus 5.5   ‹ low ›", "    Plain      not available", "    Ornith     on", "", levelKeys)
	p.press(keyLeft, keyLeft, keyLeft)
	p.press(keyDown)
	p.shows("  How much should each model think?", "", "    Opus 5.5   medium", "    Plain      not available", "  › Ornith     ‹ on ›", "", levelKeys)
	p.press(keyRight)
	p.press(keyDown, keyUp, keyUp)
	p.end(keyEnter)
	if p.err != nil || !slices.Equal(p.chosen, []string{"medium", "", "off"}) {
		t.Errorf("answered %v, %v; want medium, none, off", p.chosen, p.err)
	}
}

// ESC keeps every level and the row the cursor was on; a list of rows with none
// takes ENTER and answers none.
func TestTheLevelsListKeepsLevelsOnEscapeAndTakesEnterWithNone(t *testing.T) {
	p := putLevels(t, twoModels())
	p.press(keyDown, keyRight)
	p.end(keyEsc)
	if !errors.Is(p.err, ErrBack) || !slices.Equal(p.chosen, []string{"high", "", "off"}) || p.at != "2" {
		t.Errorf("ESC left %v at %q with %v", p.chosen, p.at, p.err)
	}
	none := LevelsList{Title: "How much should each model think?", Rows: []LevelRow{{Label: "Plain"}}}
	p = putLevels(t, none)
	p.shows("  How much should each model think?", "", "    Plain   not available", "", levelKeys)
	p.press(keyLeft, keyRight, keyDown)
	p.end(keyEnter)
	if p.err != nil || !slices.Equal(p.chosen, []string{""}) {
		t.Errorf("a list of none answered %v, %v", p.chosen, p.err)
	}
}
