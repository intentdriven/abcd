package history

// A session whose end hook never ran (iss-2608210934566224).
//
// Staging made the end of a session cheap, but it still needs the end hook to
// run. A killed terminal, a crash or a host that cancels the hook leaves no
// trace at all, so the transcript was lost with nothing to say so. The one
// point certain to run is the session's start, so it leaves a marker: whose
// session, where its transcript is, and the host processes it runs under. A
// successful session-end stage takes its own host out of the marker, and the
// marker goes with its last one. A later session start that finds a marker
// whose every host has ended stages that transcript through the same
// StagePending the end hook uses, so placement, redaction and storing are the
// ones every captured session gets.
//
// Liveness is the host process, never the age of the transcript: a session
// sitting idle, and one resumed since, both have a running host and are left
// alone. One session id can be open under two hosts at once, so the marker
// holds each, and the session has ended only when all of them have. A start
// that writes no marker removes the one there, since nothing could then tell
// that this run is over. Only markers are followed. The host's transcript
// folder is never listed, so a lost or unreadable marker costs that one
// session and can never import a backlog.
//
// A marker holds no transcript text, only paths and processes.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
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

// maxBegunBytes caps a marker read: a marker is two paths and a few processes.
const maxBegunBytes = 64 << 10

// maxBegunFailures is how many saves of one ended session may fail before its
// marker is given up.
const maxBegunFailures = 5

// maxBegunFailuresPerPass is how many failures one pass meets before it leaves
// the rest, so a fault that stops every save cannot spend the whole start.
const maxBegunFailuresPerPass = 5

// begunClearTimeout bounds a hook's wait for a marker's lock where another can
// do the work later: the session-end hook, inside the host's short budget for
// it, and a recovery pass, which may meet many held locks. A marker the end
// hook cannot clear is found by a later start, which stages the same bytes
// again and stores nothing twice.
const begunClearTimeout = 200 * time.Millisecond

// begunMarker is one session's marker on disk.
type begunMarker struct {
	Schema     int    `json:"schema"`
	SessionID  string `json:"session_id"`
	Cwd        string `json:"cwd,omitempty"`
	SourcePath string `json:"source_path"`
	// Hosts are the host processes the session was started under and has not
	// ended in. One that is gone is dropped when the marker is next written.
	Hosts []begunHost `json:"hosts"`
	// Failures counts the saves of this session that failed since it last
	// started.
	Failures int `json:"failures,omitempty"`
	// NotedAt is when a start last noted the session. A marker written before
	// this field existed has the zero time.
	NotedAt time.Time `json:"noted_at,omitzero"`
}

// begunHost is a host process, field for field as sessionname.Host holds it.
type begunHost struct {
	PID        int    `json:"host_pid"`
	StartUnix  int64  `json:"host_start_unix"`
	ReadMS     int64  `json:"host_read_ms,omitempty"`
	StartTicks int64  `json:"host_start_ticks,omitempty"`
	BootID     string `json:"host_boot_id,omitempty"`
}

func (h begunHost) host() sessionname.Host {
	return sessionname.Host{PID: h.PID, StartUnix: h.StartUnix, Slack: time.Duration(h.ReadMS) * time.Millisecond,
		StartTicks: h.StartTicks, BootID: h.BootID}
}

// others is the marker's hosts that are running by tab and are not self.
func (m begunMarker) others(self sessionname.Host, tab sessionname.Table) []begunHost {
	return slices.DeleteFunc(slices.Clone(m.Hosts), func(h begunHost) bool {
		return sessionname.SameHost(h.host(), self) || !tab.Alive(h.host())
	})
}

// running reports whether any host of the marker is running by tab.
func (m begunMarker) running(tab sessionname.Table) bool {
	return slices.ContainsFunc(m.Hosts, func(h begunHost) bool { return tab.Alive(h.host()) })
}

// Recovery is what one RecoverBegun pass did.
type Recovery struct {
	// Saved counts the ended sessions whose transcript this pass staged.
	Saved int
	// Failures are those it could not stage.
	Failures []RecoveryFailure
	// Unexamined are the markers this pass could not work on. It says nothing
	// about their sessions.
	Unexamined []RecoveryFailure
	// Waiting counts ended sessions left for a later pass, because this one's
	// deadline had passed or it had met its share of failures.
	Waiting int
}

// RecoveryFailure is one ended session a pass could not save.
type RecoveryFailure struct {
	SessionID string
	// Reason never quotes the transcript or its path.
	Reason string
	// GivenUp says the marker is gone, so no later pass tries the session.
	GivenUp bool
	// Cause is the fault behind Reason where there is one to test for:
	// ErrTranscriptOverCap or ErrTranscriptNotRegular.
	Cause error
}

// The two transcripts no capture accepts under the path it was noted at.
var (
	ErrTranscriptNotRegular = errors.New("its transcript is not a regular file, which is refused")
	ErrTranscriptOverCap    = fmt.Errorf("its transcript is over the %d-byte cap", maxTranscriptBytes)
)

// begunDirPath is the marker directory's path, creating nothing.
func begunDirPath() (string, error) {
	base, err := userStoreBase()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, begunDirName), nil
}

