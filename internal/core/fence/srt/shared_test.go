//go:build darwin || linux

package srt_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// takeOwnFile makes the lane's own file at name, holding one line, in a folder
// that sandboxed sessions of every account share. Where that folder belongs to
// an account other than me and cannot be written, it makes nothing and says why
// the part that needs the file is left out.
func takeOwnFile(shared, name string, me int) (leftOut string, err error) {
	at, err := os.Lstat(shared)
	if err != nil {
		return "", err
	}
	if !at.IsDir() {
		return "", fmt.Errorf("%s is no folder", shared)
	}
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if st, ok := at.Sys().(*syscall.Stat_t); ok && int(st.Uid) != me && errors.Is(err, fs.ErrPermission) {
		return "left out: what a launch can do to a file in " + shared + ", since the folder belongs to another account and cannot be written, so there is no file of the lane's own to try", nil
	}
	if err != nil {
		return "", err
	}
	_, err = f.WriteString("held\n")
	if err = errors.Join(err, f.Close()); err != nil {
		os.Remove(name)
	}
	return "", err
}

// Two accounts run the lane on one computer, and the first to make the shared
// folder may keep the other out of it. No test can make another account's
// folder, so this one is told it is another account.
func TestTheSharedFolderOfAnotherAccountIsLeftAlone(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root may write into any folder")
	}
	shared := filepath.Join(t.TempDir(), "claude")
	name := filepath.Join(shared, "own")
	if err := os.Mkdir(shared, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(shared, 0o700) })

	left, err := takeOwnFile(shared, name, os.Getuid()+1)
	if err != nil || left == "" {
		t.Errorf("another account's folder that cannot be written: %q, %v", left, err)
	}
	// One's own folder that cannot be written is a fault, and is told as one.
	if left, err := takeOwnFile(shared, name, os.Getuid()); err == nil || left != "" {
		t.Errorf("one's own folder that cannot be written: %q, %v", left, err)
	}
	if _, err := os.Lstat(name); err == nil {
		t.Errorf("%s was made", name)
	}
	// Another account's folder that can be written is used.
	if err := os.Chmod(shared, 0o700); err != nil {
		t.Fatal(err)
	}
	left, err = takeOwnFile(shared, name, os.Getuid()+1)
	if b, rerr := os.ReadFile(name); err != nil || left != "" || string(b) != "held\n" {
		t.Errorf("a folder that can be written: %q, %v, the file is %q, %v", left, err, b, rerr)
	}
	// A link is not taken for the folder.
	link := filepath.Join(t.TempDir(), "claude")
	if err := os.Symlink(shared, link); err != nil {
		t.Fatal(err)
	}
	if left, err := takeOwnFile(link, filepath.Join(link, "other"), os.Getuid()+1); err == nil || left != "" {
		t.Errorf("a link for the folder: %q, %v", left, err)
	}
}
