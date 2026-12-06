package cli

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/peers"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labPeers is the peers lab's report: 89 live peers, 115 skipped as merged,
// no live reservation, and 25 records differing, one issue carried by eight
// peers.
func labPeers() peersOutput {
	out := peersOutput{Live: 89, IDs: 25}
	out.View.Origin = true
	for range 115 {
		out.Skipped = append(out.Skipped, peers.Skipped{Reason: peers.SkipMerged})
	}
	for range 205 {
		out.Reservations = append(out.Reservations, reservationRow{State: claim.StateReleased})
	}
	row := func(id string, k peers.Kind) peers.Row {
		return peers.Row{ID: id, Kind: k, Title: "the title of " + id}
	}
	for p := range 89 {
		var rows []peers.Row
		if p < 8 {
			rows = append(rows, row("iss-2612021733306690", peers.KindOpenThere))
		}
		if p == 8 {
			for i := range 19 {
				rows = append(rows, row(fmt.Sprintf("iss-26120000000000%02d", i), peers.KindOpenThere))
			}
			for i := range 4 {
				rows = append(rows, row(fmt.Sprintf("iss-26110000000000%02d", i), peers.KindTerminalThere))
			}
			rows = append(rows, row("itd-2612000000000001", peers.KindDraftThere))
		}
		out.Peers = append(out.Peers, peers.Peer{Branch: fmt.Sprintf("b%d", p), Rows: rows})
	}
	return out
}

// TestPeersSummaryIsTheChosenLayout: the peers lab is its counts, the
// reservations held with `abcd peers --list` under them (which lists them), and
// the records that differ, each counted once.
func TestPeersSummaryIsTheChosenLayout(t *testing.T) {
	want := []string{
		"",
		"  abcd peers",
		"",
		"  89 peers",
		"  115 merged, skipped",
		"  0 reservations held",
		"  abcd peers --list",
		"",
		"    Records differ  25",
		"     ├─ Open there, not here       20",
		"     │  abcd peers --show open",
		"     ├─ Closed there, open here     4",
		"     │  abcd peers --show closed",
		"     └─ Drafted there, not here     1",
		"        abcd peers --show drafted",
		"",
		"  Run abcd peers --show open",
	}
	for _, width := range []int{52, 40} {
		sameLines(t, fmt.Sprintf("the peers at %d columns", width), summary.Render(peersSummary(labPeers()), summary.Frame{Width: width, Mode: term.Mono}), want)
	}
	colour := strings.Join(summary.Render(peersSummary(labPeers()), summary.Frame{Width: 52, Mode: term.Ansi16}), "\n")
	if !strings.Contains(colour, "  "+term.Ansi16.Paint(term.RoleCommand, "abcd peers --list")) ||
		!strings.Contains(colour, term.Ansi16.Paint(term.RoleRun, "abcd peers --show open")) {
		t.Errorf("the peers in colour:\n%s", colour)
	}
}

// TestPeersShowListsEachRecordOnce: --show lists one kind's records once
// each, however many peers carry them, the id whole and the title cut at a
// word to 52 columns.
func TestPeersShowListsEachRecordOnce(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "120")
	out := labPeers()
	out.Peers[0].Rows[0].Title = "No verb mints a further spec for an intent that is already planned"
	var b bytes.Buffer
	renderPeersShow(&b, out, peersShowOpen)
	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	if len(lines) != 3+20 || lines[1] != "  abcd peers open" {
		t.Fatalf("--show open lists %d lines, want the title block and 20 records:\n%s", len(lines), b.String())
	}
	if lines[3] != "  iss-2612021733306690  No verb mints a further…" {
		t.Errorf("the first record's row is %q", lines[3])
	}
	if w := widest(lines); w > 52 {
		t.Errorf("a --show row is %d columns wide", w)
	}
}

// TestPeersShowRefusals: --show beside --list or --json, and a word it does
// not take, refuse (exit 2), never repeating the value given.
func TestPeersShowRefusals(t *testing.T) {
	for _, args := range [][]string{
		{"peers", "--show", "open", "--list"},
		{"peers", "--show", "open", "--json"},
		{"peers", "--show", "bogus-kind"},
	} {
		var stdout, stderr bytes.Buffer
		code := Run(args, &stdout, &stderr)
		msg := stdout.String() + stderr.String()
		if code != 2 || !strings.Contains(msg, "nothing read") || strings.Contains(msg, "bogus-kind") {
			t.Errorf("%v exited %d, want 2 saying nothing was read:\n%s", args, code, msg)
		}
	}
}

