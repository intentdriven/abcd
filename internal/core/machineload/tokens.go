package machineload

import (
	"context"
	"encoding/json"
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
// llamacpp:tokens_predicted_seconds_total, each raised as an answer ends.
// oMLX (0.8.6rc2, verified 2026-12-17) answers 404 there but keeps its status
// page at GET /api/status, which takes the server's key and carries
// total_completion_tokens and avg_generation_tps, the tokens over the seconds
// spent writing them; the seconds are recovered as tokens over that average, and
// the growth between two readings is the speed now, not since the server
// started. The average is rounded to one decimal, so a reading over a short
// window late in a long uptime may be off by about a tenth. Ollama and
// mlx_lm.server say nothing of their speed.
//
// The server is asked on this machine alone, through no proxy and following no
// redirect. The metrics page is asked with no key. The status page is asked with
// the key the route holds, sent to a loopback address alone, and the key is
// never put in a message.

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
	// Key is the server's API key as the local route holds it, "" where none is
	// set. It goes to a loopback address alone, as oMLX's status page asks, and
	// is never printed.
	Key string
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

// pageAt is the address of a page of the server at base, under the root its
// OpenAI-compatible endpoints sit below.
func pageAt(base, page string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", errors.New("the model server's address does not read")
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/v1") + page}).String(), nil
}

// get asks one page of the server, with the key as a bearer token where key is
// not "" and the server is on this machine. It answers the status and, for a
// 200, the body.
func get(ctx context.Context, at, key string) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, at, nil)
	if err != nil {
		return 0, nil, errors.New("the model server's address does not read")
	}
	if key != "" {
		if !onThisMachine(req.URL.Hostname()) {
			return 0, nil, errors.New("the model server's address is not on this machine")
		}
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := metricsClient.Do(req)
	if err != nil {
		var u *url.Error
		if errors.As(err, &u) {
			err = u.Err
		}
		return 0, nil, fmt.Errorf("the model server does not answer: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, nil, nil
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxMetricsBytes))
	if err != nil {
		return 0, nil, fmt.Errorf("the model server's answer was cut short: %w", err)
	}
	return resp.StatusCode, raw, nil
}

// parseStatus reads oMLX's status page: the tokens written and, from their
// average speed, the seconds spent writing them.
func parseStatus(raw []byte) (written, error) {
	var page struct {
		Tokens *float64 `json:"total_completion_tokens"`
		TPS    *float64 `json:"avg_generation_tps"`
	}
	if err := json.Unmarshal(raw, &page); err != nil || page.Tokens == nil || page.TPS == nil {
		return written{}, errors.New("the model server does not say how many tokens it has written and in what time")
	}
	tokens, tps := *page.Tokens, *page.TPS
	switch {
	case math.IsNaN(tokens) || math.IsInf(tokens, 0) || tokens < 0 || math.IsNaN(tps) || math.IsInf(tps, 0) || tps < 0:
		return written{}, errors.New("the model server does not say how many tokens it has written and in what time")
	case tokens == 0:
		return written{}, nil
	case tps == 0:
		return written{}, errors.New("the model server does not say how many tokens it has written and in what time")
	}
	return written{tokens, tokens / tps}, nil
}

// readWritten asks the server at base, the URL its models are served under:
// llama-server's metrics page first, then oMLX's status page with key.
func readWritten(ctx context.Context, base, key string) (written, error) {
	if _, err := localPort(base); err != nil {
		return written{}, err
	}
	at, err := pageAt(base, "/metrics")
	if err != nil {
		return written{}, err
	}
	status, raw, err := get(ctx, at, "")
	if err != nil {
		return written{}, err
	}
	if status == http.StatusOK {
		return parseWritten(string(raw))
	}
	if at, err = pageAt(base, "/api/status"); err != nil {
		return written{}, err
	}
	if status, raw, err = get(ctx, at, key); err != nil {
		return written{}, err
	}
	switch status {
	case http.StatusOK:
		return parseStatus(raw)
	case http.StatusUnauthorized, http.StatusForbidden:
		if key == "" {
			return written{}, errors.New("the model server's speed is not available: oMLX tells its speed on its status page only with the server's key, and this route holds none")
		}
		return written{}, errors.New("the model server's speed is not available: oMLX did not accept the key this route holds on its status page")
	}
	return written{}, fmt.Errorf("the model server's speed is not available (HTTP %d): oMLX tells its speed on its status page, with the server's key, in a version that has it", status)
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
		now, err := readWritten(ctx, s.URL, s.Key)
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
