package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// The protected stores in abcd's home folder: the settings file, the needs
// store and the spend ledger, each with a file the shell rules refuse a write
// of, and the entry that refuses it.
var protectedHomeFiles = []struct{ entry, file string }{
	{facilitatorStoreEntryID, homeDir + "/config.json"},
	{needsStoreEntryID, homeDir + "/needs.json"},
	{spendStoreEntryID, homeDir + "/spend/gem.jsonl"},
}

// tempRegistry reads files of a session and a home folder of their own.
func tempRegistry(t *testing.T) Registry {
	t.Helper()
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	return Defaults().ReadingFrom(files)
}

// homeRegistry is tempRegistry with the home folder and its spend folder in
// place on disk.
func homeRegistry(t *testing.T) Registry {
	t.Helper()
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	if err := os.MkdirAll(filepath.Join(files.home, abcdhome.Rel(), "spend"), 0o700); err != nil {
		t.Fatal(err)
	}
	return Defaults().ReadingFrom(files)
}

// expectBlockVia checks that every command, with FILE read as file, is blocked
// by entry.
func expectBlockVia(t *testing.T, reg Registry, entry, file string, forms []string) {
	t.Helper()
	for _, form := range forms {
		cmd := strings.ReplaceAll(form, "FILE", file)
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || !containsString(d.Matches, entry) {
			t.Errorf("Check(%q) = %q via %q (matches %v), %v; want a block that matches %q", cmd, d.Verdict, d.EntryID, d.Matches, err, entry)
		}
	}
}

// expectAllowed checks that no command, with FILE read as file, is blocked.
func expectAllowed(t *testing.T, reg Registry, file string, forms []string) {
	t.Helper()
	for _, form := range forms {
		cmd := strings.ReplaceAll(form, "FILE", file)
		if d, err := reg.Check(cmd); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("Check(%q) = %q via %q, %v; want it allowed", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestLinkAndCopyLinkOperandsAreUsesOfAProtectedPath: a link to a protected
// file is a way to write it, and link, cp -l, cp --link, cp -s and
// cp --symbolic-link make one as ln does. A link between ordinary files, and
// a plain copy of a protected file out, are not refused.
func TestLinkAndCopyLinkOperandsAreUsesOfAProtectedPath(t *testing.T) {
	reg := tempRegistry(t)
	for _, p := range protectedHomeFiles {
		expectBlockVia(t, reg, p.entry, p.file, []string{
			`link FILE /tmp/l`,
			`link /tmp/a FILE`,
			`cp -l FILE /tmp/c`,
			`cp --link FILE /tmp/c`,
			`cp -s FILE /tmp/c`,
			`cp --symbolic-link FILE /tmp/c`,
			`cp -al FILE /tmp/c`,
			`cp -sf FILE /tmp/c`,
			`cp -l /tmp/a FILE`,
			`gln -s FILE /tmp/l`,
			`gcp /tmp/c FILE`,
			`gmv /tmp/c FILE`,
		})
		expectAllowed(t, reg, p.file, []string{
			`cp FILE /tmp/c`,
			`cp -p FILE /tmp/c`,
		})
	}
	expectAllowed(t, reg, "", []string{
		`link /tmp/a /tmp/b`,
		`cp -l /tmp/a /tmp/b`,
		`cp --link /tmp/a /tmp/b`,
		`cp -s /tmp/a /tmp/b`,
		`cp -al /tmp/src /tmp/dst`,
		`gln -s /tmp/a /tmp/b`,
		`gmv /tmp/a /tmp/b`,
	})
}

// TestPaxAndCpioLinksReadTheirSources: the files a hard link is made of.
func TestPaxAndCpioLinksReadTheirSources(t *testing.T) {
	reg := homeRegistry(t)
	expectBlockVia(t, reg, facilitatorStoreEntryID, homeDir+"/config.json", []string{
		`pax -rwl FILE /tmp/c`,
		`printf 'FILE\n' | cpio -pl /tmp/c`,
		`cd ` + homeDir + ` && pax -rwl config.json /tmp/c`,
		`cd ` + homeDir + ` && ls | cpio -pl /tmp/c`,
		`cd ` + homeDir + `/ && cpio -pl /tmp/c < /tmp/list`,
		`find ` + homeDir + ` | cpio -pl /tmp/c`,
		`cd ` + homeDir + ` && ln -s . /tmp/h`,
		`cd ` + homeDir + ` && cp -al . /tmp/c`,
		`cd ` + homeDir + ` && rsync -a --link-dest=. /tmp/s/ /tmp/d/`,
	})
	expectBlockVia(t, reg, spendStoreEntryID, "", []string{
		`cd ` + homeDir + `/spend && ls | cpio -pl /tmp/c`,
	})
	expectAllowed(t, reg, "", []string{
		`pax -rwl src /tmp/c`,
		`printf 'a.txt\n' | cpio -pl /tmp/c`,
		`find . -name '*.o' | cpio -pl /tmp/c`,
		`cd ` + homeDir + `/worktrees/r/x && find . -name '*.o' | cpio -pl /tmp/c`,
		`cd /tmp/src && ls | cpio -pl /tmp/c`,
		`cd ~/proj && ln -s . /tmp/h`,
		// A value in the source names a folder that is not the current one.
		`S=` + homeDir + `; ln -s "$S/worktrees/$name" "$name"`,
		`S=` + homeDir + `; cp -al "$S/worktrees/$name" /tmp/copy`,
		`du -sh ` + homeDir + `; ln -s "$NODE_MODULES" node_modules`,
		`git commit -m "keep state in ` + homeDir + `" && ln -sf "$SRC" x`,
		`ls ` + homeDir + `; ln -s "$f" lane`,
		`git -C ` + homeDir + ` status; ln -s "$x" y`,
		`rsync -a --link-dest="$PREV" ` + homeDir + `/ /tmp/backup/new/`,
		`rsync -a --link-dest=../prev ` + homeDir + `/ /tmp/backup/new/`,
		// Everyday work on ordinary folders, run from the home folder.
		`cd ~ && ls -la proj`,
		`cd ~ && ls proj | cpio -o -O /tmp/a.cpio`,
		`cd ~ && tar -czf /tmp/proj.tgz proj`,
		`cd ~ && tar -xf a.tar -C proj`,
		`cd ~ && tar -xzf Downloads/a.tgz -C proj/vendor`,
		`cd ~ && cp -R proj/src proj/src.bak`,
		`cd ~ && cp -al proj /tmp/proj-snapshot`,
		`cd "$HOME" && cp -l proj/a proj/b`,
		`cd ~ && ln -s proj/bin/tool .local/bin/tool`,
		`cd ~; ln -sf dotfiles/zshrc .zshrc`,
		`cd ~ && find proj | cpio -pdm /tmp/out`,
		`cd ~ && find proj -name '*.o' | cpio -pl /tmp/out`,
	})
}
