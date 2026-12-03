package release

import (
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/surface"
)

// CutOutputs are the paths `abcd launch ship --changelog-json` writes in the
// repository at root, a trailing slash naming a directory: the changelog, the
// release page and the archive of the outgoing one, the release digest when
// the repository declares one, and the catalog pin and surface snapshot a
// plugin archive's pin rewrites. The receipt carry
// (lint.CarryReceipts, iss-2612022218233502) holds the brief cross-check to
// none of them, so a roll that changes only the cut's own outputs leaves its
// review standing. The intent records whose missed target a cut moves are
// not among them: the cross-check reads the design record they sit in.
func CutOutputs(root string) ([]string, error) {
	out := []string{changelogFile, PageFile, ArchiveDir + "/", launch.CatalogFile, surface.SnapshotPath}
	digest, err := declaredDigest(root)
	if err != nil {
		return nil, err
	}
	if digest != "" {
		out = append(out, digest)
	}
	return out, nil
}
