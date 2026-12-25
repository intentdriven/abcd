package scaffold

// These tests run scripts/intake.sh as the external-contribution runbook does:
// from a throwaway checkout on main whose origin holds the pull requests. docker
// is a stand-in on PATH that runs the given command on the host, in place of the
// mounted folders; git and go are real.

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gittest"
)

func intakeFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func writeStandIn(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0o700); err != nil {
		t.Fatal(err)
	}
}

// intakeWorld is a maintainer's checkout of a small module holding the script
// and its list, with an origin that takes pull requests.
type intakeWorld struct {
	work      *gittest.Repo
	home, bin string
	root      string
	env       []string
	pulls     int
}

const intakeBaseTest = `package m

import "testing"

func TestWord(t *testing.T) {
	if Greet() == "" {
		t.Fatal("no greeting")
	}
}
`

const intakeDocker = `printf '%s\n' "$@" =end >>"$DOCKER_LOG"
src=
while [ $# -gt 0 ]; do
	case $1 in
	--volume=*:/copy:ro) src=${1#--volume=} src=${src%:/copy:ro} ;;
	-e) shift ;;
	golang:*) shift; break ;;
	esac
	shift
done
[ -n "$src" ] && [ "$1 $2" = "sh -c" ] || exit 125
box=$(mktemp -d "$TMPDIR/box.XXXXXX") && mkdir "$box/user" "$box/bin" || exit 125
printf '#!/bin/sh\n' >"$box/bin/useradd"
cp "$box/bin/useradd" "$box/bin/chown"
printf '#!/bin/sh\nwhile [ "${1#--}" != "$1" ]; do shift; done\nexec "$@"\n' >"$box/bin/setpriv"
chmod 700 "$box/bin/useradd" "$box/bin/chown" "$box/bin/setpriv"
PATH=$box/bin:$PATH
exec sh -c "$(printf '%s\n' "$3" | sed "s|/home/intake|$box/user|g; s|/copy|$src|g")"
`

// newIntakeWorld commits the base on main and publishes it.
func newIntakeWorld(t *testing.T, base map[string]string) *intakeWorld {
	t.Helper()
	// Asked before the test pins HOME, so the runs share the machine's cache.
	cache, err := exec.Command("go", "env", "GOCACHE").Output()
	if err != nil {
		t.Fatalf("go env GOCACHE: %v", err)
	}
	w := &intakeWorld{work: gittest.NewRepo(t), bin: t.TempDir()}
	r := w.work
	w.home = os.Getenv("HOME")
	r.Write("go.mod", "module example.invalid/m\n\ngo 1.22\n")
	r.Write("greet.go", "package m\n\nvar word = \"hi\"\n\nfunc Greet() string { return word }\n")
	r.Write("greet_test.go", intakeBaseTest)
	r.Write("scripts/intake.sh", intakeFile(t, "scripts/intake.sh"))
	r.Write("scripts/run.sh", "echo one\necho two\necho three\n")
	r.Write(".abcd/work/publish-surface.txt", intakeFile(t, ".abcd/work/publish-surface.txt"))
	for rel, content := range base {
		r.Write(rel, content)
	}
	r.Commit("base")
	origin := filepath.Join(t.TempDir(), "origin.git")
	gittest.InitBare(t, origin)
	r.Git("remote", "add", "origin", origin)
	r.Git("push", "-q", "origin", "main")
	w.root = r.Git("rev-list", "--max-parents=0", "HEAD")

	writeStandIn(t, w.bin, "docker", intakeDocker)
	w.env = append(r.Env(),
		"PATH="+w.bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"DOCKER_LOG="+filepath.Join(w.bin, "docker.log"), "TMPDIR="+t.TempDir(),
		"GOCACHE="+strings.TrimSpace(string(cache)),
		"GOFLAGS=-trimpath", "GOPROXY=off", "GOTOOLCHAIN=local", "GOWORK=off")
	return w
}

// publish pushes the checked-out commit as pull request n and returns to main.
func (w *intakeWorld) publish(t *testing.T, n int) (head string) {
	t.Helper()
	head = w.work.Git("rev-parse", "HEAD")
	w.work.Git("push", "-qf", "origin", "HEAD:refs/pull/"+strconv.Itoa(n)+"/head")
	w.work.Git("checkout", "-qf", "main")
	return head
}

// pull has change edit a branch of main and publishes it as a new pull request.
func (w *intakeWorld) pull(t *testing.T, change func(r *gittest.Repo)) (n int, head string) {
	t.Helper()
	w.pulls++
	w.work.Git("checkout", "-q", "-b", "change"+strconv.Itoa(w.pulls), "main")
	change(w.work)
	w.work.Commit("change")
	return w.pulls, w.publish(t, w.pulls)
}

