package ahoy

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// aclWriteGrant reports whether path's access-control list carries an allow
// entry that lets an account other than path's owner change what it holds
// (aclWritesRights) and, when it does, that entry's number, which
// `chmod -a#` takes; and an error when the list could not be read. It is the
// one reading of a list the status-line check makes, readACL on the platform
// that keeps lists the mode bits do not show (macOS); elsewhere there is none
// to read. A var so a test can stand a reading in; production never
// reassigns it.
var aclWriteGrant = readACL

// aclWritesRights are the rights an allow entry may not give an account
// other than the owner: writing a file or adding to it, adding a file or a
// folder to a directory or deleting one in it, and changing the list or the
// owner, either of which grants the rest. A directory's add_subdirectory and
// a file's append are the same right, printed by what it names.
var aclWritesRights = []string{
	"write", "append", "add_file", "add_subdirectory", "delete_child",
	"writesecurity", "chown", "generic_write", "generic_all",
}

// errACLUnread is aclListWriteGrant's refusal of text it cannot read as
// /bin/ls -lde's listing of one path.
var errACLUnread = errors.New("its access-control list could not be read")

// aclUnread is errACLUnread carrying why the list could not be read, on one
// line, since it ends up in a one-line refusal.
func aclUnread(err error) error { return fmt.Errorf("%w: %v", errACLUnread, err) }

// aclListWriteGrant reads /bin/ls -lde's listing of one path: a long listing
// line whose third field is the owner's name, then one line per entry,
// "<n>: <who> [inherited] allow|deny <right>,<right>...". The kind is the
// second field from the end and the rights the last, as the hook shims read
// them, so a name holding the word deny cannot stand in for the kind. It
// reports whether an allow entry for anyone but "user:<owner>" grants one of
// aclWritesRights, and the first such entry's number. A line it cannot read
// so, one whose number is not digits among them, is errACLUnread, never
// skipped, so a reading it does not understand refuses rather than admits.
func aclListWriteGrant(listing string) (entry int, granted bool, err error) {
	lines := strings.Split(strings.TrimRight(listing, "\n"), "\n")
	head := strings.Fields(lines[0])
	if len(head) < 3 {
		return 0, false, errACLUnread
	}
	owner := "user:" + head[2]
	for _, line := range lines[1:] {
		f := strings.Fields(line)
		if len(f) < 4 || !strings.HasSuffix(f[0], ":") {
			return 0, false, errACLUnread
		}
		n, err := strconv.Atoi(strings.TrimSuffix(f[0], ":"))
		if err != nil || n < 0 || strings.ContainsAny(f[0], "+-") {
			return 0, false, errACLUnread
		}
		switch f[len(f)-2] {
		case "deny":
			continue
		case "allow":
		default:
			return 0, false, errACLUnread
		}
		if f[1] == owner {
			continue
		}
		for _, right := range strings.Split(f[len(f)-1], ",") {
			if slices.Contains(aclWritesRights, right) {
				return n, true, nil
			}
		}
	}
	return 0, false, nil
}
