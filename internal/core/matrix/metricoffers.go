package matrix

// metricoffers.go says which metrics this machine gives abcd, by reading each
// once (spc-2612160118357936 step 17), so a person is never asked to tick one
// that the run would only store as missing.

import (
	"context"
	"errors"
	"net"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// MetricOffer is a metric an experiment may record and, where this machine does
// not give it, why.
type MetricOffer struct {
	Metric Metric
	// Reason is "" for a metric that was read.
	Reason string
}

// offerWithin bounds the one reading of a metric before it is offered.
const offerWithin = 10 * time.Second

// errNoGauge is a metric machineload has no gauge of.
var errNoGauge = errors.New("this abcd has no way to read it")

// gaugesOf is machineload.Gauges, or a test's stand-in for it.
type gaugesOf func(machineload.Tool, func() machineload.Server) map[Metric]machineload.Gauge

// modelServer is where a local model is served, and whether abcd starts it.
type modelServer struct {
	url     string
	started bool
}

// MetricOffers reads each metric once, as a run whose builders are models, each
// a provider/model route, would, and answers all of them in the order a person
// is shown them; none where no model is local, since nobody is asked then. A
// metric of the model server is offered where the server of any of the models
// gives it: a try on another has it missing, with the reason. The server abcd
// starts for a model is not up yet, so its memory is tried on abcd's own
// process, read by the same tools, and its speed, which only the server can
// tell, is not offered.
func MetricOffers(ctx context.Context, repoRoot string, models []string) ([]MetricOffer, error) {
	servers, err := serversOf(repoRoot, models)
	if err != nil || len(servers) == 0 {
		return nil, err
	}
	box := &toolbox{ctx: ctx, backstop: time.Duration(2*len(servers)*len(metrics)) * offerWithin}
	defer box.close()
	return offersOf(ctx, servers, box.run, machineload.Gauges)
}

// serversOf is the server of each of models that is local, each once.
func serversOf(repoRoot string, models []string) ([]modelServer, error) {
	roots, _ := layered.RootsFor(repoRoot)
	api, err := oracle.LoadAPI(roots)
	if err != nil {
		return nil, err
	}
	cfg, err := runner.Load(roots)
	if err != nil {
		return nil, err
	}
	var out []modelServer
	for _, m := range models {
		base := localBase(api, m)
		if base == "" {
			continue
		}
		_, started := cfg.LocalServer(m)
		if s := (modelServer{base, started}); !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out, nil
}

// localBase is the base URL the route model is served under where that is on
// this machine, "" where it is not.
func localBase(api *oracle.APIConfig, model string) string {
	provider, _, _ := strings.Cut(model, "/")
	p, ok := api.Provider(provider)
	if _, err := serverAddr(p.BaseURL); !ok || err != nil {
		return ""
	}
	return p.BaseURL
}

// offersOf is MetricOffers over servers, through run and gauges.
func offersOf(ctx context.Context, servers []modelServer, run machineload.Tool, gauges gaugesOf) ([]MetricOffer, error) {
	own := ""
	if slices.ContainsFunc(servers, func(s modelServer) bool { return s.started }) {
		// abcd's own process stands at an address of its own for the server it
		// has not started, so the try goes the whole way a reading does.
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
		defer l.Close()
		own = "http://" + l.Addr().String()
	}
	var out []MetricOffer
	for _, m := range metrics {
		ask := servers
		if m != MetricServerMemory && m != MetricTokensPerSecond {
			ask = servers[:1]
		}
		o := MetricOffer{Metric: m}
		for _, s := range ask {
			if o.Reason = tryMetric(ctx, m, s, own, run, gauges); o.Reason == "" {
				break
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, nil
}

// tryMetric reads m once beside the server s, with own the address of abcd's own
// process, and answers why it does not read, "" where it does.
func tryMetric(ctx context.Context, m Metric, s modelServer, own string, run machineload.Tool, gauges gaugesOf) string {
	if s.started {
		if m == MetricTokensPerSecond {
			return "abcd starts this model's server only as its tries begin, so whether it tells its speed cannot be tried before"
		}
		s.url = own
	}
	gauge := gauges(run, func() machineload.Server { return machineload.Server{URL: s.url} })[m]
	if gauge == nil {
		return errNoGauge.Error()
	}
	ctx, cancel := context.WithTimeout(ctx, offerWithin)
	defer cancel()
	if _, err := gauge(ctx); err != nil && !errors.Is(err, machineload.ErrFirstReading) {
		return clipTo(termsafe.SanitizeLine(err.Error()), maxReasonBytes)
	}
	return ""
}
