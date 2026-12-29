package autonomy

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// checklist_behind.go is the checklist's behind check (spc-2610230805429429
// step 4, "Keeping it current"). No hook can make a session bring its
// checklist up to date before an automatic compaction, so currency is held as
// the work happens: the checklist is behind when the work the session owns,
// read as the stop check reads owed work (its reservations, its pull requests,
// its branches), holds a reference no item's owner_refs names, or moved after
// the checklist's updated_at. While the person is away the stop is blocked
// once per consecutive set, inside the host's continuation cap; while present
// the stop is never blocked, and the next prompt carries the note instead,
// since a stop's message reaches the person and not the model. A step the
// session never recorded and that left no reference cannot be seen.

// maxBehindNamed is how many references the note names before it counts the
// rest.
const maxBehindNamed = 10

// notePrefix opens every note Note words of a list that was read, and
// unreadPrefix every other; a note read back with neither was not abcd's and is
// dropped.
const notePrefix = "abcd: your checklist is behind the work this session owns: "

// The words Note puts around the two lists.
const (
	unlistedLead = "it does not list "
	listsSep     = "; "
	movedTail    = " moved after it was last written"
	noteTail     = ". Bring it up to date now, naming each as written here with `--owner-ref` on `abcd checklist add \"<title>\"` or `abcd checklist set <id>`, so it is current before a compaction can come."
)

// The words Note puts around the reader's reason and the owned work where the
// checklist was not read (iss-2612230853262038). The opening does not say the
// list is behind, which abcd cannot know of a list it has not read.
const (
	unreadPrefix = "abcd: your checklist could not be read. "
	unreadTail   = " Write nothing to it until it is mended. Work this session owns: "
)

// maxUnreadReason is what the note keeps of the reader's reason.
const maxUnreadReason = 1024

// A note of an unread list has room for one reference named whole and the
// count of the rest; a budget that had not would not compile.
const _ = uint(maxNoteBytes - len(unreadPrefix) - maxUnreadReason - len(unreadTail) - len(".") - maxNamedBytes - maxMoreBytes)

// maxNamedBytes is the longest name namedRefs gives one reference: a ref the
// schema accepts, named whole, or clean's 2*echoCap bytes of one it refuses.
const maxNamedBytes = max(checklist.MaxBranchRefBytes, 2*echoCap)

// maxNoteBytes bounds a note: Note never words a longer one, and one read back
// from the session's state is cut to it. It is the note's budget in the
// prompt, so a planted note can take no more of it than a real one.
const maxNoteBytes = 4096

// noteListBytes is what the two lists may take between them, the fixed words
// taken out.
const noteListBytes = maxNoteBytes - len(notePrefix) - len(unlistedLead) - len(listsSep) - len(movedTail) - len(noteTail)

// maxMoreBytes is the longest count namedRefs ends a list with.
const maxMoreBytes = len(" and  more") + len("9223372036854775807")

// Half the lists' budget holds one name of the longest kind and the count of
// the rest, so each list Note words names at least one ref whole; a budget
// that could not would not compile.
const _ = uint(noteListBytes/2 - maxNamedBytes - maxMoreBytes)

// Behind is what a checklist does not keep up with.
type Behind struct {
	// Unlisted are the owned references no item names.
	Unlisted []string
	// Moved are the listed references whose work moved after the checklist
	// was last written.
	Moved []string
	// Unread is the reader's reason where the list could not be read:
	// every owned reference is then Unlisted, though the list may name it.
	Unread string
}

// Empty reports whether the checklist keeps up with the owned work.
func (b Behind) Empty() bool { return len(b.Unlisted) == 0 && len(b.Moved) == 0 }

// Fingerprint identifies the set by its references, so a branch that moves
// again is not a new set until the checklist has caught up once. A list that
// could not be read is a set of its own, so the references are named again
// once it can be read.
func (b Behind) Fingerprint() string {
	if b.Empty() {
		return ""
	}
	set := "unlisted\x00" + strings.Join(b.Unlisted, "\x00") + "\x00moved\x00" + strings.Join(b.Moved, "\x00")
	if b.Unread != "" {
		set = "unread\x00" + set
	}
	return hashText(set)
}

