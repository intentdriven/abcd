package matrix

// metricoffers.go says which metrics this machine gives abcd, by reading each
// once (spc-2612160118357936 step 17), so a person is never asked to tick one
// that the run would only store as missing.

import (
	"context"
	"errors"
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

// beforeUpOf is machineload.ServerMemoryBeforeUp, or a test's stand-in for it:
// whether the memory of a server abcd has not started yet could be read here.
type beforeUpOf func(context.Context, machineload.Tool, machineload.Server) error

// modelServer is where a local model is served, and whether abcd starts it.
type modelServer struct {
	url     string
	started bool
	// key is the key the route holds for the server, none where it holds none;
	// it is sent to the server's loopback address alone and cannot be printed.
	key machineload.Secret
}

// MetricOffers reads each metric once, as a run whose builders are models, each
// a provider/model route, would, and answers all of them in the order a person
// is shown them; none where no model is local, since nobody is asked then. A
// metric of the model server is offered where the server of any of the models
// gives it: a try on another has it missing, with the reason. The server abcd
// starts for a model is not up yet, so whether its memory can be read is asked
// of machineload (ServerMemoryBeforeUp), which tries the tools on the server's
// own address and, where nothing listens there, on abcd's own process; its
// speed, which only the server can tell, is not offered. Nothing read is
// recorded, and no listener is opened.
func MetricOffers(ctx context.Context, repoRoot string, models []string) ([]MetricOffer, error) {
	servers, err := serversOf(repoRoot, models)
	if err != nil || len(servers) == 0 {
		return nil, err
	}
	box := &toolbox{ctx: ctx, backstop: time.Duration(2*len(servers)*len(metrics)) * offerWithin}
	defer box.close()
	return offersOf(ctx, servers, box.run, machineload.Gauges, machineload.ServerMemoryBeforeUp)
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
		if s := (modelServer{base, started, localKey(api, m)}); !slices.ContainsFunc(out, func(o modelServer) bool {
			return o.url == s.url && o.started == s.started && o.key.Equal(s.key)
		}) {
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

// localKey is the key the route model holds for its server, none where it holds
// none or the store does not give it: the speed is then asked without it, and
// says so.
func localKey(api *oracle.APIConfig, model string) machineload.Secret {
	if localBase(api, model) == "" {
		return machineload.Secret{}
	}
	provider, _, _ := strings.Cut(model, "/")
	key, err := api.LocalProviderKey(nil, provider)
	if err != nil {
		return machineload.Secret{}
	}
	return machineload.NewSecret(key)
}

// offersOf is MetricOffers over servers, through run, gauges and beforeUp.
func offersOf(ctx context.Context, servers []modelServer, run machineload.Tool, gauges gaugesOf, beforeUp beforeUpOf) ([]MetricOffer, error) {
	var out []MetricOffer
	for _, m := range metrics {
		ask := servers
		if m != MetricServerMemory && m != MetricTokensPerSecond {
			ask = servers[:1]
		}
		o := MetricOffer{Metric: m}
		for _, s := range ask {
			if o.Reason = tryMetric(ctx, m, s, run, gauges, beforeUp); o.Reason == "" {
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

// tryMetric reads m once beside the server s and answers why it does not read,
// "" where it does. The memory of a server abcd starts, which is not up yet, is
// asked of beforeUp.
func tryMetric(ctx context.Context, m Metric, s modelServer, run machineload.Tool, gauges gaugesOf, beforeUp beforeUpOf) string {
	if s.started && m == MetricTokensPerSecond {
		return "abcd starts this model's server only as its tries begin, so whether it tells its speed cannot be tried before"
	}
	ctx, cancel := context.WithTimeout(ctx, offerWithin)
	defer cancel()
	if s.started && m == MetricServerMemory {
		if err := beforeUp(ctx, run, machineload.Server{URL: s.url}); err != nil {
			return clipTo(termsafe.SanitizeLine(err.Error()), maxReasonBytes)
		}
		return ""
	}
	gauge := gauges(run, func() machineload.Server { return machineload.Server{URL: s.url, Key: s.key} })[m]
	if gauge == nil {
		return errNoGauge.Error()
	}
	if _, err := gauge(ctx); err != nil && !errors.Is(err, machineload.ErrFirstReading) {
		return clipTo(termsafe.SanitizeLine(err.Error()), maxReasonBytes)
	}
	return ""
}
