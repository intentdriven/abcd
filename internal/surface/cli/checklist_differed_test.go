package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// checklist_differed_test.go — what is said when two checklist files hold an
// entry differently stays short however many there are, costs no open item its
// line, and goes to stderr where the context cannot carry it
// (iss-2612241040232726).

// differing lays two list files that hold n entries in different states, the
// last open of them open and the rest closed, with the folder at the old name
// not there.
func differing(t *testing.T, n, open int) string {
	t.Helper()
	root := checklistCheckout(t)
	for rel, states := range map[string][2]checklist.State{
		liveListRel:     {checklist.Done, checklist.Working},
		releasedListRel: {checklist.Dropped, checklist.Waiting},
	} {
		c := checklist.Checklist{Schema: checklist.Schema, UpdatedAt: "2099-01-01T10:00:00Z", UpdatedBy: testSessionID}
		for i := range n {
			state := states[0]
			if i >= n-open {
				state = states[1]
			}
			c.Items = append(c.Items, checklist.Item{ID: fmt.Sprintf("entry-%03d", i), Title: fmt.Sprintf("Entry %d", i), State: state})
		}
		data, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(checklistPath(root, rel), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestChecklistNamesAFewOfManyDifferingEntries(t *testing.T) {
	root := differing(t, 400, 3)
	for what, text := range map[string]string{
		"the read's reason": checklist.Read(root).Reason,
		"the write's line": checklist.Beside{IDs: manyIDs(400),
			Files: []string{".abcd/.work.local/checklist.kept-x.json"}}.Differed(),
	} {
		if len(text) > 600 || !strings.Contains(text, "entry-000") || !strings.Contains(text, "and 395 more") {
			t.Errorf("%s is %d bytes: %.700s", what, len(text), text)
		}
	}
	so := hookStart(t, root, "startup")
	for _, want := range []string{checklistIntro, "- [working] entry-399: Entry 399", "differed on entry-000,",
		"and 395 more", "checklist.kept-"} {
		if !strings.Contains(so, want) {
			t.Errorf("the start does not say %q:\n%.900s", want, so)
		}
	}
}

func manyIDs(n int) []string {
	ids := make([]string, n)
	for i := range ids {
		ids[i] = fmt.Sprintf("entry-%03d", i)
	}
	return ids
}

// startPart is the session start's checklist part within budget bytes.
func startPart(root string, budget int) (text, stderr string) {
	var errs bytes.Buffer
	text, _ = sessionStartChecklist(context.Background(), &errs, root, budget)
	return text, errs.String()
}

func TestChecklistDifferedLineNeverTakesAnOpenItemsPlace(t *testing.T) {
	// The room the whole list takes once the start has said its line.
	full, _ := startPart(differing(t, 8, 8), 1<<20)
	line := full[strings.Index(full, "The checklist files differed"):]
	budget := len(full) - len(line) + 10

	text, errs := startPart(differing(t, 8, 8), budget)
	if got := strings.Count(text, "- [working] "); got != 8 {
		t.Errorf("%d of 8 open items are shown:\n%s", got, text)
	}
	if strings.Contains(text, "differed on") || !strings.Contains(errs, "differed on entry-000") {
		t.Errorf("the line is not on stderr alone:\nstderr: %s\ncontext: %s", errs, text)
	}
}

func TestChecklistDifferedLineReachesStderrWhenNothingFits(t *testing.T) {
	text, errs := startPart(differing(t, 2, 2), 20)
	if strings.Contains(text, "differed on") || !strings.Contains(errs, "differed on entry-000, entry-001") ||
		!strings.Contains(errs, "checklist.kept-") {
		t.Errorf("stderr: %q\ncontext: %q", errs, text)
	}
}

// movedThenSpent is a deadline that passes as soon as the list has been moved.
type movedThenSpent struct {
	context.Context
	root string
}

func (c movedThenSpent) Err() error {
	if isBlocked(c.root) {
		return context.DeadlineExceeded
	}
	return nil
}

func TestChecklistDifferedLineReachesStderrWhenTheDeadlinePassesAfterTheMove(t *testing.T) {
	root := differing(t, 2, 2)
	var errs bytes.Buffer
	text, _ := sessionStartChecklist(movedThenSpent{context.Background(), root}, &errs, root, 9000)
	if !isBlocked(root) {
		t.Fatal("the list was not moved")
	}
	if text != "" || !strings.Contains(errs.String(), "differed on entry-000, entry-001") {
		t.Errorf("stderr: %q\ncontext: %q", errs.String(), text)
	}
}

// untoldWrite leaves a working copy as a write whose notice reached nobody
// leaves it: the store wrote, and nothing said so.
func untoldWrite(t *testing.T) string {
	t.Helper()
	root := differing(t, 2, 2)
	if _, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
		return res.Checklist, nil
	}); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestChecklistVerbsAndSessionStartSayWhatAWriteCouldNot(t *testing.T) {
	const want = "differed on entry-000, entry-001"
	t.Run("the reading verbs, until a write says it", func(t *testing.T) {
		root := untoldWrite(t)
		for range 2 {
			if out := mustChecklist(t, "--json"); !strings.Contains(out, want) {
				t.Fatalf("the list does not say %q:\n%s", want, out)
			}
		}
		_, errOut, code := runChecklist(t, "add", "Another")
		if code != 0 || strings.Count(errOut, want) != 1 || !strings.Contains(errOut, "checklist.kept-") {
			t.Fatalf("add: exit %d\n%s", code, errOut)
		}
		if out := mustChecklist(t, "--json"); strings.Contains(out, "differed") {
			t.Errorf("said again after a write said it (%s):\n%s", root, out)
		}
	})
	t.Run("a session start, once", func(t *testing.T) {
		root := untoldWrite(t)
		so := hookStart(t, root, "startup")
		if strings.Count(so, want) != 1 || !strings.Contains(so, "checklist.kept-") {
			t.Fatalf("the start does not say %q once:\n%s", want, so)
		}
		if so := hookStart(t, root, "resume"); strings.Contains(so, "differed") {
			t.Errorf("the next start says it again:\n%s", so)
		}
	})
}
