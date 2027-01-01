package lifeboat

import (
	"path/filepath"
	"testing"
)

// A decision's id is a citation a principle can rest on.
func TestADecisionIDIsALiveRecordID(t *testing.T) {
	dir := t.TempDir()
	const rel = "rescue/decisions/dcn-2609150000000001-a.md"
	mustWrite(t, filepath.Join(dir, filepath.FromSlash(rel)), []byte("---\nid: dcn-2609150000000001\nslug: a\n---\nx\n"))
	ids, err := collectLiveRecordIDs(dir, map[string]bool{rel: true})
	if err != nil {
		t.Fatal(err)
	}
	if !ids["dcn-2609150000000001"] || !synthRecordIDRe.MatchString("dcn-2609150000000001") {
		t.Errorf("ids = %v: the decision's id is not accepted", ids)
	}
}
