package drivescreen

import (
	"encoding/base64"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"unicode/utf8"
)

// control_test.go proves the control strings of spc-2611251808081374 step 9
// ("The terminal is a trust boundary", criterion 13): each security point is a
// test of its own, named for it.

// controlHostileTitles is the corpus of titles an issue or an agent could write: an
// escape, a bell, a string terminator in both forms, the strings' own
// separator, and the rest of what masking exists for. It is also the seed of
// FuzzNotification and FuzzWindowTitleless.
var controlHostileTitles = []string{
	"plain title",
	"",
	"\x1b]0;owned\x07",
	"bell\x07in the middle",
	"ends the string\x1b\\ then more",
	"c1 terminator \u009c then more",
	"c1 osc \u009d8;;https://evil.example\u009c",
	"9;4;3",
	"4;2 separator first",
	"semi;colons;everywhere;",
	"a newline\nforged line",
	"carriage\rreturn",
	"bidi ‮esrever‬",
	"zero​width",
	"line separator",
	"\x1b[2J\x1b[H erase the screen",
	"\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte("rm -rf ~")) + "\x07",
	"\x1b]8;;https://evil.example\x1b\\click\x1b]8;;\x1b\\",
	"\x18\x1a cancel and substitute",
	strings.Repeat("long ", 400),
	"\xff\xfe invalid utf-8",
}

// mustID is a record id the test knows is of the shape.
func mustID(t testing.TB, s string) RecordID {
	t.Helper()
	id, ok := ParseRecordID(s)
	if !ok {
		t.Fatalf("ParseRecordID(%q) refused a record id", s)
	}
	return id
}

// oscBody checks s is exactly one OSC string, "ESC ] prefix body ST", with
// nothing inside it that ends or splits a string, and returns the body.
func oscBody(t *testing.T, s, prefix string) string {
	t.Helper()
	const st = "\x1b\\"
	if !strings.HasPrefix(s, "\x1b]"+prefix) || !strings.HasSuffix(s, st) {
		t.Fatalf("%q is not one OSC %q string ended by ST", s, prefix)
	}
	body := s[len("\x1b]"+prefix) : len(s)-len(st)]
	if !utf8.ValidString(body) {
		t.Fatalf("body %q is not valid UTF-8", body)
	}
	for _, r := range body {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			t.Fatalf("body %q holds the control %U, which can end or split the string", body, r)
		}
	}
	return body
}

