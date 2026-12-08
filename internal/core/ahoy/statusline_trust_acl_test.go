package ahoy

import (
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestACLListWriteGrantReadsTheListing: an allow entry that lets an account
// other than the owner write, add or delete is a grant, whoever it names; an
// allow entry for the owner, one granting only reading, and a deny entry are
// not; a grant names its entry's number; and a listing it cannot read, an
// entry number that is not digits among it, refuses rather than admits.
func TestACLListWriteGrantReadsTheListing(t *testing.T) {
	const head = "drwxr-xr-x+ 2 alice  staff  64  4 Dec 16:50 /Users/alice/.local/bin\n"
	cases := []struct {
		name    string
		listing string
		want    bool
		unread  bool
	}{
		{"no list", head, false, false},
		{"every account may add a file", head + " 0: group:everyone allow add_file\n", true, false},
		{"another account may add and delete", head + " 0: user:bob allow add_subdirectory,delete_child\n", true, false},
		{"another account may write a file", head + " 0: user:bob allow write\n", true, false},
		{"another account may change the list", head + " 0: user:bob allow writesecurity\n", true, false},
		{"another account may take it over", head + " 0: user:bob allow chown\n", true, false},
		{"an inherited grant", head + " 0: group:staff inherited allow add_file,file_inherit\n", true, false},
		{"root may write", head + " 0: user:root allow add_file\n", true, false},
		{"an entry it cannot name", head + " 0: B0A4C015-D5B7-486C-9F6A-BABF36E32697 allow write\n", true, false},
		{"the owner may write", head + " 0: user:alice allow add_file,delete_child\n", false, false},
		{"reading only", head + " 0: group:everyone allow list,search,readattr\n", false, false},
		{"the home folder's deny", head + " 0: group:everyone deny delete\n", false, false},
		{"a deny before a grant", head + " 0: group:everyone deny delete\n 1: user:bob allow add_file\n", true, false},
		{"a name holding the word deny", head + " 0: group:x deny y allow add_file\n", true, false},
		{"an entry line with no kind", head + " 0: user:bob inherited add_file\n", false, true},
		{"an entry line it cannot read", head + " 0: user:bob\n", false, true},
		{"an entry number that is no number", head + " x: user:bob allow write\n", false, true},
		{"an entry with no number", head + " : user:bob allow write\n", false, true},
		{"a signed entry number", head + " +1: user:bob allow write\n", false, true},
		{"a line that is no entry", head + "second part of a name\n", false, true},
		{"no listing", "", false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			entry, got, err := aclListWriteGrant(c.listing)
			if c.unread {
				if !errors.Is(err, errACLUnread) {
					t.Fatalf("aclListWriteGrant = %v, %v; want %v", got, err, errACLUnread)
				}
				return
			}
			if err != nil || got != c.want {
				t.Fatalf("aclListWriteGrant = %v, %v; want %v", got, err, c.want)
			}
			// The entry named is the granting one, which `chmod -a#` takes.
			wantEntry := 0
			if c.name == "a deny before a grant" {
				wantEntry = 1
			}
			if got && entry != wantEntry {
				t.Fatalf("aclListWriteGrant names entry %d, want %d", entry, wantEntry)
			}
		})
	}
}

