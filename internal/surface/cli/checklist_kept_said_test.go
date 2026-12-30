package cli

import (
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// checklist_kept_said_test.go — what is said of files kept beside the list is
// what happened, and once (iss-2612241040232726).

// keptOnRecord lays a kept file and, in the record, what it is.
func keptOnRecord(t *testing.T, root, kind, name, id string) {
	t.Helper()
	for rel, data := range map[string]string{
		".abcd/.work.local/" + name: "{}",
		".abcd/.work.local/checklist.untold.json": `{"schema":"abcd/checklist-untold/v1","files":[{"name":"` + name +
			`","kind":"` + kind + `","ids":[` + id + `]}]}`,
	} {
		if err := os.WriteFile(checklistPath(root, rel), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTheSummaryDoesNotSayTwoFilesDifferedWhereNoneDid(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Build the verbs")
	keptOnRecord(t, root, "saved", "checklist.taken-20261226T000000Z.json", "")
	out, errs, code := runChecklist(t)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if said := out + errs; strings.Contains(said, "differed") || !strings.Contains(said, "kept beside") {
		t.Errorf("the summary says:\n%s", said)
	}
}

func TestASessionStartSaysThePassedOverTipsOnce(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Build the verbs")
	keptOnRecord(t, root, "differed", "checklist.kept-20261226T000000Z.json", `"build-the-verbs"`)
	if err := os.WriteFile(checklistPath(root, ".abcd/.work.local/checklist.dropped-heads.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	// The list itself fails, so the context carries the reader's reason.
	if err := os.WriteFile(checklistPath(root, ".abcd/.work.local/checklist.live.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	text, errs := startPart(root, 1<<20)
	if !strings.Contains(text, "so no tip holds") {
		t.Fatalf("the context does not carry the reason: %q", text)
	}
	if strings.Contains(errs, checklist.TipsPassedOverLine) {
		t.Errorf("said a second time on stderr: %q", errs)
	}
}
