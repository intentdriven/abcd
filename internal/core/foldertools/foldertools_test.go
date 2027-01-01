package foldertools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The three tools a connected model is offered over one folder
// (itd-2612241131523235). Every name the model gives is untrusted.

const outsideText = "outside the folder"

// folder builds a folder to be read beside a file it must never hand over.
func folder(t *testing.T) (dir, outside string) {
	t.Helper()
	base := t.TempDir()
	dir = filepath.Join(base, "folder")
	outside = filepath.Join(base, "outside.txt")
	write(t, outside, outsideText+"\n")
	write(t, filepath.Join(dir, "a.go"), "package a\n// needle one\nfunc A() {}\n")
	write(t, filepath.Join(dir, "sub", "b.txt"), "first\nneedle two\nthird\n")
	write(t, filepath.Join(dir, ".git", "config"), "needle in git\n")
	write(t, filepath.Join(dir, "bin.dat"), "needle\x00binary\n")
	link(t, outside, filepath.Join(dir, "out.txt"))
	link(t, base, filepath.Join(dir, "up"))
	link(t, filepath.Join(dir, "a.go"), filepath.Join(dir, "alias.go"))
	return dir, outside
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func link(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		t.Skip("no symbolic links here:", err)
	}
}

func open(t *testing.T, dir string, limits Limits) *Folder {
	t.Helper()
	f, err := Open(dir, limits)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.Close)
	return f
}

// answer is one tool's answer, decoded.
type answer struct {
	Error   string   `json:"error"`
	Content string   `json:"content"`
	First   int      `json:"first_line"`
	Last    int      `json:"last_line"`
	Total   int      `json:"total_lines"`
	Files   []string `json:"files"`
	Matches []struct {
		Path string `json:"path"`
		Line int    `json:"line"`
		Text string `json:"text"`
		Cut  bool   `json:"cut"`
	} `json:"matches"`
	Cut     bool `json:"cut"`
	Skipped int  `json:"files_not_searched"`
}

func ask(t *testing.T, f *Folder, name, args string) (answer, string) {
	t.Helper()
	raw := f.Answer(context.Background(), name, json.RawMessage(args))
	var a answer
	if err := json.Unmarshal(raw, &a); err != nil {
		t.Fatalf("%s %s answered %s: %v", name, args, raw, err)
	}
	return a, string(raw)
}

func TestExactlyThreeToolsAreOffered(t *testing.T) {
	dir, _ := folder(t)
	var names []string
	for _, tool := range open(t, dir, Limits{}).Tools() {
		names = append(names, tool.Name)
		var schema struct {
			Type       string         `json:"type"`
			Properties map[string]any `json:"properties"`
		}
		if err := json.Unmarshal(tool.Parameters, &schema); err != nil || schema.Type != "OBJECT" || len(schema.Properties) == 0 || tool.Description == "" {
			t.Errorf("%s: schema %s, %v", tool.Name, tool.Parameters, err)
		}
	}
	if want := []string{ToolRead, ToolList, ToolSearch}; !reflect.DeepEqual(names, want) {
		t.Fatalf("tools %q, want %q", names, want)
	}
}

func TestAFileIsReadWholeOrByLines(t *testing.T) {
	dir, _ := folder(t)
	f := open(t, dir, Limits{})
	a, raw := ask(t, f, ToolRead, `{"path":"sub/b.txt"}`)
	if a.Content != "first\nneedle two\nthird\n" || a.First != 1 || a.Last != 3 || a.Total != 3 || a.Cut || a.Error != "" {
		t.Fatalf("%s", raw)
	}
	a, raw = ask(t, f, ToolRead, `{"path":"sub/b.txt","first_line":2,"last_line":2}`)
	if a.Content != "needle two\n" || a.First != 2 || a.Last != 2 || a.Total != 3 {
		t.Fatalf("%s", raw)
	}
	a, raw = ask(t, f, ToolRead, `{"path":"sub/b.txt","first_line":3,"last_line":900}`)
	if a.Content != "third\n" || a.Last != 3 {
		t.Fatalf("%s", raw)
	}
	if got := f.FilesRead(); !reflect.DeepEqual(got, []string{"sub/b.txt"}) {
		t.Fatalf("files read %q", got)
	}
}

func TestFilesAreListedAndSearchedWithoutWhatIsNotAFileOfTheFolder(t *testing.T) {
	dir, _ := folder(t)
	f := open(t, dir, Limits{})
	a, raw := ask(t, f, ToolList, `{}`)
	if want := []string{"a.go", "bin.dat", "sub/b.txt"}; !reflect.DeepEqual(a.Files, want) || a.Cut {
		t.Fatalf("%s", raw)
	}
	a, raw = ask(t, f, ToolList, `{"path":"sub/"}`)
	if !reflect.DeepEqual(a.Files, []string{"sub/b.txt"}) {
		t.Fatalf("%s", raw)
	}
	a, raw = ask(t, f, ToolSearch, `{"pattern":"^(// )?needle"}`)
	if len(a.Matches) != 2 || a.Matches[0].Path != "a.go" || a.Matches[0].Line != 2 || a.Matches[1].Path != "sub/b.txt" || a.Matches[1].Text != "needle two" {
		t.Fatalf("%s", raw)
	}
	if a.Skipped != 1 || strings.Contains(raw, "git") || strings.Contains(raw, outsideText) {
		t.Fatalf("%s", raw)
	}
	if got := f.FilesRead(); !reflect.DeepEqual(got, []string{"a.go", "sub/b.txt"}) {
		t.Fatalf("files read %q", got)
	}
}

