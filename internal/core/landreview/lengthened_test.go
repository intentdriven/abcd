package landreview

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/embargo"
)

// Every piece the cutter yields takes something from what is left and is no
// longer than the embargo check reads, whatever the bytes. The rounds are
// bounded, so a cutter that stops advancing fails here at once.
func TestTheCutterAlwaysAdvances(t *testing.T) {
	// Bytes that only continue a character, so none of them starts one.
	run := strings.Repeat("\xaa", 2*embargo.MaxTextBytes)
	for name, material := range map[string]string{
		"a line of them":                "diff\n+" + run + "\n",
		"one ordinary byte before them": "+" + run,
		"nothing but them":              run,
	} {
		t.Run(name, func(t *testing.T) {
			var got strings.Builder
			n := 0
			for p := range pieces(material) {
				n++
				if n > 8 || p.text == "" || len(p.text) > embargo.MaxTextBytes {
					t.Fatalf("piece %d holds %d bytes, after %d of %d were cut", n, len(p.text), got.Len(), len(material))
				}
				got.WriteString(p.text)
			}
			if got.String() != material {
				t.Fatalf("the %d pieces hold %d bytes, not the %d cut", n, got.Len(), len(material))
			}
		})
	}
}

// publicAddress is an address the scanner masks, to a longer placeholder, and
// which is no secret.
var publicAddress = strings.Join([]string{"8", "8", "8", "8"}, ".")

// A request within the limit as it stands, which masking makes longer than the
// embargo check reads at once, is a change too large, and it is still looked
// through for what keeps it at home.
func TestMaskingPastWhatTheEmbargoCheckReadsIsAChangeTooLarge(t *testing.T) {
	shrunk(t)
	id := "GHSA-" + strings.Join([]string{"xxxx", "xxxx", "xxxx"}, "-")
	list := strings.Repeat(publicAddress+"\n", 40000/shrink)
	oneLine := strings.Repeat(publicAddress+" ", 70000/shrink) + "\n"
	long := strings.Repeat(publicAddress+"\n", 60000/shrink)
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
		"a long line of bytes that only continue a character": {
			after: map[string]string{"silence.pcm": strings.Repeat("\xaa", 2*textLimit)},
			kind:  kindChange, says: "over the cap"},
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