// CheckBehind compares the owned work with the checklist a Read returned. A
// read that found no checklist lists nothing, so every owned reference is
// unlisted; where one may exist and could not be read, Behind.Unread says why.
func CheckBehind(owned []OwnedRef, res checklist.Result) Behind {
	listed := map[string]bool{}
	var updated time.Time
	if res.Source != checklist.FromNothing {
		for _, it := range res.Checklist.Items {
			for _, ref := range it.OwnerRefs {
				listed[ref] = true
			}
		}
		// Validate holds updated_at to RFC 3339; one that does not parse
		// reads as never written, so every moved reference counts.
		updated, _ = time.Parse(time.RFC3339Nano, res.Checklist.UpdatedAt)
	}
	var b Behind
	for _, o := range owned {
		named := listed[o.Ref]
		for _, a := range o.Aliases {
			named = named || listed[a]
		}
		switch {
		case !named:
			b.Unlisted = append(b.Unlisted, o.Ref)
		case !o.Changed.IsZero() && o.Changed.After(updated):
			b.Moved = append(b.Moved, o.Ref)
		}
	}
	sort.Strings(b.Unlisted)
	sort.Strings(b.Moved)
	if res.Unread && len(b.Unlisted) > 0 {
		b.Unread = res.Reason
	}
	return b
}

// Note is the behind set in plain words, for the agent: what the checklist
// does not list, what moved since it was written, and how to catch up; or,
// where the list could not be read, why, to write nothing to it, and the owned
// work, never that the list does not name it. It is
// at most maxNoteBytes: when both lists are long, a list that fits in half the
// budget keeps its whole length and the other takes the rest, and otherwise
// each takes half.
func (b Behind) Note() string {
	if b.Empty() {
		return ""
	}
	if b.Unread != "" {
		head := unreadPrefix + termsafe.CleanProseLine(b.Unread, maxUnreadReason) + unreadTail
		return head + namedRefs(b.Unlisted, maxNoteBytes-len(head)-len(".")) + "."
	}
	unlisted := namedRefs(b.Unlisted, noteListBytes)
	moved := namedRefs(b.Moved, noteListBytes)
	if len(unlisted)+len(moved) > noteListBytes {
		half := noteListBytes / 2
		switch {
		case len(unlisted) <= half:
			moved = namedRefs(b.Moved, noteListBytes-len(unlisted))
		case len(moved) <= half:
			unlisted = namedRefs(b.Unlisted, noteListBytes-len(moved))
		default:
			unlisted, moved = namedRefs(b.Unlisted, half), namedRefs(b.Moved, noteListBytes-half)
		}
	}
	var parts []string
	if len(b.Unlisted) > 0 {
		parts = append(parts, unlistedLead+unlisted)
	}
	if len(b.Moved) > 0 {
		parts = append(parts, moved+movedTail)
	}
	return notePrefix + strings.Join(parts, listsSep) + noteTail
}

// namedRefs names refs in order, at most maxBehindNamed of them and only
// while they fit budget bytes, and counts the rest: "" for no refs. The note
// tells the agent to name each as written, so a ref the owner_refs rule
// accepts is named whole or not at all: a cut one is often still a valid ref,
// and an item naming it would name work that does not exist. A ref the rule
// refuses is cleaned to one line and cut, as is one longer than any branch
// ref (the rule bounds a record id's digits only by shape). A budget of half
// noteListBytes or more always holds the first name and the count.
func namedRefs(refs []string, budget int) string {
	var s strings.Builder
	named := 0
	for _, r := range refs {
		if named == maxBehindNamed {
			break
		}
		name := r
		if len(r) > maxNamedBytes || !checklist.ValidOwnerRef(r) {
			name = BranchWord(r, echoCap*2)
		}
		sep := ""
		if named > 0 {
			sep = ", "
		}
		if s.Len()+len(sep)+len(name)+len(moreRefs(len(refs)-named-1)) > budget {
			break
		}
		s.WriteString(sep + name)
		named++
	}
	s.WriteString(moreRefs(len(refs) - named))
	return s.String()
}

