package lab

// procedure.go is the seam a lab procedure drives a lab through
// (itd-2610161733316518 decision 4): a run that is a lab's own work, such as a
// model-matrix run, opens the lab once, is refused while any of the lab's gates
// holds it halted, and writes its records only under the lab's state/matrix/,
// each file once. It never reaches the lab's other documents, so the
// procedure's records cannot rewrite a preflight, a probe or a finding.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/vintage"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// procedureDir is the one directory of a lab home a procedure writes under.
const procedureDir = stateDir + "/matrix"

// MaxStateBytes bounds one procedure record read back; a procedure never
// writes one larger.
const MaxStateBytes = maxDocBytes

// stateSegRe is one segment of a procedure record's path: it becomes a
// directory or file name, so it is held to a narrow shape first.
var stateSegRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// Procedure is one lab opened by a procedure that drives it.
type Procedure struct {
	l *lab
}

// OpenProcedure opens lab id of the repository at repoRoot for a procedure. It
// refuses a lab a gate holds halted (ErrHalted), the same refusal Record gives,
// and a lab whose preflight has not passed (ErrRefused): a procedure runs only
// in a lab whose isolation was proved.
func OpenProcedure(repoRoot, id string) (*Procedure, error) {
	l, err := open(repoRoot, id)
	if err != nil {
		return nil, err
	}
	return admitted(l)
}

// OpenProcedureAs is OpenProcedure for driver, "" for a person working by
// hand. Every verb that records or runs something in a lab enters through it,
// and it refuses a lab that is another's to drive (Entry.drivenBy);
// OpenProcedure is for one that reads, or that is already in.
func OpenProcedureAs(repoRoot, id, driver string) (*Procedure, error) {
	l, err := open(repoRoot, id)
	if err != nil {
		return nil, err
	}
	if err := l.entry.drivenBy(driver); err != nil {
		l.close()
		return nil, err
	}
	return admitted(l)
}

// admitted is the lab l opened for a procedure, closed where it is refused.
func admitted(l *lab) (*Procedure, error) {
	p := &Procedure{l: l}
	if err := p.admit(); err != nil {
		l.close()
		return nil, err
	}
	data, err := fsutil.ReadGuardedInRoot(l.root, preflightJSON, maxDocBytes)
	var pf Preflighted
	if err != nil || json.Unmarshal(data, &pf) != nil || !pf.Passed {
		l.close()
		return nil, fmt.Errorf("%w: the lab %s has no passing preflight; run `abcd lab preflight %s` first", ErrRefused, l.entry.ID, l.entry.ID)
	}
	return p, nil
}

// admit refuses while a gate holds the lab halted.
func (p *Procedure) admit() error {
	if gates := p.l.haltedGates(); len(gates) > 0 {
		h, _ := p.l.readHalt(gates[0])
		return fmt.Errorf("%w: the lab is halted by its %s (finding %s); a halted lab records nothing more until that gate passes again", ErrHalted, strings.Join(gates, " and "), h.Finding)
	}
	return nil
}

// Close releases the lab.
func (p *Procedure) Close() { p.l.close() }

// Entry is the lab's registry line: its id, root commit and pin.
func (p *Procedure) Entry() Entry { return p.l.entry }

// WorkBinary is the work binary's identity as the lab's first passing
// preflight pinned it; ok is false where none was pinned (a lab of a
// repository that is not abcd's own has none). A pin that is there but cannot
// be read is an error, never no pin: the preflight's own check fails on it
// too, so a procedure cannot record a run against an unchecked binary.
func (p *Procedure) WorkBinary() (sha string, revision string, ok bool, err error) {
	data, err := fsutil.ReadGuardedInRoot(p.l.root, workBinPinName, 64<<10)
	if errors.Is(err, os.ErrNotExist) {
		return "", "", false, nil
	}
	var pin workBinPin
	if err != nil || json.Unmarshal(data, &pin) != nil || pin.SHA256 == "" {
		return "", "", false, fmt.Errorf("%w: %s cannot be read, so the lab's work binary is not known", ErrRefused, workBinPinName)
	}
	return pin.SHA256, pin.Revision, true, nil
}

