package loop

// judge_said_test.go holds what a drive says of each judge it starts
// (iss-2612071601127378): the issue as the judge starts, and its answer as it
// returns, so a run of judges reads as progress.

import (
	"context"
	"regexp"
	"strings"
	"testing"
)

// TestEachJudgeNamesItsIssueAndItsAnswer: through a real drive, every judge's start
// names the issue it judges, and one line after it says what the judge answered for
// that same issue.
func TestEachJudgeNamesItsIssueAndItsAnswer(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	o.MaxLanes = 1
	var lines []string
	say := o.Say
	o.Say = func(s string) {
		say(s)
		lines = append(lines, s)
	}
	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	start := regexp.MustCompile(`^judging (iss-[0-9]+)$`)
	judges := 0
	for i, l := range lines {
		m := start.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		judges++
		answered := 0
		for _, after := range lines[i+1:] {
			if start.MatchString(after) {
				break
			}
			if strings.HasPrefix(after, m[1]+" judged: ") || strings.HasPrefix(after, m[1]+": the judge gave no answer") {
				answered++
			}
		}
		if answered != 1 {
			t.Fatalf("the judge over %s has %d answer lines before the next judge:\n%s", m[1], answered, strings.Join(lines, "\n"))
		}
	}
	if judges == 0 {
		t.Fatalf("no judge names its issue as it starts:\n%s", strings.Join(lines, "\n"))
	}
	if strings.Contains(strings.Join(lines, "\n"), "starting the "+RoleDrainJudge) {
		t.Fatalf("a judge still starts unnamed:\n%s", strings.Join(lines, "\n"))
	}
}
