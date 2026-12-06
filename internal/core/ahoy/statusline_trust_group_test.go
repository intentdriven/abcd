package ahoy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestStatusLineEntryTrustAdmitsTheOwnersPrivateGroup: a group write bit on a
// directory the entry is reached through, or on the binary, is admitted when
// the group's sole member is the owner, the ruling home-scoped declarations
// follow: under a user-private-group umask of 002 a folder made by hand is
// 0775, and nobody else can write it. A group holding another account is
// refused, and so is one whose members cannot be read, as on darwin, where
// directory services hold them.
func TestStatusLineEntryTrustAdmitsTheOwnersPrivateGroup(t *testing.T) {
	me := uint32(os.Getuid())
	type members struct {
		uids []uint32
		read bool
	}
	alone := members{[]uint32{me}, true}
	another := members{[]uint32{me, me + 1}, true}
	unread := members{nil, false}
	rootAlone := members{[]uint32{0}, true}

	// Each place is a file the case makes writable by its group, with the
	// owner it is given and the words a refusal of it carries.
	places := []struct {
		name   string
		pick   func(bin string) string
		owner  func() uint32
		mode   os.FileMode
		reason string
	}{
		{"the directory holding the binary", filepath.Dir, func() uint32 { return me }, 0o775, "its directory is writable by its group"},
		{"a directory above it", func(bin string) string { return filepath.Dir(filepath.Dir(bin)) }, func() uint32 { return me }, 0o775, "a directory on its way, is writable by its group"},
		{"the binary", func(bin string) string { return bin }, func() uint32 { return me }, 0o775, "it is writable by your group"},
		{"a directory root owns", filepath.Dir, func() uint32 { return 0 }, 0o775, "its directory is writable by its group"},
	}
	cases := []struct {
		name  string
		place int
		group members
		ok    bool
	}{
		{"its owner alone", 0, alone, true},
		{"you and another account", 0, another, false},
		{"members that cannot be read", 0, unread, false},
		{"its owner alone", 1, alone, true},
		{"you and another account", 1, another, false},
		{"its owner alone", 2, alone, true},
		{"you and another account", 2, another, false},
		{"members that cannot be read", 2, unread, false},
		{"root alone", 3, rootAlone, true},
		{"you alone, not its owner", 3, alone, false},
	}
	for _, c := range cases {
		p := places[c.place]
		t.Run(p.name+" in a group of "+c.name, func(t *testing.T) {
			groupHolds(t, c.group.uids, c.group.read)
			bin := trustFixture(t)
			target := p.pick(bin)
			if err := os.Chmod(target, p.mode); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(target, 0o755) })
			if p.owner() != me {
				ownPathAs(t, target, p.owner())
			}
			ok, reason := statusLineEntryTrust(bin)
			switch {
			case c.ok && !ok:
				t.Fatalf("a %04o %s whose group is %s was refused: %s", uint32(p.mode), p.name, c.name, reason)
			case !c.ok && ok:
				t.Fatalf("a %04o %s whose group is %s was admitted", uint32(p.mode), p.name, c.name)
			case !c.ok && !strings.Contains(reason, p.reason):
				t.Fatalf("reason = %q, want it to say %q", reason, p.reason)
			}
		})
	}
	t.Run("a world-writable directory whose group is its owner alone is refused", func(t *testing.T) {
		groupHolds(t, alone.uids, alone.read)
		bin := trustFixture(t)
		dir := filepath.Dir(bin)
		if err := os.Chmod(dir, 0o777); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
		if ok, reason := statusLineEntryTrust(bin); ok || !strings.Contains(reason, "world-writable") {
			t.Fatalf("statusLineEntryTrust = %v, %q; want a refusal for every account's write bit", ok, reason)
		}
	})
}
