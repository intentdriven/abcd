package ahoy

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The held-release record (iss-2612230109231012): ~/.abcd.noindex/release-held
// names the release `abcd update` or `abcd update --check` last found out but
// not in its plugin catalogue yet, the release that catalogue named instead,
// and when it was read. Those two are the only readers of the catalogue, and
// the surfaces that say a copy is behind reach no network, so without the
// record each would send the person to an update that is held. It is read and
// written as the newest-release mark beside it is (release_mark.go).

// releaseHeldRel is the record's home-relative path.
var releaseHeldRel = abcdhome.Rel("release-held")

// removeInRoot removes name from dir. A variable so a test can stand in the
// refusal a read-only mount gives.
var removeInRoot = (*os.Root).Remove

// ReadReleaseHeld returns the recorded hold, read through the same
// home-scoped declaration read as the newest-release mark. Absent, unreadable
// or malformed reads as no record; its age is the caller's to judge.
func ReadReleaseHeld() (copies.Held, bool) {
	home, refused := homeScope()
	if refused != "" {
		return copies.Held{}, false
	}
	raw, _, err := fsutil.ReadHomeDeclaration(home, releaseHeldRel, maxPathEntryBytes)
	if err != nil {
		return copies.Held{}, false
	}
	var h copies.Held
	readAt := ""
	for _, line := range strings.Split(string(raw), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch k {
		case "release_tag":
			h.Release = v
		case "catalogue_names":
			h.Names = v
		case "read_at":
			readAt = v
		}
	}
	if _, ok := parseReleaseTag(h.Release); !ok {
		return copies.Held{}, false
	}
	if _, ok := parseReleaseTag(h.Names); !ok && h.Names != "" {
		return copies.Held{}, false
	}
	at, err := time.Parse(time.RFC3339, readAt)
	if err != nil {
		return copies.Held{}, false
	}
	h.ReadAt = at.UTC()
	return h, true
}

// RecordReleaseHeld records h in place of any earlier hold, written as the
// newest-release mark is: atomically, mode 0600, judged and opened relative to
// home's descriptor. A release that is no release tag records nothing, and a
// catalogue's name that is none is left empty.
func RecordReleaseHeld(h copies.Held) error {
	if _, ok := parseReleaseTag(h.Release); !ok {
		return nil
	}
	if _, ok := parseReleaseTag(h.Names); !ok {
		h.Names = ""
	}
	home, err := homeScopeErr()
	if err != nil {
		return err
	}
	dir, err := fsutil.EnsureHomeScope(home, path.Dir(releaseHeldRel), abcdhome.DirMode)
	if err != nil {
		return err
	}
	defer dir.Close()
	body := "release_tag=" + h.Release + "\ncatalogue_names=" + h.Names +
		"\nread_at=" + h.ReadAt.UTC().Format(time.RFC3339) + "\n"
	return fsutil.WriteFileAtomicInRoot(dir, path.Base(releaseHeldRel), []byte(body), abcdhome.FileMode)
}

// RemoveReleaseHeld drops the record; absent is fine. It goes through home's
// descriptor as removePathEntry does, so nothing behind a link is removed. A
// refusal of the home scope can come of where this run stands and leave a
// record other runs read, so it is returned; a ~/.abcd.noindex that is a link,
// no folder or not there holds no record any run would take.
func RemoveReleaseHeld() error {
	home, err := homeScopeErr()
	if err != nil {
		if noReleaseHeld() {
			return nil
		}
		return err
	}
	dir, err := fsutil.OpenHomeScope(home, path.Dir(releaseHeldRel))
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, fsutil.ErrHomeScopeSymlinked) || errors.Is(err, fsutil.ErrNotRealDir) {
		return nil
	}
	if err != nil {
		return err
	}
	defer dir.Close()
	name := path.Base(releaseHeldRel)
	if err := removeInRoot(dir, name); err != nil {
		// A read-only mount refuses before it looks the name up, so a refusal
		// over no record is none.
		if _, lerr := dir.Lstat(name); errors.Is(lerr, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return nil
}

// noReleaseHeld reports that HOME names a folder with no record any run would
// take: none there, or one behind a linked ~/.abcd.noindex. A HOME that names
// no folder reports false, since where its record would be is not known.
func noReleaseHeld() bool {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return false
	}
	if fsutil.HomeScopeLink(home, releaseHeldRel) != nil {
		return true
	}
	_, err = os.Lstat(filepath.Join(home, filepath.FromSlash(releaseHeldRel)))
	return errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}
