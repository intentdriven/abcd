package landing

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// The enqueue step's dependency check (depends.go): a pull request whose body
// names another in a Depends-On line is armed only once that one has merged
// (itd-2610170634394993, spc-2610230758581403 step 2a).

// dependsAt is the clock the tests judge by: an hour after dependsCreated, so
// a wait's deadline is 2026-11-11T08:00:00Z.
var dependsAt = time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)

// dependsDeadline is the deadline of a wait that began at dependsCreated.
var dependsDeadline = time.Date(2026, 11, 11, 8, 0, 0, 0, time.UTC)

// dependsFixture is a fixture whose pull request #7 is ready to arm through a
// merge queue, its body body, its dependencies' answers in deps, judged at
// clock.
func dependsFixture(t *testing.T, body string, deps map[int]string, clock time.Time) (*fixture, Options) {
	t.Helper()
	f := newFixture(t, queueRuleset)
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewBlocked, viewQueued}
	f.forge.depends = map[int]string{7: dependsPRAnswer(7, "OPEN", false, "main", dependsCreated, body)}
	for n, a := range deps {
		f.forge.depends[n] = a
	}
	o := f.options()
	o.Now = func() time.Time { return clock }
	return f, o
}

func openDep(n int, body string) string {
	return dependsPRAnswer(n, "OPEN", false, "main", "2026-11-09T08:00:00Z", body)
}

// dependsReads is the pull request numbers the check read, in order.
func (f *fakeForge) dependsReads() []string {
	var out []string
	for _, c := range f.calls {
		if len(c) > 3 && c[3] == "query="+dependsQuery {
			out = append(out, strings.TrimPrefix(c[len(c)-1], "n="))
		}
	}
	return out
}

// noArming fails the test when the landing armed, toggled or withdrew
// anything.
func noArming(t *testing.T, f *fixture) {
	t.Helper()
	if n := f.forge.called("pr", "merge"); n != 0 {
		t.Fatalf("forge calls %v: want nothing armed, toggled or withdrawn", f.forge.calls)
	}
}

// A body with no Depends-On line lands as it did before the check: one read
// of the pull request itself, then the arming and its confirmation.
func TestLandArmsAPullRequestWithNoDependsOnLineAsBefore(t *testing.T) {
	for name, body := range map[string]string{
		"an empty body": "",
		"prose":         "## Summary\n\nThe order depends on the queue.\n\nRefs: iss-1",
	} {
		t.Run(name, func(t *testing.T) {
			f, o := dependsFixture(t, body, nil, dependsAt)
			res, err := f.land(o)
			if err != nil {
				t.Fatal(err)
			}
			if got := f.forge.dependsReads(); len(got) != 1 || got[0] != "7" {
				t.Fatalf("dependency reads %v, want #7 alone", got)
			}
			if f.forge.called("pr", "merge", "7", "--auto", "--merge", "--match-head-commit="+f.head()) != 1 || f.forge.called("pr", "merge", "7", "--disable-auto") != 0 {
				t.Fatalf("forge calls %v, want one arm pinned to the head and no toggle", f.forge.calls)
			}
			// The one read comes after the first state query and before the
			// arming, and the calls around it are the ones the path made
			// before the check: state, arm, state.
			var order []string
			for _, c := range f.forge.calls {
				switch {
				case len(c) > 3 && c[3] == "query="+dependsQuery:
					order = append(order, "depends")
				case len(c) > 3 && c[3] == "query="+PRStateQuery:
					order = append(order, "state")
				case len(c) > 1 && c[0] == "pr" && c[1] == "merge":
					order = append(order, "merge")
				}
			}
			if got := strings.Join(order, " "); got != "state depends merge state" {
				t.Fatalf("calls in order %q, want %q", got, "state depends merge state")
			}
			if s := step(t, res, "enqueue"); s.Status != StatusDone || !strings.HasSuffix(s.Note, "; it is in the merge queue") {
				t.Fatalf("enqueue step %+v, want armed and confirmed queued", s)
			}
		})
	}
}

