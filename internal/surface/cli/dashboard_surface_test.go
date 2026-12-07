package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/surface/dashboard"
)

// dashboardHomeFixture is a temp HOME, standing in an unmanaged checkout.
func dashboardHomeFixture(t *testing.T) (home, repo string) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("HOME", home)
	repo = filepath.Join(home, "repo")
	gitInitAt(t, repo)
	t.Chdir(repo)
	return home, repo
}

func exitCode(err error) int {
	var ee *exitError
	if errors.As(err, &ee) {
		return ee.Code
	}
	return -1
}

func TestStatusListsDevicesSeen(t *testing.T) {
	home, _ := dashboardHomeFixture(t)

	// Nothing runs: status says so, and so does the bare verb.
	for _, args := range [][]string{{"dashboard"}, {"dashboard", "status"}} {
		out := string(runCLI(t, args...))
		if !strings.Contains(out, "\n  Not running\n") {
			t.Errorf("%v with nothing running:\n%s", args, out)
		}
	}

	// This test process stands in for the server: the run file names it as
	// the kernel sees it, so status reads it as running.
	if err := dashboard.RecordRunForTest(home, os.Getpid(), "dash.example-tailnet.ts.net", 8080,
		[]string{"100.101.102.103:8080", "[fd7a:115c:a1e0::1]:8080"}, true); err != nil {
		t.Fatal(err)
	}
	first := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	seen := `{"devices":[` +
		`{"device":"tablet","person":"Product Thinker","login":"pt@example.com","first_opened":"` + first.Add(time.Hour).Format(time.RFC3339) + `","last_opened":"` + first.Add(time.Hour).Format(time.RFC3339) + `"},` +
		`{"device":"phone","person":"Product Thinker","login":"pt@example.com","first_opened":"` + first.Format(time.RFC3339) + `","last_opened":"` + first.Format(time.RFC3339) + `"},` +
		`{"device":"laptop\u001b[31m","person":"Guest\u202e","login":"guest@example.com","first_opened":"` + first.Add(2*time.Hour).Format(time.RFC3339) + `","last_opened":"` + first.Add(2*time.Hour).Format(time.RFC3339) + `"}` +
		`]}`
	if err := os.WriteFile(abcdhome.Path(home, "dashboard", "seen.json"), []byte(seen), 0o600); err != nil {
		t.Fatal(err)
	}

	bare := string(runCLI(t, "dashboard", "status"))
	for _, want := range []string{"\n  abcd dashboard running since ", "\n  3 devices\n", "\n  http://dash.example-tailnet.ts.net:8080\n", "Run abcd dashboard --list"} {
		if !strings.Contains(bare, want) {
			t.Errorf("status does not say %q:\n%s", want, bare)
		}
	}
	out := string(runCLI(t, "dashboard", "status", "--list"))
	for _, want := range []string{"http://dash.example-tailnet.ts.net:8080", "100.101.102.103:8080", "[fd7a:115c:a1e0::1]:8080", "Product Thinker (pt@example.com)", "phone", "tablet", "guest@example.com"} {
		if !strings.Contains(out, want) {
			t.Errorf("status --list does not say %q:\n%s", want, out)
		}
	}
	if strings.Index(out, "phone") > strings.Index(out, "tablet") {
		t.Errorf("devices are not listed in the order they first opened it:\n%s", out)
	}
	if strings.ContainsAny(out+bare, "\x1b\u202e") {
		t.Errorf("a device or person name reached the terminal unsanitised:\n%q", out)
	}

	var st dashboard.Status
	if err := json.Unmarshal(runCLI(t, "dashboard", "status", "--json"), &st); err != nil {
		t.Fatal(err)
	}
	if !st.Running || len(st.Devices) != 3 || st.Devices[0].Device != "phone" || st.URL != "http://dash.example-tailnet.ts.net:8080" {
		t.Errorf("--json status = %+v", st)
	}
}

