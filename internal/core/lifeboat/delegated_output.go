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

// maxNamedDelegatedFiles bounds how many paths the refusal's text names.
const maxNamedDelegatedFiles = 20

func (e *DelegatedOutputError) Error() string {
	var names []string
	for _, f := range e.Files[:min(len(e.Files), maxNamedDelegatedFiles)] {
		names = append(names, sanitize(f))
	}
	text := "pack: the destination lifeboat holds delegated output that a re-pack would discard, so nothing was written: " +
		strings.Join(names, ", ")
	if n := len(e.Files) - len(names); n > 0 {
		text += fmt.Sprintf(" and %d more", n)
	}
	return text
}

// delegatedOutput lists the post-pack files in the lifeboat at dir that a
// re-pack would discard and only a delegated step could make again. It leaves
// out a file only on a record saying a deterministic run wrote it: what cannot
// be read, or cannot be shown to be absent, is listed.
func delegatedOutput(dir string) ([]string, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("pack: cannot inspect destination: %w", err)
	}
	defer root.Close()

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
			if fam.hasDeterministicMode && deterministicRecord(root, rel) {
				continue
			}
			out = append(out, rel)
		}
	}
	return out, nil
}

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
	rels, err := walkLifeboatFiles(sub)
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

// deterministicRecord reports whether the record behind rel, itself or the
// .json beside a .md rendering, says a deterministic run wrote it.
func deterministicRecord(root *os.Root, rel string) bool {
	var record string
	switch path.Ext(rel) {
	case ".json":
		record = rel
	case ".md":
		record = strings.TrimSuffix(rel, ".md") + ".json"
	default:
		return false
	}
	data, err := readLifeboatFile(root, record)
	if err != nil {
		return false
	}
	var head struct {
		Mode SynthesisMode `json:"mode"`
	}
	return json.Unmarshal(data, &head) == nil && head.Mode == ModeDeterministic
}

// refuseDelegatedOutput is the pack's check on a destination the gate passed.
// Only an existing lifeboat can hold the layer: an absent or empty destination
// yields nothing.
func refuseDelegatedOutput(dest string) error {
	if !isAbcdLifeboat(dest) {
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
