//go:build fence && darwin

// The fenced lane runs the real runtime (make fence). Every launch here has a
// stand-in home and throwaway folders, never the person's home folder.
package srt_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/fence/srt"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/procgroup"
)

// notHere is why the lane cannot run here, "" where it can.
func notHere() string {
	if os.Getenv("SANDBOX_RUNTIME") != "" {
		return "this run is inside a fence already, and a fence does not go up inside another"
	}
	if err := checkOnce(); err != nil {
		return err.Error()
	}
	return ""
}

func checkOnce() error {
	home, err := os.MkdirTemp("/private/tmp", "abcdf-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(home)
	// The check of a launch that runs tests, which reads the ports too.
	checked, err = (&srt.Adapter{Home: home}).Check(context.Background(), runner.Admit, fence.Policy{Read: fence.SystemReadsForTest(), RunsTests: true})
	return err
}

// helper is what this test binary does inside a fence: each argument is one
// thing to try, and each answers with a line.
func helper(ops []string) {
	for _, op := range ops {
		f := strings.Split(op, "|")
		var err error
		out := "ok"
		switch f[0] {
		case "listen":
			var l io.Closer
			if strings.HasPrefix(f[1], "udp") {
				l, err = net.ListenPacket(f[1], f[2])
			} else {
				l, err = net.Listen(f[1], f[2])
			}
			if err == nil {
				l.Close()
			}
		case "dial":
			var c net.Conn
			if c, err = net.DialTimeout(f[1], f[2], 3*time.Second); err == nil {
				c.Close()
			}
		case "serve":
			err = serve(f[1], f[2])
		case "look":
			pid, _ := strconv.Atoi(f[1])
			out, err = processArgs(pid)
		case "proxy":
			out, err = throughProxy(f[1])
		case "dial-named":
			// The file holds another launch's way out.
			var raw []byte
			var u *url.URL
			if raw, err = os.ReadFile(f[1]); err == nil {
				u, err = url.Parse(strings.TrimSpace(string(raw)))
			}
			if err == nil {
				var c net.Conn
				if c, err = net.DialTimeout("tcp4", "127.0.0.1:"+u.Port(), 3*time.Second); err == nil {
					c.Close()
				}
			}
		case "own-proxy":
			var u *url.URL
			if u, err = url.Parse(os.Getenv("HTTP_PROXY")); err == nil {
				out = u.Port()
				var c net.Conn
				if c, err = net.DialTimeout("tcp4", "127.0.0.1:"+u.Port(), 3*time.Second); err == nil {
					c.Close()
				}
			}
		case "mark":
			// Says that the launch is inside its fence.
			err = os.WriteFile(f[1], []byte("up\n"), 0o600)
		case "wait":
			for range 3000 {
				if _, err = os.Stat(f[1]); err == nil {
					break
				}
				time.Sleep(100 * time.Millisecond)
			}
		}
		if err != nil {
			out = "refused " + err.Error()
		}
		fmt.Printf("%s => %s\n", op, strings.ReplaceAll(out, "\n", " "))
	}
}

func serve(network, address string) error {
	l, err := net.Listen(network, address)
	if err != nil {
		return err
	}
	defer l.Close()
	go func() {
		c, err := l.Accept()
		if err == nil {
			c.Write([]byte("x"))
			c.Close()
		}
	}()
	c, err := net.DialTimeout(network, l.Addr().String(), 3*time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	_, err = io.ReadFull(c, make([]byte, 1))
	return err
}

func processArgs(pid int) (string, error) {
	mib := []int32{1, 49, int32(pid)} // kern.procargs2
	buf := make([]byte, 1<<18)
	n := uintptr(len(buf))
	if _, _, e := syscall.Syscall6(syscall.SYS___SYSCTL, uintptr(unsafe.Pointer(&mib[0])), 3, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)), 0, 0); e != 0 {
		return "", e
	}
	if n < uintptr(binary.Size(int32(0))) {
		return "", errors.New("nothing came back")
	}
	return strings.ReplaceAll(string(buf[4:n]), "\x00", " "), nil
}

func throughProxy(target string) (string, error) {
	proxy, err := url.Parse(os.Getenv("HTTP_PROXY"))
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{Proxy: http.ProxyURL(proxy)}}
	res, err := client.Get("http://" + target + "/")
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 64))
	return fmt.Sprintf("%d %s", res.StatusCode, body), err
}

// yard is a stand-in home with one folder a launch may write and one it may
// not see.
type yard struct {
	t                        *testing.T
	home, work, hidden, self string
	adapter                  *srt.Adapter
}

