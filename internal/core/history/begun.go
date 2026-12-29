package history

// A session whose end hook never ran (iss-2608210934566224).
//
// Staging made the end of a session cheap, but it still needs the end hook to
// run. A killed terminal, a crash or a host that cancels the hook leaves no
// trace at all, so the transcript was lost with nothing to say so. The one
// point certain to run is the session's start, so it leaves a marker: whose
// session, where its transcript is, and the host process it runs under. A
// successful session-end stage removes the marker. A later session start that
// finds a marker whose host has ended stages that transcript through the same
// StagePending the end hook uses, so placement, redaction and storing are the
// ones every captured session gets.
//
// Liveness is the host process, never the age of the transcript: a session
// sitting idle, and one resumed since, both have a running host and are left
// alone. Only markers are followed. The host's transcript folder is never
// listed, so a lost or unreadable marker costs that one session and can never
// import a backlog.
//
// A marker holds no transcript text, only paths and a process.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// begunDirName is the machine-level directory, under the user-level store
// root, of sessions that started and have not been staged. Like the pending
// directory it is not a root-commit SHA, so every reader of the store's lanes
// passes over it.
const begunDirName = "begun"

// begunSuffix ends a marker's filename, after the session id.
const begunSuffix = ".json"

// begunSchema is the marker's schema version.
const begunSchema = 1

// maxBegunBytes caps a marker read: a marker is two paths and a process.
const maxBegunBytes = 64 << 10

// begunClearTimeout bounds the session-end hook's wait for a marker's lock,
// inside the host's short budget for that hook. A marker it cannot clear is
// found by a later start, which stages the same bytes again and stores
// nothing twice.
const begunClearTimeout = 200 * time.Millisecond

// begunMarker is one session's marker on disk.
type begunMarker struct {
	Schema     int    `json:"schema"`
	SessionID  string `json:"session_id"`
	Cwd        string `json:"cwd,omitempty"`
	SourcePath string `json:"source_path"`
	// The host process, field for field as sessionname.Host holds it.
	HostPID        int    `json:"host_pid"`
	HostStartUnix  int64  `json:"host_start_unix"`
	HostReadMS     int64  `json:"host_read_ms,omitempty"`
	HostStartTicks int64  `json:"host_start_ticks,omitempty"`
	HostBootID     string `json:"host_boot_id,omitempty"`
}

func (m begunMarker) host() sessionname.Host {
	return sessionname.Host{PID: m.HostPID, StartUnix: m.HostStartUnix, Slack: time.Duration(m.HostReadMS) * time.Millisecond,
		StartTicks: m.HostStartTicks, BootID: m.HostBootID}
}

// Recovery is what one RecoverBegun pass did.
type Recovery struct {
	// Saved counts the ended sessions whose transcript this pass staged.
	Saved int
	// Failed counts those it could not stage, and Reason says why the last
	// one failed. It never quotes the transcript or its path.
	Failed int
	Reason string
	// Waiting counts ended sessions left for the next pass because this one's
	// deadline had passed.
	Waiting int
}

// begunDirPath is the marker directory's path, creating nothing.
func begunDirPath() (string, error) {
	base, err := userStoreBase()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, begunDirName), nil
}

// NoteBegun records that sessionID started under host with its transcript at
// sourcePath, replacing any earlier marker for the session: a resumed session
// is a running one again.
func NoteBegun(sessionID, cwd, sourcePath string, host sessionname.Host) error {
	if !safeIDSegment(sessionID) {
		return errors.New("history: sessionID must be non-empty, match [A-Za-z0-9._-]+ and not be a directory reference")
	}
	if sourcePath == "" || strings.ContainsAny(cwd, "\r\n") || strings.ContainsAny(sourcePath, "\r\n") {
		return errors.New("history: a session marker needs a transcript path, and neither path may contain a line break")
	}
	if host.PID <= 1 {
		return errors.New("history: a session marker needs a host process")
	}
	// The pending directory's own walk creates abcd's home and the store root
	// as real 0o700 directories.
	pending, err := pendingDirReal()
	if err != nil {
		return err
	}
	dir := filepath.Join(filepath.Dir(pending), begunDirName)
	if err := fsutil.EnsureRealDir(dir, storeDirPerm); err != nil {
		return storeDirFault(dir, err)
	}
	data, err := json.Marshal(begunMarker{
		Schema: begunSchema, SessionID: sessionID, Cwd: cwd, SourcePath: sourcePath,
		HostPID: host.PID, HostStartUnix: host.StartUnix, HostReadMS: host.Slack.Milliseconds(),
		HostStartTicks: host.StartTicks, HostBootID: host.BootID,
	})
	if err != nil {
		return err
	}
	return withStagingLock(dir, sessionID, func() error {
		return fsutil.WriteFileAtomic(filepath.Join(dir, sessionID+begunSuffix), append(data, '\n'), 0o600)
	})
}

// ClearBegun removes sessionID's marker: its transcript has been staged. A
// session with no marker is not an error, and nothing is created for it.
func ClearBegun(sessionID string) error {
	if !safeIDSegment(sessionID) {
		return nil
	}
	dir, err := begunDirPath()
	if err != nil {
		return err
	}
	if _, err := os.Lstat(filepath.Join(dir, sessionID+begunSuffix)); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return fsutil.WithFileLock(stagingLockPath(dir, sessionID), begunClearTimeout, func() error {
		return removeBegun(dir, sessionID)
	})
}

