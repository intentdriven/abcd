//go:build darwin || linux

package term

import (
	"os"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/intentdriven/abcd/internal/term/ptytest"
)

// inputPending is how many bytes fd's terminal holds unread: FIONREAD
// (_IOR('f', 127, int)) on macOS, TIOCINQ on Linux.
func inputPending(fd int) (int, error) {
	req := uintptr(0x541b)
	if runtime.GOOS == "darwin" {
		req = 0x4004667f
	}
	var n int32
	err := termIoctl(fd, req, unsafe.Pointer(&n))
	return int(n), err
}

// FlushInput discards what the terminal holds unread, so a key typed before a
// question appeared is never read as its answer; what is typed after it is
// read as ever.
func TestFlushInputDiscardsWhatWasTypedAhead(t *testing.T) {
	p := ptytest.Open(t, 80, 24)
	if _, err := p.Master.Write([]byte("y\n")); err != nil {
		t.Fatal(err)
	}
	pending := func() int {
		var n int
		if err := withFd(p.Terminal, func(fd int) error {
			var err error
			n, err = inputPending(fd)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for end := time.Now().Add(5 * time.Second); pending() == 0; {
		if time.Now().After(end) {
			t.Fatal("the typed-ahead line never reached the terminal")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := FlushInput(p.Terminal); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if n := pending(); n != 0 {
		t.Fatalf("after the flush the terminal still holds %d bytes", n)
	}
	if _, err := p.Master.Write([]byte("n\n")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 16)
	n, err := p.Terminal.Read(buf)
	if err != nil || string(buf[:n]) != "n\n" {
		t.Fatalf("the read after the flush got %q (%v), want the line typed after it", buf[:n], err)
	}
}

// FlushInput refuses a descriptor that is not a terminal, and no file.
func TestFlushInputRefusesOffATerminal(t *testing.T) {
	if FlushInput(nil) == nil {
		t.Error("a flush of no file was granted")
	}
}

// DiscardInput drops what the terminal holds unread, as FlushInput does, and
// leaves alone what FlushInput refuses: no file and a descriptor that is not
// a terminal answer nil.
func TestDiscardInputDropsTypeAheadAndLeavesANonTerminalAlone(t *testing.T) {
	p := ptytest.Open(t, 80, 24)
	if _, err := p.Master.Write([]byte("y\n")); err != nil {
		t.Fatal(err)
	}
	pending := func() int {
		var n int
		if err := withFd(p.Terminal, func(fd int) error {
			var err error
			n, err = inputPending(fd)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for end := time.Now().Add(5 * time.Second); pending() == 0; {
		if time.Now().After(end) {
			t.Fatal("the typed-ahead line never reached the terminal")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := DiscardInput(p.Terminal); err != nil {
		t.Fatalf("discard: %v", err)
	}
	if n := pending(); n != 0 {
		t.Fatalf("after the discard the terminal still holds %d bytes", n)
	}

	if err := DiscardInput(nil); err != nil {
		t.Errorf("a discard of no file: %v, want nil", err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if err := DiscardInput(r); err != nil {
		t.Errorf("a discard of a pipe: %v, want nil", err)
	}
}
