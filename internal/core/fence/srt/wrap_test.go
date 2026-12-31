//go:build darwin || linux

package srt

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// wrapFolders are the folders of one wrap, writing its temporary folder.
func wrapFolders(t *testing.T, y *standInYard) fence.Policy {
	t.Helper()
	folder, err := fence.NewCheckFolder(y.home, "")
	if err != nil {
		t.Fatal(err)
	}
	temp, err := fence.NewTempFolder(y.home, "")
	if err != nil {
		t.Fatal(err)
	}
	return fence.Policy{Write: []string{temp}, Folder: folder, Temp: temp}
}

// checked is an adapter that may wrap, with the folders of one wrap.
func checked(t *testing.T) (*standInYard, *Adapter, fence.Policy) {
	t.Helper()
	y := newStandIn(t, TestedVersion)
	a := &Adapter{Home: y.home}
	if _, err := a.Check(context.Background(), runner.Admit, fence.Policy{}); err != nil {
		t.Fatal(err)
	}
	folder, err := fence.NewCheckFolder(y.home, "")
	if err != nil {
		t.Fatal(err)
	}
	temp, err := fence.NewTempFolder(y.home, "")
	if err != nil {
		t.Fatal(err)
	}
	return y, a, fence.Policy{Write: []string{y.top + "/work", temp}, Folder: folder, Temp: temp}
}

// TestNothingStartsOnAFileThatIsNotTheOneWritten: a key the tested version does
// not know, and a value that differs from the policy.
func TestNothingStartsOnAFileThatIsNotTheOneWritten(t *testing.T) {
	_, a, p := checked(t)
	for name, c := range map[string]struct{ file, old, new, says string }{
		"an unknown key":       {"settings.json", `"network": {`, `"network": {"allowLocalBinding": true,`, "allowLocalBinding"},
		"an unknown heading":   {"settings.json", "{\n \"network\"", "{\n \"allowPty\": true,\n \"network\"", "allowPty"},
		"another value":        {"settings.json", `"strictAllowlist": true`, `"strictAllowlist": false`, "differs"},
		"an unknown rules key": {"rules.json", "{\n", "{\n \"extra\": 1,\n", "extra"},
		"fewer rules":          {"rules.json", `"(deny lsopen)",`, "", "differs"},
	} {
		a.written = func(path string) {
			if !strings.HasSuffix(path, c.file) {
				return
			}
			b, err := os.ReadFile(path)
			if err != nil || !strings.Contains(string(b), c.old) {
				t.Fatalf("%s: %v\n%s", name, err, b)
			}
			os.WriteFile(path, []byte(strings.Replace(string(b), c.old, c.new, 1)), 0o600)
		}
		folder, err := fence.NewCheckFolder(a.Home, "")
		if err != nil {
			t.Fatal(err)
		}
		temp, err := fence.NewTempFolder(a.Home, "")
		if err != nil {
			t.Fatal(err)
		}
		q := p
		q.Folder, q.Temp, q.Write = folder, temp, []string{temp}
		cmd, err := a.Wrap(q, []string{"/usr/bin/true"}, nil)
		if err == nil || !strings.Contains(err.Error(), c.says) || cmd.Argv != nil {
			t.Errorf("%s: %v", name, err)
		}
		if _, err := os.Stat(folder); err == nil {
			t.Errorf("%s: the refused wrap left its folder", name)
		}
	}
}

func TestTheFencesOwnFilesAreNowhereTheLaunchLooks(t *testing.T) {
	y, a, p := checked(t)
	for name, change := range map[string]func(q *fence.Policy){
		"the files writable":                   func(q *fence.Policy) { q.Write = append(q.Write, y.home) },
		"the files readable":                   func(q *fence.Policy) { q.Read = []string{q.Folder} },
		"the socket folder listed":             func(q *fence.Policy) { q.Read = []string{filepath.Dir(q.Temp)} },
		"a temporary folder abcd did not make": func(q *fence.Policy) { q.Temp = y.top + "/elsewhere/t" },
		"a link out of a denied folder": func(q *fence.Policy) {
			os.MkdirAll(y.top+"/work/held", 0o700)
			os.MkdirAll(y.top+"/work/open", 0o700)
			os.Symlink(y.top+"/work/open", y.top+"/work/held/x")
			q.WriteDeny = []string{y.top + "/work/held"}
		},
	} {
		// Folders of its own: a refused wrap removes the ones it was given.
		q := wrapFolders(t, y)
		q.Write = append(q.Write, p.Write[0])
		change(&q)
		if _, err := a.Wrap(q, []string{"/usr/bin/true"}, nil); err == nil {
			t.Errorf("%s: it wraps", name)
		}
	}
}

