package scaffold

// kind.go — the kind-shaped scaffold (itd-2609150819432059, decisions 4–7).
//
// A plugin keeps the shipped set: release.yml, auto-release.yml, the runbook and
// the reviews-charter check. Any other declared kind receives the gate workflow
// as a file of its own — the release template rendered as gate plumbing plus a
// named empty build job — the runbook and the charter check, the empty
// [Unreleased] anchor when it has no changelog, and auto-release.yml only when
// no release workflow of its own is already in charge. An existing release
// workflow is never opened; the report names it and prints what to add to it.

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/changelog"
)

// The non-plugin kind's files.
const (
	// GateWorkflowName is the gate workflow's file name.
	GateWorkflowName = "abcd-release-gate.yml"
	// GateWorkflowPath is where the gate workflow is written.
	GateWorkflowPath = ".github/workflows/" + GateWorkflowName
	// ChangelogPath is the release record the changelog-driven path reads.
	ChangelogPath = "CHANGELOG.md"
	// ChangelogAnchor is the changelog a repository with none receives: the
	// empty [Unreleased] anchor and nothing else (decision 7). History before
	// adoption is not represented.
	ChangelogAnchor = "# Changelog\n\n## [Unreleased]\n"
)

// ownReleaseWorkflows are the paths a repository's own release workflow is
// found at. A non-plugin kind is never written one of them, so a file there is
// the repository's, not abcd's.
var ownReleaseWorkflows = changelog.ReleaseWorkflowPaths

// gateCallStanza is the job a repository's own release workflow adds to call
// the gate before it builds. The gate's tag and release jobs declare
// contents: write, and a called workflow's jobs may not ask for more than the
// calling job grants, so the stanza grants it; with create_tag and publish
// false those jobs are skipped and write nothing.
const gateCallStanza = `jobs:
  abcd-release-gate:
    uses: ./.github/workflows/` + GateWorkflowName + `
    with:
      tag: ${{ github.ref_name }}
      publish: false
    permissions:
      contents: write
  # ...and on the job that builds and publishes:
  #   needs: abcd-release-gate
`

// GateSubstitutions is the fact set a non-plugin kind's gate renders with: the
// bare profile rendered as the gate workflow. own names the repository's own
// release workflow when it has one, which the runbook then describes as the
// gate's caller.
func GateSubstitutions(defaultBranch, own string) Substitutions {
	subs := BareSubstitutions(defaultBranch)
	subs.Gate = true
	subs.ReleaseWorkflow = GateWorkflowName
	subs.OwnReleaseWorkflow = own
	if own != "" {
		subs.CallStanza = gateCallStanza
	}
	return subs
}

// findOwnReleaseWorkflow returns the repository's own release workflow,
// repo-relative, or "" when it has none. Lstat, so a link there counts as
// present: it is never opened, only left alone.
func findOwnReleaseWorkflow(repoRoot string) string {
	for _, rel := range ownReleaseWorkflows {
		if _, err := os.Lstat(filepath.Join(repoRoot, filepath.FromSlash(rel))); err == nil {
			return rel
		}
	}
	return ""
}

// fileAt reports that something stands at rel. Lstat: a link there counts.
func fileAt(repoRoot, rel string) bool {
	_, err := os.Lstat(filepath.Join(repoRoot, filepath.FromSlash(rel)))
	return err == nil
}

// notStartedByAutoRelease names the repository's own workflows that run on a
// published release or a pushed tag. auto-release.yml makes both with the
// built-in token, and such an event starts no workflow, so each of them stays
// still after a release and no run is red. A workflow auto-release.yml calls
// itself does run, and is not named. The files abcd writes are left out;
// release.yml is one of them for a plugin alone. A file that cannot be read is
// left to UnreadWorkflows.
func notStartedByAutoRelease(repoRoot string, plugin bool) []string {
	var found []string
	called := map[string]bool{}
	judge := func(name, src string) {
		if startsOnReleaseOrTag(src) {
			found = append(found, name)
		}
	}
	forEachWorkflow(repoRoot, judge, func(string, string) {}, func(name, src string, err error) {
		if err != nil {
			return
		}
		switch workflowsDir + "/" + name {
		case AutoReleaseYMLPath:
			wf, err := readWorkflow(src)
			if err != nil {
				return
			}
			for _, job := range wf.jobs {
				if file, ok := strings.CutPrefix(job.calls, "./"+workflowsDir+"/"); ok {
					called[file] = true
				}
			}
		case ReleaseYMLPath:
			if !plugin {
				judge(name, src)
			}
		}
	})
	var names []string
	for _, name := range found {
		if !called[name] {
			names = append(names, writableWorkflowName(name))
		}
	}
	slices.Sort(names)
	return names
}

// startsOnReleaseOrTag reports that a workflow runs on a release event or on a
// pushed tag, and does not follow auto-release by `workflow_run`. A push with
// no branch or tag filter runs on tags too, and so does every such CI
// workflow, so it counts only where the file speaks of a tag ref.
func startsOnReleaseOrTag(src string) bool {
	wf, err := readWorkflow(src)
	if err != nil {
		return false
	}
	if run, ok := wf.on.events["workflow_run"]; ok && slices.Contains(run.filters["workflows"], "auto-release") {
		return false
	}
	if _, ok := wf.on.events["release"]; ok {
		return true
	}
	push, ok := wf.on.events["push"]
	switch {
	case !ok:
		return false
	case push.has("tags") || push.has("tags-ignore"):
		return true
	case push.has("branches") || push.has("branches-ignore"):
		return false
	}
	return strings.Contains(src, "refs/tags") || strings.Contains(src, "ref_type")
}

// isGoModule reports whether the repository carries a go.mod.
func isGoModule(repoRoot string) bool {
	info, err := os.Lstat(filepath.Join(repoRoot, "go.mod"))
	return err == nil && info.Mode().IsRegular()
}
