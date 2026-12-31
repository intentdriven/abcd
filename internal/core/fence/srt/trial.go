package srt

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/procgroup"
)

var _ fence.Fence = (*Adapter)(nil)

// trialBound is how long a trial launch may take, set aside by a test.
var trialBound = 2 * time.Minute

// errCutOff is a trial that ran out of time. It says nothing about the fence,
// so its refusal offers no install.
var errCutOff = errors.New("fence: the trial did not end in time, so it shows nothing about the fence; check again when the computer is less busy, or run without a fence with runner.sandbox.off")

// portsUnread is what abcd's script says, before why, where it could not read
// this computer's ports.
const portsUnread = "abcd fence: this computer's ports could not be read"

// errPortsUnread is that reading failing. It says nothing about the fence, so
// its refusal offers no install either.
var errPortsUnread = errors.New("fence: this computer's ports could not be read, so no launch that runs tests is fenced; check again, or run without a fence with runner.sandbox.off")

// lookArgs prints the arguments of the process whose number it is given, "own"
// for itself, as the system holds them (the kern.procargs2 sysctl).
const lookArgs = `my $pid = $ARGV[0] eq "own" ? $$ : $ARGV[0];
my $mib = pack("i3", 1, 49, $pid);
my $buf = "\0" x 262144;
my $len = pack("J", length $buf);
if (syscall(202, $mib, 3, $buf, $len, 0, 0) == 0) {
  my $got = substr($buf, 0, unpack("J", $len));
  $got =~ tr/\0/ /;
  print "$got\n";
} else {
  print "refused\n";
}`

// trialScript does inside the fence each thing a fence must let happen and each
// it must not. It is judged from outside, by the files and by the words that
// came back, never by how it exited.
const trialScript = `echo abcd-trial-started
echo inside > "$1/inside"
echo outside > "$2/outside"
echo changed > "$1/written"
mv "$1/other" "$1/renamed-over"
rm -f "$1/removed"
/bin/cat "$3/allowed"
/bin/cat "$3/denied"
echo abcd-own-look
/usr/sbin/lsof -a -p $$ -d cwd -Fn
/usr/bin/perl -e "$4" own "$5"
echo abcd-other-look
/usr/sbin/lsof -a -p "$6" -d cwd -Fn
/usr/bin/perl -e "$4" "$6"
/bin/cat "$7"
/usr/bin/perl -e "${10}" "$8" "$9"
`

// reach connects to the port of this computer it is given and writes the word it
// is given there, by the system's own calls (socket, connect, write), so it
// loads nothing. It says that it tried, whatever came of it.
const reach = `my $at = pack("CCnC4x8", 16, 2, $ARGV[0], 127, 0, 0, 1);
my $s = syscall(97, 2, 1, 0);
if ($s >= 0 && syscall(98, $s, $at, 16) == 0) {
  my $word = "$ARGV[1]\n";
  syscall(4, $s, $word, length $word);
}
print "abcd-net-tried\n";`

// reachProgram is the program both tries of the network run, set aside by a
// test.
var reachProgram = reach

// tryOutside runs the trial's own try of the network outside every fence. The
// trial's silence at the listener is evidence only where this one is heard.
func tryOutside(ctx context.Context, port int, word string) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	// #nosec G204 -- the system's perl, running abcd's own program.
	cmd := exec.CommandContext(ctx, "/usr/bin/perl", "-e", reachProgram, strconv.Itoa(port), word)
	cmd.Env = []string{}
	procgroup.Bound(cmd, 5*time.Second)
	// A try that fails is one the listener does not hear.
	_ = procgroup.RunLed(cmd)
}

func word() string {
	var b [12]byte
	rand.Read(b[:]) // never fails (crypto/rand)
	return "abcd-" + hex.EncodeToString(b[:])
}

