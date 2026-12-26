package writewall

// What git's global settings name, for stand-in homes. git reads each file and
// writes none.

import (
	"errors"
	"path/filepath"
	"slices"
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

// TestTheListReadsEveryFormGitGivesAPathValue: beyond ~ and ~name, git's manual
// gives a path value a mark, :(optional), under which the setting counts only
// while its path is there, and a beginning, %(prefix)/, for the folder git is
// installed in. git reads the mark in no include, and ./ keeps a path as spelt.
func TestTheListReadsEveryFormGitGivesAPathValue(t *testing.T) {
	home := standIn(t)
	far := filepath.Join(filepath.Dir(home), "far")
	// After %(prefix)/ an absolute path stays as it is, whatever git's folder.
	below := "%(prefix)/" + far
	put(t, filepath.Join(home, ".gitconfig"), "[core]\n\thooksPath = :(optional)~/marked-hooks\n"+
		"\texcludesfile = :(optional)"+far+"/marked-ignore\n"+
		"\tattributesfile = %(prefix)/below-git\n"+
		"[commit]\n\ttemplate = "+below+"/template\n"+
		"[init]\n\ttemplateDir = :(optional)"+below+"/templates\n"+
		"[gpg \"ssh\"]\n\tallowedSignersFile = ./%(prefix)/a-repositorys-own\n"+
		"[include]\n\tpath = :(optional)as-spelt\n\tpath = ./%(prefix)/beside\n"+
		"[includeIf \"gitdir:/nowhere/\"]\n\tpath = "+below+"/conditional\n")
	put(t, filepath.Join(far, "conditional"), "[core]\n\thooksPath = ~/conditional-hooks\n")
	files, folders := listedByKind(Request{Homes: []string{home}, Note: func(n string, _ bool) { t.Errorf("told %q", n) }})
	wantAll(t, "files", files, filepath.Join(far, "marked-ignore"), filepath.Join(far, "template"),
		filepath.Join(far, "conditional"), filepath.Join(home, ":(optional)as-spelt"), filepath.Join(home, "%(prefix)", "beside"))
	wantAll(t, "folders", folders, filepath.Join(home, "marked-hooks"), filepath.Join(far, "templates"),
		filepath.Join(home, "conditional-hooks"))
	if !slices.ContainsFunc(files, func(f string) bool {
		return filepath.Base(f) == "below-git" && !strings.Contains(f, "%(prefix)")
	}) {
		t.Errorf("no file below git's own folder is listed:\n%s", strings.Join(files, "\n"))
	}
	for _, f := range files {
		if strings.HasSuffix(f, "a-repositorys-own") {
			t.Errorf("a relative path kept as spelt was listed: %s", f)
		}
	}
}

// TestAValueGitCannotPlaceIsSaid: only git knows where %(prefix)/ is, so where
// it does not answer, the list is shorter and that is said.
func TestAValueGitCannotPlaceIsSaid(t *testing.T) {
	home := standIn(t)
	put(t, filepath.Join(home, ".gitconfig"), "")
	standInGit(t, `case "$*" in *--get*) exit 1 ;; esac
printf 'file:/nowhere\000core.hookspath\n%%(prefix)/hooks\000'`)
	var said []string
	protectedList(Request{Homes: []string{home}, Note: func(n string, unread bool) {
		if unread {
			said = append(said, n)
		}
	}})
	if len(said) != 1 || !strings.Contains(said[0], "%(prefix)/") {
		t.Errorf("told %q, want one note of the value", said)
	}
}
