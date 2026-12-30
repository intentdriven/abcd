package landreview

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// allowed.go holds what of a change a caller's list lets leave for a provider
// elsewhere (spc-2612281014127771 step 6). A changed file the list does not
// cover refuses the change, since no verdict covers part of one
// (dcn-2612280908220836). Anything else kept out is named to the model in a
// section of its own, so it is not taken to be missing from the change.

// Allowed is what of a change may be sent.
type Allowed struct {
	// CommitMessages says whether the commit messages go.
	CommitMessages bool
	// Changed says whether a file the change touches, by its path, may go.
	Changed func(path string) bool
	// Added says whether a file of the head that the change leaves alone is
	// sent too, where it fits; nil adds none.
	Added func(path string) bool
}

// maxNamed bounds how many files one list names by their names.
const maxNamed = 20

// maxAddedReads bounds how many files a path: entry has read for one request.
// Each is one git process, and a binary file uses no room, so a broad pattern
// would otherwise start one for every file of the repository; a whole request
// holds about this many files of a page each.
const maxAddedReads = 500

// maxAddedListing is the most of a commit's file listing read for a path:
// entry. It is a variable so a test can see a listing pass it.
var maxAddedListing = maxReadTotalBytes

// untouchedMark opens the section of a file a list adds: one the reviewed range
// does not touch, which in a records round an earlier commit of the lane may.
const untouchedMark = "FILE NOT TOUCHED IN THIS RANGE: "

// addedNote says of a file, where a refusal names it, that the list added it.
const addedNote = ", a file the list of parts adds"

func (a *Allowed) commitMessages() bool { return a == nil || a.CommitMessages }

// withholds is the refusal of a change that touches a file the list does not
// cover, or nil.
func (a *Allowed) withholds(root string, touched []string) *Refusal {
	if a == nil || a.Changed == nil {
		return nil
	}
	var left []string
	more := 0
	for _, path := range touched {
		switch {
		case a.Changed(path):
		case len(left) < maxNamed:
			left = append(left, named(root, path))
		default:
			more++
		}
	}
	if len(left) == 0 {
		return nil
	}
	if more > 0 {
		left = append(left, strconv.Itoa(more)+" more")
	}
	return inChange(refuse(2, "the list of parts for this review leaves out %s, which the change touches, "+
		"and no verdict covers part of a change; nothing was sent", strings.Join(left, ", ")))
}

// added is what the list adds to the files the change touches.
type added struct {
	files    []fileWhole
	sections []string
	// left names each file the list names that is not sent, and why; paths
	// are those of them named by their names, and count how many there are.
	left, paths []string
	count       int
}

// bytes is what the added files' sections hold.
func (a added) bytes() int {
	n := 0
	for _, s := range a.sections {
		n += len(s)
	}
	return n
}

// namesAsCount stands for the names of the files left out where they do not fit.
func namesAsCount(n int) string {
	return strconv.Itoa(n) + " files the list of parts names are left out, and their names do not fit"
}

// regular are the tree modes of a file that holds its own text.
var regular = []string{"100644", "100755"}

// addable is what the list would add: the files of the head it names that the
// change does not touch, in path order. unlistable says the head's listing of
// files was too large to read, so which they are is not known.
type addable struct {
	files      []treeFile
	unlistable bool
}

// treeFile is one file as the head's tree lists it: meta is its mode, type,
// object name and size.
type treeFile struct{ meta, path string }

// unlistableNote stands among what is left out for a listing too large to read.
const unlistableNote = "every file the list of parts would add: the commit's listing of files is too large to read"

