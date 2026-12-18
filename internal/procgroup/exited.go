package procgroup

import (
	"os/exec"
)

// AwaitExit blocks until the started command has exited, without reaping it:
// its pid stays its own, and so does the id of the group it led, until cmd.Wait
// is called. Whoever must signal what the command left of its group (KillLeft)
// does it between this and the Wait, since once the leader is reaped and the
// group empty the system may give that number to another group. It returns
// errors.ErrUnsupported where the system has no such wait, and then the only
// order left is Wait first.
func AwaitExit(cmd *exec.Cmd) error {
	return awaitExit(cmd.Process.Pid)
}
