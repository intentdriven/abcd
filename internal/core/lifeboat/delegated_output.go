package lifeboat

// delegated_output.go — the post-pack layer of a lifeboat: what the later
// disembark verbs write into it once it is packed. The writers, the manifest
// exclusion and the re-pack check all read the one list here.
//
// A re-pack replaces the whole destination and carries none of that layer over,
// so it refuses to discard delegated output unless the caller asks for the
// replacement (iss-2611040555097951).

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// The post-pack files with a fixed name. The review's two directories are
// reviewArtefactDir and legacyReviewDir.
const (
	lessonsRel            = "graveyard/lessons.json"
	lowConfidenceRel      = "graveyard/low-confidence"
	principlesRel         = "principles.json"
	principlesRenderRel   = "principles.md"
	pressReleaseRel       = "press-release.json"
	pressReleaseRenderRel = "press-release.md"
)

// postPackFamily is one writer's output: fixed files, or a directory every file
// of which is its own.
type postPackFamily struct {
	files []string
	dir   string
	// hasDeterministicMode: the verb also runs with no payload, and its .json
	// record names which of the two modes wrote it.
	hasDeterministicMode bool
}

// postPackFamilies lists the whole layer. A writer of a new family adds it here:
// a file written outside the list is hashed by verifyManifest, so the lifeboat
// stops verifying.
var postPackFamilies = []postPackFamily{
	{files: []string{lessonsRel}},
	{dir: lowConfidenceRel},
	{files: []string{principlesRel, principlesRenderRel}, hasDeterministicMode: true},
	{files: []string{pressReleaseRel, pressReleaseRenderRel}, hasDeterministicMode: true},
	{dir: reviewArtefactDir, hasDeterministicMode: true},
	{dir: legacyReviewDir, hasDeterministicMode: true},
}

// DelegatedOutputError refuses a re-pack over a lifeboat holding delegated
// output. Nothing has been written when it is returned.
type DelegatedOutputError struct {
	// Files are the lifeboat paths the re-pack would discard.
	Files []string
}

// Error shows every family the re-pack would lose: the fixed files by name,
// first, then each directory as one entry with its count, so that no family's
// size can push another out of the text. Only paths this file declares are
// printed.
func (e *DelegatedOutputError) Error() string {
	lost := map[string]bool{}
	for _, f := range e.Files {
		lost[f] = true
	}
	var parts []string
	for _, fam := range postPackFamilies {
		for _, f := range fam.files {
			if lost[f] {
				parts = append(parts, f)
			}
		}
	}
	for _, fam := range postPackFamilies {
		if fam.dir == "" {
			continue
		}
		if lost[fam.dir] {
			parts = append(parts, fam.dir+" (cannot be listed)")
		}
		n := 0
		for _, f := range e.Files {
			if strings.HasPrefix(f, fam.dir+"/") {
				n++
			}
		}
		switch {
		case n == 1:
			parts = append(parts, fam.dir+"/ (1 file)")
		case n > 1:
			parts = append(parts, fmt.Sprintf("%s/ (%d files)", fam.dir, n))
		}
	}
	return "pack: the destination lifeboat holds delegated output that a re-pack would discard, so nothing was written: " +
		strings.Join(parts, ", ")
}

// delegatedOutput lists the post-pack files in the lifeboat at dir that a
// re-pack would discard and only a delegated step could make again. It leaves
// out a file only on a record saying a deterministic run wrote it: what cannot
// be read, or cannot be shown to be absent, is listed.
func delegatedOutput(dir string) ([]string, error) {
	return delegatedOutputWithin(dir, maxEmbarkTotalBytes)
}

// delegatedOutputWithin is delegatedOutput with the bound on what it reads
// injected, so a test can exercise it at an affordable scale. A record past the
// bound is listed without being read.
func delegatedOutputWithin(dir string, budget int64) ([]string, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("pack: cannot inspect destination: %w", err)
	}
	defer root.Close()
	records := recordModes{root: root, left: budget, said: map[string]bool{}}

	var out []string
	for _, fam := range postPackFamilies {
		rels := fam.files
		if fam.dir != "" {
			rels = postPackDirFiles(root, fam.dir)
		}
		for _, rel := range rels {
			if _, err := root.Lstat(rel); err != nil && notPresent(err) {
				continue
			}
			if fam.hasDeterministicMode && records.deterministic(rel) {
				continue
			}
			out = append(out, rel)
		}
	}
	return out, nil
}

