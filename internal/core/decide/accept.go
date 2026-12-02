package decide

// accept.go is the one lifecycle move the decision store's writer makes after
// the mint: `abcd decide accept <adr-id>` turns a proposed record accepted and
// stamps who accepted it and when (iss-2610040758569116).
//
// The mint writes `status: proposed` because the binary cannot know a decision
// is in force, and the help said the status stays proposed until the author
// sets `accepted` — but no verb set it, so accepting a decision meant
// hand-editing the status line, and nothing recorded who accepted it or when.
// This is that verb. It owns exactly three frontmatter lines: the status it
// flips, and the two stamp keys it writes beneath it. Every other byte of the
// record — the frontmatter the author edited, the four sections — is left as it
// was read.
//
// It moves one transition only, proposed → accepted, and refuses a record in
// any other state: an accepted record accepted again would overwrite the stamp
// that says who accepted it, and a superseded or deprecated one is past the
// point where accepting it means anything.

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/frontmatter"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The accept refusals, each a sentinel a front door can tell apart. Nothing is
// written on any of them.
var (
	// ErrMalformedID: the operand is not an adr id in either vintage.
	ErrMalformedID = errors.New("not an adr id")
	// ErrNotFound: the id names no record in the decision store.
	ErrNotFound = errors.New("no such decision record")
	// ErrNotProposed: the record exists and is in some state other than
	// proposed, so there is nothing to accept.
	ErrNotProposed = errors.New("only a proposed decision is accepted")
	// ErrNoAcceptor: there is no one to stamp — a blank name, or one carrying a
	// control character that would break the single-line key it is written to.
	ErrNoAcceptor = errors.New("no acceptor to stamp")
	// ErrMalformedRecord: the record's frontmatter cannot be rewritten safely.
	ErrMalformedRecord = errors.New("malformed decision record")
)

// Stamp keys the accept writes, directly beneath the status line.
const (
	acceptedByKey = "accepted_by"
	acceptedAtKey = "accepted_at"
)

// maxRecordBytes caps the read of one decision record. The store's largest
// records are a few tens of kilobytes; a file past this is not one.
const maxRecordBytes = 1 << 20

// clock is the acceptance instant's source. A var so a test can pin it.
var clock = time.Now

// Acceptance is what an accept wrote: the record, where it lives, and the stamp.
type Acceptance struct {
	ID         string `json:"id"`
	Path       string `json:"path"`
	Status     string `json:"status"`
	AcceptedBy string `json:"accepted_by"`
	AcceptedAt string `json:"accepted_at"`
}

// Accept sets `status: accepted` on the proposed decision record id names and
// stamps it `accepted_by: "<by>"` and `accepted_at: <RFC 3339 UTC instant>`.
// A record in any other status is refused with ErrNotProposed, and nothing is
// written on any refusal.
//
// by is the person accepting, as the front door resolved them; the core takes
// it rather than reading an identity itself, so every front door says whose
// name it stamps.
func Accept(repoRoot, id, by string) (Acceptance, error) {
	canonical := recordid.CanonADRID(strings.TrimSpace(id))
	if canonical == "" {
		return Acceptance{}, fmt.Errorf("%w: %q (an adr id is adr-<N>)", ErrMalformedID, id)
	}
	who := strings.Join(strings.Fields(by), " ")
	if who == "" || strings.IndexFunc(by, func(r rune) bool { return unicode.IsControl(r) && r != ' ' && r != '\t' }) >= 0 {
		return Acceptance{}, fmt.Errorf("%w: the acceptor's name is blank or carries a control character", ErrNoAcceptor)
	}

	rel, ok, err := recordid.LookupOne(repoRoot, canonical)
	if err != nil {
		return Acceptance{}, fmt.Errorf("%s: %w", canonical, err)
	}
	if !ok {
		return Acceptance{}, fmt.Errorf("%w: %s is not in %s", ErrNotFound, canonical, ADRsRelDir)
	}

	var res Acceptance
	// The store lock the mint takes, so an accept and a concurrent mint or
	// accept in this checkout never interleave a read and a write of the store.
	err = withMintLock(repoRoot, func() error {
		abs := filepath.Join(repoRoot, filepath.FromSlash(rel))
		raw, err := fsutil.ReadGuarded(abs, maxRecordBytes)
		if err != nil {
			return fmt.Errorf("reading %s: %w", rel, err)
		}
		at := clock().UTC().Format(time.RFC3339)
		out, err := acceptText(string(raw), canonical, who, at)
		if err != nil {
			return fmt.Errorf("%s (%s): %w", canonical, rel, err)
		}
		if err := fsutil.WriteFileAtomicPreserveMode(abs, []byte(out)); err != nil {
			return fmt.Errorf("writing %s: %w", rel, err)
		}
		res = Acceptance{ID: canonical, Path: rel, Status: "accepted", AcceptedBy: who, AcceptedAt: at}
		return nil
	})
	if err != nil {
		return Acceptance{}, err
	}
	return res, nil
}

