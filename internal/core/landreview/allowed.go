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
	// left names each file the list names that is not sent, and why.
	left []string
}

// regular are the tree modes of a file that holds its own text.
var regular = []string{"100644", "100755"}

// addedFiles reads the files of head that the list names and the change does
// not touch, whole, in path order, while they come to at most room bytes. One
// that cannot go is named with why: no file of a change is judged by it, so it
// refuses nothing.
func (a *Allowed) addedFiles(ctx context.Context, root, head, tok string, touched, fixtures []string, room int) (added, error) {
	var out added
	if a == nil || a.Added == nil {
		return out, nil
	}
	listed, err := gitutil.RunCappedBytesAsStoredContext(ctx, root, "", maxReadTotalBytes, "ls-tree", "-r", "-l", "-z", "--full-tree", head)
	if err != nil {
		return out, refuse(2, "the files the list of parts may add cannot be listed: %s; nothing was sent", termsafe.Sanitize(err.Error()))
	}
	more := 0
	for _, entry := range strings.Split(string(listed), "\x00") {
		meta, path, ok := strings.Cut(entry, "\t")
		if !ok || !a.Added(path) {
			continue
		}
		if _, isTouched := slices.BinarySearch(touched, path); isTouched {
			continue
		}
		shown := markName(path)
		leave := func(why string) {
			if len(out.left) < maxNamed {
				out.left = append(out.left, shown+" ("+why+")")
				return
			}
			more++
		}
		// mode, type, object name and size.
		fields := strings.Fields(meta)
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
		text, skip := fileText(ctx, root, head, path)
		if skip != "" {
			leave(skip)
			continue
		}
		if strings.Contains(text, tok) || strings.Contains(shown, tok) {
			return out, forged()
		}
		section := fmt.Sprintf("=== %s UNCHANGED FILE %s ===\n%s\n=== %s END FILE %s ===\n", tok, shown, text, tok, shown)
		if len(section) > room {
			leave(tooMuch)
			continue
		}
		room -= len(section)
		out.files = append(out.files, fileWhole{path: path, shown: shown, text: text})
		out.sections = append(out.sections, section)
	}
	if more > 0 {
		out.left = append(out.left, strconv.Itoa(more)+" more files")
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
