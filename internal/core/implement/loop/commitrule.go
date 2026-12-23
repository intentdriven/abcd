package loop

import "github.com/intentdriven/abcd/internal/abcdhome"

// commitMessageRule is where a lane's implementer keeps its working files, and
// the check it makes after each commit (iss-2612230539037074): every agent a
// session starts shares the host's scratchpad, and two builders that chose one
// file name there committed with one another's message. Every implementer brief
// carries it once; a fix round reads the lane's brief.
var commitMessageRule = "## Working files\n\n" +
	"Keep a file for your lane's own work, such as a commit message, in your worktree's `.abcd/.work.local/`.\n" +
	"A copy of the tree to test on, or anything else you write to read back, goes in a directory of its own\n" +
	"that you make under `" + abcdhome.Display() + "/`, outside every working tree, and never in the host's shared\n" +
	"scratchpad, not even for one turn: the host's scratchpad is shared by every agent of the session.\n" +
	"Remove your own copy by its exact path when you are done with it, except in a lane of a drive,\n" +
	"whose home is emptied between stages.\n" +
	"After each commit, read the message back with `git log -1 --format=%B`, compare its subject and its\n" +
	"`Assisted-by:`, `Refs:` and `Resolves:` lines with what you meant, and make a wrong commit again\n" +
	"before anything is pushed.\n\n"