// A dependency not yet merged, open or queued, stops the step with nothing
// armed, naming it and the wait's deadline, up to one nanosecond before it.
func TestLandWaitsOnAnUnmergedDependency(t *testing.T) {
	one := "pull request #7 depends on #5, which has not merged, so nothing was armed: run abcd land again after it merges; the wait is refused from 2026-11-11T08:00:00Z, 24 hours after #7 was opened"
	for _, c := range []struct {
		name  string
		body  string
		deps  map[int]string
		clock time.Time
		want  string
	}{
		{"open", "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt, one},
		{"queued", "Depends-On: #5", map[int]string{5: dependsPRAnswer(5, "OPEN", true, "main", dependsCreated, "")}, dependsAt, one},
		{"a nanosecond before the deadline", "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsDeadline.Add(-time.Nanosecond), one},
		{"two, one merged", "Depends-On: #4, #5, #6", map[int]string{4: dependsPRAnswer(4, "MERGED", false, "main", dependsCreated, ""), 5: openDep(5, ""), 6: openDep(6, "")}, dependsAt,
			"pull request #7 depends on #5, #6, which have not merged, so nothing was armed: run abcd land again after they merge; the wait is refused from 2026-11-11T08:00:00Z, 24 hours after #7 was opened"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, o := dependsFixture(t, c.body, c.deps, c.clock)
			res, err := f.land(o)
			if err != nil {
				t.Fatal(err)
			}
			noArming(t, f)
			if s := step(t, res, "enqueue"); s.Status != StatusStopped || s.Note != c.want {
				t.Fatalf("enqueue step %+v\n want stopped, saying %q", s, c.want)
			}
		})
	}
}

// Every dependency merged: the step arms as it would with no line.
func TestLandArmsOnceEveryDependencyHasMerged(t *testing.T) {
	f, o := dependsFixture(t, "Depends-On: #5\nDepends-On: #6", map[int]string{
		5: dependsPRAnswer(5, "MERGED", false, "main", dependsCreated, "Depends-On: #4"),
		6: dependsPRAnswer(6, "MERGED", false, "main", dependsCreated, "depends-on #oops"),
	}, dependsAt)
	res, err := f.land(o)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(f.forge.dependsReads(), " "); got != "7 5 6" {
		t.Fatalf("dependency reads %q, want 7 5 6: a merged dependency's own lines are not read", got)
	}
	if f.forge.called("pr", "merge", "7", "--auto", "--merge", "--match-head-commit="+f.head()) != 1 {
		t.Fatalf("forge calls %v, want one arm", f.forge.calls)
	}
	if s := step(t, res, "enqueue"); s.Status != StatusDone {
		t.Fatalf("enqueue step %+v, want armed", s)
	}
}

// What refuses the landing, exit 2, nothing armed, each with the whole text:
// the pass's at-once refusals and its deadline, and what only the forge can
// know, refused before the pass.
func TestLandRefusesWhatNoWaitCanRelease(t *testing.T) {
	reword := "; reword #7's Depends-On line (gh pr edit 7 --body-file <file>) so it names only open or merged pull requests into main with no cycle among them, or remove it, then run abcd land again"
	resolve := func(n string) string {
		return "; take #" + n + " out of #7's Depends-On line (gh pr edit 7 --body-file <file>), or name only pull requests into main, then run abcd land again"
	}
	settle := func(n string) string {
		return "; settle what the forge reports for #" + n + " (gh pr view " + n + "), then run abcd land again"
	}
	const prefix = "pull request #7's dependencies refuse it, so nothing was armed: "
	const bad = `holds the words of a dependency line but is not one in the accepted shape, which is "Depends-On: #<number>" alone on a line, more numbers separated by commas; prose in the body must not use those words, so reword that sentence, or write the line in that shape`
	notFound := `{"data":{"repository":{"pullRequest":null}},"errors":[{"type":"NOT_FOUND","path":["repository","pullRequest"],"message":"Could not resolve to a PullRequest with the number of 5."}]}`
	for _, c := range []struct {
		name  string
		body  string
		deps  map[int]string
		clock time.Time
		want  string
	}{
		{"closed unmerged", "Depends-On: #5", map[int]string{5: dependsPRAnswer(5, "CLOSED", false, "main", dependsCreated, "")}, dependsAt,
			prefix + "refused at once, since no wait can release it: depends on #5, closed unmerged" + reword},
		{"a cycle", "Depends-On: #5", map[int]string{5: openDep(5, "Depends-On: #7")}, dependsAt,
			prefix + "refused at once, since no wait can release it: is on or reaches a cycle of unmerged changes among #5, #7" + reword},
		{"itself", "Depends-On: #7", nil, dependsAt,
			prefix + "refused at once, since no wait can release it: is on or reaches a cycle of unmerged changes among #7" + reword},
		{"at the deadline", "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsDeadline,
			prefix + "#5 has not merged, and the 24 hours #7 may wait for it, from its opening at 2026-11-10T08:00:00Z, ended at 2026-11-11T08:00:00Z; merge #5 first and run abcd land again, or remove the Depends-On line from #7's body (gh pr edit 7 --body-file <file>) if #7 need not wait for it"},
		// A line added to a pull request opened more than 24 hours earlier
		// is refused at once, and the text does not say it waited.
		{"a line added past the deadline, two dependencies", "Depends-On: #5, #6", map[int]string{5: openDep(5, ""), 6: openDep(6, "")}, dependsDeadline.Add(72 * time.Hour),
			prefix + "#5, #6 have not merged, and the 24 hours #7 may wait for them, from its opening at 2026-11-10T08:00:00Z, ended at 2026-11-11T08:00:00Z; merge #5, #6 first and run abcd land again, or remove the Depends-On line from #7's body (gh pr edit 7 --body-file <file>) if #7 need not wait for it"},
		{"a start later than the clock", "Depends-On: #5", map[int]string{5: openDep(5, "")}, time.Date(2026, 11, 10, 7, 59, 59, 0, time.UTC),
			prefix + "waits on #5 from a recorded start of 2026-11-10T08:00:00Z, later than the records' time of 2026-11-10T07:59:59Z, so no deadline is derived from it; check this computer's clock against the forge's, then run abcd land again"},
		{"no pull request", "Depends-On: #5", map[int]string{5: notFound}, dependsAt,
			"the forge has no pull request #5 in o/r, so it cannot be resolved as a dependency of #7, and nothing was armed" + resolve("5")},
		{"no pull request, as the forge client fails on it", "Depends-On: #5", map[int]string{5: "!gh api graphql: exit status 1 (gh: Could not resolve to a PullRequest with the number of 5.)"}, dependsAt,
			"the forge has no pull request #5 in o/r, so it cannot be resolved as a dependency of #7, and nothing was armed" + resolve("5")},
		{"the client's message for another number", "Depends-On: #5", map[int]string{5: "!gh api graphql: exit status 1 (gh: Could not resolve to a PullRequest with the number of 50.)"}, dependsAt,
			"the forge could not be asked for pull request #5, so land cannot judge #7's dependencies, and nothing was armed: gh api graphql: exit status 1 (gh: Could not resolve to a PullRequest with the number of 50.)" + settle("5")},
		{"another base", "Depends-On: #5", map[int]string{5: dependsPRAnswer(5, "OPEN", false, "release", dependsCreated, "")}, dependsAt,
			"pull request #5 merges into another branch than the default branch main, so it cannot be resolved as a dependency of #7, and nothing was armed" + resolve("5")},
		{"an unknown state", "Depends-On: #5", map[int]string{5: dependsPRAnswer(5, "LOCKED", false, "main", dependsCreated, "")}, dependsAt,
			`the forge reports pull request #5 in state "LOCKED", which land cannot read, so it cannot judge #7's dependencies, and nothing was armed` + settle("5")},
		{"a lower-case state is no known one", "Depends-On: #5", map[int]string{5: dependsPRAnswer(5, "merged", false, "main", dependsCreated, "")}, dependsAt,
			`the forge reports pull request #5 in state "merged", which land cannot read, so it cannot judge #7's dependencies, and nothing was armed` + settle("5")},
		{"a state of 32 runes", "Depends-On: #5", map[int]string{5: dependsPRAnswer(5, strings.Repeat("é", 32), false, "main", dependsCreated, "")}, dependsAt,
			`the forge reports pull request #5 in state "` + strings.Repeat("é", 32) + `", which land cannot read, so it cannot judge #7's dependencies, and nothing was armed` + settle("5")},
		{"a state of 33 runes", "Depends-On: #5", map[int]string{5: dependsPRAnswer(5, strings.Repeat("é", 33), false, "main", dependsCreated, "")}, dependsAt,
			`the forge reports pull request #5 in state "` + strings.Repeat("é", 32) + `", cut to its first 32 runes, which land cannot read, so it cannot judge #7's dependencies, and nothing was armed` + settle("5")},
		{"another number answered", "Depends-On: #5", map[int]string{5: openDep(6, "")}, dependsAt,
			"the forge answered pull request #6 when asked for #5, so land cannot judge #7's dependencies, and nothing was armed" + settle("5")},
		{"an answer with errors", "Depends-On: #5", map[int]string{5: `{"data":{"repository":{"pullRequest":null}},"errors":[{"type":"FORBIDDEN","message":"Resource not accessible"}]}`}, dependsAt,
			"the forge answered the query for pull request #5 with errors, so land cannot judge #7's dependencies, and nothing was armed: Resource not accessible" + settle("5")},
		{"a pull request beside a not-found error", "Depends-On: #5", map[int]string{5: `{"data":{"repository":{"pullRequest":{"number":5,"state":"MERGED","isInMergeQueue":false,"baseRefName":"main","createdAt":"2026-11-10T08:00:00Z","body":""}}},"errors":[{"type":"NOT_FOUND","message":"x"}]}`}, dependsAt,
			"the forge answered the query for pull request #5 with errors, so land cannot judge #7's dependencies, and nothing was armed: x" + settle("5")},
		{"an answer that does not parse", "Depends-On: #5", map[int]string{5: `{"data":`}, dependsAt,
			"the forge's answer for pull request #5 does not parse, so land cannot judge #7's dependencies, and nothing was armed" + settle("5")},
		{"no repository", "Depends-On: #5", map[int]string{5: `{"data":{"repository":null}}`}, dependsAt,
			"the forge answered no repository o/r for pull request #5, so land cannot judge #7's dependencies, and nothing was armed" + settle("5")},
		{"its own body in a wrong shape", "Title\n\n  depends-on #5 CANARY-7Q", nil, dependsAt,
			"pull request #7's body cannot be read for its dependencies, so nothing was armed: line 3 " + bad + "; edit #7's body on the forge (gh pr edit 7 --body-file <file>), then run abcd land again"},
		{"its own body over the bound", strings.Repeat("x", 65537), nil, dependsAt,
			"pull request #7's body cannot be read for its dependencies, so nothing was armed: the body is 65537 bytes, above the most of 65536; edit #7's body on the forge (gh pr edit 7 --body-file <file>), then run abcd land again"},
		{"a dependency's body in a wrong shape", "Depends-On: #5", map[int]string{5: openDep(5, "Depends-On: #6 CANARY-5Q")}, dependsAt,
			"pull request #5, which #7 depends on, has a body that cannot be read for its dependencies, so nothing was armed: line 1 " + bad + "; edit #5's body on the forge (gh pr edit 5 --body-file <file>), or take #5 out of #7's Depends-On line, then run abcd land again"},
		{"its own creation time unreadable", "Depends-On: #5", map[int]string{7: dependsPRAnswer(7, "OPEN", false, "main", "yesterday", "Depends-On: #5"), 5: openDep(5, "")}, dependsAt,
			"the forge gives pull request #7 no creation time land can read, so no deadline can be derived for its wait on its dependencies, and nothing was armed" + settle("7")},
		{"its own pull request merged since it was listed", "", map[int]string{7: dependsPRAnswer(7, "MERGED", false, "main", dependsCreated, "")}, dependsAt,
			"the forge reports pull request #7 merged since land read its state, so land judged none of its dependencies and armed or withdrew nothing; nothing is left to land for #7 (gh pr view 7)"},
		{"its own pull request into another base", "", map[int]string{7: dependsPRAnswer(7, "OPEN", false, "release", dependsCreated, "")}, dependsAt,
			"the forge's answer for pull request #7 no longer reads it as open into main and outside the merge queue, so land cannot judge its dependencies, and nothing was armed; run abcd land again"},
		{"its own pull request answered as missing", "", map[int]string{7: strings.ReplaceAll(notFound, "of 5.", "of 7.")}, dependsAt,
			"the forge's answer for pull request #7 no longer reads it as open into main and outside the merge queue, so land cannot judge its dependencies, and nothing was armed; run abcd land again"},
		{"no pull request and no error", "Depends-On: #5", map[int]string{5: `{"data":{"repository":{"pullRequest":null}}}`}, dependsAt,
			"the forge has no pull request #5 in o/r, so it cannot be resolved as a dependency of #7, and nothing was armed" + resolve("5")},
		{"a dependency merged into another base", "Depends-On: #5", map[int]string{5: dependsPRAnswer(5, "MERGED", false, "release", dependsCreated, "")}, dependsAt,
			"pull request #5 merges into another branch than the default branch main, so it cannot be resolved as a dependency of #7, and nothing was armed" + resolve("5")},
		// The fix follows the reason: a refusal at once takes the reword fix,
		// the clock fix only the start later than the clock.
		{"closed unmerged with a start later than the clock", "Depends-On: #5", map[int]string{5: dependsPRAnswer(5, "CLOSED", false, "main", dependsCreated, "")}, time.Date(2026, 11, 10, 7, 59, 59, 0, time.UTC),
			prefix + "refused at once, since no wait can release it: depends on #5, closed unmerged" + reword},
		// A creation time that parses to the zero time is no start at all.
		{"its own creation time the zero time", "Depends-On: #5", map[int]string{7: dependsPRAnswer(7, "OPEN", false, "main", "0001-01-01T00:00:00Z", "Depends-On: #5"), 5: openDep(5, "")}, dependsAt,
			"the forge gives pull request #7 no creation time land can read, so no deadline can be derived for its wait on its dependencies, and nothing was armed" + settle("7")},
		// The client's message for that number, whole, and nothing else, is
		// no pull request; beside any other text it is a forge not asked.
		{"the client's message for that number beside another", "Depends-On: #5", map[int]string{5: "!gh api graphql: exit status 1 (gh: rate limited\ngh: Could not resolve to a PullRequest with the number of 5.)"}, dependsAt,
			"the forge could not be asked for pull request #5, so land cannot judge #7's dependencies, and nothing was armed: gh api graphql: exit status 1 (gh: rate limited?gh: Could not resolve to a PullRequest with the number of 5.)" + settle("5")},
		{"the client's message for that number after other text", "Depends-On: #5", map[int]string{5: "!gh api graphql: exit status 1 (x (gh: Could not resolve to a PullRequest with the number of 5.)"}, dependsAt,
			"the forge could not be asked for pull request #5, so land cannot judge #7's dependencies, and nothing was armed: gh api graphql: exit status 1 (x (gh: Could not resolve to a PullRequest with the number of 5.)" + settle("5")},
		// A NOT_FOUND for the repository, or one with no path, is no missing
		// pull request.
		{"no repository, not found", "Depends-On: #5", map[int]string{5: `{"data":{"repository":null},"errors":[{"type":"NOT_FOUND","path":["repository"],"message":"Could not resolve to a Repository with the name 'o/r'."}]}`}, dependsAt,
			"the forge answered the query for pull request #5 with errors, so land cannot judge #7's dependencies, and nothing was armed: Could not resolve to a Repository with the name 'o/r'." + settle("5")},
		{"a not-found error with no path", "Depends-On: #5", map[int]string{5: `{"data":{"repository":{"pullRequest":null}},"errors":[{"type":"NOT_FOUND","message":"y"}]}`}, dependsAt,
			"the forge answered the query for pull request #5 with errors, so land cannot judge #7's dependencies, and nothing was armed: y" + settle("5")},
		// A body with no Depends-On line over the bound in bytes, though
		// under it in characters, is refused all the same.
		{"a body with no line of 65537 bytes", strings.Repeat("語", 21845) + "xx", nil, dependsAt,
			"pull request #7's body cannot be read for its dependencies, so nothing was armed: the body is 65537 bytes, above the most of 65536; edit #7's body on the forge (gh pr edit 7 --body-file <file>), then run abcd land again"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, o := dependsFixture(t, c.body, c.deps, c.clock)
			_, err := f.land(o)
			var r *Refusal
			if !errors.As(err, &r) || r.Held {
				t.Fatalf("err = %v, want a refusal (exit 2)", err)
			}
			if r.Error() != c.want {
				t.Fatalf("refusal\n got  %q\n want %q", r.Error(), c.want)
			}
			if strings.Contains(r.Error(), "CANARY") {
				t.Fatalf("refusal %q quotes the body", r.Error())
			}
			noArming(t, f)
		})
	}
}

