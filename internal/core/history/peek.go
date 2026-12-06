package history

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// Peek is one repository's store as it stands: how many redacted records it
// holds, how many ended transcripts wait staged for redaction (Overdue of them
// staged longer than StagedTTL ago), how many are quarantined, how many ended
// transcripts on this machine are not yet filed in any repository's store
// (Pending), and whether a corpus still sits at the legacy location, waiting
// for the first resolve to move it (Legacy).
type Peek struct {
	Stored      int
	Staged      int
	Overdue     int
	Quarantined int
	Pending     int
	Legacy      bool
}

// PeekStore reads this repository's store without creating, moving or
// narrowing anything: the one reader that does not go through Resolve, because
// bare `abcd history` writes nothing, and Resolve creates the store and moves
// a legacy corpus. It reads the leaves Resolve would resolve, under the base
// storeBase gives both, so the two never disagree on where the store is. A
// store that does not exist yet holds nothing; a leaf that is not a real
// directory (a symlink planted where the store goes) is refused, as Resolve
// refuses it. A record is counted by its name alone, never read: the count is
// the files the store holds.
func PeekStore(repoRoot, rootSHA string) (Peek, error) {
	if !gitutil.IsFullSHA(rootSHA) {
		return Peek{}, errors.New(rootSHAErrMsg)
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return Peek{}, fmt.Errorf("history: cannot resolve the caller's home directory: %v", err)
	}
	local, _ := localDeclared(repoRoot)
	lane := filepath.Join(storeBase(home, repoRoot, local), rootSHA)
	var p Peek
	for _, d := range []string{lane, filepath.Join(lane, recordsDirName), filepath.Join(lane, stagingDirName)} {
		if fi, err := os.Lstat(d); err == nil && !fi.IsDir() {
			return Peek{}, storeDirFault(d, fsutil.ErrNotRealDir)
		}
	}
	entries, err := os.ReadDir(filepath.Join(lane, recordsDirName))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Peek{}, fmt.Errorf("history: read records dir: %w", err)
	}
	for _, e := range entries {
		if e.Type().IsRegular() && strings.HasSuffix(e.Name(), ".md") {
			p.Stored++
		}
	}
	staged, err := listStaged(filepath.Join(lane, stagingDirName))
	if err != nil {
		return Peek{}, err
	}
	for _, s := range staged {
		p.Staged++
		if s.Overdue {
			p.Overdue++
		}
	}
	quar, err := listQuarantined(filepath.Join(lane, "quarantine"))
	if err != nil {
		return Peek{}, err
	}
	p.Quarantined = len(quar)
	if pending, err := ListPending(); err == nil {
		p.Pending = len(pending)
	}
	legacy := filepath.Join(home, filepath.FromSlash(legacyStoreRelPath), rootSHA)
	if _, err := os.Lstat(filepath.Join(legacy, legacyTombstoneName)); err != nil {
		p.Legacy = fsutil.IsRealDir(filepath.Join(legacy, legacyRecordsDirName)) || fsutil.IsRealDir(filepath.Join(legacy, stagingDirName))
	}
	return p, nil
}
