package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// The files of the list by the names a released abcd knows (the first and
// last) and the one it does not.
const (
	releasedListRel   = ".abcd/.work.local/checklist.json"
	liveListRel       = ".abcd/.work.local/checklist.live.json"
	releasedMirrorRel = ".abcd/.work.local/checklist.last-good.json"
)

// plantReleased writes c as a released abcd does: to checklist.json and to the
// last good copy.
func plantReleased(t *testing.T, root string, c checklist.Checklist) {
	t.Helper()
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{releasedListRel, releasedMirrorRel} {
		if err := os.WriteFile(checklistPath(root, rel), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func releasedList(minute string, state checklist.State) checklist.Checklist {
	return checklist.Checklist{Schema: checklist.Schema, UpdatedAt: "2099-01-01T10:" + minute + ":00Z", UpdatedBy: testSessionID,
		Items: []checklist.Item{{ID: "kept-item", Title: "Kept item", State: state}}}
}

func isBlocked(root string) bool {
	fi, err := os.Lstat(checklistPath(root, releasedListRel))
	return err == nil && fi.IsDir()
}

func TestSessionStartBlocksAnUnprotectedList(t *testing.T) {
	root := checklistCheckout(t)
	plantReleased(t, root, releasedList("00", checklist.Working))
	so := hookStart(t, root, "startup")
	if _, part := checklistPart(so, checklistIntro); !strings.Contains(part, "] kept-item: Kept item") {
		t.Errorf("the start did not inject the list:\n%s", so)
	}
	if !isBlocked(root) {
		t.Fatal("the start left the old name open")
	}
	if _, err := os.Stat(checklistPath(root, liveListRel)); err != nil {
		t.Fatalf("the list was not moved: %v", err)
	}
}

// overwritten is a list this build wrote whose block was taken away and a
// released abcd then wrote over, finishing the one entry.
func overwritten(t *testing.T) string {
	t.Helper()
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Kept item")
	if err := os.RemoveAll(checklistPath(root, releasedListRel)); err != nil {
		t.Fatal(err)
	}
	plantReleased(t, root, releasedList("00", checklist.Done))
	return root
}

func TestSessionStartNamesTheEntriesTheFilesDifferedOn(t *testing.T) {
	root := overwritten(t)
	so := hookStart(t, root, "startup")
	for _, want := range []string{"differed on kept-item", "kept as .abcd/.work.local/checklist.kept-"} {
		if !strings.Contains(so, want) {
			t.Errorf("the start does not say %q:\n%s", want, so)
		}
	}
	if !isBlocked(root) {
		t.Error("the start left the old name open")
	}
}

func TestChecklistWriteNamesTheEntriesTheFilesDifferedOn(t *testing.T) {
	root := overwritten(t)
	_, errOut, code := runChecklist(t, "add", "A second item")
	if code != 0 {
		t.Fatalf("add: exit %d\n%s", code, errOut)
	}
	for _, want := range []string{"differed on kept-item", "kept as .abcd/.work.local/checklist.kept-"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("the notice does not say %q:\n%s", want, errOut)
		}
	}
	got, _ := filepath.Glob(checklistPath(root, checklist.TierRelPath+"/checklist.kept-*.json"))
	if len(got) == 0 {
		t.Error("no losing file was kept")
	}
}

func TestChecklistRefusalNamesTheFaultyFileAndKeepsTheBlock(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Build the verbs")
	if err := os.WriteFile(checklistPath(root, liveListRel), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(checklistPath(root, releasedMirrorRel)); err != nil {
		t.Fatal(err)
	}
	code, env, out := codedRefusal(t, "checklist", "add", "Another")
	if code != 2 || env.Code != "checklist/unreadable" {
		t.Fatalf("add: exit %d code %q\n%s", code, env.Code, out)
	}
	for _, want := range []string{"checklist.live.json does not decode", "repair it", "leave it where it is"} {
		if !strings.Contains(env.Error, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, env.Error)
		}
	}
	if strings.Contains(env.Error, "checklist.json and") || strings.Contains(env.Error, "Moving checklist.json") {
		t.Errorf("the refusal leads to the block being taken away:\n%s", env.Error)
	}
	if !isBlocked(root) {
		t.Error("the block is gone")
	}
}

// mustSayUnread runs a verb that looks one item up, which must refuse with why
// the list was not read and not with there being no such item.
func mustSayUnread(t *testing.T, why string, args ...string) {
	t.Helper()
	_, errOut, code := runChecklist(t, args...)
	if code != 2 || !strings.Contains(errOut, "could not be read") || !strings.Contains(errOut, why) ||
		strings.Contains(errOut, errChecklistNoItem.Error()) {
		t.Errorf("%v: exit %d, want 2 saying the list was not read (%q):\n%s", args, code, why, errOut)
	}
}

func TestChecklistLookupOverAListItCannotReadSaysWhy(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Build the verbs")
	if err := os.WriteFile(checklistPath(root, liveListRel), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(checklistPath(root, releasedMirrorRel)); err != nil {
		t.Fatal(err)
	}
	mustSayUnread(t, "does not decode", "show", "build-the-verbs")
}

// TestAListGoneFromBesideItsFolderAtSessionStartAndTheVerbs: the folder under
// the old name outlives the list and its copy.
func TestAListGoneFromBesideItsFolderAtSessionStartAndTheVerbs(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Build the verbs")
	for _, rel := range []string{liveListRel, releasedMirrorRel} {
		if err := os.Remove(checklistPath(root, rel)); err != nil {
			t.Fatal(err)
		}
	}
	const why = "a list may have been kept here"
	if out := mustChecklist(t); !strings.Contains(out, "No checklist to show") {
		t.Errorf("the bare verb does not warn:\n%s", out)
	}
	if so := hookStart(t, root, "startup"); !strings.Contains(so, why) {
		t.Errorf("the start says nothing of it:\n%s", so)
	}
	mustSayUnread(t, why, "show", "build-the-verbs")
	mustSayUnread(t, why, "set", "build-the-verbs", "--state", "done")
	_, errOut, code := runChecklist(t, "add", "Another")
	if code != 0 || !strings.Contains(errOut, why) || !strings.Contains(errOut, "A new list was started") {
		t.Errorf("add: exit %d, want 0 saying a new list was started:\n%s", code, errOut)
	}
}

func TestChecklistRefusalOfAChangedListFileExitsTwo(t *testing.T) {
	err := checklistRefusal("add", fmt.Errorf("%w (checklist.live.json), so nothing was written; run the command again", checklist.ErrChanged))
	var ee *exitError
	if !errors.As(err, &ee) || ee.Code != 2 || strings.Count(ee.Msg, "nothing was written") != 1 || strings.Contains(ee.Msg, "(nothing written)") {
		t.Errorf("the refusal is %v", err)
	}
}

// TestChecklistSessionStartSaysItLeftTheListOpenOverAFailedCopy: the list is
// shown, not moved, and the session is told why.
func TestChecklistSessionStartSaysItLeftTheListOpenOverAFailedCopy(t *testing.T) {
	root := checklistCheckout(t)
	plantReleased(t, root, releasedList("00", checklist.Working))
	if err := os.Chmod(checklistPath(root, releasedMirrorRel), 0o644); err != nil {
		t.Fatal(err)
	}
	so := hookStart(t, root, "startup")
	for _, want := range []string{"] kept-item: Kept item", "an earlier abcd may still overwrite it",
		"checklist.last-good.json", "chmod u+r,go-rwx"} {
		if !strings.Contains(so, want) {
			t.Errorf("the start does not say %q:\n%s", want, so)
		}
	}
	if isBlocked(root) {
		t.Error("the list was moved past a failed copy")
	}
	// With no room in the context, stderr has said it already and says it once,
	// beside the line that no item fits.
	_, errs := startPart(root, 20)
	if strings.Count(errs, "chmod u+r,go-rwx checklist.last-good.json") != 1 || strings.Count(errs, "\n") != 2 ||
		!strings.Contains(errs, "none of the 1 items fits") {
		t.Errorf("stderr: %q", errs)
	}
}

// TestChecklistLookupThatFindsNothingSaysAFileWasPassedOver: the entry asked
// for may be in the file the reader left out.
func TestChecklistLookupThatFindsNothingSaysAFileWasPassedOver(t *testing.T) {
	for name, broken := range map[string]string{
		"the list, so the copy is shown": liveListRel,
		"the copy, beside a list":        releasedMirrorRel,
	} {
		t.Run(name, func(t *testing.T) {
			root := checklistCheckout(t)
			mustChecklist(t, "add", "Build the verbs")
			if err := os.WriteFile(checklistPath(root, broken), []byte("{"), 0o600); err != nil {
				t.Fatal(err)
			}
			why := filepath.Base(broken) + " does not decode"
			for _, args := range [][]string{{"show", "written-later"}, {"set", "written-later", "--state", "done"}} {
				_, errOut, code := runChecklist(t, args...)
				if code != 2 || !strings.Contains(errOut, why) || !strings.Contains(errOut, "passed over") {
					t.Errorf("%v: exit %d, want 2 naming the file passed over:\n%s", args, code, errOut)
				}
			}
		})
	}
}

// TestChecklistSessionStartSaysOnStderrThatTheMoveFailed: the list is read and
// shown, and the failure to keep an earlier abcd off it is said.
func TestChecklistSessionStartSaysOnStderrThatTheMoveFailed(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes to a read-only folder")
	}
	root := checklistCheckout(t)
	plantReleased(t, root, releasedList("00", checklist.Working))
	tier := checklistPath(root, checklist.TierRelPath)
	if err := os.Chmod(tier, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(tier, 0o700) })
	var errs bytes.Buffer
	text, _ := sessionStartChecklist(context.Background(), &errs, root, checklistRenderBudget)
	if !strings.Contains(text, "] kept-item: Kept item") {
		t.Errorf("the list is not shown:\n%s", text)
	}
	if !strings.Contains(errs.String(), "the list is still where an earlier abcd can write over it") {
		t.Errorf("stderr says nothing of it: %q", errs.String())
	}
}

// TestChecklistAddOverAFolderAtTheCopyWritesNothing: exit 2, the folder named
// with what clears it, and no item written for a repeat to double.
func TestChecklistAddOverAFolderAtTheCopyWritesNothing(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Build the verbs")
	if err := os.Remove(checklistPath(root, releasedMirrorRel)); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(checklistPath(root, releasedMirrorRel), 0o700); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		_, errOut, code := runChecklist(t, "add", "Another")
		if code != 2 || !strings.Contains(errOut, "checklist.last-good.json is a folder") ||
			!strings.Contains(errOut, "move that folder") {
			t.Fatalf("add: exit %d\n%s", code, errOut)
		}
	}
	if out := mustChecklist(t, "--json"); strings.Contains(out, "Another") {
		t.Errorf("a refused add is listed:\n%s", out)
	}
}