// chain is #7 depending on #8, #8 on #9, and so on to #last, which has merged.
func chain(last int) map[int]string {
	deps := map[int]string{}
	for n := 8; n < last; n++ {
		deps[n] = openDep(n, fmt.Sprintf("Depends-On: #%d", n+1))
	}
	deps[last] = dependsPRAnswer(last, "MERGED", false, "main", dependsCreated, "")
	return deps
}

// The check reads at most 25 pull requests, its own included: a chain of 25
// waits, one of 26 is refused as unresolvable, naming the bound.
func TestLandReadsAtMostTwentyFivePullRequests(t *testing.T) {
	f, o := dependsFixture(t, "Depends-On: #8", chain(31), dependsAt)
	res, err := f.land(o)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(f.forge.dependsReads()); n != 25 {
		t.Fatalf("%d reads, want 25", n)
	}
	if s := step(t, res, "enqueue"); s.Status != StatusStopped || !strings.HasPrefix(s.Note, "pull request #7 depends on #8, which has not merged") {
		t.Fatalf("enqueue step %+v, want a wait on #8", s)
	}

	f, o = dependsFixture(t, "Depends-On: #8", chain(32), dependsAt)
	_, err = f.land(o)
	var r *Refusal
	want := "pull request #7's dependencies reach more than 25 pull requests, past what land reads, so they cannot be resolved, and nothing was armed; name fewer pull requests in the Depends-On lines #7 reaches (gh pr edit 7 --body-file <file>), then run abcd land again"
	if !errors.As(err, &r) || r.Error() != want {
		t.Fatalf("err = %v\n want %q", err, want)
	}
	if n := len(f.forge.dependsReads()); n != 25 {
		t.Fatalf("%d reads, want 25 before the refusal", n)
	}
	noArming(t, f)
}

// A forge that cannot be asked refuses, nothing armed.
func TestLandRefusesWhenTheForgeCannotBeAskedForDependencies(t *testing.T) {
	f, o := dependsFixture(t, "", nil, dependsAt)
	f.forge.dependsErr = errors.New("gh: the network is down")
	_, err := f.land(o)
	want := "the forge could not be asked for pull request #7, so land cannot judge #7's dependencies, and nothing was armed: gh: the network is down; settle what the forge reports for #7 (gh pr view 7), then run abcd land again"
	var r *Refusal
	if !errors.As(err, &r) || r.Error() != want {
		t.Fatalf("err = %v\n want %q", err, want)
	}
	noArming(t, f)
}

// A pull request already in the merge queue, or armed by another account, is
// reported as before: its dependencies are not read.
func TestLandReportsAQueuedOrOtherArmedPullRequestWithoutReadingDependencies(t *testing.T) {
	for name, view := range map[string]string{"queued": viewQueued, "armed by another account": viewArmedByOther} {
		t.Run(name, func(t *testing.T) {
			f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
			f.forge.views = []string{view}
			res, err := f.land(o)
			if err != nil {
				t.Fatal(err)
			}
			if got := f.forge.dependsReads(); len(got) != 0 {
				t.Fatalf("dependency reads %v, want none", got)
			}
			noArming(t, f)
			if s := step(t, res, "enqueue"); s.Status != StatusDone {
				t.Fatalf("enqueue step %+v, want reported as done", s)
			}
		})
	}
}

// ownArmed is the forge's state answer for #7 armed by this account (alice),
// CLEAN outside the queue.
const ownArmed = `{"data":{"viewer":{"login":"alice"},"repository":{"pullRequest":{"state":"OPEN","mergeable":"MERGEABLE","mergeStateStatus":"CLEAN","isInMergeQueue":false,"mergeQueueEntry":null,"autoMergeRequest":{"mergeMethod":"MERGE","enabledAt":"2026-11-10T08:30:00Z","enabledBy":{"login":"alice"}},"headRefOid":"@HEAD@"}}}}`

// ownDisarmed is ownArmed once its arming came off.
const ownDisarmed = `{"data":{"viewer":{"login":"alice"},"repository":{"pullRequest":{"state":"OPEN","mergeable":"MERGEABLE","mergeStateStatus":"CLEAN","isInMergeQueue":false,"mergeQueueEntry":null,"autoMergeRequest":null,"headRefOid":"@HEAD@"}}}}`

// withdrewOnly fails the test unless the landing withdrew #7's arming once and
// armed nothing.
func withdrewOnly(t *testing.T, f *fixture) {
	t.Helper()
	if f.forge.called("pr", "merge", "7", "--disable-auto") != 1 || f.forge.called("pr", "merge") != 1 {
		t.Fatalf("forge calls %v: want one withdrawal of #7 and nothing armed", f.forge.calls)
	}
}

