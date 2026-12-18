package machineload

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// tokens.go reads how fast a model writes from the server that runs it. A speed
// needs two counts the server itself keeps, the tokens it has written and the
// time it spent writing them, and their growth between two readings.
// llama-server keeps both at GET /metrics when it is started with --metrics
// (tools/server/README.md and server-context.cpp at its build b9860, read
// 2026-12-16): llamacpp:tokens_predicted_total and
// llamacpp:tokens_predicted_seconds_total, each raised as an answer ends. The
// servers that keep no such pair give no speed: Ollama and mlx_lm.server say
// nothing of it, and oMLX (0.8.6) gives one average over everything it has
// served since it started, which is no reading of now.
//
// The server is asked on this machine alone, through no proxy, following no
// redirect and with no key: one that wants a key for it is said to.

// maxMetricsBytes bounds what is read of a server's answer.
const maxMetricsBytes = 1 << 20

// ErrFirstReading is a speed not told because it takes two readings of the
// server and this was the first: the server does keep the counts.
var ErrFirstReading = errors.New("a speed takes two readings of the model server, and this is the first")

// Server is the model server a local try uses.
type Server struct {
	// URL is the base URL its models are served under; "" is no server.
	URL string
	// Cell is the builder whose try uses it.
	Cell string
}

var errNoServer = errors.New("no try on a local model was running")

var metricsClient = &http.Client{
	Transport:     &http.Transport{Proxy: nil, DisableKeepAlives: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// written is what a server has written so far, and in how many seconds.
type written struct{ tokens, seconds float64 }

// parseWritten reads the two counts from a server's metrics.
func parseWritten(text string) (written, error) {
	read := func(name string) (float64, bool) {
		for line := range strings.Lines(text) {
			if f := strings.Fields(line); len(f) == 2 && f[0] == name {
				v, err := strconv.ParseFloat(f[1], 64)
				return v, err == nil && v >= 0 && !math.IsInf(v, 0)
			}
		}
		return 0, false
	}
	tokens, ok := read("llamacpp:tokens_predicted_total")
	seconds, also := read("llamacpp:tokens_predicted_seconds_total")
	if !ok || !also {
		return written{}, errors.New("the model server does not say how many tokens it has written and in what time")
	}
	return written{tokens, seconds}, nil
}

// readWritten asks the server at base, the URL its models are served under.
func readWritten(ctx context.Context, base string) (written, error) {
	if _, err := localPort(base); err != nil {
		return written{}, err
	}
	u, err := url.Parse(base)
	if err != nil {
		return written{}, errors.New("the model server's address does not read")
	}
	at := (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/v1") + "/metrics"}).String()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, at, nil)
	if err != nil {
		return written{}, errors.New("the model server's address does not read")
	}
	resp, err := metricsClient.Do(req)
	if err != nil {
		var u *url.Error
		if errors.As(err, &u) {
			err = u.Err
		}
		return written{}, fmt.Errorf("the model server does not answer: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return written{}, errors.New("the model server tells its speed only with a key, and abcd asks with none")
	default:
		return written{}, fmt.Errorf("the model server does not tell its speed (HTTP %d; llama-server does when started with --metrics)", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxMetricsBytes))
	if err != nil {
		return written{}, fmt.Errorf("the model server's answer was cut short: %w", err)
	}
	return parseWritten(string(raw))
}

// grain is the step v is printed in: the server writes six digits of a count.
func grain(v float64) float64 {
	if v <= 0 {
		return 0
	}
	return math.Pow(10, math.Floor(math.Log10(v))-5)
}

// speed is how fast the model wrote between was and now. It answers none where
// no answer ended between them, or where so little was written that the six
// digits of a count do not tell it to within about a tenth.
func (now written) speed(was written) (float64, error) {
	tokens, seconds := now.tokens-was.tokens, now.seconds-was.seconds
	switch {
	case tokens == 0 && seconds == 0:
		return 0, errors.New("the model finished no answer since the reading before")
	case seconds <= 0 || tokens < 10*grain(now.tokens) || seconds < 10*grain(now.seconds):
		return 0, errors.New("the model wrote too little since the reading before to tell its speed")
	}
	return tokens / seconds, nil
}

// tokenGauge is the gauge of TokensPerSecond. It keeps what the server had
// written at the last reading that told a speed, so it is asked by one recorder
// at a time, which asks it once at a time. A server started again, or another
// one, counts from a new beginning, and so does another cell on the same server,
// whose first reading may hold the last answer of the one before.
func tokenGauge(server func() Server) Gauge {
	var of Server
	var was written
	known := false
	return func(ctx context.Context) (Value, error) {
		s := server()
		if s.URL == "" {
			return Value{}, errNoServer
		}
		now, err := readWritten(ctx, s.URL)
		if err != nil {
			return Value{}, err
		}
		if !known || of != s || now.tokens < was.tokens || now.seconds < was.seconds {
			of, was, known = s, now, true
			return Value{}, ErrFirstReading
		}
		v, err := now.speed(was)
		if err != nil {
			return Value{}, err
		}
		was = now
		return Value{Amount: v}, nil
	}
}
