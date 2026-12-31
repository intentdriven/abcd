package implement

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// A probe that fails for a reason other than a refused write is not told as a
// fence: the waiter goes on to its ordinary checks.
func TestAFailedProbeThatIsNoFenceWaitsOn(t *testing.T) {
	home := t.TempDir()
	// A folder with something in it where the probe file goes.
	in := filepath.Join(abcdhome.Path(home), fmt.Sprintf(".load-probe-%d", 90), "kept")
	if err := os.MkdirAll(in, 0o700); err != nil {
		t.Fatal(err)
	}
	res, err := WaitLoad(waitReq(home, 90, &fakeClock{now: waitT0}, poll{load: 1}))
	if err != nil || res.Status != WaitOpen {
		t.Fatalf("%+v, %v", res, err)
	}
}

func TestFencedIsARefusedWriteAlone(t *testing.T) {
	for err, want := range map[error]bool{
		&fs.PathError{Op: "open", Path: "p", Err: syscall.EACCES}: true,
		&fs.PathError{Op: "open", Path: "p", Err: syscall.EPERM}:  true,
		&fs.PathError{Op: "open", Path: "p", Err: syscall.EROFS}:  true,
		&fs.PathError{Op: "open", Path: "p", Err: syscall.ENOSPC}: false,
		errors.New("other"): false,
	} {
		if got := fenced(err); got != want {
			t.Errorf("%v: %v", err, got)
		}
	}
	if fenced(nil) {
		t.Error("no error reads as a fence")
	}
}
