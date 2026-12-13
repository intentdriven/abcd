package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/board"
	"github.com/intentdriven/abcd/internal/core/reflect"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// retrospectivesNamed is how many owed releases a board line names before it
// counts the rest.
const retrospectivesNamed = 3

// boardRetrospectives is each release of a managed checkout whose
// retrospective is owed, newest first (reflect.Owed, iss-2612130843545293),
// nil where none is. A store that cannot be read is said on stderr and drawn
// as no line.
func boardRetrospectives(cwd string, stderr io.Writer) []string {
	root, err := gitutil.CheckoutRoot(cwd, statuslineStore)
	if err != nil || !ahoy.Managed(root) {
		return nil
	}
	owed, err := reflect.Owed(root)
	if err != nil {
		fmt.Fprintf(stderr, "abcd: the retrospectives owed are not read — %s; `abcd reflect <release-tag>` names the same refusal\n",
			wholeField(summaryFrame(stderr, false), fsutil.RedactHome(err.Error())))
		return nil
	}
	return owed
}

// retrospectivesText names the owed releases, the newest few and a count of
// the rest.
func retrospectivesText(owed []string) string {
	named := owed[:min(len(owed), retrospectivesNamed)]
	text := strings.Join(named, ", ")
	if n := len(owed) - len(named); n > 0 {
		text += fmt.Sprintf(" and %d more", n)
	}
	return termsafe.SanitizeLine(text)
}

// retrospectivesCommand opens the newest owed release's retrospective.
func retrospectivesCommand(owed []string) string {
	return "abcd reflect " + termsafe.SanitizeLine(owed[0])
}

// retrospectivesWarning is the summary's line for the owed retrospectives,
// in both views: the releases and the command that opens the newest.
func retrospectivesWarning(owed []string) []summary.Warning {
	if len(owed) == 0 {
		return nil
	}
	text := "Retrospective owed: "
	if len(owed) > 1 {
		text = fmt.Sprintf("%d retrospectives owed: ", len(owed))
	}
	return []summary.Warning{{Text: text + retrospectivesText(owed), Sub: retrospectivesCommand(owed)}}
}

// retrospectivesRow is the full board's line for them, or nil for none.
func retrospectivesRow(owed []string) *board.Row {
	if len(owed) == 0 {
		return nil
	}
	return &board.Row{Label: "reflect", Text: "owed for " + retrospectivesText(owed) + " — `" + retrospectivesCommand(owed) + "`"}
}