// This account's arming already in place is withdrawn on a wait or a
// refusal, since it could merge the pull request before what it depends on,
// and the note or the refusal says so; the forge is asked again that it came
// off.
func TestLandWithdrawsThisAccountsArmingOnAWaitOrARefusal(t *testing.T) {
	f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
	f.forge.views = nil
	f.forge.answers = []string{ownArmed, ownArmed, ownDisarmed}
	res, err := f.land(o)
	if err != nil {
		t.Fatal(err)
	}
	withdrewOnly(t, f)
	want := "pull request #7 depends on #5, which has not merged, so land withdrew this account's earlier arming: run abcd land again after it merges; the wait is refused from 2026-11-11T08:00:00Z, 24 hours after #7 was opened"
	if s := step(t, res, "enqueue"); s.Status != StatusStopped || s.Note != want {
		t.Fatalf("enqueue step %+v\n want stopped, saying %q", s, want)
	}

	f, o = dependsFixture(t, "Depends-On: #5", map[int]string{5: dependsPRAnswer(5, "CLOSED", false, "main", dependsCreated, "")}, dependsAt)
	f.forge.views = nil
	f.forge.answers = []string{ownArmed, ownArmed, ownDisarmed}
	_, err = f.land(o)
	var r *Refusal
	want = "pull request #7's dependencies refuse it, so land withdrew this account's earlier arming: refused at once, since no wait can release it: depends on #5, closed unmerged; reword #7's Depends-On line (gh pr edit 7 --body-file <file>) so it names only open or merged pull requests into main with no cycle among them, or remove it, then run abcd land again"
	if !errors.As(err, &r) || r.Error() != want {
		t.Fatalf("err = %v\n want %q", err, want)
	}
	withdrewOnly(t, f)
}

// A withdrawal that fails, or that the forge does not confirm, is tried
// again on what the next read shows, three times at most, and then refuses
// and tells the author to withdraw the arming by hand.
func TestLandRefusesWhenItCannotWithdrawThisAccountsArming(t *testing.T) {
	const still = "land's dependency check does not let pull request #7 queue, but after 3 tries the forge still reports #7 armed by this account, which can merge it before what it depends on"
	const fix = "; withdraw it yourself (gh pr merge 7 --disable-auto), then run abcd land again, which says what holds it"
	for _, c := range []struct {
		name       string
		failDisarm bool
		answers    []string
		want       string
	}{
		{"the withdrawal fails", true, []string{ownArmed}, still + ", the last try failing: fake forge: the disarm failed" + fix},
		{"the forge still reports it armed", false, []string{ownArmed, ownArmed}, still + fix},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
			f.forge.views = nil
			f.forge.answers = c.answers
			f.forge.failDisarm = c.failDisarm
			_, err := f.land(o)
			var r *Refusal
			if !errors.As(err, &r) || r.Held || r.Error() != c.want {
				t.Fatalf("err = %v\n want %q", err, c.want)
			}
			if f.forge.called("pr", "merge", "7", "--auto") != 0 || f.forge.called("pr", "merge", "7", "--disable-auto") != 3 {
				t.Fatalf("forge calls %v: want three withdrawals and nothing armed", f.forge.calls)
			}
		})
	}
}

// This account's arming at a head land did not gate is refused before the
// dependency check, which reads nothing: a wait would hide it.
func TestLandRefusesThisAccountsArmingAtAnotherHeadBeforeTheDependencies(t *testing.T) {
	f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
	f.forge.views = nil
	f.forge.answer = strings.ReplaceAll(ownArmed, "@HEAD@", strings.Repeat("b", 40))
	_, err := f.land(o)
	var r *Refusal
	if !errors.As(err, &r) || !strings.HasPrefix(r.Reason, "pull request #7 is armed by this account, but its head on the forge is bbbbbbb") {
		t.Fatalf("err = %v, want the refusal of this account's arming at another head", err)
	}
	if got := f.forge.dependsReads(); len(got) != 0 {
		t.Fatalf("dependency reads %v, want none", got)
	}
	noArming(t, f)
}

// The wait limit is the most the pass allows, pinned.
func TestDependsWaitLimitIsADay(t *testing.T) {
	if dependsWaitLimit != 24*time.Hour || maxDependsReads != 25 || maxForgeStateRunes != 32 {
		t.Fatalf("dependsWaitLimit %s, maxDependsReads %d, maxForgeStateRunes %d; want 24h, 25 and 32", dependsWaitLimit, maxDependsReads, maxForgeStateRunes)
	}
}

// withdrewWait is the wait on #5 once this account's arming came off.
const withdrewWait = "pull request #7 depends on #5, which has not merged, so land withdrew this account's earlier arming: run abcd land again after it merges; the wait is refused from 2026-11-11T08:00:00Z, 24 hours after #7 was opened"

// ownQueued is #7 in the merge queue with its auto-merge off, as the forge
// shows a pull request it queued from an arming: the node id is the queue
// entry's handle.
const ownQueued = `{"data":{"viewer":{"login":"alice"},"repository":{"pullRequest":{"id":"PR_7","state":"OPEN","mergeable":"MERGEABLE","mergeStateStatus":"CLEAN","isInMergeQueue":true,"mergeQueueEntry":{"enqueuer":{"login":"alice"}},"autoMergeRequest":null,"headRefOid":"@HEAD@"}}}}`

// otherArmed is #7 armed by another account (bob) where the viewer is alice.
const otherArmed = `{"data":{"viewer":{"login":"alice"},"repository":{"pullRequest":{"state":"OPEN","mergeable":"MERGEABLE","mergeStateStatus":"CLEAN","isInMergeQueue":false,"mergeQueueEntry":null,"autoMergeRequest":{"mergeMethod":"MERGE","enabledAt":"2026-11-10T08:40:00Z","enabledBy":{"login":"bob"}},"headRefOid":"@HEAD@"}}}}`

// Where enqueue returns before the dependency check with this account's
// arming at the gated head (the merge gate unread or not arming, or a
// conflict), the check runs first with its withdrawal: an unmerged
// dependency takes the arming off there too.
func TestLandWithdrawsThisAccountsArmingWhereEnqueueReturnsEarly(t *testing.T) {
	deps := map[int]string{7: dependsPRAnswer(7, "OPEN", false, "main", dependsCreated, "Depends-On: #5"), 5: openDep(5, "")}
	for _, c := range []struct {
		name    string
		config  string
		set     func(f *fixture)
		answers []string
	}{
		{"the merge gate cannot be read", `{"facilitator":{"mode":"sometimes"}}` + "\n", nil, []string{ownArmed, ownArmed, ownDisarmed}},
		{"the merge gate does not arm", autoConfig, func(f *fixture) {
			f.forge.roles = map[string]string{"author-a": "!gh: HTTP 502: Bad Gateway"}
		}, []string{ownArmed, ownArmed, ownDisarmed}},
		{"the pull request conflicts", "", nil, []string{strings.ReplaceAll(ownArmed, `"MERGEABLE"`, `"CONFLICTING"`), strings.ReplaceAll(ownArmed, `"MERGEABLE"`, `"CONFLICTING"`), strings.ReplaceAll(ownDisarmed, `"MERGEABLE"`, `"CONFLICTING"`)}},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{}
			if c.config != "" {
				files[".abcd/config.json"] = c.config
			}
			f := newFixtureFiles(t, queueRuleset, files)
			f.forge.prs = f.prFor(f.head())
			if c.config != "" {
				f.forge.armings = []string{armingBy(f.head(), true, false, "alice")}
			}
			f.forge.depends = deps
			f.forge.answers = c.answers
			if c.set != nil {
				c.set(f)
			}
			o := f.options()
			o.Now = func() time.Time { return dependsAt }
			res, err := f.land(o)
			if err != nil {
				t.Fatal(err)
			}
			withdrewOnly(t, f)
			if s := step(t, res, "enqueue"); s.Status != StatusStopped || s.Note != withdrewWait {
				t.Fatalf("enqueue step %+v\n want stopped, saying %q", s, withdrewWait)
			}
		})
	}
}