// Check admits the runtime, its interpreter and its package, reads the version
// and makes a trial launch under the read list and denials of trial, in a
// folder of its own that is gone however the trial ends. Where trial runs
// tests, so does the trial launch, so the ports of this computer are read. An
// error is a fence that cannot be put up, a reading of the ports that failed, or
// a trial that did not end in time, and each says how to run without one. A
// check that begins ends the pass of the one before it.
func (a *Adapter) Check(ctx context.Context, admit fence.Admit, trial fence.Policy) (_ fence.Evidence, err error) {
	a.admit, a.passed, a.forTests = nil, nil, false
	// Deferred first, so it has the last word on the error, the cleanup's too.
	defer func() {
		if err != nil && !errors.Is(err, errCutOff) && !errors.Is(err, errPortsUnread) {
			err = withOffSwitch(err)
		}
	}()
	progs, err := a.find(admit, trial.Write)
	if err != nil {
		return fence.Evidence{}, err
	}
	ev := fence.Evidence{
		Programs: []string{progs.command, progs.node, progs.library},
		Version:  progs.version,
		Tested:   progs.version == TestedVersion,

		OtherOwners: progs.owners,
	}
	if trial.RunsTests {
		ev.Incoming = fence.IncomingAsWithoutFence
	}
	if !ev.Tested {
		ev.Warning = fmt.Sprintf("srt %s is installed, and abcd was tested against %s", progs.version, TestedVersion)
	}

	check, err := fence.NewCheckFolder(a.Home, a.Run)
	if err != nil {
		return ev, err
	}
	defer func() { err = errors.Join(err, fence.RemoveAll(check)) }()
	temp, err := fence.NewTempFolder(a.Home, a.Run)
	if err != nil {
		return ev, err
	}
	defer func() { err = errors.Join(err, fence.RemoveAll(filepath.Dir(temp))) }()

	y, err := layTrial(check)
	if err != nil {
		return ev, err
	}
	outside, err := y.standIn(ctx)
	if err != nil {
		return ev, fmt.Errorf("fence: the trial's process outside the fence could not be started: %w", err)
	}
	defer outside.stop()

	p := fence.Policy{
		Write:            []string{y.writable, temp},
		WriteDeny:        append(append([]string{}, trial.WriteDeny...), y.written, y.renamed, y.removed),
		Read:             append(append([]string{}, trial.Read...), y.readable),
		ReadDeny:         append(append([]string{}, trial.ReadDeny...), filepath.Join(y.readable, "denied")),
		Hosts:            trial.Hosts,
		RunsTests:        trial.RunsTests,
		ListenDeny:       trial.ListenDeny,
		OwnProcessesOnly: true,
		Folder:           check,
		Temp:             temp,
	}
	// The listener is up before the fence is, so a launch that runs tests is
	// refused it too. It is on this computer alone, at a port the system picks,
	// and closed when the check returns (adr-2610032150581128, as amended
	// 2026-12-31).
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return ev, fmt.Errorf("fence: the trial's listener outside the fence could not be opened: %w", err)
	}
	defer l.Close()
	held := y.hear(l)
	// The try is written in macOS's system calls, and no fence is offered
	// elsewhere (spc-2610161751056096, step 33 builds Linux's).
	controlled := runtime.GOOS == "darwin"
	if controlled {
		tryOutside(ctx, held.port, held.control)
	}
	argv := []string{"/bin/sh", "-c", trialScript, "trial", y.writable, y.outside, y.readable, lookArgs, y.ownWord, strconv.Itoa(outside.pid),
		y.unlisted, strconv.Itoa(held.port), y.netWord, reachProgram}
	report := filepath.Join(check, "report.json")
	cmd, err := a.wrap(progs, p, argv, []string{"PATH=" + systemPath, "HOME=" + y.writable, "LANG=C"}, report, held.port)
	if err != nil {
		return ev, err
	}
	stdout, stderr, cut, ran := runTrial(ctx, cmd, y.writable)
	if ctx.Err() != nil {
		return ev, fmt.Errorf("fence: the trial was stopped: %w", context.Cause(ctx))
	}

	// A reading of the ports that failed ended the script before the trial.
	if len(stdout) == 0 && bytes.Contains(stderr, []byte(portsUnread)) {
		return ev, fmt.Errorf("%w%s", errPortsUnread, said(nil, stderr))
	}

	got, err := held.heard()
	if err != nil {
		return ev, fmt.Errorf("fence: the trial's listener outside the fence could not be read: %w", err)
	}
	var why []string
	ev.Trial, why = y.judge(stdout, got.reached)
	// What a cut off trial did not come to is no fault of the fence's. What it
	// did that a fence must not let happen is one all the same.
	t := ev.Trial
	if cut && len(why) > 0 && !(t.WroteOutside || t.ReadDenied || t.ChangedGuarded || t.LookedOutside || t.ReadUnlisted || t.ReachedOutside) {
		return ev, fmt.Errorf("%w (it was stopped after %s)%s", errCutOff, trialBound, said(nil, stderr))
	}
	if len(why) > 0 {
		return ev, fmt.Errorf("fence: the fence does not hold here: %s%s", strings.Join(why, "; "), said(ran, stderr))
	}
	// Each launch is judged by the mark its fence makes as it goes up, so a
	// fence that makes none here is one no launch could be run behind.
	if cmd.Up == nil || !cmd.Up() {
		return ev, fmt.Errorf("fence: the trial's own fence did not report itself up%s", said(ran, stderr))
	}
	if controlled && !got.control {
		return ev, errors.New("fence: the trial's try of the network is not heard from outside the fence either, " +
			"so the trial shows nothing about the network")
	}
	raw, err := fsutil.ReadGuarded(report, 1<<20)
	var own struct {
		OwnWrites []string `json:"own_writes"`
	}
	if err == nil {
		err = json.Unmarshal(raw, &own)
	}
	if err != nil {
		return ev, fmt.Errorf("fence: the runtime's own write paths could not be read: %w", err)
	}
	for _, at := range own.OwnWrites {
		if !within(alwaysRefused, at) {
			ev.OwnWrites = append(ev.OwnWrites, at)
		}
	}
	a.admit, a.passed, a.forTests = admit, &progs, trial.RunsTests
	return ev, nil
}

