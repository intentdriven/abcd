package cli

import (
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// checklist_kept_said_test.go — what is said of files kept beside the list is
// what happened, and once (iss-2612241040232726).

// keptOnRecord lays a kept file and the record's bytes beside the list.
func keptOnRecord(t *testing.T, root, record string) {
	t.Helper()
	for rel, data := range map[string]string{
		".abcd/.work.local/checklist.kept-20261226T000000Z.json": "{}",
		".abcd/.work.local/checklist.untold.json":                record,
	} {
		if err := os.WriteFile(checklistPath(root, rel), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

const savedRecord = `{"schema":"abcd/checklist-untold/v1","ids":[],"files":[],"held":[".abcd/.work.local/checklist.kept-20261226T000000Z.json"]}`

const differedRecord = `{"schema":"abcd/checklist-untold/v1","ids":["build-the-verbs"],"files":[".abcd/.work.local/checklist.kept-20261226T000000Z.json"]}`

func TestTheSummaryDoesNotSayTwoFilesDifferedWhereNoneDid(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Build the verbs")
	keptOnRecord(t, root, savedRecord)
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
	keptOnRecord(t, root, differedRecord)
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
