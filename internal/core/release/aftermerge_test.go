package release

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/launch/scaffold"
	"github.com/intentdriven/abcd/internal/gittest"
)

// iss-2612232243292255: what a cut says about the merge follows the workflows
// the project has, and the scaffold gives the kinds of project different ones.

// mergeKind is one kind of project: its declared kind and the release workflow
// of its own, if it keeps one.
type mergeKind struct{ name, kind, own string }

var (
	// autoKinds are written auto-release.yml.
	autoKinds = []mergeKind{
		{name: "plugin", kind: "plugin"},
		{name: "application without a release workflow", kind: "application"},
	}
	// ownKinds keep their own release workflow and are written none.
	ownKinds = []mergeKind{
		{name: "application with release.yml", kind: "application", own: "release.yml"},
		{name: "application with release.yaml", kind: "application", own: "release.yaml"},
	}
)

// unscaffoldedProject is a project of kind k released at v0.4.0, before the
// scaffold has run.
func unscaffoldedProject(t *testing.T, k mergeKind) *gittest.Repo {
	t.Helper()
	r := gittest.NewRepo(t)
	writeSurface(t, r, liveSurface())
	r.Write("CHANGELOG.md", "# Changelog\n\n## [Unreleased]\n\n## [0.4.0] - 2026-07-01\n\n### Added\n\n- the base.\n")
	r.Write(shippedDir+"README.md", "# shipped\n")
	r.Write(".abcd/config/artefact.json", `{"kind": "`+k.kind+`"}`+"\n")
	if k.own != "" {
		r.Write(".github/workflows/"+k.own, "name: release\non:\n  push:\n    tags: ['v*']\njobs: {}\n")
	}
	r.Commit("the released state")
	r.Git("tag", "v0.4.0")
	return r
}

func scaffoldProject(t *testing.T, r *gittest.Repo) {
	t.Helper()
	if _, err := scaffold.Scaffold(scaffold.Request{RepoRoot: r.Root()}); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}
}

// scaffoldedProject is unscaffoldedProject with the scaffold's files committed,
// and, when landed, on the default branch as last fetched.
func scaffoldedProject(t *testing.T, k mergeKind, landed bool) *gittest.Repo {
	t.Helper()
	r := unscaffoldedProject(t, k)
	scaffoldProject(t, r)
	r.Commit("the release machinery")
	if landed {
		r.Git("update-ref", "refs/remotes/origin/main", "HEAD")
	}
	return r
}

func lastStep(t *testing.T, r *gittest.Repo) string {
	t.Helper()
	p, err := ReceiptsProtocolFor(r.Root())
	if err != nil {
		t.Fatalf("ReceiptsProtocolFor: %v", err)
	}
	return p.Steps[len(p.Steps)-1]
}

func wantAll(t *testing.T, what, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("%s does not say %q:\n%s", what, w, got)
		}
	}
}

func wantNone(t *testing.T, what, got string, banned ...string) {
	t.Helper()
	for _, b := range banned {
		if strings.Contains(got, b) {
			t.Errorf("%s says %q:\n%s", what, b, got)
		}
	}
}

func TestReceiptsProtocolSaysWhatTagsTheMergeInEachKindOfProject(t *testing.T) {
	for _, k := range autoKinds {
		t.Run(k.name, func(t *testing.T) {
			step := lastStep(t, scaffoldedProject(t, k, true))
			wantAll(t, "the last step", step, "auto-release workflow tags the merged commit")
			wantNone(t, "the last step", step, "nothing abcd wrote tags", "merge the workflow first", "push the tag")

			step = lastStep(t, scaffoldedProject(t, k, false))
			wantAll(t, "the last step before the workflow has landed", step,
				"not on the default branch", "merged together with the workflow is not released", "merge the workflow first")
		})
	}
	for _, k := range ownKinds {
		t.Run(k.name, func(t *testing.T) {
			step := lastStep(t, scaffoldedProject(t, k, true))
			wantAll(t, "the last step", step, "tag the merged commit", "push the tag", "`"+k.own+"`")
			wantNone(t, "the last step", step, "auto-release workflow tags", "nothing tags or publishes")
		})
	}
	t.Run("no release workflow yet", func(t *testing.T) {
		step := lastStep(t, unscaffoldedProject(t, mergeKind{kind: "application"}))
		wantAll(t, "the last step", step, "abcd launch scaffold", "Merge them first")
	})
}

// fixedSince adds one finished fix to the project, so a cut derives v0.4.1.
func fixedSince(t *testing.T, r *gittest.Repo) {
	t.Helper()
	r.Record(resolvedDir+"iss-51-crash.md", "iss-51", "fix")
	r.Commit("resolve a fix")
}

func practiceEffects(t *testing.T, r *gittest.Repo) map[string]string {
	t.Helper()
	raw := marshalPayload(t, "v0.4.1", []ChangelogEntry{
		{Section: SectionFixed, Records: []string{"iss-51"}, Text: "**The crash is gone.** It no longer crashes."},
	})
	plan, err := PlanIngest(r.Root(), liveSurface(), raw, cutAt)
	if err != nil {
		t.Fatalf("PlanIngest: %v", err)
	}
	out := map[string]string{}
	for _, e := range plan.Plan.Effects {
		out[e.Effect] = e.Target
	}
	if len(out) != 3 {
		t.Fatalf("effects = %v, want tag, push and release; refusals: %+v", out, plan.Result.Cut.Refusals)
	}
	return out
}