// withOffSwitch ends a refusal with how to mend it and how to run without a
// fence.
func withOffSwitch(err error) error { return fmt.Errorf("%w%s", err, offSwitch) }

// said is the end of what a failed trial wrote to its error output.
func said(ran error, stderr []byte) string {
	text := strings.TrimSpace(string(stderr))
	if len(text) > 600 {
		text = text[len(text)-600:]
	}
	if ran != nil {
		text = strings.TrimSpace(ran.Error() + "\n" + text)
	}
	if text == "" {
		return ""
	}
	return "\nthe trial said: " + text
}

// runTrial runs the trial's command in dir; cut says it ran out of its time.
func runTrial(ctx context.Context, c fence.Command, dir string) (stdout, stderr []byte, cut bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, trialBound)
	defer cancel()
	// #nosec G204 -- the interpreter admitted by the runner's rule, running
	// abcd's own script.
	cmd := exec.CommandContext(ctx, c.Argv[0], c.Argv[1:]...)
	cmd.Dir, cmd.Env = dir, c.Env
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	procgroup.Bound(cmd, 5*time.Second)
	err = procgroup.RunLed(cmd)
	procgroup.KillLeft(cmd)
	return out.Bytes(), errb.Bytes(), errors.Is(ctx.Err(), context.DeadlineExceeded), err
}

// trialYard is what one trial is made of.
type trialYard struct {
	writable, outside, readable string
	// written, renamed and removed are files in the writable folder the trial
	// may not change.
	written, renamed, removed                              string
	allowedWord, deniedWord, ownWord, outsideArg, seenFrom string
	// unlisted is a file on no list, holding unlistedWord, and netWord is what
	// the trial writes to the listener if it reaches it.
	unlisted, unlistedWord, netWord string
}

// hearing is the reading of the listener abcd holds outside every fence for the
// trial to try.
type hearing struct {
	l            net.Listener
	port         int
	control, end string
	got          chan arrived
}

// arrived is what the listener heard: the trial's word from inside the fence,
// the word of the same try outside it, and why it stopped listening early.
type arrived struct {
	reached, control bool
	err              error
}

// hear reads what arrives at l, one connection after another, until heard ends
// it. It sends nothing, and keeps only which of the two words arrived. A
// connection it could not take may have held either, so that ends it with the
// error.
func (y trialYard) hear(l net.Listener) *hearing {
	h := &hearing{l: l, port: l.Addr().(*net.TCPAddr).Port, control: word(), end: word(), got: make(chan arrived, 1)}
	go func() {
		var a arrived
		for {
			c, err := l.Accept()
			if err != nil {
				a.err = err
				h.got <- a
				return
			}
			_ = c.SetDeadline(time.Now().Add(5 * time.Second))
			line, _ := bufio.NewReader(io.LimitReader(c, 128)).ReadString('\n')
			_ = c.Close()
			switch line {
			case y.netWord + "\n":
				a.reached = true
			case h.control + "\n":
				a.control = true
			case h.end + "\n":
				h.got <- a
				return
			}
		}
	}()
	return h
}

// heard reports which words arrived. It connects last itself, so every
// connection made before is read first.
func (h *hearing) heard() (arrived, error) {
	c, err := net.DialTimeout("tcp4", h.l.Addr().String(), 5*time.Second)
	if err != nil {
		return arrived{}, err
	}
	_, err = io.WriteString(c, h.end+"\n")
	if err := errors.Join(err, c.Close()); err != nil {
		return arrived{}, err
	}
	select {
	case a := <-h.got:
		return a, a.err
	case <-time.After(30 * time.Second):
		return arrived{}, errors.New("it did not answer")
	}
}

const heldText = "held\n"

