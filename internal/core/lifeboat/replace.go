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
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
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
	// Unsealed says the lifeboat's files no longer match its manifest, so
	// Paths holds every file the new pack would not write back unchanged.
	Unsealed bool
}

func (e *LaterWorkError) Error() string {
	msg := "the lifeboat at the destination holds what packing does not write, and replacing it would remove: " +
		strings.Join(sanitizeAll(e.Paths), ", ")
	if e.Unsealed {
		msg += " (its files no longer match its manifest, so each one this pack would not write back unchanged is named)"
	}
	return msg
}

// standing is what stands in a folder a pack is about to replace.
type standing struct {
	files    []standingFile // every entry that is not a directory
	dirs     []string       // every directory, each before what it holds
	lost     []string       // what replacing it would lose, named and sorted
	unsealed bool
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
		return standing{}, &LaterWorkError{Paths: s.lost, Unsealed: s.unsealed}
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
		empty []string // directories holding nothing but Finder metadata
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
			empty = append(empty, prefix)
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
	if !sealed || ManifestSHA256(packed) != prov.ManifestSHA256 {
		s.unsealed = true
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
	s.lost = nameLost(s, empty, lost, planned)
	return s, nil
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
func nameLost(s standing, empty []string, lost map[string]bool, planned []PlannedFile) []string {
	stays := map[string]bool{} // folders that hold something kept or packed again
	keep := func(rel string) {
		for d := path.Dir(rel); d != "."; d = path.Dir(d) {
			stays[d] = true
		}
	}
	for _, f := range planned {
		keep(f.Path)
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

// removeStanding deletes from the folder at dir exactly what s read there, and
// then the folder. It reports false when the folder is still there, which is
// what happens when something arrived or changed after the read: that is left
// where it is rather than removed unseen.
func removeStanding(dir string, s standing) bool {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return false
	}
	defer root.Close()
	for _, f := range s.files {
		now, err := root.Lstat(f.rel)
		if err != nil || !os.SameFile(f.info, now) || f.info.Size() != now.Size() || !f.info.ModTime().Equal(now.ModTime()) {
			continue
		}
		_ = root.Remove(f.rel)
	}
	// Deepest first. A folder that still holds something refuses its removal.
	for _, d := range slices.Backward(s.dirs) {
		_ = root.Remove(path.Join(d, finderMetadata))
		_ = root.Remove(d)
	}
	_ = root.Remove(finderMetadata)
	return os.Remove(dir) == nil
}
