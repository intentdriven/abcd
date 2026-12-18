package machineload

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

// oMLX rounds avg_generation_tps to one decimal, so a long uptime's seconds
// are only known to within a few seconds; a short window then says nothing.
func TestOmlxSpeedWaitsUntilTheWindowOutweighsTheRounding(t *testing.T) {
	o := &omlx{tokens: 1000000, tps: 50.0}
	srv := httptest.NewServer(o)
	defer srv.Close()
	gauge := tokenGauge(func() Server { return Server{URL: srv.URL + "/v1", Cell: "a", Key: NewSecret("made-up-key")} })
	if _, err := gauge(context.Background()); !errors.Is(err, ErrFirstReading) {
		t.Fatalf("the first reading is %v", err)
	}
	// 500 more tokens at a true 40 a second (12.5 s) still round to 50.0.
	o.tokens = 1000500
	if got, err := gauge(context.Background()); err == nil || !strings.Contains(err.Error(), "too little") {
		t.Fatalf("a 12.5 s window after a million tokens reads as %v (%v), want too little", got.Amount, err)
	}
	// The window grows from the reading kept: 200 000 more tokens at 40 a
	// second, 5000 s, the lifetime average then 1 200 500 over 25 012.5 s.
	o.tokens, o.tps = 1200500, 48.0
	got, err := gauge(context.Background())
	if err != nil || got.Amount < 36 || got.Amount > 44 {
		t.Errorf("the wider window reads as %v (%v), want within a tenth of 40", got.Amount, err)
	}
}

func TestOmlxStatusCarriesTheRoundingOfItsSeconds(t *testing.T) {
	got, err := parseStatus([]byte(`{"total_completion_tokens": 1000000, "avg_generation_tps": 50.0}`))
	want := 1000000 * 0.05 / (50.0 * (50.0 - 0.05))
	if err != nil || got.slack < want*0.9999 || got.slack > want*1.0001 {
		t.Errorf("slack reads as %v (%v), want about %v", got.slack, err, want)
	}
	if got, err := parseStatus([]byte(`{"total_completion_tokens": 10, "avg_generation_tps": 0.05}`)); err == nil {
		t.Errorf("a speed of 0.05, all rounding, reads as %+v", got)
	}
}

func TestSpeedOfAServerWithSecondsToTheDigitKeepsItsGrainRule(t *testing.T) {
	was, now := written{tokens: 1000, seconds: 20}, written{tokens: 1500, seconds: 30}
	if v, err := now.speed(was); err != nil || v != 50 {
		t.Errorf("reads as %v (%v)", v, err)
	}
}

func TestTheLoopbackSpellingsTheKeyMayGoTo(t *testing.T) {
	for base, ok := range map[string]bool{
		"http://[::1]:8123/v1":               true,
		"http://[::ffff:127.0.0.1]:8123/v1":  true,
		"http://127.0.0.1:8123/v1":           true,
		"http://localhost:8123/v1":           true,
		"http://LOCALHOST:8123/v1":           false,
		"http://localhost.:8123/v1":          false,
		"http://127.1:8123/v1":               false,
		"http://2130706433:8123/v1":          false,
		"http://0.0.0.0:8123/v1":             false,
		"http://user:pw@192.0.2.1:8123/v1":   false,
		"http://127.0.0.1@192.0.2.1:8123/v1": false,
		"http://user:pw@127.0.0.1:8123/v1":   true,
	} {
		if _, err := localPort(base); (err == nil) != ok {
			t.Errorf("%s: accepted=%v (%v), want %v", base, err == nil, err, ok)
		}
	}
	// The address the key is sent to is the host alone, never the userinfo.
	at, err := pageAt("http://user:pw@127.0.0.1:8123/v1", "/api/status")
	if err != nil || at != "http://127.0.0.1:8123/api/status" {
		t.Errorf("the page is at %q (%v)", at, err)
	}
}

func TestTheKeyOnlyGoesToALoopbackAddressItConnectsTo(t *testing.T) {
	for addr, ok := range map[string]bool{
		"127.0.0.1:80": true, "[::1]:80": true, "[::ffff:127.0.0.1]:80": true,
		"192.0.2.1:80": false, "[2001:db8::1]:80": false, "0.0.0.0:80": false, "nonsense": false,
	} {
		if err := loopbackOnly("tcp", addr, nil); (err == nil) != ok {
			t.Errorf("%s: %v, want allowed=%v", addr, err, ok)
		}
	}
	// A request to a non-loopback address fails at the dial, before anything is sent.
	if _, _, err := get(context.Background(), "http://192.0.2.1:9/metrics", ""); err == nil || !strings.Contains(err.Error(), "not on this machine") {
		t.Errorf("a dial to another machine reads as %v", err)
	}
}

func TestServerNeverPrintsItsKey(t *testing.T) {
	s := Server{URL: "http://127.0.0.1:1/v1", Cell: "a", Key: NewSecret("made-up-secret-key")}
	for _, f := range []string{"%v", "%+v", "%#v", "%s", "%q"} {
		for _, v := range []any{s, &s} {
			if out := fmt.Sprintf(f, v); strings.Contains(out, "made-up-secret-key") {
				t.Errorf("%s prints the key: %s", f, out)
			}
		}
	}
	if out := fmt.Sprintf("%+v", s); !strings.Contains(out, "127.0.0.1") {
		t.Errorf("the address is lost: %s", out)
	}
}

type holdsServer struct{ s Server }

func TestAKeyCannotBePrintedByAnyVerbOrFieldPath(t *testing.T) {
	const key = "made-up-secret-key"
	s := Server{URL: "http://127.0.0.1:1/v1", Cell: "a", Key: NewSecret(key)}
	for _, f := range []string{"%v", "%+v", "%#v", "%s", "%q", "%p", "%d", "%x"} {
		for name, v := range map[string]any{
			"server": s, "server pointer": &s, "key": s.Key, "key pointer": &s.Key,
			"unexported field": holdsServer{s}, "unexported field pointer": &holdsServer{s},
			"slice": []Server{s}, "map": map[string]Server{"a": s},
		} {
			if out := fmt.Sprintf(f, v); strings.Contains(out, key) {
				t.Errorf("%s of %s prints the key: %s", f, name, out)
			}
		}
	}
	if s.Key.Reveal() != key || !s.Key.Equal(NewSecret(key)) || s.Key.Equal(NewSecret("other")) || NewSecret("").IsSet() {
		t.Error("the key is not kept, compared or told as set")
	}
}

func TestServerPrintsItsAddressWithoutUserinfoOrQuery(t *testing.T) {
	s := Server{URL: "http://user:made-up-password@127.0.0.1:8000/v1?token=made-up-token", Cell: "a"}
	out := fmt.Sprintf("%v %+v %#v %s", s, s, s, s)
	for _, leak := range []string{"user", "made-up-password", "made-up-token"} {
		if strings.Contains(out, leak) {
			t.Errorf("the address prints %q: %s", leak, out)
		}
	}
	if !strings.Contains(out, "127.0.0.1:8000/v1") {
		t.Errorf("the address is lost: %s", out)
	}
	if out := fmt.Sprintf("%v", Server{URL: "://made-up-password"}); strings.Contains(out, "made-up-password") {
		t.Errorf("an address that does not read is printed: %s", out)
	}
}
