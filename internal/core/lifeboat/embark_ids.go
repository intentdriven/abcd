package lifeboat

// embark_ids.go holds the one rule for an id an embark would give to two
// records: held under another path by a file of the family in the target, in
// any of its status folders, or by another record of the same lifeboat. Such a
// record is not created, except under a decision's hand-given number, which is
// reported and lands. Each family reads an id the way its own readers do.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/core/frontmatter"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// idHeadRe is the id a record's file name opens with.
var idHeadRe = regexp.MustCompile(`^[a-z]+-[0-9]+`)

// headID is a family's NameID where the id opens the file name: the canonical
// id of a name the family's readers read a record from, "" for any other.
func headID(reads func(string) bool) func(string) string {
	return func(name string) string {
		if !reads(name) {
			return ""
		}
		return recordid.CanonCitedID(idHeadRe.FindString(name))
	}
}

// The four families that spell their id at the head of the name, each with the
// test its readers apply to a name.
var (
	issueNameID    = headID(recordid.FilenameNumRe("iss").MatchString)
	intentNameID   = headID(intent.IsRecordFile)
	specNameID     = headID(spec.IsRecordFile)
	decisionNameID = headID(func(name string) bool {
		_, _, ok := recordid.SplitRecordFilename(decisions.Family, name)
		return ok
	})
)

// handNumberedADR reports whether a decision id is a number somebody chose, an
// ordinal or a day's date, which projects share as a matter of course. An id
// abcd minted is a twelve-digit stamp and four random digits, which two records
// never share by chance.
func handNumberedADR(id string) bool {
	n := strings.TrimPrefix(id, "adr-")
	return len(n) != mintedIDDigits || recordid.DateFromStamp(n) == ""
}

// mintedIDDigits is the length of a minted id's number, yymmddHHMMSS and four.
const mintedIDDigits = 16

// recordIDs are the ids the record leaf, holding content, answers to: the one
// its name gives and, where the family's readers take the frontmatter's id, that
// one too. None where they read no record from the name.
func (f embarkFamily) recordIDs(leaf string, content []byte) []string {
	if f.NameID == nil {
		return nil
	}
	id := f.NameID(leaf)
	if id == "" {
		return nil
	}
	ids := []string{id}
	if f.DeclaresID {
		v := frontmatter.Fields(strings.Split(string(content), "\n"))["id"].Value
		declared := recordid.CanonCitedID(strings.Trim(strings.TrimSpace(v), `"'`))
		if declared != "" && declared != id {
			ids = append(ids, declared)
		}
	}
	return ids
}

// heldIDs maps every id the family's records hold in the target to the files
// holding it, repo-relative and sorted: the family's folder and one level
// below, which covers its status folders, never through a link. A folder that
// is there and cannot be listed is an error, since no id could be called free.
func (f embarkFamily) heldIDs(targetAbs string) (map[string][]string, error) {
	held := map[string][]string{}
	root, err := os.OpenRoot(targetAbs)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	var list func(dir string, below bool) error
	list = func(dir string, below bool) error {
		fi, err := root.Lstat(dir)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("reading the ids under %s: %w", dir, err)
		}
		if !fi.IsDir() {
			return nil
		}
		entries, err := fs.ReadDir(root.FS(), dir)
		if err != nil {
			return fmt.Errorf("reading the ids under %s: %w", dir, err)
		}
		for _, e := range entries {
			rel := dir + "/" + e.Name()
			if e.IsDir() {
				if below {
					if err := list(rel, false); err != nil {
						return err
					}
				}
				continue
			}
			var content []byte
			if f.DeclaresID && e.Type().IsRegular() && f.NameID(e.Name()) != "" {
				// A file that cannot be read still holds its name's id.
				content, _ = fsutil.ReadGuarded(filepath.Join(targetAbs, filepath.FromSlash(rel)), maxEmbarkFileBytes)
			}
			for _, id := range f.recordIDs(e.Name(), content) {
				held[id] = append(held[id], rel)
			}
		}
		return nil
	}
	if err := list(strings.TrimSuffix(f.TargetPrefix, "/"), true); err != nil {
		return nil, err
	}
	for _, paths := range held {
		sort.Strings(paths)
	}
	return held, nil
}

// refuseHeldIDs judges every record that would be created under an id already
// held: a conflict, taken out of planned, or a shared number that is reported
// and lands, each naming the id and the other file. A record the target already
// holds byte for byte creates nothing and is left as it is.
func refuseHeldIDs(targetAbs string, planned []PlannedEmbark) ([]PlannedEmbark, []Conflict, []SharedID, error) {
	var (
		out       []PlannedEmbark
		conflicts []Conflict
		shared    []SharedID
	)
	held := map[string]map[string][]string{} // family name -> id -> target files
	incoming := map[string]string{}          // id -> the lifeboat file creating it
	for _, p := range planned {
		i := slices.IndexFunc(embarkFamilies, func(f embarkFamily) bool { return f.Name == p.Family })
		if p.Action != ActionCreate || i < 0 {
			out = append(out, p)
			continue
		}
		f := embarkFamilies[i]
		ids := f.recordIDs(path.Base(p.TargetPath), p.Content)
		if len(ids) > 0 && held[f.Name] == nil {
			h, err := f.heldIDs(targetAbs)
			if err != nil {
				return nil, nil, nil, err
			}
			held[f.Name] = h
		}
		detail, stops := "", false
		for _, id := range ids {
			found := ""
			if paths := held[f.Name][id]; len(paths) > 0 {
				found = id + " already stands in the target as " + strings.Join(paths, " and ")
			} else if first, ok := incoming[id]; ok {
				found = id + " comes twice in the lifeboat, also as " + first
			} else {
				incoming[id] = p.LifeboatPath
				continue
			}
			detail = found
			stops = f.Shares == nil || !f.Shares(id)
			break
		}
		switch {
		case stops:
			conflicts = append(conflicts, Conflict{
				Path:         p.TargetPath,
				LifeboatPath: p.LifeboatPath,
				Kind:         ConflictDuplicateID,
				Detail:       sanitize(detail),
			})
			continue
		case detail != "":
			shared = append(shared, SharedID{Path: p.TargetPath, LifeboatPath: p.LifeboatPath, Detail: sanitize(detail)})
		}
		out = append(out, p)
	}
	return out, conflicts, shared, nil
}