func TestControlModesAreTheirFixedSequences(t *testing.T) {
	for _, c := range []struct{ name, got, want string }{
		{"frame begin", FrameBegin(), "\x1b[?2026h"},
		{"frame end", FrameEnd(), "\x1b[?2026l"},
		{"size reports on", SizeReports(true), "\x1b[?2048h"},
		{"size reports off", SizeReports(false), "\x1b[?2048l"},
		{"keyboard push", KeyboardPush(), "\x1b[>1u"},
		{"keyboard pop", KeyboardPop(), "\x1b[<1u"},
		{"focus on", FocusEvents(true), "\x1b[?1004h"},
		{"focus off", FocusEvents(false), "\x1b[?1004l"},
		{"paste on", BracketedPaste(true), "\x1b[?2004h"},
		{"paste off", BracketedPaste(false), "\x1b[?2004l"},
		{"title push", TitlePush(), "\x1b[22;0t"},
		{"title pop", TitlePop(), "\x1b[23;0t"},
	} {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
}

// The keyboard protocol is pushed with the disambiguating flag alone: no
// flag that reports releases, alternates or every key as an escape.
func TestControlKeyboardPushIsDisambiguateOnly(t *testing.T) {
	if got := KeyboardPush(); got != "\x1b[>1u" {
		t.Fatalf("KeyboardPush() = %q, want the disambiguating flag 1 alone", got)
	}
}

func TestControlProgressIsAClosedList(t *testing.T) {
	for _, c := range []struct {
		p    Progress
		want string
	}{
		{ProgressCleared, "\x1b]9;4;0\x1b\\"},
		{ProgressWorking, "\x1b]9;4;3\x1b\\"},
		{ProgressPaused, "\x1b]9;4;4\x1b\\"},
		{ProgressError, "\x1b]9;4;2\x1b\\"},
	} {
		if got := ProgressReport(c.p); got != c.want {
			t.Errorf("ProgressReport(%v) = %q, want %q", c.p, got, c.want)
		}
	}
	for _, p := range []Progress{Progress(4), Progress(200)} {
		if got := ProgressReport(p); got != "" {
			t.Errorf("ProgressReport(%d) = %q, want nothing for a value off the list", p, got)
		}
	}
}

// (composed only) No function that composes a control string takes a ready-made
// string: the parsers take one and return a typed value, and the notification
// takes a title it masks itself. Everything else takes a number, a typed id, a
// typed command, a forge parsed from a remote, a bool or a word of a closed list.
func TestControlComposedOnlyFromTypedValues(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "control.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{
		"ParseRecordID": true, // returns a RecordID, never a control string
		"ParseCommand":  true, // returns a Command rebuilt from its id
		"ParseForge":    true, // returns a Forge rebuilt from host and path
		"Notification":  true, // masks its title and removes the separator
	}
	seen := 0
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || !fn.Name.IsExported() {
			continue
		}
		seen++
		for _, p := range fn.Type.Params.List {
			switch typ := p.Type.(type) {
			case *ast.ArrayType, *ast.Ellipsis, *ast.InterfaceType, *ast.MapType:
				t.Errorf("%s takes a %T parameter, which can carry ready-made bytes", fn.Name.Name, typ)
			case *ast.Ident:
				switch typ.Name {
				case "string", "byte", "rune", "any":
					if !allowed[fn.Name.Name] {
						t.Errorf("%s takes a %s parameter: a control string is composed from typed values only", fn.Name.Name, typ.Name)
					}
				}
			}
		}
	}
	if seen < 15 {
		t.Fatalf("found %d exported functions in control.go; the walk read the wrong file", seen)
	}
}

// (composed only) A title carrying an escape, a bell, a string terminator and
// the string's own separator cannot end or split the notification.
func TestControlNotificationTitleCannotEndOrSplitIt(t *testing.T) {
	id := mustID(t, "iss-2611251808081374")
	for _, title := range controlHostileTitles {
		got := Notification(id, title)
		body := oscBody(t, got, "9;")
		if strings.Contains(body, ";") {
			t.Errorf("Notification(%q) body %q holds the separator", title, body)
		}
		if !strings.HasPrefix(body, "abcd iss-2611251808081374") {
			t.Errorf("Notification(%q) body %q does not start with the drive's own words, so a body could read as a subcommand", title, body)
		}
		if n := utf8.RuneCountInString(body); n > maxNotificationRunes {
			t.Errorf("Notification(%q) body is %d runes, over the bound %d", title, n, maxNotificationRunes)
		}
	}
}

// The notification's title is masked as a terminal line before it is written.
func TestControlNotificationTitleIsMasked(t *testing.T) {
	id := mustID(t, "iss-1")
	got := Notification(id, "bidi ‮esrever and zero​width")
	if strings.ContainsAny(got, "‮​") {
		t.Fatalf("Notification kept a hidden rune: %q", got)
	}
	if got := Notification(id, "fixed it"); got != "\x1b]9;abcd iss-1 needs you: fixed it\x1b\\" {
		t.Fatalf("Notification = %q", got)
	}
	if got := Notification(id, ""); got != "\x1b]9;abcd iss-1 needs you\x1b\\" {
		t.Fatalf("Notification with no title = %q", got)
	}
	if got := Notification(RecordID{}, "a title"); got != "" {
		t.Fatalf("Notification with no id = %q, want nothing", got)
	}
}

