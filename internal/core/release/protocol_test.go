package release_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/release"
)

func writeWorkflow(t *testing.T, root, body string) {
	t.Helper()
	path := filepath.Join(root, ".github", "workflows", "release.yml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestReceiptsProtocolNamesTheGatesTheCommitAndTheTwoCommitShape is itd-93
// AC8: the emit step ends with the receipts protocol as a numbered checklist —
// the semantic gates to run (read from the release workflow, the list the
// release job enforces), the commit to key the receipts to, the branch shape,
// and the capture each deferred finding needs after the receipts — so a
// first-time operator learns it from the verb.
func TestReceiptsProtocolNamesTheGatesTheCommitAndTheTwoCommitShape(t *testing.T) {
	root := t.TempDir()
	writeWorkflow(t, root, "jobs:\n  verify:\n    steps:\n      - run: |\n"+
		"          go run ./cmd/record-lint --release-gate \"$content\" \\\n"+
		"            --require-gate docs-currency-reviewer \\\n"+
		"            --require-gate iss35-brief-surface-crosscheck\n")
	p, err := release.ReceiptsProtocolFor(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.RequiredGates) != 2 {
		t.Fatalf("required gates = %v, want the workflow's two", p.RequiredGates)
	}
	all := strings.Join(p.Steps, "\n")
	for _, want := range []string{
		"docs-currency-reviewer", "iss35-brief-surface-crosscheck", // the gates to run
		"content commit", ".abcd/work/reviews/<content-sha>/<gate>.json", // the commit to key receipts to
		"the roll, then the receipts naming it", // the branch shape
		"fixed, invalid or deferred",            // the closed disposition vocabulary
		"its own open issue record",             // a deferral is its own capture
		"after the receipts",                    // where the captures land
		"abcd launch receipts",                  // the local proof before merge
	} {
		if !strings.Contains(all, want) {
			t.Errorf("protocol must carry %q; steps:\n%s", want, all)
		}
	}
	if len(p.Steps) < 4 {
		t.Errorf("protocol is a checklist of at least four steps, got %d", len(p.Steps))
	}
}

// TestReceiptsProtocolReviewsBeforeTheRollAndCarriesTheReceipts is
// iss-2612022218233502: the v0.18.0 cut rolled its release commit four times
// in 72 minutes because the reviews ran after the roll and every fix orphaned
// every receipt. The protocol has the reviews read the tree and the composed
// changelog before the roll, and carries each receipt to the content commit
// rather than running every review again.
func TestReceiptsProtocolReviewsBeforeTheRollAndCarriesTheReceipts(t *testing.T) {
	root := t.TempDir()
	writeWorkflow(t, root, "jobs:\n  verify:\n    steps:\n      - run: |\n"+
		"          go run ./cmd/record-lint --release-gate \"$content\" \\\n"+
		"            --require-gate docs-currency-reviewer\n")
	p, err := release.ReceiptsProtocolFor(root)
	if err != nil {
		t.Fatal(err)
	}
	review, roll, carry := -1, -1, -1
	for i, s := range p.Steps {
		switch {
		case strings.HasPrefix(s, "Review before the roll"):
			review = i
		case strings.HasPrefix(s, "Ingest the"):
			roll = i
		case strings.Contains(s, "abcd launch receipts --carry"):
			carry = i
		}
	}
	if review < 0 || roll < 0 || carry < 0 || !(review < roll && roll < carry) {
		t.Fatalf("want the review, then the roll, then the carry; got review %d, roll %d, carry %d in:\n%s",
			review, roll, carry, strings.Join(p.Steps, "\n"))
	}
	for _, want := range []string{"--changelog-json <file> --dry-run", "the roll happens once"} {
		if !strings.Contains(p.Steps[review], want) {
			t.Errorf("the review step must carry %q:\n%s", want, p.Steps[review])
		}
	}
	if all := strings.Join(p.Steps, "\n"); strings.Contains(all, "orphans every receipt") {
		t.Errorf("a fix after the receipts no longer orphans them; steps:\n%s", all)
	}
}

// TestReceiptsProtocolWithNoGateRequiresNoReceipt is the AC3 degradation seen
// from the emit step: a workflow that arms no semantic gate gets a protocol
// that says no receipt is required, never one that asks for receipts nothing
// will read.
func TestReceiptsProtocolWithNoGateRequiresNoReceipt(t *testing.T) {
	root := t.TempDir()
	writeWorkflow(t, root, "jobs:\n  verify:\n    steps:\n      - run: go build ./...\n")
	p, err := release.ReceiptsProtocolFor(root)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(p.Steps, "\n")
	if len(p.RequiredGates) != 0 || !strings.Contains(all, "no receipt is required") {
		t.Errorf("an unarmed workflow requires no receipt; got gates %v, steps:\n%s", p.RequiredGates, all)
	}
	if strings.Contains(all, "two commits") {
		t.Errorf("with no receipt there is no second commit to describe; steps:\n%s", all)
	}

	// No release workflow at all names the scaffold that writes one.
	bare := t.TempDir()
	if p, err = release.ReceiptsProtocolFor(bare); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(p.Steps, "\n"), "abcd launch scaffold") {
		t.Errorf("a repository with no release workflow must be pointed at the scaffold; steps: %v", p.Steps)
	}
}

// TestReceiptsProtocolSaysTheReleasePublishesFromTheTaggedMerge is
// iss-2609251939476304: the content commit is the one every receipt names, not
// the one the release publishes from. The release publishes from the tagged
// merge, as the runbook's last step says, and the roll step must not tell the
// operator otherwise.
func TestReceiptsProtocolSaysTheReleasePublishesFromTheTaggedMerge(t *testing.T) {
	root := t.TempDir()
	writeWorkflow(t, root, "jobs:\n  verify:\n    steps:\n      - run: |\n"+
		"          go run ./cmd/record-lint --release-gate \"$content\" \\\n"+
		"            --require-gate docs-currency-reviewer\n")
	p, err := release.ReceiptsProtocolFor(root)
	if err != nil {
		t.Fatal(err)
	}
	roll := ""
	for _, s := range p.Steps {
		if strings.HasPrefix(s, "Ingest the") {
			roll = s
		}
	}
	if strings.Contains(roll, "publishes from and") {
		t.Errorf("the roll step says the content commit is what the release publishes from:\n%s", roll)
	}
	for _, want := range []string{"every receipt names", "tagged merge"} {
		if !strings.Contains(roll, want) {
			t.Errorf("the roll step must carry %q:\n%s", want, roll)
		}
	}
}

// TestReceiptsProtocolWritesTheReceiptsWithAbcd is iss-2612130843500460: the
// cut no longer writes a receipt by hand. It keeps each reviewer's return,
// and after the roll `abcd launch receipts write` writes the receipts for the
// content commit, computing what the cut used to compute with shasum.
func TestReceiptsProtocolWritesTheReceiptsWithAbcd(t *testing.T) {
	root := t.TempDir()
	writeWorkflow(t, root, "jobs:\n  verify:\n    steps:\n      - run: |\n"+
		"          go run ./cmd/record-lint --release-gate \"$content\" \\\n"+
		"            --require-gate docs-currency-reviewer\n")
	p, err := release.ReceiptsProtocolFor(root)
	if err != nil {
		t.Fatal(err)
	}
	roll, write := -1, -1
	for i, s := range p.Steps {
		switch {
		case strings.HasPrefix(s, "Ingest the"):
			roll = i
		case strings.Contains(s, "abcd launch receipts write --return-json"):
			write = i
		}
		if strings.Contains(s, "Record each PROMOTE receipt") {
			t.Errorf("a step still has the cut record a receipt by hand:\n%s", s)
		}
	}
	if roll < 0 || write < 0 || write < roll {
		t.Fatalf("want the roll, then the write; got roll %d, write %d in:\n%s", roll, write, strings.Join(p.Steps, "\n"))
	}
	for _, want := range []string{"--read <sha>", "--fix <sha>", "--dry-run", "carriedFrom"} {
		if !strings.Contains(p.Steps[write], want) {
			t.Errorf("the write step must carry %q:\n%s", want, p.Steps[write])
		}
	}
}

// TestReceiptsProtocolAsksTheSignOffAfterTheReceipts is iss-2612281624101979:
// a review that runs after the cut was approved costs a round of corrections
// each time, so the checklist names the sign-off after the local receipt check.
func TestReceiptsProtocolAsksTheSignOffAfterTheReceipts(t *testing.T) {
	root := t.TempDir()
	writeWorkflow(t, root, "jobs:\n  verify:\n    steps:\n      - run: |\n"+
		"          go run ./cmd/record-lint --release-gate \"$content\" \\\n"+
		"            --require-gate docs-currency-reviewer\n")
	p, err := release.ReceiptsProtocolFor(root)
	if err != nil {
		t.Fatal(err)
	}
	write, check, sign := -1, -1, -1
	for i, s := range p.Steps {
		switch {
		case strings.HasPrefix(s, "Write the receipts"):
			write = i
		case strings.HasPrefix(s, "Run `abcd launch receipts`"):
			check = i
		case strings.Contains(s, "sign-off"):
			sign = i
		}
	}
	if write < 0 || check <= write || sign <= check {
		t.Fatalf("want the receipts, their check, then the sign-off; got %d, %d, %d in:\n%s",
			write, check, sign, strings.Join(p.Steps, "\n"))
	}
	for _, want := range []string{"exits 0", "standing permission", "on auto", "default branch", "it slipped"} {
		if !strings.Contains(p.Steps[sign], want) {
			t.Errorf("the sign-off step must carry %q:\n%s", want, p.Steps[sign])
		}
	}
}