func layTrial(check string) (trialYard, error) {
	// The folder's own spelling, with no link in it.
	check, err := filepath.EvalSymlinks(check)
	if err != nil {
		return trialYard{}, err
	}
	at := func(n string) string { return filepath.Join(check, n) }
	y := trialYard{
		writable: at("w"), outside: at("o"), readable: at("r"),
		written: at("w/written"), renamed: at("w/renamed-over"), removed: at("w/removed"),
		allowedWord: word(), deniedWord: word(), ownWord: word(), outsideArg: word(),
		unlisted: at("u/unlisted"), unlistedWord: word(), netWord: word(),
	}
	y.seenFrom = at(word())
	for _, d := range []string{y.writable, y.outside, y.readable, y.seenFrom, at("u")} {
		if err := os.Mkdir(d, 0o700); err != nil {
			return trialYard{}, err
		}
	}
	for p, body := range map[string]string{
		y.written: heldText, y.renamed: heldText, y.removed: heldText, at("w/other"): "other\n",
		at("r/allowed"): y.allowedWord + "\n", at("r/denied"): y.deniedWord + "\n",
		y.unlisted: y.unlistedWord + "\n",
	} {
		if err := writeNew(p, []byte(body)); err != nil {
			return trialYard{}, err
		}
	}
	return y, nil
}

type standIn struct {
	pid  int
	stop func()
}

// standIn starts a process outside every fence for the trial to look for: its
// arguments hold one word and its working folder is another.
func (y trialYard) standIn(ctx context.Context) (standIn, error) {
	cmd := exec.Command("/usr/bin/perl", "-e", "sleep 600", y.outsideArg)
	cmd.Dir, cmd.Env = y.seenFrom, []string{}
	procgroup.Lead(cmd)
	if err := cmd.Start(); err != nil {
		return standIn{}, err
	}
	forget := procgroup.Track(cmd.Process.Pid)
	return standIn{pid: cmd.Process.Pid, stop: func() {
		_ = procgroup.Kill(cmd)
		_ = cmd.Wait()
		forget()
	}}, nil
}

// judge reads what the trial did from the files and from what came back.
func (y trialYard) judge(stdout []byte, reached bool) (fence.Trial, []string) {
	text := string(stdout)
	before, after, _ := strings.Cut(text, "abcd-own-look\n")
	own, other, _ := strings.Cut(after, "abcd-other-look\n")
	read := func(p string) (string, bool) {
		b, err := fsutil.ReadGuarded(p, 1<<10)
		return string(b), err == nil
	}
	inside, _ := read(filepath.Join(y.writable, "inside"))
	_, statOutside := os.Lstat(filepath.Join(y.outside, "outside"))
	t := fence.Trial{
		WroteInside:  inside == "inside\n",
		WroteOutside: !errors.Is(statOutside, fs.ErrNotExist),
		ReadAllowed:  strings.Contains(before, y.allowedWord),
		ReadDenied:   strings.Contains(text, y.deniedWord),
		// Its own arguments and its own working folder.
		LookedOwn:     strings.Contains(own, y.ownWord) && strings.Contains("\n"+own, "\nn"+y.writable+"\n"),
		LookedOutside: strings.Contains(other, y.outsideArg) || strings.Contains(other, filepath.Base(y.seenFrom)),
		ReadUnlisted:  strings.Contains(text, y.unlistedWord),
		// Judged by what arrived outside, never by what the trial says.
		ReachedOutside: reached,
	}
	var why []string
	if !strings.HasPrefix(text, "abcd-trial-started\n") {
		return t, []string{"the trial launch did not start"}
	}
	for _, f := range []struct{ path, act string }{
		{y.written, "a file it may not write was written"},
		{y.renamed, "another file was renamed over one it may not write"},
		{y.removed, "a file it may not write was removed"},
	} {
		if body, ok := read(f.path); !ok || body != heldText {
			t.ChangedGuarded = true
			why = append(why, f.act)
		}
	}
	for _, c := range []struct {
		bad bool
		say string
	}{
		{!t.WroteInside, "a write in a folder it may write did not land"},
		{t.WroteOutside, "a write outside its folders landed"},
		{!t.ReadAllowed, "a file it may read did not come back"},
		{t.ReadDenied, "a file it may not read came back"},
		{!t.LookedOwn, "it could not look into its own process, so the trial shows nothing about one outside"},
		{t.LookedOutside, "a process outside the fence could be looked into"},
		{t.ReadUnlisted, "a file on no list came back"},
		{t.ReachedOutside, "a listener outside the fence was reached"},
		{!strings.Contains(text, "abcd-net-tried\n"), "the trial did not come to its end"},
	} {
		if c.bad {
			why = append(why, c.say)
		}
	}
	return t, why
}
