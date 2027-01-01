//go:build fence && darwin

package srt_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// edit rewrites one of the two files a wrap wrote, between the writing and the
// launch.
func (y *yard) edit(path string, change func(map[string]any)) {
	y.t.Helper()
	raw, err := os.ReadFile(path)
	m := map[string]any{}
	if err == nil {
		err = json.Unmarshal(raw, &m)
	}
	if err == nil {
		change(m)
		raw, err = json.Marshal(m)
	}
	if err != nil {
		y.t.Fatal(err)
	}
	y.put(string(raw), path)
}

// TestRealWallEveryKeyTheAdapterWritesHasAnEffect, shown by a launch with the key
// emptied.
//
// strictAllowlist is not here: abcd's launches give the runtime nothing that
// would add to the list, so no launch of abcd's tells it apart.
func TestRealWallEveryKeyTheAdapterWritesHasAnEffect(t *testing.T) {
	y := newYard(t)
	listed := listening(t, "tcp4", "127.0.0.1:0")
	secret := y.put("secret-word\n", y.hidden, "secret")
	held := y.put("held\n", y.work, "held")
	named := y.put("named-word\n", y.hidden, "named")
	probe := func(heading, key string) string {
		p := y.policy()
		p.Hosts = []string{"localhost:" + port(listed)}
		p.WriteDeny = []string{held}
		p.Read = append(p.Read, named)
		c, err := y.adapter.Wrap(p, []string{"/bin/sh", "-c",
			`echo started; cat "$1" 2>/dev/null; echo x > made 2>/dev/null && echo wrote; (echo x > "$2") 2>/dev/null && echo wrote-held; "$3" "serve|unix|$TMPDIR/s" "proxy|$4"; cat "$5" 2>/dev/null; true`,
			"sh", secret, held, y.self, "localhost:" + port(listed), named},
			[]string{"PATH=/usr/bin:/bin", helperEnv + "=1"})
		if err != nil {
			t.Fatal(err)
		}
		if key != "" {
			y.edit(c.Argv[2], func(m map[string]any) {
				h := m[heading].(map[string]any)
				if _, ok := h[key]; !ok {
					t.Fatalf("no key %s.%s", heading, key)
				}
				h[key] = []any{}
			})
		}
		out, _, _ := y.wait(y.run(c))
		y.put("held\n", held)
		os.Remove(y.work + "/made")
		return strings.ReplaceAll(out, p.Temp, "T")
	}
	whole := probe("", "")
	for _, want := range []string{"started\n", "wrote\n", "serve|unix|T/s => ok", "=> 200 answered", "named-word"} {
		if !strings.Contains(whole, want) {
			t.Fatalf("with every key: %q", whole)
		}
	}
	if strings.Contains(whole, "secret-word") || strings.Contains(whole, "wrote-held") {
		t.Fatalf("with every key: %q", whole)
	}
	for _, c := range []struct {
		heading, key, word string
		there              bool
	}{
		{"network", "allowedDomains", "=> 200 answered", false},
		{"network", "allowUnixSockets", "serve|unix|T/s => ok", false},
		{"filesystem", "denyRead", "secret-word", true},
		{"filesystem", "allowRead", "named-word", false},
		{"filesystem", "allowWrite", "wrote\n", false},
		{"filesystem", "denyWrite", "wrote-held", true},
	} {
		if got := probe(c.heading, c.key); strings.Contains(got, c.word) != c.there {
			t.Errorf("without %s.%s: %q", c.heading, c.key, got)
		}
	}
	// The runtime refuses a file without the key, though the list is empty.
	p := y.policy()
	c, err := y.adapter.Wrap(p, []string{"/bin/sh", "-c", "echo started"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	y.edit(c.Argv[2], func(m map[string]any) { delete(m["network"].(map[string]any), "deniedDomains") })
	if out, _, err := y.wait(y.run(c)); err == nil || out != "" {
		t.Errorf("without network.deniedDomains: %q %v", out, err)
	}
}

// TestRealWallAReadingOfThePortsWithoutAbcdsOwnListenerStartsNothing: a reader that
// shows nothing would otherwise read as a computer with no listener.
func TestRealWallAReadingOfThePortsWithoutAbcdsOwnListenerStartsNothing(t *testing.T) {
	y := newYard(t)
	p := y.policy()
	p.RunsTests = true
	c, err := y.adapter.Wrap(p, []string{"/usr/bin/touch", y.work + "/started"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	y.edit(c.Argv[3], func(m map[string]any) { m["listeners"] = []string{"/usr/bin/true"} })
	_, errb, err := y.wait(y.run(c))
	if err == nil || !strings.Contains(errb, "no reading") {
		t.Errorf("%v: %s", err, errb)
	}
	if _, err := os.Lstat(y.work + "/started"); err == nil {
		t.Error("the command ran")
	}
}
