package cli

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// hook_checklist_said_test.go — what a session start says of the checklist, it
// says once, somewhere.

func TestSessionStartSaysAnUnreadableListThatDoesNotFit(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Land step three")
	writeFile(t, filepath.Join(root, filepath.FromSlash(checklist.FileRelPath)), "{ torn")
	writeFile(t, filepath.Join(root, filepath.FromSlash(checklist.LastGoodRelPath)), "{ torn")
	res := checklist.Read(root)
	if res.Source != checklist.FromNothing {
		t.Fatalf("the fixture still reads: %+v", res)
	}
	var se bytes.Buffer
	text, _ := sessionStartChecklist(context.Background(), &se, root, 10)
	if text != "" {
		t.Fatalf("the reason fits 10 bytes: %q", text)
	}
	if !strings.Contains(se.String(), res.Reason) {
		t.Errorf("nothing said of a list that does not read: stderr %q", se.String())
	}
}

// A move that could not be reversed names the kept files in its error, and the
// start says them again beside the list.
func TestSessionStartTellsTheKeptFilesOfAHalfUndoneMoveOnce(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Land step three")
	kept := checklist.Beside{IDs: []string{"land-step-three"},
		Files: []string{checklist.TierRelPath + "/checklist.kept-20261226T000000Z.json"}}
	said := strings.TrimSuffix(kept.Differed(), ".")
	prev := protectList
	protectList = func(context.Context, string) (checklist.Beside, error) {
		return kept, fmt.Errorf("checklist: the change was not written, and putting the files back failed as well. %s", said)
	}
	t.Cleanup(func() { protectList = prev })
	for name, budget := range map[string]int{"with room": 4000, "with no room": 10} {
		var se bytes.Buffer
		text, _ := sessionStartChecklist(context.Background(), &se, root, budget)
		if got := strings.Count(text+se.String(), "checklist.kept-20261226T000000Z.json"); got != 1 {
			t.Errorf("%s: the kept file is named %d times\ncontext: %q\nstderr: %q", name, got, text, se.String())
		}
		if !strings.Contains(se.String(), "putting the files back failed") {
			t.Errorf("%s: the failed move is not on stderr: %q", name, se.String())
		}
	}
}
