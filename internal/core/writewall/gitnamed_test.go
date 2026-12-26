package writewall

// What git's global settings name, for stand-in homes. git reads each file and
// writes none.

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// TestTheListReadsBothGlobalSettingsFiles: git uses .gitconfig and the XDG
// folder's file together, so what either names is protected.
func TestTheListReadsBothGlobalSettingsFiles(t *testing.T) {
	home := standIn(t)
	put(t, filepath.Join(home, ".gitconfig"), "[core]\n\texcludesfile = ~/first-ignore\n")
	put(t, filepath.Join(home, ".config", "git", "config"), "[core]\n\thooksPath = ~/second-hooks\n"+
		"[include]\n\tpath = ~/second-include\n")
	put(t, filepath.Join(home, "second-include"), "[commit]\n\ttemplate = ~/second-template\n")
	files, folders := listedByKind(Request{Homes: []string{home}, Note: func(n string, _ bool) { t.Errorf("told %q", n) }})
	wantAll(t, "files", files, filepath.Join(home, "first-ignore"), filepath.Join(home, "second-include"),
		filepath.Join(home, "second-template"))
	wantAll(t, "folders", folders, filepath.Join(home, "second-hooks"))
}

// TestTheListFollowsEveryKeyThePageNames: the template folder git copies hooks
// from, the signing files, and a value beginning with an account's name.
func TestTheListFollowsEveryKeyThePageNames(t *testing.T) {
	home := standIn(t)
	other := filepath.Join(filepath.Dir(home), "other")
	prev := userHome
	userHome = func(name string) (string, error) {
		if name == "someone" {
			return other, nil
		}
		return "", errors.New("no such account")
	}
	t.Cleanup(func() { userHome = prev })
	put(t, filepath.Join(home, ".gitconfig"), "[init]\n\ttemplateDir = ~/templates\n"+
		"[gpg \"ssh\"]\n\tallowedSignersFile = ~/signers\n\trevocationFile = ~someone/revoked\n"+
		"[core]\n\thooksPath = ~someone/hooks\n")
	files, folders := listedByKind(Request{Homes: []string{home}, Note: func(n string, _ bool) { t.Errorf("told %q", n) }})
	wantAll(t, "files", files, filepath.Join(home, "signers"), filepath.Join(other, "revoked"))
	wantAll(t, "folders", folders, filepath.Join(home, "templates"), filepath.Join(other, "hooks"))
}

// TestAValueNamingAnUnknownAccountIsSaid: the list is shorter then, and the
// rest of the file is still listed.
func TestAValueNamingAnUnknownAccountIsSaid(t *testing.T) {
	home := standIn(t)
	prev := userHome
	userHome = func(string) (string, error) { return "", errors.New("no such account") }
	t.Cleanup(func() { userHome = prev })
	put(t, filepath.Join(home, ".gitconfig"), "[core]\n\thooksPath = ~nobody-here/hooks\n\texcludesfile = ~/kept\n")
	var said []string
	files, _ := listedByKind(Request{Homes: []string{home}, Note: func(n string, unread bool) {
		if unread {
			said = append(said, n)
		}
	}})
	if len(said) != 1 || !strings.Contains(said[0], "nobody-here") {
		t.Errorf("told %q, want one note naming the value", said)
	}
	wantAll(t, "files", files, filepath.Join(home, "kept"))
}
