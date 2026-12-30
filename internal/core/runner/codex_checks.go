package runner

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// codex_checks.go is what a Codex launch is held to beyond its profile and its
// version (itd-2612090324132384): no managed settings, a launch folder of its
// own holding nothing Codex loads from, and no credential in a git
// configuration Codex could read.

// codexManaged are where an administrator's Codex settings stand.
type codexManaged struct {
	etc         string
	preferences string
	// person is the account's short name, whose own folder of preferences
	// applies to it.
	person string
}

func defaultCodexManaged() codexManaged {
	m := codexManaged{etc: "/etc/codex", preferences: "/Library/Managed Preferences"}
	if u, err := user.Current(); err == nil {
		m.person = u.Username
	}
	return m
}

// check refuses a computer whose Codex settings an administrator manages
// (dcn-2612161513494061): anything under etc, and a managed preferences file
// for Codex, for the machine or for this account. What cannot be read is not
// known to be empty, and is refused.
func (m codexManaged) check() error {
	managed := func(path string) error {
		return fmt.Errorf("%s: this computer's codex settings are managed by an administrator, and abcd starts no codex on it",
			termsafe.SanitizeLine(path))
	}
	entries, err := os.ReadDir(m.etc)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return managed(m.etc)
	case len(entries) > 0:
		return managed(filepath.Join(m.etc, entries[0].Name()))
	}
	folders := []string{m.preferences}
	if m.person != "" && filepath.Base(m.person) == m.person {
		folders = append(folders, filepath.Join(m.preferences, m.person))
	}
	for _, dir := range folders {
		entries, err := os.ReadDir(dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return managed(dir)
		}
		for _, e := range entries {
			name := strings.ToLower(e.Name())
			if strings.HasPrefix(name, "com.openai.codex") && strings.HasSuffix(name, ".plist") {
				return managed(filepath.Join(dir, e.Name()))
			}
		}
	}
	return nil
}

// codexDirs are one launch's folders: work, the git working tree Codex starts
// in; home, its HOME; state, its state databases; scratch, what abcd asks the
// version in; and the file the final message is written to.
type codexDirs struct {
	root, work, home, state, scratch, answer string
}

// launchIDBytes is the random part of a launch folder's name, which is its hex,
// a dot and the profile the launch is on.
const launchIDBytes = 8

// removeLeftCodexDirs removes the launch folders an abcd that was killed left
// on profile. Its caller holds the profile's slot, so no launch of the profile
// is running and every folder named for it is left over. What cannot be removed
// now is met again by the next launch.
func removeLeftCodexDirs(home, profile string) {
	launches := abcdhome.Path(home, codexLeaf, codexLaunchesLeaf)
	entries, err := os.ReadDir(launches)
	if err != nil {
		return
	}
	for _, e := range entries {
		if id, of, ok := strings.Cut(e.Name(), "."); ok && len(id) == 2*launchIDBytes && of == profile {
			_ = os.RemoveAll(filepath.Join(launches, e.Name()))
		}
	}
}

// makeCodexDirs makes the folders of a launch on profile under abcd's home, and
// returns their removal.
func makeCodexDirs(home, profile string) (codexDirs, func(), error) {
	none := func() {}
	fault := errors.New("the folder of this codex launch could not be made under " + abcdhome.Display(codexLeaf, codexLaunchesLeaf))
	scope, err := fsutil.EnsureHomeScope(home, abcdhome.Rel(codexLeaf, codexLaunchesLeaf), abcdhome.DirMode)
	if err != nil {
		return codexDirs{}, none, fault
	}
	scope.Close()
	var id [launchIDBytes]byte
	if _, err := rand.Read(id[:]); err != nil {
		return codexDirs{}, none, fault
	}
	root := abcdhome.Path(home, codexLeaf, codexLaunchesLeaf, hex.EncodeToString(id[:])+"."+profile)
	if err := os.Mkdir(root, abcdhome.DirMode); err != nil {
		return codexDirs{}, none, fault
	}
	done := func() { _ = os.RemoveAll(root) }
	d := codexDirs{root: root, work: filepath.Join(root, "work"), home: filepath.Join(root, "home"),
		state: filepath.Join(root, "state"), scratch: filepath.Join(root, "scratch"), answer: filepath.Join(root, "answer.md")}
	for _, dir := range []string{d.work, d.home, d.state, d.scratch} {
		if err := os.Mkdir(dir, abcdhome.DirMode); err != nil {
			done()
			return codexDirs{}, none, fault
		}
	}
	if _, err := gitutil.Run(d.work, "init", "--quiet", "--template="); err != nil {
		done()
		return codexDirs{}, none, fault
	}
	return d, done, nil
}

