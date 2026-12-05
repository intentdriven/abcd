package ahoy

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The hook shims' reading of an access-control list (zE in hooks/*.sh) and
// aclListWriteGrant read the same /bin/ls -lde listing; these tests run zE,
// taken by text from a hook file, against canned listings, and hold the Go
// reader to the same table.

const (
	shimACLUnread = "could not be examined"
	shimACLGrant  = "lets another account write to it through its access-control list"
	// shimACLHead is a listing's first line: the owner is alice.
	shimACLHead = "drwxr-xr-x+ 2 alice  staff  64  4 Dec 16:50 /Users/alice/.local/bin\n"
)

// shimACLLongEntry is an entry number of 25 digits, past any int.
const shimACLLongEntry = "1234567890123456789012345"

// shimACLGrantAt is zw for a grant by entry n: its number, a colon, then
// shimACLGrant; the shims name the number in `chmod -a#`.
func shimACLGrantAt(n int) string { return strconv.Itoa(n) + ":" + shimACLGrant }

// shimACLListings is the table both readers are held to: a listing, what
// the shims set zw to, and so what aclListWriteGrant returns (unread for
// shimACLUnread, a grant by entry n for shimACLGrantAt(n), neither for "").
// goWant, when set, is the Go reader's answer where it differs from the
// shims'; both answers refuse.
var shimACLListings = []struct {
	name    string
	listing string
	want    string
	goWant  string
}{
	{"no list", shimACLHead, "", ""},
	{"no listing at all", "", shimACLUnread, ""},
	{"a first line with too few fields", "drwxr-xr-x+ 2\n 0: user:bob allow list\n", shimACLUnread, ""},
	{"an entry line with too few fields", shimACLHead + " 0: allow list\n", shimACLUnread, ""},
	{"an entry line not led by its number", shimACLHead + " x user:bob allow list\n", shimACLUnread, ""},
	{"an entry number that is no number", shimACLHead + " x: user:bob allow write\n", shimACLUnread, ""},
	{"an entry with no number", shimACLHead + " : user:bob allow write\n", shimACLUnread, ""},
	{"a signed entry number", shimACLHead + " +1: user:bob allow write\n", shimACLUnread, ""},
	{"an entry number with two colons", shimACLHead + " 0:: user:bob allow write\n", shimACLUnread, ""},
	{"an entry number holding a colon", shimACLHead + " 1:2: user:bob allow write\n", shimACLUnread, ""},
	// A number too long for an int: the shims, which compare text, name it in
	// the grant; the Go reader cannot parse it and refuses the listing unread.
	{"an entry number too long for an int", shimACLHead + " " + shimACLLongEntry + ": user:bob allow write\n", shimACLLongEntry + ":" + shimACLGrant, shimACLUnread},
	{"an unknown kind", shimACLHead + " 0: user:bob permit list\n", shimACLUnread, ""},
	{"a deny line", shimACLHead + " 0: group:everyone deny add_file\n", "", ""},
	{"an allow line with a write right", shimACLHead + " 0: group:everyone allow add_file\n", shimACLGrantAt(0), ""},
	{"an allow line after a deny", shimACLHead + " 0: group:everyone deny delete\n 1: user:bob allow delete_child\n", shimACLGrantAt(1), ""},
	{"an allow line granting write", shimACLHead + " 0: user:bob allow write\n", shimACLGrantAt(0), ""},
	{"an allow line granting append", shimACLHead + " 0: user:bob allow append\n", shimACLGrantAt(0), ""},
	{"an allow line granting add_file", shimACLHead + " 0: user:bob allow add_file\n", shimACLGrantAt(0), ""},
	{"an allow line granting add_subdirectory", shimACLHead + " 0: user:bob allow add_subdirectory\n", shimACLGrantAt(0), ""},
	{"an allow line granting delete_child", shimACLHead + " 0: user:bob allow delete_child\n", shimACLGrantAt(0), ""},
	{"an allow line granting writesecurity", shimACLHead + " 0: user:bob allow writesecurity\n", shimACLGrantAt(0), ""},
	{"an allow line granting chown", shimACLHead + " 0: user:bob allow chown\n", shimACLGrantAt(0), ""},
	{"an allow line granting generic_write", shimACLHead + " 0: user:bob allow generic_write\n", shimACLGrantAt(0), ""},
	{"an allow line granting generic_all", shimACLHead + " 0: user:bob allow generic_all\n", shimACLGrantAt(0), ""},
	{"a write right amid reading rights", shimACLHead + " 0: user:bob allow list,search,add_file,readattr\n", shimACLGrantAt(0), ""},
	{"an allow line with reading only", shimACLHead + " 0: group:everyone allow list,search,readattr\n", "", ""},
	{"an allow line for the owner", shimACLHead + " 0: user:alice allow add_file,delete_child\n", "", ""},
	{"an inherited allow line", shimACLHead + " 0: user:bob inherited allow write\n", shimACLGrantAt(0), ""},
	{"a name holding the word deny", shimACLHead + " 0: group:x deny y allow add_file\n", shimACLGrantAt(0), ""},
	{"an allow line late in the list", shimACLHead + " 0: user:alice allow write\n 1: group:everyone deny delete\n 2: user:bob allow list\n 12: user:carol allow append\n", shimACLGrantAt(12), ""},
}

