//go:build unix

package gittest

import (
	"os"
	"syscall"
	"testing"
	"time"
)

// answerAgain is how long AnswerPipeAfter waits between two answers.
const answerAgain = 10 * time.Millisecond

// AnswerPipeAfter ends, from d on, the wait of a git still reading pipe, a
// named pipe a fixture put where git reads its configuration: it opens the pipe
// for writing, without blocking, and closes it, so a reader waiting there reads
// an empty file and goes on. A wait that was stopped, as it should be, leaves
// no reader, and the open finds none. It turns a git that would wait forever
// into one that waits d, the finite alternative a test judges a stopped call
// against (testtiming.CutShort, iss-2612022218392055), rather than a constant
// a slow runner's process start can pass.
//
// It answers again until the test ends, because a reader that reaches its read
// after a single answer would wait for good (iss-2612161015537268).
func AnswerPipeAfter(t *testing.T, pipe string, d time.Duration) {
	t.Helper()
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for wait := d; ; wait = answerAgain {
			select {
			case <-stop:
				return
			case <-time.After(wait):
			}
			if f, err := os.OpenFile(pipe, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
				_ = f.Close()
			}
		}
	}()
	t.Cleanup(func() {
		close(stop)
		<-stopped
	})
}
