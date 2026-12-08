package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The pre-push hook's receipt-less prefixes are a declared table, one row per
// prefix: the prefix, the shape check a pushed range under it must pass, the
// record that rules it, and the act that ends a ref there (named when a delete
// is refused). A second prefix is coming (cloud sessions' work-in-progress
// branches, itd-2610120738075547), so the exemption is held here to a shape
// every row must have, rather than to the one prefix it was written for.

// receiptlessTableRe finds the table in the hook, and receiptlessRowRe each
// quoted row inside it.
var (
	receiptlessTableRe = regexp.MustCompile(`(?ms)^receiptless_prefixes=\(\n(.*?)^\)`)
	receiptlessRowRe   = regexp.MustCompile(`(?m)^\s*"([^"]*)"\s*$`)
)

// committedHook reads the committed pre-push hook from the source tree the
// test file sits in, and that tree's root.
func committedHook(t *testing.T) (root, hook string) {
	t.Helper()
	root = prePushSourceRoot(t)
	data, err := os.ReadFile(filepath.Join(root, ".githooks", "pre-push"))
	if err != nil {
		t.Fatal(err)
	}
	return root, string(data)
}

// receiptlessRows is the hook's table, each row split into its four fields.
func receiptlessRows(t *testing.T, hook string) [][]string {
	t.Helper()
	m := receiptlessTableRe.FindStringSubmatch(hook)
	if m == nil {
		t.Fatalf("the pre-push hook declares no receiptless_prefixes table")
	}
	var rows [][]string
	for _, r := range receiptlessRowRe.FindAllStringSubmatch(m[1], -1) {
		rows = append(rows, strings.Split(r[1], "|"))
	}
	return rows
}

// TestPrePushReceiptlessPrefixesAreDeclaredWithARulingAndAShapeCheck: every
// row names a prefix ending in a slash, or one branch exactly, a shape check
// the hook defines, a ruling record that exists, and the act that ends a ref
// there, or "never" for a branch kept for ever; the rows are the reservation
// prefix and the status prefix (adr-2610150729333337), both checked by the
// reservation's shape, and the spot-check's store branch
// (adr-2611251806496719), checked by its own, each in abcd's folder abcd/ and
// then under the name a release before the folder wrote, while a release
// reads both (dcn-2612021307051685).
func TestPrePushReceiptlessPrefixesAreDeclaredWithARulingAndAShapeCheck(t *testing.T) {
	root, hook := committedHook(t)
	rows := receiptlessRows(t, hook)
	want := []string{
		"abcd/reserve/", "abcd/status/|reservation_shape|adr-2610150729333337|never", "abcd/spotcheck|spotcheck_shape|adr-2611251806496719|never",
		"abcd-reserved/", "abcd-status/|reservation_shape|adr-2610150729333337|never", "abcd-spotcheck|spotcheck_shape|adr-2611251806496719|never",
	}
	ok := len(rows) == len(want)
	for i := 0; ok && i < len(rows); i++ {
		if len(rows[i]) != 4 || (strings.Contains(want[i], "|") && strings.Join(rows[i], "|") != want[i]) || (!strings.Contains(want[i], "|") && rows[i][0] != want[i]) {
			ok = false
		}
	}
	if !ok {
		t.Fatalf("the receipt-less table is %q; want the reservation, status and spot-check rows in abcd/, then under their old names, each in four fields", rows)
	}
	for _, row := range rows {
		prefix, shape, ruling := row[0], row[1], row[2]
		if strings.ContainsAny(prefix, "*?[ ") || (!strings.HasSuffix(prefix, "/") && prefix != "abcd/spotcheck" && prefix != "abcd-spotcheck") {
			t.Errorf("prefix %q is not a plain branch prefix ending in a slash, nor the one branch the store is", prefix)
		}
		if shape == "" || !regexp.MustCompile(`(?m)^`+regexp.QuoteMeta(shape)+`\(\) \{`).MatchString(hook) {
			t.Errorf("prefix %q names the shape check %q, which the hook does not define", prefix, shape)
		}
		// The check runs through its own arm in shape_check, never under a
		// name read from the table.
		if !regexp.MustCompile(`(?m)^\s+` + regexp.QuoteMeta(shape) + `\) `).MatchString(hook) {
			t.Errorf("prefix %q names the shape check %q, which shape_check has no arm for", prefix, shape)
		}
		id := strings.TrimPrefix(ruling, "adr-")
		matches, _ := filepath.Glob(filepath.Join(root, ".abcd", "development", "decisions", "adrs", id+"-*.md"))
		if !strings.HasPrefix(ruling, "adr-") || len(matches) != 1 {
			t.Errorf("prefix %q names the ruling %q, which is no ADR in the decisions store", prefix, ruling)
		}
	}
	// A reservation ends by an act naming the branch; a status branch is kept
	// for ever. Neither may drift into the other's form.
	if end := rows[0][3]; !strings.Contains(end, "<name>") {
		t.Errorf("the reservation row names %q as the act that ends a ref there, without the <name> it ends", end)
	}
	if end := rows[1][3]; end != "never" {
		t.Errorf("the status row names %q as the act that ends a ref there; want never", end)
	}
}