// shimZE is the zE function of hooks/pre-tool-use.sh, by text, with /bin/ls
// -lde and uname replaced by the scripts $ABCD_TEST_LS and $ABCD_TEST_UNAME
// name. Every shim carries the same rung (TestBinaryHooksShareOnePathRung).
func shimZE(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "hooks", "pre-tool-use.sh"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	i := strings.Index(text, "zE() {")
	j := strings.Index(text, " zJ() {")
	if i < 0 || j < i {
		t.Fatal("hooks/pre-tool-use.sh carries no zE before zJ")
	}
	fn := text[i:j]
	for _, r := range [][2]string{
		{`/bin/ls -lde "$1"`, `"$ABCD_TEST_LS" "$1"`},
		{`command -p uname -s`, `"$ABCD_TEST_UNAME"`},
	} {
		if strings.Count(fn, r[0]) != 1 {
			t.Fatalf("zE calls %q %d times, want once", r[0], strings.Count(fn, r[0]))
		}
		fn = strings.Replace(fn, r[0], r[1], 1)
	}
	return fn
}

// runShimZE runs fn under sh with zO preset to zO, a uname printing uname, and
// an ls printing listing, and returns zw.
func runShimZE(t *testing.T, fn, zO, uname, listing string) string {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh unavailable")
	}
	dir := t.TempDir()
	write := func(name, body string, mode os.FileMode) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), mode); err != nil {
			t.Fatal(err)
		}
		return p
	}
	listFile := write("listing", listing, 0o644)
	ls := write("ls", "#!/bin/sh\ncat \"$ABCD_TEST_LISTING\"\n", 0o755)
	un := write("uname", "#!/bin/sh\nprintf '%s' \"$ABCD_TEST_UNAME_SAYS\"\n", 0o755)
	script := write("run.sh", fn+"\nzO=\"$1\"; zw=\"\"; zE /Users/alice/.local/bin; printf '%s' \"$zw\"\n", 0o644)
	cmd := exec.Command("sh", script, zO)
	cmd.Env = []string{
		"PATH=/usr/bin:/bin",
		"ABCD_TEST_LS=" + ls, "ABCD_TEST_LISTING=" + listFile,
		"ABCD_TEST_UNAME=" + un, "ABCD_TEST_UNAME_SAYS=" + uname,
	}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("zE did not run: %v", err)
	}
	return string(out)
}

