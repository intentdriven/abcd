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

// Metrics is every metric the Metrics step lists for builders, each a model's
// route, with why this machine does not give it, "" for one it was read for;
// none where no builder is local.
func (h Host) Metrics(ctx context.Context, builders []string) ([]matrix.MetricOffer, error) {
	offers, err := metricOffers(ctx, h.RepoRoot, builders)
	if err != nil {
		return nil, fmt.Errorf("what this machine lets abcd record could not be tried: %w", err)
	}
	return offers, nil
}

// MetricsForTest has this machine give every metric but those of missing, each
// with its reason, and reads nothing to say so.
func MetricsForTest(missing map[matrix.Metric]string) {
	metricOffers = func(context.Context, string, []string) ([]matrix.MetricOffer, error) {
		var out []matrix.MetricOffer
		for _, m := range []matrix.Metric{matrix.MetricGPUUse, matrix.MetricGPUMemory, matrix.MetricServerMemory, matrix.MetricFreeMemory,
			matrix.MetricSwap, matrix.MetricCPULoad, matrix.MetricTokensPerSecond, matrix.MetricPowerDraw} {
			out = append(out, matrix.MetricOffer{Metric: m, Reason: missing[m]})
		}
		return out, nil
	}
}

// readable refuses an answer that ticks a metric this machine does not give
// abcd, with the reason: a run holds it as missing at every reading, so it is
// never offered. Metrics kept from a path with a local builder are no answer
// where none is local, and are not looked at.
func (h Host) readable(ctx context.Context, a Answers) error {
	if len(a.Metrics) == 0 {
		return nil
	}
	var models []string
	for _, b := range a.Builders {
		models = append(models, b.Model)
	}
	offers, err := h.Metrics(ctx, models)
	if err != nil {
		return err
	}
	for _, o := range offers {
		if o.Reason != "" && slices.Contains(a.Metrics, o.Metric) {
			return fmt.Errorf("this machine does not give abcd the metric %s: %s; leave it out", o.Metric, o.Reason)
		}
	}
	return nil
}