// TestStatusLineEntryTrustRefusesAnACLWriteGrant: the trust check asks the
// list of every directory the entry is reached through and of the binary, and
// refuses a write grant in any of them, or a list it could not read, with the
// command that clears the list. It runs on every platform through the seam.
func TestStatusLineEntryTrustRefusesAnACLWriteGrant(t *testing.T) {
	places := []struct {
		name   string
		pick   func(bin string) string
		reason string
	}{
		{"the directory holding the binary", filepath.Dir, "its directory lets another account write to it through its access-control list"},
		{"a directory above it", func(bin string) string { return filepath.Dir(filepath.Dir(bin)) }, "a directory on its way, lets another account write to it through its access-control list"},
		{"the binary", func(bin string) string { return bin }, "the binary itself lets another account write to it through its access-control list"},
	}
	for _, p := range places {
		t.Run(p.name, func(t *testing.T) {
			bin := trustFixture(t)
			target := resolvePath(p.pick(bin))
			var asked []string
			prev := aclWriteGrant
			aclWriteGrant = func(path string) (int, bool, error) { asked = append(asked, path); return 3, path == target, nil }
			t.Cleanup(func() { aclWriteGrant = prev })
			ok, reason := statusLineEntryTrust(bin)
			if ok || !strings.Contains(reason, p.reason) || !strings.Contains(reason, "`chmod -a# 3`") || !strings.Contains(reason, "`chmod -N`") {
				t.Fatalf("statusLineEntryTrust = %v, %q; want a refusal saying %q and naming `chmod -a# 3` and `chmod -N`; lists asked %q", ok, reason, p.reason, asked)
			}
		})
	}
	t.Run("a list that cannot be read", func(t *testing.T) {
		bin := trustFixture(t)
		prev := aclWriteGrant
		aclWriteGrant = func(string) (int, bool, error) { return 0, false, errACLUnread }
		t.Cleanup(func() { aclWriteGrant = prev })
		if ok, reason := statusLineEntryTrust(bin); ok || !strings.Contains(reason, "could not be examined") {
			t.Fatalf("statusLineEntryTrust = %v, %q; want a refusal for the unread list", ok, reason)
		}
	})
	// readACL's error for a listing that failed carries the failure, which
	// stays on the refusal's one line.
	t.Run("a list whose reading failed", func(t *testing.T) {
		bin := trustFixture(t)
		cause := errors.New("ls exited with status 3 (listing-cause-7f2)")
		prev := aclWriteGrant
		aclWriteGrant = func(string) (int, bool, error) { return 0, false, aclUnread(cause) }
		t.Cleanup(func() { aclWriteGrant = prev })
		ok, reason := statusLineEntryTrust(bin)
		if ok || !strings.Contains(reason, "could not be examined") || !strings.Contains(reason, errACLUnread.Error()) || !strings.Contains(reason, cause.Error()) {
			t.Fatalf("statusLineEntryTrust = %v, %q; want a refusal for the unread list naming %q", ok, reason, cause)
		}
		if strings.ContainsAny(reason, "\n\r") {
			t.Fatalf("the refusal runs over more than one line: %q", reason)
		}
	})
	// Every directory's list reads clean and only the binary's cannot be
	// read: the binary is refused as unexamined, the cause said once.
	t.Run("only the binary's list cannot be read", func(t *testing.T) {
		bin := trustFixture(t)
		target := resolvePath(bin)
		cause := errors.New("ls exited with status 3 (listing-cause-9c4)")
		var asked []string
		prev := aclWriteGrant
		aclWriteGrant = func(path string) (int, bool, error) {
			asked = append(asked, path)
			if path == target {
				return 0, false, aclUnread(cause)
			}
			return 0, false, nil
		}
		t.Cleanup(func() { aclWriteGrant = prev })
		ok, reason := statusLineEntryTrust(bin)
		want := "the binary itself could not be examined (" + errACLUnread.Error() + ": " + cause.Error() + ")"
		if ok || !strings.Contains(reason, want) {
			t.Fatalf("statusLineEntryTrust = %v, %q; want a refusal saying %q; lists asked %q", ok, reason, want, asked)
		}
		if n := strings.Count(reason, "could not be read"); n != 1 {
			t.Fatalf("the refusal says the list could not be read %d times: %q", n, reason)
		}
		if len(asked) < 2 || asked[len(asked)-1] != target {
			t.Fatalf("the lists asked were %q, want every directory's and then the binary's, %q", asked, target)
		}
	})
}

// TestStatusLineEntryTrustReadsAnAccessControlListOnMacOS: on macOS, a list
// set with chmod +a that lets another account write a directory on the way or
// the binary is refused, though the mode bits stay 0755; one naming the
// owner, one granting only reading, and the deny entry macOS puts on a home
// folder are admitted.
func TestStatusLineEntryTrustReadsAnAccessControlListOnMacOS(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("access-control lists are read on macOS only")
	}
	out, err := exec.Command("/usr/bin/id", "-un").Output()
	if err != nil {
		t.Fatal(err)
	}
	me := strings.TrimSpace(string(out))
	cases := []struct {
		name  string
		pick  func(bin string) string
		entry string
		ok    bool
	}{
		{"every account may add a file to the directory holding the binary", filepath.Dir, "group:everyone allow add_file", false},
		{"another account may add and delete above it", func(bin string) string { return filepath.Dir(filepath.Dir(bin)) }, "user:nobody allow add_subdirectory,delete_child", false},
		{"every account may write the binary", func(bin string) string { return bin }, "group:everyone allow write", false},
		{"the owner may add a file", filepath.Dir, "user:" + me + " allow add_file,delete_child", true},
		{"every account may read", filepath.Dir, "group:everyone allow list,search,readattr", true},
		{"a deny entry", filepath.Dir, "group:everyone deny delete", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bin := trustFixture(t)
			target := c.pick(bin)
			if out, err := exec.Command("/bin/chmod", "+a", c.entry, target).CombinedOutput(); err != nil {
				t.Skipf("could not set %q on %s: %v %s", c.entry, target, err, out)
			}
			t.Cleanup(func() { _ = exec.Command("/bin/chmod", "-N", target).Run() })
			ok, reason := statusLineEntryTrust(bin)
			switch {
			case c.ok && !ok:
				t.Fatalf("a list holding %q was refused: %s", c.entry, reason)
			case !c.ok && ok:
				t.Fatalf("a list holding %q was admitted", c.entry)
			case !c.ok && !strings.Contains(reason, "access-control list"):
				t.Fatalf("reason = %q, want it to name the access-control list", reason)
			}
		})
	}
}
