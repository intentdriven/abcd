package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/shellquote"
)

// TestAFullPageOfTheForgesRecordKeepsNoMarkForWhatItDidNotCover is C17 when
// the forge's record runs past the one page abcd reads: a hundred pushes,
// the newest, fill it, and the commit beneath them is covered by none of
// them. That commit is never kept as asked, so the next `abcd status` asks
// again, and each says the record was not read in full.
func TestAFullPageOfTheForgesRecordKeepsNoMarkForWhatItDidNotCover(t *testing.T) {
	w := newReserveWorld(t)
	pat := w.clone(t, "pat", "5+pat@users.noreply.github.com")
	// The branch is named by octo's login, as a release before the holder id
	// named it: only such a branch names an account the forge is asked about.
	var tips []string
	for _, item := range []string{"1", "2"} {
		tips = append(tips, w.legacyAnnounce(t, "octo", item))
	}
	older, newer := tips[0], tips[1]
	var page []map[string]any
	for range 100 {
		page = append(page, map[string]any{"before": newer, "after": newer, "activity_type": "push",
			"ref": claim.StatusRefPrefix + "octo", "actor": map[string]any{"login": "octo", "type": "User"}})
	}
	page[len(page)-1]["before"] = older
	body, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	answer, calls := filepath.Join(dir, "answer.json"), filepath.Join(dir, "calls")
	if err := os.WriteFile(answer, body, 0o600); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho call >>" + shellquote.Single(calls) + "\n" + ghIncludedHeaders + "cat " + shellquote.Single(answer) + "\n"
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	gh := t.TempDir()
	gitInitAt(t, gh)
	gitCmd(t, gh, "remote", "add", "origin", "https://github.com/intentdriven/abcd.git")
	real := statusPushers
	statusPushers = func(ctx context.Context, _, branch string) ([]claim.Push, error) { return real(ctx, gh, branch) }
	t.Cleanup(func() { statusPushers = real })

	for run := 1; run <= 2; run++ {
		code, stdout, stderr := reserveRun(t, pat, "status", "--json")
		if code != 0 {
			t.Fatalf("status run %d: exit %d, %s", run, code, stderr)
		}
		var got statusJSON
		if err := json.Unmarshal([]byte(stdout), &got); err != nil {
			t.Fatalf("--json: %v\n%s", err, stdout)
		}
		if !strings.Contains(got.SendersUnchecked, "abcd/status/octo: the forge's record was not read in full") {
			t.Fatalf("status run %d: senders unchecked = %q; want the record said to be read in part", run, got.SendersUnchecked)
		}
		for _, a := range got.Announcements {
			if a.Commit == older && a.Check != claim.SenderClaimed {
				t.Fatalf("status run %d: the commit no push covered reads %q; want claimed", run, a.Check)
			}
		}
		data, err := os.ReadFile(calls)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(data), "call\n"); n != run {
			t.Fatalf("after status run %d the forge was asked %d times; want %d, each run asking again", run, n, run)
		}
	}
}

// TestTheStatusPushersReadTheRecordOfTheNameAsked (dcn-2612051032060700):
// asked with a status branch's name, the forge is asked for the record of
// pushes to abcd/status/<name> alone, and asked with the old name's whole
// ref, for that ref's record alone; one question each.
func TestTheStatusPushersReadTheRecordOfTheNameAsked(t *testing.T) {
	push := func(ref, login string) string {
		data, err := json.Marshal([]map[string]any{{"before": strings.Repeat("0", 40), "after": strings.Repeat("a", 40),
			"activity_type": "push", "ref": ref, "actor": map[string]any{"login": login, "type": "User"}}})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for name, c := range map[string]struct {
		asked, newAnswer, want string
	}{
		"the new name, its record naming a push": {"octo", push(claim.StatusRefPrefix+"octo", "octo"), "octo"},
		"the new name, its record empty":         {"octo", "[]", ""},
		"the old name":                           {claim.LegacyStatusRefPrefix + "octo", push(claim.StatusRefPrefix+"octo", "octo"), "quinn"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			newAnswer, oldAnswer, calls := filepath.Join(dir, "new.json"), filepath.Join(dir, "old.json"), filepath.Join(dir, "calls")
			for path, body := range map[string]string{newAnswer: c.newAnswer, oldAnswer: push(claim.LegacyStatusRefPrefix+"octo", "quinn")} {
				if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			script := "#!/bin/sh\necho call >>" + shellquote.Single(calls) + "\n" + ghIncludedHeaders +
				"case \"$*\" in *abcd%2Fstatus%2F*) cat " + shellquote.Single(newAnswer) + " ;; *) cat " + shellquote.Single(oldAnswer) + " ;; esac\n"
			if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			repo := t.TempDir()
			gitInitAt(t, repo)
			gitCmd(t, repo, "remote", "add", "origin", "https://github.com/intentdriven/abcd.git")
			got, err := statusPushers(context.Background(), repo, c.asked)
			if err != nil || (c.want == "" && len(got) != 0) || (c.want != "" && (len(got) != 1 || got[0].Pusher != c.want)) {
				t.Fatalf("statusPushers = %+v, %v; want one push by %q (none for \"\")", got, err, c.want)
			}
			data, _ := os.ReadFile(calls)
			if n := strings.Count(string(data), "call\n"); n != 1 {
				t.Fatalf("the forge was asked %d times; want 1", n)
			}
		})
	}
}