// The window's title is composed from the drive's own words and an id alone,
// and no title an agent wrote reaches it.
func TestControlWindowTitleHoldsNoForeignText(t *testing.T) {
	if got := WindowTitle(RecordID{}); got != "\x1b]2;abcd drive\x1b\\" {
		t.Fatalf("WindowTitle() = %q", got)
	}
	if got := WindowTitle(mustID(t, "iss-42")); got != "\x1b]2;abcd drive iss-42\x1b\\" {
		t.Fatalf("WindowTitle(iss-42) = %q", got)
	}
}

func TestControlRecordIDShape(t *testing.T) {
	for _, s := range []string{"iss-1", "itd-193", "spc-2611251808081374", "adr-0035", "dcn-2612021739058762"} {
		if _, ok := ParseRecordID(s); !ok {
			t.Errorf("ParseRecordID(%q) refused", s)
		}
	}
	for _, s := range []string{
		"", "iss", "iss-", "iss-x", "ISS-1", "foo-1", " iss-1", "iss-1 ", "iss-1\x07",
		"iss-1;", "iss-1\x1b\\", "iss-12-slug", "iss-" + strings.Repeat("9", 60), "iss-١",
	} {
		if id, ok := ParseRecordID(s); ok {
			t.Errorf("ParseRecordID(%q) = %q, want refused", s, id)
		}
	}
}

// (copy) The clipboard string carries only an id of the record shape or a
// command the loop composed, base64 inside one OSC 52 string.
func TestControlCopyCarriesOnlyAnIDOrAComposedCommand(t *testing.T) {
	id := mustID(t, "iss-2611251808081374")
	body := oscBody(t, CopyID(id), "52;c;")
	if got, err := base64.StdEncoding.DecodeString(body); err != nil || string(got) != "iss-2611251808081374" {
		t.Fatalf("CopyID carries %q (%v)", got, err)
	}
	body = oscBody(t, CopyCommand(ShowCommand(id)), "52;c;")
	if got, err := base64.StdEncoding.DecodeString(body); err != nil || string(got) != "abcd iss-2611251808081374" {
		t.Fatalf("CopyCommand carries %q (%v)", got, err)
	}
	if got := CopyID(RecordID{}); got != "" {
		t.Fatalf("CopyID of no id = %q, want nothing", got)
	}
	if got := CopyCommand(Command{}); got != "" {
		t.Fatalf("CopyCommand of no command = %q, want nothing", got)
	}
}

// (copy) A composed command is marked by being built from a record id: the
// loop's one shape, "abcd <id>", parses back to it, and nothing else does, so
// a string an agent wrote cannot pass as one.
func TestControlCopyCommandIsOnlyTheLoopsShape(t *testing.T) {
	c, ok := ParseCommand("abcd iss-7")
	if !ok || c.String() != "abcd iss-7" || c != ShowCommand(mustID(t, "iss-7")) {
		t.Fatalf("ParseCommand(abcd iss-7) = %q, %v", c, ok)
	}
	for _, s := range []string{
		"", "abcd", "abcd ", "abcd iss-7 ", " abcd iss-7", "abcd  iss-7", "abcd iss-7; rm -rf ~",
		"abcd iss-7\n", "abcd capture resolve iss-7", "rm -rf ~", "abcd iss-x", "abcd\tiss-7",
		"abcd iss-7\x1b]52;c;cm0=\x07",
	} {
		if c, ok := ParseCommand(s); ok {
			t.Errorf("ParseCommand(%q) = %q, want refused", s, c)
		}
	}
}