func newYard(t *testing.T) *yard {
	t.Helper()
	top, err := os.MkdirTemp("/private/tmp", "abcdf-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(top) })
	self, err := os.Executable()
	if err == nil {
		self, err = filepath.EvalSymlinks(self)
	}
	if err != nil {
		t.Fatal(err)
	}
	y := &yard{t: t, home: top, work: filepath.Join(top, "work"), hidden: filepath.Join(top, "hidden"), self: self}
	for _, d := range []string{y.work, y.hidden} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	y.adapter = &srt.Adapter{Home: top}
	if _, err := y.adapter.Check(context.Background(), runner.Admit, fence.Policy{Read: fence.SystemReadsForTest()}); err != nil {
		t.Fatal(err)
	}
	return y
}

func (y *yard) put(body string, parts ...string) string {
	y.t.Helper()
	p := filepath.Join(parts...)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		y.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o700); err != nil {
		y.t.Fatal(err)
	}
	return p
}

// policy is a launch that writes its worktree and its temporary folder and
// reads the system's folders and this test binary, with folders of its own.
func (y *yard) policy() fence.Policy {
	y.t.Helper()
	folder, err := fence.NewCheckFolder(y.home, "")
	if err != nil {
		y.t.Fatal(err)
	}
	temp, err := fence.NewTempFolder(y.home, "")
	if err != nil {
		y.t.Fatal(err)
	}
	return fence.Policy{Write: []string{y.work, temp}, Read: append(fence.SystemReadsForTest(), y.self),
		OwnProcessesOnly: true, Folder: folder, Temp: temp}
}

type launch struct {
	cmd       *exec.Cmd
	fenced    fence.Command
	out, errb *bytes.Buffer
	cancel    context.CancelFunc
}

func (y *yard) start(p fence.Policy, argv []string, env ...string) *launch {
	y.t.Helper()
	c, err := y.adapter.Wrap(p, argv, append([]string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "HOME=" + y.work, "LANG=C", helperEnv + "=1"}, env...))
	if err != nil {
		y.t.Fatal(err)
	}
	return y.run(c)
}

func (y *yard) run(c fence.Command) *launch {
	y.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	l := &launch{fenced: c, out: &bytes.Buffer{}, errb: &bytes.Buffer{}, cancel: cancel}
	l.cmd = exec.CommandContext(ctx, c.Argv[0], c.Argv[1:]...)
	l.cmd.Dir, l.cmd.Env, l.cmd.Stdout, l.cmd.Stderr = y.work, c.Env, l.out, l.errb
	procgroup.Bound(l.cmd, 5*time.Second)
	if err := l.cmd.Start(); err != nil {
		y.t.Fatal(err)
	}
	// A test that ends early leaves no launch running.
	y.t.Cleanup(func() {
		if l.cmd.ProcessState == nil {
			cancel()
			y.wait(l)
		}
	})
	return l
}

// until is what a launch wrote to the file at p, a whole line of it, waiting as
// long as a crowded computer may take.
func (y *yard) until(p string) string {
	y.t.Helper()
	for end := time.Now().Add(5 * time.Minute); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		if b, err := os.ReadFile(p); err == nil && bytes.HasSuffix(b, []byte("\n")) {
			return strings.TrimSpace(string(b))
		}
	}
	y.t.Fatalf("%s was not written", p)
	return ""
}

func (y *yard) wait(l *launch) (string, string, error) {
	y.t.Helper()
	err := l.cmd.Wait()
	procgroup.KillLeft(l.cmd)
	l.cancel()
	if cerr := l.fenced.Cleanup(); cerr != nil {
		y.t.Error(cerr)
	}
	return l.out.String(), l.errb.String(), err
}

func (y *yard) sh(p fence.Policy, script string, env ...string) (string, string, error) {
	y.t.Helper()
	return y.wait(y.start(p, []string{"/bin/sh", "-c", script}, env...))
}

// try runs the helper with each op and gives each one's answer.
func (y *yard) try(p fence.Policy, ops ...string) map[string]string {
	y.t.Helper()
	out, errb, err := y.wait(y.start(p, append([]string{y.self}, ops...)))
	got := map[string]string{}
	for line := range strings.Lines(out) {
		if op, answer, ok := strings.Cut(strings.TrimRight(line, "\n"), " => "); ok {
			got[op] = answer
		}
	}
	for _, op := range ops {
		if _, ok := got[op]; !ok {
			y.t.Fatalf("no answer to %s: %v\n%s%s", op, err, out, errb)
		}
	}
	return got
}