// stateRel holds rel to a procedure record's shape and returns its path in the
// lab home.
func stateRel(rel string) (string, error) {
	if rel == "" || strings.Contains(rel, `\`) || path.Clean(rel) != rel {
		return "", fmt.Errorf("%w: %q is not a procedure record path", ErrRefused, clip(rel))
	}
	for _, seg := range strings.Split(rel, "/") {
		if !stateSegRe.MatchString(seg) || strings.Contains(seg, "..") {
			return "", fmt.Errorf("%w: %q is not a procedure record path (segments of letters, digits, '.', '_' and '-')", ErrRefused, clip(rel))
		}
	}
	return procedureDir + "/" + rel, nil
}

// WriteState writes one procedure record under the lab's state/matrix/,
// creating its directories, and never replaces one already written; it refuses
// a record larger than MaxStateBytes, which ReadState could not read back.
func (p *Procedure) WriteState(rel string, data []byte) error {
	full, err := stateRel(rel)
	if err != nil {
		return err
	}
	if len(data) > MaxStateBytes {
		return fmt.Errorf("%w: %s would be %d bytes, past the %d a procedure record is read back within", ErrRefused, p.l.display(full), len(data), MaxStateBytes)
	}
	if err := p.admit(); err != nil {
		return err
	}
	if err := p.l.root.MkdirAll(path.Dir(full), storeDirPerm); err != nil {
		return fmt.Errorf("cannot create %s: %v", p.l.display(path.Dir(full)), redact(err, p.l.store.home))
	}
	if err := fsutil.CreateExclusiveIn(p.l.root, full, data, fileMode); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s is already written; a procedure record is never overwritten", ErrRefused, p.l.display(full))
		}
		return fmt.Errorf("cannot write %s: %v", p.l.display(full), redact(err, p.l.store.home))
	}
	return nil
}

// WithStateLock runs fn holding an exclusive lock on the lock file at rel, a
// procedure record path, so two commands acting on one set of records cannot
// interleave their reads and writes. The lock file is created empty and is
// never a record; a lock another holder keeps past timeout is
// fsutil.ErrLockContention, and a timeout of 0 asks once.
func (p *Procedure) WithStateLock(rel string, timeout time.Duration, fn func() error) error {
	full, err := stateRel(rel)
	if err != nil {
		return err
	}
	if err := p.admit(); err != nil {
		return err
	}
	if err := p.l.root.MkdirAll(path.Dir(full), storeDirPerm); err != nil {
		return fmt.Errorf("cannot create %s: %v", p.l.display(path.Dir(full)), redact(err, p.l.store.home))
	}
	return fsutil.WithFileLockIn(p.l.root, full, timeout, fn)
}

// StateFile is one procedure record of a set WriteStates writes.
type StateFile struct {
	Rel  string
	Data []byte
}

// WriteStates writes a set of procedure records that only make sense
// together, in order, each once, as WriteState does. Every path is checked
// before anything is written, and a write that fails part-way removes each
// record this call created (it created them exclusively, so they are its own),
// so a failed set leaves nothing and can be written again.
func (p *Procedure) WriteStates(files ...StateFile) error {
	for _, f := range files {
		if _, err := stateRel(f.Rel); err != nil {
			return err
		}
		if len(f.Data) > MaxStateBytes {
			return fmt.Errorf("%w: %s would be %d bytes, past the %d a procedure record is read back within", ErrRefused, clip(f.Rel), len(f.Data), MaxStateBytes)
		}
	}
	var written []string
	for _, f := range files {
		if err := p.WriteState(f.Rel, f.Data); err != nil {
			return errors.Join(err, p.unwrite(written))
		}
		written = append(written, f.Rel)
	}
	return nil
}

// unwrite removes records this procedure just wrote, last first, and reports
// any it could not remove.
func (p *Procedure) unwrite(rels []string) error {
	var errs []error
	for i := len(rels) - 1; i >= 0; i-- {
		full, _ := stateRel(rels[i])
		if err := p.l.root.Remove(full); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, fmt.Errorf("cannot remove %s, written by a set that failed part-way: %v", p.l.display(full), redact(err, p.l.store.home)))
		}
	}
	return errors.Join(errs...)
}

// ReadState reads one procedure record back.
func (p *Procedure) ReadState(rel string) ([]byte, error) {
	full, err := stateRel(rel)
	if err != nil {
		return nil, err
	}
	data, err := fsutil.ReadGuardedInRoot(p.l.root, full, MaxStateBytes)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%s is not written: %w", p.l.display(full), os.ErrNotExist)
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %v", p.l.display(full), redact(err, p.l.store.home))
	}
	return data, nil
}

// ListState lists the entries a procedure wrote under the folder rel of its
// records, by name and sorted, folders and files alike. A folder never written
// lists as not existing (os.ErrNotExist).
func (p *Procedure) ListState(rel string) ([]string, error) {
	full, err := stateRel(rel)
	if err != nil {
		return nil, err
	}
	return p.l.listState(full)
}

// listState is ListState's listing of full, a path in the lab home.
func (l *lab) listState(full string) ([]string, error) {
	f, err := l.root.Open(full)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%s is not written: %w", l.display(full), os.ErrNotExist)
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %v", l.display(full), redact(err, l.store.home))
	}
	defer f.Close()
	names, err := f.Readdirnames(maxStateEntries + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("cannot list %s: %v", l.display(full), redact(err, l.store.home))
	}
	if len(names) > maxStateEntries {
		return nil, fmt.Errorf("%w: %s holds more than the %d entries a procedure lists", ErrRefused, l.display(full), maxStateEntries)
	}
	sort.Strings(names)
	return names, nil
}

// RecordFolders lists the folders at the top of lab id's procedure records that
// hold the file name, sorted: none where no procedure wrote there. It only looks,
// so it answers for a lab a gate holds halted, whose records no procedure opens.
func RecordFolders(repoRoot, id, name string) ([]string, error) {
	if _, err := stateRel(name); err != nil {
		return nil, err
	}
	l, err := open(repoRoot, id)
	if err != nil {
		return nil, err
	}
	defer l.close()
	names, err := l.listState(procedureDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, n := range names {
		if fi, err := l.root.Lstat(procedureDir + "/" + n + "/" + name); err == nil && fi.Mode().IsRegular() {
			out = append(out, n)
		}
	}
	return out, nil
}

// maxStateEntries bounds the entries ListState lists of one folder.
const maxStateEntries = 1 << 16

// BinaryIdentity is a binary's build vintage and its sha256, read without
// running it. The preflight pins a lab's work binary through it, and a
// procedure pins the binary that drives it the same way.
func BinaryIdentity(f interface {
	io.Reader
	io.ReaderAt
}) (vintage.Current, string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return vintage.Current{}, "", err
	}
	cur, err := vintageOf(f)
	return cur, hex.EncodeToString(h.Sum(nil)), err
}
