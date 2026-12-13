package update

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"

	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/launch"
)

// A release is offered only once every host plugin catalogue abcd publishes
// to names it (iss-2612131157019899). The binary is published with the
// release, but each catalogue is repointed on its own pull request after the
// release publishes, and until that lands the host's plugin update installs
// the previous release: an update taken in between leaves the binary and the
// plugin on different releases, and no retry can level them until the repoint
// lands. So abcd update holds the release, installs nothing, and says what it
// waits on.

// Hold is why a release that is out is not offered yet: the catalogue that
// does not name it, what that catalogue names instead, and the way on.
type Hold struct {
	Shape string `json:"shape"`
	// Source is the address the catalogue was read from.
	Source string `json:"source,omitempty"`
	// Names is the release the catalogue's entry names instead, when its
	// archive address carries one.
	Names   string `json:"names,omitempty"`
	Summary string `json:"summary"`
	Detail  string `json:"detail"`
	// Wait is what the release waits on, as a clause the remedy opens with:
	// "once <catalogue> names <release>".
	Wait string `json:"wait"`
	// Remedy is the way on: SetRemedy composes it from Wait and the next step
	// for the install's shape.
	Remedy string `json:"remedy"`
}

// SetRemedy composes the hold's remedy from what the run left undone (done,
// "" when it says nothing, as under --check), why a catalogue lags when it
// lags, what the release waits on, and next, the step for this install's shape
// (NextStep). When the install's shape takes a named release (takesTag: abcd
// update itself would swap it, Plan returns nil), an unreadable catalogue
// also names the way that reads none for the swap: a release older than the
// one installed (dcn-2612131251364772). A shape update refuses, a plugin root
// or a Homebrew install, is not sent to a command that refuses it.
func (h *Hold) SetRemedy(next, done string, takesTag bool) {
	var parts []string
	if done != "" {
		parts = append(parts, done)
	}
	if h.Shape == HoldCatalogueBehind {
		parts = append(parts, "the catalogue is repointed on its own pull request after a release publishes")
	}
	parts = append(parts, h.Wait+", "+next)
	if h.Shape == HoldCatalogueUnreadable && takesTag {
		parts = append(parts, "a release older than the one installed reads no catalogue, so to go back meanwhile, name it, as in `abcd update <tag>`")
	}
	h.Remedy = strings.Join(parts, "; ")
}

// The three shapes of a hold.
const (
	// HoldCatalogueBehind: the entry names another release's archive.
	HoldCatalogueBehind = "catalogue-behind"
	// HoldCatalogueMismatch: the entry names the release's archive with a
	// digest the release's checksums.txt does not publish for it.
	HoldCatalogueMismatch = "catalogue-mismatch"
	// HoldCatalogueUnreadable: the catalogue, or the checksums its digest is
	// compared with, could not be read, or the release publishes no digest
	// for its archive, so nothing proves the catalogue names the release. The check fails closed.
	HoldCatalogueUnreadable = "catalogue-unreadable"
)

// hostCatalogue is one host plugin catalogue abcd publishes to: a file on the
// release repository's default branch, and the plugin entry in it.
type hostCatalogue struct {
	path   string
	plugin string
}

// hostCatalogues are every catalogue a release waits on. One today.
var hostCatalogues = []hostCatalogue{{path: launch.CatalogFile, plugin: "abcd"}}

// catalogueHosts are the hosts a catalogue read may reach: the origin's own,
// and the one GitHub redirects a default-branch file to.
var catalogueHosts = []string{"raw.githubusercontent.com"}

const maxCatalogueBytes = 1 << 20 // 1 MiB: the catalogue is a few hundred bytes

// releaseOfArchive reads the release tag out of a release-asset address.
var releaseOfArchive = regexp.MustCompile(`/releases/download/([^/]+)/[^/]+$`)

// CatalogueHold reads every host plugin catalogue on the release origin's
// default branch and returns why tag is not offered yet, or nil when every
// one names it. named is true when the person named tag: a catalogue that has
// already moved past a release named on purpose does not hold it, since naming
// an older release is the one way back (ahoy.LowerReleaseMarkCommand).
func CatalogueHold(tag string, named bool) *Hold {
	a, err := NewReleaseAssets(core.ReleaseOrigin)
	if err != nil {
		return unreadableHold(tag, "", err)
	}
	return a.u.CatalogueHold(tag, named)
}

// CatalogueHold is the package function over this updater's origin.
func (u *Updater) CatalogueHold(tag string, named bool) *Hold {
	if !tagShape.MatchString(tag) {
		return unreadableHold(tag, "", fmt.Errorf("%q is not a release tag", tag))
	}
	for _, c := range hostCatalogues {
		if h := u.catalogueHold(c, tag, named); h != nil {
			return h
		}
	}
	return nil
}

