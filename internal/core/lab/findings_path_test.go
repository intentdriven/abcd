package lab

import (
	"path/filepath"
	"strings"
	"testing"
)

// A finding may cite its probe by name or by the path of its record, the two
// forms the findings scaffold names: `state/probes/<name>/` and
// `state/probes/<name>/record.md` read as the probe <name>
// (iss-2610141647315978). Any other path shape is still refused.
func TestHarvestTakesAProbeCitedByItsRecordPath(t *testing.T) {
	r, home := fixture(t)
	m := mint(t, r)
	dir := labDir(home, m)
	for _, p := range []string{"p1", "p2"} {
		if _, err := Record(r.Root(), m.ID, p); err != nil {
			t.Fatal(err)
		}
		fillProbe(t, dir, p)
	}
	write(t, filepath.Join(dir, "findings.md"), read(t, filepath.Join(dir, "findings.md"))+
		"\n## F-1 Cites its probe by the record's path\n\n- kind: result\n- probes: state/probes/p1/record.md\n"+
		"\n## F-2 Cites its probe by the directory's path\n\n- kind: result\n- probes: `state/probes/p2/`, p1\n")
	res, err := Harvest(r.Root(), m.ID)
	if err != nil || !res.Written {
		t.Fatalf("Harvest = %+v, %v; want a written harvest with no gap", res, err)
	}
	if len(res.Gaps) != 0 {
		t.Errorf("gaps = %+v, want none", res.Gaps)
	}
	doc := read(t, filepath.Join(dir, "harvest", "harvest.md"))
	if strings.Contains(doc, "state/probes/state/probes") || strings.Contains(doc, "record.md/") {
		t.Errorf("the harvest cites a path as a probe name:\n%s", doc)
	}
}

func TestParseFindingsReadsOnlyTheTwoRecordPathsAsAProbeName(t *testing.T) {
	cases := map[string]string{
		"p1":                         "p1",
		"state/probes/p1/":           "p1",
		"state/probes/p1/record.md":  "p1",
		"state/probes/p1/argv":       "state/probes/p1/argv",
		"state/probes/p1/sub/":       "state/probes/p1/sub/",
		"./state/probes/p1/":         "./state/probes/p1/",
		"state/probes//record.md":    "state/probes//record.md",
		"state/probes/P1/record.md":  "state/probes/P1/record.md",
		"other/state/probes/p1/":     "other/state/probes/p1/",
		"state/probes/../p1/":        "state/probes/../p1/",
		"state/probes/p1/record.md/": "state/probes/p1/record.md/",
	}
	for in, want := range cases {
		fs := parseFindings("## F-1 x\n\n- probes: " + in + "\n")
		if len(fs) != 1 || len(fs[0].Probes) != 1 || fs[0].Probes[0] != want {
			t.Errorf("probes: %s read as %+v, want [%s]", in, fs, want)
		}
	}
}
