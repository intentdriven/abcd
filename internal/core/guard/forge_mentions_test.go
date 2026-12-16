package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The mention half of the forge-text check (iss-2610261152125261). In a
// repository that also opted into it (outbound.declare_mentions in
// .abcd/config.json), a `gh pr create`, `gh pr new` or `gh pr edit` whose title
// and body name an issue id without a `Resolves:` or `Refs:` line declaring it
// is blocked under forge-text-mention: RS004 over a pull request, judged before
// the forge keeps it rather than in hosted CI after the push.

const forgeMentionsOptedIn = `{"outbound": {"forge": true, "declare_mentions": true}}`

// disclosed is a body tail carrying the disclosure line, so a case below is
// judged on its mentions alone.
const disclosed = "\n\nAssisted-by: Claude:claude-opus-5-5"

func TestForgeMentionBlocksAnUndeclaredIssueId(t *testing.T) {
	_, reg := forgeRepo(t, forgeMentionsOptedIn)
	cases := []string{
		`gh pr create --title "fix the walk (iss-12)" --body "Summary` + disclosed + `"`,
		`gh pr create --title "fix the walk" --body "Fixes iss-12.` + disclosed + `"`,
		`gh pr new -t fix -b "Ref: iss-12` + disclosed + `"`,
		`gh pr edit 3 --body "Touches iss-12 and iss-13.\n\nRefs: iss-12` + disclosed + `"`,
		`gh pr create --title fix --body "iss-9 and itd-146\n\nRefs: itd-146, iss-9` + disclosed + `"`,
	}
	for _, cmd := range cases {
		// A case writes a newline in the body as \n; the line gh is handed
		// carries a real one.
		cmd = strings.ReplaceAll(cmd, `\n`, "\n")
		t.Run(cmd, func(t *testing.T) {
			d := forgeCheck(t, reg, cmd)
			if d.Verdict != VerdictBlock || !contains(d.Matches, forgeMentionEntryID) {
				t.Fatalf("Check = %q via %q (matches %v), want block via %q: %s", d.Verdict, d.EntryID, d.Matches, forgeMentionEntryID, d.Message)
			}
			if !strings.Contains(d.Message, "Refs: iss-") || !strings.Contains(d.Message, "Resolves: iss-") {
				t.Errorf("the refusal does not teach both declarations: %s", d.Message)
			}
		})
	}
}

func TestForgeMentionAllowsADeclaredOrUnseenMention(t *testing.T) {
	_, reg := forgeRepo(t, forgeMentionsOptedIn)
	cases := []string{
		`gh pr create --title "fix the walk (iss-12)" --body "Summary\n\nResolves: iss-12` + disclosed + `"`,
		`gh pr create --title fix --body "iss-1 and iss-2\n\nRefs: iss-1, iss-2` + disclosed + `"`,
		`gh pr create --title "Refs: iss-12" --body "See iss-12.` + disclosed + `"`,
		`gh pr create --title fix --body "xiss-12 is not a mention` + disclosed + `"`,
		// Only a pull request is held to it: a comment and an issue are not.
		`gh pr comment 3 --body "This touches iss-12."`,
		`gh issue create --title "iss-12 follow-up" --body "Split from iss-12."`,
		// A title or body the line does not fix may hold the declaration.
		`gh pr edit 3 --title "fix iss-12"`,
		`gh pr create --title "fix iss-12" --body "$BODY"`,
		`gh pr create --title "$TITLE" --body "$BODY"`,
		`gh pr create --title "fix iss-12" --body-file -`,
		`gh pr create --title "fix iss-12" --fill`,
	}
	for _, cmd := range cases {
		// A case writes a newline in the body as \n; the line gh is handed
		// carries a real one.
		cmd = strings.ReplaceAll(cmd, `\n`, "\n")
		t.Run(cmd, func(t *testing.T) {
			d := forgeCheck(t, reg, cmd)
			if contains(d.Matches, forgeMentionEntryID) {
				t.Fatalf("Check = %q via %q, want no mention verdict: %s", d.Verdict, d.EntryID, d.Message)
			}
		})
	}
}