// TestARefusedWrapRemovesTheLaunchsFolders, whatever it is refused for, so the
// caller always knows that none is left. A run's own folder stays.
func TestARefusedWrapRemovesTheLaunchsFolders(t *testing.T) {
	for name, c := range map[string]struct {
		change func(y *standInYard, a *Adapter, q *fence.Policy)
		argv   []string
	}{
		"no command": {argv: []string{}},
		"no check passed": {change: func(_ *standInYard, a *Adapter, _ *fence.Policy) {
			a.passed = nil
		}},
		"a changed runtime": {change: func(y *standInYard, _ *Adapter, _ *fence.Policy) {
			y.put(y.pkg+"/dist/sandbox/manager.js", "changed", 0o600)
		}},
		"a program that is refused": {change: func(y *standInYard, _ *Adapter, _ *fence.Policy) {
			os.Chmod(y.pkg+"/dist/cli.js", 0o777)
		}},
		"the files readable": {change: func(_ *standInYard, _ *Adapter, q *fence.Policy) {
			q.Read = []string{q.Folder}
		}},
		"a link out of a denied folder": {change: func(y *standInYard, _ *Adapter, q *fence.Policy) {
			os.MkdirAll(y.top+"/work/held", 0o700)
			os.MkdirAll(y.top+"/work/open", 0o700)
			os.Symlink(y.top+"/work/open", y.top+"/work/held/x")
			q.Write = append(q.Write, y.top+"/work")
			q.WriteDeny = []string{y.top + "/work/held"}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			for _, run := range []bool{false, true} {
				y := newStandIn(t, TestedVersion)
				a := &Adapter{Home: y.home}
				if _, err := a.Check(context.Background(), runner.Admit, fence.Policy{}); err != nil {
					t.Fatal(err)
				}
				q := wrapFolders(t, y)
				if run {
					q.Folder = y.top + "/run/fence"
					if err := os.MkdirAll(q.Folder, 0o700); err != nil {
						t.Fatal(err)
					}
					y.put(q.Folder+"/record", "kept", 0o600)
				}
				if c.change != nil {
					c.change(y, a, &q)
				}
				argv := c.argv
				if argv == nil {
					argv = []string{"/usr/bin/true"}
				}
				if _, err := a.Wrap(q, argv, nil); err == nil {
					t.Fatal("it wraps")
				}
				if _, err := os.Lstat(filepath.Dir(q.Temp)); err == nil {
					t.Error("the temporary folder's own is left")
				}
				left, err := os.ReadDir(q.Folder)
				if run && (err != nil || len(left) != 1) {
					t.Errorf("the run's folder holds %v, %v", left, err)
				}
				if !run && err == nil {
					t.Error("the wrap's own folder is left")
				}
			}
		})
	}
}

// TestWhatRunsOutsideTheFenceGetsAbcdsOwnEnvironment: nothing of the launch's
// but its own temporary folder, and no value of it anywhere but in the one
// variable the script takes it from.
func TestWhatRunsOutsideTheFenceGetsAbcdsOwnEnvironment(t *testing.T) {
	t.Setenv("BASH_ENV", "/abcd/never")
	_, a, p := checked(t)
	c, err := a.Wrap(p, []string{"/usr/bin/true", "arg"}, []string{"PATH=/launch/bin", "HOME=/launch/home", "SECRET=s3cret", "NODE_OPTIONS=--require=/x"})
	if err != nil {
		t.Fatal(err)
	}
	wrap := filepath.Dir(p.Temp)
	env := map[string]string{}
	for _, e := range c.Env {
		n, v, _ := strings.Cut(e, "=")
		env[n] = v
	}
	if len(env) != 5 || env["PATH"] != "/usr/bin:/bin:/usr/sbin:/sbin" || env["HOME"] != wrap+"/h" ||
		env["TMPDIR"] != wrap+"/s" || env["CLAUDE_CODE_TMPDIR"] != p.Temp || !strings.Contains(env[launchEnv], "s3cret") {
		t.Errorf("env %q", c.Env)
	}
	if strings.Contains(strings.Join(c.Argv, " "), "s3cret") {
		t.Errorf("a value of the launch's is an argument: %q", c.Argv)
	}
	if left, err := os.ReadDir(wrap + "/h"); err != nil || len(left) != 0 {
		t.Errorf("the home of the fence's programs: %v %v", left, err)
	}
	if !slices.Equal(c.Argv[len(c.Argv)-3:], []string{"--", "/usr/bin/true", "arg"}) || !filepath.IsAbs(c.Argv[0]) {
		t.Errorf("argv %q", c.Argv)
	}
	if err := c.Cleanup(); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{wrap, p.Folder} {
		if _, err := os.Lstat(d); err == nil {
			t.Errorf("%s is left", d)
		}
	}
}

// TestARunsFolderKeepsWhatIsNotTheWraps.
func TestARunsFolderKeepsWhatIsNotTheWraps(t *testing.T) {
	y, a, p := checked(t)
	p.Folder = y.top + "/run/fence"
	if err := os.MkdirAll(p.Folder, 0o700); err != nil {
		t.Fatal(err)
	}
	y.put(p.Folder+"/record", "kept", 0o600)
	c, err := a.Wrap(p, []string{"/usr/bin/true"}, nil)
	if err == nil {
		err = c.Cleanup()
	}
	if err != nil {
		t.Fatal(err)
	}
	if left, err := os.ReadDir(p.Folder); err != nil || len(left) != 1 || left[0].Name() != "record" {
		t.Errorf("the run's folder holds %v, %v", left, err)
	}
}

