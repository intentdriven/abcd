package site

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The docs pages are built in one job of site.yml, and the release and the
// preview both take the finished pages from it as an archive.
const (
	docsJobName    = "docs"
	docsArtifact   = "docs-pages"
	docsArchive    = docsArtifact + ".tar.gz"
	docsPackStep   = "Pack the docs pages"
	docsUnpackStep = "Unpack the docs pages into site/docs"
)

var docsToolRe = regexp.MustCompile(`\b(pip3?|pipx|mkdocs)\b`)

// rightsOf names the write right or environment a job holds, "" for none. A job
// with no permissions block of its own takes the workflow's, and one with
// neither takes the repository's default token.
func rightsOf(flow docsFlow, job docsJob) string {
	var held []string
	if job.Environment != nil {
		held = append(held, fmt.Sprintf("environment %v", job.Environment))
	}
	perms := job.Permissions
	if perms == nil {
		perms = flow.Permissions
	}
	switch p := perms.(type) {
	case nil:
		held = append(held, "the default token")
	case string:
		if p != "read-all" {
			held = append(held, p)
		}
	case map[string]any:
		var writes []string
		for scope, v := range p {
			if v == "write" {
				writes = append(writes, scope+": write")
			}
		}
		slices.Sort(writes)
		held = append(held, writes...)
	}
	return strings.Join(held, ", ")
}

func runsDocsTools(job docsJob) bool {
	for _, s := range job.Steps {
		if docsToolRe.MatchString(s.Uses) {
			return true
		}
		for _, l := range logicalLines(s.Run) {
			if docsToolRe.MatchString(l) {
				return true
			}
		}
	}
	return false
}

// The docs are built with read access and no environment, in every workflow; in
// site.yml one job builds them.
func TestOneReadOnlyJobBuildsTheDocs(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(repoRoot(), ".github", "workflows", "*.y*ml"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no workflows: %v", err)
	}
	var inSite []string
	for _, p := range paths {
		rel := ".github/workflows/" + filepath.Base(p)
		flow := parseDocsFlow(t, rel)
		for name, job := range flow.Jobs {
			if !runsDocsTools(job) {
				continue
			}
			if held := rightsOf(flow, job); held != "" {
				t.Errorf("%s job %q builds the docs with %s; want read access alone", rel, name, held)
			}
			if rel == siteWorkflowRel {
				inSite = append(inSite, name)
			}
		}
	}
	slices.Sort(inSite)
	if !slices.Equal(inSite, []string{docsJobName}) {
		t.Errorf("%s runs pip or mkdocs in the jobs %q; want %q alone", siteWorkflowRel, inSite, docsJobName)
	}
}

// The docs job reads the repository and nothing else, and the render and the
// preview start only once it has passed: a docs job that fails or is skipped
// leaves nothing to publish or deploy.
func TestTheRenderAndThePreviewWaitForTheDocsPages(t *testing.T) {
	flow := parseDocsFlow(t, siteWorkflowRel)
	docs, ok := flow.Jobs[docsJobName]
	if !ok {
		t.Fatalf("%s has no %s job", siteWorkflowRel, docsJobName)
	}
	if got := fmt.Sprint(docs.Permissions); got != "map[contents:read]" {
		t.Errorf("the docs job's permissions are %s; want contents: read alone", got)
	}
	if docs.Environment != nil {
		t.Errorf("the docs job runs in the environment %v; want none", docs.Environment)
	}
	// Each job names a status function and reads its needs' results, since a
	// caller's skipped job turns the implicit success() false.
	want := "${{ !cancelled() && needs.resolve.result == 'success' && (needs.resolve.outputs.deploy == 'true' || needs.resolve.outputs.mode == 'preview') }}"
	if docs.If != want {
		t.Errorf("the docs job's condition is %q; want %q, the render's or the preview's", docs.If, want)
	}
	text := codeOf(topJob(t, readWorkflow(t, siteWorkflowRel), docsJobName))
	for _, banned := range []string{"secrets.", "github.token", ": write"} {
		if strings.Contains(text, banned) {
			t.Errorf("the docs job holds %q", banned)
		}
	}
	if !strings.Contains(text, "persist-credentials: false") {
		t.Errorf("the docs job's checkout keeps its token:\n%s", text)
	}
	ref := ""
	for _, s := range docs.Steps {
		if strings.HasPrefix(s.Uses, "actions/checkout@") {
			ref = fmt.Sprint(s.With["ref"])
		}
	}
	if want := "${{ needs.resolve.outputs.sha || github.sha }}"; ref != want {
		t.Errorf("the docs job checks out %q; want %q", ref, want)
	}

	for name, condition := range map[string]string{
		"render":  "${{ !cancelled() && needs.resolve.result == 'success' && needs.docs.result == 'success' && needs.resolve.outputs.deploy == 'true' }}",
		"preview": "${{ !cancelled() && needs.resolve.result == 'success' && needs.docs.result == 'success' && needs.resolve.outputs.mode == 'preview' }}",
	} {
		job := flow.Jobs[name]
		if got := fmt.Sprint(job.Needs); got != "[resolve docs]" {
			t.Errorf("%s needs %s; want resolve and docs", name, got)
		}
		// With no status function in it, GitHub starts the job only where
		// every job it needs passed.
		if job.If != condition {
			t.Errorf("%s's condition is %q; want %q", name, job.If, condition)
		}
	}
}