func TestForgeMentionReadsTheBodyFile(t *testing.T) {
	root, reg := forgeRepo(t, forgeMentionsOptedIn)
	for name, body := range map[string]string{
		"bare.md":     "Fixes iss-12." + disclosed + "\n",
		"declared.md": "Fixes iss-12.\n\nResolves: iss-12" + disclosed + "\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if d := forgeCheck(t, reg, "cd "+root+" && gh pr create --title fix --body-file bare.md"); !contains(d.Matches, forgeMentionEntryID) {
		t.Fatalf("a body file naming an undeclared id: Check = %q via %q, want block via %q", d.Verdict, d.EntryID, forgeMentionEntryID)
	}
	if d := forgeCheck(t, reg, "cd "+root+" && gh pr create --title \"fix iss-12\" -F declared.md"); contains(d.Matches, forgeMentionEntryID) {
		t.Fatalf("a body file declaring the title's id: Check = %q via %q, want no mention verdict: %s", d.Verdict, d.EntryID, d.Message)
	}
}

// TestForgeMentionWarnsBesideAnOpaqueTitle (iss-2612152303037818): a title the
// line does not fix (a substitution, a variable) no longer silences the check
// on a body the guard read whole. A title is one line and the gate wants a
// declaration on a line of its own, so the hidden title is unlikely to be the
// declaration: the body's undeclared id is warned about, naming the id and the
// line to add, and the command runs.
func TestForgeMentionWarnsBesideAnOpaqueTitle(t *testing.T) {
	root, reg := forgeRepo(t, forgeMentionsOptedIn)
	for name, body := range map[string]string{
		"prose.md":    "Fixes the walk.\n\nRefs: iss-12 for the walk it touches" + disclosed + "\n",
		"declared.md": "Fixes the walk in iss-12.\n\nRefs: iss-12" + disclosed + "\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// The registry reads from root, so a relative body file resolves there; a
	// full path is read the same.
	prose, declared := filepath.Join(root, "prose.md"), filepath.Join(root, "declared.md")
	warned := []string{
		`gh pr create --title "$(git log -1 --format=%s)" --body-file ` + prose,
		`gh pr create --title "$(git log -1 --format=%s)" --body-file prose.md`,
		"cd " + root + ` && gh pr create --title "$TITLE" -F prose.md`,
		`gh pr create --title "$TITLE" --body "Fixes iss-12.` + disclosed + `"`,
		// The attached title forms, read from the word's head.
		`gh pr create --title="$TITLE" -F prose.md`,
		`gh pr create -t"$TITLE" -F prose.md`,
		// gh posts the last of two titles: here the hidden one.
		`gh pr create --title fix --title "$TITLE" -F prose.md`,
	}
	for _, cmd := range warned {
		t.Run(cmd, func(t *testing.T) {
			d := forgeCheck(t, reg, cmd)
			if d.Verdict == VerdictBlock || !contains(d.Matches, forgeMentionEntryID) {
				t.Fatalf("Check = %q via %q (matches %v), want a warn via %q: %s", d.Verdict, d.EntryID, d.Matches, forgeMentionEntryID, d.Message)
			}
			if d.EntryID == forgeMentionEntryID && (!strings.Contains(d.Message, "iss-12") || !strings.Contains(d.Message, "Refs: iss-12")) {
				t.Errorf("the warn does not name the id and the line to add: %s", d.Message)
			}
		})
	}
	quiet := []string{
		// A body that declares the id it names gives no warning.
		`gh pr create --title "$(git log -1 --format=%s)" --body-file ` + declared,
		// An opaque body still judges nothing: the hidden part may declare it.
		`gh pr create --title "$TITLE" --body "$BODY"`,
		`gh pr create --title "$(git log -1 --format=%s)" --body-file -`,
		// A body read whole beside a hidden second body is not judged either,
		// whichever comes first, and with the title fixed a hidden body taken
		// for a hidden title would warn.
		`gh pr create --title fix --body-file prose.md --body "$BODY"`,
		`gh pr create --title fix --body "$BODY" --body-file prose.md`,
		`gh pr create --title fix --body-file prose.md --body="$BODY"`,
		`gh pr create --title fix -F prose.md -b"$BODY"`,
	}
	for _, cmd := range quiet {
		t.Run(cmd, func(t *testing.T) {
			if d := forgeCheck(t, reg, cmd); contains(d.Matches, forgeMentionEntryID) {
				t.Fatalf("Check = %q via %q, want no mention verdict: %s", d.Verdict, d.EntryID, d.Message)
			}
		})
	}
	// gh posts the last of two titles: here the fixed one, so the body is held
	// to the block as a text read whole.
	cmd := `gh pr create --title "$TITLE" --title fix -F prose.md`
	if d := forgeCheck(t, reg, cmd); d.Verdict != VerdictBlock || d.EntryID != forgeMentionEntryID {
		t.Fatalf("%s: Check = %q via %q (matches %v), want block via %q", cmd, d.Verdict, d.EntryID, d.Matches, forgeMentionEntryID)
	}
}

// TestForgeMentionCdBeforeASubstitutionLeavesTheBodyUnread pins the open gap
// iss-2612160621141365: a `cd <dir> &&` earlier on a line whose posting
// command holds a command substitution leaves the directory unknown to the
// guard, so a relative body file goes unread (forge-text-unread) and the
// mention check never sees it, though the substitution runs only once the cd
// has succeeded, in that directory. The same line with a variable title, or
// with no cd, is read (TestForgeMentionWarnsBesideAnOpaqueTitle). When the gap
// is closed this test flips to expect the mention warn.
func TestForgeMentionCdBeforeASubstitutionLeavesTheBodyUnread(t *testing.T) {
	root, reg := forgeRepo(t, forgeMentionsOptedIn)
	if err := os.WriteFile(filepath.Join(root, "prose.md"), []byte("Fixes the walk.\n\nRefs: iss-12 for the walk"+disclosed+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := "cd " + root + ` && gh pr create --title "$(git log -1 --format=%s)" --body-file prose.md`
	d := forgeCheck(t, reg, cmd)
	if !contains(d.Matches, forgeUnreadEntryID) || contains(d.Matches, forgeMentionEntryID) {
		t.Fatalf("Check = %q via %q (matches %v), want %q alone of the two: %s", d.Verdict, d.EntryID, d.Matches, forgeUnreadEntryID, d.Message)
	}
}

// TestForgeMentionWarnSpeaksOnItsOwn: with nothing else on the line to judge,
// the warn is the verdict, and its text names the id and both declarations.
func TestForgeMentionWarnSpeaksOnItsOwn(t *testing.T) {
	_, reg := forgeRepo(t, forgeMentionsOptedIn)
	d := forgeCheck(t, reg, `gh pr create --title "$TITLE" --body "Fixes iss-12.`+disclosed+`"`)
	if d.Verdict != VerdictWarn || d.EntryID != forgeMentionEntryID {
		t.Fatalf("Check = %q via %q (matches %v), want warn via %q", d.Verdict, d.EntryID, d.Matches, forgeMentionEntryID)
	}
	for _, want := range []string{"iss-12", "Refs: iss-12", "Resolves: iss-12"} {
		if !strings.Contains(d.Message, want) {
			t.Errorf("the warn does not carry %q: %s", want, d.Message)
		}
	}
}

// TestForgeMentionNeedsItsOwnOptIn: the rule is this repository's (RS004), not
// a convention every managed repository keeps, so outbound.forge alone does not
// turn it on.
func TestForgeMentionNeedsItsOwnOptIn(t *testing.T) {
	cmd := `gh pr create --title fix --body "Fixes iss-12.` + disclosed + `"`
	for name, config := range map[string]string{
		"forge only":                 forgeOptedIn,
		"mentions without forge":     `{"outbound": {"declare_mentions": true}}`,
		"mentions not a boolean":     `{"outbound": {"forge": true, "declare_mentions": "true"}}`,
		"mentions explicitly turned": `{"outbound": {"forge": true, "declare_mentions": false}}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, reg := forgeRepo(t, config)
			if d := forgeCheck(t, reg, cmd); contains(d.Matches, forgeMentionEntryID) {
				t.Fatalf("Check = %q via %q, want no mention verdict under %s", d.Verdict, d.EntryID, config)
			}
		})
	}
}