// TestPrePushAPrefixWithNoShapeCheckIsNeverReceiptless: a row whose shape
// check is empty, or names a function the hook does not define, exempts
// nothing: a reservation pushed under it asks for a receipt.
func TestPrePushAPrefixWithNoShapeCheckIsNeverReceiptless(t *testing.T) {
	_, hook := committedHook(t)
	rows := receiptlessRows(t, hook)
	if len(rows) == 0 || len(rows[0]) != 4 {
		t.Fatalf("the receipt-less table is %q", rows)
	}
	row := strings.Join(rows[0], "|")
	for name, shape := range map[string]string{"empty": "", "undefined": "no_such_shape_check"} {
		t.Run(name, func(t *testing.T) {
			c := newPrePushCase(t)
			broken := strings.Join([]string{rows[0][0], shape, rows[0][2], rows[0][3]}, "|")
			c.write(".githooks/pre-push", strings.Replace(hook, `"`+row+`"`, `"`+broken+`"`, 1), 0o755)
			first := c.emptyTreeCommit("", "abcd reservation: iss-2609020716570699")
			out, err := c.push("origin", first+":"+reservedRef)
			if err == nil || !strings.Contains(out, "no passing preflight") {
				t.Fatalf("a prefix with %s shape check let a push through without a receipt (err %v)\n%s", name, err, out)
			}
		})
	}
}

// TestPrePushAnUndeclaredPrefixStillNeedsAReceipt: only a declared prefix is
// receipt-less. An empty-tree commit pushed under a prefix the table does not
// name, or one that merely begins like the reservation prefix, needs a receipt
// as any push does.
func TestPrePushAnUndeclaredPrefixStillNeedsAReceipt(t *testing.T) {
	for _, ref := range []string{
		"refs/heads/claude/abcd-wip/iss-2609020716570699",
		"refs/heads/abcd-reservedx/iss-2609020716570699",
		"refs/heads/abcd/reservex/iss-2609020716570699",
		"refs/heads/abcd/other/iss-2609020716570699",
		"refs/tags/abcd-reserved/iss-2609020716570699",
	} {
		t.Run(ref, func(t *testing.T) {
			c := newPrePushCase(t)
			first := c.emptyTreeCommit("", "abcd reservation: iss-2609020716570699")
			out, err := c.push("origin", first+":"+ref)
			if err == nil || !strings.Contains(out, "no passing preflight") {
				t.Fatalf("an empty-tree commit under an undeclared prefix passed without a receipt (err %v)\n%s", err, out)
			}
		})
	}
}

// TestPrePushTheOldNamesStayReceiptless: while a release reads the names abcd's
// branches had before its folder (dcn-2612021307051685), an older release's
// reservation, announcement and spot-check pushes pass the committed hook
// without a receipt as the new names' do.
func TestPrePushTheOldNamesStayReceiptless(t *testing.T) {
	c := newPrePushCase(t)
	for _, push := range []struct{ ref, subject string }{
		{"refs/heads/abcd-reserved/iss-2609020716570699", "abcd reservation: iss-2609020716570699"},
		{"refs/heads/abcd-status/octo", "abcd announcement: merging #7"},
	} {
		if out, err := c.push("--porcelain", "origin", c.emptyTreeCommit("", push.subject)+":"+push.ref); err != nil {
			t.Fatalf("an older release's push to %s asked for a receipt (err %v)\n%s", push.ref, err, out)
		}
	}
	if out, err := c.push("origin", c.storeCommit("", windowOpen)+":refs/heads/abcd-spotcheck"); err != nil {
		t.Fatalf("an older release's store push asked for a receipt (err %v)\n%s", err, out)
	}
}

