package copies

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// layout7Dec is the layout of 7 Dec 2026: the host's /plugin update took the
// project-scope copy to 0.18.2 and left the user-scope copy, the one the host
// loads, at 0.18.1.
func (f *fixture) layout7Dec() (user, project string) {
	user, project = f.root("0.18.1"), f.root("0.18.2")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + user + `", "version": "0.18.1"},
 {"scope": "project", "projectPath": "` + f.project + `", "installPath": "` + project + `", "version": "0.18.2"}]}}`)
	return user, project
}

// TestTheStartLineSaysAbcdUpdateLevelsEveryScope is the person's case of 7 Dec
// 2026: the session runs the user-scope copy, behind the project-scope copy
// the host's /plugin update reached. The line names the copy behind, gives
// abcd update as the one step, says the host's /plugin updates one scope, and
// says to start a new session.
func TestTheStartLineSaysAbcdUpdateLevelsEveryScope(t *testing.T) {
	f := newFixture(t)
	user, _ := f.layout7Dec()
	src := f.sources()
	src.AnswerRoot = user
	line := StartLine(Read(src), Held{}, time.Time{})
	for _, want := range []string{"this session's plugin", "v0.18.1", "v0.18.2", "`abcd update`", "/plugin", "one scope", "new session"} {
		if !strings.Contains(line, want) {
			t.Errorf("start line %q lacks %q", line, want)
		}
	}
}

// TestASessionBehindCopiesThatAgreeIsToldOnlyToStartAgain: once both scopes
// stand at 0.18.2, a session still running the 0.18.1 folder it loaded has
// nothing for abcd update to level, so the line says only to start a new
// session.
func TestASessionBehindCopiesThatAgreeIsToldOnlyToStartAgain(t *testing.T) {
	f := newFixture(t)
	loaded := f.root("0.18.1")
	r := f.root("0.18.2")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + r + `", "version": "0.18.2"},
 {"scope": "project", "projectPath": "` + f.project + `", "installPath": "` + r + `", "version": "0.18.2"}]}}`)
	src := f.sources()
	src.AnswerRoot = loaded
	line := StartLine(Read(src), Held{}, time.Time{})
	if !strings.Contains(line, "new session") || !strings.Contains(line, "v0.18.1") {
		t.Fatalf("start line = %q, want the session's v0.18.1 and a new session", line)
	}
	if strings.Contains(line, "abcd update") {
		t.Fatalf("start line = %q offers abcd update, which has nothing to level", line)
	}
}

// TestAPathBinaryBehindIsSaidAtStart: the plugin copies agree and the binary
// on the command path is a release behind; the line names it and abcd update,
// and asks for no new session, since the session's own copy is current.
func TestAPathBinaryBehindIsSaidAtStart(t *testing.T) {
	f := newFixture(t)
	r := f.root("0.18.1")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [{"scope": "user", "installPath": "` + r + `", "version": "0.18.1"}]}}`)
	bin := filepath.Join(f.home, "bin", "abcd")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	sum := fakeBinary(t, bin, "path copy")
	rec := filepath.Join(f.home, "cache-attestation")
	if err := os.WriteFile(rec, []byte("binary_sha256="+sum+"\nrelease_tag=v0.17.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := f.sources()
	src.AnswerRoot = r
	src.PathBinary = bin
	src.DownloadRecords = []string{rec}
	line := StartLine(Read(src), Held{}, time.Time{})
	for _, want := range []string{"binary on the command path", "v0.17.1", "`abcd update`"} {
		if !strings.Contains(line, want) {
			t.Errorf("start line %q lacks %q", line, want)
		}
	}
	if strings.Contains(line, "new session") || strings.Contains(line, "/plugin") {
		t.Errorf("start line %q asks for a new session or names /plugin for a binary", line)
	}
}

// TestTheNoticeSaysTheCopyBehindAndTheOneStep is the notice the board and
// ahoy draw for the layout of 7 Dec 2026: the copy behind by name, abcd
// update, the /plugin note and the new session, each line within the
// style's measure under its indent.
func TestTheNoticeSaysTheCopyBehindAndTheOneStep(t *testing.T) {
	f := newFixture(t)
	user, _ := f.layout7Dec()
	src := f.sources()
	src.AnswerRoot = user
	n, ok := NoticeOf(Read(src), Held{}, time.Time{})
	if !ok {
		t.Fatal("the copies differ and no notice was made")
	}
	if n.Lead != "This session's plugin behind: v0.18.1" || len(n.Context) != 0 || n.Step != "abcd update" {
		t.Fatalf("notice = %+v", n)
	}
	if strings.Join(n.Notes, "|") != "levels every copy; /plugin updates one scope|then start a new session" {
		t.Fatalf("notes = %q", n.Notes)
	}
	for _, l := range append([]string{n.Lead}, n.Notes...) {
		if len(l) > 52-4 {
			t.Errorf("line %q is over the measure under a four-column indent", l)
		}
	}

	// Agreeing copies make no notice.
	r := f.root("0.18.2")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [{"scope": "user", "installPath": "` + r + `"}]}}`)
	src.AnswerRoot = r
	if n, ok := NoticeOf(Read(src), Held{}, time.Time{}); ok {
		t.Fatalf("agreeing copies made a notice: %+v", n)
	}
}