// TestChecklistWriteNoticeSaysTheModeRemedyOfTheRenamedFile: the reader's
// remedy names a file as the read found it, and the write has renamed it by the
// time the command speaks, so the command says the remedy of the new name.
func TestChecklistWriteNoticeSaysTheModeRemedyOfTheRenamedFile(t *testing.T) {
	setAsideAs := regexp.MustCompile(`set aside, unchanged, as \.abcd/\.work\.local/(checklist\.unreadable-[0-9A-Za-z-]+\.json)`)
	for name, tc := range map[string]struct {
		rel   string
		mode  os.FileMode
		chmod string
	}{
		"a list this account may not read": {releasedListRel, 0, "chmod u+r "},
		"a copy others may read":           {releasedMirrorRel, 0o644, "chmod u+r,go-rwx "},
	} {
		t.Run(name, func(t *testing.T) {
			root := checklistCheckout(t)
			plantReleased(t, root, releasedList("00", checklist.Working))
			p := checklistPath(root, tc.rel)
			if err := os.Chmod(p, tc.mode); err != nil {
				t.Fatal(err)
			}
			if _, err := os.ReadFile(p); tc.mode == 0 && err == nil {
				t.Skip("this account reads a mode-000 file (root)")
			}
			_, errOut, code := runChecklist(t, "add", "Another")
			if code != 0 {
				t.Fatalf("add: exit %d\n%s", code, errOut)
			}
			kept := setAsideAs.FindStringSubmatch(errOut)
			if kept == nil {
				t.Fatalf("the notice names no file set aside:\n%s", errOut)
			}
			if want := tc.chmod + kept[1]; !strings.Contains(errOut, want) {
				t.Errorf("the notice does not say %q:\n%s", want, errOut)
			}
			if stale := tc.chmod + filepath.Base(tc.rel); strings.Contains(errOut, stale) {
				t.Errorf("the notice says %q of a file it renamed:\n%s", stale, errOut)
			}
		})
	}
}

