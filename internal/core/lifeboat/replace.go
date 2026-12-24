package lifeboat

// replace.go — what a re-pack may remove without being asked
// (iss-2611040555097951). Packing replaces the whole folder, and the steps that
// run after a pack write into it what packing cannot make again. So before a
// lifeboat is replaced, what stands there is read, and anything packing does not
// write is a refusal unless the caller asked for the replacement.
//
// "Later output" is the manifest's own excluded set (isManifestExcluded), less
// the provenance file the pack writes. Everything else in a lifeboat is what a
// pack wrote exactly while it still matches the sealed manifest; once it does
// not, only a file the new pack writes back byte for byte is known not to be
// lost. Every case that cannot be judged counts as lost, or refuses.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// finderMetadata is the file macOS's file manager leaves in a folder it has
// shown. Nobody's work is in it, so looking at a lifeboat never makes a re-pack
// ask.
const finderMetadata = ".DS_Store"

// maxStandingEntries caps the read of the folder being replaced, directories
// included. Above it the folder cannot be judged, so it is not replaced.
const maxStandingEntries = 4 * maxEmbarkFiles

// LaterWorkError refuses a pack over a lifeboat holding what packing does not
// write. Nothing has been changed when it is returned.
type LaterWorkError struct {
	// Paths are what replacing the lifeboat would remove, relative to it; a
	// folder ends in a slash and stands for everything in it.
	Paths []string
	// Unsealed says the lifeboat's files no longer match its manifest, and
	// OtherSource why it may come from another source. Either way Paths holds
	// every file the new pack would not write back unchanged.
	Unsealed    bool
	OtherSource string
}

func (e *LaterWorkError) Error() string {
	msg := "the lifeboat at the destination holds what packing does not write, and replacing it would remove: " +
		strings.Join(sanitizeAll(e.Paths), ", ")
	var why []string
	if e.OtherSource != "" {
		why = append(why, e.OtherSource)
	}
	if e.Unsealed {
		why = append(why, "its files no longer match its manifest")
	}
	if len(why) > 0 {
		msg += " (" + strings.Join(why, " and ") + ", so each file this pack would not write back unchanged is named)"
	}
	return msg
}

// asideMark is what swapIntoPlace puts after the destination's name on the
// folder it moves out of the way, and so what a later pack looks for.
const asideMark = ".abcd-prev-"

// MovedAsideError refuses a pack where nothing stands at the destination while a
// folder an earlier pack moved aside stands beside it: a pack stopped while it
// replaced a lifeboat leaves exactly that. Nothing has been changed when it is
// returned.
//
// The message names each folder by its role and the end of its name, never by
// the destination's: a refusal withholds what the caller typed.
type MovedAsideError struct {
	Endings []string // what follows the destination's name in each folder's name
}

func (e *MovedAsideError) Error() string {
	ends := strings.Join(sanitizeAll(e.Endings), ", ")
	if len(e.Endings) > 1 {
		return "nothing stands at <dest>, and earlier packs moved folders aside: those beside <dest> whose names end in " +
			ends + "; to put one back, rename it to <dest>"
	}
	return "nothing stands at <dest>, and an earlier pack moved a folder aside: the folder beside <dest> whose name ends in " +
		ends + "; to put it back, rename it to <dest>"
}

// asideUnseen is what a pack reports where the folder holding the destination
// cannot be listed: it goes on, and says what it could not look for.
const asideUnseen = "the folder holding the destination could not be listed, so a lifeboat an earlier pack moved aside there is not named"

// movedAside lists the folders an earlier pack of dest moved aside and left
// there, as paths in name order. A file or link so named is no such folder.
func movedAside(dest string) ([]string, error) {
	parent := filepath.Dir(dest)
	entries, err := os.ReadDir(parent)
	if err != nil {
		if notPresent(err) {
			return nil, nil
		}
		return nil, err
	}
	prefix := filepath.Base(dest) + asideMark
	var found []string
	for _, e := range entries {
		n := e.Name()
		if !e.IsDir() {
			continue
		}
		if strings.HasPrefix(n, prefix) || caseFoldingFS() && len(n) >= len(prefix) && strings.EqualFold(n[:len(prefix)], prefix) {
			found = append(found, filepath.Join(parent, n))
		}
	}
	return found, nil
}

// standing is what stands in a folder a pack is about to replace.
type standing struct {
	files    []standingFile // every entry that is not a directory
	dirs     []string       // every directory, each before what it holds
	lost     []string       // what replacing it would lose, named and sorted
	unsealed bool
	// otherSource says why the lifeboat may come from another source.
	otherSource string
	lostFiles   map[string]bool // the files behind lost
	empty       []string        // directories holding nothing but Finder metadata
}

