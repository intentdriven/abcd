package changelog

import (
	"context"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/core/forgerepo"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// originAskTimeout bounds asking git where origin is. A test shortens it.
var originAskTimeout = 30 * time.Second

// originOf answers where root's origin is, asking git the first time only, so
// one derivation asks once, and not at all where no record holds an address.
func originOf(root string) func() (string, error) {
	return sync.OnceValues(func() (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), originAskTimeout)
		defer cancel()
		return gitutil.OriginURL(ctx, root)
	})
}

// originReports is the addresses of a record's reported_in that lie in the
// repository origin names (itd-2612251109551385), the ones a release
// acknowledges, and why an address was not read, "" where each was: the rule
// the field fails, that git did not say where origin is, or that origin's host
// is an ssh alias, which leaves the address uncompared. An address of another
// repository, and every one where there is no origin, counts as none: the
// record still reads, and its line is composed without a link. origin is asked
// only for a record that carries an address.
func originReports(originURL func() (string, error), lines []string) ([]string, string) {
	addrs, err := forgerepo.RecordReports(lines)
	if err != nil {
		return nil, err.Error()
	}
	if len(addrs) == 0 {
		return nil, ""
	}
	origin, err := originURL()
	if err != nil {
		return nil, err.Error() + ", so its address could not be compared with it"
	}
	here, err := forgerepo.ReportsHere(addrs, origin)
	if err != nil {
		return here, err.Error()
	}
	return here, ""
}
