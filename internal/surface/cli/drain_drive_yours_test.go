package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// One step away (spc-2611251805244246 step 11): the drive's writer keeps the
// yours file, and `abcd implement status` prints it under the state line.

var yoursAt = time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)

// handBack is an event that makes id the person's.
func handBack(id, title, ask string) loop.DriveEvent {
	return loop.DriveEvent{At: yoursAt, Kind: loop.EventHandedBack, Issue: id, Title: title, Cause: "it needs a decision",
		Ask: ask, Command: "abcd " + id, Acts: true, Sentence: "handed back " + id + ": it needs a decision"}
}

// yoursScreen is a drive's writer in plain output over a checkout of its own.
func yoursScreen(t *testing.T, root, log string) *driveScreen {
	t.Helper()
	return newDriveScreen(driveScreenConfig{out: io.Discard, err: io.Discard, inReader: strings.NewReader(""), repoRoot: root, logPath: log})
}

// yoursPath is the yours file under root.
func yoursPath(root string) string { return filepath.Join(root, filepath.FromSlash(driveYoursRel)) }

// readYoursFile reads the yours file as written.
func readYoursFile(t *testing.T, root string) (driveYours, []byte) {
	t.Helper()
	data, err := os.ReadFile(yoursPath(root))
	if err != nil {
		t.Fatal(err)
	}
	var y driveYours
	if err := json.Unmarshal(data, &y); err != nil {
		t.Fatal(err)
	}
	return y, data
}