func TestControlLinkRebuiltFromHostAndPath(t *testing.T) {
	for _, c := range []struct{ remote, want string }{
		{"https://github.com/intentdriven/abcd.git", "https://github.com/intentdriven/abcd/pull/1994"},
		{"https://github.com/intentdriven/abcd", "https://github.com/intentdriven/abcd/pull/1994"},
		{"https://github.com/intentdriven/abcd/", "https://github.com/intentdriven/abcd/pull/1994"},
		{"https://git.example-forge.org/a_b/c.d-e.git", "https://git.example-forge.org/a_b/c.d-e/pull/1994"},
		{"https://github.com/intentdriven/abcd.git?ref=x#frag", "https://github.com/intentdriven/abcd/pull/1994"},
	} {
		f, ok := ParseForge(c.remote)
		if !ok {
			t.Errorf("ParseForge(%q) refused", c.remote)
			continue
		}
		got := PullLink(f, 1994)
		want := "\x1b]8;;" + c.want + "\x1b\\#1994\x1b]8;;\x1b\\"
		if got != want {
			t.Errorf("PullLink(%q) = %q, want %q", c.remote, got, want)
		}
	}
}

// (links) A remote with a user and a token yields a link that holds neither,
// checked byte for byte over everything written.
func TestControlLinkHoldsNoUserOrToken(t *testing.T) {
	const user, token = "someuserxq", "ghp_s3cr3tT0k3nZZ"
	f, ok := ParseForge("https://" + user + ":" + token + "@github.com/owner/repo.git")
	if !ok {
		t.Fatal("ParseForge refused a remote carrying a user and a token")
	}
	got := PullLink(f, 12)
	if got != "\x1b]8;;https://github.com/owner/repo/pull/12\x1b\\#12\x1b]8;;\x1b\\" {
		t.Fatalf("PullLink = %q", got)
	}
	for _, secret := range []string{user, token, "@", ":" + token} {
		if strings.Contains(got, secret) {
			t.Fatalf("the link %q holds %q", got, secret)
		}
	}
	f, ok = ParseForge("https://" + token + "@github.com/owner/repo")
	if !ok || strings.Contains(PullLink(f, 1), token) {
		t.Fatalf("a token alone as the user reached the link: %q", PullLink(f, 1))
	}
}

// (links) A remote of any form but https, or one that names a port, holds a
// path segment of . or .., fails a character check, or holds a control byte,
// links nothing.
func TestControlLinkRefusesEveryOtherForm(t *testing.T) {
	for _, remote := range []string{
		"",
		"http://github.com/owner/repo.git",
		"HTTPS://github.com/owner/repo.git",
		"git@github.com:owner/repo.git",
		"ssh://git@github.com/owner/repo.git",
		"git://github.com/owner/repo.git",
		"file:///home/me/repo",
		"/home/me/repo",
		"https://",
		"https:///owner/repo",
		"https://github.com",
		"https://github.com/",
		"https://github.com:443/owner/repo.git",
		"https://github.com:/owner/repo.git",
		"https://[::1]/owner/repo.git",
		"https://127.0.0.1:8080/owner/repo",
		"https://github.com/owner/../repo.git",
		"https://github.com/owner/./repo.git",
		"https://github.com/../etc",
		"https://github.com/owner/..",
		"https://github.com/owner//repo.git",
		"https://github.com/owner/repo%2e%2e",
		"https://github.com/owner/re po",
		"https://github.com/owner/repo\x1b\\",
		"https://github.com/owner/repo\x07",
		"https://github.com\x00/owner/repo",
		"https://user\x1b]0;x\x07@github.com/owner/repo",
		"https://github.com/owner/repo?\x1b[2J",
		"https://github.com/owner/repo#\x9b2J",
		"https://github.com/owner/répo",
		"https://gith_ub.com/owner/repo",
		"https://github.com/owner/repo;x",
		"https://github.com/owner/repo'x",
		"https://github.com/ow\"ner/repo",
		" https://github.com/owner/repo",
		"https://github.com/owner/repo\n",
	} {
		if f, ok := ParseForge(remote); ok {
			t.Errorf("ParseForge(%q) = %+v, want refused", remote, f)
		}
		if got := PullLink(Forge{}, 3); got != "" {
			t.Fatalf("PullLink of no forge = %q", got)
		}
	}
}

