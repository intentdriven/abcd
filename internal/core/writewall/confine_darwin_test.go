package writewall

// What a confined command cannot reach that is not a file of anyone's: a
// terminal, and another process's arguments and environment. Both are made by
// the test itself, the terminal as a new pair and the process as a copy of the
// test with a made-up value. No terminal and no process of the account's is
// looked at.

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// confinedScript runs script with /bin/sh under a confinement to a new folder.
func confinedScript(t *testing.T, wall Confiner, script string) (string, error) {
	t.Helper()
	folder := standIn(t)
	c := Confinement{Folder: folder, Reads: SystemReads(), Programs: SystemPrograms(), Homes: []string{accountHome(t)}}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	argv, err := wall.Confine(ctx, c, []string{"/bin/sh", "-c", script})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = folder
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + folder, "TMPDIR=" + folder}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// newTerminal makes a terminal of the test's own and returns the name of the
// end a program opens.
func newTerminal(t *testing.T) string {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = master.Close() })
	ioctl := func(request, argument uintptr) {
		if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), request, argument); errno != 0 {
			t.Fatal(errno)
		}
	}
	var name [128]byte
	ioctl(syscall.TIOCPTYGRANT, 0)
	ioctl(syscall.TIOCPTYUNLK, 0)
	ioctl(syscall.TIOCPTYGNAME, uintptr(unsafe.Pointer(&name[0])))
	end, _, _ := bytes.Cut(name[:], []byte{0})
	return string(end)
}

func TestRealWallRefusesATerminal(t *testing.T) {
	wall := confined(t)
	terminal := newTerminal(t)
	// The control: unconfined, the terminal opens.
	open, err := os.OpenFile(terminal, os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_ = open.Close()
	for _, script := range []string{`: < ` + terminal, `: > ` + terminal, `: < /dev/tty`} {
		out, err := confinedScript(t, wall, script)
		if err == nil || !strings.Contains(out, "Operation not permitted") {
			t.Errorf("%s: err = %v, output %q, want it refused as not permitted", script, err, out)
		}
	}
}

// TestSleeperForTheConfinement is no test: it is the other process of the one
// below, started as a copy of this binary.
func TestSleeperForTheConfinement(t *testing.T) {
	if os.Getenv("ABCD_TEST_SLEEPER") == "" {
		t.Skip("run as the other process of the confinement's test")
	}
	fmt.Println("up")
	time.Sleep(30 * time.Second)
}

func TestRealWallKeepsAnotherProcessToItself(t *testing.T) {
	wall := confined(t)
	const value = "made-up-value-of-the-test"
	other := exec.Command(os.Args[0], "-test.run=^TestSleeperForTheConfinement$")
	other.Env = []string{"ABCD_TEST_SLEEPER=1", "ABCD_TEST_VALUE=" + value}
	up, err := other.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = other.Process.Kill()
		_ = other.Wait()
	})
	if line, err := bufio.NewReader(up).ReadString('\n'); err != nil || line != "up\n" {
		t.Fatalf("the other process did not start: %q, %v", line, err)
	}
	pid := strconv.Itoa(other.Process.Pid)
	// The system call that hands a process's arguments and environment out.
	ask := `/usr/bin/perl -e '$m=pack("iii",1,49,$ARGV[0]); $l=pack("Q",65536); $b="\0"x65536; ` +
		`syscall(202,$m,3,$b,$l,0,0); print index($b,"` + value + `")>=0 ? "seen" : "not seen"' ` + pid
	// The control: unconfined, the value is there to be read.
	if out, err := exec.Command("/bin/sh", "-c", ask).CombinedOutput(); err != nil || string(out) != "seen" {
		t.Fatalf("unconfined: %q, %v, want the value seen", out, err)
	}
	for _, script := range []string{ask, `/bin/ps -wwE -p ` + pid, `/usr/bin/pgrep -lf TestSleeperForTheConfinement`} {
		out, err := confinedScript(t, wall, script)
		if err == nil || !strings.Contains(out, "Operation not permitted") {
			t.Errorf("%s: err = %v, output %q, want its program refused", script, err, out)
		}
		if strings.Contains(out, value) || strings.Contains(out, "seen") {
			t.Errorf("%s: it got at the other process: %q", script, out)
		}
	}
}