// acceptText rewrites one record's text: the status line becomes
// `status: accepted` and the two stamp lines follow it. It refuses a record
// whose frontmatter id is not canonical, whose status is not proposed, or whose
// frontmatter would make the rewrite ambiguous — a duplicate key, or a stamp
// already present on a record that claims never to have been accepted.
func acceptText(text, canonical, who, at string) (string, error) {
	lines := strings.Split(text, "\n")
	if frontmatter.Close(lines) < 0 {
		return "", fmt.Errorf("%w: no frontmatter block", ErrMalformedRecord)
	}
	if dups := frontmatter.Duplicates(lines); len(dups) > 0 {
		return "", fmt.Errorf("%w: frontmatter key %q appears twice (line %d)", ErrMalformedRecord, dups[0].Key, dups[0].Line)
	}
	fields := frontmatter.Fields(lines)
	// The filename routed here; the frontmatter id confirms, as every reader of
	// the store does. Both values are read as the scalar they spell, so a quoted
	// `id: "adr-7"` or `status: 'proposed'` reads as YAML reads it.
	if got, _ := frontmatter.ScalarString(fields["id"].Value); recordid.CanonADRID(got) != canonical {
		return "", fmt.Errorf("%w: frontmatter id %q does not name %s", ErrMalformedRecord, fields["id"].Value, canonical)
	}
	status, ok := fields["status"]
	if !ok {
		return "", fmt.Errorf("%w: no status key", ErrMalformedRecord)
	}
	if got, _ := frontmatter.ScalarString(status.Value); got != "proposed" {
		if got == "" {
			got = "empty"
		}
		return "", fmt.Errorf("%w: it is %s (nothing written)", ErrNotProposed, got)
	}
	for _, key := range []string{acceptedByKey, acceptedAtKey} {
		if _, present := fields[key]; present {
			return "", fmt.Errorf("%w: a proposed record already carries %s", ErrMalformedRecord, key)
		}
	}
	i := status.Line - 1 // Field.Line is 1-based
	eol := ""
	if strings.HasSuffix(lines[i], "\r") {
		eol = "\r"
	}
	stamped := []string{
		statusLine(strings.TrimSuffix(lines[i], "\r"), status.Value) + eol,
		acceptedByKey + ": " + frontmatter.QuoteScalar(who) + eol,
		acceptedAtKey + ": " + at + eol,
	}
	out := append(append(append([]string{}, lines[:i]...), stamped...), lines[i+1:]...)
	return strings.Join(out, "\n"), nil
}

// statusLine rewrites one proposed status line to accepted, changing the value
// alone. The key and its spacing, the quote style the author wrote the value
// in, and a trailing comment are kept: `status: "proposed"  # note` becomes
// `status: "accepted"  # note`. value is the line's value as Fields read it,
// comment stripped and trimmed, which the caller has already read as proposed.
func statusLine(line, value string) string {
	colon := strings.IndexByte(line, ':')
	rest := line[colon+1:]
	start := strings.Index(rest, value)
	accepted := "accepted"
	switch value[0] {
	case '"', '\'':
		accepted = value[:1] + accepted + value[:1]
	}
	return line[:colon+1] + rest[:start] + accepted + rest[start+len(value):]
}
