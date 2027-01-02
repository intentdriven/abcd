package ahoy

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/identity"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// The files that name the committed identity pin are listed before setup moves
// it, and again once it has, since each may now say something untrue
// (iss-2612301119086027). abcd edits none of them.

const (
	// identityNamesAsked and identityNamesReported are how many files the
	// question and the report name before counting the rest.
	identityNamesAsked    = 3
	identityNamesReported = 20
	// identityGrepBytes bounds what is read of git's answer.
	identityGrepBytes = 64 << 10
)

// identitySearch is what the search for files that name the pin gave: the
// files, or why there is no list of them.
type identitySearch struct {
	files []string
	// failed: git did not answer. long: it answered more than abcd reads, so
	// no name of it is shown, a name cut short among them.
	failed, long bool
}

// identityPinMentions searches the tracked files for ones that name the pin,
// the pin itself aside.
func identityPinMentions(cwd string) identitySearch {
	out, err := gitutil.RunCappedBytes(cwd, identityGrepBytes, "grep", "-l", "-z", "-I", "-F", "-e", identity.LegacyPinRelPath)
	var exit *exec.ExitError
	switch {
	case errors.Is(err, gitutil.ErrOverCap):
		return identitySearch{long: true}
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		return identitySearch{} // git's answer for no match
	case err != nil:
		return identitySearch{failed: true}
	}
	return identitySearch{files: slices.DeleteFunc(strings.Split(string(out), "\x00"), func(f string) bool {
		return f == "" || f == identity.LegacyPinRelPath
	})}
}

// identityNotSearched and identityTooMany are the move question's sentences
// where it has no list of files to show. Its short form keeps them
// (BriefQuestion).
const (
	identityNotSearched = "abcd could not search the tracked files for ones that name that file, so check them yourself."
	identityTooMany     = "More tracked files name that file than abcd could read, so search for them yourself."
)

// identityMentionsAsked is the part of the move question that names files, or
// says why it cannot, or "" where no file does.
func identityMentionsAsked(s identitySearch) string {
	switch {
	case s.failed:
		return "\n" + identityNotSearched
	case s.long:
		return "\n" + identityTooMany
	case len(s.files) == 0:
		return ""
	}
	files := s.files
	var b strings.Builder
	b.WriteString("\nThese tracked files name that file, and abcd edits none of them:")
	shown := min(len(files), identityNamesAsked)
	for _, f := range safeNames(files[:shown], 60) {
		b.WriteString("\n  " + f)
	}
	if more := len(files) - shown; more > 0 {
		fmt.Fprintf(&b, "\n  and %d more", more)
	}
	return b.String()
}

// identityMentionsNote is what the report says once the pin is gone, or "".
// Each name is the repository's text, so it is quoted apart from abcd's words.
func identityMentionsNote(s identitySearch) string {
	gone := identity.LegacyPinRelPath + ", which setup removed"
	switch {
	case s.failed:
		return "abcd could not search the tracked files for ones that name " + gone + ", so check them yourself."
	case s.long:
		return "More tracked files name " + gone + ", than abcd could read, so search for them yourself."
	case len(s.files) == 0:
		return ""
	}
	names := safeNames(s.files, 0)
	for i := range names {
		names[i] = strconv.Quote(names[i])
	}
	return "These tracked files still name " + gone + ", so check what they say: " + named(names, identityNamesReported) + "."
}

// IdentityMentionsInFull is every file the move question's list leaves some of
// out, and nothing for another question or a list shown whole.
func IdentityMentionsInFull(id, cwd string) []question.Block {
	if id != LegacyPinGapID {
		return nil
	}
	files := identityPinMentions(cwd).files
	if len(files) <= identityNamesAsked {
		return nil
	}
	return []question.Block{
		{Kind: question.KindParagraph, Text: "These tracked files name " + identity.LegacyPinRelPath + ", and abcd edits none of them:"},
		{Kind: question.KindList, Items: safeNames(files, 0)},
	}
}