// TestSeveralCopiesBehindAreCountedAndNamed: the project-scope copy and the
// binary on the command path both behind the user-scope copy the session
// runs; the lead counts them, the context names them, and no new session is
// asked for.
func TestSeveralCopiesBehindAreCountedAndNamed(t *testing.T) {
	f := newFixture(t)
	user, project := f.root("0.18.2"), f.root("0.18.1")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + user + `"},
 {"scope": "project", "projectPath": "` + f.project + `", "installPath": "` + project + `"}]}}`)
	bin := filepath.Join(f.home, "bin", "abcd")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	sum := fakeBinary(t, bin, "path copy")
	rec := filepath.Join(f.home, "cache-attestation")
	if err := os.WriteFile(rec, []byte("binary_sha256="+sum+"\nrelease_tag=v0.17.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := f.sources()
	src.AnswerRoot, src.PathBinary, src.DownloadRecords = user, bin, []string{rec}
	inv := Read(src)
	n, _ := NoticeOf(inv, Held{}, time.Time{})
	if n.Lead != "2 copies behind v0.18.2" || n.Step != "abcd update" ||
		strings.Join(n.Context, "|") != "v0.18.1 · project-scope plugin|v0.17.1 · binary on the command path" {
		t.Fatalf("notice = %+v", n)
	}
	for _, l := range append(append([]string{n.Lead}, n.Context...), n.Notes...) {
		if len([]rune(l)) > 52-4 {
			t.Errorf("line %q is over the measure under a four-column indent", l)
		}
	}
	if strings.Join(n.Notes, "|") != "levels every copy; /plugin updates one scope" {
		t.Fatalf("notes = %q", n.Notes)
	}
	line := StartLine(inv, Held{}, time.Time{})
	if !strings.Contains(line, "2 copies are behind v0.18.2: the project-scope plugin (v0.18.1) and the binary on the command path (v0.17.1).") ||
		strings.Contains(line, "new session") {
		t.Fatalf("start line = %q", line)
	}
}

// TestThePluginNoteNeedsAPluginBehind: plugin copies at two scopes agree
// and only the binary on the command path is behind; the host's /plugin has
// nothing to do with it, so no note names it.
func TestThePluginNoteNeedsAPluginBehind(t *testing.T) {
	f := newFixture(t)
	r := f.root("0.18.2")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + r + `"},
 {"scope": "project", "projectPath": "` + f.project + `", "installPath": "` + r + `"}]}}`)
	bin := filepath.Join(f.home, "bin", "abcd")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	sum := fakeBinary(t, bin, "path copy")
	rec := filepath.Join(f.home, "cache-attestation")
	if err := os.WriteFile(rec, []byte("binary_sha256="+sum+"\nrelease_tag=v0.18.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := f.sources()
	src.AnswerRoot, src.PathBinary, src.DownloadRecords = r, bin, []string{rec}
	inv := Read(src)
	n, _ := NoticeOf(inv, Held{}, time.Time{})
	if n.Lead != "Binary on the command path behind: v0.18.1" || n.Step != "abcd update" || len(n.Notes) != 0 {
		t.Fatalf("notice = %+v", n)
	}
	if line := StartLine(inv, Held{}, time.Time{}); strings.Contains(line, "/plugin") {
		t.Fatalf("start line = %q names /plugin for a binary", line)
	}
}