// The pages pass from the docs job to the render and the preview under one
// name, and are in site/docs before the site is checked and packed or uploaded.
func TestTheRenderAndThePreviewTakeTheDocsPagesBeforeTheyCheckTheSite(t *testing.T) {
	flow := parseDocsFlow(t, siteWorkflowRel)
	artifact := func(job, action string) string {
		for _, s := range flow.Jobs[job].Steps {
			if strings.HasPrefix(s.Uses, action) && strings.HasPrefix(fmt.Sprint(s.With["name"]), "docs") {
				return fmt.Sprint(s.With["name"])
			}
		}
		return ""
	}
	if got := artifact(docsJobName, "actions/upload-artifact@"); got != docsArtifact {
		t.Errorf("the docs job uploads %q; want %q", got, docsArtifact)
	}
	for job, after := range map[string]string{
		"render":  "Pack the rendered site",
		"preview": "Upload a non-production Worker version",
	} {
		if got := artifact(job, "actions/download-artifact@"); got != docsArtifact {
			t.Errorf("%s downloads %q; want %q", job, got, docsArtifact)
		}
		for _, s := range flow.Jobs[job].Steps {
			if s.With["name"] != docsArtifact {
				continue
			}
			// The folder the unpack step reads the archive from.
			if got, want := fmt.Sprint(s.With["path"]), "${{ runner.temp }}/docs-artifact"; got != want {
				t.Errorf("%s downloads the pages to %q; want %q", job, got, want)
			}
		}
		var names []string
		for _, s := range flow.Jobs[job].Steps {
			names = append(names, s.Name)
		}
		last := -1
		for _, prefix := range []string{"Render the site with", "Collect the docs pages", docsUnpackStep, "Check the rendered site", after} {
			i := slices.IndexFunc(names, func(n string) bool { return strings.HasPrefix(n, prefix) })
			if i <= last {
				t.Errorf("%s: step %q is missing or out of order in %q", job, prefix, names)
				break
			}
			last = i
		}
	}
}

type member struct {
	name, link, body string
	kind             byte
}

