package cli

import (
	"fmt"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labStatus is the status lab's view: no announcement, no release being cut,
// 205 reservations all spent (146 released by a tombstone, 45 by the default
// branch, 14 expired), the scheduled CI's state unknown and three status
// branches not read yet.
func labStatus() statusOutput {
	age := int64(0)
	out := statusOutput{UnreadNames: new(int), BranchesNotRead: 3,
		ScheduledDoubt: &scheduledDoubtRow{Kind: claim.ScheduledUnknown, Text: "the state of scheduled ci.yml is unknown"}}
	out.StatusView = statusView{Origin: true, AgeSeconds: &age}
	out.View = reservationView{Origin: true, AgeSeconds: &age}
	for i := range 205 {
		state := claim.StateReleased
		if i >= 191 {
			state = claim.StateExpired
		}
		out.Reservations = append(out.Reservations, reservationRow{Record: fmt.Sprintf("iss-%d", i), State: state})
	}
	return out
}

// TestStatusSummaryIsTheChosenLayout: the status of the lab is its warnings
// and one fact a line, the count first, the listing's command under the last.
func TestStatusSummaryIsTheChosenLayout(t *testing.T) {
	want := []string{
		"",
		"  abcd status",
		"",
		"  ! CI state unknown",
		"  ! Announcements unread",
		"    abcd status",
		"",
		"  0 announcements",
		"  0 releases being cut",
		"  0 reservations held",
		"  205 reservations spent",
		"  abcd status --list",
	}
	for _, width := range []int{52, 40} {
		sameLines(t, fmt.Sprintf("the status at %d columns", width), summary.Render(statusSummary(labStatus()), summary.Frame{Width: width, Mode: term.Mono}), want)
	}
	colour := strings.Join(summary.Render(statusSummary(labStatus()), summary.Frame{Width: 52, Mode: term.Ansi16}), "\n")
	for _, want := range []string{"  " + term.Ansi16.Paint(term.RoleCount, "205") + " reservations spent",
		"  " + term.Ansi16.Paint(term.RoleCommand, "abcd status --list")} {
		if !strings.Contains(colour, want) {
			t.Errorf("the status in colour lacks %q:\n%s", want, colour)
		}
	}

	held := labStatus()
	held.ScheduledDoubt, held.BranchesNotRead = nil, 0
	held.Reservations[0].State = claim.StateLive
	held.ReleaseHolds = []holdRow{{Release: "rel-v0.19.0"}}
	held.Doubtful = []doubtRow{{Branch: "abcd-status/x"}}
	got := summary.Render(statusSummary(held), summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "a status with a hold and a doubt", got[3:], []string{
		"  0 announcements",
		"  1 release being cut",
		"  1 reservation held",
		"  204 reservations spent",
		"  1 doubtful status branch",
		"  abcd status --list",
	})

	none := summary.Render(statusSummary(statusOutput{}), summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "no origin", none, []string{"", "  abcd status", "", "  ! No remote named origin", ""})
}