func TestPracticeRunSaysWhoTagsInEachKindOfProject(t *testing.T) {
	for _, k := range autoKinds {
		t.Run(k.name, func(t *testing.T) {
			r := scaffoldedProject(t, k, true)
			fixedSince(t, r)
			tag := practiceEffects(t, r)["tag"]
			wantAll(t, "the tag effect", tag, "v0.4.1", "by the auto-release workflow")
			wantNone(t, "the tag effect", tag, "merge the workflow first", "by you")

			r = scaffoldedProject(t, k, false)
			fixedSince(t, r)
			wantAll(t, "the tag effect before the workflow has landed", practiceEffects(t, r)["tag"],
				"merged together with it is not released", "merge the workflow first")
		})
	}
	for _, k := range ownKinds {
		t.Run(k.name, func(t *testing.T) {
			r := scaffoldedProject(t, k, true)
			fixedSince(t, r)
			effects := practiceEffects(t, r)
			wantAll(t, "the tag effect", effects["tag"], "v0.4.1", "by you")
			wantAll(t, "the push effect", effects["push"], "v0.4.1", "by you")
			wantAll(t, "the release effect", effects["release"], k.own)
			for name, target := range effects {
				wantNone(t, "the "+name+" effect", target, "by the release workflow", "by the auto-release workflow")
			}
		})
	}
}

// afterTag is what follows a tag pushed by hand where auto-release.yml holds a
// version back, by declared kind.
var afterTag = map[string]string{
	"plugin": "starts release.yml",
	"application": "abcd's workflows publish no release for that tag, though a workflow of the project's own " +
		"that runs on a pushed tag does start",
}

// rollHeading dates v0.4.1 and commits it, so the release is in flight.
func rollHeading(r *gittest.Repo) {
	r.Write("CHANGELOG.md", "# Changelog\n\n## [Unreleased]\n\n## [0.4.1] - 2026-07-21\n\n### Fixed\n\n- the fix.\n\n"+
		"## [0.4.0] - 2026-07-01\n\n### Added\n\n- the base.\n")
	r.Commit("roll 0.4.1")
}

func inFlightReason(t *testing.T, r *gittest.Repo) string {
	t.Helper()
	for _, ref := range emit(t, r).Refusals {
		if ref.Kind == RefusalReleaseInFlight {
			return ref.Reason
		}
	}
	t.Fatal("the cut is not refused as a release in flight")
	return ""
}

