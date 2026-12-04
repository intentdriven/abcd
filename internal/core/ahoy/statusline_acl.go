package ahoy

import (
	"errors"
	"slices"
	"strings"
)

// aclWriteGrant reports whether path's access-control list carries an allow
// entry that lets an account other than path's owner change what it holds
// (aclWritesRights), and an error when the list could not be read. It is the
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

// aclListWriteGrant reads /bin/ls -lde's listing of one path: a long listing
// line whose third field is the owner's name, then one line per entry,
// "<n>: <who> [inherited] allow|deny <right>,<right>...". The kind is the
// second field from the end and the rights the last, as the hook shims read
// them, so a name holding the word deny cannot stand in for the kind. It
// reports whether an allow entry for anyone but "user:<owner>" grants one of
// aclWritesRights. A line it cannot read so is errACLUnread, never skipped,
// so a reading it does not understand refuses rather than admits.
func aclListWriteGrant(listing string) (bool, error) {
	lines := strings.Split(strings.TrimRight(listing, "\n"), "\n")
	head := strings.Fields(lines[0])
	if len(head) < 3 {
		return false, errACLUnread
	}
	owner := "user:" + head[2]
	for _, line := range lines[1:] {
		f := strings.Fields(line)
		if len(f) < 4 || !strings.HasSuffix(f[0], ":") {
			return false, errACLUnread
		}
		switch f[len(f)-2] {
		case "deny":
			continue
		case "allow":
		default:
			return false, errACLUnread
		}
		if f[1] == owner {
			continue
		}
		for _, right := range strings.Split(f[len(f)-1], ",") {
			if slices.Contains(aclWritesRights, right) {
				return true, nil
			}
		}
	}
	return false, nil
}
