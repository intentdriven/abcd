package drivescreen

import (
	"bytes"
	"strings"
	"testing"
)

// Once the restoring exit path has shown the cursor (ShowCursor, on a kill or
// a panic), a frame the board's spinner draws after it never hides it again:
// the process may exit at any moment after, and the shell must get its
// cursor.
func TestAFrameAfterTheExitShowedTheCursorNeverHidesIt(t *testing.T) {
	f := liveFrame(60, 12)
	var out bytes.Buffer
	live := NewLive(&out)
	if err := live.Draw(f, nil, testRegion(f, 4)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), hideCursor) {
		t.Fatal("the board's first frame did not hide the cursor")
	}
	live.ShowCursor()
	out.Reset()
	if err := live.Draw(f, nil, testRegion(f, 3)); err != nil {
		t.Fatal(err)
	}
	if out.Len() == 0 {
		t.Fatal("the spinner's frame wrote nothing")
	}
	if strings.Contains(out.String(), hideCursor) {
		t.Fatalf("a frame after the exit showed the cursor hid it again: %q", out.String())
	}
}
