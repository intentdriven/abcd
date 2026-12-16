package interview

// seedbrief.go is the planning brief an interview's seed names, and the end of
// an interview over a file that could not be read (itd-2610161621364075,
// spc-2610161751056096 step 9). Before each turn abcd reads the brief and puts
// a copy in the run's turn directory, and the turn's seed names the copy, so
// the role needs nothing of the folder the brief lies in. Only a brief that is
// not there when the interview is asked for counts as none (HasBrief): one
// abcd cannot read then, or finds gone or unreadable before a later turn, ends
// the interview, and so does a receipt saying the role could not read a file
// it was given. The brief's questions are never skipped without a word.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// MaxBriefBytes caps the planning brief abcd copies for a turn.
const MaxBriefBytes = 4 << 20

// maxUnreadName caps the file name a role gives as one it could not read, as
// the end of the interview repeats it.
const maxUnreadName = 300

// HasBrief reports whether a planning brief stands at rel, slash-separated and
// relative to repo, by reading it as a turn does. Only a brief that is not
// there is none; one that cannot be read for any other reason (a permission, a
// link, a folder in its place, a file over MaxBriefBytes or one git tracks) is
// an error naming it.
func HasBrief(repo, rel string) (bool, error) {
	_, err := readBrief(repo, rel)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	}
	return false, fmt.Errorf("the planning brief %s could not be read: %s", termsafe.Sanitize(rel), causeOf(err))
}

// readBrief is the planning brief's content.
func readBrief(repo, rel string) ([]byte, error) {
	root, err := os.OpenRoot(repo)
	if err != nil {
		// Never an absent brief: it is the checkout that did not open.
		return nil, fmt.Errorf("the checkout could not be opened: %s", causeOf(err))
	}
	defer root.Close()
	return localtier.ReadInRoot(root, rel, MaxBriefBytes)
}

// causeOf is err in plain words, without the path the system's error carries:
// the sentence around it names the file.
func causeOf(err error) string {
	switch {
	case errors.Is(err, fsutil.ErrNotRegular):
		return "it is not a plain file"
	case errors.Is(err, fsutil.ErrTooBig):
		return fmt.Sprintf("it is over %d MiB", MaxBriefBytes>>20)
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	return err.Error()
}

// briefCopy is the name of turn's copy of the planning brief, in the run's
// turn directory.
func briefCopy(turn int) string { return fmt.Sprintf("turn-%d.planning-brief.md", turn) }

// turnSeed is the seed turn's brief carries. With a planning brief, that is
// the seed naming the copy this makes of it in root, the run's turn directory,
// which lies at dirRel in the repository.
func (w *Written) turnSeed(root *os.Root, dirRel string, turn, answered int) (json.RawMessage, error) {
	if w.PlanningBrief == "" {
		return w.Seed, nil
	}
	data, err := readBrief(w.Repo, w.PlanningBrief)
	if err != nil {
		e := &BriefUnreadError{ended: w.ended(answered), Path: w.PlanningBrief}
		if e.Gone = errors.Is(err, fs.ErrNotExist); !e.Gone {
			e.Cause = causeOf(err)
		}
		return nil, e
	}
	name := briefCopy(turn)
	if err := fsutil.CreateExclusiveIn(root, name, data, 0o600); err != nil {
		return nil, fmt.Errorf("interview: the turn's copy of the planning brief was not written: %w", err)
	}
	return w.SeedWith(path.Join(dirRel, name))
}

// ended is what every plain end of an interview tells the person besides its
// reason: which interview it was, the command that runs it again, and how many
// answers were given before it.
type ended struct {
	Interview, Command string
	Answered           int
}

func (w *Written) ended(answered int) ended {
	return ended{Interview: w.Name, Command: w.Verb + " " + termsafe.Sanitize(w.Target), Answered: answered}
}

// kept says what became of the answers given.
func (e ended) kept() string {
	if e.Answered == 0 {
		return "No answer had been given yet."
	}
	return fmt.Sprintf("The %d %s you gave %s kept.", e.Answered, plural(e.Answered, "answer", "answers"), plural(e.Answered, "is", "are"))
}

// BriefUnreadError is the end of an interview whose planning brief abcd could
// not read when it made a turn ready: no runner is started for that turn.
type BriefUnreadError struct {
	ended
	// Path is the brief where the person keeps it, relative to the repository.
	Path string
	// Gone is true when the brief is not there; Cause is why it could not be
	// read when it is.
	Gone  bool
	Cause string
}

func (e *BriefUnreadError) Error() string {
	what, do := "could not be read: "+e.Cause, "Make it readable"
	if e.Gone {
		what, do = "is no longer there", "Put it back"
	}
	return fmt.Sprintf("the %s interview has ended: its planning brief %s %s. %s %s, then run `%s` again to start the interview afresh.",
		e.Interview, termsafe.Sanitize(e.Path), what, e.kept(), do, e.Command)
}

// RoleUnreadError is the end of an interview whose role said in its receipt
// that it could not read a file it was given.
type RoleUnreadError struct {
	ended
	// Path is the file as the role named it, sanitised and cut to
	// maxUnreadName; the planning brief where the person keeps it when the
	// role named the turn's copy.
	Path string
}

func (e *RoleUnreadError) Error() string {
	return fmt.Sprintf("the %s interview has ended: the AI writing its questions could not read %s, a file it was given. %s "+
		"Check that file, then run `%s` again to start the interview afresh.", e.Interview, e.Path, e.kept(), e.Command)
}

// roleUnread is the interview's end on turn's receipt naming said as a file
// the role could not read.
func (w *Written) roleUnread(said string, turn, answered int) *RoleUnreadError {
	p := strings.TrimPrefix(strings.TrimSpace(said), filepath.Clean(w.Repo)+string(filepath.Separator))
	if w.PlanningBrief != "" && path.Base(filepath.ToSlash(p)) == briefCopy(turn) {
		p = w.PlanningBrief
	}
	p = termsafe.SanitizeLine(p)
	if len(p) > maxUnreadName {
		p = strings.ToValidUTF8(p[:maxUnreadName], "") + "..."
	}
	return &RoleUnreadError{ended: w.ended(answered), Path: p}
}
