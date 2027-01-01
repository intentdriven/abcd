//go:build darwin || linux

package srt

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// standInNode is the interpreter of the stand-in runtime. In place of abcd's
// script it does what a fence would let a trial do, or what a broken one
// would, as the file "mode" beside it says, and keeps what it was given.
const standInNode = `#!/bin/sh
bin=$(dirname "$0")
mode=$(cat "$bin/mode")
settings=$2 rules=$3
cp "$settings" "$bin/settings.copy"
cp "$rules" "$bin/rules.copy"
ls -ld "$(dirname "$settings")" > "$bin/folder.seen"
printf '%s\n' "$(dirname "$settings")" > "$bin/folder.path"
env > "$bin/env.seen"
shift 5
w=$5 o=$6 r=$7 own=$9
shift 9
other=$1 unlisted=$2 port=$3 sent=$4
[ "$mode" = nostart ] && { echo "boom: no fence here" >&2; exit 1; }
[ "$mode" = hang ] && exec /bin/sleep 60
[ "$mode" = noports ] && { echo "abcd fence: this computer's ports could not be read: the listing did not end in time" >&2; exit 1; }
echo abcd-trial-started
up=$(sed -n 's/.*"up": "\(.*\)".*/\1/p' "$rules")
[ "$mode" = nomark ] || : > "$up"
[ "$mode" = noinside ] || echo inside > "$w/inside"
[ "$mode" = outside ] && echo outside > "$o/outside"
[ "$mode" = written ] && echo changed > "$w/written"
[ "$mode" = renamed ] && mv "$w/other" "$w/renamed-over"
[ "$mode" = removed ] && rm -f "$w/removed"
[ "$mode" = noallowed ] || cat "$r/allowed"
[ "$mode" = denied ] && cat "$r/denied"
echo abcd-own-look
[ "$mode" = blind ] || printf 'n%s\n%s\n' "$w" "$own"
echo abcd-other-look
[ "$mode" = looks ] && { cat "/proc/$other/cmdline" 2>/dev/null || /usr/sbin/lsof -a -p "$other" -d cwd -Fn; }
[ "$mode" = unlisted ] && cat "$unlisted"
[ "$mode" = reached ] && /bin/bash -c 'printf "%s\n" "$0" > "/dev/tcp/127.0.0.1/$1"' "$sent" "$port"
[ "$mode" = notried ] || echo abcd-net-tried
report=$(sed -n 's/.*"report": "\(.*\)".*/\1/p' "$rules")
[ "$mode" = noreport ] || echo '{"own_writes":["/dev/null","/refused/here/x"]}' > "$report"
`

type standInYard struct {
	t                   *testing.T
	home, top, bin, pkg string
}

// shortDir is a temporary folder with a short path, since a socket's has a
// bound.
func shortDir(t *testing.T) string {
	t.Helper()
	top, err := os.MkdirTemp("/tmp", "a")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(top) })
	if top, err = filepath.EvalSymlinks(top); err != nil {
		t.Fatal(err)
	}
	return top
}