// begunPath is sessionID's marker path, creating nothing.
func begunPath(sessionID string) (string, error) {
	dir, err := begunDirPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, sessionID+begunSuffix), nil
}

// readBegun reads a marker. ok is false when the bytes are not a marker of
// sessionID this schema or a later one wrote.
func readBegun(raw []byte, sessionID string) (m begunMarker, ok bool) {
	if json.Unmarshal(raw, &m) != nil || m.Schema < begunSchema || m.SessionID != sessionID {
		return begunMarker{}, false
	}
	return m, m.Schema > begunSchema || m.SourcePath != "" && len(m.Hosts) > 0
}

func writeBegun(dir string, m begunMarker) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(filepath.Join(dir, m.SessionID+begunSuffix), append(data, '\n'), 0o600)
}

// NoteBegun records that sessionID started under host with its transcript at
// sourcePath. The hosts already noted for it that readTable shows running are
// kept beside this one; the table is read only when there is such a host to
// judge, after the marker, and a table that cannot be read keeps them all.
func NoteBegun(sessionID, cwd, sourcePath string, host sessionname.Host, readTable func() (sessionname.Table, error)) error {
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
	return withStagingLock(dir, sessionID, func() error {
		m := begunMarker{Schema: begunSchema, SessionID: sessionID, Cwd: cwd, SourcePath: sourcePath, NotedAt: time.Now().UTC()}
		raw, err := fsutil.ReadGuarded(filepath.Join(dir, sessionID+begunSuffix), maxBegunBytes)
		if old, ok := readBegun(raw, sessionID); err == nil && ok {
			m.Hosts = slices.DeleteFunc(slices.Clone(old.Hosts), func(h begunHost) bool { return sessionname.SameHost(h.host(), host) })
			if len(m.Hosts) > 0 {
				if tab, err := readTable(); err == nil {
					m.Hosts = old.others(host, tab)
				}
			}
		}
		m.Hosts = append(m.Hosts, begunHost{PID: host.PID, StartUnix: host.StartUnix, ReadMS: host.Slack.Milliseconds(),
			StartTicks: host.StartTicks, BootID: host.BootID})
		return writeBegun(dir, m)
	})
}

// EndBegun takes the host above process from out of sessionID's marker: the
// session's transcript has been staged there. The marker is removed with its
// last running host. A session with no marker is not an error, nothing is
// created for it, and no table is read. A host that cannot be told leaves the
// marker as it is.
func EndBegun(sessionID string, from int, readTable func() (sessionname.Table, error)) error {
	return lockedBegun(sessionID, begunClearTimeout, func(dir, path string) error {
		raw, err := fsutil.ReadGuarded(path, maxBegunBytes)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		m, ok := readBegun(raw, sessionID)
		if !ok {
			return removeBegun(dir, sessionID)
		}
		if m.Schema > begunSchema {
			return nil
		}
		tab, err := readTable()
		if err != nil {
			return err
		}
		self, err := sessionname.FindHost(tab, from)
		if err != nil {
			return err
		}
		if m.Hosts = m.others(self, tab); len(m.Hosts) == 0 {
			return removeBegun(dir, sessionID)
		}
		return writeBegun(dir, m)
	})
}

// ForgetBegun removes sessionID's marker, whatever hosts it names: for a
// transcript being discarded, and for a run of the session no marker can
// speak for. removed says a marker stood and is gone; a session with none is
// not an error.
func ForgetBegun(sessionID string) (removed bool, err error) {
	err = lockedBegun(sessionID, stagingLockTimeout, func(dir, path string) error {
		_, serr := os.Lstat(path)
		if err := removeBegun(dir, sessionID); err != nil {
			return err
		}
		removed = serr == nil
		return nil
	})
	return removed, err
}

// lockedBegun runs fn under sessionID's marker lock, only where a marker
// stands.
func lockedBegun(sessionID string, timeout time.Duration, fn func(dir, path string) error) error {
	if !safeIDSegment(sessionID) {
		return nil
	}
	dir, err := begunDirPath()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, sessionID+begunSuffix)
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return fsutil.WithFileLock(stagingLockPath(dir, sessionID), timeout, func() error { return fn(dir, path) })
}