// A read-back that finds the pull request in the merge queue takes it out
// through the dequeue and asks again; one the dequeue cannot take out refuses,
// saying it is queued and giving the step that dequeues, never the command
// that only turns auto-merge off.
func TestLandTakesThisAccountsPullRequestOutOfTheQueueOnTheReadBack(t *testing.T) {
	f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
	f.forge.views = nil
	f.forge.answers = []string{ownArmed, ownArmed, ownQueued, ownDisarmed}
	res, err := f.land(o)
	if err != nil {
		t.Fatal(err)
	}
	if f.forge.called(dequeue7...) != 1 || f.forge.called("pr", "merge", "7", "--disable-auto") != 1 || f.forge.called("pr", "merge", "7", "--auto") != 0 {
		t.Fatalf("forge calls %v: want one withdrawal, one dequeue of PR_7 and nothing armed", f.forge.calls)
	}
	both := "pull request #7 depends on #5, which has not merged, so land withdrew this account's earlier arming and took #7 out of the merge queue: run abcd land again after it merges; the wait is refused from 2026-11-11T08:00:00Z, 24 hours after #7 was opened"
	if s := step(t, res, "enqueue"); s.Status != StatusStopped || s.Note != both {
		t.Fatalf("enqueue step %+v\n want stopped, saying %q", s, both)
	}

	const still = "land's dependency check does not let pull request #7 queue; land withdrew this account's earlier arming, but after 3 tries the forge still reports #7 in the merge queue from this account, where it can merge before what it depends on"
	const fix = "; take #7 out of the merge queue on its page, then run abcd land again, which says what holds it"
	for _, c := range []struct {
		name       string
		answers    []string
		dequeueErr error
		want       string
	}{
		{"the dequeue fails", []string{ownArmed, ownArmed, ownQueued}, errors.New("fake forge: the dequeue failed"), still + ", the last try failing: fake forge: the dequeue failed" + fix},
		{"still queued after the dequeue", []string{ownArmed, ownArmed, ownQueued, ownQueued}, nil, still + fix},
		{"queued with no id", []string{ownArmed, ownArmed, strings.ReplaceAll(ownQueued, `"id":"PR_7",`, "")}, nil, "land's dependency check does not let pull request #7 queue; land withdrew this account's earlier arming, but the forge's answer for #7's state gives no id, so land cannot confirm that this account's arming and queue entry are off" + fix},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
			f.forge.views = nil
			f.forge.answers = c.answers
			f.forge.dequeueErr = c.dequeueErr
			_, err := f.land(o)
			var r *Refusal
			if !errors.As(err, &r) || r.Held || r.Error() != c.want {
				t.Fatalf("err = %v\n want %q", err, c.want)
			}
			if strings.Contains(r.Fix, "--disable-auto") {
				t.Fatalf("fix %q gives the command that does not dequeue", r.Fix)
			}
			if f.forge.called("pr", "merge", "7", "--auto") != 0 {
				t.Fatalf("forge calls %v: want nothing armed", f.forge.calls)
			}
		})
	}
}

// A read-back that shows an arming another account made since land read the
// state says so, and does not tell the author to withdraw this account's.
func TestLandSaysWhenTheReadBackShowsAnotherAccountsArming(t *testing.T) {
	f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
	f.forge.views = nil
	f.forge.answers = []string{ownArmed, ownArmed, otherArmed}
	_, err := f.land(o)
	want := "land's dependency check does not let pull request #7 queue; land withdrew this account's earlier arming, but the forge now reports #7 armed by another account (or one it does not attribute), which can merge #7 before what it depends on and which land does not withdraw; ask whoever armed it to withdraw it, or withdraw it yourself (gh pr merge 7 --disable-auto), then run abcd land again"
	var r *Refusal
	if !errors.As(err, &r) || r.Error() != want {
		t.Fatalf("err = %v\n want %q", err, want)
	}
	withdrewOnly(t, f)
}

// A field missing from a forge answer is an answer land cannot read whole: a
// body absent from the pull request's own read (an empty one is no line),
// and an autoMergeRequest absent from the read-back (null is off).
func TestLandRefusesAForgeAnswerMissingAField(t *testing.T) {
	f, o := dependsFixture(t, "", map[int]string{7: `{"data":{"repository":{"pullRequest":{"number":7,"state":"OPEN","isInMergeQueue":false,"baseRefName":"main","createdAt":"2026-11-10T08:00:00Z"}}}}`}, dependsAt)
	_, err := f.land(o)
	want := "the forge's answer for pull request #7 gives no body, so land cannot judge #7's dependencies, and nothing was armed; settle what the forge reports for #7 (gh pr view 7), then run abcd land again"
	var r *Refusal
	if !errors.As(err, &r) || r.Error() != want {
		t.Fatalf("err = %v\n want %q", err, want)
	}
	noArming(t, f)

	f, o = dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
	f.forge.views = nil
	f.forge.answers = []string{ownArmed, ownArmed, strings.ReplaceAll(ownDisarmed, `"autoMergeRequest":null,`, "")}
	_, err = f.land(o)
	want = "land's dependency check does not let pull request #7 queue; land withdrew this account's earlier arming, but the forge's answer for #7's state gives no autoMergeRequest, so land cannot confirm that this account's arming and queue entry are off; " + bothSteps
	if !errors.As(err, &r) || r.Error() != want {
		t.Fatalf("err = %v\n want %q", err, want)
	}
	withdrewOnly(t, f)
}

// A pull request the forge reports merged or closed since land read its
// state is refused for what happened, and nothing is withdrawn.
func TestLandWithdrawsNothingFromAPullRequestMergedOrClosedSinceItsState(t *testing.T) {
	for _, c := range []struct{ state, want string }{
		{"MERGED", "the forge reports pull request #7 merged since land read its state, so land judged none of its dependencies and armed or withdrew nothing; nothing is left to land for #7 (gh pr view 7)"},
		{"CLOSED", "the forge reports pull request #7 closed since land read its state, so land judged none of its dependencies and armed or withdrew nothing; reopen it (gh pr reopen 7) if it is still to merge, then run abcd land again"},
	} {
		t.Run(c.state, func(t *testing.T) {
			f, o := dependsFixture(t, "", map[int]string{7: dependsPRAnswer(7, c.state, false, "main", dependsCreated, "Depends-On: #5")}, dependsAt)
			f.forge.views = nil
			f.forge.answers = []string{ownArmed}
			_, err := f.land(o)
			var r *Refusal
			if !errors.As(err, &r) || r.Error() != c.want {
				t.Fatalf("err = %v\n want %q", err, c.want)
			}
			noArming(t, f)
		})
	}
}

// The withdrawal's own failures: the read-back's state query failing or
// carrying errors, and no forge client to withdraw with; and a check the forge
// could not be asked for takes this account's arming off all the same.
func TestLandRefusesWhenTheWithdrawalCannotBeConfirmed(t *testing.T) {
	rawWhy := "gh: \x1b[2Jboom " + strings.Repeat("y", 600)
	if w := forgeWhy(errors.New(rawWhy)); strings.Contains(w, "\x1b") || len(w) > maxForgeErrorText {
		t.Fatalf("forgeWhy cleans and cuts: %q", w)
	}
	const could = "land's dependency check does not let pull request #7 queue; land withdrew this account's earlier arming, but the forge could not be read again for #7's state ("
	fix := "), so land cannot confirm that this account's arming and queue entry are off; " + bothSteps
	for _, c := range []struct {
		name      string
		answers   []string
		disarmErr error
		disarms   int
		want      string
	}{
		{"the read-back fails", []string{ownArmed, ownArmed, "!gh: HTTP 502: Bad Gateway"}, nil, 1, could + "gh: HTTP 502: Bad Gateway" + fix},
		{"the read-back carries errors", []string{ownArmed, ownArmed, `{"data":null,"errors":[{"message":"boom"}]}`}, nil, 1, could + "the forge answered the query for pull request #7's state with errors: boom" + fix},
		// The read before the first act failing: nothing is done.
		{"the read before the first act fails", []string{ownArmed, "!gh: HTTP 502: Bad Gateway"}, nil, 0, "land's dependency check does not let pull request #7 queue, but the forge could not be read again for #7's state (gh: HTTP 502: Bad Gateway), so land cannot confirm that this account's arming and queue entry are off; " + bothSteps},
		// An act's own error returns nothing early: the next read decides,
		// and the last act's error is given with the refusal.
		// A forge reason with a control character and over the bound is
		// cleaned and cut (forgeWhy), on a read-back and on an act. The
		// read-back row is the one watched fail: before the withdrawal's
		// read put its reason through forgeWhy, it came back raw. The
		// disarm row is coverage of what already held.
		{"the read-back fails with a long reason", []string{ownArmed, ownArmed, "!" + rawWhy}, nil, 1, could + forgeWhy(errors.New(rawWhy)) + fix},
		// A reason land composed from a forge answer with errors: the forge's
		// text is cut once, where land reads it (forgeErrorText), with the cut
		// marked, and the composed reason is not cut a second time.
		{"the read-back's composed reason is cut once", []string{ownArmed, ownArmed, `{"data":null,"errors":[{"message":"` + strings.Repeat("y", 600) + `"}]}`}, nil, 1, could + answeredWith + strings.Repeat("y", maxForgeErrorText-len(" [cut]")) + " [cut]" + fix},
		{"the disarm fails with a long reason", []string{ownArmed}, errors.New(rawWhy), 3, "land's dependency check does not let pull request #7 queue, but after 3 tries the forge still reports #7 armed by this account, which can merge it before what it depends on, the last try failing: " + forgeWhy(errors.New(rawWhy)) + "; withdraw it yourself (gh pr merge 7 --disable-auto), then run abcd land again, which says what holds it"},
		{"the disarm finds no forge client", []string{ownArmed}, ErrNoForgeClient, 3, "land's dependency check does not let pull request #7 queue, but after 3 tries the forge still reports #7 armed by this account, which can merge it before what it depends on, the last try failing: the forge client `gh` is not installed; withdraw it yourself (gh pr merge 7 --disable-auto), then run abcd land again, which says what holds it"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
			f.forge.views = nil
			f.forge.answers = c.answers
			f.forge.disarmErr = c.disarmErr
			_, err := f.land(o)
			var r *Refusal
			if !errors.As(err, &r) || r.Held || r.Error() != c.want {
				t.Fatalf("err = %v\n want %q", err, c.want)
			}
			if strings.Contains(r.Error(), "\x1b") || strings.Contains(r.Error(), strings.Repeat("y", 600)) {
				t.Fatalf("the refusal carries the forge's raw reason: %q", r.Error())
			}
			if f.forge.called("pr", "merge", "7", "--auto") != 0 || f.forge.called("pr", "merge", "7", "--disable-auto") != c.disarms {
				t.Fatalf("forge calls %v: want %d withdrawals and nothing armed", f.forge.calls, c.disarms)
			}
		})
	}

	t.Run("the forge cannot be asked for the dependencies", func(t *testing.T) {
		f, o := dependsFixture(t, "Depends-On: #5", nil, dependsAt)
		f.forge.views = nil
		f.forge.answers = []string{ownArmed, ownArmed, ownDisarmed}
		f.forge.dependsErr = errors.New("gh: the network is down")
		_, err := f.land(o)
		want := "the forge could not be asked for pull request #7, so land cannot judge #7's dependencies, and land withdrew this account's earlier arming: gh: the network is down; settle what the forge reports for #7 (gh pr view 7), then run abcd land again"
		var r *Refusal
		if !errors.As(err, &r) || r.Error() != want {
			t.Fatalf("err = %v\n want %q", err, want)
		}
		withdrewOnly(t, f)
	})
}

