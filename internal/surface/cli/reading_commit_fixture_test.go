package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/issueschema"
)

// commitReadingRun writes run's commit marker, without which the disposition
// writer answers none of its items. A fixture that lays reading records down
// without the ingest verb calls it to leave the run as the verb would.
func commitReadingRun(t *testing.T, repo, run string) {
	t.Helper()
	dir := filepath.Join(repo, filepath.FromSlash(issueschema.ReadingsRecordDir), run)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, issueschema.RunRecordFileName), []byte(`{"run_id":"`+run+`"}`), 0o644); err != nil {
		t.Fatal(err)
	}
}