// sharedTemp are the computer's shared temporary folders.
var sharedTemp = []string{"/tmp", "/private/tmp", "/var/tmp", "/private/var/tmp"}

// check holds a launch's folders to what Codex may start in: outside the shared
// temporary folders, the working folder a git working tree of its own inside no
// other repository and holding nothing else, and the home empty. It names what
// it refuses.
func (d codexDirs) check(shared []string) error {
	real := fsutil.RealExistingPath(d.root)
	for _, s := range shared {
		if fsutil.PathWithin(real, fsutil.RealExistingPath(s), true) {
			return fmt.Errorf("the launch folder %s is in the shared temporary folder %s", termsafe.SanitizeLine(d.root), s)
		}
	}
	for dir := filepath.Dir(fsutil.RealExistingPath(d.work)); ; dir = filepath.Dir(dir) {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("the launch folder is inside another repository: %s", termsafe.SanitizeLine(filepath.Join(dir, ".git")))
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	for _, at := range []struct {
		dir, allowed string
	}{{d.work, ".git"}, {d.home, ""}} {
		entries, err := os.ReadDir(at.dir)
		if err != nil {
			return fmt.Errorf("%s could not be read", termsafe.SanitizeLine(at.dir))
		}
		for _, e := range entries {
			if e.Name() != at.allowed || !e.IsDir() {
				return fmt.Errorf("%s is in a launch folder abcd made empty", termsafe.SanitizeLine(filepath.Join(at.dir, e.Name())))
			}
		}
	}
	return nil
}

// gitConfigTimeout bounds the reading of a git configuration.
const gitConfigTimeout = 30 * time.Second

// checkCodexGit refuses a git configuration Codex could read that holds a
// credential (dcn-2612241143082005): the launch folder's own and every file git
// reads with it in the launch's environment. It names the setting and its file,
// never the value.
func checkCodexGit(ctx context.Context, l launcher, work string, env, repos []string) error {
	bin, err := l.admit(Codex, "git", repos...)
	if err != nil {
		return err
	}
	l.carry = func([]string) []string { return env }
	l.gateWaiting = nil
	res, err := l.run(ctx, Codex, bin, []string{"config", "--list", "--show-origin", "-z", "--includes"}, nil, work, gitConfigTimeout)
	if err != nil {
		return errors.New("the git configuration codex could read could not be listed, so whether it holds a credential is not known")
	}
	fields := strings.Split(string(res.stdout), "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		origin := fields[i]
		key, value, _ := strings.Cut(fields[i+1], "\n")
		if holdsCredential(key, value) {
			return fmt.Errorf("the git setting %s, from %s, holds a credential codex could read; take it out, or keep it in a credential helper",
				termsafe.SanitizeLine(gitutil.ScrubURLCredentials(key)), termsafe.SanitizeLine(origin))
		}
	}
	return nil
}

// holdsCredential reports whether one git setting carries a secret: a header
// sent with every request, a mail password, or an address with a sign-in in it.
func holdsCredential(key, value string) bool {
	folded := strings.ToLower(key)
	switch {
	case strings.HasPrefix(folded, "http.") && strings.HasSuffix(folded, ".extraheader"),
		strings.HasPrefix(folded, "sendemail.") && strings.HasSuffix(folded, ".smtppass"):
		return value != ""
	}
	return gitutil.ScrubURLCredentials(key) != key || gitutil.ScrubURLCredentials(value) != value
}
