package changelog

// aftermerge.go — what tags a rolled version once it is merged
// (iss-2612232243292255). The scaffold gives different projects different
// files, so no text about the merge may be fixed. A plugin, and an application
// with no release workflow of its own, have auto-release.yml, which tags the
// merged commit. A project that keeps its own release.yml or release.yaml has
// none, and tags it by hand.

import (
	"bytes"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/core/github"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// AutoReleaseWorkflowPath is the workflow that tags a merged version.
const AutoReleaseWorkflowPath = ".github/workflows/auto-release.yml"

// ReleaseWorkflowPaths are the two names a release workflow is found under.
var ReleaseWorkflowPaths = []string{".github/workflows/release.yml", ".github/workflows/release.yaml"}

// AfterMerge is what a checkout says about the tag of a version once merged.
type AfterMerge struct {
	// AutoRelease reports that the checkout has the auto-release.yml abcd
	// writes.
	AutoRelease bool
	// MergeFirst reports that this workflow is not on the default branch as
	// last fetched, or that cannot be read.
	MergeFirst bool
	// HeldBack reports that the version asked about was already dated in
	// CHANGELOG.md when the workflow arrived there, so it never releases it.
	HeldBack bool
	// TagPublishes reports that the workflow calls release.yml, a plugin's,
	// which also starts on a pushed tag. Set where the workflow holds back.
	TagPublishes bool
	// OwnWorkflow is the file name of the project's own workflow that may act
	// on the merge: an auto-release.yml abcd did not write, or, with none,
	// release.yml or release.yaml. "" for none.
	OwnWorkflow string
	// NotAbcds says why an auto-release.yml is not taken for abcd's, where
	// OwnWorkflow names it.
	NotAbcds string
	// OtherHost reports that origin names a host abcd does not know for
	// GitHub, so whether GitHub's workflows run there is not known.
	OtherHost bool
}

// ReadAfterMerge reads root's AfterMerge. version is the dated version asked
// about, bare ("1.2.3"), or "" where none is dated yet. It reads no network.
func ReadAfterMerge(root, version string) AfterMerge {
	a := AfterMerge{OtherHost: onAnotherHost(root)}
	if fileAt(root, AutoReleaseWorkflowPath) {
		data := autoReleaseSource(root)
		if !bytes.Contains(data, []byte(scaffoldedMarker)) {
			a.OwnWorkflow = path.Base(AutoReleaseWorkflowPath)
			a.NotAbcds = "is not the one abcd writes, so what it does is this project's own"
			if data == nil {
				a.NotAbcds = "cannot be read, so abcd does not know what it does"
			}
			return a
		}
		a.AutoRelease = true
		// An older scaffold's workflow holds nothing back: it releases a
		// version merged together with it.
		if bytes.Contains(data, []byte(holdBackMarker)) {
			landed, heldBack := autoReleaseArrival(root, version)
			a.MergeFirst, a.HeldBack = !landed, heldBack
			a.TagPublishes = bytes.Contains(data, []byte("uses: ./"+ReleaseWorkflowPaths[0]+"\n"))
		}
		return a
	}
	for _, rel := range ReleaseWorkflowPaths {
		if fileAt(root, rel) {
			a.OwnWorkflow = path.Base(rel)
			break
		}
	}
	return a
}

// onAnotherHost reports that origin names a host abcd does not know for GitHub:
// one with a dot that is not github.com, ghe.com or under ghe.com. A name with
// no dot is an ssh alias.
func onAnotherHost(root string) bool {
	url, err := gitutil.RunCapped(root, maxSnapshotListing, "remote", "get-url", "origin")
	if err != nil {
		return false
	}
	r, ok := github.SplitRemote(url)
	return ok && !r.OnGitHub() && strings.Contains(r.Host, ".") && r.Host != "ghe.com" && !strings.HasSuffix(r.Host, ".ghe.com")
}

// IsScaffoldedAutoRelease reports that root's auto-release.yml is one abcd
// wrote, this version's or an earlier one's.
func IsScaffoldedAutoRelease(root string) bool {
	return bytes.Contains(autoReleaseSource(root), []byte(scaffoldedMarker))
}

// fileAt reports that something stands at rel. Lstat: a link there counts, and
// is never followed.
func fileAt(root, rel string) bool {
	_, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
	return err == nil
}

// scaffoldedMarker is in every auto-release.yml abcd has written, and
// holdBackMarker is what one with the hold-back step prints when it holds a
// version back.
const (
	scaffoldedMarker = "steps.detect.outputs.need_tag"
	holdBackMarker   = "was already dated in CHANGELOG.md when $workflow arrived"
)

// autoReleaseSource is the checkout's auto-release.yml, nil where it cannot be
// read. It reads inside an os.Root, so no link leads out of the repository.
func autoReleaseSource(root string) []byte {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil
	}
	defer r.Close()
	data, err := fsutil.ReadGuardedInRoot(r, AutoReleaseWorkflowPath, maxWorkflowBytes)
	if err != nil {
		return nil
	}
	return data
}