// moreRefs is the count that ends a list naming all but rest refs.
func moreRefs(rest int) string {
	if rest <= 0 {
		return ""
	}
	return fmt.Sprintf(" and %d more", rest)
}

// JudgeChecklist folds the behind check into the stop verdict v that Judge
// returned over st, the session's state before it.
//
// While away (v.Save), a set other than the one last blocked on blocks the
// stop once, naming
// it: added to a block's reason, or, on a stop Judge allowed, as a block of
// its own, counted toward the host's continuation cap as every block is and
// never past it. Only the last set is kept, so the block is once per
// consecutive set: a set that comes back after another blocks again, within
// the cap. The set last blocked on, or a block the cap would override,
// leaves v as it was. While present the stop is never blocked: a set not yet
// noted is kept in the session's state for the next prompt (TakeChecklistNote),
// and save says the state must be written.
func JudgeChecklist(v Verdict, b Behind, in StopInput, st SessionState, away bool) (out Verdict, present SessionState, save bool) {
	fp := b.Fingerprint()
	if !away {
		next := st
		switch {
		case fp == "":
			next.ChecklistNoted, next.ChecklistNote = "", ""
		case fp != st.ChecklistNoted:
			next.ChecklistNoted, next.ChecklistNote = fp, b.Note()
		}
		return v, next, next.ChecklistNoted != st.ChecklistNoted || next.ChecklistNote != st.ChecklistNote
	}
	if !v.Save {
		// The reading was cut short: the stop goes as Judge allowed it.
		return v, st, false
	}
	if fp == "" {
		v.State.ChecklistBlocked = ""
		return v, st, false
	}
	if fp == v.State.ChecklistBlocked || v.Stop != nil {
		return v, st, false
	}
	if v.Block {
		v.Reason += "\n" + b.Note()
		v.State.ChecklistBlocked = fp
		return v, st, false
	}
	held, ok := heldAfterAll(v, in, st)
	if !ok {
		return v, st, false
	}
	held.Reason = b.Note()
	held.State.ChecklistBlocked = fp
	return held, st, false
}

// ErrChecklistNoteForeign is TakeChecklistNote's word for a note in the
// session's state that abcd did not word: it is cleared and nothing is shown.
var ErrChecklistNoteForeign = errors.New("the behind note in the session's state is not one abcd words, so it was dropped")

// TakeChecklistNote is the behind note the stop hook left for this session,
// cleared as it is taken, so one note reaches one prompt; "" when none waits.
// The state's read runs under ctx, the prompt hook's deadline.
// The noted set is kept, so the same set is not noted again until the
// checklist has caught up.
//
// The note is read back from a file any process of this account can write, so
// it is cleaned as it is read, not only as it was written: one line, no
// control or bidi character, within maxNoteBytes, and opening with one of the
// two openings Note uses, so it can never start a heading of its own in the
// prompt.
func TakeChecklistNote(ctx context.Context, copyRoot, sessionID string) (string, error) {
	st, err := LoadSession(ctx, copyRoot, sessionID)
	if err != nil || st.ChecklistNote == "" {
		return "", err
	}
	note := termsafe.CleanProseLine(st.ChecklistNote, maxNoteBytes)
	st.ChecklistNote = ""
	if err := SaveSession(copyRoot, sessionID, st); err != nil {
		return "", err
	}
	// The prefix check drops a note that does not begin as abcd's notes do.
	// It proves nothing about who wrote one that does: any process of this
	// account can write those words, so what it keeps is only ever the clean
	// line above, never a note proven to be abcd's.
	if !strings.HasPrefix(note, notePrefix) && !strings.HasPrefix(note, unreadPrefix) {
		return "", ErrChecklistNoteForeign
	}
	return note, nil
}
