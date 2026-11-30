package statusline

// The prompts element (iss-2611300053442453): the host's approval prompts that
// met nobody at the terminal, as the hooks recorded them for the checkout's
// repository, counted on the row so the person sees an agent waiting on the
// host's prompt without running bare `abcd mode`, which lists them. It is on
// by default, in every view, never shed, and absent at zero, so a row with
// nothing waiting is the row spc-2611281205023617 approved.

import (
	"context"
	"strconv"
)

// PromptCounts are the host's approval prompts the hooks recorded for the
// checkout while nobody was at the terminal, within the window bare `abcd
// mode` lists them for: those the host said were waiting for an answer, and
// those abcd's hook refused.
type PromptCounts struct {
	Waiting int `json:"waiting"`
	Refused int `json:"refused"`
}

// PromptsRecorded reads the prompt counts for the repository at root, and a
// note, masked, for the front door's stderr when the record was refused. It is
// called inside the row's git share and must neither block past ctx nor fail
// the row: whatever it cannot read is zero counts.
//
// It is set by the front door (internal/surface/cli) rather than called here,
// because the record is the away store's (internal/core/autonomy), which
// reaches ahoy, and ahoy reads this package: the import would close a cycle,
// as it would for MergingMode. While it is nil the element drops silently.
var PromptsRecorded func(ctx context.Context, root string) (PromptCounts, string)

// promptsText is the prompts element: `2 prompts waited`, `1 prompt refused`,
// or both as `2 prompts waited, 1 refused`; "" with neither, which drops it.
// Both halves say what was recorded, never that a prompt waits now: abcd does
// not see a prompt being answered, and nothing clears a waiting entry, so a
// present tense would go on claiming one waits for the whole window after it
// was answered.
func promptsText(c PromptCounts) string {
	waiting, refused := max(c.Waiting, 0), max(c.Refused, 0)
	switch {
	case waiting > 0 && refused > 0:
		return promptsWaited(waiting) + ", " + strconv.Itoa(refused) + " refused"
	case waiting > 0:
		return promptsWaited(waiting)
	case refused > 0:
		return strconv.Itoa(refused) + " " + promptNoun(refused) + " refused"
	}
	return ""
}

// promptsWaited is `1 prompt waited` or `n prompts waited`.
func promptsWaited(n int) string {
	return strconv.Itoa(n) + " " + promptNoun(n) + " waited"
}

func promptNoun(n int) string {
	if n == 1 {
		return "prompt"
	}
	return "prompts"
}