func writeArchive(t *testing.T, path string, members []member) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, m := range members {
		h := &tar.Header{Name: m.name, Linkname: m.link, Typeflag: m.kind, Mode: 0o644, Size: int64(len(m.body))}
		if m.kind == 0 {
			h.Typeflag = tar.TypeReg
		}
		if m.kind == tar.TypeDir {
			h.Mode = 0o755
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(m.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// filesUnder maps every file and link below root to what it holds.
func filesUnder(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			out[filepath.ToSlash(rel)] = "not a regular file: " + d.Type().String()
			return nil
		}
		b, err := os.ReadFile(p)
		out[filepath.ToSlash(rel)] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// runStep runs one step's script in work, with temp as RUNNER_TEMP, a home of its
// own and the variables given.
func runStep(t *testing.T, script, work, temp string, env ...string) (string, error) {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash unavailable")
	}
	cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", script)
	cmd.Dir = work
	cmd.Env = append(os.Environ(), "HOME="+t.TempDir(), "RUNNER_TEMP="+temp, "COPYFILE_DISABLE=1")
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// renderedTree is a runner's folders once the site is rendered: the pages
// outside site/docs, and one left inside it.
func renderedTree(t *testing.T) (top, work, temp string) {
	t.Helper()
	top = t.TempDir()
	work, temp = filepath.Join(top, "work"), filepath.Join(top, "temp")
	for rel, body := range map[string]string{
		"work/site/index.html":    "rendered\n",
		"work/site/docs/old.html": "left over\n",
	} {
		p := filepath.Join(top, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(temp, "docs-artifact"), 0o755); err != nil {
		t.Fatal(err)
	}
	return top, work, temp
}

// The render and the preview unpack the archive under site/docs, and refuse one
// that holds anything but files and folders below it, before anything is
// unpacked.
func TestAnArchiveMemberOutsideItsFolderIsRefused(t *testing.T) {
	root := member{name: "./", kind: tar.TypeDir}
	index := member{name: "./index.html", body: "docs\n"}
	for _, job := range []string{"render", "preview"} {
		script := docsRunOf(t, siteWorkflowRel, job, docsUnpackStep)

		t.Run(job+"/pages", func(t *testing.T) {
			_, work, temp := renderedTree(t)
			writeArchive(t, filepath.Join(temp, "docs-artifact", docsArchive), []member{
				root, index,
				{name: "./guide/", kind: tar.TypeDir},
				{name: "./guide/a..b.html", body: "page\n"},
			})
			if out, err := runStep(t, script, work, temp); err != nil {
				t.Fatalf("the step failed: %v\n%s", err, out)
			}
			want := map[string]string{
				"site/index.html":           "rendered\n",
				"site/docs/index.html":      "docs\n",
				"site/docs/guide/a..b.html": "page\n",
			}
			if got := filesUnder(t, work); fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("the tree holds %q; want %q", got, want)
			}
		})

		for _, c := range []struct {
			name string
			bad  func(top string) member
		}{
			{"a parent folder", func(string) member { return member{name: "../index.html", body: "other\n"} }},
			{"a parent folder further in", func(string) member { return member{name: "./a/../../index.html", body: "other\n"} }},
			{"a path ending in the parent", func(string) member { return member{name: "./..", kind: tar.TypeDir} }},
			{"an absolute path", func(top string) member {
				return member{name: filepath.ToSlash(filepath.Join(top, "placed")), body: "other\n"}
			}},
			{"a symbolic link", func(string) member { return member{name: "./out", link: "..", kind: tar.TypeSymlink} }},
			{"a hard link", func(string) member { return member{name: "./again", link: "./index.html", kind: tar.TypeLink} }},
			{"a character device", func(string) member { return member{name: "./device", kind: tar.TypeChar} }},
			{"a block device", func(string) member { return member{name: "./disk", kind: tar.TypeBlock} }},
			{"a named pipe", func(string) member { return member{name: "./pipe", kind: tar.TypeFifo} }},
		} {
			t.Run(job+"/"+c.name, func(t *testing.T) {
				top, work, temp := renderedTree(t)
				archive := filepath.Join(temp, "docs-artifact", docsArchive)
				writeArchive(t, archive, []member{root, index, c.bad(top)})
				before := filesUnder(t, top)
				out, err := runStep(t, script, work, temp)
				if err == nil {
					t.Fatalf("the step passed:\n%s", out)
				}
				if !strings.Contains(out, "::error::refusing "+docsArchive) {
					t.Errorf("the step does not say it refused the archive:\n%s", out)
				}
				if got := filesUnder(t, top); fmt.Sprint(got) != fmt.Sprint(before) {
					t.Errorf("the refused archive changed the tree from %q to %q", before, got)
				}
			})
		}

		t.Run(job+"/no front page", func(t *testing.T) {
			_, work, temp := renderedTree(t)
			writeArchive(t, filepath.Join(temp, "docs-artifact", docsArchive), []member{root})
			if out, err := runStep(t, script, work, temp); err == nil {
				t.Fatalf("the step passed with no docs/index.html:\n%s", out)
			}
		})
	}
}

// What the docs job packs is what the render and the preview unpack.
func TestThePackedDocsPagesUnpackAsBuilt(t *testing.T) {
	pack := docsRunOf(t, siteWorkflowRel, docsJobName, docsPackStep)
	built := t.TempDir()
	pages := map[string]string{"index.html": "docs\n", "guide/page.html": "page\n", ".hidden": "dot\n"}
	for rel, body := range pages {
		p := filepath.Join(built, "site", "docs", filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := runStep(t, pack, built, t.TempDir()); err != nil {
		t.Fatalf("the pack failed: %v\n%s", err, out)
	}
	raw, err := os.ReadFile(filepath.Join(built, docsArchive))
	if err != nil {
		t.Fatal(err)
	}
	for _, job := range []string{"render", "preview"} {
		_, work, temp := renderedTree(t)
		if err := os.WriteFile(filepath.Join(temp, "docs-artifact", docsArchive), raw, 0o644); err != nil {
			t.Fatal(err)
		}
		if out, err := runStep(t, docsRunOf(t, siteWorkflowRel, job, docsUnpackStep), work, temp); err != nil {
			t.Fatalf("%s: the unpack failed: %v\n%s", job, err, out)
		}
		if got := filesUnder(t, filepath.Join(work, "site", "docs")); fmt.Sprint(got) != fmt.Sprint(pages) {
			t.Errorf("%s unpacked %q; want %q", job, got, pages)
		}
	}
}

// The deploy job serves the archive the render packed: its first step on the
// archive holds it to the sha256 the render handed on, before it is listed.
func TestTheDeployServesOnlyTheArchiveTheRenderPacked(t *testing.T) {
	flow := parseDocsFlow(t, siteWorkflowRel)
	var check docsStep
	for _, s := range flow.Jobs["deploy"].Steps {
		if s.Name == "Audit the archive's members before extracting anything" {
			check = s
		}
	}
	if check.Run == "" {
		t.Fatalf("%s's deploy job has no step that audits the archive", siteWorkflowRel)
	}
	if got, want := fmt.Sprint(check.Env["SITE_DIGEST"]), "${{ needs.render.outputs.site_digest }}"; got != want {
		t.Errorf("the step's SITE_DIGEST is %q; want %q", got, want)
	}
	// The deploy runs only where the render passed, and the render packs with
	// no condition, so the digest is there on every path the deploy runs.
	if cond := flow.Jobs["deploy"].If; !strings.Contains(cond, "needs.render.result == 'success'") {
		t.Errorf("the deploy's condition %q does not require the render", cond)
	}
	packs := 0
	for _, s := range flow.Jobs["render"].Steps {
		if s.ID == "pack" && s.If == "" {
			packs++
		}
	}
	if packs != 1 {
		t.Errorf("the render has %d pack steps with no condition; want 1", packs)
	}

	packed := []member{{name: "./index.html", body: "packed\n"}}
	for _, c := range []struct {
		name, refusal string
		served        func(path string)
		digest        func(packed string) string
	}{
		{name: "the archive the render packed"},
		{
			name: "another archive", refusal: "refusing site.tar.gz: it is not the archive",
			served: func(path string) { writeArchive(t, path, []member{{name: "./index.html", body: "other\n"}}) },
		},
		{
			name: "a file that is no archive", refusal: "refusing site.tar.gz: it is not the archive",
			served: func(path string) {
				if err := os.WriteFile(path, []byte("other\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
		},
		{name: "no digest", refusal: "handed on no sha256", digest: func(string) string { return "" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			work, temp := t.TempDir(), t.TempDir()
			path := filepath.Join(temp, "site-artifact", "site.tar.gz")
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			writeArchive(t, path, packed)
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			digest := fmt.Sprintf("%x", sha256.Sum256(raw))
			if c.digest != nil {
				digest = c.digest(digest)
			}
			if c.served != nil {
				c.served(path)
			}
			out, err := runStep(t, check.Run, work, temp, "SITE_DIGEST="+digest)
			if c.refusal == "" {
				if err != nil {
					t.Fatalf("the step failed: %v\n%s", err, out)
				}
				return
			}
			if err == nil {
				t.Fatalf("the step passed:\n%s", out)
			}
			if !strings.Contains(out, c.refusal) {
				t.Errorf("the step does not say %q:\n%s", c.refusal, out)
			}
		})
	}
}