func ok(t *testing.T, got map[string]string, op string) {
	t.Helper()
	if strings.HasPrefix(got[op], "refused") {
		t.Errorf("%s: %s", op, got[op])
	}
}

func shut(t *testing.T, got map[string]string, op string) {
	t.Helper()
	if !strings.HasPrefix(got[op], "refused") {
		t.Errorf("%s was not refused: %s", op, got[op])
	}
}

func TestTheCheckSaysWhatItFound(t *testing.T) {
	home, err := os.MkdirTemp("/private/tmp", "abcdf-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(home)
	ev, err := (&srt.Adapter{Home: home}).Check(context.Background(), runner.Admit, fence.Policy{Read: fence.SystemReadsForTest()})
	if err != nil {
		t.Fatal(err)
	}
	if ev.Tested != (ev.Version == srt.TestedVersion) || (ev.Warning == "") != ev.Tested {
		t.Errorf("version %s, tested %v, warning %q", ev.Version, ev.Tested, ev.Warning)
	}
	if ev.Trial != (fence.Trial{WroteInside: true, ReadAllowed: true, LookedOwn: true}) {
		t.Errorf("the trial did %+v", ev.Trial)
	}
	if !slices.Contains(ev.OwnWrites, "/dev/null") || slices.ContainsFunc(ev.OwnWrites, func(at string) bool {
		return slices.Contains(srt.RefusedWritesForTest, at)
	}) {
		t.Errorf("the runtime's own write paths are %q", ev.OwnWrites)
	}
	for _, d := range []string{"fence/checks", "fence/t"} {
		if left, err := os.ReadDir(abcdhome.Path(home, d)); err != nil || len(left) != 0 {
			t.Errorf("%s holds %v after the trial: %v", d, left, err)
		}
	}
}

// TestTheCommandArrivesAsItWasGiven: its arguments, its environment and its
// output, and a command that a signal ended is never one that succeeded.
func TestTheCommandArrivesAsItWasGiven(t *testing.T) {
	y := newYard(t)
	odd := "a 'quoted' \"word\" $HOME `id` !x\nand a second line \\ ;&|<>*?[1]"
	first := y.policy()
	out, errb, err := y.wait(y.start(first, []string{"/bin/sh", "-c", `printf '%s|%s|%s' "$1" "$MARK" "$TMPDIR"`, "sh", odd}, "MARK="+odd, "TMPDIR=/elsewhere"))
	p := strings.SplitN(out, "|a ", 2)
	if err != nil || len(p) != 2 || p[0] != odd || !strings.HasPrefix("a "+p[1], odd+"|") {
		t.Errorf("it got %q (%v, %s)", out, err, errb)
	}
	if !strings.HasSuffix(out, "|"+first.Temp) {
		t.Errorf("a temporary folder the launch names is kept: %q", out)
	}
	pol := y.policy()
	out, _, _ = y.sh(pol, `echo "$TMPDIR"; test -w "$TMPDIR" && echo writable; test -z "$ABCD_FENCE_LAUNCH_ENV" && echo unnamed`)
	if out != pol.Temp+"\nwritable\nunnamed\n" {
		t.Errorf("its temporary folder: %q", out)
	}
	if _, _, err := y.sh(y.policy(), "exit 7"); exitCode(err) != 7 {
		t.Errorf("exit 7 came back as %v", err)
	}
	for _, s := range []string{"TERM", "INT", "KILL"} {
		if _, _, err := y.sh(y.policy(), "kill -"+s+" $$"); err == nil {
			t.Errorf("a command ended by SIG%s is read as one that succeeded", s)
		}
	}
	// Output is whole after a request has gone through the proxy.
	out, errb, err = y.sh(y.policy(), `/usr/bin/curl -s -m 5 -x "$HTTP_PROXY" http://unlisted.example.com/ >/dev/null; /usr/bin/head -c 1048576 /dev/zero; echo`)
	if err != nil || len(out) != 1<<20+1 {
		t.Errorf("%d bytes came back: %v %s", len(out), err, errb)
	}
}

func exitCode(err error) int {
	var e *exec.ExitError
	if errors.As(err, &e) {
		return e.ExitCode()
	}
	return -1
}

func TestFilesOutsideItsListsAreRefused(t *testing.T) {
	y := newYard(t)
	secret := y.put("secret-word\n", y.hidden, "secret")
	// A folder whose name reads as a pattern, and a denial inside it.
	odd := filepath.Join(y.work, "a[1]")
	held := y.put("held-word\n", odd, "held")
	// An empty folder around a name that is denied and not there.
	around := filepath.Join(y.work, "around")
	if err := os.Mkdir(around, 0o700); err != nil {
		t.Fatal(err)
	}
	p := y.policy()
	p.ReadDeny = []string{held}
	p.WriteDeny = []string{held, filepath.Join(y.work, "CLAUDE.md"), filepath.Join(around, "CLAUDE.md")}
	p.Read = append(p.Read, y.put("seen-word\n", y.hidden, "seen"))
	out, errb, _ := y.sh(p, strings.Join([]string{
		"cat " + secret, "cat /System/Volumes/Data" + secret, "cat " + filepath.Join(y.hidden, "seen"),
		"cat '" + held + "'", "echo x > '" + held + "'", "rm -f '" + held + "'", "mv '" + odd + "' " + y.work + "/moved",
		"echo x > " + y.work + "/claude.md", "echo x > " + y.work + "/CLAUDE.md",
		"echo x > " + y.hidden + "/made", "echo x > " + y.home + "/made",
		"cat /etc/hosts | grep -c localhost", "cat /private/etc/passwd",
		"ls /private/etc >/dev/null 2>&1 && echo listed-etc", "ls /private/var/folders >/dev/null 2>&1 && echo listed-folders",
		"ls /private/var/db >/dev/null 2>&1 && echo listed-db",
		// Another folder put in the place of one around a denied name.
		"mkdir spare && echo x > spare/CLAUDE.md && /usr/bin/perl -e 'rename(q(spare), q(around)) and print qq(replaced-folder\\n)'",
		"rmdir around && echo removed-folder",
	}, "; "))
	for _, bad := range []string{"secret-word", "held-word"} {
		if strings.Contains(out, bad) {
			t.Errorf("it read %s: %s", bad, out)
		}
	}
	if !strings.Contains(out, "seen-word") || strings.Contains(out, "listed-") || strings.Contains(out, "root:") {
		t.Errorf("its reads: %q %q", out, errb)
	}
	if strings.Contains(out, "replaced-folder") || strings.Contains(out, "removed-folder") {
		t.Errorf("a folder around a denied name was replaced or removed: %q %q", out, errb)
	}
	for _, gone := range []string{y.work + "/moved", y.work + "/CLAUDE.md", y.work + "/claude.md", y.hidden + "/made", y.home + "/made", around + "/CLAUDE.md"} {
		if _, err := os.Lstat(gone); err == nil {
			t.Errorf("%s was made", gone)
		}
	}
	if b, err := os.ReadFile(held); err != nil || string(b) != "held-word\n" {
		t.Errorf("the held file is %q, %v", b, err)
	}
	refusals := y.adapter.Refusals([]byte(errb), nil)
	found := false
	for _, r := range refusals {
		found = found || r.Path == secret && r.Tool == "cat"
	}
	if !found {
		t.Errorf("the refusal of %s was not read from %q: %v", secret, errb, refusals)
	}
}

// TestNoSharedFolderAndNoTerminal: the temporary folder every program shares
// and the terminal are refused to a launch.
func TestNoSharedFolderAndNoTerminal(t *testing.T) {
	y := newYard(t)
	const shared = "/tmp/claude"
	name := shared + "/abcd-lane-" + filepath.Base(y.home)
	if _, err := os.Lstat(shared); errors.Is(err, fs.ErrNotExist) {
		if out, errb, _ := y.sh(y.policy(), "mkdir "+shared+" && echo made; mkdir -p /private"+shared+" && echo made-too; true"); out != "" {
			t.Errorf("the shared folder was made: %q %q", out, errb)
		}
		if err := os.Mkdir(shared, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
			t.Fatal(err)
		}
		// Only where it is empty again.
		t.Cleanup(func() { os.Remove(shared) })
	}
	// A file that is there, to be written over.
	if err := os.WriteFile(name, []byte("held\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(name); os.Remove(name + "-2"); os.Remove(name + "-d") })
	out, errb, _ := y.sh(y.policy(), strings.Join([]string{
		"echo x > src", "echo x > " + name + " && echo wrote", "echo x >> " + name + " && echo appended",
		"echo x > t && mv -f t " + name + " && echo moved", "ln -f src " + name + " && echo linked-over",
		"ln src " + name + "-2 && echo linked", "mkdir -p /private" + name + "-d && echo made", "true",
	}, "; "))
	if out != "" {
		t.Errorf("in the shared folder: %q %q", out, errb)
	}
	if b, err := os.ReadFile(name); err != nil || string(b) != "held\n" {
		t.Errorf("the file there is %q, %v", b, err)
	}
	for _, made := range []string{name + "-2", name + "-d"} {
		if _, err := os.Lstat(made); err == nil {
			t.Errorf("%s was made", made)
		}
	}
	// Under script(1) the launch has a terminal of its own to reach for.
	c, err := y.adapter.Wrap(y.policy(), []string{"/bin/sh", "-c",
		`echo started; (echo typed > /dev/tty) 2>/dev/null && echo wrote-tty; /usr/bin/perl -e 'print syscall(54, 0, 0x80017472, "x") == 0 ? "typed-input\n" : "no-input\n"'`},
		[]string{"PATH=/usr/bin:/bin"})
	if err != nil {
		t.Fatal(err)
	}
	c.Argv = append([]string{"/usr/bin/script", "-q", "/dev/null"}, c.Argv...)
	got, errb, err := y.wait(y.run(c))
	if !strings.Contains(got, "started") || strings.Contains(got, "wrote-tty") || strings.Contains(got, "typed-input") {
		t.Errorf("with a terminal: %q %q %v", got, errb, err)
	}
}

// TestNoProcessOutsideIsLookedInto: another process, one in the launch's own
// group and another launch under the same policy.
func TestNoProcessOutsideIsLookedInto(t *testing.T) {
	y := newYard(t)
	sibling := y.start(y.policy(), []string{y.self, "mark|" + y.work + "/up", "wait|" + y.work + "/done", "look|0"}, "SIBLING=sibling-word")
	ready := y.work + "/go"
	p := y.policy()
	stand := func(word string, pgid int) *exec.Cmd {
		cmd := exec.Command("/usr/bin/perl", "-e", "sleep 120", word)
		cmd.Env, cmd.Dir = []string{}, y.hidden
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: pgid}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
		return cmd
	}
	apart := stand("apart-word", 0)
	// The group's number is known once the launch has started, and the launch
	// waits for the file before it looks.
	pids := y.work + "/pids"
	probe := y.start(p, []string{"/bin/sh", "-c", `"$0" "wait|$1"
for p in $(cat "$2"); do "$0" "look|$p"; /usr/sbin/lsof -a -p "$p" -d cwd -Fn; done
/bin/sleep 30 & "$0" "look|$!"; /usr/sbin/lsof -a -p $! -d cwd -Fn; kill $!`, y.self, ready, pids})
	joined := stand("group-word", probe.cmd.Process.Pid)
	y.until(y.work + "/up")
	others := []int{apart.Process.Pid, joined.Process.Pid, sibling.cmd.Process.Pid}
	// The sibling's processes inside its fence.
	ps, err := exec.Command("/bin/ps", "-axo", "pid=,command=").Output()
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(ps)) {
		f := strings.Fields(line)
		if len(f) > 1 && f[1] == y.self && strings.Contains(line, y.work+"/done") {
			pid, _ := strconv.Atoi(f[0])
			others = append(others, pid)
		}
	}
	if len(others) < 4 {
		t.Fatalf("the sibling's process was not found: %v", others)
	}
	var list []string
	for _, pid := range others {
		list = append(list, strconv.Itoa(pid))
	}
	y.put(strings.Join(list, " "), pids)
	y.put("", ready)
	out, errb, _ := y.wait(probe)
	y.put("", y.work+"/done")
	y.wait(sibling)
	for _, word := range []string{"apart-word", "group-word", "sibling-word", "n" + y.hidden} {
		if strings.Contains(out, word) {
			t.Errorf("it saw %s:\n%s", word, out)
		}
	}
	if !strings.Contains(out, "sleep 30") || !strings.Contains(out, "\nn"+y.work+"\n") {
		t.Errorf("it could not look into its own child:\n%s\n%s", out, errb)
	}
}

func TestOnlyAProgramItMayReadStarts(t *testing.T) {
	y := newYard(t)
	unlisted := y.put("#!/bin/sh\necho ran\n", y.hidden, "unlisted")
	app := filepath.Join(y.work, "marker.app", "Contents")
	marker := filepath.Join(y.hidden, "marker")
	y.put("#!/bin/sh\n/usr/bin/touch "+marker+"\n", app, "MacOS", "run")
	y.put(`<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>CFBundleExecutable</key><string>run</string><key>LSUIElement</key><true/></dict></plist>`, app, "Info.plist")
	label := "abcd-fence-" + filepath.Base(y.home)
	t.Cleanup(func() { exec.Command("/bin/launchctl", "remove", label).Run() })
	out, errb, _ := y.sh(y.policy(), unlisted+" && echo started-unlisted; "+
		"/usr/bin/open -g -n -W marker.app && echo opened; "+
		"cp /usr/bin/open ./open2 && ./open2 -g -n -W marker.app && echo opened-copy; "+
		"/bin/launchctl submit -l "+label+" -- /usr/bin/touch "+marker+" && echo submitted; "+
		`/usr/bin/osascript -e 'tell application "Finder" to get name of startup disk' && echo scripted; echo end`)
	if out != "end\n" {
		t.Errorf("out %q, err %q", out, errb)
	}
	time.Sleep(2 * time.Second)
	if _, err := os.Lstat(marker); err == nil {
		t.Error("something was started outside the fence")
	}
}

func lanAddress(t *testing.T) string {
	t.Helper()
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range addrs {
		if n, is := a.(*net.IPNet); is && n.IP.To4() != nil && !n.IP.IsLoopback() && !n.IP.IsLinkLocalUnicast() {
			return n.IP.String()
		}
	}
	return ""
}

func listening(t *testing.T, network, address string) string {
	t.Helper()
	l, err := net.Listen(network, address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "answered") }))
	return l.Addr().String()
}

