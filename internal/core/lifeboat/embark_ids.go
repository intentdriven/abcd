package lifeboat

// embark_ids.go holds the one rule for an id an embark would give to two
// records: held under another path by a file of the family in the target, in
// any of its status folders, or by another record of the same lifeboat. Such a
// record is not created, except under a decision's hand-given number, which is
// reported and lands. A record answers to every id its family's readers take
// from it.

import (
	"cmp"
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
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The names each family's store or the record resolver reads a record from.
// The intent store's own test covers the resolver's; a spec's does not.
var (
	readsIssueName    = recordid.FilenameNumRe("iss").MatchString
	readsDecisionName = recordid.FilenameNumRe(decisions.Family).MatchString
	resolvesSpecName  = recordid.FilenameNumRe("spc").MatchString
)

func readsSpecName(name string) bool { return spec.IsRecordFile(name) || resolvesSpecName(name) }

func readsADRName(name string) bool { return recordid.ADRFileID(name) != "" }

// nameNumberRe captures the number a record's file name opens with, after the
// family's tag where the name carries one.
var nameNumberRe = regexp.MustCompile(`^(?:[a-z]+-)?([0-9]+)`)

// nameID is the id the name leaf gives, leading zeros trimmed.
func (f embarkFamily) nameID(leaf string) string {
	var number string
	if m := nameNumberRe.FindStringSubmatch(leaf); m != nil {
		number = strings.TrimLeft(m[1], "0")
	}
	return f.IDPrefix + "-" + cmp.Or(number, "0")
}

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
// its name gives and, where the family's readers take the frontmatter's id, the
// declared one too. None for a name the family reads no record from.
func (f embarkFamily) recordIDs(leaf string, content []byte) []string {
	if f.Reads == nil || !f.Reads(leaf) {
		return nil
	}
	ids := []string{f.nameID(leaf)}
	if f.DeclaresID {
		v := frontmatter.Fields(strings.Split(string(content), "\n"))["id"].Value
		declared := recordid.CanonCitedID(strings.Trim(strings.TrimSpace(v), `"'`))
		if strings.HasPrefix(declared, f.IDPrefix+"-") && declared != ids[0] {
			ids = append(ids, declared)
		}
	}
	return ids
}

// heldIDs maps every id the family's records hold in the target to the files
// holding it, repo-relative and sorted: the family's folder and one level
// below, which covers its status folders, never through a link. A folder that
// is there and cannot be listed, or a record whose declared id is wanted and
// cannot be read, is an error, since no id could be called free. One that is
// gone by the time it is read holds nothing.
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
			if f.DeclaresID && e.Type().IsRegular() && f.Reads(e.Name()) {
				content, err = fsutil.ReadGuarded(filepath.Join(targetAbs, filepath.FromSlash(rel)), maxEmbarkFileBytes)
				if errors.Is(err, fs.ErrNotExist) {
					continue
				}
				if err != nil {
					return fmt.Errorf("reading the id of %s: %w", rel, err)
				}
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
		var found []string
		stops := false
		for _, id := range ids {
			n := len(found)
			if paths := held[f.Name][id]; len(paths) > 0 {
				found = append(found, id+" already stands in the target as "+strings.Join(paths, " and "))
			}
			if first, ok := incoming[id]; ok {
				found = append(found, id+" comes twice in the lifeboat, also as "+first)
			} else {
				incoming[id] = p.LifeboatPath
			}
			if len(found) > n && (f.Shares == nil || !f.Shares(id)) {
				stops = true
			}
		}
		detail := strings.Join(found, "; ")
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