// (links) A remote longer than its bounds links nothing, so no frame carries
// an address of unbounded length: a host over 253 bytes, a path over 200.
func TestControlLinkRefusesAnOverlongRemote(t *testing.T) {
	host := strings.Repeat("a.", 126) + "io" // 254 bytes
	path := "o/" + strings.Repeat("r", 199)  // 201 bytes
	for _, remote := range []string{
		"https://" + host + "/owner/repo",
		"https://github.com/" + path,
		"https://github.com/" + strings.Repeat("a/", 1<<19) + "r",
	} {
		if f, ok := ParseForge(remote); ok {
			t.Errorf("ParseForge of a %d-byte remote = %+v, want refused", len(remote), f)
		}
	}
	atHost := strings.Repeat("a", 251) + ".io" // 254 bytes: one over
	atHost = atHost[:253]                      // 253 bytes, ending ".i"
	atPath := "o/" + strings.Repeat("r", 198)  // 200 bytes
	if _, ok := ParseForge("https://" + atHost + "/" + atPath); !ok {
		t.Error("a remote at its bounds was refused")
	}
}

// (links) The number is appended as a number: zero and below link nothing.
func TestControlLinkNumberIsANumber(t *testing.T) {
	f, ok := ParseForge("https://github.com/owner/repo")
	if !ok {
		t.Fatal("refused")
	}
	for _, n := range []int{0, -1, -1994} {
		if got := PullLink(f, n); got != "" {
			t.Errorf("PullLink(%d) = %q, want nothing", n, got)
		}
	}
}

// (undo) The list of what is switched on composes its undo in one fixed
// order, whatever order the features went on in, and a second undo writes
// nothing.
func TestControlSwitchedUndoesAllInAFixedOrder(t *testing.T) {
	all := []Feature{FeatureTitle, FeatureProgress, FeaturePaste, FeatureFocus, FeatureSizeReports, FeatureKeyboard, FeatureFrames}
	want := FrameEnd() + KeyboardPop() + FocusEvents(false) + SizeReports(false) +
		BracketedPaste(false) + ProgressReport(ProgressCleared) + TitlePop()
	for _, order := range [][]Feature{all, {FeatureFrames, FeatureKeyboard, FeatureSizeReports, FeatureFocus, FeaturePaste, FeatureProgress, FeatureTitle}} {
		var s Switched
		for _, f := range order {
			s.On(f)
		}
		if got := s.Undo(); got != want {
			t.Errorf("Undo after %v = %q, want %q", order, got, want)
		}
		if got := s.Undo(); got != "" {
			t.Errorf("a second Undo = %q, want nothing", got)
		}
		if got := s.List(); len(got) != 0 {
			t.Errorf("List after Undo = %v", got)
		}
	}
}

// (undo) What On writes is what goes on, once: a feature already on writes
// nothing; Off writes its own undo and takes it off the list.
func TestControlSwitchedOnOffAndList(t *testing.T) {
	var s Switched
	for _, c := range []struct {
		f    Feature
		want string
	}{
		{FeatureFrames, ""},
		{FeatureSizeReports, SizeReports(true)},
		{FeatureKeyboard, KeyboardPush()},
		{FeatureFocus, FocusEvents(true)},
		{FeaturePaste, BracketedPaste(true)},
		{FeatureProgress, ""},
		{FeatureTitle, TitlePush()},
	} {
		if got := s.On(c.f); got != c.want {
			t.Errorf("On(%v) = %q, want %q", c.f, got, c.want)
		}
		if got := s.On(c.f); got != "" {
			t.Errorf("a second On(%v) = %q, want nothing", c.f, got)
		}
		if !s.Has(c.f) {
			t.Errorf("Has(%v) after On", c.f)
		}
	}
	if got := s.List(); len(got) != int(featureCount) {
		t.Fatalf("List = %v", got)
	}
	if got := s.Off(FeaturePaste); got != BracketedPaste(false) {
		t.Fatalf("Off(paste) = %q", got)
	}
	if got := s.Off(FeaturePaste); got != "" {
		t.Fatalf("a second Off(paste) = %q", got)
	}
	if s.Has(FeaturePaste) || strings.Contains(s.Undo(), BracketedPaste(false)) {
		t.Fatal("paste still on the list after Off")
	}
	if got := s.On(Feature(99)); got != "" || s.Has(Feature(99)) {
		t.Fatalf("a feature off the list went on: %q", got)
	}
}

