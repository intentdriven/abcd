package lab

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/guard"
)

// TestTheGuardKnowsWhereAProcedureWrites: the guard refuses an agent's write
// into the one directory of a lab home a procedure writes under, by a layout
// of its own, since it cannot import this package. A record a procedure
// writes is in what the guard calls a lab's matrix records, and the lab's
// other files are not.
func TestTheGuardKnowsWhereAProcedureWrites(t *testing.T) {
	home := t.TempDir()
	labHome := filepath.Join(home, filepath.FromSlash(storeRelPath), strings.Repeat("ab", 20), "lab-261210101010-abcdef1")
	full, err := stateRel("mx-261210101010-ab12/run.json")
	if err != nil {
		t.Fatal(err)
	}
	if p := filepath.Join(labHome, filepath.FromSlash(full)); !guard.LabMatrixStorePath(p) {
		t.Errorf("a procedure writes %s, which the guard does not take for a lab's matrix records", p)
	}
	for _, rel := range []string{preflightJSON, findingsName, intentionName, probesDir + "/p-1.json"} {
		if p := filepath.Join(labHome, filepath.FromSlash(rel)); guard.LabMatrixStorePath(p) {
			t.Errorf("the guard takes %s for a lab's matrix records", p)
		}
	}
}