// TestAnEventThatMakesAnIssueYoursWritesTheYoursFileWhole: an event with Acts
// that makes an issue the person's writes the file whole, with its version,
// the log's path and each entry's id, title, ask, command and full sentence;
// an event without Acts leaves the file as it was; the next drive's first
// such event replaces the file.
func TestAnEventThatMakesAnIssueYoursWritesTheYoursFileWhole(t *testing.T) {
	root := t.TempDir()
	s := yoursScreen(t, root, ".abcd/.work.local/logs/drain-drive-20261128T080000Z.log")
	s.event(loop.DriveEvent{At: yoursAt, Kind: loop.EventJudged, Eligible: 3, Sentence: "the drain counted 3 eligible issues"})
	if _, err := os.Stat(yoursPath(root)); !os.IsNotExist(err) {
		t.Fatalf("an event without Acts wrote the yours file (%v)", err)
	}
	s.event(handBack("iss-2611201130458812", "Pick one name", "decide which name the setting keeps"))
	y, before := readYoursFile(t, root)
	want := driveYours{Version: driveYoursVersion, Log: ".abcd/.work.local/logs/drain-drive-20261128T080000Z.log", Entries: []driveYoursEntry{{
		ID: "iss-2611201130458812", Title: "Pick one name", Ask: "decide which name the setting keeps", Command: "abcd iss-2611201130458812",
		Sentence: "handed back iss-2611201130458812: it needs a decision", At: yoursAt}}}
	if got, _ := json.Marshal(y); string(got) != string(must(json.Marshal(want))) {
		t.Fatalf("the yours file:\n%s\nwant:\n%s", got, must(json.Marshal(want)))
	}
	s.event(loop.DriveEvent{At: yoursAt.Add(time.Minute), Kind: loop.EventOpened, Issue: "iss-2611261007224410", Run: "run-2611280800202981", Lane: "lane-1", Opened: 1, Sentence: "lane-1 opened"})
	s.event(loop.DriveEvent{At: yoursAt.Add(time.Minute), Kind: loop.EventPassedOver, Issue: "iss-2611261007224411", Acts: false, Sentence: "passed over"})
	if _, after := readYoursFile(t, root); !bytes.Equal(before, after) {
		t.Fatal("an event without Acts changed the yours file")
	}
	s.event(handBack("iss-2611261007224410", "The board drops its last row", "fix the count"))
	if y, _ := readYoursFile(t, root); len(y.Entries) != 2 {
		t.Fatalf("a second hand-back left %d entries, want 2", len(y.Entries))
	}
	next := yoursScreen(t, root, ".abcd/.work.local/logs/drain-drive-20261129T080000Z.log")
	next.event(handBack("iss-2611301204110007", "The filter", "decide what the filter keeps"))
	y, _ = readYoursFile(t, root)
	if y.Log != ".abcd/.work.local/logs/drain-drive-20261129T080000Z.log" || len(y.Entries) != 1 || y.Entries[0].ID != "iss-2611301204110007" {
		t.Fatalf("the next drive's first hand-back did not replace the file: %+v", y)
	}
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

// TestTheYoursFileIsNeverWrittenThroughALink: the temporary file is created
// exclusively, so a link planted at its name is passed over and not followed,
// and a link planted at the file's own name is replaced, never written
// through.
func TestTheYoursFileIsNeverWrittenThroughALink(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, filepath.FromSlash(driveLogDir))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("kept\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	was := driveYoursTemp
	t.Cleanup(func() { driveYoursTemp = was })
	driveYoursTemp = func(n int) string { return "tmp-" + string(rune('a'+n)) }
	for _, name := range []string{"tmp-a", driveYoursName} {
		if err := os.Symlink(outside, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	yoursScreen(t, root, "x.log").event(handBack("iss-2611201130458812", "t", "a"))
	if data, _ := os.ReadFile(outside); string(data) != "kept\n" {
		t.Fatalf("a planted link was followed: %q", data)
	}
	fi, err := os.Lstat(yoursPath(root))
	if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm() != 0o600 {
		t.Fatalf("the yours file is not a regular file of mode 0600: %v %v", fi, err)
	}
	if fi, err := os.Lstat(filepath.Join(dir, "tmp-a")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("the planted link at the temporary name was touched")
	}
	if _, err := os.Lstat(filepath.Join(dir, "tmp-b")); !os.IsNotExist(err) {
		t.Fatal("the temporary file was left behind")
	}
}

// yoursStatus runs `abcd implement status` over a checkout whose yours file
// is body, the list wrapped to width.
func yoursStatus(t *testing.T, body string, width int, args ...string) (string, string) {
	t.Helper()
	root := managedCheckout(t)
	statusRecord(t, root)
	setBannerTTY(t, false)
	if body == "<folder>" {
		if err := os.MkdirAll(yoursPath(root), 0o700); err != nil {
			t.Fatal(err)
		}
	} else if body != "" {
		p := yoursPath(root)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	was := driveYoursWidth
	t.Cleanup(func() { driveYoursWidth = was })
	driveYoursWidth = func(io.Writer) int { return width }
	var out, errb strings.Builder
	if code := Run(append([]string{"implement", "status"}, args...), &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	return out.String(), errb.String()
}

// TestTheStatusPrintsTheYoursListWrappedAndMasked: implement status prints the
// log's path and each entry under the state line with its whole id, wrapped
// at word breaks at 50 and 80 columns; --json carries the same fields; a
// control code written into the file afterwards is masked in both.
func TestTheStatusPrintsTheYoursListWrappedAndMasked(t *testing.T) {
	ask := "decide which of the two names the retry budget setting keeps, then queue the issue again \x1b[2J now"
	body := string(must(json.Marshal(driveYours{Version: 1, Log: ".abcd/.work.local/logs/drain-drive-20261128T080000Z.log", Entries: []driveYoursEntry{{
		ID: "iss-2611201130458812", Title: "Pick one name \x1b]0;x\x07for the setting", Ask: ask, Command: "abcd iss-2611201130458812", Sentence: "handed back", At: yoursAt}}})))
	for _, width := range []int{50, 80} {
		out, _ := yoursStatus(t, body, width)
		if strings.ContainsAny(out, "\x1b\x07") {
			t.Fatalf("a control code reached the output:\n%q", out)
		}
		for _, want := range []string{"  log: .abcd/.work.local/logs/drain-drive-20261128T080000Z.log\n", "    ! iss-2611201130458812 ", "\n      abcd iss-2611201130458812\n"} {
			if !strings.Contains(out, want) {
				t.Fatalf("%d columns: the output lacks %q:\n%s", width, want, out)
			}
		}
		var asked []string
		for _, l := range strings.Split(out, "\n") {
			if utf8.RuneCountInString(l) > width {
				t.Errorf("%d columns: a line of %d columns: %q", width, utf8.RuneCountInString(l), l)
			}
			if strings.HasPrefix(l, "      ") && !strings.Contains(l, "abcd iss-") {
				asked = append(asked, strings.TrimSpace(l))
			}
		}
		joined := strings.Join(asked, " ")
		for _, word := range strings.Fields("decide which of the two names the retry budget setting keeps, then queue the issue again") {
			if !strings.Contains(joined, word) {
				t.Fatalf("%d columns: the ask lost %q (a word cut?):\n%s", width, word, out)
			}
		}
	}
	out, _ := yoursStatus(t, body, 80, "--json")
	var got struct {
		Yours *driveYours `json:"yours"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || got.Yours == nil || len(got.Yours.Entries) != 1 {
		t.Fatalf("--json carries no yours list (%v):\n%s", err, out)
	}
	e := got.Yours.Entries[0]
	if e.ID != "iss-2611201130458812" || e.Command != "abcd iss-2611201130458812" || got.Yours.Log == "" || e.Sentence != "handed back" ||
		strings.ContainsAny(e.Title+e.Ask, "\x1b\x07") || !strings.Contains(e.Ask, "retry budget") {
		t.Fatalf("--json's yours list: %+v", got.Yours)
	}
}

// TestTheStatusShowsNoYoursListItCannotRead: a missing file prints nothing
// and says nothing, as a missing state file does; an unreadable or newer one
// prints nothing and says why on stderr.
func TestTheStatusShowsNoYoursListItCannotRead(t *testing.T) {
	for _, c := range []struct {
		name, body, why string
	}{
		{"missing", "", ""},
		{"not a list", "{", "is not a yours list"},
		{"a folder in its place", "<folder>", "is not a regular file"},
		{"newer", `{"version":99,"log":"x","entries":[]}`, "states version 99"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, errb := yoursStatus(t, c.body, 80)
			if strings.Contains(out, "yours") || strings.Contains(out, "log: ") {
				t.Fatalf("a list was printed:\n%s", out)
			}
			if c.why == "" && errb != "" {
				t.Fatalf("a missing file was spoken of:\n%s", errb)
			}
			if c.why != "" && (!strings.Contains(errb, "abcd: no yours list — ") || !strings.Contains(errb, c.why)) {
				t.Fatalf("stderr does not say why:\n%s", errb)
			}
		})
	}
}
