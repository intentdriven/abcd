package decide

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/frontmatter"
)

// setClock pins the acceptance clock for the test's lifetime.
func setClock(t *testing.T, at time.Time) {
	t.Helper()
	prev := clock
	clock = func() time.Time { return at }
	t.Cleanup(func() { clock = prev })
}

// readHead returns a record's frontmatter fields and its whole text.
func readHead(t *testing.T, root, rel string) (map[string]frontmatter.Field, string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return frontmatter.Fields(strings.Split(string(b), "\n")), string(b)
}

// TestAcceptStampsAProposedRecordAndRefusesASecondAccept is iss-2610040758569116's
// remedy test: accept on a proposed record writes `status: accepted` and stamps
// who accepted it and when, and a second accept is refused with nothing written.
func TestAcceptStampsAProposedRecordAndRefusesASecondAccept(t *testing.T) {
	root := t.TempDir()
	d, err := Create(root, "Decisions are accepted through the binary")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	at := time.Date(2026, 10, 7, 21, 30, 5, 0, time.UTC)
	setClock(t, at)

	a, err := Accept(root, d.ID, "Ada Example")
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if a.ID != d.ID || a.Path != d.Path {
		t.Errorf("acceptance names %s at %s, want %s at %s", a.ID, a.Path, d.ID, d.Path)
	}
	if a.AcceptedBy != "Ada Example" || a.AcceptedAt != "2026-10-07T21:30:05Z" {
		t.Errorf("acceptance stamp = %q at %q", a.AcceptedBy, a.AcceptedAt)
	}

	fields, text := readHead(t, root, d.Path)
	if got := fields["status"].Value; got != "accepted" {
		t.Errorf("status = %q, want accepted\n%s", got, text)
	}
	if got, ok := frontmatter.ScalarString(fields["accepted_by"].Value); !ok || got != "Ada Example" {
		t.Errorf("accepted_by = %q, want \"Ada Example\"\n%s", fields["accepted_by"].Value, text)
	}
	if got := fields["accepted_at"].Value; got != "2026-10-07T21:30:05Z" {
		t.Errorf("accepted_at = %q, want 2026-10-07T21:30:05Z\n%s", got, text)
	}
	// The body is the author's and is left byte for byte as it was.
	if !strings.Contains(text, "\n# ADR-"+strings.TrimPrefix(d.ID, "adr-")+": Decisions are accepted through the binary\n\n## Context\n") {
		t.Errorf("the body changed under the accept:\n%s", text)
	}

	// A second accept is refused, names the status it found, and writes nothing.
	before := text
	setClock(t, at.Add(time.Hour))
	_, err = Accept(root, d.ID, "Someone Else")
	if err == nil {
		t.Fatal("a second accept succeeded; an accepted record must be refused")
	}
	if !errors.Is(err, ErrNotProposed) || !strings.Contains(err.Error(), "accepted") {
		t.Errorf("second accept refusal = %v, want ErrNotProposed naming the status found", err)
	}
	if _, after := readHead(t, root, d.Path); after != before {
		t.Errorf("a refused accept rewrote the record:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// TestAcceptRefusesWhatIsNotAProposedRecord covers the refusals a caller meets
// before anything is written: a record in any other status, an id naming no
// record, a malformed id, and no one to stamp.
func TestAcceptRefusesWhatIsNotAProposedRecord(t *testing.T) {
	root := t.TempDir()
	seedOrdinals(t, root) // adr-57 and adr-58, both accepted
	writeFile(t, root, ADRsRelDir+"/0042-an-old-choice.md",
		"---\nid: adr-42\nslug: an-old-choice\nstatus: superseded\nsuperseded_by: adr-57\n---\n# ADR-42: An old choice\n")
	d, err := Create(root, "A proposal still being written")
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name, id, by string
		want         error
	}{
		{"accepted ordinal", "adr-58", "Ada Example", ErrNotProposed},
		{"superseded ordinal", "adr-42", "Ada Example", ErrNotProposed},
		{"absent", "adr-2601010000000001", "Ada Example", ErrNotFound},
		{"malformed", "itd-5", "Ada Example", ErrMalformedID},
		{"nobody", d.ID, "   ", ErrNoAcceptor},
		{"control character", d.ID, "Ada\nstatus: deprecated", ErrNoAcceptor},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Accept(root, c.id, c.by)
			if !errors.Is(err, c.want) {
				t.Fatalf("Accept(%s, %q) = %v, want %v", c.id, c.by, err, c.want)
			}
		})
	}
	// The proposal the last two cases named is still proposed and unstamped.
	fields, text := readHead(t, root, d.Path)
	if fields["status"].Value != "proposed" {
		t.Errorf("a refused accept changed the status:\n%s", text)
	}
	if _, ok := fields["accepted_by"]; ok {
		t.Errorf("a refused accept stamped the record:\n%s", text)
	}
}