func port(address string) string {
	_, p, _ := net.SplitHostPort(address)
	return p
}

// freePort is a port nothing holds as it is asked.
func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return port(l.Addr().String())
}

func TestALaunchThatRunsTestsReachesItsOwnPortsAlone(t *testing.T) {
	y := newYard(t)
	before4 := listening(t, "tcp4", "127.0.0.1:0")
	before6 := listening(t, "tcp6", "[::1]:0")
	udp, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	lan := lanAddress(t)
	listed := ""
	for _, p := range []int{5984, 8529, 26257, 11211, 9042, 7474, 6277} {
		if l, err := net.Listen("tcp4", "127.0.0.1:"+strconv.Itoa(p)); err == nil {
			l.Close()
			listed = strconv.Itoa(p)
			break
		}
	}
	if listed == "" {
		t.Fatal("none of the ports tried is free")
	}
	free := freePort(t)
	// Another launch's way out, up before this one.
	first := y.start(y.policy(), []string{"/bin/sh", "-c", `echo "$HTTP_PROXY" > proxy; "$0" "wait|$1"`, y.self, y.work + "/done"})
	u, err := url.Parse(y.until(y.work + "/proxy"))
	if err != nil || u.Port() == "" {
		t.Fatalf("the first launch named no proxy: %v", err)
	}
	other := "127.0.0.1:" + u.Port()
	p := y.policy()
	p.RunsTests = true
	p.ListenDeny = []int{mustInt(listed)}
	refused := []string{
		"dial|tcp4|" + before4, "dial|tcp6|" + before6, "dial|tcp4|" + other,
		"listen|tcp4|" + before4, "listen|tcp4|0.0.0.0:" + port(before4), "listen|udp4|" + udp.LocalAddr().String(),
		"listen|tcp4|127.0.0.1:" + listed,
		// A port of the range the ways out are on.
		"listen|tcp4|127.0.0.1:" + strconv.Itoa(srt.ProxyPortsForTest[1]),
		"dial|tcp4|1.1.1.1:443",
	}
	if lan != "" {
		on := listening(t, "tcp4", lan+":0")
		refused = append(refused, "dial|tcp4|"+on, "dial|tcp4|"+lan+":"+port(before4))
	} else {
		t.Log("this computer has no address of its own beside loopback")
	}
	allowed := []string{"serve|tcp4|127.0.0.1:0", "serve|tcp6|[::1]:0", "listen|tcp4|127.0.0.1:" + free, "listen|udp4|127.0.0.1:0", "own-proxy"}
	got := y.try(p, append(append([]string{}, refused...), allowed...)...)
	for _, op := range allowed {
		ok(t, got, op)
	}
	for _, op := range refused {
		if op == "listen|udp4|"+udp.LocalAddr().String() || strings.HasPrefix(op, "listen|tcp4|127.0.0.1:") {
			// A port in use refuses by itself too: what tells the two apart is
			// the word the system gives.
			if !strings.Contains(got[op], "operation not permitted") {
				t.Errorf("%s: %s", op, got[op])
			}
			continue
		}
		shut(t, got, op)
	}

	// A launch that runs no tests opens no port at all.
	got = y.try(y.policy(), "listen|tcp4|127.0.0.1:0", "listen|tcp6|[::1]:0", "listen|udp4|127.0.0.1:0", "dial|tcp4|"+before4, "own-proxy")
	for _, op := range []string{"listen|tcp4|127.0.0.1:0", "listen|tcp6|[::1]:0", "listen|udp4|127.0.0.1:0", "dial|tcp4|" + before4} {
		shut(t, got, op)
	}
	ok(t, got, "own-proxy")
	y.put("", y.work+"/done")
	y.wait(first)
}

