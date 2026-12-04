package ahoy

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

// aclReadTimeout bounds one /bin/ls of a list: the check runs in hooks and
// at session start, on the host's clock, and a listing that does not come
// back in time is unread, so refused.
const aclReadTimeout = 5 * time.Second

// readACL reads path's access-control list from /bin/ls -lde, the reader
// macOS ships, which needs no cgo, and judges it with aclListWriteGrant. A
// path whose name holds a line break is not read, since the listing could
// not be told from its name.
func readACL(path string) (entry int, granted bool, err error) {
	if strings.ContainsRune(path, '\n') {
		return 0, false, errACLUnread
	}
	ctx, cancel := context.WithTimeout(context.Background(), aclReadTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/ls", "-lde", "--", path)
	cmd.Env = []string{"LC_ALL=C"}
	out, err := cmd.Output()
	if err != nil {
		return 0, false, errors.Join(errACLUnread, err)
	}
	return aclListWriteGrant(string(out))
}
