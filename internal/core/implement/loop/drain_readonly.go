package loop

// drain_readonly.go — the drain's state read for a reader outside the drive
// (spc-2610040741034208 step 11): the dashboard's snapshot, and from steps 12
// and 13 its lanes and hand-backs. A file of its own, so the drive's files
// stay the drive's.

// ReadDrain reads the drain's state in the checkout at repoRoot through the
// drain's own reader, readDrain, so a state the drain never writes, one
// larger than its bound, one a commit carries or a newer abcd's is refused
// here as it is anywhere the drain is read; an older version's is read as
// the current one in memory alone. live is false when there is no state, or
// the drain there has ended. It writes nothing: no file, no folder, and no
// state migrated on disk.
func ReadDrain(repoRoot string) (st DrainState, live bool, err error) {
	return readDrain(repoRoot)
}
