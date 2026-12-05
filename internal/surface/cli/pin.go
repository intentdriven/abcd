package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// newLaunchPinCommand builds `abcd launch pin`, the move of the plugin
// marketplace entry to a release's archive once the release serves it
// (iss-2612040956085416).
//
// The ship leaves the catalog naming the previous release's archive, so a
// listed archive always exists: a ship pull request that named the new archive
// sent every plugin update to a 404 for as long as the release run had not
// published it, and for good when that run failed. The release run cannot move
// the entry itself — it pushes to no branch, its commits would carry a bot
// author the attribution gate refuses, and the default branch takes changes
// only through the merge queue — so this verb makes the move in a checkout,
// and the change lands like any other.
//
// Exit codes:
//
//	0  the catalog names the release's published archive (moved, or already).
//	1  the release does not serve its archive or checksums.txt yet; nothing
//	   was written.
//	2  a structural fault — no dated release, a --tag that is not a release
//	   tag, a catalog pinned to a later release, an archive that fails the
//	   release's own checksum, or a fetch that failed. Nothing was written.
func newLaunchPinCommand(asJSON *bool) *cobra.Command {
	var tag string
	cmd := &cobra.Command{
		Use: "pin [--tag <vX.Y.Z>]",
		Long: `Move the plugin marketplace entry to a release's archive, once the release
serves it. The archive and the release's checksums.txt are fetched from the
repository plugin.json names, the archive must match its checksum, and the
entry is pinned to its address and the digest of the served bytes. Run it
after the release is published, then land the change: until then the entry
keeps naming the previous release's archive, which exists.

Without --tag the release is the one CHANGELOG.md dates newest.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			art, err := launchArtefact("abcd launch pin", cwd)
			if err != nil {
				return err
			}
			if !art.IsPlugin() {
				return &exitError{Code: 2, Msg: "abcd launch pin: the declared artefact kind is " + string(art.Kind) +
					" (" + launch.ArtefactRelPath + "), which ships no plugin archive (nothing was written)"}
			}
			declared, err := launch.DeclaresPluginArchive(cwd)
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch pin: " + scrubPaths(err)}
			}
			if !declared {
				return &exitError{Code: 2, Msg: "abcd launch pin: " + archiveUnpinnedReason}
			}
			version, err := pinVersion(cwd, tag)
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch pin: " + scrubPaths(err)}
			}
			origin, err := launch.ReleaseRepository(cwd)
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch pin: " + scrubPaths(err)}
			}
			f, _, err := newReleaseAssetFetcher(origin)
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch pin: " + scrubPaths(err)}
			}
			res, err := launch.PinPublishedArchive(cwd, version, loudFetcher{inner: f, w: cmd.ErrOrStderr(), origin: origin})
			if errors.Is(err, launch.ErrArchiveNotPublished) {
				return &exitError{Code: 1, Msg: "abcd launch pin: " + scrubPaths(err) +
					"; the entry still names the previous release's archive — run this again once the release is published"}
			}
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch pin: " + scrubPaths(err)}
			}
			if res.Changed {
				// The catalog is part of the committed surface snapshot, so the
				// snapshot moves with it.
				if err := refreshSurfaceSnapshot(cwd); err != nil {
					return &exitError{Code: 2, Msg: "abcd launch pin: the entry moved, the surface snapshot did not: " + scrubPaths(err)}
				}
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { renderPin(w, res) })
		},
	}
	cmd.Flags().StringVar(&tag, "tag", "", "the release to pin (default: the one CHANGELOG.md dates newest)")
	return cmd
}

// pinVersion is the version --tag names, or the newest dated CHANGELOG
// release when it names none.
func pinVersion(repoRoot, tag string) (string, error) {
	if tag != "" {
		v, err := launch.ParseReleaseTag(tag)
		if err != nil {
			return "", errors.New("--tag is not a vX.Y.Z release tag")
		}
		return v.String(), nil
	}
	releases, found, err := changelog.DatedReleases(repoRoot)
	if err != nil {
		return "", err
	}
	if !found || len(releases) == 0 {
		return "", errors.New("CHANGELOG.md dates no release, so there is no release to pin")
	}
	v, err := launch.ParseSemver(strings.TrimPrefix(releases[0].Version, "v"))
	if err != nil {
		return "", err
	}
	return v.String(), nil
}

// renderPin writes the human rendering of `abcd launch pin`.
func renderPin(w io.Writer, res launch.PublishedPin) {
	if !res.Changed {
		fmt.Fprintf(w, "abcd launch pin — %s already names v%s's published archive; nothing changed\n", launch.CatalogFile, res.Version)
		fmt.Fprintf(w, "  url:     %s\n", termsafe.Sanitize(res.Pin.URL))
		fmt.Fprintf(w, "  sha256:  %s\n", res.Pin.SHA256)
		return
	}
	fmt.Fprintf(w, "abcd launch pin — %s now names v%s's published archive (%d bytes)\n", launch.CatalogFile, res.Version, res.Bytes)
	fmt.Fprintf(w, "  url:     %s\n", termsafe.Sanitize(res.Pin.URL))
	fmt.Fprintf(w, "  sha256:  %s\n", res.Pin.SHA256)
	if res.Previous.URL != "" {
		fmt.Fprintf(w, "  was:     %s\n", termsafe.Sanitize(res.Previous.URL))
	}
	fmt.Fprintln(w, "  next:    commit the catalog and land it, so plugin updates reach this release")
}