// standingFile is one non-directory entry as it was read.
type standingFile struct {
	rel  string
	info fs.FileInfo
}

// judgeReplaced reads the folder at dir as the one a pack of planned is about
// to replace, and refuses it unless it is empty or an abcd lifeboat that holds
// nothing to lose, or replace says to remove what it holds.
func judgeReplaced(dir string, planned []PlannedFile, replace bool) (standing, error) {
	fi, err := os.Lstat(dir)
	if err != nil {
		return standing{}, fmt.Errorf("cannot inspect destination: %w", err)
	}
	if !fi.IsDir() {
		return standing{}, errors.New("destination exists and is not a real directory; refusing")
	}
	hasEntries, err := fsutil.DirHasEntries(dir)
	if err != nil {
		return standing{}, fmt.Errorf("cannot inspect destination: %w", err)
	}
	if !hasEntries {
		return standing{}, nil
	}
	if !isAbcdLifeboat(dir) {
		return standing{}, fmt.Errorf("destination is not empty and carries no parseable %s; refusing to overwrite a directory abcd did not produce", ProvenanceName)
	}
	s, err := readStanding(dir, planned)
	if err != nil {
		return standing{}, fmt.Errorf("cannot tell what the lifeboat at the destination holds, so it is not replaced: %w", err)
	}
	if len(s.lost) > 0 && !replace {
		return standing{}, &LaterWorkError{Paths: s.lost, Unsealed: s.unsealed, OtherSource: s.otherSource}
	}
	return s, nil
}

// readStanding walks the lifeboat at dir, following no link and opening no
// entry that is not a regular file, and works out what replacing it with
// planned would lose.
func readStanding(dir string, planned []PlannedFile) (standing, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return standing{}, err
	}
	defer root.Close()

	var (
		s     standing
		count int
	)
	var walk func(r *os.Root, prefix string, depth int) error
	walk = func(r *os.Root, prefix string, depth int) error {
		entries, err := readStandingDir(r, maxStandingEntries-count)
		if err != nil {
			return err
		}
		count += len(entries)
		if prefix != "" && !slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return e.Name() != finderMetadata }) {
			s.empty = append(s.empty, prefix)
		}
		for _, e := range entries {
			rel := path.Join(prefix, e.Name())
			info, err := r.Lstat(e.Name())
			if err != nil {
				return err
			}
			if !info.IsDir() {
				s.files = append(s.files, standingFile{rel: rel, info: info})
				continue
			}
			if depth+1 >= maxEmbarkDepth {
				return fmt.Errorf("nesting at %q exceeds the %d-level cap", sanitize(rel), maxEmbarkDepth)
			}
			s.dirs = append(s.dirs, rel)
			sub, err := openWalkDir(r, e.Name())
			if err != nil {
				return walkOpenRefusal(sanitize(rel), err)
			}
			err = walk(sub, rel, depth+1)
			sub.Close()
			if err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(root, "", 0); err != nil {
		return standing{}, err
	}

	lost := map[string]bool{}
	var packed []PlannedFile // what should be the earlier pack's own files
	total, sealed := 0, true
	for _, f := range s.files {
		regular := f.info.Mode().IsRegular()
		switch {
		case regular && (f.rel == ProvenanceName || path.Base(f.rel) == finderMetadata):
		case !regular || isManifestExcluded(f.rel):
			lost[f.rel] = true
		default:
			data, err := fsutil.ReadGuardedInRoot(root, f.rel, maxEmbarkFileBytes)
			total += len(data)
			if err != nil || total > maxEmbarkTotalBytes {
				lost[f.rel], sealed = true, false
				continue
			}
			packed = append(packed, PlannedFile{Path: f.rel, Content: data})
		}
	}
	prov, err := readProvenance(dir)
	if err != nil {
		return standing{}, err
	}
	source, err := plannedSource(planned)
	if err != nil {
		return standing{}, err
	}
	s.unsealed = !sealed || ManifestSHA256(packed) != prov.ManifestSHA256
	s.otherSource = otherSource(prov, source)
	// What this source wrote and left unchanged is written again. Anything else
	// is kept only when the new pack holds the very same bytes.
	if s.unsealed || s.otherSource != "" {
		again := make(map[string][]byte, len(planned))
		for _, f := range planned {
			again[f.Path] = f.Content
		}
		for _, f := range packed {
			if content, ok := again[f.Path]; !ok || !bytes.Equal(content, f.Content) {
				lost[f.Path] = true
			}
		}
	}
	s.lostFiles = lost
	s.lost = nameLost(s, s.empty, lost, planned, nil)
	return s, nil
}