func TestReleaseInFlightSaysWhatToDoInEachKindOfProject(t *testing.T) {
	for _, k := range autoKinds {
		t.Run(k.name, func(t *testing.T) {
			r := scaffoldedProject(t, k, true)
			rollHeading(r)
			reason := inFlightReason(t, r)
			wantAll(t, "the refusal", reason, "auto-release.yml tags it", "wait for that")
			wantNone(t, "the refusal", reason, "push the tag")

			r = scaffoldedProject(t, k, false)
			rollHeading(r)
			wantAll(t, "the refusal before the workflow has landed", inFlightReason(t, r),
				"merge the workflow first", "tag that merged commit v0.4.1", afterTag[k.kind])
		})
		t.Run(k.name+", version merged with the workflow", func(t *testing.T) {
			r := unscaffoldedProject(t, k)
			r.Git("checkout", "-q", "-b", "release")
			scaffoldProject(t, r)
			rollHeading(r)
			r.Git("checkout", "-q", "main")
			r.Git("merge", "-q", "--no-ff", "-m", "merge the release", "release")
			r.Git("update-ref", "refs/remotes/origin/main", "HEAD")
			reason := inFlightReason(t, r)
			wantAll(t, "the refusal", reason, "never releases it", "tag the merged commit v0.4.1 and push the tag",
				afterTag[k.kind])
			wantNone(t, "the refusal", reason, "wait for that")
		})
	}
	for _, k := range ownKinds {
		t.Run(k.name, func(t *testing.T) {
			r := scaffoldedProject(t, k, true)
			rollHeading(r)
			reason := inFlightReason(t, r)
			wantAll(t, "the refusal", reason, "tag the merged commit v0.4.1", "push the tag")
			wantNone(t, "the refusal", reason, "wait for that")
		})
	}
	// An older scaffold's auto-release.yml holds no version back, so nothing
	// says it never releases one.
	t.Run("an auto-release.yml with no hold-back", func(t *testing.T) {
		r := unscaffoldedProject(t, mergeKind{kind: "plugin"})
		r.Write(".github/workflows/auto-release.yml", "name: auto-release\non:\n  push:\n    branches: [main]\n"+
			"jobs:\n  detect:\n    outputs:\n      need_tag: ${{ steps.detect.outputs.need_tag }}\n")
		if p, err := ReceiptsProtocolFor(r.Root()); err != nil {
			t.Fatal(err)
		} else {
			wantNone(t, "the protocol", strings.Join(p.Steps, "\n"), "merge the workflow first", "not released")
		}
		rollHeading(r)
		reason := inFlightReason(t, r)
		wantAll(t, "the refusal", reason, "auto-release.yml tags it")
		wantNone(t, "the refusal", reason, "never releases", "not released", "push the tag")
	})
	t.Run("an auto-release.yml that is not abcd's", func(t *testing.T) {
		r := unscaffoldedProject(t, mergeKind{kind: "plugin"})
		r.Write(".github/workflows/auto-release.yml", "name: auto-release\non:\n  push:\n    branches: [main]\njobs: {}\n")
		p, err := ReceiptsProtocolFor(r.Root())
		if err != nil {
			t.Fatal(err)
		}
		checklist := p.Steps[len(p.Steps)-1]
		rollHeading(r)
		for what, text := range map[string]string{"the checklist": checklist, "the refusal": inFlightReason(t, r)} {
			wantAll(t, what, text, "what it does is this project's own", "push the tag")
			wantNone(t, what, text, "auto-release.yml tags it", "auto-release workflow tags", "wait for that")
		}
	})
	t.Run("an auto-release.yml that cannot be read", func(t *testing.T) {
		r := unscaffoldedProject(t, mergeKind{kind: "plugin"})
		r.Write(".github/workflows/auto-release.yml", strings.Repeat("#", 1<<20+1))
		checklist := lastStep(t, r)
		rollHeading(r)
		for what, text := range map[string]string{"the checklist": checklist, "the refusal": inFlightReason(t, r)} {
			wantAll(t, what, text, "cannot be read", "push the tag")
			wantNone(t, what, text, "not the one abcd writes")
		}
		fixed := unscaffoldedProject(t, mergeKind{kind: "plugin"})
		fixed.Write(".github/workflows/auto-release.yml", strings.Repeat("#", 1<<20+1))
		fixed.Commit("a workflow too large to read")
		fixedSince(t, fixed)
		tag := practiceEffects(t, fixed)["tag"]
		wantAll(t, "the tag effect", tag, "by you", "cannot be read")
		wantNone(t, "the tag effect", tag, "is this project's own")
		release := practiceEffects(t, fixed)["release"]
		wantAll(t, "the release effect", release, "auto-release.yml", "cannot be read")
		wantNone(t, "the release effect", release, "is this project's own")
	})
	t.Run("no release workflow at another host", func(t *testing.T) {
		r := unscaffoldedProject(t, mergeKind{kind: "application"})
		r.Git("remote", "add", "origin", "https://gitlab.com/example-org/example-repo.git")
		wantAll(t, "the checklist", lastStep(t, r), "not on github.com", "do not run",
			"tag the merged commit and push the tag")
	})
	// At a host that is not github.com abcd does not know whether GitHub's
	// workflows run, so it says what to do in each case. ghe.com is GitHub's
	// own, and a name with no dot is an ssh alias.
	for url, unknown := range map[string]bool{
		"https://gitlab.com/example-org/example-repo.git": true,
		"https://git.example.com/example-org/repo.git":    true,
		"https://github.example.com/example-org/repo.git": true,
		"git@github.com:example-org/example-repo.git":     false,
		"https://acme.ghe.com/example-org/repo.git":       false,
		"git@ghe.com:example-org/repo.git":                false,
		"git@work-alias:example-org/example-repo.git":     false,
	} {
		t.Run("origin "+url, func(t *testing.T) {
			r := scaffoldedProject(t, mergeKind{kind: "application"}, true)
			r.Git("remote", "add", "origin", url)
			checklist := lastStep(t, r)
			rollHeading(r)
			texts := map[string]string{"the checklist": checklist, "the refusal": inFlightReason(t, r)}
			for what, text := range texts {
				if unknown {
					wantAll(t, what, text, "not on github.com", "do not run there", "push the tag", "Where they do")
					wantNone(t, what, text, "no workflow of GitHub runs there")
				} else {
					wantNone(t, what, text, "not on github.com")
				}
			}
			if unknown {
				wantAll(t, "the checklist", texts["the checklist"], "the auto-release workflow tags the merged commit")
				wantAll(t, "the refusal", texts["the refusal"], "auto-release.yml tags it: wait for that")
				fixed := scaffoldedProject(t, mergeKind{kind: "application"}, true)
				fixed.Git("remote", "add", "origin", url)
				fixedSince(t, fixed)
				effects := practiceEffects(t, fixed)
				wantAll(t, "the tag effect", effects["tag"], "by the auto-release workflow",
					"not on github.com", "do not run there, tag the merged commit")
				wantAll(t, "the push effect", effects["push"], "else by you")
				wantAll(t, "the release effect", effects["release"], "else by you")
			}
		})
	}
	t.Run("no release workflow", func(t *testing.T) {
		r := unscaffoldedProject(t, mergeKind{kind: "application"})
		rollHeading(r)
		wantAll(t, "the refusal", inFlightReason(t, r), "No release workflow is here", "tag the merged commit v0.4.1")
	})
}