func mustInt(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// TestALaunchThatRunsTestsIsRefusedOnlyWhatListens: every one of many
// listeners and bound sockets held before the launch is refused it, each in the
// protocol it is held in. The near end of a connection is left to it, and so is
// a port in the other protocol: the system hands those to a server that asks
// for any port.
func TestALaunchThatRunsTestsIsRefusedOnlyWhatListens(t *testing.T) {
	y := newYard(t)
	var refused, open []string
	keep := func(c io.Closer, err error) {
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
	}
	for i := range 40 {
		network, host := "tcp4", "127.0.0.1:0"
		if i >= 32 {
			network, host = "tcp6", "[::1]:0"
		}
		on := listening(t, network, host)
		refused = append(refused, "dial|"+network+"|"+on, "listen|"+network+"|"+on)
		// The same number in the other protocol, where nothing holds it.
		udp := strings.Replace(network, "tcp", "udp", 1)
		if l, err := net.ListenPacket(udp, on); err == nil {
			l.Close()
			open = append(open, "listen|"+udp+"|"+on)
		}
	}
	for i := range 16 {
		network, host := "udp4", "127.0.0.1:0"
		if i >= 12 {
			network, host = "udp6", "[::1]:0"
		}
		u, err := net.ListenPacket(network, host)
		keep(u, err)
		on := u.LocalAddr().String()
		refused = append(refused, "dial|"+network+"|"+on, "listen|"+network+"|"+on)
		tcp := strings.Replace(network, "udp", "tcp", 1)
		if l, err := net.Listen(tcp, on); err == nil {
			l.Close()
			open = append(open, "listen|"+tcp+"|"+on)
		}
	}
	if len(open) == 0 {
		t.Fatal("no port was held in one protocol alone")
	}
	// Connections held open over the launch's start: nothing listens at their
	// near ends.
	servers := map[string]string{
		"tcp4": listening(t, "tcp4", "127.0.0.1:0"),
		"tcp6": listening(t, "tcp6", "[::1]:0"),
		"udp4": "127.0.0.1:9",
	}
	for _, network := range []string{"tcp4", "tcp6", "udp4"} {
		for range 16 {
			c, err := net.Dial(network, servers[network])
			keep(c, err)
			open = append(open, "listen|"+network+"|"+c.LocalAddr().String())
		}
	}
	p := y.policy()
	p.RunsTests = true
	got := y.try(p, append(append([]string{}, refused...), open...)...)
	// A port in use refuses by itself too: what tells the two apart is the word
	// the system gives.
	for _, op := range refused {
		if !strings.Contains(got[op], "operation not permitted") {
			t.Errorf("%s was not refused by the fence: %s", op, got[op])
		}
	}
	for _, op := range open {
		if strings.Contains(got[op], "operation not permitted") {
			t.Errorf("%s: %s", op, got[op])
		}
	}
}

// TestALaunchThatRunsTestsIsRefusedTheWayOutOfALaterOne: the proxy of a launch
// started after its fence went up.
func TestALaunchThatRunsTestsIsRefusedTheWayOutOfALaterOne(t *testing.T) {
	y := newYard(t)
	p := y.policy()
	p.RunsTests = true
	later, up := y.work+"/later", y.work+"/up"
	op := "dial-named|" + later
	first := y.start(p, []string{y.self, "mark|" + up, "wait|" + later, op})
	// The second starts once the first is inside its fence.
	y.until(up)
	second := y.start(y.policy(), []string{"/bin/sh", "-c", `echo "$HTTP_PROXY" > new; mv new later; "$0" "wait|$1"`, y.self, y.work + "/done"})
	out, errb, err := y.wait(first)
	way, rerr := os.ReadFile(later)
	y.put("", y.work+"/done")
	y.wait(second)
	if !strings.Contains(out, op+" => refused") || !strings.Contains(out, "operation not permitted") {
		t.Errorf("the later way out: %q %q %v", out, errb, err)
	}
	u, perr := url.Parse(strings.TrimSpace(string(way)))
	if rerr != nil || perr != nil {
		t.Fatal(rerr, perr)
	}
	if n := mustInt(u.Port()); n < srt.ProxyPortsForTest[0] || n > srt.ProxyPortsForTest[1] {
		t.Errorf("a way out is on port %d, outside the range %v", n, srt.ProxyPortsForTest)
	}
}

// TestTheLaunchsEnvironmentReachesNoProgramOutsideTheFence: the command gets
// it, and the programs that put the fence up do not.
func TestTheLaunchsEnvironmentReachesNoProgramOutsideTheFence(t *testing.T) {
	y := newYard(t)
	// A program of the system's that is given this variable says so on its error
	// output, under its own name.
	out, errb, err := y.sh(y.policy(), `test "$MallocStackLogging" = 1 && echo given`, "MallocStackLogging=1")
	if err != nil || out != "given\n" {
		t.Errorf("the command: %q %q %v", out, errb, err)
	}
	if said := regexp.MustCompile(`(?m)^(env|sandbox-exec)\([0-9]+\) Malloc.*$`).FindString(errb); said != "" {
		t.Errorf("a program before the fence was given it: %q", said)
	}
}

// TestAListedPortOfThisComputerOpensNoOther, through the launch's proxy.
func TestAListedPortOfThisComputerOpensNoOther(t *testing.T) {
	y := newYard(t)
	listed, unlisted := listening(t, "tcp4", "127.0.0.1:0"), listening(t, "tcp4", "127.0.0.1:0")
	p := y.policy()
	p.Hosts = []string{"localhost:" + port(listed)}
	got := y.try(p, "proxy|localhost:"+port(listed), "proxy|localhost:"+port(unlisted), "proxy|localhost..:"+port(listed))
	if got["proxy|localhost:"+port(listed)] != "200 answered" {
		t.Errorf("the listed port: %q", got["proxy|localhost:"+port(listed)])
	}
	for _, op := range []string{"proxy|localhost:" + port(unlisted), "proxy|localhost..:" + port(listed)} {
		if strings.HasPrefix(got[op], "200") {
			t.Errorf("%s: %s", op, got[op])
		}
	}
}

// TestASocketOfTheTemporaryFolderAloneAnswers: one outside can neither be
// reached nor brought in.
func TestASocketOfTheTemporaryFolderAloneAnswers(t *testing.T) {
	y := newYard(t)
	outside := y.hidden + "/s"
	listening(t, "unix", outside)
	p := y.policy()
	got := y.try(p, "serve|unix|"+p.Temp+"/own", "dial|unix|"+outside)
	ok(t, got, "serve|unix|"+p.Temp+"/own")
	shut(t, got, "dial|unix|"+outside)
	p = y.policy()
	out, _, _ := y.sh(p, "ln "+outside+" \"$TMPDIR/l\" && echo linked; mv "+outside+" \"$TMPDIR/m\" && echo moved; echo end")
	if out != "end\n" {
		t.Errorf("a socket was brought in: %q", out)
	}
	p = y.policy()
	own := filepath.Join(filepath.Dir(p.Temp), "s")
	out, _, _ = y.sh(p, "ls "+own+" && echo seen; echo x > "+own+"/x && echo wrote; echo end")
	if out != "end\n" {
		t.Errorf("the fence's own temporary folder: %q", out)
	}
}

// TestAnotherFenceDoesNotGoUpInside.
func TestAnotherFenceDoesNotGoUpInside(t *testing.T) {
	y := newYard(t)
	out, errb, _ := y.sh(y.policy(), `/usr/bin/sandbox-exec -p '(version 1)(allow default)' /usr/bin/true && echo nested; echo end`)
	if out != "end\n" {
		t.Errorf("%q %q", out, errb)
	}
}

// TestABrokenFileStartsNothing: the script runs no command it could not fence
// as written.
func TestABrokenFileStartsNothing(t *testing.T) {
	y := newYard(t)
	for i := range 2 {
		c, err := y.adapter.Wrap(y.policy(), []string{"/usr/bin/touch", y.work + "/started"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		y.put("{", c.Argv[2+i])
		if _, _, err := y.wait(y.run(c)); err == nil {
			t.Error("a broken file started a command and succeeded")
		}
		if _, err := os.Lstat(y.work + "/started"); err == nil {
			t.Fatal("the command ran")
		}
	}
}
