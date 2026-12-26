package issuerecord

import (
	"strings"
	"testing"
)

// The refusal of a reported_in that is not one inline list repeats no line of
// it, however the value is wrapped (itd-2612251109551385).
func TestParseRepeatsNoLineOfAWrappedReportedIn(t *testing.T) {
	for name, field := range map[string]string{
		"wrapped without indentation": "reported_in: [\n\"https://github.com/o/r/issues/1\",\njane@example.org]\n",
		"a line with an empty key":    "reported_in: []\n: jane@example.org\n",
		"a scalar":                    "reported_in: jane@example.org\n",
		"a line with no key":          "reported_in: []\njane@example.org\n",
		"a second address":            "reported_in: [\"https://github.com/o/r/issues/1\"]\nhttps://github.com/o/r/issues/2\n",
		"a mail address with a colon": "reported_in: [\"https://github.com/o/r/issues/1\"]\njane@example.org: see the thread\n",
		"an indented item":            "reported_in: []\n  - jane@example.org\n",
		"a block":                     "reported_in:\n  - jane@example.org\n",
	} {
		_, _, err := Parse("---\nschema_version: 1\nid: iss-1\n" + field + "---\n\nbody\n")
		if err == nil {
			t.Errorf("%s: Parse read it", name)
			continue
		}
		if !strings.Contains(err.Error(), "reported_in") {
			t.Errorf("%s: the refusal does not name the field: %v", name, err)
		}
		if strings.Contains(err.Error(), "jane") || strings.Contains(err.Error(), "github.com") {
			t.Errorf("%s: the refusal repeats a line: %v", name, err)
		}
	}

	for name, field := range map[string]string{
		"null":  "reported_in:\n",
		"tilde": "reported_in: ~\n",
		"list":  "reported_in: [\"https://github.com/o/r/issues/1\"]\n",
	} {
		if _, _, err := Parse("---\nschema_version: 1\nid: iss-1\n" + field + "slug: s\n---\n\nbody\n"); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
