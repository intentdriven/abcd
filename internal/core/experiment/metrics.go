package experiment

import (
	"context"
	"fmt"
	"slices"

	"github.com/intentdriven/abcd/internal/core/matrix"
)

// metricOffers tries what this machine lets abcd record while the local models
// run; a test sets its own.
var metricOffers = matrix.MetricOffers

// readable refuses an answer that ticks a metric this machine does not give
// abcd, with the reason: a run holds it as missing at every reading, so it is
// never offered. Metrics kept from a path with a local builder are no answer
// where none is local, and are not looked at.
func (h host) readable(ctx context.Context, a answers) error {
	if len(a.Metrics) == 0 {
		return nil
	}
	var models []string
	for _, b := range a.Builders {
		models = append(models, b.Model)
	}
	offers, err := metricOffers(ctx, h.RepoRoot, models)
	if err != nil {
		return fmt.Errorf("what this machine lets abcd record could not be tried: %w", err)
	}
	for _, o := range offers {
		if o.Reason != "" && slices.Contains(a.Metrics, o.Metric) {
			return fmt.Errorf("this machine does not give abcd the metric %s: %s; leave it out", o.Metric, o.Reason)
		}
	}
	return nil
}