// otherSource says why the lifeboat that prov describes may come from another
// source than planned's, or "". A shallow clone reports the oldest commit it
// holds as its root, so its root differs from a full clone's. Two sources with no
// root commit are told apart by folder name alone.
func otherSource(prov, planned Provenance) string {
	switch {
	case prov.SourceRootSHA != planned.SourceRootSHA:
		return "its source root commit differs (another repository, or a shallow clone of this one)"
	case planned.SourceRootSHA == "" && prov.SourceName != planned.SourceName:
		return "neither source has a root commit, and their folder names differ"
	}
	return ""
}

// plannedSource is the planned provenance, empty where planned holds none.
func plannedSource(planned []PlannedFile) (Provenance, error) {
	for _, f := range planned {
		if f.Path == ProvenanceName {
			var p Provenance
			if err := json.Unmarshal(f.Content, &p); err != nil {
				return Provenance{}, fmt.Errorf("the planned %s is not valid JSON: %w", ProvenanceName, err)
			}
			return p, nil
		}
	}
	return Provenance{}, nil
}

// readStandingDir lists one directory, refusing one it cannot read to the end
// or one holding more than bound entries.
func readStandingDir(r *os.Root, bound int) ([]fs.DirEntry, error) {
	f, err := r.Open(".")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries, err := f.ReadDir(bound + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if len(entries) > bound {
		return nil, fmt.Errorf("it holds more than %d entries", maxStandingEntries)
	}
	slices.SortFunc(entries, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return entries, nil
}

// nameLost names what would be lost: each lost file and each folder the pack
// would not make, a folder standing for its contents when nothing in it stays.
// still are folders that stand whatever their files say.
func nameLost(s standing, empty []string, lost map[string]bool, planned []PlannedFile, still []string) []string {
	stays := map[string]bool{} // folders that hold something kept or packed again
	keep := func(rel string) {
		for d := path.Dir(rel); d != "."; d = path.Dir(d) {
			stays[d] = true
		}
	}
	for _, f := range planned {
		keep(f.Path)
	}
	for _, d := range still {
		stays[d] = true
		keep(d)
	}
	for _, f := range s.files {
		if !lost[f.rel] && path.Base(f.rel) != finderMetadata {
			keep(f.rel)
		}
	}
	var names []string
	name := func(rel string, isDir bool) {
		parts := strings.Split(rel, "/")
		for i := 1; i < len(parts); i++ {
			if d := strings.Join(parts[:i], "/"); !stays[d] {
				names = append(names, d+"/")
				return
			}
		}
		if isDir {
			rel += "/"
		}
		names = append(names, rel)
	}
	for _, f := range s.files {
		if lost[f.rel] {
			name(f.rel, false)
		}
	}
	for _, d := range empty {
		if !stays[d] {
			name(d, true)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// removedNames names, out of what s judged lost, what deleted says was really
// removed. A file or folder that stayed is not named, and neither is a folder
// around it.
func (s standing) removedNames(deleted map[string]bool, planned []PlannedFile) []string {
	gone := map[string]bool{}
	for f := range s.lostFiles {
		if deleted[f] {
			gone[f] = true
		}
	}
	var empty, still []string
	for _, d := range s.empty {
		if deleted[d] {
			empty = append(empty, d)
		}
	}
	for _, d := range s.dirs {
		if !deleted[d] {
			still = append(still, d)
		}
	}
	return nameLost(s, empty, gone, planned, still)
}

// removeStanding deletes from the folder at dir exactly what s read there, and
// then the folder. It returns what it deleted, and false when the folder is
// still there, which is what happens when something arrived or changed after the
// read: that is left where it is rather than removed unseen.
func removeStanding(dir string, s standing) (map[string]bool, bool) {
	deleted := map[string]bool{}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return deleted, false
	}
	defer root.Close()
	for _, f := range s.files {
		now, err := root.Lstat(f.rel)
		if err != nil || !os.SameFile(f.info, now) || f.info.Size() != now.Size() || !f.info.ModTime().Equal(now.ModTime()) {
			continue
		}
		if root.Remove(f.rel) == nil {
			deleted[f.rel] = true
		}
	}
	// Deepest first. A folder that still holds something refuses its removal.
	for _, d := range slices.Backward(s.dirs) {
		_ = root.Remove(path.Join(d, finderMetadata))
		if root.Remove(d) == nil {
			deleted[d] = true
		}
	}
	_ = root.Remove(finderMetadata)
	return deleted, os.Remove(dir) == nil
}