// script runs the script in dir and returns what it printed and its exit code.
func (w *intakeWorld) script(t *testing.T, dir string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("sh", append([]string{filepath.Join(w.work.Root(), "scripts", "intake.sh")}, args...)...)
	cmd.Dir = dir
	cmd.Env = w.env
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		t.Fatalf("sh did not run: %v", err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

func (w *intakeWorld) intake(t *testing.T, stage string, n int) (string, int) {
	t.Helper()
	return w.script(t, w.work.Root(), stage, strconv.Itoa(n))
}

// wantAnswer fails unless the script exited with code and its last line says so.
func wantAnswer(t *testing.T, out string, got, code int, says string) {
	t.Helper()
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if got != code || !strings.Contains(lines[len(lines)-1], says) {
		t.Errorf("the script answered %d, want %d with a last line saying %q; it printed:\n%s", got, code, says, out)
	}
}

// runs is the arguments of each docker run, one per line.
func (w *intakeWorld) runs(t *testing.T) [][]string {
	t.Helper()
	log, err := os.ReadFile(filepath.Join(w.bin, "docker.log"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var runs [][]string
	for _, run := range strings.Split(string(log), "=end\n") {
		if run != "" {
			runs = append(runs, strings.Split(run, "\n"))
		}
	}
	return runs
}

// contained fails unless every docker run had no network, only read-only
// mounts, copies from this repository's folder under the home's store, no HOME
// set from outside, an ordinary user and a time limit for the tests, and the
// checkout stayed on main, unchanged. It returns the copies mounted.
func (w *intakeWorld) contained(t *testing.T) []string {
	t.Helper()
	store := abcdhome.Path(w.home, w.root) + string(os.PathSeparator)
	var copies []string
	for _, args := range w.runs(t) {
		all := strings.Join(args, " ")
		for _, want := range []string{"--rm", "--network=none"} {
			if !slices.Contains(args, want) {
				t.Errorf("a docker run lacks %s: %s", want, all)
			}
		}
		if !strings.Contains(all, "go test -timeout 70m ./...") {
			t.Errorf("a docker run does not test with a time limit: %s", all)
		}
		if !strings.Contains(all, "setpriv --reuid=intake") {
			t.Errorf("a docker run does not test as an ordinary user: %s", all)
		}
		for i, arg := range args {
			if i > 0 && args[i-1] == "-e" && strings.HasPrefix(arg, "HOME=") {
				t.Errorf("a docker run sets %s", arg)
			}
			if arg == "-v" || strings.HasPrefix(arg, "--mount") {
				t.Errorf("a docker run mounts in a form this check does not read: %s", all)
			}
			mount, found := strings.CutPrefix(arg, "--volume=")
			if !found {
				continue
			}
			if !strings.HasSuffix(mount, ":ro") {
				t.Errorf("a docker run mounts %s, which is not read-only", mount)
			}
			if source, found := strings.CutSuffix(mount, ":/copy:ro"); found {
				copies = append(copies, source)
				if !strings.HasPrefix(source, store) {
					t.Errorf("docker was given %s, which is not a folder under %s", source, store)
				}
			}
		}
	}
	if dirty := w.work.Git("status", "--porcelain"); dirty != "" {
		t.Errorf("the checkout changed:\n%s", dirty)
	}
	if branch := w.work.Git("symbolic-ref", "--short", "HEAD"); branch != "main" {
		t.Errorf("the checkout is on %s, not main", branch)
	}
	return copies
}

func TestTheIntakeRunbookRunsEachStageThroughTheScript(t *testing.T) {
	page := intakeFile(t, ".abcd/work/intake.md")
	var lines []string
	for _, b := range regexp.MustCompile("(?ms)^```sh\n(.*?)^```").FindAllStringSubmatch(page, -1) {
		lines = append(lines, strings.TrimSpace(b[1]))
	}
	want := []string{"sh scripts/intake.sh fence <n>", "sh scripts/intake.sh review <n>", "sh scripts/intake.sh reality <n>"}
	if !slices.Equal(lines, want) {
		t.Errorf("the runbook's sh blocks are %q, want one line for each stage: %q", lines, want)
	}
}

func TestTheIntakeScriptAnswersTwoBeforeAStage(t *testing.T) {
	w := newIntakeWorld(t, map[string]string{"sub/x.md": "x\n"})
	n, _ := w.pull(t, func(r *gittest.Repo) { r.Write("x.md", "x\n") })
	root := w.work.Root()
	for name, args := range map[string][]string{
		"no argument":               {},
		"no number":                 {"fence"},
		"an empty number":           {"fence", ""},
		"a number with a letter":    {"fence", "1x"},
		"a number with a sign":      {"fence", "-1"},
		"two words for a number":    {"fence", "1 2"},
		"an unknown stage":          {"merge", strconv.Itoa(n)},
		"a pull request not held":   {"fence", "99"},
		"review before the fence":   {"review", strconv.Itoa(n)},
		"reality before the fence":  {"reality", strconv.Itoa(n)},
		"an argument too many":      {"fence", strconv.Itoa(n), "x"},
		"a number with a line more": {"fence", "1\n2"},
	} {
		t.Run(name, func(t *testing.T) {
			out, code := w.script(t, root, args...)
			wantAnswer(t, out, code, 2, "INCONCLUSIVE")
		})
	}
	t.Run("from a folder below the top", func(t *testing.T) {
		out, code := w.script(t, filepath.Join(root, "sub"), "fence", strconv.Itoa(n))
		wantAnswer(t, out, code, 2, "from the top of your own checkout, on main")
	})
	t.Run("on another branch", func(t *testing.T) {
		w.work.Git("checkout", "-q", "change"+strconv.Itoa(n))
		out, code := w.intake(t, "fence", n)
		wantAnswer(t, out, code, 2, "from the top of your own checkout, on main")
	})
}

// recentPaths are paths of the twenty changes merged up to 23 December 2026
// that are records, documentation or code, a few of each kind.
var recentPaths = []string{
	".abcd/development/brief/02-constraints/01-platform.md",
	".abcd/development/brief/02-constraints/03-invariants.md",
	".abcd/development/intents/drafts/itd-2611041549483696-once-a-day-an-unattended-run-writes-one.md",
	".abcd/development/principles/workaround-records-the-defect.md",
	".abcd/development/release/refusal-codes.json",
	".abcd/development/release/surface.json",
	".abcd/development/research/notes/2026-08-15-decomposition-calibration.md",
	".abcd/development/retrospectives/v0.18.2/README.md",
	".abcd/development/specs/open/spc-2611201455051897-the-drain-lands-one-pull-request-per.md",
	".abcd/work/decisions/dcn-2612181620582241-the-person-asked-on-18-december-in-this.md",
	".abcd/work/issues/open/iss-2610080243358597-a-fix-round-that-rebases-the-lane-branch.md",
	"docs/reference/cli/commands.md",
	"docs/reference/cli/commands/ahoy.json",
	"internal/adapter/modelapi/scrub.go",
	"internal/core/ahoy/outbound_hook.go",
	"internal/core/ahoy/outbound_switch_test.go",
	"internal/fsutil/paths.go",
	"internal/ghcontract/rest-fields.txt",
	"internal/surface/cli/ahoy_connect_flow.go",
}

func TestTheIntakeFenceAnswers(t *testing.T) {
	const inconclusive, hit, clean = "INCONCLUSIVE", "touches the publish surface", "clean"
	write := func(paths ...string) func(r *gittest.Repo) {
		return func(r *gittest.Repo) {
			for _, p := range paths {
				r.Write(p, "x\n")
			}
		}
	}
	w := newIntakeWorld(t, nil)
	for _, tc := range []struct {
		name   string
		change func(r *gittest.Repo)
		code   int
		says   string
		lists  string
	}{
		{"a workflow", write(".github/workflows/ci.yml"), 1, hit, ".github/workflows/ci.yml"},
		{"a listed file among others", write("internal/x.go", "Makefile"), 1, hit, "Makefile"},
		{"the earlier name of a renamed file", func(r *gittest.Repo) {
			r.Write("docs/run.sh", "echo one\necho two\necho three\n")
			r.Remove("scripts/run.sh")
		}, 1, hit, "scripts/run.sh"},
		{"a listed name in other capitals", write("Commands/x.md"), 1, hit, "Commands/x.md"},
		{"agent instructions in a folder", write("internal/core/AGENTS.md"), 1, hit, "internal/core/AGENTS.md"},
		{"host instructions in a folder", write("internal/core/CLAUDE.md"), 1, hit, "internal/core/CLAUDE.md"},
		{"attributes in a folder", write("internal/x/testdata/.gitattributes"), 1, hit, "internal/x/testdata/.gitattributes"},
		{"a module file in a folder", write("x/go.mod"), 1, hit, "x/go.mod"},
		{"a checksum file in a folder", write("x/go.sum"), 1, hit, "x/go.sum"},
		{"a workspace file in a folder", write("x/go.work"), 1, hit, "x/go.work"},
		{"the list itself", write(".abcd/work/publish-surface.txt"), 1, hit, ".abcd/work/publish-surface.txt"},
		{"the runbook", write(".abcd/work/intake.md"), 1, hit, ".abcd/work/intake.md"},
		{"the script itself", write("scripts/intake.sh"), 1, hit, "scripts/intake.sh"},
		{"the script as a link", func(r *gittest.Repo) {
			r.Remove("scripts/intake.sh")
			if err := os.Symlink("run.sh", filepath.Join(r.Root(), "scripts", "intake.sh")); err != nil {
				t.Fatal(err)
			}
		}, 1, hit, "scripts/intake.sh"},
		{"a hidden folder at the top", write(".testhost/settings.json"), 1, hit, ".testhost/settings.json"},
		{"a hidden file at the top", write(".testfile"), 1, hit, ".testfile"},
		{"an entry named as the vendor folder", write("vendor"), 1, hit, "vendor"},
		{"a local instructions file in a folder", write("docs/CLAUDE.local.md"), 1, hit, "docs/CLAUDE.local.md"},
		{"a second instructions file in a folder", write("sub/GEMINI.md"), 1, hit, "sub/GEMINI.md"},
		{"an instructions override in a folder", write("sub/AGENTS.override.md"), 1, hit, "sub/AGENTS.override.md"},
		{"a host's settings in a folder", write("docs/.claude/settings.json"), 1, hit, "docs/.claude/settings.json"},
		{"the relay's setting", write(".abcd/relay/render.yaml"), 1, hit, ".abcd/relay/render.yaml"},
		{"a listed file under a name with quotes", write(`"x"/AGENTS.md`), 1, hit, `"x"/AGENTS.md`},
		{"a listed file under a name with a colon first", write(":x/AGENTS.md"), 1, hit, ":x/AGENTS.md"},
		{"a listed file under a name with signs", write("a*b [c]/AGENTS.md"), 1, hit, "a*b [c]/AGENTS.md"},
		{"a name outside ASCII", write("docs/caf\u00e9.md"), 2, inconclusive, ""},
		{"a name with a line break", write("docs/a\nb.md"), 2, inconclusive, ""},
		{"a name with a tab", write("docs/a\tb.md"), 2, inconclusive, ""},
		{"no changed file", write(), 2, "no changed file", ""},
		{"another path", write("internal/core/x.go"), 0, clean, ""},
		{"longer names", write("docs/scripts/x.md", "commands-old/x.md", "Makefile.txt", "internal/AGENTS.md.orig", "docs/go.mod.md"), 0, clean, ""},
		{"plain records", write(".abcd/work/issues/open/x.md", ".abcd/development/brief/x.json"), 0, clean, ""},
		{"paths of recent changes", write(recentPaths...), 0, clean, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n, head := w.pull(t, tc.change)
			out, code := w.intake(t, "fence", n)
			wantAnswer(t, out, code, tc.code, tc.says)
			if tc.lists != "" && !slices.Contains(strings.Split(out, "\n"), tc.lists) {
				t.Errorf("the fence did not list %s:\n%s", tc.lists, out)
			}
			if tc.code != 2 && !strings.Contains(out, "commit "+head) {
				t.Errorf("the fence did not name the commit %s:\n%s", head, out)
			}
		})
	}
	for name, list := range map[string]string{"a list of comments only": "# nothing\n\n", "no list": ""} {
		t.Run(name, func(t *testing.T) {
			n, _ := w.pull(t, write("Makefile"))
			path := filepath.Join(w.work.Root(), ".abcd", "work", "publish-surface.txt")
			if list == "" {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			} else {
				w.work.Write(".abcd/work/publish-surface.txt", list)
			}
			defer w.work.Git("checkout", "-q", "--", ".abcd")
			out, code := w.intake(t, "fence", n)
			wantAnswer(t, out, code, 2, inconclusive)
		})
	}
	t.Run("a git without merge-tree --write-tree", func(t *testing.T) {
		n, _ := w.pull(t, write("internal/x.go"))
		git, err := exec.LookPath("git")
		if err != nil {
			t.Fatal(err)
		}
		old := t.TempDir()
		writeStandIn(t, old, "git", `case " $* " in *" merge-tree "*) exit 129 ;; esac
exec '`+git+`' "$@"
`)
		env := w.env
		defer func() { w.env = env }()
		w.env = append(slices.Clone(env), "PATH="+old+string(os.PathListSeparator)+w.bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		out, code := w.intake(t, "fence", n)
		wantAnswer(t, out, code, 2, inconclusive)
	})
}

func TestTheIntakeFenceComparesWhatAMergeWouldChange(t *testing.T) {
	const tool = "one\ntwo\nthree\nfour\nfive\nsix\n"
	t.Run("main moved the changed file to a listed folder", func(t *testing.T) {
		w := newIntakeWorld(t, map[string]string{"tool.sh": tool})
		n, _ := w.pull(t, func(r *gittest.Repo) { r.Write("tool.sh", tool+"seven\n") })
		w.work.Git("mv", "tool.sh", "scripts/tool.sh")
		w.work.Commit("move")
		w.work.Git("push", "-q", "origin", "main")
		out, code := w.intake(t, "fence", n)
		wantAnswer(t, out, code, 1, "touches the publish surface")
		if !slices.Contains(strings.Split(out, "\n"), "scripts/tool.sh") {
			t.Errorf("the fence did not list scripts/tool.sh:\n%s", out)
		}
	})
	t.Run("two merge bases", func(t *testing.T) {
		w := newIntakeWorld(t, nil)
		r := w.work
		// Git takes the newer of two merge bases, so the dates choose it.
		commit := func(date string, args ...string) {
			t.Helper()
			cmd := exec.Command("git", append([]string{"-C", r.Root(),
				"-c", "user.email=fixture@example.invalid", "-c", "user.name=Fixture", "-c", "commit.gpgsign=false"}, args...)...)
			cmd.Env = append(r.Env(), "GIT_COMMITTER_DATE="+date)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		r.Git("checkout", "-q", "-b", "one")
		r.Write("scripts/run.sh", "echo another\n")
		r.Git("add", "-A")
		commit("2030-01-01T00:00:00Z", "commit", "-qm", "one")
		r.Git("checkout", "-q", "-b", "two", "main")
		r.Write("two.md", "two\n")
		r.Git("add", "-A")
		commit("2030-02-01T00:00:00Z", "commit", "-qm", "two")
		r.Git("checkout", "-q", "main")
		commit("2030-03-01T00:00:00Z", "merge", "-q", "--no-ff", "-m", "merge two", "two")
		commit("2030-03-02T00:00:00Z", "merge", "-q", "--no-ff", "-m", "merge one", "one")
		r.Git("push", "-q", "origin", "main")
		// The head joins the two, with the script as it was before.
		r.Git("checkout", "-q", "-b", "joined", "two")
		r.Git("merge", "-q", "--no-ff", "--no-commit", "one")
		r.Write("scripts/run.sh", "echo one\necho two\necho three\n")
		r.Git("add", "-A")
		commit("2030-04-01T00:00:00Z", "commit", "-qm", "head")
		head := w.publish(t, 1)
		if base := r.Git("merge-base", "main", head); r.Git("diff", "--name-only", base, head) != "" {
			t.Fatalf("the diff from %s is not empty, so this case shows nothing", base)
		}
		out, code := w.intake(t, "fence", 1)
		wantAnswer(t, out, code, 1, "touches the publish surface")
		out, code = w.intake(t, "reality", 1)
		wantAnswer(t, out, code, 2, "no single merge base")
	})
	t.Run("a merge that conflicts", func(t *testing.T) {
		w := newIntakeWorld(t, nil)
		n, _ := w.pull(t, func(r *gittest.Repo) { r.Write("greet.go", "package m\n\nvar word = \"yo\"\n") })
		w.work.Write("greet.go", "package m\n\nvar word = \"ho\"\n")
		w.work.Commit("main moves")
		w.work.Git("push", "-q", "origin", "main")
		out, code := w.intake(t, "fence", n)
		wantAnswer(t, out, code, 2, "does not merge cleanly")
	})
	t.Run("the checkout's own attributes decide which programs run", func(t *testing.T) {
		w := newIntakeWorld(t, map[string]string{"tool.txt": tool})
		n, _ := w.pull(t, func(r *gittest.Repo) {
			r.Write(".gitattributes", "* merge=mine filter=mine\n")
			r.Write("tool.txt", tool+"seven\n")
		})
		w.work.Write("tool.txt", "zero\n"+tool)
		w.work.Commit("main moves")
		w.work.Git("push", "-q", "origin", "main")
		ran := filepath.Join(w.bin, "ran")
		w.work.Git("config", "merge.renormalize", "true")
		w.work.Git("config", "merge.mine.driver", "echo driver >>'"+ran+"'; exit 1")
		w.work.Git("config", "filter.mine.clean", "echo clean >>'"+ran+"'; cat")
		w.work.Git("config", "filter.mine.smudge", "echo smudge >>'"+ran+"'; cat")
		out, code := w.intake(t, "fence", n)
		wantAnswer(t, out, code, 1, "touches the publish surface")
		out, code = w.intake(t, "review", n)
		wantAnswer(t, out, code, 0, "passes")
		if got, err := os.ReadFile(ran); err == nil {
			t.Errorf("a program ran on the host:\n%s", got)
		}
	})
}

// The cloud collection refuses a change to its own set of paths
// (scripts/cloud/collect.sh); the runbook's fence answers 1 for each of them.
func TestTheIntakeFenceCoversTheCloudCollection(t *testing.T) {
	collect := intakeFile(t, "scripts/cloud/collect.sh")
	_, cases, found := strings.Cut(collect, "is_tooling() {")
	cases, _, closed := strings.Cut(cases, "esac")
	if !found || !closed {
		t.Fatal("collect.sh has no is_tooling case to read")
	}
	var samples []string
	for _, line := range strings.Split(cases, "\n") {
		patterns, refused := strings.CutSuffix(strings.TrimSpace(line), ") return 0 ;;")
		if !refused {
			continue
		}
		for _, p := range strings.Split(patterns, "|") {
			samples = append(samples, strings.ReplaceAll(strings.TrimSpace(p), "*", "x"))
		}
	}
	report := regexp.MustCompile(`(?m)^report_dir=(\S+)$`).FindStringSubmatch(intakeFile(t, "scripts/cloud/cloud.conf"))
	tier := regexp.MustCompile(`(?m)^LOCAL_TIER="([^"]+)"$`).FindStringSubmatch(collect)
	if len(samples) < 10 || report == nil || tier == nil {
		t.Fatalf("read %d refused patterns, report folder %v, local tier %v from the cloud collection", len(samples), report, tier)
	}
	samples = append(samples, report[1]+"/x.md", tier[1]+"/x")
	slices.Sort(samples)

	w := newIntakeWorld(t, nil)
	for _, sample := range samples {
		n, _ := w.pull(t, func(r *gittest.Repo) {
			path := filepath.Join(r.Root(), filepath.FromSlash(sample))
			if info, err := os.Lstat(path); err == nil && info.IsDir() {
				if err := os.RemoveAll(path); err != nil {
					t.Fatal(err)
				}
			}
			r.Write(sample, "changed\n")
		})
		out, code := w.intake(t, "fence", n)
		if code != 1 {
			t.Errorf("the fence answered %d for %s, which the cloud collection refuses; want 1:\n%s", code, sample, out)
		}
	}
}

// loudChange adds a file that changes what Greet says, and a test of it that
// reads its answer from testdata.
func loudChange(r *gittest.Repo) {
	r.Write("loud.go", "package m\n\nfunc init() { word = \"HI\" }\n")
	r.Write("testdata/want", "HI")
	r.Write("loud_test.go", `package m

import (
	"os"
	"testing"
)

func TestLoud(t *testing.T) {
	want, err := os.ReadFile("testdata/want")
	if err != nil {
		t.Fatal(err)
	}
	if Greet() != string(want) {
		t.Fatal("quiet")
	}
}
`)
}

// fenced publishes change as a pull request of w and runs the fence on it.
func (w *intakeWorld) fenced(t *testing.T, change func(r *gittest.Repo)) (n int, head string) {
	t.Helper()
	n, head = w.pull(t, change)
	if out, code := w.intake(t, "fence", n); code == 2 {
		t.Fatalf("the fence answered 2:\n%s", out)
	}
	return n, head
}

func TestTheIntakeReviewRunsACopyOfTheChange(t *testing.T) {
	const inconclusive, untested = "INCONCLUSIVE", "was not built and tested"
	t.Run("the change is tested on a copy", func(t *testing.T) {
		w := newIntakeWorld(t, nil)
		n, head := w.fenced(t, loudChange)
		out, code := w.intake(t, "review", n)
		wantAnswer(t, out, code, 0, "passes: commit "+head)
		copies := w.contained(t)
		if len(copies) != 1 {
			t.Fatalf("docker was given %d copies, want one: %v", len(copies), copies)
		}
		if _, err := os.Stat(filepath.Join(copies[0], "loud.go")); err != nil {
			t.Errorf("the mounted folder does not hold the change: %v", err)
		}
		if _, err := os.Stat(filepath.Join(copies[0], ".git")); err == nil {
			t.Errorf("the mounted folder holds a .git of its own")
		}
		if _, err := os.Stat(copies[0] + ".log"); err != nil {
			t.Errorf("no log stands beside the copy: %v", err)
		}
	})
	failing := func(name string) string {
		return "package m\n\nimport \"testing\"\n\nfunc " + name + "(t *testing.T) { t.Fatal(\"no \\x1b[2J\") }\n"
	}
	old := map[string]string{"old_test.go": failing("TestOld")}
	silent := "package sub\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMain(m *testing.M) { os.Exit(1) }\n"
	harmless := func(r *gittest.Repo) { r.Write("idle.go", "package m\n\nfunc idle() {}\n") }
	for _, tc := range []struct {
		name   string
		base   map[string]string
		change func(r *gittest.Repo)
		code   int
		says   string
		names  string
		runs   int
	}{
		{"a failing test", nil, func(r *gittest.Repo) { r.Write("no_test.go", failing("TestNo")) },
			1, "not where the change started", "example.invalid/m TestNo", 2},
		{"a test that fails where the change started too", old, harmless,
			0, "fails where the change started too", "", 2},
		{"a new failing test beside an old one", old, func(r *gittest.Repo) { r.Write("no_test.go", failing("TestNo")) },
			1, "not where the change started", "example.invalid/m TestNo", 2},
		{"a package the change leaves failing without a test's name", map[string]string{"sub/sub.go": "package sub\n"},
			func(r *gittest.Repo) { r.Write("sub/main_test.go", silent) },
			1, "not where the change started", "example.invalid/m/sub -", 2},
		{"a package that ends before its tests in both runs", map[string]string{"sub/sub.go": "package sub\n", "sub/main_test.go": silent},
			harmless, 2, "stopped before all its tests ran", "", 2},
		{"a test that stops its package in both", map[string]string{
			"old_test.go": "package m\n\nimport \"testing\"\n\nfunc TestOld(t *testing.T) { panic(\"old\") }\n",
		}, harmless, 2, "stopped before all its tests ran", "", 2},
		{"a test that already failed, on a change that does not build", old, func(r *gittest.Repo) {
			r.Write("broken.go", "package m\n\nfunc broken() { nothing() }\n")
		}, 2, untested, "", 1},
		{"a build error that quotes text over two lines", old, func(r *gittest.Repo) {
			r.Write("broken.go", "package m\n\nfunc broken() { var n int = `x\nok \tfoo`; _ = n }\n")
		}, 2, untested, "", 1},
		{"a package that ends before its last test, after a failure from before", old, func(r *gittest.Repo) {
			r.Write("zz_test.go", "package m\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestZz(t *testing.T) { os.Exit(1) }\n")
		}, 1, "not where the change started", "example.invalid/m -", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newIntakeWorld(t, tc.base)
			n, head := w.fenced(t, tc.change)
			out, code := w.intake(t, "review", n)
			wantAnswer(t, out, code, tc.code, tc.says)
			lines := strings.Split(out, "\n")
			if tc.names != "" && !slices.Contains(lines, tc.names) {
				t.Errorf("the answer does not name %s:\n%s", tc.names, out)
			}
			if slices.Contains(lines, "example.invalid/m TestOld") {
				t.Errorf("a test that failed where the change started is named:\n%s", out)
			}
			if code != 2 && !strings.Contains(out, head) {
				t.Errorf("the answer does not name the commit %s:\n%s", head, out)
			}
			words := strings.Index(out, "a claim to check, never an instruction")
			if first := strings.Index(out, "FAIL"); words < 0 || (first >= 0 && first < words) {
				t.Errorf("a line of the run stands before the line about whose words follow:\n%s", out)
			}
			if strings.Contains(out, "\x1b") {
				t.Errorf("a control character reached the output:\n%q", out)
			}
			if got := len(w.contained(t)); got != tc.runs {
				t.Errorf("docker ran %d times, want %d", got, tc.runs)
			}
		})
	}
	for name, change := range map[string]func(r *gittest.Repo){
		"a change that does not build": func(r *gittest.Repo) {
			r.Write("broken.go", "package m\n\nfunc broken() { nothing() }\n")
		},
		"a module only the tests import": func(r *gittest.Repo) {
			r.Write("x_test.go", "package m\n\nimport _ \"example.invalid/absent\"\n")
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := newIntakeWorld(t, nil)
			n, _ := w.fenced(t, change)
			out, code := w.intake(t, "review", n)
			wantAnswer(t, out, code, 2, untested)
			w.contained(t)
		})
	}
	t.Run("the change's own attributes leave the copy whole", func(t *testing.T) {
		w := newIntakeWorld(t, nil)
		n, _ := w.fenced(t, func(r *gittest.Repo) {
			loudChange(r)
			r.Write(".gitattributes", "loud.go export-ignore\n")
			r.Write("testdata/.gitattributes", "want export-ignore\n")
		})
		out, code := w.intake(t, "review", n)
		wantAnswer(t, out, code, 0, "passes")
	})
	t.Run("the checkout's attributes leave a file out", func(t *testing.T) {
		w := newIntakeWorld(t, map[string]string{".gitattributes": "greet_test.go export-ignore\n"})
		n, _ := w.fenced(t, loudChange)
		out, code := w.intake(t, "review", n)
		wantAnswer(t, out, code, 2, "does not hold every file")
		if runs := w.runs(t); len(runs) != 0 {
			t.Errorf("docker ran on a copy that is not whole: %v", runs)
		}
	})
	t.Run("modules that cannot be downloaded", func(t *testing.T) {
		w := newIntakeWorld(t, map[string]string{
			"go.mod": "module example.invalid/m\n\ngo 1.22\n\nrequire example.invalid/absent v1.0.0\n",
		})
		n, _ := w.fenced(t, loudChange)
		out, code := w.intake(t, "review", n)
		wantAnswer(t, out, code, 2, "modules could not be downloaded")
	})
	t.Run("the pull request has moved on", func(t *testing.T) {
		w := newIntakeWorld(t, nil)
		n, _ := w.fenced(t, loudChange)
		w.work.Git("checkout", "-q", "change1")
		w.work.Write("later.md", "later\n")
		w.work.Commit("later")
		w.publish(t, n)
		for _, stage := range []string{"review", "reality"} {
			out, code := w.intake(t, stage, n)
			wantAnswer(t, out, code, 2, "begin again with the fence stage")
		}
		if runs := w.runs(t); len(runs) != 0 {
			t.Errorf("docker ran on a commit that was not fenced: %v", runs)
		}
	})
	for name, status := range map[string]string{"docker fails": "1", "docker cannot run": "125", "docker is stopped": "137"} {
		t.Run(name, func(t *testing.T) {
			w := newIntakeWorld(t, nil)
			n, _ := w.fenced(t, loudChange)
			writeStandIn(t, w.bin, "docker", "echo 'Cannot connect to the Docker daemon' >&2\nexit "+status+"\n")
			out, code := w.intake(t, "review", n)
			wantAnswer(t, out, code, 2, inconclusive)
		})
	}
}

func TestTheIntakeTestRealityAnswers(t *testing.T) {
	const real, decoration, inconclusive = "tests fail without the change", "TESTS ARE DECORATION", "INCONCLUSIVE"
	idle := func(r *gittest.Repo) {
		r.Write("idle.go", "package m\n\nfunc idle() {}\n")
		r.Write("idle_test.go", "package m\n\nimport \"testing\"\n\nfunc TestIdle(t *testing.T) {}\n")
	}
	const silent = "package %s\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMain(m *testing.M) { os.Exit(1) }\n"
	for _, tc := range []struct {
		name   string
		base   map[string]string
		change func(r *gittest.Repo)
		code   int
		says   string
		prints string
	}{
		{"a new file and a real test", nil, loudChange, 0, real, " TestLoud"},
		{"tests that pass without the change", nil, idle, 1, "no test fails without the change", ""},
		{"a change that brings no test", nil, func(r *gittest.Repo) {
			r.Write("idle.go", "package m\n\nfunc idle() {}\n")
		}, 1, "brings no test", ""},
		{"a test that already fails before the change", map[string]string{
			"old_test.go": "package m\n\nimport \"testing\"\n\nfunc TestOld(t *testing.T) { t.Fatal(\"old\") }\n",
		}, idle, 1, decoration, ""},
		{"a test file the change replaces", map[string]string{
			"old_test.go": "package m\n\nimport \"testing\"\n\nfunc TestLoud(t *testing.T) {}\n",
		}, func(r *gittest.Repo) {
			r.Remove("old_test.go")
			loudChange(r)
		}, 0, real, " TestLoud"},
		{"the second copy holds every file", nil, func(r *gittest.Repo) {
			loudChange(r)
			r.Write("testdata/.gitattributes", "want export-ignore\n")
		}, 0, real, " TestLoud"},
		{"a test that does not compile without the change", nil, func(r *gittest.Repo) {
			r.Write("shout.go", "package m\n\nfunc Shout() string { return \"HI\" }\n")
			r.Write("shout_test.go", "package m\n\nimport \"testing\"\n\nfunc TestShout(t *testing.T) { _ = Shout() }\n")
		}, 2, "was not built and tested", ""},
		{"a package that ends before its tests with the change's own", nil, func(r *gittest.Repo) {
			r.Write("main_test.go", strings.Replace(silent, "%s", "m", 1))
		}, 2, "stopped before all its tests ran", ""},
		{"a package that ends before its tests in both runs", map[string]string{
			"sub/sub.go": "package sub\n", "sub/main_test.go": strings.Replace(silent, "%s", "sub", 1),
		}, idle, 2, "stopped before all its tests ran", ""},
		{"a test that stops its package in both runs", map[string]string{
			"old_test.go": "package m\n\nimport \"testing\"\n\nfunc TestOld(t *testing.T) { panic(\"old\") }\n",
		}, idle, 2, "stopped before all its tests ran", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newIntakeWorld(t, tc.base)
			n, head := w.fenced(t, tc.change)
			out, code := w.intake(t, "reality", n)
			wantAnswer(t, out, code, tc.code, tc.says)
			if tc.prints != "" && !strings.Contains(out, tc.prints) {
				t.Errorf("the answer does not print %q:\n%s", tc.prints, out)
			}
			if code == 0 && !strings.Contains(out, "commit "+head) {
				t.Errorf("the answer does not name the commit %s:\n%s", head, out)
			}
			w.contained(t)
		})
	}
	t.Run("the second copy starts no program here", func(t *testing.T) {
		w := newIntakeWorld(t, map[string]string{"testdata/want": "x"})
		n, _ := w.fenced(t, func(r *gittest.Repo) {
			loudChange(r)
			r.Write("testdata/.gitattributes", "* filter=mine\n")
		})
		ran := filepath.Join(w.bin, "ran")
		w.work.Git("config", "filter.mine.clean", "echo clean >>'"+ran+"'; cat")
		w.work.Git("config", "filter.mine.smudge", "echo smudge >>'"+ran+"'; cat")
		out, code := w.intake(t, "reality", n)
		wantAnswer(t, out, code, 0, real)
		if got, err := os.ReadFile(ran); err == nil {
			t.Errorf("a program ran on the host:\n%s", got)
		}
	})
	t.Run("docker fails", func(t *testing.T) {
		w := newIntakeWorld(t, nil)
		n, _ := w.fenced(t, loudChange)
		writeStandIn(t, w.bin, "docker", "echo 'Cannot connect to the Docker daemon' >&2\nexit 1\n")
		out, code := w.intake(t, "reality", n)
		wantAnswer(t, out, code, 2, inconclusive)
	})
}

// A docker stand-in that prints the log written for the copy it was given, and
// leaves with that log's exit code.
const intakeReplay = `for a; do case $a in --volume=*:/copy:ro) side=${a%:/copy:ro} side=${side##*/} ;; esac; done
cat "$REPLAY/$side.log"
exit "$(cat "$REPLAY/$side.rc")"
`

// The two logs are written by hand here: what the script answers for each pair.
func TestTheIntakeScriptComparesTheTwoRuns(t *testing.T) {
	type ran struct {
		code int
		log  string
	}
	const (
		oldFail  = "--- FAIL: TestOld (0.00s)\n    o_test.go:5: old\n"
		newFail  = "--- FAIL: TestNew (0.00s)\n    n_test.go:5: new\n"
		panicked = "panic: boom [recovered]\n\ngoroutine 5 [running]:\n"
		overflow = "runtime: goroutine stack exceeds 1000000000-byte limit\nfatal error: stack overflow\n\ngoroutine 1:\n"
		timedOut = "panic: test timed out after 1h10m0s\n\trunning tests:\n\t\tTestSlow (1h10m0s)\n\n"
		passedA  = "ok  \texample.invalid/m/a\t0.1s\n"
		stopped  = "stopped before all its tests ran"
		same     = "fails where the change started too"
		fails    = "not where the change started"
		b        = "example.invalid/m/b "
	)
	// cut is a package's last line with nothing of Go's own before it, done the
	// end of a package that ran all its tests.
	cut := func(pkg string) string { return "FAIL\texample.invalid/m/" + pkg + "\t0.1s\n" }
	done := func(pkg string) string { return "FAIL\n" + cut(pkg) }
	failed := func(parts ...string) ran { return ran{1, passedA + strings.Join(parts, "") + "FAIL\n"} }
	passed := ran{0, passedA + "ok  \texample.invalid/m/b\t0.1s\n"}
	old := failed(oldFail, done("b"))
	stops := failed(oldFail, panicked, cut("b"))
	unnamed := failed(done("b"))
	glued := failed(oldFail, "tail without a line end"+done("b"))
	// The log is read without its NUL bytes.
	nuls := failed(oldFail, "a\x00b\x00"+newFail, done("b"))
	broken := ran{2, "# example.invalid/m\n./a.go:3:13: cannot use `x\nok \tfoo` as int value\n"}

	w := newIntakeWorld(t, nil)
	n, _ := w.fenced(t, loudChange)
	replay := t.TempDir()
	writeStandIn(t, w.bin, "docker", intakeReplay)
	w.env = append(w.env, "REPLAY="+replay)
	answer := func(t *testing.T, stage string, logs map[string]ran) (string, int) {
		t.Helper()
		for side, r := range logs {
			for name, content := range map[string]string{side + ".log": r.log, side + ".rc": strconv.Itoa(r.code)} {
				if err := os.WriteFile(filepath.Join(replay, name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
		out, code := w.intake(t, stage, n)
		for _, c := range []byte(out) {
			if (c < ' ' || c > '~') && c != '\n' && c != '\t' {
				t.Errorf("the output holds a byte that is not printable ASCII:\n%q", out)
				break
			}
		}
		return out, code
	}

	for _, tc := range []struct {
		name          string
		before, after ran
		code          int
		says, names   string
	}{
		{"a failure that was there before, alone", old, old, 0, same, ""},
		{"a new failing test beside it", old, failed(oldFail, newFail, done("b")), 1, fails, b + "TestNew"},
		{"a stack overflow after that failure", old, failed(oldFail, overflow, cut("b")), 1, fails, b + "-"},
		{"an early end after that failure, with no panic line", old, failed(oldFail, "bye\n", cut("b")), 1, fails, b + "-"},
		{"a panic behind text without a line end", old, failed(oldFail, "text"+panicked, cut("b")), 1, fails, b + "-"},
		{"a time-out in the change's run alone", passed, failed(timedOut, cut("b")), 1, fails, b + "-"},
		{"a package stops in both runs, nothing else new", stops, stops, 2, stopped, ""},
		{"a package stops in both runs, a new failure in another", stops,
			failed(newFail, done("c"), oldFail, panicked, cut("b")), 1, fails, "example.invalid/m/c TestNew"},
		{"a package stops where the change started alone", stops, old, 0, same, ""},
		{"lines of output that begin with ok, after a new failure", old,
			failed(newFail, "ok then\n"+passedA, oldFail, done("b")), 1, fails, b + "TestNew"},
		{"a new failure behind text without a line end", passed,
			failed("half a line"+newFail, done("b")), 1, fails, b + "TestNew"},
		{"a new failure named on a line after another name", old,
			failed("--- FAIL: TestOld "+newFail, done("b")), 1, fails, b + "TestNew"},
		{"Go's bare FAIL behind text without a line end", glued, glued, 0, same, ""},
		{"a new failure behind text with NUL bytes", old, nuls, 1, fails, b + "TestNew"},
		{"a failure without a test's name, in the change's run alone", passed, unnamed, 1, fails, b + "-"},
		{"a failure without a test's name, in both runs", unnamed, unnamed, 0, same, ""},
		{"a failed build with output over several lines", old, broken, 2, "was not built and tested", ""},
		{"a log that is not whole, after a package that passed", passed,
			ran{1, passedA}, 2, "was not built and tested", ""},
		{"a log that is not whole, after a failure from before", old,
			ran{1, passedA + oldFail + done("b")}, 2, "was not built and tested", ""},
		{"bytes outside ASCII in a test's name", passed,
			failed("--- FAIL: TestNew\x9b\x1b[2J\x80 (0.00s)\n", done("b")), 1, fails, ""},
	} {
		t.Run("review, "+tc.name, func(t *testing.T) {
			out, code := answer(t, "review", map[string]ran{"before": tc.before, "change": tc.after})
			wantAnswer(t, out, code, tc.code, tc.says)
			if tc.names != "" && !slices.Contains(strings.Split(out, "\n"), tc.names) {
				t.Errorf("the answer does not name %s:\n%s", tc.names, out)
			}
		})
	}

	for _, tc := range []struct {
		name          string
		before, after ran
		code          int
		says          string
	}{
		{"a failing test with the change's tests", passed, failed(newFail, done("b")), 0, "tests fail without the change"},
		{"a new failure behind text with NUL bytes", old, nuls, 0, "tests fail without the change"},
		{"a named failure and a panic", passed, failed(newFail, panicked, cut("b")), 0, "tests fail without the change"},
		{"the same failure in both runs", old, old, 1, "no test fails without the change"},
		{"a package stops and names no test", passed, failed(panicked, cut("b")), 2, stopped},
		{"a package stops in both runs", stops, stops, 2, stopped},
		{"a failure without a test's name, in both runs", unnamed, unnamed, 2, "without naming a test"},
		{"a failed build", passed, broken, 2, "was not built and tested"},
	} {
		t.Run("reality, "+tc.name, func(t *testing.T) {
			out, code := answer(t, "reality", map[string]ran{"before": tc.before, "after": tc.after})
			wantAnswer(t, out, code, tc.code, tc.says)
		})
	}
}
