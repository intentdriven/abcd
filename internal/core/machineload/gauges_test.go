package machineload

import (
	"context"
	"encoding/hex"
	"errors"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
)

// TestTheSwapIsReadFromTheKernelsStruct: the fixture is vm.swapusage as macOS
// 27.2 gave it with sysctl printing total 1024.00M, used 2.00M, free 1022.00M;
// syscall.Sysctl strips one trailing NUL.
func TestTheSwapIsReadFromTheKernelsStruct(t *testing.T) {
	raw, err := hex.DecodeString("00000040000000000000e03f0000000000002000000000000040000001000000")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := parseSwapUsage(raw[:len(raw)-1]); err != nil || got != 2<<20 {
		t.Errorf("the swap used reads as %v (%v), want 2 MiB", got, err)
	}
	for name, bad := range map[string][]byte{"empty": nil, "short": raw[:23],
		"more used than there is": append(make([]byte, 16), 1, 0, 0, 0, 0, 0, 0, 0)} {
		if got, err := parseSwapUsage(bad); err == nil {
			t.Errorf("%s reads as %v, not as an error", name, got)
		}
	}
}

func TestTheFreeLevelIsAPercentage(t *testing.T) {
	if got, err := parseFreeLevel(79); err != nil || got != 79 {
		t.Errorf("79 reads as %v (%v)", got, err)
	}
	if got, err := parseFreeLevel(101); err == nil {
		t.Errorf("101 reads as %v", got)
	}
}

// TestLinuxsThreeGaugesReadProc: the figures come from /proc/meminfo and
// /proc/loadavg, and a file that is absent, empty or malformed is an error.
func TestLinuxsThreeGaugesReadProc(t *testing.T) {
	good := fstest.MapFS{
		"meminfo": {Data: []byte("MemTotal:       16000000 kB\nMemFree:          500000 kB\nMemAvailable:    4000000 kB\n" +
			"SwapTotal:       2000000 kB\nSwapFree:        1500000 kB\nHugePages_Total:       0\n")},
		"loadavg": {Data: []byte("2.50 1.10 0.90 3/812 4242\n")},
	}
	reads := map[string]func(fstest.MapFS) (float64, error){
		"free": func(p fstest.MapFS) (float64, error) { return freeFromMeminfo(p) },
		"swap": func(p fstest.MapFS) (float64, error) { return swapFromMeminfo(p) },
		"load": func(p fstest.MapFS) (float64, error) { return load1FromProc(p) },
	}
	for name, want := range map[string]float64{"free": 25, "swap": 500000 * 1024, "load": 2.5} {
		if got, err := reads[name](good); err != nil || got != want {
			t.Errorf("%s reads as %v (%v), want %v", name, got, err, want)
		}
	}
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	for name, bad := range map[string]fstest.MapFS{
		"absent":    {},
		"empty":     {"meminfo": file(""), "loadavg": file("")},
		"malformed": {"meminfo": file("MemTotal: many kB\nMemAvailable: 1 kB\nSwapTotal: 1 kB\nSwapFree: 2 kB\n"), "loadavg": file("x 1 1")},
	} {
		for what, read := range reads {
			if got, err := read(bad); err == nil {
				t.Errorf("%s of %s files reads as %v", what, name, got)
			}
		}
	}
}

// TestThisMachinesThreeGaugesRead reads the machine the test runs on.
func TestThisMachinesThreeGaugesRead(t *testing.T) {
	for _, m := range []Metric{CPULoad, FreeMemory, Swap} {
		v, err := Gauges(nil, nil)[m](t.Context())
		if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
			if !errors.Is(err, ErrUnsupported) {
				t.Errorf("%s = %v (%v)", m, v, err)
			}
			continue
		}
		if err != nil || v.Amount < 0 || m == FreeMemory && (v.Amount == 0 || v.Amount > 100) {
			t.Errorf("%s = %+v (%v)", m, v, err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if v, err := Gauges(nil, nil)[m](ctx); err == nil || !strings.Contains(err.Error(), "canceled") {
			t.Errorf("%s answered %+v (%v) once its reading had ended", m, v, err)
		}
	}
}
