package release

import (
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/surface"
)

// CutOutputsAt are the paths a release cut writes in the repository at root,
// as commit's tree declares them, a trailing slash naming a directory. `abcd
// launch ship --changelog-json` writes the changelog, the release page, the
// archive of the outgoing one and, when commit's .abcd/config.json declares
// one, the release digest; `abcd launch pin`, once the release is published,
// writes the catalog pin and the surface snapshot. The receipt carry and the
// receipts check (lint.CarryReceipts,
// lint.CheckReleaseReceipts, iss-2612022218233502) hold the brief cross-check
// to none of them, so a roll that changes only the cut's own outputs leaves
// its review standing. They compare commits, so the declaration is read from
// the commit judged and never from the working tree. The intent records whose
// missed target a cut moves are not among them: the cross-check reads the
// design record they sit in.
func CutOutputsAt(root, commit string) ([]string, error) {
	out := []string{changelogFile, PageFile, ArchiveDir + "/", launch.CatalogFile, surface.SnapshotPath}
	digest, err := declaredDigestAt(root, commit)
	if err != nil {
		return nil, err
	}
	if digest != "" {
		out = append(out, digest)
	}
	return out, nil
}