// TestPrePushRefusesABranchStandingWhereAbcdsFolderStands
// (dcn-2612021307051685): a push that writes a branch named abcd (in any
// case), abcd/reserve or abcd/status is refused, since origin would then
// refuse every branch abcd writes in its folder; deleting such a branch stays
// open, and a branch whose name only begins like one is judged as usual.
func TestPrePushRefusesABranchStandingWhereAbcdsFolderStands(t *testing.T) {
	c := newPrePushCase(t)
	commit := c.emptyTreeCommit("", "abcd reservation: iss-2609020716570699")
	for _, ref := range []string{"refs/heads/abcd", "refs/heads/ABCD", "refs/heads/abcd/reserve", "refs/heads/abcd/status", "refs/heads/Abcd/Status"} {
		out, err := c.push("origin", commit+":"+ref)
		if err == nil || !strings.Contains(out, "stands where abcd's own folder of branches") {
			t.Fatalf("a push to %s was not refused as standing where abcd's folder stands (err %v)\n%s", ref, err, out)
		}
		if got := c.remoteRef(ref); got != "" {
			t.Fatalf("origin holds %s at %s", ref, got)
		}
	}
	// A branch named abcd made on the forge directly is deleted through the
	// hook, and the folder's branches can then be written.
	tree, err := c.run(c.origin, "git", "hash-object", "-w", "-t", "tree", "/dev/null")
	if err != nil {
		t.Fatal(err)
	}
	made, err := c.run(c.origin, "git", "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit-tree", strings.TrimSpace(tree), "-m", "made on the forge")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.run(c.origin, "git", "update-ref", "refs/heads/abcd", strings.TrimSpace(made)); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := c.push("origin", "--delete", "abcd"); err != nil || c.remoteRef("refs/heads/abcd") != "" {
		t.Fatalf("deleting a branch named abcd was refused (err %v)\n%s", err, out)
	}
	if out, err := c.push("origin", commit+":refs/heads/abcd/reserve/iss-2609020716570699"); err != nil {
		t.Fatalf("a reservation push was refused (err %v)\n%s", err, out)
	}
}

// TestPrePushRefusesANameBelowARecordsBranch: under a reservation or status
// row the rest of the name is one record id or holder, so a push that writes
// abcd/reserve/<id>/x, abcd/status/<holder>/x, or the same under an old name,
// is refused, as is one below the spot-check's store (abcd/spotcheck/x), and
// deleting such a branch stays open.
func TestPrePushRefusesANameBelowARecordsBranch(t *testing.T) {
	c := newPrePushCase(t)
	commit := c.emptyTreeCommit("", "abcd reservation: iss-2609020716570699")
	for _, ref := range []string{"refs/heads/abcd/reserve/iss-2609020716570699/x", "refs/heads/abcd/reserve/rel-v1.0.0/x",
		"refs/heads/abcd/status/octo/x", "refs/heads/abcd-reserved/iss-2609020716570699/x", "refs/heads/abcd-status/octo/x"} {
		out, err := c.push("origin", commit+":"+ref)
		if err == nil || !strings.Contains(out, "the rest of the name is one record id or holder") {
			t.Fatalf("a push to %s was not refused as a name below a record's branch (err %v)\n%s", ref, err, out)
		}
	}
	for _, ref := range []string{"refs/heads/abcd/spotcheck/x", "refs/heads/abcd-spotcheck/x"} {
		out, err := c.push("origin", commit+":"+ref)
		if err == nil || !strings.Contains(out, "below the spot-check's store") {
			t.Fatalf("a push to %s was not refused as a name below the spot-check's store (err %v)\n%s", ref, err, out)
		}
	}
	tree, err := c.run(c.origin, "git", "hash-object", "-w", "-t", "tree", "/dev/null")
	if err != nil {
		t.Fatal(err)
	}
	made, err := c.run(c.origin, "git", "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit-tree", strings.TrimSpace(tree), "-m", "made on the forge")
	if err != nil {
		t.Fatal(err)
	}
	below := "refs/heads/abcd/reserve/iss-2609020716570699/x"
	if out, err := c.run(c.origin, "git", "update-ref", below, strings.TrimSpace(made)); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := c.push("origin", "--delete", strings.TrimPrefix(below, "refs/heads/")); err != nil || c.remoteRef(below) != "" {
		t.Fatalf("deleting %s was refused (err %v)\n%s", below, err, out)
	}
	if out, err := c.push("origin", commit+":"+reservedRef); err != nil {
		t.Fatalf("the record's own reservation push was refused (err %v)\n%s", err, out)
	}
}