// maxWorkflowBytes bounds the read of a workflow file.
const maxWorkflowBytes = 1 << 20

// autoReleaseArrival reads the default branch as last fetched the way the
// scaffolded auto-release.yml reads its history: the workflow releases no
// version already dated in the commit that last added it on the branch's
// first-parent line. landed is false where the branch lacks the workflow, the
// clone is shallow, or anything cannot be read.
func autoReleaseArrival(root, version string) (landed, heldBack bool) {
	ref := gitutil.TrackedDefaultBranch(root, "origin")
	if ref == "" {
		return false, false
	}
	if shallow, err := isShallow(root); err != nil || shallow {
		return false, false
	}
	listed, err := gitutil.RunCappedAsStored(root, maxSnapshotListing, "ls-tree", "--name-only", ref, "--", AutoReleaseWorkflowPath)
	if err != nil || listed == "" {
		return false, false
	}
	arrived, err := gitutil.RunCappedAsStored(root, maxSnapshotListing, "log", "--first-parent", "--diff-merges=first-parent",
		"--no-patch", "--no-renames", "--diff-filter=A", "--format=%H", "--max-count=1", ref, "--", AutoReleaseWorkflowPath)
	if err != nil || arrived == "" {
		return false, false
	}
	if version == "" {
		return true, false
	}
	entry, err := gitutil.RunCappedAsStored(root, maxSnapshotListing, "ls-tree", arrived, "--", "CHANGELOG.md")
	if err != nil || strings.HasPrefix(entry, "120000 ") {
		// A linked changelog is read by the workflow and not followed here.
		return false, false
	}
	if entry == "" {
		return true, false
	}
	content, err := gitutil.RunCappedAsStored(root, MaxChangelogBytes, "cat-file", "blob", arrived+":CHANGELOG.md")
	if err != nil {
		return false, false
	}
	EachDatedRelease([]byte(content), func(r DatedRelease) bool {
		heldBack = r.Version == version
		return !heldBack
	})
	return true, heldBack
}

// inFlightStep is what the release-in-flight refusal tells a person to do about
// tag, the dated version that is not tagged yet. It names the tag to push only
// where auto-release.yml will not make it, or may not.
func inFlightStep(a AfterMerge, tag string) string {
	// Only what rests on auto-release.yml depends on the host.
	if a.OtherHost && a.AutoRelease {
		here := a
		here.OtherHost = false
		return "origin is not on github.com. Where GitHub's workflows do not run there, tag the merged commit " + tag +
			" and push the tag. Where they do, this holds. " + inFlightStep(here, tag)
	}
	then := " abcd's workflows publish no release for that tag, though a workflow of the project's own that runs " +
		"on a pushed tag does start."
	if a.TagPublishes {
		then = " Pushing that tag starts release.yml where the tagged commit has it, which publishes the release."
	}
	switch {
	case a.AutoRelease && a.HeldBack:
		return tag + " was already dated in CHANGELOG.md when auto-release.yml arrived on the default branch, so that " +
			"workflow never releases it: tag the merged commit " + tag + " and push the tag." + then
	case a.AutoRelease && !a.MergeFirst:
		return "Once it is merged, auto-release.yml tags it: wait for that, then fetch the tags. Where no tag appears, " +
			"read that workflow's run."
	case a.AutoRelease:
		return "auto-release.yml is not on the default branch as last fetched, or that cannot be read. A version merged " +
			"together with the workflow is not released, so merge the workflow first, on its own. Where " + tag +
			" is merged before the workflow or together with it, tag that merged commit " + tag + " and push the tag." + then
	case a.OwnWorkflow == path.Base(AutoReleaseWorkflowPath):
		return "auto-release.yml here " + a.NotAbcds + ": where it does not tag the merged commit, tag that commit " +
			tag + " and push the tag."
	case a.OwnWorkflow != "":
		return "There is no auto-release.yml, so nothing tags the merge for you: tag the merged commit " + tag +
			", the way this project does, and push the tag."
	default:
		return "No release workflow is here, so nothing tags the merge for you: tag the merged commit " + tag +
			" and push the tag."
	}
}
