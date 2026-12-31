package runner

import (
	"errors"
	"strings"
	"testing"
)

// TestOneFolderLeftIsSaidOnce: the launch's clean-up and the interview's both
// come on a folder that stays, and the person is told of it once.
func TestOneFolderLeftIsSaidOnce(t *testing.T) {
	var said []string
	cfg := (&Config{}).Telling(func(line string) { said = append(said, line) })
	stays := errors.New("/f/checks/a/x was not removed: busy")
	cfg.Left(stays)
	cfg.Left(errors.Join(errors.New("/f/t/b/y was not removed: busy"), stays))
	cfg.Left(stays)
	if len(said) != 2 || !strings.Contains(said[0], "/f/checks/a/x") || !strings.Contains(said[1], "/f/t/b/y") {
		t.Errorf("said %q", said)
	}
}

// TestAFolderLeftIsSaidInOneLine: each folder that stays is one line, whatever
// its name holds.
func TestAFolderLeftIsSaidInOneLine(t *testing.T) {
	var said []string
	cfg := (&Config{}).Telling(func(line string) { said = append(said, line) })
	cfg.Left(errors.Join(errors.New("/f/t/a\nb was not removed: busy"),
		errors.Join(errors.New("/f/t/c was not removed: busy"), errors.New("/f/t/d was not removed: busy"))))
	if len(said) != 3 || !strings.Contains(said[0], "b was not removed") || strings.ContainsRune(said[0], '\n') {
		t.Errorf("said %q", said)
	}
}