func TestTheSocketFoldersPathHasABound(t *testing.T) {
	for extra, fits := range map[int]bool{0: true, 1: false} {
		top := shortDir(t)
		tail := len(abcdhome.Path("/", "fence", "t", "xxxxxxxx", "s")) - 1
		home := filepath.Join(top, strings.Repeat("h", socketBound()+extra-tail-len(top)-2))
		if err := os.Mkdir(home, 0o700); err != nil {
			t.Fatal(err)
		}
		temp, err := fence.NewTempFolder(home, "")
		if err != nil {
			t.Fatal(err)
		}
		socket := filepath.Dir(temp) + "/s"
		if len(socket) != socketBound()+extra {
			t.Fatalf("made %d bytes, meant %d", len(socket), socketBound()+extra)
		}
		folder, err := fence.NewCheckFolder(home, "")
		if err != nil {
			t.Fatal(err)
		}
		_, err = (&Adapter{}).wrap(programs{node: "/n", library: "/l"}, fence.Policy{Write: []string{temp}, Folder: folder, Temp: temp}, []string{"x"}, nil, "", 0)
		if fits != (err == nil) {
			t.Errorf("%d bytes: %v", len(socket), err)
		}
		for _, length := range []string{fmt.Sprintf("is %d bytes", socketBound()+1), fmt.Sprintf("at most %d", socketBound())} {
			if !fits && (err == nil || !strings.Contains(err.Error(), length)) {
				t.Errorf("it does not say %q: %v", length, err)
			}
		}
	}
}

// TestTheSettingsAreOneClosedShape, with every path a name and never a pattern.
func TestTheSettingsAreOneClosedShape(t *testing.T) {
	p := fence.Policy{Write: []string{"/w", "/w/a[1]"}, Read: []string{"/r", "/w"}, ReadDeny: []string{"/r/k"}, WriteDeny: []string{"/w/k"}, Temp: "/tmp/t"}
	raw, err := json.Marshal(settingsFor(p))
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"network":{"allowedDomains":[],"deniedDomains":[],"strictAllowlist":true,"allowUnixSockets":["/tmp/t"]},` +
		`"filesystem":{"denyRead":[{"path":"/","literal":true},{"path":"/r/k","literal":true}],` +
		`"allowRead":[{"path":"/r","literal":true},{"path":"/w","literal":true},{"path":"/w/a[1]","literal":true}],` +
		`"allowWrite":[{"path":"/w","literal":true},{"path":"/w/a[1]","literal":true}],` +
		`"denyWrite":[{"path":"/dev/tty","literal":true},{"path":"/private/tmp/claude","literal":true},{"path":"/tmp/claude","literal":true},{"path":"/w/k","literal":true}]}}`
	if string(raw) != want {
		t.Errorf("got %s", raw)
	}

	p.OwnProcessesOnly = true
	lines := profileFor(p)
	if got := lines[len(lines)-3:]; !slices.Equal(got, []string{"(deny process-info*)", "(allow process-info-listpids)", "(allow process-info* (target same-sandbox))"}) {
		t.Errorf("the last rules are %q", got)
	}
	all := strings.Join(lines, "\n")
	for _, want := range []string{"(deny lsopen)", "(deny appleevent-send)", "(deny job-creation)", `(allow process-exec* (subpath "/r") (subpath "/w") (subpath "/w") (subpath "/w/a[1]"))`, `(deny process-exec* (subpath "/r/k"))`, "(deny file-ioctl (ioctl-command TIOCSTI))"} {
		if !strings.Contains(all, want) {
			t.Errorf("no line %s in\n%s", want, all)
		}
	}
	if got := filters("subpath", []string{"/a \"b\"\\<c>"}); got != ` (subpath "/a \"b\"\\<c>")` {
		t.Errorf("quoted as %s", got)
	}
	r := rulesFor(fence.Policy{RunsTests: true, ListenDeny: []int{3000}}, []string{"/l"}, "")
	if !r.RunsTests || !slices.Equal(r.ClosedPorts, []int{3000}) || !slices.Equal(r.Env, []string{"NODE_USE_ENV_PROXY=1"}) {
		t.Errorf("%+v", r)
	}
}

func TestRefusalsAreReadFromWhatProgramsSaid(t *testing.T) {
	got := (&Adapter{}).Refusals(
		[]byte("cat: /a/b: Operation not permitted\nsh: line 3: /c d: Operation not permitted\ncat: /a/b: Operation not permitted\nnothing: here\n"),
		[]byte("touch: /e: Operation not permitted\r\n"))
	want := []fence.Refusal{{Path: "/a/b", Tool: "cat"}, {Path: "/c d", Tool: "sh"}, {Path: "/e", Tool: "touch"}}
	if !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
}
