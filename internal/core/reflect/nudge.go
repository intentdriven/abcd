package reflect

import "fmt"

// Nudge is the one line a release cut prints when it is written (criterion 8,
// itd-24 decision 1): a retrospective for the release is owed, the commands
// that run and write it as the cut's closing step, and that the board names
// it until it is written (Owed, iss-2612130843545293). It gates nothing.
func Nudge(tag string) string {
	return fmt.Sprintf("A retrospective for %s is owed: once the release publishes, run /abcd:reflect %s "+
		"(abcd reflect interview %s in a plain Terminal) and file it with abcd reflect write; the board names it until it is written.", tag, tag, tag)
}
