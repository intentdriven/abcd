package loop

// drawnremoval.go hands the drive's dry run of a worktree's removal
// (landremoval.go) to the sweep abcd runs on its own, which removes worktrees
// with nobody there either (iss-2611281623098395).

import "context"

// DrawnRemoval is the dry run of one worktree's removal, drawn by the act that
// will make it.
type DrawnRemoval struct {
	repoRoot, worktree string
	row                removalRow
}

// DrawRemoval draws the dry run of the removal of the worktree at worktree.
func DrawRemoval(ctx context.Context, repoRoot, worktree string) DrawnRemoval {
	return DrawnRemoval{repoRoot: repoRoot, worktree: worktree, row: showRemoval(ctx, repoRoot, worktree)}
}

// Changed draws the removal again, just before it is made, and names what
// differs from the first draw, or why either could not be read; "" when the
// removal may go on.
func (d DrawnRemoval) Changed(ctx context.Context) string {
	return showRemoval(ctx, d.repoRoot, d.worktree).changedSince(d.row)
}

// Listed is what the dry run listed beyond the commits, which a removal takes
// with the worktree, for the act's report; "" when it listed nothing.
func (d DrawnRemoval) Listed() string {
	if len(d.row.Taken) == 0 {
		return ""
	}
	return laneRetired{Shown: d.row}.note()
}