// listLifeboatDir is how the check lists a directory: unlike the other walks, a
// listing that fails is an error here, never an empty directory. A package var
// so a test can fail it, which no fixture can do to a directory that opens.
var listLifeboatDir = readDirListing

// postPackDirFiles lists the files under one post-pack directory. Where dir is
// not a real directory, or cannot be walked, dir itself stands for what it
// holds. A Finder's .DS_Store is nothing a step wrote.
func postPackDirFiles(root *os.Root, dir string) []string {
	fi, err := root.Lstat(dir)
	if err != nil && notPresent(err) {
		return nil
	}
	if err != nil || !fi.IsDir() {
		return []string{dir}
	}
	sub, err := openWalkDir(root, filepath.FromSlash(dir))
	if err != nil {
		return []string{dir}
	}
	defer sub.Close()
	rels, err := walkLifeboatFilesListing(sub, maxEmbarkFiles, maxDirEntries, maxEmbarkDepth, listLifeboatDir)
	if err != nil {
		return []string{dir}
	}
	var out []string
	for _, rel := range rels {
		if path.Base(rel) != ".DS_Store" {
			out = append(out, path.Join(dir, rel))
		}
	}
	return out
}

// recordModes answers which records say a deterministic run wrote them, reading
// each once and no more than left bytes in all.
type recordModes struct {
	root *os.Root
	left int64
	said map[string]bool
}

// deterministic reports whether the record behind rel, itself or the .json
// beside a .md rendering, says a deterministic run wrote it.
func (m *recordModes) deterministic(rel string) bool {
	var record string
	switch path.Ext(rel) {
	case ".json":
		record = rel
	case ".md":
		record = strings.TrimSuffix(rel, ".md") + ".json"
	default:
		return false
	}
	said, read := m.said[record]
	if !read {
		said = m.read(record)
		m.said[record] = said
	}
	return said
}

func (m *recordModes) read(record string) bool {
	fi, err := m.root.Lstat(record)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > m.left {
		return false
	}
	m.left -= fi.Size()
	data, err := readLifeboatFile(m.root, record)
	if err != nil {
		return false
	}
	var head struct {
		Mode SynthesisMode `json:"mode"`
	}
	return json.Unmarshal(data, &head) == nil && head.Mode == ModeDeterministic
}

// refuseDelegatedOutput is the pack's check on its destination, made once the
// gate has passed it and again just before it is replaced. An absent or empty
// destination holds nothing. Anything else must still read as a lifeboat, or it
// is refused: it cannot be shown to hold nothing. With replaceDelegated the
// caller has confirmed that delegated output may go, so that output is not
// looked for and only the refusals before it apply.
func refuseDelegatedOutput(dest string, replaceDelegated bool) error {
	fi, err := os.Lstat(dest)
	if err != nil {
		if notPresent(err) {
			return nil
		}
		return fmt.Errorf("pack: cannot inspect destination: %w", err)
	}
	if fi.IsDir() {
		hasEntries, err := fsutil.DirHasEntries(dest)
		if err != nil {
			return fmt.Errorf("pack: cannot inspect destination: %w", err)
		}
		if !hasEntries {
			return nil
		}
	}
	if !isAbcdLifeboat(dest) {
		return fmt.Errorf("pack: the destination is not empty and carries no parseable %s, so what it holds cannot be inspected; refusing to replace it", ProvenanceName)
	}
	if replaceDelegated {
		return nil
	}
	files, err := delegatedOutput(dest)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		return &DelegatedOutputError{Files: files}
	}
	return nil
}

// manifestExclusions are the paths manifest_sha256 leaves out: the provenance
// file, which cannot hash itself, and the post-pack layer.
func manifestExclusions() (exact, prefixes []string) {
	exact = []string{ProvenanceName}
	for _, fam := range postPackFamilies {
		exact = append(exact, fam.files...)
		if fam.dir != "" {
			prefixes = append(prefixes, fam.dir+"/")
		}
	}
	return exact, prefixes
}