// TestChecklistWriteNamesALinkItTookFromTheOldName: the list reads, and the
// write that makes the folder again says where the link went.
func TestChecklistWriteNamesALinkItTookFromTheOldName(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Build the verbs")
	if err := os.RemoveAll(checklistPath(root, releasedListRel)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("elsewhere.json", checklistPath(root, releasedListRel)); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := runChecklist(t, "add", "Another")
	if code != 0 || !strings.Contains(errOut, "checklist.json it replaced was set aside, unchanged, as .abcd/.work.local/checklist.unreadable-") {
		t.Fatalf("add: exit %d\n%s", code, errOut)
	}
}

// TestChecklistWriteNamesALinkItTookFromAListName: a link at the list's name,
// or at its copy's, is kept under another name, and the write's answer says so
// to the person, on stderr and in the JSON.
func TestChecklistWriteNamesALinkItTookFromAListName(t *testing.T) {
	for _, rel := range []string{checklist.FileRelPath, checklist.LastGoodRelPath} {
		for _, asJSON := range []bool{false, true} {
			root := checklistCheckout(t)
			mustChecklist(t, "add", "Build the verbs")
			if err := os.Remove(checklistPath(root, rel)); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("elsewhere.json", checklistPath(root, rel)); err != nil {
				t.Fatal(err)
			}
			args := []string{"add", "Another"}
			if asJSON {
				args = append(args, "--json")
			}
			out, errOut, code := runChecklist(t, args...)
			said := errOut
			if asJSON {
				said = out
			}
			want := filepath.Base(rel) + " it replaced was set aside, unchanged, as .abcd/.work.local/checklist.unreadable-"
			if code != 0 || !strings.Contains(said, want) {
				t.Errorf("add over a link at %s, json %v: exit %d\n%s%s", rel, asJSON, code, out, errOut)
			}
		}
	}
}
