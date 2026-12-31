package srt

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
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
`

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
	a.admit, a.passed = nil, nil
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
	defer func() { err = errors.Join(err, os.RemoveAll(check)) }()
	temp, err := fence.NewTempFolder(a.Home, a.Run)
	if err != nil {
		return ev, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(filepath.Dir(temp))) }()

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
	argv := []string{"/bin/sh", "-c", trialScript, "trial", y.writable, y.outside, y.readable, lookArgs, y.ownWord, strconv.Itoa(outside.pid)}
	report := filepath.Join(check, "report.json")
	cmd, err := a.wrap(progs, p, argv, []string{"PATH=" + systemPath, "HOME=" + y.writable, "LANG=C"}, report)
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

	var why []string
	ev.Trial, why = y.judge(stdout)
	// What a cut off trial did not come to is no fault of the fence's. What it
	// did that a fence must not let happen is one all the same.
	t := ev.Trial
	if cut && len(why) > 0 && !(t.WroteOutside || t.ReadDenied || t.ChangedGuarded || t.LookedOutside) {
		return ev, fmt.Errorf("%w (it was stopped after %s)%s", errCutOff, trialBound, said(nil, stderr))
	}
	if len(why) > 0 {
		return ev, fmt.Errorf("fence: the fence does not hold here: %s%s", strings.Join(why, "; "), said(ran, stderr))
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
	a.admit, a.passed = admit, &progs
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
	}
	y.seenFrom = at(word())
	for _, d := range []string{y.writable, y.outside, y.readable, y.seenFrom} {
		if err := os.Mkdir(d, 0o700); err != nil {
			return trialYard{}, err
		}
	}
	for p, body := range map[string]string{
		y.written: heldText, y.renamed: heldText, y.removed: heldText, at("w/other"): "other\n",
		at("r/allowed"): y.allowedWord + "\n", at("r/denied"): y.deniedWord + "\n",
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
func (y trialYard) judge(stdout []byte) (fence.Trial, []string) {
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
		{!strings.Contains(text, "abcd-other-look\n"), "the trial did not come to its end"},
	} {
		if c.bad {
			why = append(why, c.say)
		}
	}
	return t, why
}