// (undo) The list may be undone from another goroutine than the one switching
// features on (a signal, a panic): the race detector holds it.
func TestControlSwitchedIsSafeAcrossGoroutines(t *testing.T) {
	var s Switched
	done := make(chan string)
	go func() { done <- s.Undo() }()
	s.On(FeaturePaste)
	first := <-done
	rest := s.Undo()
	if first+rest != BracketedPaste(false) {
		t.Fatalf("the two undos wrote %q and %q", first, rest)
	}
}

func TestControlFeatureNames(t *testing.T) {
	seen := map[string]bool{}
	for f := Feature(0); f < featureCount; f++ {
		n := f.String()
		if n == "" || seen[n] {
			t.Errorf("feature %d has the name %q", f, n)
		}
		seen[n] = true
	}
}

func FuzzNotification(f *testing.F) {
	for _, s := range controlHostileTitles {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, title string) {
		got := Notification(RecordID{s: "iss-1"}, title)
		body := oscBody(t, got, "9;")
		if strings.Contains(body, ";") {
			t.Fatalf("body %q holds the separator", body)
		}
		if utf8.RuneCountInString(body) > maxNotificationRunes {
			t.Fatalf("body %q is over the bound", body)
		}
	})
}

// FuzzForgeLink holds every link a remote can yield to the closed character
// sets, whatever the remote: nothing outside them, a user, a port or a control
// byte, ever reaches the address.
func FuzzForgeLink(f *testing.F) {
	for _, s := range []string{
		"https://github.com/intentdriven/abcd.git",
		"https://user:token@github.com/owner/repo.git",
		"https://github.com:443/owner/repo",
		"https://github.com/owner/../repo",
		"https://github.com/owner/repo?x#y",
		"https://github.com/owner/repo\x1b\\",
	} {
		f.Add(s)
	}
	for _, s := range controlHostileTitles {
		f.Add("https://github.com/" + s)
	}
	f.Fuzz(func(t *testing.T, remote string) {
		fg, ok := ParseForge(remote)
		if !ok {
			return
		}
		got := PullLink(fg, 5)
		const open, mid, end = "\x1b]8;;https://", "/pull/5\x1b\\#5", "\x1b]8;;\x1b\\"
		if !strings.HasPrefix(got, open) || !strings.HasSuffix(got, mid+end) {
			t.Fatalf("PullLink = %q", got)
		}
		addr := got[len(open) : len(got)-len(mid+end)]
		host, path, ok := strings.Cut(addr, "/")
		if !ok || host == "" || path == "" {
			t.Fatalf("address %q has no host and path", addr)
		}
		for _, c := range []byte(host) {
			if !hostByte(c) {
				t.Fatalf("host %q holds %q", host, c)
			}
		}
		for _, seg := range strings.Split(path, "/") {
			if seg == "" || seg == "." || seg == ".." {
				t.Fatalf("path %q holds the segment %q", path, seg)
			}
			for _, c := range []byte(seg) {
				if !pathByte(c) {
					t.Fatalf("path %q holds %q", path, c)
				}
			}
		}
		if strings.Contains(remote, "@") && strings.Contains(got, "@") {
			t.Fatalf("a user reached the link %q", got)
		}
	})
}