// answeredWith is the reason land composes for #7's state read answered with
// errors, before the forge's text.
const answeredWith = "the forge answered the query for pull request #7's state with errors: "

// TestForgeWhyCutsAtACharacter: forgeWhy's bound drops a character that
// crosses it whole, so the text it gives is valid UTF-8, and a text it cuts
// ends with a cut marker inside the bound; a text at the bound is not cut.
func TestForgeWhyCutsAtACharacter(t *testing.T) {
	t.Parallel()
	const mark = " [cut]"
	head := strings.Repeat("a", maxForgeErrorText-len(mark)-1)
	for _, c := range []string{"\u00e9", "\u20ac", "\U0001f517"} {
		w := forgeWhy(errors.New(head + c + strings.Repeat("t", 16)))
		if w != head+mark || !utf8.ValidString(w) || len(w) > maxForgeErrorText {
			t.Fatalf("forgeWhy cut %q: %d bytes ending %q, want the %d bytes before it and the marker", c, len(w), w[len(w)-8:], len(head))
		}
	}
	if w := forgeWhy(errors.New(strings.Repeat("b", maxForgeErrorText) + "\u00e9")); w != strings.Repeat("b", maxForgeErrorText-len(mark))+mark {
		t.Fatalf("forgeWhy past the bound: %d bytes ending %q", len(w), w[len(w)-8:])
	}
	if at := strings.Repeat("c", maxForgeErrorText); forgeWhy(errors.New(at)) != at {
		t.Fatal("forgeWhy cut a text at the bound")
	}
}

// bothSteps is the hand steps where land cannot say whether #7 is armed or
// queued.
const bothSteps = "check #7 (gh pr view 7): withdraw an arming by this account (gh pr merge 7 --disable-auto) and take a queue entry by this account out of the merge queue on its page, then run abcd land again, which says what holds it"

// modelFixture is dependsFixture waiting on #5, its state read from m.
func modelFixture(t *testing.T, m *forgeModel) (*fixture, Options) {
	t.Helper()
	f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
	f.forge.views = nil
	f.forge.model = m
	return f, o
}

// withdrawalCalls fails the test unless the landing withdrew #7's auto-merge
// disarms times and dequeued it dequeues times, and armed nothing.
func withdrawalCalls(t *testing.T, f *fixture, disarms, dequeues int) {
	t.Helper()
	if f.forge.called("pr", "merge", "7", "--disable-auto") != disarms || f.forge.called(dequeue7...) != dequeues || f.forge.called("pr", "merge", "7", "--auto") != 0 {
		t.Fatalf("forge calls %v: want %d withdrawals, %d dequeues and nothing armed", f.forge.calls, disarms, dequeues)
	}
}

// The withdrawal acts on what each read shows: a disarm the forge refuses
// because it queued the pull request meanwhile is followed by the read that
// shows it queued by this account, and the dequeue; one queued and armed by
// this account comes out of the queue and off auto-merge; a queue entry the
// forge shows with its flag false counts as queued. The note says what was
// done.
func TestLandWithdrawsWhatTheNextReadShows(t *testing.T) {
	waitSaying := func(did string) string {
		return "pull request #7 depends on #5, which has not merged, so " + did + ": run abcd land again after it merges; the wait is refused from 2026-11-11T08:00:00Z, 24 hours after #7 was opened"
	}
	t.Run("the disarm fails and the read shows it queued", func(t *testing.T) {
		// Model guess, both: the disarm of a queued pull request fails, and
		// the queue entry made from this account's arming names this account.
		// The second read, before the first act, still shows it armed.
		f, o := modelFixture(t, &forgeModel{armedBy: "alice", rule: true, queueAfter: 2, queuer: "alice"})
		res, err := f.land(o)
		if err != nil {
			t.Fatal(err)
		}
		withdrawalCalls(t, f, 1, 1)
		if s, want := step(t, res, "enqueue"), waitSaying("land took #7 out of the merge queue"); s.Status != StatusStopped || s.Note != want {
			t.Fatalf("enqueue step %+v\n want stopped, saying %q", s, want)
		}
	})
	t.Run("queued and armed by this account", func(t *testing.T) {
		// Model guess: the queue entry made from this account's arming names
		// this account.
		f, o := modelFixture(t, &forgeModel{armedBy: "alice", queueAfter: 2, queuer: "alice", failDisarms: 1})
		res, err := f.land(o)
		if err != nil {
			t.Fatal(err)
		}
		withdrawalCalls(t, f, 2, 1)
		if s, want := step(t, res, "enqueue"), waitSaying("land withdrew this account's earlier arming and took #7 out of the merge queue"); s.Status != StatusStopped || s.Note != want {
			t.Fatalf("enqueue step %+v\n want stopped, saying %q", s, want)
		}
	})
	t.Run("a queue entry with the flag false", func(t *testing.T) {
		// Model guess: a queue entry the forge shows with its flag false.
		f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
		f.forge.views = nil
		entry := strings.ReplaceAll(strings.ReplaceAll(ownDisarmed, `"mergeQueueEntry":null`, `"mergeQueueEntry":{"enqueuer":{"login":"alice"}}`), `{"state"`, `{"id":"PR_7","state"`)
		f.forge.answers = []string{ownArmed, ownArmed, entry, ownDisarmed}
		res, err := f.land(o)
		if err != nil {
			t.Fatal(err)
		}
		withdrawalCalls(t, f, 1, 1)
		if s, want := step(t, res, "enqueue"), waitSaying("land withdrew this account's earlier arming and took #7 out of the merge queue"); s.Status != StatusStopped || s.Note != want {
			t.Fatalf("enqueue step %+v\n want stopped, saying %q", s, want)
		}
	})
}

// A queue entry another account made, or one the forge does not attribute,
// is left in the queue and refused, naming who the forge says queued it.
func TestLandLeavesAnotherAccountsQueueEntry(t *testing.T) {
	for _, c := range []struct{ name, queuer, who string }{
		{"bob", "bob", "another account (bob)"},
		{"unnamed", "?", "an account the forge does not name"},
		// A login outside the forge's login alphabet, or longer than the
		// forge allows, is not shown.
		{"a long login with control characters", `bob\u001b[2J\r` + strings.Repeat("x", 60), "an account the forge names in a form land does not show"},
		{"a login too long", strings.Repeat("b", 40), "an account the forge names in a form land does not show"},
		// Short, so the length bound alone does not refuse them: the
		// alphabet check does. Coverage of what already held.
		{"a short login with a space", "bob smith", "an account the forge names in a form land does not show"},
		{"a short login with a control character", `bob\u0007`, "an account the forge names in a form land does not show"},
	} {
		t.Run(c.name, func(t *testing.T) {
			// With rule on, entering the queue clears the arming (recorded):
			// the read before the first act shows another account's entry
			// alone, so nothing is acted on.
			f, o := modelFixture(t, &forgeModel{armedBy: "alice", rule: true, queueAfter: 1, queuer: c.queuer})
			_, err := f.land(o)
			want := "land's dependency check does not let pull request #7 queue, but the forge reports #7 in the merge queue, queued by " + c.who + ", while land has not found what it depends on merged; land does not take out a queue entry it did not make; ask whoever queued it to take it out of the merge queue, or take it out yourself on its page, then run abcd land again, which says what holds it"
			var r *Refusal
			if !errors.As(err, &r) || r.Error() != want {
				t.Fatalf("err = %v\n want %q", err, want)
			}
			withdrawalCalls(t, f, 0, 0)
		})
	}
}

