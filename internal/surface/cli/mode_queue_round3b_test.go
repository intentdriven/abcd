package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// TestModeQueuePrintsACarriedRecordsNoteOnce: on a lapsed record carrying an
// agent's close, the closing's lines already hold the notes, so the listing
// does not repeat them.
func TestModeQueuePrintsACarriedRecordsNoteOnce(t *testing.T) {
	root := awayForQueue(t)
	asAgent(t)
	if _, err := runCLIErr(t, "mode", "back"); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLIErr(t, "mode", "autonomous"); err != nil {
		t.Fatal(err)
	}
	st := awayStore(t, root)
	edit := func(p string, change func(map[string]any)) {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		change(doc)
		if raw, err = json.Marshal(doc); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	edit(st.RecordPath(), func(d map[string]any) { d["until"] = d["start"] })
	edit(filepath.Join(st.Dir(), autonomy.ExtrasFile), func(d map[string]any) {
		d["notices"] = []string{"a note said once"}
	})
	stdout, _, err := runSplit(t, "", "mode", "queue")
	if err != nil || strings.Count(stdout, "a note said once") != 1 {
		t.Errorf("mode queue: %q, err %v; want the note once", stdout, err)
	}
}
