//go:build unix

package fsutil

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestCallersAloneOrPrivateGroupAdmitsTheOwnersGroupAlone: a group write bit
// is admitted only when the group's sole member is the owner. A group holding
// another account, or one whose members cannot be read, is refused, and so is
// an other-write bit whoever is in the group. CallersAlone and
// CallersOrRootsAlone still refuse every group write bit.
func TestCallersAloneOrPrivateGroupAdmitsTheOwnersGroupAlone(t *testing.T) {
	me := uint32(os.Getuid())
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		mode    os.FileMode
		members []uint32
		read    bool
		want    error
	}{
		{"a group its owner alone belongs to", 0o775, []uint32{me}, true, nil},
		{"a group holding another account", 0o775, []uint32{me, me + 1}, true, ErrDeclarationWritable},
		{"a group whose members cannot be read", 0o775, nil, false, ErrDeclarationWritable},
		{"a group whose sole member is another account", 0o775, []uint32{me + 1}, true, ErrDeclarationWritable},
		{"every account, the owner's group alone or not", 0o777, []uint32{me}, true, ErrDeclarationWritable},
		{"no group or other write bit", 0o755, []uint32{me, me + 1}, true, nil},
	}
	checks := map[string]func(string, os.FileInfo) error{
		"CallersAloneOrPrivateGroup":        CallersAloneOrPrivateGroup,
		"CallersOrRootsAloneOrPrivateGroup": CallersOrRootsAloneOrPrivateGroup,
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			restore := swapGroupMembersForTest(func(uint32) ([]uint32, bool) { return c.members, c.read })
			defer restore()
			for _, p := range []string{file, dir} {
				if err := os.Chmod(p, c.mode); err != nil {
					t.Fatal(err)
				}
				fi, err := os.Lstat(p)
				if err != nil {
					t.Fatal(err)
				}
				for name, check := range checks {
					if got := check(p, fi); !errors.Is(got, c.want) {
						t.Errorf("%s(%s, %04o) = %v, want %v", name, filepath.Base(p), uint32(c.mode), got, c.want)
					}
				}
			}
		})
	}
	t.Run("the strict forms refuse a group its owner alone belongs to", func(t *testing.T) {
		restore := swapGroupMembersForTest(func(uint32) ([]uint32, bool) { return []uint32{me}, true })
		defer restore()
		if err := os.Chmod(dir, 0o775); err != nil {
			t.Fatal(err)
		}
		fi, err := os.Lstat(dir)
		if err != nil {
			t.Fatal(err)
		}
		for name, check := range map[string]func(string, os.FileInfo) error{"CallersAlone": CallersAlone, "CallersOrRootsAlone": CallersOrRootsAlone} {
			if got := check(dir, fi); !errors.Is(got, ErrDeclarationWritable) {
				t.Errorf("%s(0775) = %v, want %v", name, got, ErrDeclarationWritable)
			}
		}
	})
}