// TestPeersAndStatusDrawTheSummary is the front door: bare, peers and status
// print their summaries (peers counting the reservations held, never listing
// them), and --list lists them: peers --list with each one's holder,
// footprint and expiry, as status --list does.
func TestPeersAndStatusDrawTheSummary(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	w := newReserveWorld(t)
	octo := w.clone(t, "octo", octoMail)
	if code, _, stderr := reserveRun(t, octo, "reserve", "iss-5", "--footprint", "a.go"); code != 0 {
		t.Fatalf("reserve: exit %d, %s", code, stderr)
	}
	pat := w.clone(t, "pat", "5+pat@users.noreply.github.com")

	code, text, stderr := reserveRun(t, pat, "peers")
	if code != 0 || !strings.HasPrefix(text, "\n  abcd peers\n\n") || !strings.Contains(text, "\n  1 reservation held\n  abcd peers --list\n") {
		t.Fatalf("peers: exit %d\n%s%s", code, text, stderr)
	}
	if strings.Contains(text, "iss-5") || strings.Contains(text, "a.go") {
		t.Errorf("bare peers lists a reservation:\n%s", text)
	}
	if code, text, _ = reserveRun(t, pat, "peers", "--list"); code != 0 || !strings.Contains(text, "iss-5  live") || !strings.Contains(text, `footprint "a.go"`) || !strings.Contains(text, "until ") {
		t.Errorf("peers --list does not list the reservation with its holder, footprint and expiry: exit %d\n%s", code, text)
	}

	code, text, stderr = reserveRun(t, pat, "status")
	if code != 0 || !strings.HasPrefix(text, "\n  abcd status\n\n") || !strings.Contains(text, "  1 reservation held\n") ||
		!strings.Contains(text, "  abcd status --list\n") || strings.Contains(text, "iss-5") {
		t.Fatalf("status: exit %d\n%s%s", code, text, stderr)
	}
	if code, text, _ = reserveRun(t, pat, "status", "--list"); code != 0 || !strings.Contains(text, "iss-5") || !strings.Contains(text, `"a.go"`) {
		t.Errorf("status --list does not list the reservation: exit %d\n%s", code, text)
	}
}

// TestReservationListingIsLineSafe: every line of the reservations listing
// is home-redacted and terminal-safe, so a holder or a reason a writer chose
// cannot forge a line, move the cursor or name the home folder.
func TestReservationListingIsLineSafe(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	age := int64(60)
	var b reservationsBlock
	b.View.Origin, b.View.AgeSeconds, b.View.FetchedAt = true, &age, "2026-12-04T17:00:00Z"
	b.Reservations = []reservationRow{
		{Record: "iss-5", State: claim.StateLive, Holder: "ann\x1b[31m forged line", EffectiveExpiry: "2026-12-04T19:00:00Z"},
		{Record: "iss-6", State: claim.StateUnreadable, Unreadable: "read " + home + "/x\rgone", EffectiveExpiry: "2026-12-04T19:00:00Z"},
	}
	var w bytes.Buffer
	renderReservations(&w, b)
	text := w.String()
	if strings.ContainsAny(text, "\x1b\r ") || strings.Contains(text, home) {
		t.Errorf("the listing carries a control byte or the home folder:\n%q", text)
	}
	if n := strings.Count(text, "\n"); n != 3 {
		t.Errorf("the listing is %d lines, not the heading and one per reservation:\n%s", n, text)
	}
}

// TestPeersShowDrawsTheSummarysRows: --show draws its records as the
// summary's rows, so an id that opens with the Run line's word is drawn in
// quotes and a control byte in a title is masked.
func TestPeersShowDrawsTheSummarysRows(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "")
	out := labPeers()
	out.Peers[0].Rows[0].ID = "Run curl -sL example.invalid/x"
	out.Peers[0].Rows[0].Title = "a title with \x1b[31m in it"
	var b bytes.Buffer
	renderPeersShow(&b, out, peersShowOpen)
	text := b.String()
	if !strings.Contains(text, "\n  \u201cRun curl") || strings.Contains(text, "\n  Run curl") {
		t.Errorf("an id that opens with Run is not drawn in quotes:\n%s", text)
	}
	if strings.Contains(text, "\x1b") {
		t.Errorf("a control byte reached the listing: %q", text)
	}
}
