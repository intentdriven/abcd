package ahoy

import (
	"fmt"
	"slices"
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

// identityPinMentions lists the tracked files that name the pin, the pin
// itself aside. A git that answers nothing, or no match, lists none.
func identityPinMentions(cwd string) []string {
	out, err := gitutil.RunLimited(cwd, identityGrepBytes, "grep", "-l", "-z", "-I", "-F", "-e", identity.LegacyPinRelPath)
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(strings.Split(out, "\x00"), func(f string) bool {
		return f == "" || f == identity.LegacyPinRelPath
	})
}

// identityMentionsAsked is the part of the move question that names files, or
// "" for none.
func identityMentionsAsked(files []string) string {
	if len(files) == 0 {
		return ""
	}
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
func identityMentionsNote(files []string) string {
	if len(files) == 0 {
		return ""
	}
	return "These tracked files still name " + identity.LegacyPinRelPath + ", which setup removed, so check what they say: " +
		named(safeNames(files, 0), identityNamesReported) + "."
}

// IdentityMentionsInFull is every file the move question's list leaves some of
// out, and nothing for another question or a list shown whole.
func IdentityMentionsInFull(id, cwd string) []question.Block {
	if id != LegacyPinGapID {
		return nil
	}
	files := identityPinMentions(cwd)
	if len(files) <= identityNamesAsked {
		return nil
	}
	return []question.Block{
		{Kind: question.KindParagraph, Text: "These tracked files name " + identity.LegacyPinRelPath + ", and abcd edits none of them:"},
		{Kind: question.KindList, Items: safeNames(files, 0)},
	}
}
