package landreview

import (
	"context"
	"strings"
	"testing"
)

// What masking adds to a text that the smaller form leaves out is not kept
// back from that form: a change that fits with a file in part is sent.
func TestAChangeThatFitsInPartsOnceMaskedIsSent(t *testing.T) {
	lines := numberedLines(1000)
	for i := 100; i < 600; i++ {
		lines[i] = "host " + publicAddress
	}
	root, base, head := changeRepo(t, map[string]string{"big.txt": text(lines)},
		map[string]string{"big.txt": text(withLine(lines, 900, "the one changed line"))})
	g := givenOf(t, root, base, head)
	g.Context = []Part{{Name: "the lane's brief", Text: strings.Repeat("peer "+publicAddress+"\n", 3000)}}
	sc, err := Screen(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	full := len(sc.res.instr) + len(sc.res.clean)
	// Under the whole request by less than the file and what masking adds to
	// it, and by more than the file alone.
	g.Limit = full - len(text(lines)) - 1700
	sc, err = Screen(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(sc.InPart(), ","); got != "big.txt" {
		t.Fatalf("in part = %q", got)
	}
	if n := len(sc.res.instr) + len(sc.res.clean); n > g.Limit {
		t.Fatalf("the request is %d bytes, over the limit of %d", n, g.Limit)
	}
}
