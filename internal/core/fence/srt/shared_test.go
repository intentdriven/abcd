//go:build darwin || linux

package srt_test

import (
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// sharedLine is what the lane's own file in the shared folder holds.
const sharedLine = "held\n"

// takeOwnFile makes the lane's own file at name, in the folder that sandboxed
// sessions share, and hands it back open. It does so only where this account,
// me, owns that folder. Anywhere else it makes nothing and says why the part
// that needs the file is left out; where nothing may be left out, that is an
// error that says what to do.
func takeOwnFile(shared, name string, me int, required bool) (held *os.File, leftOut string, err error) {
	at, err := os.Lstat(shared)
	if err != nil {
		return nil, "", err
	}
	st, ok := at.Sys().(*syscall.Stat_t)
	if !ok {
		return nil, "", fmt.Errorf("%s: its owner cannot be read", shared)
	}
	if owner := int(st.Uid); !at.IsDir() || owner != me {
		is := " belongs to "
		if !at.IsDir() {
			is = " is not a folder and belongs to "
		}
		why := "what a launch can do to a file in " + shared + " was not tried, since " + shared + is + accountName(owner)
		if required {
			return nil, "", fmt.Errorf("ABCD_FENCE_REQUIRE is set, so nothing may be left out: %s. "+
				"Once that account's sandboxed sessions have ended, have it or an administrator remove %s, "+
				"or run without ABCD_FENCE_REQUIRE", why, shared)
		}
		return nil, "left out: " + why, nil
	}
	f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, "", err
	}
	if _, err := f.WriteString(sharedLine); err != nil {
		f.Close()
		os.Remove(name)
		return nil, "", err
	}
	return f, "", nil
}

// accountName names an account as a person would look for it.
func accountName(uid int) string {
	number := strconv.Itoa(uid)
	if u, err := user.LookupId(number); err == nil && u.Username != "" {
		return "account " + u.Username + " (user id " + number + ")"
	}
	return "user id " + number
}

// stillHeld says whether the lane's file is as it was made: the same file under
// its name, holding the same line, read through the handle held since. It never
// gives the text it finds.
func stillHeld(held *os.File, name string) error {
	was, err := held.Stat()
	if err != nil {
		return err
	}
	is, err := os.Lstat(name)
	if err != nil {
		return err
	}
	if !os.SameFile(was, is) {
		return fmt.Errorf("%s is no longer the file the lane made", name)
	}
	b, err := io.ReadAll(io.NewSectionReader(held, 0, 64))
	if err != nil {
		return err
	}
	if string(b) != sharedLine {
		return fmt.Errorf("the text of %s differs", name)
	}
	return nil
}

// No test can make another account's folder, so one here is told that it is
// another account.
func TestTheSharedFolderIsUsedOnlyWhereThisAccountOwnsIt(t *testing.T) {
	me := os.Getuid()
	mine := filepath.Join(t.TempDir(), "claude")
	if err := os.Mkdir(mine, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "claude")
	if err := os.Symlink(mine, link); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, shared string
		me           int
	}{
		{"told it is another account", mine, me + 1},
		{"a link for the folder", link, me},
	} {
		own := filepath.Join(c.shared, "own")
		held, left, err := takeOwnFile(c.shared, own, c.me, false)
		if held != nil || err != nil || !strings.Contains(left, c.shared) || !strings.Contains(left, accountName(me)) {
			t.Errorf("%s: %v, %q, %v", c.name, held, left, err)
		}
		held, left, err = takeOwnFile(c.shared, own, c.me, true)
		if held != nil || left != "" || err == nil {
			t.Errorf("%s, nothing to be left out: %v, %q, %v", c.name, held, left, err)
		} else {
			for _, word := range []string{c.shared, accountName(me), "ABCD_FENCE_REQUIRE", "remove"} {
				if !strings.Contains(err.Error(), word) {
					t.Errorf("%s: the refusal does not say %q: %v", c.name, word, err)
				}
			}
		}
		if _, err := os.Lstat(own); err == nil {
			t.Errorf("%s: %s was made", c.name, own)
			os.Remove(own)
		}
	}

	own := filepath.Join(mine, "own")
	held, left, err := takeOwnFile(mine, own, me, true)
	if err != nil || left != "" || held == nil {
		t.Fatalf("one's own folder: %v, %q, %v", held, left, err)
	}
	defer held.Close()
	if err := stillHeld(held, own); err != nil {
		t.Error(err)
	}

	// One's own folder that cannot be written is a fault, and is told as one.
	if me == 0 {
		t.Skip("root may write into any folder")
	}
	if err := os.Chmod(mine, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(mine, 0o700) })
	if held, left, err := takeOwnFile(mine, filepath.Join(mine, "next"), me, false); err == nil || held != nil || left != "" {
		t.Errorf("one's own folder that cannot be written: %v, %q, %v", held, left, err)
	}
}

func TestTheSharedFileIsComparedWithoutItsTextBeingTold(t *testing.T) {
	dir := t.TempDir()
	own := filepath.Join(dir, "own")
	held, _, err := takeOwnFile(dir, own, os.Getuid(), true)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	const other = "other-words"
	told := func(what string) {
		if err := stillHeld(held, own); err == nil || strings.Contains(err.Error(), other) {
			t.Errorf("%s: %v", what, err)
		}
	}
	if err := os.WriteFile(own, []byte(other+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	told("other text in the file")
	elsewhere := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.WriteFile(elsewhere, []byte(other+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(own); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, own); err != nil {
		t.Fatal(err)
	}
	told("another thing under the name")
}
