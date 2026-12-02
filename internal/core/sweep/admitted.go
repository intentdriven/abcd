package sweep

// admitted.go holds an applied sweep to the dry run it stands on
// (iss-2611281623098395): Items names what a dry run's rows would have an
// applied run act on, as the front door's receipt keys them, and an applied
// run made by RunAdmitted keeps every row that is not among them, so an item
// that became one to act on after the dry judgement was admitted is listed
// and left, never acted on unshown.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// Items is each item res would have an applied run act on, by its kind and
// name, with the digest of what was judged of it: the action, the state read
// (a branch's tip within it), the path and what a removal takes unarchived.
// A kept row is not an item: an applied run leaves it.
func Items(res Result) map[string]string {
	items := map[string]string{}
	for _, r := range res.Rows {
		if name, digest, ok := itemOf(r); ok {
			items[name] = digest
		}
	}
	return items
}

// itemOf is r as an item, or ok false for a row an applied run leaves.
func itemOf(r Row) (name, digest string, ok bool) {
	if r.Action == ActionKeep {
		return "", "", false
	}
	b, _ := json.Marshal(struct {
		Action, State, Path string
		Ignored             any
	}{string(r.Action), r.State, r.Path, r.Ignored})
	sum := sha256.Sum256(b)
	return string(r.Kind) + " " + r.Name, "sha256:" + hex.EncodeToString(sum[:]), true
}

// heldToShown is row as an applied run standing on a dry run acts on it: as
// judged when shown is nil (no dry run named its items) or the row is one of
// them, judged the same way; otherwise kept, saying the dry run did not show
// it.
func heldToShown(row Row, shown map[string]string) Row {
	if shown == nil {
		return row
	}
	name, digest, ok := itemOf(row)
	if !ok || shown[name] == digest {
		return row
	}
	why := "not in the dry run this --apply stands on, which judged it otherwise; run the bare sweep again to see it"
	row.Action = ActionKeep
	row.Reason = clean(why + "; " + row.Reason)
	row.Evidence = append(row.Evidence, Evidence{Kind: KindDryRun, Strength: Proven, Detail: why})
	return row
}