// TestStatusMarksTheOwnersDevices: status marks each device the server
// checked as this computer's own Tailscale user's (by stable user id, D22),
// in the text and under `owner` in --json, and reads that mark from what the
// server recorded: it asks Tailscale nothing (a fake on PATH logs any call).
// Two devices under one login, one of them another person's, are told apart.
// When start could not read this computer's own user, status says that no
// device is marked and why.
func TestStatusMarksTheOwnersDevices(t *testing.T) {
	home, _ := dashboardHomeFixture(t)
	bin := t.TempDir()
	calls := filepath.Join(bin, "calls.log")
	if err := os.WriteFile(filepath.Join(bin, "tailscale"), []byte("#!/bin/sh\nprintf '%s\\n' \"$*\" >> \""+calls+"\"\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	first := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC).Format(time.RFC3339)
	seenWith := func(phoneOwner bool) string {
		mark := ""
		if phoneOwner {
			mark = `"owner":true,`
		}
		return `{"devices":[` +
			`{"device":"phone","person":"Product Thinker","login":"pt@example.com",` + mark + `"first_opened":"` + first + `","last_opened":"` + first + `"},` +
			`{"device":"laptop","person":"Product Thinker","login":"pt@example.com","first_opened":"` + first + `","last_opened":"` + first + `"}` +
			`]}`
	}
	// With this computer's user unread, the server marks no device.
	for _, known := range []bool{true, false} {
		seen := seenWith(known)
		if err := dashboard.RecordRunForTest(home, os.Getpid(), "dash.example-tailnet.ts.net", 8080, []string{"100.101.102.103:8080"}, known); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abcdhome.Path(home, "dashboard", "seen.json"), []byte(seen), 0o600); err != nil {
			t.Fatal(err)
		}
		out := string(runCLI(t, "dashboard", "status", "--list"))
		lines := strings.Split(out, "\n")
		var phone, laptop string
		for _, l := range lines {
			switch {
			case strings.HasPrefix(l, "  phone "):
				phone = l
			case strings.HasPrefix(l, "  laptop "):
				laptop = l
			}
		}
		if strings.Contains(phone, " owner ") != known {
			t.Errorf("owner known %v: the phone's owner mark is not %v:\n%s", known, known, out)
		}
		if strings.Contains(laptop, "owner") {
			t.Errorf("owner known %v: another person's device under the same login is marked:\n%s", known, out)
		}
		unread := "! Owner not read at start"
		if bare := string(runCLI(t, "dashboard", "status")); strings.Contains(bare, unread) == known {
			t.Errorf("owner known %v: bare status says %q %v:\n%s", known, unread, !known, bare)
		}
		if strings.Contains(out, unread) == known {
			t.Errorf("owner known %v: status says %q %v:\n%s", known, unread, !known, out)
		}

		var st dashboard.Status
		if err := json.Unmarshal(runCLI(t, "dashboard", "status", "--json"), &st); err != nil {
			t.Fatal(err)
		}
		if st.OwnerKnown != known || len(st.Devices) != 2 || st.Devices[0].Owner != known || st.Devices[1].Owner {
			t.Errorf("owner known %v: --json status = %+v", known, st)
		}
	}
	if data, err := os.ReadFile(calls); err == nil {
		t.Errorf("status ran tailscale: %s", data)
	}
}

func TestDashboardStartRefusals(t *testing.T) {
	_, _ = dashboardHomeFixture(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"dashboard", "start", "--port", "0"}, "is not a port"},
		{[]string{"dashboard", "start", "--port", "70000"}, "is not a port"},
		{[]string{"dashboard", "start"}, "not one abcd manages"},
	} {
		_, err := runCLIErr(t, c.args...)
		if exitCode(err) != 2 || err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v = %v (exit %d), want exit 2 saying %q", c.args, err, exitCode(err), c.want)
		}
	}
	// Outside any checkout, start refuses too.
	t.Chdir(t.TempDir())
	if _, err := runCLIErr(t, "dashboard", "start"); exitCode(err) != 2 {
		t.Errorf("start outside a checkout = %v, want exit 2", err)
	}
}

func TestDashboardServeIsHiddenAndRefusesWithoutStart(t *testing.T) {
	root := NewRootCommand()
	serve, _, err := root.Find([]string{"dashboard", "serve"})
	if err != nil || serve.Name() != "serve" {
		t.Fatalf("no dashboard serve: %v", err)
	}
	if !serve.Hidden {
		t.Error("dashboard serve is listed: only start runs it")
	}
	_, err = runCLIErr(t, "dashboard", "serve")
	if exitCode(err) != 2 || !strings.Contains(err.Error(), "started only by `abcd dashboard start`") {
		t.Errorf("serve run directly = %v, want the exit-2 refusal", err)
	}
}

func TestDashboardStopWithNothingRunning(t *testing.T) {
	_, _ = dashboardHomeFixture(t)
	if out := string(runCLI(t, "dashboard", "stop")); !strings.Contains(out, "not running; nothing to stop") {
		t.Errorf("stop with nothing running:\n%s", out)
	}
}
