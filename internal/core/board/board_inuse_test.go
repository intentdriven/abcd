package board

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core"
)

// TestTheBoardNamesTheCopyInUseNearItsTop is the person's ruling of 4 Dec 2026
// (dcn-2612041812481804): the bare board shows the version of abcd in use,
// prominently and not only as its last line, names the copy answering, and,
// when the copies differ, one warning line with `abcd update` beneath it.
func TestTheBoardNamesTheCopyInUseNearItsTop(t *testing.T) {
	in := Input{
		Version: core.VersionInfo{Name: "abcd", Version: "v0.17.1"},
		InUse: &InUse{Version: "v0.17.1", What: "plugin, user scope", Differ: true,
			Gaps: []string{"claude plugin uninstall abcd@abcd-marketplace --scope project --keep-data"}},
	}
	for _, f := range []Frame{
		{View: Product, Form: Text, Width: 80, Rung: Ansi256},
		{View: Facilitator, Form: Text, Width: 80},
		{View: Product, Form: Markdown},
		{View: Facilitator, Form: Markdown},
	} {
		lines := Render(in, f)
		joined := strings.Join(lines, "\n")
		at := -1
		for i, l := range lines {
			if strings.Contains(l, "v0.17.1") && strings.Contains(l, "plugin, user scope") {
				at = i
				break
			}
		}
		if at < 0 || at > 3 {
			t.Fatalf("frame %+v: the copy in use is not near the top:\n%s", f, joined)
		}
		if !strings.Contains(joined, "! Plugin copies differ") || !strings.Contains(joined, "abcd update") {
			t.Fatalf("frame %+v: no warning with abcd update:\n%s", f, joined)
		}
		if !strings.Contains(joined, "claude plugin uninstall abcd@abcd-marketplace --scope project --keep-data") {
			t.Fatalf("frame %+v: the project copy's removal is not named:\n%s", f, joined)
		}
		if f.Form == Markdown && strings.Contains(joined, "\x1b") {
			t.Fatalf("frame %+v: an escape in markdown", f)
		}
		if f.Form == Text {
			for _, l := range lines[at : at+3] {
				if c := len([]rune(escape.ReplaceAllString(l, ""))); c > 52 {
					t.Fatalf("frame %+v: line %q is %d columns, over 52", f, l, c)
				}
			}
		}
	}
	if lines := Render(in, Frame{View: Product, Form: Text, Width: 80, Rung: Ansi256}); !strings.Contains(strings.Join(lines, "\n"), "\x1b[90m") {
		t.Fatal("the step beneath the warning is drawn grey at a colour rung")
	}

	// Copies that agree draw the in-use line and no warning.
	in.InUse = &InUse{Version: "v0.18.1", What: "plugin, user scope"}
	if joined := strings.Join(Render(in, Frame{View: Product, Form: Text, Width: 80}), "\n"); strings.Contains(joined, "differ") {
		t.Fatalf("agreeing copies drew a warning:\n%s", joined)
	}
}

// TestTheCopyInUseNestsUnderTheWholeHeading: in the facilitator's view the
// copy in use follows the checkout's heading whole, however many lines the
// heading wraps to, and nests as the heading's rows do in either form.
func TestTheCopyInUseNestsUnderTheWholeHeading(t *testing.T) {
	in := Input{
		Version: core.VersionInfo{Name: "abcd", Version: "v0.17.1"},
		Dir:     "~/a/long/path/to/a/checkout/whose/name/runs/past/the/window/zzzend",
		InUse:   &InUse{Version: "v0.17.1", What: "plugin, user scope"},
		Rows:    []Row{{Label: "git repo", Text: "yes"}},
	}
	lines := Render(in, Frame{View: Facilitator, Form: Text, Width: 40})
	end, use := -1, -1
	for i, l := range lines {
		if strings.Contains(l, "zzzend") {
			end = i
		}
		if strings.Contains(l, "plugin, user scope") {
			use = i
		}
	}
	if end < 0 || use != end+1 || !strings.HasPrefix(lines[use], "  abcd v0.17.1") {
		t.Fatalf("the copy in use does not follow the whole heading, indented:\n%s", strings.Join(lines, "\n"))
	}
	md := Render(in, Frame{View: Facilitator, Form: Markdown})
	var item, row string
	for _, l := range md {
		if strings.Contains(l, "plugin, user scope") {
			item = l
		}
		if strings.Contains(l, "git repo") {
			row = l
		}
	}
	if !strings.HasPrefix(item, "  - abcd v0.17.1") || !strings.HasPrefix(row, "  - ") {
		t.Fatalf("the copy in use does not nest as the rows do:\n%s", strings.Join(md, "\n"))
	}
}

// TestTheBoardSaysWhichCopyIsBehind is dcn-2612071545079102 on the board:
// the warning names the copy behind, the one command stands whole on its
// grey line, and the notes follow it grey, every line within 52 columns; in
// markdown each is an item under the warning.
func TestTheBoardSaysWhichCopyIsBehind(t *testing.T) {
	in := Input{
		Version: core.VersionInfo{Name: "abcd", Version: "v0.18.1"},
		InUse: &InUse{Version: "v0.18.1", What: "plugin, user scope", Differ: true,
			Behind: "This session's plugin behind: v0.18.1", Step: "abcd update",
			Notes: []string{"levels every copy; /plugin updates one scope", "then start a new session"}},
	}
	lines := Render(in, Frame{View: Facilitator, Form: Text, Width: 80})
	joined := strings.Join(lines, "\n")
	want := "  ! This session's plugin behind: v0.18.1\n" +
		"    abcd update\n" +
		"    levels every copy; /plugin updates one scope\n" +
		"    then start a new session"
	if !strings.Contains(joined, want) || strings.Contains(joined, "Plugin copies differ") {
		t.Fatalf("the notice is not drawn as one warning:\n%s", joined)
	}
	for _, l := range lines {
		if strings.Contains(l, "plugin") || strings.Contains(l, "session") {
			if c := len([]rune(escape.ReplaceAllString(l, ""))); c > 52 {
				t.Errorf("line %q is %d columns, over 52", l, c)
			}
		}
	}
	md := strings.Join(Render(in, Frame{View: Product, Form: Markdown}), "\n")
	if !strings.Contains(md, "- ! This session's plugin behind: v0.18.1\n  - `abcd update`\n  - levels every copy; /plugin updates one scope\n  - then start a new session") {
		t.Fatalf("markdown does not nest the notice under its warning:\n%s", md)
	}
}