// No spelling of a path leaves the folder, follows a link or reaches git's own
// directory, and each gets an error back.
func TestNoPathLeavesTheFolder(t *testing.T) {
	dir, outside := folder(t)
	f := open(t, dir, Limits{})
	paths := []string{
		outside, "/etc/hosts", "../outside.txt", "sub/../../outside.txt", "up/outside.txt", "out.txt", "alias.go",
		".git/config", ".GIT/config", "SUB/B.TXT", "sub", ".", "", "a.go/", "./a.go", "sub\\b.txt", "a.go\x00.txt",
		"~/outside.txt", "file:///etc/hosts", strings.Repeat("a/", 5000),
	}
	for _, p := range paths {
		args, err := json.Marshal(map[string]string{"path": p})
		if err != nil {
			t.Fatal(err)
		}
		a, raw := ask(t, f, ToolRead, string(args))
		if a.Error == "" || a.Content != "" || strings.Contains(raw, outsideText) {
			t.Errorf("read %q answered %.200s", p, raw)
		}
		if len(raw) > 1000 {
			t.Errorf("read %q answered %d bytes", p, len(raw))
		}
		if p == "" || p == "." || p == "sub" {
			continue // the folder itself and a folder in it are listed
		}
		for _, tool := range []string{ToolList, ToolSearch} {
			args, _ := json.Marshal(map[string]string{"path": p, "pattern": "."})
			if tool == ToolList {
				args, _ = json.Marshal(map[string]string{"path": p})
			}
			a, raw := ask(t, f, tool, string(args))
			if strings.Contains(raw, outsideText) || strings.Contains(raw, "in git") || len(a.Matches) != 0 || len(a.Files) != 0 {
				t.Errorf("%s %q answered %.200s", tool, p, raw)
			}
		}
	}
	if len(f.FilesRead()) != 0 {
		t.Fatalf("files read %q", f.FilesRead())
	}
}

// A file that became a link after the folder was opened is not followed.
func TestAFileSwappedForALinkIsNotFollowed(t *testing.T) {
	dir, outside := folder(t)
	f := open(t, dir, Limits{})
	for _, p := range []string{"a.go", "sub/b.txt"} {
		if err := os.Rename(filepath.Join(dir, filepath.FromSlash(p)), filepath.Join(dir, "moved-"+filepath.Base(p))); err != nil {
			t.Fatal(err)
		}
		link(t, outside, filepath.Join(dir, filepath.FromSlash(p)))
		args, _ := json.Marshal(map[string]string{"path": p})
		if a, raw := ask(t, f, ToolRead, string(args)); a.Error == "" || strings.Contains(raw, outsideText) {
			t.Errorf("read %s answered %s", p, raw)
		}
	}
	if _, raw := ask(t, f, ToolSearch, `{"pattern":"outside"}`); strings.Contains(raw, outsideText) {
		t.Errorf("search answered %s", raw)
	}
}

func TestAWrongCallGetsAPlainError(t *testing.T) {
	dir, _ := folder(t)
	f := open(t, dir, Limits{})
	for _, c := range [][2]string{
		{"write_file", `{"path":"a.go"}`},
		{"", `{}`},
		{ToolRead, ``},
		{ToolRead, `null`},
		{ToolRead, `[]`},
		{ToolRead, `"a.go"`},
		{ToolRead, `{"path":7}`},
		{ToolRead, `{"path":"a.go","first_line":"2"}`},
		{ToolRead, `{"path":"a.go","first_line":0}`},
		{ToolRead, `{"path":"a.go","first_line":1.5}`},
		{ToolRead, `{"path":"a.go","first_line":3,"last_line":2}`},
		{ToolRead, `{"path":"a.go","first_line":99}`},
		{ToolRead, `{"path":"a.go","mode":"w"}`},
		{ToolRead, `{"path":"bin.dat"}`},
		{ToolRead, `{"path":"missing.go"}`},
		{ToolSearch, `{}`},
		{ToolSearch, `{"pattern":"("}`},
		{ToolSearch, `{"pattern":"` + strings.Repeat("a", 5000) + `"}`},
		{ToolList, `{"path":"nowhere"}`},
	} {
		a, raw := ask(t, f, c[0], c[1])
		if a.Error == "" || len(raw) > 1000 {
			t.Errorf("%s %.80s answered %.300s", c[0], c[1], raw)
		}
		if strings.Contains(raw, dir) {
			t.Errorf("%s names where the folder stands: %s", c[0], raw)
		}
	}
}