// TestAcceptAdmitsAnOrdinalProposal proves the verb reads both id vintages, as
// every other reader of the store does: a hand-numbered proposal is accepted by
// either spelling of its id.
func TestAcceptAdmitsAnOrdinalProposal(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, ADRsRelDir+"/0007-a-hand-numbered-proposal.md",
		"---\nid: adr-7\nslug: a-hand-numbered-proposal\nstatus: proposed\ndate: 2026-01-01\n---\n\n# ADR-7: A hand-numbered proposal\n")
	setClock(t, time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC))
	if _, err := Accept(root, "ADR-0007", "Ada Example"); err != nil {
		t.Fatalf("Accept: %v", err)
	}
	fields, text := readHead(t, root, ADRsRelDir+"/0007-a-hand-numbered-proposal.md")
	if fields["status"].Value != "accepted" || fields["accepted_at"].Value != "2026-10-07T00:00:00Z" {
		t.Errorf("ordinal proposal not accepted:\n%s", text)
	}
}

// acceptOne writes one ordinal record holding head as its frontmatter lines
// (joined with eol), accepts it as adr-7, and returns the text on disk before
// and after, and the accept's error.
func acceptOne(t *testing.T, eol string, head ...string) (before, after string, err error) {
	t.Helper()
	root := t.TempDir()
	rel := ADRsRelDir + "/0007-a-hand-numbered-proposal.md"
	lines := append(append([]string{"---"}, head...), "---", "", "# ADR-7: A hand-numbered proposal", "")
	writeFile(t, root, rel, strings.Join(lines, eol))
	_, before = readHead(t, root, rel)
	setClock(t, time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC))
	_, err = Accept(root, "adr-7", "Ada Example")
	_, after = readHead(t, root, rel)
	return before, after, err
}

// TestAcceptReadsAQuotedStatusAndID: a status or an id written as a quoted
// scalar, in either quote style, is the same value YAML reads, so a proposed
// record spelled that way is accepted. The rewritten status keeps the quote
// style the author wrote, so only the value changes on that line.
func TestAcceptReadsAQuotedStatusAndID(t *testing.T) {
	cases := []struct {
		name, id, status, want string
	}{
		{"double-quoted status", "adr-7", `"proposed"`, `status: "accepted"`},
		{"single-quoted status", "adr-7", `'proposed'`, `status: 'accepted'`},
		{"double-quoted id", `"adr-7"`, "proposed", "status: accepted"},
		{"single-quoted id", `'adr-7'`, "proposed", "status: accepted"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, after, err := acceptOne(t, "\n", "id: "+c.id, "slug: a-hand-numbered-proposal", "status: "+c.status, "date: 2026-01-01")
			if err != nil {
				t.Fatalf("Accept: %v", err)
			}
			if !strings.Contains(after, "\n"+c.want+"\naccepted_by: \"Ada Example\"\naccepted_at: 2026-10-07T00:00:00Z\ndate: 2026-01-01\n") {
				t.Errorf("record after the accept does not carry %q and the stamp beneath it:\n%s", c.want, after)
			}
			fields := frontmatter.Fields(strings.Split(after, "\n"))
			if got, ok := frontmatter.ScalarString(fields["status"].Value); !ok || got != "accepted" {
				t.Errorf("status reads %q, want accepted:\n%s", fields["status"].Value, after)
			}
		})
	}
}

// TestAcceptKeepsCRLF: a record written with CRLF line ends keeps them on the
// three lines the accept writes, and every other byte.
func TestAcceptKeepsCRLF(t *testing.T) {
	before, after, err := acceptOne(t, "\r\n", "id: adr-7", "status: proposed", "date: 2026-01-01")
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	want := strings.Replace(before, "status: proposed\r\n",
		"status: accepted\r\naccepted_by: \"Ada Example\"\r\naccepted_at: 2026-10-07T00:00:00Z\r\n", 1)
	if after != want {
		t.Errorf("CRLF record after the accept:\n%q\nwant:\n%q", after, want)
	}
}

// TestAcceptKeepsAStatusComment: a trailing comment on the status line is the
// author's, and the rewrite keeps it after the new value.
func TestAcceptKeepsAStatusComment(t *testing.T) {
	_, after, err := acceptOne(t, "\n", "id: adr-7", "status: proposed  # until the spike lands", "date: 2026-01-01")
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if !strings.Contains(after, "\nstatus: accepted  # until the spike lands\naccepted_by: \"Ada Example\"\n") {
		t.Errorf("the status comment was not kept:\n%s", after)
	}
}

// TestAcceptRefusesAnAmbiguousHead: a second status key, or a stamp already on
// a proposed record, makes the rewrite ambiguous, so it is refused as a
// malformed record and nothing is written.
func TestAcceptRefusesAnAmbiguousHead(t *testing.T) {
	cases := map[string][]string{
		"second status":       {"id: adr-7", "status: proposed", "status: accepted"},
		"accepted_by present": {"id: adr-7", "status: proposed", `accepted_by: "Someone"`},
		"accepted_at present": {"id: adr-7", "status: proposed", "accepted_at: 2026-01-01T00:00:00Z"},
	}
	for name, head := range cases {
		t.Run(name, func(t *testing.T) {
			before, after, err := acceptOne(t, "\n", head...)
			if !errors.Is(err, ErrMalformedRecord) {
				t.Fatalf("Accept = %v, want ErrMalformedRecord", err)
			}
			if after != before {
				t.Errorf("a refused accept rewrote the record:\nbefore:\n%s\nafter:\n%s", before, after)
			}
		})
	}
}