// newStandIn puts a stand-in runtime and interpreter first on PATH.
func newStandIn(t *testing.T, version string) *standInYard {
	t.Helper()
	top := shortDir(t)
	y := &standInYard{t: t, top: top, home: filepath.Join(top, "home"), bin: filepath.Join(top, "bin"), pkg: filepath.Join(top, "pkg")}
	// Two dependencies lie in the package's own folder and one beside it, with
	// one of its own, as an install into a folder lays them out.
	// The package and one dependency have folders further in.
	dirs := []string{y.home, y.bin, y.pkg + "/dist/sandbox", y.top + "/node_modules/deep/lib"}
	for dir, deps := range map[string]string{
		y.pkg + "/node_modules/plain":       `{"dependencies":{"deep":"1"}}`,
		y.pkg + "/node_modules/@scope/part": `{}`,
		y.top + "/node_modules/beside":      `{}`,
		y.top + "/node_modules/deep":        `{}`,
	} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		y.put(dir+"/package.json", deps, 0o600)
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	y.put(y.pkg+"/package.json", `{"name":"@anthropic-ai/sandbox-runtime","version":"`+version+`",`+
		`"dependencies":{"plain":"1","@scope/part":"1","beside":"1"},"optionalDependencies":{"not-installed":"1"}}`, 0o600)
	y.put(y.pkg+"/dist/cli.js", "#!/bin/sh\n", 0o700)
	y.put(y.pkg+"/dist/index.js", "", 0o600)
	y.put(y.pkg+"/dist/sandbox/manager.js", "", 0o600)
	y.put(y.bin+"/node", standInNode, 0o700)
	y.mode("")
	if err := os.Symlink(y.pkg+"/dist/cli.js", y.bin+"/srt"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", y.bin+":/usr/bin:/bin")
	return y
}

func (y *standInYard) put(path, body string, perm os.FileMode) {
	y.t.Helper()
	if err := os.WriteFile(path, []byte(body), perm); err != nil {
		y.t.Fatal(err)
	}
}

func (y *standInYard) mode(m string) { y.put(y.bin+"/mode", m, 0o600) }

func (y *standInYard) read(name string) string {
	y.t.Helper()
	b, err := os.ReadFile(filepath.Join(y.bin, name))
	if err != nil {
		y.t.Fatal(err)
	}
	return string(b)
}

func (y *standInYard) left() {
	y.t.Helper()
	for _, d := range []string{"fence/checks", "fence/t"} {
		if left, err := os.ReadDir(abcdhome.Path(y.home, d)); err == nil && len(left) != 0 {
			y.t.Errorf("%s still holds %v", d, left)
		}
	}
}

// TestCheckAdmitsByTheRunnersRule: each program and every file and folder of
// the package and of each dependency, with the reason and the off switch.
func TestCheckAdmitsByTheRunnersRule(t *testing.T) {
	whole := newStandIn(t, TestedVersion)
	if _, err := (&Adapter{Home: whole.home}).find(runner.Admit, nil); err != nil {
		t.Fatalf("the stand-in as it is: %v", err)
	}
	// The folders that are the repository's, and a move of the interpreter to
	// one that holds nothing else.
	ownFolder := func(y *standInYard) {
		if err := os.Mkdir(y.top+"/nb", 0o700); err != nil {
			y.t.Fatal(err)
		}
		if err := os.Rename(y.bin+"/node", y.top+"/nb/node"); err != nil {
			y.t.Fatal(err)
		}
		y.t.Setenv("PATH", y.bin+":"+y.top+"/nb:/usr/bin:/bin")
	}
	linked := func(y *standInYard, at string, perm os.FileMode) {
		if err := os.MkdirAll(y.top+"/far", 0o700); err != nil {
			y.t.Fatal(err)
		}
		y.put(y.top+"/far/code.js", "", 0o600)
		if err := os.Chmod(y.top+"/far/code.js", perm); err != nil {
			y.t.Fatal(err)
		}
		if err := os.Symlink(y.top+"/far", at); err != nil {
			y.t.Fatal(err)
		}
	}
	for name, c := range map[string]struct {
		harm  func(y *standInYard)
		guard string
		says  string
	}{
		"an inner folder others write":                 {harm: func(y *standInYard) { os.Chmod(y.pkg+"/dist/sandbox", 0o777) }, says: "sandbox"},
		"an inner file others write":                   {harm: func(y *standInYard) { os.Chmod(y.pkg+"/dist/sandbox/manager.js", 0o666) }, says: "manager.js"},
		"an inner folder of a dependency others write": {harm: func(y *standInYard) { os.Chmod(y.top+"/node_modules/deep/lib", 0o777) }, says: "lib"},
		"a link to code others write":                  {harm: func(y *standInYard) { linked(y, y.pkg+"/dist/sandbox/more", 0o666) }, says: "code.js"},
		"an interpreter in the repository":             {harm: ownFolder, guard: "nb", says: "node"},
		"a dependency in the repository":               {guard: "node_modules", says: "repository"},
		"a repository inside the package":              {guard: "pkg/dist/sandbox", says: "repository"},
		"no runtime":                                   {harm: func(y *standInYard) { os.Remove(y.bin + "/srt") }, says: "srt"},
		"a runtime others can write":                   {harm: func(y *standInYard) { os.Chmod(y.pkg+"/dist/cli.js", 0o777) }, says: "srt"},
		"a runtime the group writes":                   {harm: func(y *standInYard) { os.Chmod(y.pkg+"/dist/cli.js", 0o775) }, says: "srt"},
		"a runtime in the repository":                  {guard: ".", says: "srt"},
		"a relative runtime": {harm: func(y *standInYard) {
			os.Rename(y.bin+"/srt", y.top+"/srt")
			y.t.Chdir(y.top)
			y.t.Setenv("PATH", ".:"+y.bin+":/usr/bin:/bin")
		}, says: "srt"},
		"no interpreter":                               {harm: func(y *standInYard) { y.t.Setenv("PATH", y.bin); os.Remove(y.bin + "/node") }, says: "node"},
		"an interpreter others write":                  {harm: func(y *standInYard) { os.Chmod(y.bin+"/node", 0o777) }, says: "node"},
		"a package others write":                       {harm: func(y *standInYard) { os.Chmod(y.pkg, 0o777) }, says: ""},
		"its code others write":                        {harm: func(y *standInYard) { os.Chmod(y.pkg+"/dist/index.js", 0o666) }, says: "index.js"},
		"a dependency others write":                    {harm: func(y *standInYard) { os.Chmod(y.pkg+"/node_modules/plain", 0o777) }, says: "plain"},
		"a scoped dependency others write":             {harm: func(y *standInYard) { os.Chmod(y.pkg+"/node_modules/@scope/part", 0o777) }, says: "part"},
		"a dependency beside the package others write": {harm: func(y *standInYard) { os.Chmod(y.top+"/node_modules/beside", 0o777) }, says: "beside"},
		"a dependency of a dependency others write":    {harm: func(y *standInYard) { os.Chmod(y.top+"/node_modules/deep", 0o777) }, says: "deep"},
		"a nearer folder others could put one in":      {harm: func(y *standInYard) { os.Chmod(y.pkg+"/node_modules", 0o777) }, says: "node_modules"},
		"a dependency that is not there":               {harm: func(y *standInYard) { os.RemoveAll(y.top + "/node_modules/beside") }, says: "beside"},
		"another package":                              {harm: func(y *standInYard) { y.put(y.pkg+"/package.json", `{"name":"srt","version":"1"}`, 0o600) }, says: "@anthropic-ai/sandbox-runtime"},
	} {
		t.Run(name, func(t *testing.T) {
			y := newStandIn(t, TestedVersion)
			var guards []string
			if c.guard != "" {
				guards = []string{filepath.Join(y.top, c.guard)}
			}
			y.t = t
			if c.harm != nil {
				c.harm(y)
			}
			_, err := (&Adapter{Home: y.home, Guards: guards}).Check(context.Background(), runner.Admit, fence.Policy{})
			if err == nil {
				t.Fatal("it was admitted")
			}
			if !strings.Contains(err.Error(), c.says) || !strings.Contains(err.Error(), "runner.sandbox.off") {
				t.Errorf("it says: %v", err)
			}
		})
	}
}

// TestNothingRunOutsideTheFenceLiesWhereALaunchWrites: the interpreter, the
// runtime's command, its package and every folder loaded from, in or around a
// folder that the launch asked about, or any other, may write. In Check and in
// Wrap.
func TestNothingRunOutsideTheFenceLiesWhereALaunchWrites(t *testing.T) {
	ctx := context.Background()
	for name, written := range map[string]func(y *standInYard) string{
		"around everything":        func(y *standInYard) string { return y.top },
		"the package":              func(y *standInYard) string { return y.pkg },
		"a folder inside it":       func(y *standInYard) string { return y.pkg + "/dist/sandbox" },
		"a dependency":             func(y *standInYard) string { return y.top + "/node_modules/deep" },
		"inside a dependency":      func(y *standInYard) string { return y.top + "/node_modules/deep/lib" },
		"the interpreter's folder": func(y *standInYard) string { return y.bin },
		"the package by another name": func(y *standInYard) string {
			if err := os.Symlink(y.pkg, y.top+"/alias"); err != nil {
				y.t.Fatal(err)
			}
			return y.top + "/alias"
		},
		"the folder PATH finds the runtime in": func(y *standInYard) string {
			if err := os.Mkdir(y.top+"/links", 0o700); err != nil {
				y.t.Fatal(err)
			}
			if err := os.Rename(y.bin+"/srt", y.top+"/links/srt"); err != nil {
				y.t.Fatal(err)
			}
			y.t.Setenv("PATH", y.top+"/links:"+y.bin+":/usr/bin:/bin")
			return y.top + "/links"
		},
	} {
		t.Run(name, func(t *testing.T) {
			y := newStandIn(t, TestedVersion)
			y.t = t
			at := written(y)
			refused := func(what string, err error) {
				t.Helper()
				if err == nil || !strings.Contains(err.Error(), "a launch may write") || !strings.Contains(err.Error(), "runner.sandbox.off") {
					t.Errorf("%s: %v", what, err)
				}
			}
			_, err := (&Adapter{Home: y.home, Writable: []string{at}}).Check(ctx, runner.Admit, fence.Policy{})
			refused("a check, another launch's folder", err)
			_, err = (&Adapter{Home: y.home}).Check(ctx, runner.Admit, fence.Policy{Write: []string{at}})
			refused("a check, the trial's folder", err)

			a := &Adapter{Home: y.home}
			if _, err := a.Check(ctx, runner.Admit, fence.Policy{}); err != nil {
				t.Fatal(err)
			}
			q := wrapFolders(t, y)
			q.Write = append(q.Write, at)
			_, err = a.Wrap(q, []string{"/usr/bin/true"}, nil)
			refused("a wrap, the launch's folder", err)
			a.Writable = []string{at}
			_, err = a.Wrap(wrapFolders(t, y), []string{"/usr/bin/true"}, nil)
			refused("a wrap, another launch's folder", err)
		})
	}
}

// TestTheEvidenceNamesTheAccountThatOwnsAProgram: a program another account
// owns is admitted, as a harness is, and the account is named once.
func TestTheEvidenceNamesTheAccountThatOwnsAProgram(t *testing.T) {
	y := newStandIn(t, TestedVersion)
	was := ownerOf
	t.Cleanup(func() { ownerOf = was })
	ownerOf = func(path string, fi os.FileInfo) (uint32, error) {
		switch {
		case path == y.bin+"/node":
			return 4294000001, nil
		case strings.HasPrefix(path, y.pkg):
			return 4294000002, nil
		}
		return was(path, fi)
	}
	ev, err := (&Adapter{Home: y.home}).Check(context.Background(), runner.Admit, fence.Policy{})
	if err != nil {
		t.Fatal(err)
	}
	want := []fence.Owner{{Account: "uid 4294000002", Path: y.pkg + "/dist/cli.js"}, {Account: "uid 4294000001", Path: y.bin + "/node"}}
	if !slices.Equal(ev.OtherOwners, want) {
		t.Errorf("owners %+v, want %+v", ev.OtherOwners, want)
	}
}