// addable lists what the list would add to a change that touches touched.
func (a *Allowed) addable(ctx context.Context, root, head string, touched []string) (addable, error) {
	var out addable
	if a == nil || a.Added == nil {
		return out, nil
	}
	listed, err := gitutil.RunCappedBytesAsStoredContext(ctx, root, "", maxAddedListing, "ls-tree", "-r", "-l", "-z", "--full-tree", head)
	switch {
	case err != nil && strings.Contains(err.Error(), "exceeded the"):
		out.unlistable = true
		return out, nil
	case err != nil:
		return out, refuse(2, "the files the list of parts may add cannot be listed: %s; nothing was sent", termsafe.Sanitize(err.Error()))
	}
	for _, entry := range strings.Split(string(listed), "\x00") {
		meta, path, ok := strings.Cut(entry, "\t")
		if !ok || !a.Added(path) {
			continue
		}
		if _, isTouched := slices.BinarySearch(touched, path); !isTouched {
			out.files = append(out.files, treeFile{meta: meta, path: path})
		}
	}
	return out, nil
}

// noteRoom is the room to keep for saying what of list is left out, in a
// request that already names left: that of a count of the files, or of the note
// that they could not be listed, and none where the list adds no file.
func (list addable) noteRoom(tok string, left []string) int {
	note := namesAsCount(len(list.files))
	switch {
	case list.unlistable:
		note = unlistableNote
	case len(list.files) == 0:
		return 0
	}
	return len(leftOutSection(tok, append(slices.Clone(left), note))) - len(leftOutSection(tok, left))
}

// addedFiles reads the files of list, whole and in order, while they come to at
// most room bytes. One that cannot go is named with why: no file of a change is
// judged by it, so it refuses nothing.
func addedFiles(ctx context.Context, root, head, tok string, list addable, fixtures []string, room int) (added, error) {
	var out added
	if list.unlistable {
		out.left = []string{unlistableNote}
		return out, nil
	}
	more, unread, reads := 0, 0, 0
	for _, file := range list.files {
		path := file.path
		shown := markName(path)
		leave := func(why string) {
			out.count++
			if len(out.left) < maxNamed {
				out.left, out.paths = append(out.left, shown+" ("+why+")"), append(out.paths, path)
				return
			}
			more++
		}
		// mode, type, object name and size.
		fields := strings.Fields(file.meta)
		if len(fields) != 4 || !slices.Contains(regular, fields[0]) {
			leave("not a file of its own")
			continue
		}
		if secretName(path, fixtures) {
			leave("named like a file that holds a secret")
			continue
		}
		size, err := strconv.Atoi(fields[3])
		if err != nil || size > MaxFileBytes {
			leave(fmt.Sprintf("over %d KB", MaxFileBytes/1024))
			continue
		}
		const tooMuch = "does not fit under the size limit"
		if size > room {
			leave(tooMuch)
			continue
		}
		if reads == maxAddedReads {
			out.count++
			unread++
			continue
		}
		reads++
		text, skip := fileText(ctx, root, head, path)
		if skip != "" {
			leave(skip)
			continue
		}
		if strings.Contains(text, tok) || strings.Contains(shown, tok) {
			return out, forged()
		}
		section := fmt.Sprintf("=== %s %s%s ===\n%s\n=== %s END FILE %s ===\n", tok, untouchedMark, shown, text, tok, shown)
		if len(section) > room {
			leave(tooMuch)
			continue
		}
		room -= len(section)
		out.files = append(out.files, fileWhole{path: path, shown: shown, text: text, added: true})
		out.sections = append(out.sections, section)
	}
	if more > 0 {
		out.left = append(out.left, strconv.Itoa(more)+" more files")
	}
	if unread > 0 {
		out.left = append(out.left, fmt.Sprintf("%d further files the list of parts names, not read: at most %d are read for one review",
			unread, maxAddedReads))
	}
	return out, nil
}

// leftOutSection names to the model what was kept out of the request, or is "".
func leftOutSection(tok string, left []string) string {
	if len(left) == 0 {
		return ""
	}
	return "=== " + tok + " LEFT OUT BY ABCD (the person's settings or the size limit keep these out of this request; " +
		"they are not missing from the change) ===\n" + strings.Join(left, "\n") + "\n=== " + tok + " END LEFT OUT ===\n"
}