func TestResultsAreBoundedAndSayTheyAreCut(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "long.txt"), strings.Repeat("a line of text\n", 100))
	write(t, filepath.Join(dir, "wide.txt"), strings.Repeat("é", 400)+"\n")
	write(t, filepath.Join(dir, "huge.txt"), strings.Repeat("x", 5000))
	for _, n := range []string{"c", "d", "e"} {
		write(t, filepath.Join(dir, n), "line\n")
	}
	f := open(t, dir, Limits{Result: 120, File: 4000, Entries: 3, Matches: 2})
	a, raw := ask(t, f, ToolRead, `{"path":"long.txt"}`)
	if !a.Cut || a.Last != 8 || a.Total != 100 || len(a.Content) != 120 {
		t.Fatalf("%s", raw)
	}
	a, raw = ask(t, f, ToolRead, `{"path":"wide.txt"}`)
	if !a.Cut || len(a.Content) > 120 || !strings.HasPrefix(a.Content, "é") || strings.ContainsRune(a.Content, '\uFFFD') {
		t.Fatalf("%s", raw)
	}
	a, raw = ask(t, f, ToolRead, `{"path":"huge.txt"}`)
	if a.Error == "" {
		t.Fatalf("a file over the limit answered %s", raw)
	}
	a, raw = ask(t, f, ToolList, `{}`)
	if !a.Cut || len(a.Files) != 3 {
		t.Fatalf("%s", raw)
	}
	a, raw = ask(t, f, ToolSearch, `{"pattern":"line"}`)
	if !a.Cut || len(a.Matches) != 2 {
		t.Fatalf("%s", raw)
	}
}

// Once the bytes a conversation may be handed are spent, every call says so.
func TestTheBytesHandedOverAreBounded(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "long.txt"), strings.Repeat("a line of text\n", 100))
	f := open(t, dir, Limits{Total: 2000, Result: 900})
	served := 0
	for range 10 {
		a, _ := ask(t, f, ToolRead, `{"path":"long.txt"}`)
		if a.Error == "" {
			served++
		} else if !strings.Contains(a.Error, "bytes") {
			t.Fatalf("refused with %q", a.Error)
		}
	}
	if served == 0 || f.Bytes() > 2000 || !f.Spent() {
		t.Fatalf("served %d, %d bytes, spent %v", served, f.Bytes(), f.Spent())
	}
}

// A listed file is read under the name the listing shows, whatever that name
// holds.
func TestAFileIsReadUnderTheNameTheListingShows(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, `tools\setup.sh`), "one\n")
	write(t, filepath.Join(dir, "odd\x01name", "two\n.txt"), "two\n")
	f := open(t, dir, Limits{})
	a, raw := ask(t, f, ToolList, `{}`)
	if want := []string{"odd\x01name/two\n.txt", `tools\setup.sh`}; !reflect.DeepEqual(a.Files, want) || a.Cut {
		t.Fatalf("%s", raw)
	}
	for _, path := range a.Files {
		args, err := json.Marshal(map[string]string{"path": path})
		if err != nil {
			t.Fatal(err)
		}
		if got, raw := ask(t, f, ToolRead, string(args)); got.Content == "" {
			t.Errorf("read %q answered %s", path, raw)
		}
	}
}

// A call with no arguments, or null ones, is a call with none.
func TestACallWithoutArgumentsTakesNone(t *testing.T) {
	dir, _ := folder(t)
	f := open(t, dir, Limits{})
	for _, args := range []string{"", "null"} {
		if a, raw := ask(t, f, ToolList, args); a.Error != "" || len(a.Files) == 0 {
			t.Errorf("list_files %q answered %s", args, raw)
		}
		if a, raw := ask(t, f, ToolRead, args); !strings.Contains(a.Error, "path is missing") {
			t.Errorf("read_file %q answered %s", args, raw)
		}
	}
}

// A matching line that is cut says so, and the part shown holds the match.
func TestACutMatchingLineSaysSoAndHoldsTheMatch(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "wide.txt"), strings.Repeat("é", 500)+"needle"+strings.Repeat("x", 500)+"\nneedle\n")
	f := open(t, dir, Limits{})
	a, raw := ask(t, f, ToolSearch, `{"pattern":"needle"}`)
	if len(a.Matches) != 2 || !a.Matches[0].Cut || !strings.Contains(a.Matches[0].Text, "needle") ||
		len(a.Matches[0].Text) > maxMatchText || a.Matches[1].Cut || strings.ContainsRune(raw, '\uFFFD') {
		t.Fatalf("%s", raw)
	}
}

func TestAFolderThatIsALinkIsNotOpened(t *testing.T) {
	dir, _ := folder(t)
	other := filepath.Join(t.TempDir(), "link")
	link(t, dir, other)
	for _, p := range []string{other, filepath.Join(dir, "a.go"), filepath.Join(dir, "nowhere")} {
		if f, err := Open(p, Limits{}); err == nil {
			f.Close()
			t.Errorf("%s was opened", p)
		}
	}
}
