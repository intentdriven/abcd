package scaffold

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// TestTheTagStepAcceptsOnlyItsOwnTag runs the tag job's own script against a
// temporary repository with a remote. A later attempt of the same run meets the
// tag its first attempt pushed: origin holding it as an annotated tag of the
// released commit is success with nothing pushed, and anything else origin holds
// under the name, or an answer that cannot be read, refuses and says why. The
// step never moves, deletes or forces a tag. The committed workflow and every
// profile's rendering are each run.
func TestTheTagStepAcceptsOnlyItsOwnTag(t *testing.T) {
	committed, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash(ReleaseYMLPath)))
	if err != nil {
		t.Fatalf("read committed %s: %v", ReleaseYMLPath, err)
	}
	sources := map[string]string{ReleaseYMLPath: string(committed)}
	for name, subs := range map[string]Substitutions{
		"abcd": AbcdSubstitutions(), "bare": BareSubstitutions("main"), "gate": GateSubstitutions("main", ""),
	} {
		rendered, err := Render(subs)
		if err != nil {
			t.Fatal(err)
		}
		sources["release.yml.tmpl ("+name+")"] = string(rendered.ReleaseYML)
	}

	const tag = "v1.2.3"
	type fixture struct {
		work             *gittest.Repo
		released, other  string
		origin, shimPath string
	}
	// hold puts a tag on origin and leaves none in the checkout, as a fresh
	// checkout of one commit has none.
	hold := func(f fixture, args ...string) {
		f.work.Git(append([]string{"tag"}, args...)...)
		f.work.Git("push", "-q", "origin", "refs/tags/"+tag)
		f.work.Git("tag", "-d", tag)
	}
	cases := []struct {
		name  string
		setup func(t *testing.T, f *fixture)
		ok    bool
		says  string
	}{
		{name: "origin holds no tag", ok: true},
		{name: "origin holds its own tag of the released commit", ok: true, says: "nothing to push",
			setup: func(_ *testing.T, f *fixture) { hold(*f, "-a", tag, "-m", "first attempt", f.released) }},
		{name: "origin holds an annotated tag of another commit", says: "not at the released commit",
			setup: func(_ *testing.T, f *fixture) { hold(*f, "-a", tag, "-m", "another", f.other) }},
		{name: "origin holds a lightweight tag of the released commit", says: "not an annotated tag",
			setup: func(_ *testing.T, f *fixture) { hold(*f, tag, f.released) }},
		{name: "origin holds a lightweight tag of another commit", says: "not an annotated tag",
			setup: func(_ *testing.T, f *fixture) { hold(*f, tag, f.other) }},
		{name: "origin cannot be read", says: "cannot be read",
			setup: func(t *testing.T, f *fixture) {
				f.work.Git("remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone"))
			}},
		{name: "origin answers what is not a ref", says: "cannot be read",
			setup: func(t *testing.T, f *fixture) {
				real, err := exec.LookPath("git")
				if err != nil {
					t.Fatal(err)
				}
				f.shimPath = t.TempDir()
				mustWrite(t, filepath.Join(f.shimPath, "git"), "#!/bin/sh\nif [ \"$1\" = ls-remote ]; then echo garbage; exit 0; fi\nexec '"+real+"' \"$@\"\n")
				if err := os.Chmod(filepath.Join(f.shimPath, "git"), 0o755); err != nil {
					t.Fatal(err)
				}
			}},
	}
	for where, wf := range sources {
		script := runBlock(t, jobSection(t, wf, "tag"))
		for _, c := range cases {
			t.Run(where+"/"+c.name, func(t *testing.T) {
				f := fixture{work: gittest.NewRepo(t), origin: t.TempDir()}
				gittest.InitBare(t, f.origin)
				f.work.Git("remote", "add", "origin", f.origin)
				f.work.Write("a", "1\n")
				f.work.Commit("another commit")
				f.other = f.work.Git("rev-parse", "HEAD")
				f.work.Write("a", "2\n")
				f.work.Commit("the released commit")
				f.released = f.work.Git("rev-parse", "HEAD")
				f.work.Git("push", "-q", "origin", "HEAD:refs/heads/main")
				if c.setup != nil {
					c.setup(t, &f)
				}
				held := func() string {
					list := exec.Command("git", "--git-dir", f.origin, "for-each-ref", "--format=%(objectname) %(objecttype) %(*objectname) %(refname)", "refs/tags")
					list.Env = f.work.Env()
					out, err := list.Output()
					if err != nil {
						t.Fatal(err)
					}
					return strings.TrimSpace(string(out))
				}
				before := held()

				cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", script)
				cmd.Dir = f.work.Root()
				env := append([]string{}, f.work.Env()...)
				if f.shimPath != "" {
					for i, kv := range env {
						if path, ok := strings.CutPrefix(kv, "PATH="); ok {
							env[i] = "PATH=" + f.shimPath + string(os.PathListSeparator) + path
						}
					}
				}
				cmd.Env = append(env, "TAG="+tag, "COMMIT="+f.released)
				out, err := cmd.CombinedOutput()
				if got := err == nil; got != c.ok {
					t.Fatalf("succeeded=%v, want %v:\n%s", got, c.ok, out)
				}
				if !strings.Contains(string(out), c.says) {
					t.Errorf("it does not say %q:\n%s", c.says, out)
				}
				after := held()
				if before != "" || !c.ok {
					if after != before {
						t.Errorf("origin's tags changed from %q to %q:\n%s", before, after, out)
					}
					return
				}
				fields := strings.Fields(after)
				if len(fields) != 4 || fields[1] != "tag" || fields[2] != f.released || fields[3] != "refs/tags/"+tag {
					t.Errorf("origin holds %q; want one annotated %s of %s:\n%s", after, tag, f.released, out)
				}
			})
		}
	}
}