// removeBegun removes a marker and its lock, under that lock.
func removeBegun(dir, sessionID string) error {
	if err := os.Remove(filepath.Join(dir, sessionID+begunSuffix)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	retireStagingLock(dir, sessionID)
	return nil
}

// RecoverBegun stages the transcript of every marked session, other than
// current, whose host process has ended. Each session is judged and staged
// under its own lock, and a failure with one leaves the others to be tried.
//
// The markers are read before the process table: a session that started after
// the table was read would otherwise be judged ended by it. A marker rewritten
// in between is left for the next pass.
//
// The first ended session is always attempted; past deadline no further one
// is. Staging redacts nothing: it is the end hook's copy, and the drain does
// the rest under its own budget.
//
// A marker is removed once StagePending succeeds, and otherwise only when
// nothing can ever be staged from it: the transcript was never written or is
// gone, the marker does not parse, or the transcript is over the size cap or
// is not a regular file. Any other failure keeps it for the next pass.
func RecoverBegun(current string, deadline time.Time, readTable func() (sessionname.Table, error)) (Recovery, error) {
	var res Recovery
	dir, err := begunDirPath()
	if err != nil {
		return res, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return res, nil
		}
		return res, err
	}
	type listed struct {
		id  string
		raw []byte
	}
	var markers []listed
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), begunSuffix)
		if !ok || !e.Type().IsRegular() || !safeIDSegment(id) || id == current {
			continue
		}
		raw, err := fsutil.ReadGuarded(filepath.Join(dir, e.Name()), maxBegunBytes)
		if err != nil {
			continue
		}
		markers = append(markers, listed{id, raw})
	}
	if len(markers) == 0 {
		return res, nil
	}
	tab, err := readTable()
	if err != nil {
		return res, fmt.Errorf("history: which sessions have ended cannot be told: %w", err)
	}
	attempted := 0
	fail := func(reason string) {
		res.Failed++
		res.Reason = reason
	}
	for _, l := range markers {
		err := withStagingLock(dir, l.id, func() error {
			raw, err := fsutil.ReadGuarded(filepath.Join(dir, l.id+begunSuffix), maxBegunBytes)
			if errors.Is(err, os.ErrNotExist) {
				// Another start saved it, or its end hook ran after all.
				retireStagingLock(dir, l.id)
				return nil
			}
			if err != nil || !bytes.Equal(raw, l.raw) {
				return err
			}
			var m begunMarker
			if json.Unmarshal(raw, &m) != nil || m.Schema < 1 || m.SessionID != l.id || m.SourcePath == "" {
				fail("its start marker does not parse, so where its transcript is cannot be told")
				return removeBegun(dir, l.id)
			}
			// A newer schema is a newer abcd's to judge.
			if m.Schema != begunSchema || tab.Alive(m.host()) {
				return nil
			}
			if attempted > 0 && time.Now().After(deadline) {
				res.Waiting++
				return nil
			}
			attempted++
			transcript, final, err := readEnded(m.SourcePath)
			switch {
			case err != nil && final:
				fail(err.Error())
				return removeBegun(dir, l.id)
			case err != nil:
				fail(err.Error())
				return nil
			case transcript == nil && final:
				return removeBegun(dir, l.id)
			case transcript == nil:
				return nil // still being written: the next pass looks again
			}
			if _, err := StagePending(PendingMeta{SessionID: l.id, Cwd: m.Cwd, SourcePath: m.SourcePath}, transcript); err != nil {
				fail(err.Error())
				return nil
			}
			res.Saved++
			return removeBegun(dir, l.id)
		})
		if err != nil {
			fail(err.Error())
		}
	}
	return res, nil
}

// afterEndedRead runs between readEnded's read and its second look. A test
// replaces it to write to the transcript in that window.
var afterEndedRead = func(string) {}

// readEnded reads an ended session's transcript. A nil transcript with no
// error is nothing to stage: final when there never will be (no file, or an
// empty one), and not when the file changed between the look before the read
// and the look after it. An error is final when no later read can succeed. No
// error repeats the path.
func readEnded(path string) (transcript []byte, final bool, err error) {
	before, err := os.Lstat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil, true, nil
	case err != nil:
		return nil, false, fmt.Errorf("its transcript cannot be examined (%w)", pathCause(err))
	case !before.Mode().IsRegular():
		return nil, true, errors.New("its transcript is not a regular file, which is refused")
	case before.Size() == 0:
		return nil, true, nil
	case before.Size() > maxTranscriptBytes:
		return nil, true, fmt.Errorf("its transcript is over the %d-byte cap", maxTranscriptBytes)
	}
	raw, err := fsutil.ReadGuarded(path, maxTranscriptBytes)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) || errors.Is(err, fsutil.ErrNotRegular) {
			return nil, true, errors.New("its transcript is not a regular file, which is refused")
		}
		return nil, false, fmt.Errorf("its transcript cannot be read (%w)", pathCause(err))
	}
	afterEndedRead(path)
	after, err := os.Lstat(path)
	if err != nil || after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) || int64(len(raw)) != after.Size() {
		return nil, false, nil
	}
	return raw, false, nil
}

// pathCause is a file error without the path it names.
func pathCause(err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	return err
}
