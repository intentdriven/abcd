package landreview

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/embargo"
)

// shrink is what shrunk divides the sizes by, and a case that crosses one
// divides its own text by.
const shrink = 32

// shrunk sets the sizes a reading is held to, and the embargo check's own, to
// a thirty-second of themselves for the length of the test. Each stands to the
// others as it does at full size, so a case that crosses one crosses it with a
// thirty-second of the text.
func shrunk(t *testing.T) {
	t.Helper()
	whole, printed, one, check := materialLimit, printLimit, textLimit, checkEmbargo
	t.Cleanup(func() { materialLimit, printLimit, textLimit, checkEmbargo = whole, printed, one, check })
	materialLimit, printLimit, textLimit = whole/shrink, printed/shrink, one/shrink
	// The check holds its own limit, so it is stood in front of at the smaller
	// one: a longer text is refused with nothing checked, as the check refuses
	// one over its limit (TestTheEmbargoCheckRefusesATextOverItsLimit).
	checkEmbargo = func(ctx context.Context, req embargo.CheckRequest) (embargo.CheckResult, error) {
		if i := slices.IndexFunc(req.Texts, func(s string) bool { return len(s) > textLimit }); i >= 0 {
			return embargo.CheckResult{}, fmt.Errorf("held text %d of the check is over the check's limit; nothing was checked", i+1)
		}
		return check(ctx, req)
	}
}

// Outside a case that shrunk sets smaller, a reading is held to these sizes.
func TestAReadingIsHeldToTheDeclaredSizes(t *testing.T) {
	if materialLimit != 900_000 || printLimit != 200*1024 || textLimit != 1<<20 || embargo.MaxTextBytes != 1<<20 {
		t.Fatalf("whole %d, printed in full %d, one text %d", materialLimit, printLimit, textLimit)
	}
}

// The check a reading asks refuses a text over the size the reading cuts to,
// with nothing checked: what shrunk's stand-in does at its smaller size.
func TestTheEmbargoCheckRefusesATextOverItsLimit(t *testing.T) {
	root, _, _ := changeRepo(t, nil, map[string]string{"b.txt": "plain\n"})
	res, err := checkEmbargo(context.Background(), embargo.CheckRequest{Home: t.TempDir(), RepoRoot: root,
		Texts: []string{strings.Repeat("x", textLimit+1)}})
	if err == nil || !strings.Contains(err.Error(), "limit; nothing was checked") || res.Commits != 0 || res.Files != 0 {
		t.Fatalf("a text over the limit: %+v, %v", res, err)
	}
}