// TestShimACLReadingMatchesTheTable: on macOS the shims refuse an entry line
// they cannot read, one whose number is not digits, an unknown kind and a
// listing with no first line, skip a deny line, refuse an allow line granting
// a write right to anyone but the owner, naming its number, and admit one
// granting reading; and aclListWriteGrant gives the same answer for every
// listing.
func TestShimACLReadingMatchesTheTable(t *testing.T) {
	fn := shimZE(t)
	for _, c := range shimACLListings {
		t.Run(c.name, func(t *testing.T) {
			if got := runShimZE(t, fn, "Darwin", "", c.listing); got != c.want {
				t.Errorf("the shims' zw = %q, want %q", got, c.want)
			}
			entry, grant, err := aclListWriteGrant(c.listing)
			var got string
			switch {
			case errors.Is(err, errACLUnread):
				got = shimACLUnread
			case err != nil:
				t.Fatalf("aclListWriteGrant: %v", err)
			case grant:
				got = shimACLGrantAt(entry)
			}
			want := c.want
			if c.goWant != "" {
				want = c.goWant
			}
			if got != want {
				t.Errorf("aclListWriteGrant reads %q, want %q", got, want)
			}
		})
	}
}

// TestShimACLReadingNeedsTheSystemsName: the shims read a list only where
// uname says Darwin; an empty uname is refused as unexamined rather than
// taken as another system, and another system's name reads no list.
func TestShimACLReadingNeedsTheSystemsName(t *testing.T) {
	fn := shimZE(t)
	grant := shimACLHead + " 0: group:everyone allow add_file\n"
	for _, c := range []struct {
		name, uname, want string
	}{
		{"an empty uname", "", shimACLUnread},
		{"Darwin", "Darwin", shimACLGrantAt(0)},
		{"Linux", "Linux", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := runShimZE(t, fn, "", c.uname, grant); got != c.want {
				t.Errorf("zw = %q under uname %q, want %q", got, c.uname, c.want)
			}
		})
	}
}

// TestShimDirectoryJudgementRefusesANewline: the shims' judgement of one
// directory (zJ in hooks/*.sh, taken by text with /bin/ls -ldn replaced by a
// canned listing and the list reading by a stub that finds it clean) refuses
// a path holding a newline as unexamined, as readACL does, once its owner
// and mode bits pass; a mode refusal is still named first.
func TestShimDirectoryJudgementRefusesANewline(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh unavailable")
	}
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "hooks", "pre-tool-use.sh"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	i, j := strings.Index(text, "zJ() {"), strings.Index(text, " zD() {")
	if i < 0 || j < i {
		t.Fatal("hooks/pre-tool-use.sh carries no zJ before zD")
	}
	fn := text[i:j]
	const ls = `/bin/ls -ldn "$1"`
	if strings.Count(fn, ls) != 1 {
		t.Fatalf("zJ calls %q %d times, want once", ls, strings.Count(fn, ls))
	}
	fn = strings.Replace(fn, ls, `"$ABCD_TEST_LS" "$1"`, 1)
	const newline = `zN=$(printf '\n_'); zN=${zN%_};`
	if !strings.Contains(text, newline) {
		t.Fatalf("hooks/pre-tool-use.sh does not set zN with %q", newline)
	}
	for _, c := range []struct {
		name, path, mode, want string
	}{
		{"a clean path", "/a/clean", "drwxr-xr-x@", ""},
		{"a path holding a newline", "/a/first\nsecond", "drwxr-xr-x@", "could not be examined"},
		{"a path holding a newline with no mark", "/a/first\nsecond", "drwxr-xr-x", "could not be examined"},
		{"a group-writable path holding a newline", "/a/first\nsecond", "drwxrwxr-x@", "is writable by its group"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			listing := filepath.Join(dir, "listing")
			if err := os.WriteFile(listing, []byte(c.mode+" 2 501 20 64 4 Dec 16:50 "+c.path+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			fake := filepath.Join(dir, "ls")
			if err := os.WriteFile(fake, []byte("#!/bin/sh\ncat \"$ABCD_TEST_LISTING\"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			script := filepath.Join(dir, "run.sh")
			body := newline + "\nzE() { :; }\n" + fn + "\nzu=501; zJ \"$1\"; printf '%s' \"$zw\"\n"
			if err := os.WriteFile(script, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("sh", script, c.path)
			cmd.Env = []string{"PATH=/usr/bin:/bin", "ABCD_TEST_LS=" + fake, "ABCD_TEST_LISTING=" + listing}
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("zJ did not run: %v", err)
			}
			if string(out) != c.want {
				t.Errorf("zw = %q, want %q", out, c.want)
			}
		})
	}
}