// This account's arming beside another account's queue entry is turned off,
// and the entry is left and refused, the refusal saying what land did.
func TestLandTurnsOffThisAccountsArmingBesideAnotherAccountsQueueEntry(t *testing.T) {
	// Model guess: with rule off, this account's arming stands beside the
	// queue entry another account made.
	f, o := modelFixture(t, &forgeModel{armedBy: "alice", queueAfter: 1, queuer: "bob"})
	_, err := f.land(o)
	want := "land's dependency check does not let pull request #7 queue; land withdrew this account's earlier arming, but the forge reports #7 in the merge queue, queued by another account (bob), while land has not found what it depends on merged; land does not take out a queue entry it did not make; ask whoever queued it to take it out of the merge queue, or take it out yourself on its page, then run abcd land again, which says what holds it"
	var r *Refusal
	if !errors.As(err, &r) || r.Error() != want {
		t.Fatalf("err = %v\n want %q", err, want)
	}
	withdrawalCalls(t, f, 1, 0)
}

// A state with no viewer login, of a pull request armed and not queued, is
// refused before the check: it is armed, and land cannot say by whom.
func TestLandRefusesAnArmingItCannotAttributeForNoViewer(t *testing.T) {
	f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
	f.forge.views = nil
	f.forge.answers = []string{strings.ReplaceAll(ownArmed, `"viewer":{"login":"alice"},`, "")}
	_, err := f.land(o)
	want := "the forge's answer for pull request #7's state gives no viewer login, so land cannot say by whom #7 is armed, or judge its dependencies: land arms nothing, and the arming is left as it is; check who armed #7 (gh pr view 7): withdraw it if this account made it (gh pr merge 7 --disable-auto), then run abcd land again, which says what holds it"
	var r *Refusal
	if !errors.As(err, &r) || r.Error() != want {
		t.Fatalf("err = %v\n want %q", err, want)
	}
	if got := f.forge.dependsReads(); len(got) != 0 {
		t.Fatalf("dependency reads %v, want none", got)
	}
	noArming(t, f)
}

// The arming changing hands between the state land read and the withdrawal
// (the dependency check's reads lie between): the read before the first act
// shows another account's arming, and nothing of it is taken off.
func TestLandReadsTheStateAgainBeforeItsFirstAct(t *testing.T) {
	f, o := modelFixture(t, &forgeModel{armedBy: "alice", handAfter: 1, handTo: "bob"})
	_, err := f.land(o)
	want := "land's dependency check does not let pull request #7 queue, but the forge now reports #7 armed by another account (or one it does not attribute), which can merge #7 before what it depends on and which land does not withdraw; ask whoever armed it to withdraw it, or withdraw it yourself (gh pr merge 7 --disable-auto), then run abcd land again"
	var r *Refusal
	if !errors.As(err, &r) || r.Error() != want {
		t.Fatalf("err = %v\n want %q", err, want)
	}
	withdrawalCalls(t, f, 0, 0)
}

// Three tries that leave this account's arming or queue entry in place
// refuse with the hand step for the state last read: the queue page for a
// queued pull request, never the command that only turns auto-merge off.
func TestLandRefusesAfterThreeTries(t *testing.T) {
	t.Run("still armed", func(t *testing.T) {
		f, o := modelFixture(t, &forgeModel{armedBy: "alice", stuck: true})
		_, err := f.land(o)
		want := "land's dependency check does not let pull request #7 queue, but after 3 tries the forge still reports #7 armed by this account, which can merge it before what it depends on; withdraw it yourself (gh pr merge 7 --disable-auto), then run abcd land again, which says what holds it"
		var r *Refusal
		if !errors.As(err, &r) || r.Error() != want {
			t.Fatalf("err = %v\n want %q", err, want)
		}
		withdrawalCalls(t, f, 3, 0)
	})
	t.Run("still queued", func(t *testing.T) {
		// Model guess, both: the disarm of a queued pull request fails, and
		// the queue entry made from this account's arming names this account.
		f, o := modelFixture(t, &forgeModel{armedBy: "alice", rule: true, queueAfter: 2, queuer: "alice", stuck: true})
		_, err := f.land(o)
		want := "land's dependency check does not let pull request #7 queue, but after 3 tries the forge still reports #7 in the merge queue from this account, where it can merge before what it depends on; take #7 out of the merge queue on its page, then run abcd land again, which says what holds it"
		var r *Refusal
		if !errors.As(err, &r) || r.Error() != want {
			t.Fatalf("err = %v\n want %q", err, want)
		}
		withdrawalCalls(t, f, 1, 2)
	})
	t.Run("still queued and armed", func(t *testing.T) {
		// Model guess: the queue entry made from this account's arming names
		// this account; with rule off the arming stands beside it.
		f, o := modelFixture(t, &forgeModel{armedBy: "alice", queueAfter: 1, queuer: "alice", stuck: true})
		_, err := f.land(o)
		want := "land's dependency check does not let pull request #7 queue, but after 3 tries the forge still reports #7 in the merge queue from this account and armed by this account, where it can merge before what it depends on; take #7 out of the merge queue on its page and withdraw the arming (gh pr merge 7 --disable-auto), then run abcd land again, which says what holds it"
		var r *Refusal
		if !errors.As(err, &r) || r.Error() != want {
			t.Fatalf("err = %v\n want %q", err, want)
		}
		withdrawalCalls(t, f, 3, 3)
	})
	t.Run("still armed beside another account's queue entry", func(t *testing.T) {
		// Model guess: with rule off, this account's arming stands beside
		// the queue entry another account made, and here neither moves.
		f, o := modelFixture(t, &forgeModel{armedBy: "alice", queueAfter: 1, queuer: "bob", stuck: true})
		_, err := f.land(o)
		want := "land's dependency check does not let pull request #7 queue, but after 3 tries the forge still reports #7 armed by this account, which can merge it before what it depends on, beside a queue entry by another account (bob), which land does not take out; withdraw the arming (gh pr merge 7 --disable-auto), and ask whoever queued it to take it out of the merge queue, or take it out yourself on its page, then run abcd land again, which says what holds it"
		var r *Refusal
		if !errors.As(err, &r) || r.Error() != want {
			t.Fatalf("err = %v\n want %q", err, want)
		}
		withdrawalCalls(t, f, 3, 0)
	})
	// The queue entry beside this account's arming by an enqueuer the forge
	// does not name, and by one in a form land does not show (shownLogin).
	// Coverage: watched fail with the login put in raw on this branch.
	for _, c := range []struct{ name, queuer, shown string }{
		{"still armed beside a queue entry the forge does not attribute", "?", "an account the forge does not name"},
		{"still armed beside a queue entry by a malformed login", "bad login", "an account the forge names in a form land does not show"},
	} {
		t.Run(c.name, func(t *testing.T) {
			// Model guess: with rule off, this account's arming stands beside
			// the queue entry, and here neither moves.
			f, o := modelFixture(t, &forgeModel{armedBy: "alice", queueAfter: 1, queuer: c.queuer, stuck: true})
			_, err := f.land(o)
			want := "land's dependency check does not let pull request #7 queue, but after 3 tries the forge still reports #7 armed by this account, which can merge it before what it depends on, beside a queue entry by " + c.shown + ", which land does not take out; withdraw the arming (gh pr merge 7 --disable-auto), and ask whoever queued it to take it out of the merge queue, or take it out yourself on its page, then run abcd land again, which says what holds it"
			var r *Refusal
			if !errors.As(err, &r) || r.Error() != want {
				t.Fatalf("err = %v\n want %q", err, want)
			}
			withdrawalCalls(t, f, 3, 0)
		})
	}
	t.Run("both acts failing", func(t *testing.T) {
		// Model guess: the queue entry made from this account's arming names
		// this account; with rule off the arming stands beside it.
		f, o := modelFixture(t, &forgeModel{armedBy: "alice", queueAfter: 1, queuer: "alice", failDisarms: 3})
		f.forge.dequeueErr = errors.New("fake forge: the dequeue failed")
		_, err := f.land(o)
		want := "land's dependency check does not let pull request #7 queue, but after 3 tries the forge still reports #7 in the merge queue from this account and armed by this account, where it can merge before what it depends on, the last try failing: fake forge: the dequeue failed (taking it out of the merge queue), and fake forge: the disarm failed (withdrawing the arming); take #7 out of the merge queue on its page and withdraw the arming (gh pr merge 7 --disable-auto), then run abcd land again, which says what holds it"
		var r *Refusal
		if !errors.As(err, &r) || r.Error() != want {
			t.Fatalf("err = %v\n want %q", err, want)
		}
	})
}