// removeBegun removes a marker and its lock, under that lock.
func removeBegun(dir, sessionID string) error {
	if err := os.Remove(filepath.Join(dir, sessionID+begunSuffix)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	retireStagingLock(dir, sessionID)
	return nil
}

// endedReadBound is how long a pass waits for one ended session's transcript. A
// var only so a test can spend it.
var endedReadBound = 10 * time.Second

// RecoverBegun stages the transcript of every marked session, other than
// current, whose host processes have all ended. Each session is judged and
// staged under its own lock, and a failure with one leaves the others to be
// tried.
//
// The markers are read before the process table: a session that started after
// the table was read would otherwise be judged ended by it. A marker rewritten
// in between is left for the next pass.
//
// A marker naming a running host is left without waiting for its lock, and a
// lock that cannot be taken puts its marker in Unexamined.
//
// Past deadline no further save is begun once one has succeeded, so a session
// that fails does not take the one a slow start is sure of; a pass stops at
// maxBegunFailuresPerPass failures and unexamined markers, and at the first
// transcript that does not answer within endedReadBound. Sessions that have failed before are tried
// after those that have not. Staging redacts nothing: it is the end hook's
// copy, and the drain does the rest under its own budget.
//
// A save is counted only where StagePending wrote something. A marker is
// removed once StagePending succeeds, and otherwise when nothing
// can ever be staged from it (the transcript was never written or is gone, the
// marker does not parse, or the transcript is over the size cap or is not a
// regular file) or when its save has failed maxBegunFailures times.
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
		id     string
		raw    []byte
		m      begunMarker
		parsed bool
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
		m, parsed := readBegun(raw, id)
		markers = append(markers, listed{id, raw, m, parsed})
	}
	if len(markers) == 0 {
		return res, nil
	}
	sort.SliceStable(markers, func(i, j int) bool { return markers[i].m.Failures < markers[j].m.Failures })
	tab, err := readTable()
	if err != nil {
		return res, fmt.Errorf("history: which sessions have ended cannot be told: %w", err)
	}
	stalled := false
	for _, l := range markers {
		// A newer schema is a newer abcd's to judge. Both are judged before the
		// lock, so a running session is neither waited for nor named.
		m := l.m
		if l.parsed && (m.Schema > begunSchema || m.running(tab)) {
			continue
		}
		if stalled || res.Saved > 0 && time.Now().After(deadline) || len(res.Failures)+len(res.Unexamined) >= maxBegunFailuresPerPass {
			res.Waiting++
			continue
		}
		fail := func(reason string, cause error, givenUp bool) {
			res.Failures = append(res.Failures, RecoveryFailure{SessionID: l.id, Reason: reason, Cause: cause, GivenUp: givenUp})
		}
		err := withStagingLockWithin(dir, l.id, begunClearTimeout, func() error {
			raw, err := fsutil.ReadGuarded(filepath.Join(dir, l.id+begunSuffix), maxBegunBytes)
			if errors.Is(err, os.ErrNotExist) {
				// Another start saved it, or its end hook ran after all.
				retireStagingLock(dir, l.id)
				return nil
			}
			if err != nil || !bytes.Equal(raw, l.raw) {
				return err
			}
			// giveUp reports cause as the session's last word, when its
			// marker could be removed.
			giveUp := func(cause error) error {
				err := removeBegun(dir, l.id)
				fail(cause.Error(), cause, err == nil)
				return nil
			}
			if !l.parsed {
				return giveUp(errors.New("its start marker does not parse, so where its transcript is cannot be told"))
			}
			// again counts a failure a later pass may get past.
			again := func(cause error) error {
				if m.Failures++; m.Failures >= maxBegunFailures {
					return giveUp(cause)
				}
				fail(cause.Error(), cause, false)
				return writeBegun(dir, m)
			}
			transcript, final, late, err := awaitEnded(m.SourcePath)
			stalled = late
			switch {
			case err != nil && final:
				return giveUp(err)
			case err != nil:
				return again(err)
			case transcript == nil && final:
				return removeBegun(dir, l.id)
			case transcript == nil:
				return nil // still being written: the next pass looks again
			}
			staged, err := StagePending(PendingMeta{SessionID: l.id, Cwd: m.Cwd, SourcePath: m.SourcePath}, transcript)
			if err != nil {
				return again(err)
			}
			// The end hook may have staged these bytes and left the marker.
			if staged.Wrote {
				res.Saved++
			}
			return removeBegun(dir, l.id)
		})
		// A session already reported is not reported again for its marker.
		if err != nil && !slices.ContainsFunc(res.Failures, func(f RecoveryFailure) bool { return f.SessionID == l.id }) {
			res.Unexamined = append(res.Unexamined, RecoveryFailure{SessionID: l.id, Reason: err.Error()})
		}
	}
	return res, nil
}

// awaitEnded is readEnded, waited for at most endedReadBound: a volume that has
// stopped answering must not hold the session start. late says the wait ran
// out. The read is then left behind; it holds no lock and writes nothing, and
// it does not keep the process from ending.
func awaitEnded(path string) (transcript []byte, final, late bool, err error) {
	type answer struct {
		transcript []byte
		final      bool
		err        error
	}
	done := make(chan answer, 1)
	go func() {
		var a answer
		a.transcript, a.final, a.err = readEnded(path)
		done <- a
	}()
	select {
	case a := <-done:
		return a.transcript, a.final, false, a.err
	case <-time.After(endedReadBound):
		return nil, false, true, fmt.Errorf("its transcript did not answer within %s", endedReadBound)
	}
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
		return nil, true, ErrTranscriptNotRegular
	case before.Size() == 0:
		return nil, true, nil
	case before.Size() > maxTranscriptBytes:
		return nil, true, ErrTranscriptOverCap
	}
	raw, err := fsutil.ReadGuarded(path, maxTranscriptBytes)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) || errors.Is(err, fsutil.ErrNotRegular) {
			return nil, true, ErrTranscriptNotRegular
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
