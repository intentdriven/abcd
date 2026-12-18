package experiment

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/matrix"
)

// offering has the machine give every metric but the power.
func offering(t *testing.T, err error) (asked *[][]string) {
	t.Helper()
	asked = new([][]string)
	was := metricOffers
	t.Cleanup(func() { metricOffers = was })
	metricOffers = func(_ context.Context, _ string, models []string) ([]matrix.MetricOffer, error) {
		*asked = append(*asked, models)
		return []matrix.MetricOffer{{Metric: matrix.MetricGPUUse}, {Metric: matrix.MetricPowerDraw, Reason: "only to an administrator"}}, err
	}
	return asked
}

// TestAMetricThisMachineDoesNotGiveIsRefused: one ticked all the same ends the
// preparing with its reason before a lab is made, and one it gives does not.
func TestAMetricThisMachineDoesNotGiveIsRefused(t *testing.T) {
	_, h := machine(t)
	asked := offering(t, nil)
	a := chosen()
	a.Builders = localBuilders("a", "b")
	a.Metrics = []matrix.Metric{matrix.MetricGPUUse, matrix.MetricPowerDraw}
	_, err := Prepare(context.Background(), h, a)
	if err == nil || !strings.Contains(err.Error(), "power_draw") || !strings.Contains(err.Error(), "only to an administrator") || len(labs(t, h.Home)) != 0 {
		t.Errorf("a metric this machine does not give: %v, with the labs %v", err, labs(t, h.Home))
	}
	if len(*asked) != 1 || !slices.Equal((*asked)[0], []string{"local/a", "local/b"}) {
		t.Errorf("the metrics are tried for %v", *asked)
	}
	a.Metrics = a.Metrics[:1]
	if err := h.readable(context.Background(), a); err != nil {
		t.Errorf("a metric this machine gives is refused: %v", err)
	}
	a.Metrics = nil
	if err := h.readable(context.Background(), a); err != nil || len(*asked) != 2 {
		t.Errorf("with nothing ticked the machine is tried %d times (%v)", len(*asked), err)
	}
	offering(t, errors.New("no configuration"))
	a.Metrics = []matrix.Metric{matrix.MetricGPUUse}
	if err := h.readable(context.Background(), a); err == nil || !strings.Contains(err.Error(), "no configuration") {
		t.Errorf("a machine that could not be tried reads as %v", err)
	}
}