// A refusal land composed that a read inside the withdrawal returns is shown
// cleaned of control characters, as a forge reason is.
func TestWithdrawOwnCleansARefusalFromTheRead(t *testing.T) {
	o := Options{Forge: func(string, ...string) (string, error) { return "", nil }}
	_, err := withdrawOwn(o, t.TempDir(), "7", prState{}, func() (prState, error) {
		return prState{}, refuse("the state \x1b[2Jdoes not parse", "")
	})
	var r *Refusal
	if !errors.As(err, &r) || strings.Contains(r.Reason, "\x1b") || !strings.Contains(r.Reason, "does not parse") {
		t.Fatalf("err = %v\n want the read's reason, cleaned", err)
	}
}

// A read that fails after the dequeue refuses, saying what land did and
// that it cannot confirm the rest, with the queue page as the step.
func TestLandRefusesWhenTheReadAfterTheDequeueFails(t *testing.T) {
	// Model guess, both: the disarm of a queued pull request fails, and the
	// queue entry made from this account's arming names this account.
	f, o := modelFixture(t, &forgeModel{armedBy: "alice", rule: true, queueAfter: 2, queuer: "alice", failReadAt: 4})
	_, err := f.land(o)
	want := "land's dependency check does not let pull request #7 queue; land took #7 out of the merge queue, but the forge could not be read again for #7's state (fake forge: the state read failed), so land cannot confirm that this account's arming and queue entry are off; take #7 out of the merge queue on its page, then run abcd land again, which says what holds it"
	var r *Refusal
	if !errors.As(err, &r) || r.Error() != want {
		t.Fatalf("err = %v\n want %q", err, want)
	}
	withdrawalCalls(t, f, 1, 1)
}

// An isInMergeQueue or autoMergeRequest absent from the state land reads
// before the check, or from a read after a withdrawal, and an
// isInMergeQueue absent from the check's own read of the pull request, are
// answers land cannot read whole.
func TestLandRefusesAStateMissingAQueueField(t *testing.T) {
	both := bothSteps
	for _, field := range []string{`"isInMergeQueue":false,`, `"autoMergeRequest":{"mergeMethod":"MERGE","enabledAt":"2026-11-10T08:30:00Z","enabledBy":{"login":"alice"}},`} {
		name := strings.Split(field, `"`)[1]
		t.Run(name+" in the first read", func(t *testing.T) {
			f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
			f.forge.views = nil
			f.forge.answers = []string{strings.ReplaceAll(ownArmed, field, "")}
			_, err := f.land(o)
			want := "the forge's answer for pull request #7's state gives no " + name + ", so land cannot confirm whether it is armed or queued, or judge its dependencies: land arms nothing, and any arming already in place is left as it is; " + both
			var r *Refusal
			if !errors.As(err, &r) || r.Error() != want {
				t.Fatalf("err = %v\n want %q", err, want)
			}
			if got := f.forge.dependsReads(); len(got) != 0 {
				t.Fatalf("dependency reads %v, want none", got)
			}
			noArming(t, f)
		})
	}
	t.Run("isInMergeQueue in the read after the withdrawal", func(t *testing.T) {
		f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
		f.forge.views = nil
		f.forge.answers = []string{ownArmed, ownArmed, strings.ReplaceAll(ownDisarmed, `"isInMergeQueue":false,`, "")}
		_, err := f.land(o)
		want := "land's dependency check does not let pull request #7 queue; land withdrew this account's earlier arming, but the forge's answer for #7's state gives no isInMergeQueue, so land cannot confirm that this account's arming and queue entry are off; " + both
		var r *Refusal
		if !errors.As(err, &r) || r.Error() != want {
			t.Fatalf("err = %v\n want %q", err, want)
		}
		withdrewOnly(t, f)
	})
	t.Run("isInMergeQueue in the pull request's own read", func(t *testing.T) {
		f, o := dependsFixture(t, "", map[int]string{7: `{"data":{"repository":{"pullRequest":{"number":7,"state":"OPEN","baseRefName":"main","createdAt":"2026-11-10T08:00:00Z","body":"Depends-On: #5"}}}}`}, dependsAt)
		_, err := f.land(o)
		want := "the forge's answer for pull request #7 gives no isInMergeQueue, so land cannot judge #7's dependencies, and nothing was armed; settle what the forge reports for #7 (gh pr view 7), then run abcd land again"
		var r *Refusal
		if !errors.As(err, &r) || r.Error() != want {
			t.Fatalf("err = %v\n want %q", err, want)
		}
		noArming(t, f)
	})
}

// A dependency still open whose answer has no body is an answer land cannot
// read whole: its own Depends-On lines cannot be read.
func TestLandRefusesADependencyWithNoBody(t *testing.T) {
	f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: `{"data":{"repository":{"pullRequest":{"number":5,"state":"OPEN","isInMergeQueue":false,"baseRefName":"main","createdAt":"2026-11-09T08:00:00Z"}}}}`}, dependsAt)
	_, err := f.land(o)
	want := "the forge's answer for pull request #5 gives no body, so land cannot judge #7's dependencies, and nothing was armed; settle what the forge reports for #5 (gh pr view 5), then run abcd land again"
	var r *Refusal
	if !errors.As(err, &r) || r.Error() != want {
		t.Fatalf("err = %v\n want %q", err, want)
	}
	noArming(t, f)
}

// Where the push step left an arming at the gated head and the state read
// fails, the early return keeps its meaning: the arming is left as it is,
// said plainly with its dependencies unread, and nothing is refused for it.
// A long reason with a control character from that read is said cleaned and
// bounded (forgeWhy).
func TestLandLeavesTheArmingAtTheHeadWhenItsStateCannotBeRead(t *testing.T) {
	const badGateway = "gh: HTTP 502: Bad Gateway"
	rawWhy := "gh: \x1b[2Jboom " + strings.Repeat("y", 600)
	for _, c := range []struct {
		name   string
		config string
		set    func(f *fixture)
		why    string
	}{
		{"the merge gate cannot be read", `{"facilitator":{"mode":"sometimes"}}` + "\n", nil, badGateway},
		{"the merge gate does not arm", autoConfig, func(f *fixture) {
			f.forge.roles = map[string]string{"author-a": "!gh: HTTP 502: Bad Gateway"}
		}, badGateway},
		{"the merge gate cannot be read, a long reason with a control character", `{"facilitator":{"mode":"sometimes"}}` + "\n", nil, rawWhy},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixtureFiles(t, queueRuleset, map[string]string{".abcd/config.json": c.config})
			f.forge.prs = f.prFor(f.head())
			f.forge.armings = []string{armingBy(f.head(), true, false, "alice")}
			f.forge.answers = []string{"!" + c.why}
			if c.set != nil {
				c.set(f)
			}
			o := f.options()
			o.Now = func() time.Time { return dependsAt }
			res, err := f.land(o)
			left := "the arming already at " + short(f.head()) + " is left as it is, its dependencies unread, since " + forgeWhy(errors.New(c.why))
			var said string
			var r *Refusal
			switch {
			case errors.As(err, &r):
				if said = r.Reason; !strings.Contains(r.Reason, ", and "+left) {
					t.Fatalf("refusal %q\n want it to say %q", r.Reason, left)
				}
			case err != nil:
				t.Fatal(err)
			default:
				s := step(t, res, "enqueue")
				if said = s.Note; s.Status != StatusLeft || !strings.HasSuffix(s.Note, "; "+left) {
					t.Fatalf("enqueue step %+v\n want left, saying %q", s, left)
				}
			}
			if strings.Contains(said, "\x1b") || strings.Contains(said, strings.Repeat("y", 600)) {
				t.Fatalf("the read's raw reason is said: %q", said)
			}
			if got := f.forge.dependsReads(); len(got) != 0 {
				t.Fatalf("dependency reads %v, want none", got)
			}
			noArming(t, f)
		})
	}
}

// The conflict refusal says land arms nothing and leaves any arming in place,
// this account's at another head than the gated one included.
func TestLandSaysAConflictLeavesAnArmingAtAnotherHead(t *testing.T) {
	f, o := dependsFixture(t, "Depends-On: #5", map[int]string{5: openDep(5, "")}, dependsAt)
	f.forge.views = nil
	f.forge.answer = strings.ReplaceAll(strings.ReplaceAll(ownArmed, `"MERGEABLE"`, `"CONFLICTING"`), "@HEAD@", strings.Repeat("b", 40))
	_, err := f.land(o)
	want := "pull request #7 conflicts with main, and a conflicting pull request never enters the queue, so land arms nothing, and any arming already in place is left as it is; merge main into feat/x and settle the conflict, then run abcd land again"
	var r *Refusal
	if !errors.As(err, &r) || r.Error() != want {
		t.Fatalf("err = %v\n want %q", err, want)
	}
	noArming(t, f)
}
