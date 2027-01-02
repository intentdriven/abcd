package loop

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// landing_notes.go keeps what the ledger's capture said of the records a
// landing wrote. A call that ends without the records commit saves no state,
// and the call that makes the commit, or finds it made, reads those records as
// written and is told nothing of them again. So each line is put in the lane's
// run folder as soon as it is said.

const captureNotesName = "capture-notes.json"

// captureNotes is the lines kept for one lane's records. Head is the judged
// head they were written at: lines of another head are of other records.
type captureNotes struct {
	Head  string   `json:"head"`
	Lines []string `json:"lines"`

	repoRoot, rel string
}

// openCaptureNotes reads the lines kept for the lane's records at its judged
// head. A file that cannot be read holds none: a note lost stops no landing.
func openCaptureNotes(c Context, lane Lane) *captureNotes {
	n := &captureNotes{Head: lane.HeadSHA, repoRoot: c.RepoRoot, rel: c.RunDir + "/" + lane.ID + "/" + captureNotesName}
	root, err := os.OpenRoot(c.RepoRoot)
	if err != nil {
		return n
	}
	defer root.Close()
	data, err := fsutil.ReadGuardedInRoot(root, n.rel, maxStateBytes)
	var kept captureNotes
	if err == nil && json.Unmarshal(data, &kept) == nil && kept.Head == n.Head {
		n.Lines = kept.Lines
	}
	return n
}

// add keeps each line not kept already.
func (n *captureNotes) add(lines ...string) error {
	had := len(n.Lines)
	for _, line := range lines {
		if !slices.Contains(n.Lines, line) {
			n.Lines = append(n.Lines, line)
		}
	}
	if len(n.Lines) == had {
		return nil
	}
	data, err := json.Marshal(n)
	if err != nil {
		return fmt.Errorf("keeping what the capture said: %w", err)
	}
	root, err := os.OpenRoot(n.repoRoot)
	if err != nil {
		return fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	if err := fsutil.WriteFileAtomicInRoot(root, n.rel, data, filePerm); err != nil {
		return fmt.Errorf("writing %s: %w", n.rel, err)
	}
	return nil
}
