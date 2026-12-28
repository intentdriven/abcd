package landreview

import (
	"strings"
	"testing"
)

// publicAddress is an address the scanner masks, to a longer placeholder, and
// which is no secret.
var publicAddress = strings.Join([]string{"8", "8", "8", "8"}, ".")

// A request within the limit as it stands, which masking makes longer than the
// embargo check reads at once, is a change too large, and it is still looked
// through for what keeps it at home.
func TestMaskingPastWhatTheEmbargoCheckReadsIsAChangeTooLarge(t *testing.T) {
	id := "GHSA-" + strings.Join([]string{"xxxx", "xxxx", "xxxx"}, "-")
	list := strings.Repeat(publicAddress+"\n", 40000)
	oneLine := strings.Repeat(publicAddress+" ", 70000) + "\n"
	long := strings.Repeat(publicAddress+"\n", 60000)
	for name, tc := range map[string]struct {
		before, after map[string]string
		kind, says    string
	}{
		"nothing kept home": {after: map[string]string{"l1.txt": list, "l2.txt": list},
			kind: kindChange, says: "once its secrets are masked"},
		"embargoed text beside it": {after: map[string]string{"l1.txt": list, "l2.txt": list, "m.txt": "see " + id + "\n"},
			kind: kindHome, says: "embargo check refuses"},
		"embargoed text beside a line longer than the check reads": {
			after: map[string]string{"l1.txt": oneLine, "m.txt": "see " + id + "\n"},
			kind:  kindHome, says: "embargo check refuses"},
		"embargoed text on a line not sent of a file too long once masked": {
			before: map[string]string{"l1.txt": "see " + id + "\n" + long},
			after:  map[string]string{"l1.txt": "see " + id + "\n" + long + "one more\n"},
			kind:   kindHome, says: "embargo check refuses"},
	} {
		t.Run(name, func(t *testing.T) {
			root, base, head := changeRepo(t, tc.before, tc.after)
			g := givenOf(t, root, base, head)
			embargoed(t, root)
			r := refusalOf(t, g)
			if kindOf(r) != tc.kind || !strings.Contains(r.Msg, tc.says) || strings.Contains(r.Msg, id) {
				t.Fatalf("refusal is %s: %s\nwant %s, saying %q", kindOf(r), r.Msg, tc.kind, tc.says)
			}
		})
	}
}