func (u *Updater) catalogueHold(c hostCatalogue, tag string, named bool) *Hold {
	src := u.origin + "/raw/HEAD/" + c.path
	pin, err := u.readCataloguePin(src, c.plugin)
	if err != nil {
		return unreadableHold(tag, src, fmt.Errorf("reading %s on the default branch: %w", c.path, err))
	}
	archive := launch.PluginArchiveName(c.plugin, strings.TrimPrefix(tag, "v"))
	if pin.URL != u.assetURL(tag, archive) {
		names := ""
		if m := releaseOfArchive.FindStringSubmatch(pin.URL); m != nil && tagShape.MatchString(m[1]) {
			names = m[1]
		}
		if named && names != "" && ahoy.ReleaseOlder(tag, names) {
			return nil
		}
		still := names
		switch {
		case pin.URL == "":
			still = "no release archive"
		case names == "":
			still = "an archive that is not " + tag + "'s (" + pin.URL + ")"
		}
		return finished(&Hold{
			Shape:   HoldCatalogueBehind,
			Source:  src,
			Names:   names,
			Summary: tag + " is out, but its plugin catalogue is not yet",
			Detail:  "the " + c.plugin + " entry in " + c.path + " on the default branch still names " + still,
			Wait:    "once " + c.path + " names " + tag,
		})
	}
	sums, found, err := u.fetchChecksums(tag)
	if err != nil {
		return unreadableHold(tag, src, fmt.Errorf("reading %s's checksums.txt to compare the catalogue's digest: %w", tag, err))
	}
	want := ""
	if found {
		want = sums[archive]
	}
	if want == "" {
		// A release that publishes no digest for its plugin archive proves
		// nothing about the catalogue's: held, failing closed.
		return unreadableHold(tag, src, fmt.Errorf("the release publishes no sha256 for %s in a checksums.txt, so the catalogue's digest cannot be compared", archive))
	}
	if !strings.EqualFold(pin.SHA256, want) {
		return finished(&Hold{
			Shape:   HoldCatalogueMismatch,
			Source:  src,
			Names:   tag,
			Summary: tag + " is out, but its plugin catalogue does not match it",
			Detail: "the " + c.plugin + " entry in " + c.path + " names " + tag + "'s archive with sha256 " + pin.SHA256 +
				", where the release's checksums.txt names " + want,
			Wait: "once " + c.path + " names " + tag + "'s checksum",
		})
	}
	return nil
}

// cataloguePin is the source a catalogue entry installs the plugin from.
type cataloguePin struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

// readCataloguePin reads the catalogue at src and returns plugin's source.
func (u *Updater) readCataloguePin(src, plugin string) (cataloguePin, error) {
	body, _, err := getVia(u.catalogue, src, maxCatalogueBytes, nil)
	if err != nil {
		var nf *notFoundError
		if errors.As(err, &nf) {
			return cataloguePin{}, errors.New("not found")
		}
		return cataloguePin{}, err
	}
	defer body.Close()
	raw, err := io.ReadAll(body)
	if err != nil {
		return cataloguePin{}, err
	}
	var doc struct {
		Plugins []struct {
			Name   string          `json:"name"`
			Source json.RawMessage `json:"source"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return cataloguePin{}, fmt.Errorf("it is not a plugin catalogue: %w", err)
	}
	for _, p := range doc.Plugins {
		if p.Name != plugin {
			continue
		}
		var pin cataloguePin
		// A source given as a path, not an archive, names no release:
		// the address stays empty and reads as another release's.
		_ = json.Unmarshal(p.Source, &pin)
		return pin, nil
	}
	return cataloguePin{}, fmt.Errorf("it has no %s entry", plugin)
}

func unreadableHold(tag, src string, err error) *Hold {
	return finished(&Hold{
		Shape:   HoldCatalogueUnreadable,
		Source:  src,
		Summary: tag + " is out, but its plugin catalogue could not be read",
		Detail:  err.Error() + "; nothing proves the catalogue names " + tag,
		Wait:    "once the catalogue can be read",
	})
}

// finished gives h the remedy a caller that says nothing else gets: the wait
// and the update verb. A front door composes its own with SetRemedy.
func finished(h *Hold) *Hold {
	h.SetRemedy("run `abcd update`", "", true)
	return h
}

// catalogueDownload is the catalogue read's own download over dl's transport:
// the origin's host and the host GitHub serves a default-branch file from.
func catalogueDownload(u *Updater, origin string) {
	hosts := append([]string(nil), catalogueHosts...)
	if parsed, err := url.Parse(origin); err == nil {
		hosts = append(hosts, parsed.Host)
	}
	u.catalogue = u.dl.Sibling(hosts...)
}
