package loop

// commitMessageRule is where a lane's implementer keeps a file it writes and
// reads back, and the check it makes after each commit (iss-2612230539037074):
// every agent a session starts shares the host's scratchpad, and two builders
// that chose one file name there committed with one another's message. Every
// implementer brief carries it once; a fix round reads the lane's brief.
const commitMessageRule = "## Commit messages\n\n" +
	"Keep a file you write and read back, such as a commit message, in your worktree's `.abcd/.work.local/`:\n" +
	"the host's scratchpad is shared by every agent of the session. After each commit, read the message back\n" +
	"with `git log -1 --format=%B`, compare its subject and its `Assisted-by:`, `Refs:` and `Resolves:`\n" +
	"lines with what you meant, and make a wrong commit again before anything is pushed.\n\n"
