package checklist_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// tracked_told_test.go — the refusal that prints a command to untrack a file
// says, ahead of the command, what running it does with what the file holds.
func TestTheUntrackCommandComesWithWhatItDoes(t *testing.T) {
	files := []string{oldRel, liveRel, mirrorRel, checklist.UntoldRelPath, checklist.DroppedHeadsRelPath}
	// The top of the working tree, and a root whose name the command has to
	// spell out byte by byte.
	for _, sub := range []string{"", "a$b"} {
		for _, rel := range files {
			t.Run(sub+" "+rel, func(t *testing.T) {
				repo, root := gitCheckout(t, sub)
				entry := rel
				if sub != "" {
					entry = sub + "/" + rel
				}
				indexOnly(t, repo, entry)
				err := addEntry(root, "added")
				if !errors.Is(err, checklist.ErrTracked) {
					t.Fatalf("a write = %v, want ErrTracked", err)
				}
				before, _, found := strings.Cut(err.Error(), "`")
				if !found {
					t.Fatalf("no command: %v", err)
				}
				for _, want := range []string{"need not be of your making", "taken as one written here", "a person reads it and decides"} {
					if !strings.Contains(before, want) {
						t.Errorf("before the command the refusal does not say %q: %v", want, err)
					}
				}
			})
		}
	}
}
