package machineload

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// tools.go reads what macOS's own tools print: ioreg's entries for the
// graphics driver and the power telemetry, lsof's list of who listens on a port,
// and footprint's account of a process's memory. It carries no build tag, so
// every platform tests it over output recorded from a machine.

// The tools, by absolute path, so one planted earlier on PATH is never run.
const (
	ioregPath     = "/usr/sbin/ioreg"
	lsofPath      = "/usr/sbin/lsof"
	footprintPath = "/usr/bin/footprint"
)

// Tool runs the program at path, an absolute one, and answers its standard
// output. One that ran and failed answers an error that wraps its
// *exec.ExitError, with what it had written. Whoever hands it over bounds it and
// ends it: this package starts no program for a gauge itself.
type Tool func(ctx context.Context, path string, args ...string) ([]byte, error)

// failed reports whether err is a tool that ran and failed.
func failed(err error) bool {
	var exit *exec.ExitError
	return errors.As(err, &exit)
}

// ioregNumber finds `"<key>"=<number>` in an ioreg property, the key whole:
// "SystemLoad" is never read from "AccumulatedSystemLoad".
func ioregNumber(line []byte, key string) (float64, bool) {
	_, rest, ok := bytes.Cut(line, []byte(`"`+key+`"=`))
	if !ok {
		return 0, false
	}
	end := bytes.IndexFunc(rest, func(r rune) bool { return r < '0' || r > '9' })
	if end < 0 {
		end = len(rest)
	}
	v, err := strconv.ParseUint(string(rest[:end]), 10, 64)
	return float64(v), err == nil
}

// ioregProperties is each line of ioreg's output that sets property.
func ioregProperties(out []byte, property string) [][]byte {
	var lines [][]byte
	for line := range bytes.Lines(out) {
		if bytes.HasPrefix(bytes.TrimSpace(line), []byte(`"`+property+`" = `)) {
			lines = append(lines, line)
		}
	}
	return lines
}

// parseAccelerator reads one figure of the graphics drivers' entries
// (ioreg -r -d 1 -w 0 -c IOAccelerator): how busy the chip is, or the system
// memory it has in use. With more than one chip it is the busiest's use, and the
// memory of all of them together.
func parseAccelerator(out []byte, metric Metric) (float64, error) {
	key := "Device Utilization %"
	if metric == GPUMemory {
		key = "In use system memory"
	}
	read, total := false, 0.0
	for _, line := range ioregProperties(out, "PerformanceStatistics") {
		v, ok := ioregNumber(line, key)
		switch {
		case !ok:
		case metric == GPUMemory:
			read, total = true, total+v
		case v > 100:
			return 0, fmt.Errorf("the graphics driver says its chip is %v%% busy", v)
		default:
			read, total = true, max(total, v)
		}
	}
	if !read {
		return 0, errors.New("the graphics driver of this machine does not say")
	}
	return total, nil
}

// maxPowerAge is how old the power telemetry may be and still be read: the
// machine renews it once a minute.
const maxPowerAge = 2 * time.Minute

// parsePower reads what the machine draws from the power telemetry its battery
// driver keeps, on a Mac with no battery too (ioreg -r -d 1 -w 0 -c
// AppleSmartBattery): SystemLoad, in milliwatts, what the system itself takes,
// whether from the wall or a battery, and nothing a battery charges with. The
// machine renews it once a minute and says when. powermetrics, which splits the
// power by part, runs for an administrator alone.
func parsePower(out []byte, now time.Time) (Value, error) {
	none := errors.New("this Mac gives its power draw only to an administrator (powermetrics)")
	telemetry, renewed := ioregProperties(out, "PowerTelemetryData"), ioregProperties(out, "UpdateTime")
	if len(telemetry) == 0 {
		return Value{}, none
	}
	mw, ok := ioregNumber(telemetry[0], "SystemLoad")
	// A machine that runs draws something, and no Mac draws a kilowatt: either
	// is a figure the telemetry did not measure.
	if !ok || mw == 0 || mw > 1e6 {
		return Value{}, none
	}
	if len(renewed) == 0 {
		return Value{}, errors.New("the power telemetry does not say when it was measured")
	}
	_, at, _ := strings.Cut(string(renewed[0]), " = ")
	secs, err := strconv.ParseInt(strings.TrimSpace(at), 10, 64)
	if err != nil {
		return Value{}, errors.New("the power telemetry does not say when it was measured")
	}
	measured := time.Unix(secs, 0)
	if age := now.Sub(measured); age > maxPowerAge || age < -maxPowerAge {
		return Value{}, fmt.Errorf("the power telemetry was last measured at %s", measured.UTC().Format(time.RFC3339))
	}
	return Value{Amount: mw / 1000, Measured: measured}, nil
}

// parseListeners reads `lsof -nP -iTCP:<port> -sTCP:LISTEN -Fpn`: a line p<pid>
// for each process, then n<address> for each socket. It answers the processes
// that listen where this machine's own programs reach them, on a loopback
// address or every one.
func parseListeners(out []byte) []int {
	var pids []int
	pid := 0
	for line := range strings.Lines(string(out)) {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "p"):
			pid, _ = strconv.Atoi(line[1:])
		case strings.HasPrefix(line, "n") && pid > 0:
			host, _, err := net.SplitHostPort(line[1:])
			if err != nil || host != "*" && !onThisMachine(host) || slices.Contains(pids, pid) {
				continue
			}
			pids = append(pids, pid)
		}
	}
	return pids
}

// onThisMachine reports whether host is a loopback name or address.
func onThisMachine(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}

// footprintOf and footprintSum are the lines of footprint's output that carry a
// process's memory and, where it was asked of more than one, that of all of them
// with what they share counted once.
var (
	footprintOf  = regexp.MustCompile(`(?m)^.* \[([0-9]+)\]: .*\bFootprint: ([0-9]+) B\b`)
	footprintSum = regexp.MustCompile(`(?m)^Summary Footprint: ([0-9]+) B$`)
)

// parseFootprint reads `footprint -f bytes --noCategories -t -p <pid>...`, the
// memory of the processes pids and all they started. footprint takes a number
// that is no process for part of a program's name, so output that does not name
// one of pids is another program's.
func parseFootprint(out []byte, pids []int) (float64, error) {
	found := footprintOf.FindAllSubmatch(out, -1)
	for _, pid := range pids {
		if !slices.ContainsFunc(found, func(m [][]byte) bool { return string(m[1]) == strconv.Itoa(pid) }) {
			return 0, errors.New("footprint did not answer for the process asked of")
		}
	}
	if len(found) == 0 {
		return 0, errors.New("footprint named no process")
	}
	amount := found[0][2]
	if len(found) > 1 {
		sum := footprintSum.FindSubmatch(out)
		if sum == nil {
			return 0, errors.New("footprint gave no sum of the processes it named")
		}
		amount = sum[1]
	}
	v, err := strconv.ParseUint(string(amount), 10, 63)
	if err != nil || v == 0 {
		return 0, errors.New("footprint gave no amount of memory")
	}
	return float64(v), nil
}

// memoryOf is the memory of the processes pids and of all they started.
func memoryOf(ctx context.Context, run Tool, pids []int) (float64, error) {
	args := []string{"-f", "bytes", "--noCategories", "-t"}
	for _, pid := range pids {
		args = append(args, "-p", strconv.Itoa(pid))
	}
	out, err := run(ctx, footprintPath, args...)
	if failed(err) {
		return 0, errors.New("the model server's memory is not given: it has just ended, or macOS shows it only to an administrator")
	}
	if err != nil {
		return 0, err
	}
	return parseFootprint(out, pids)
}

// listenerMemory is the memory of the server s, found by the port it listens on
// and looked for at every reading, so one that was started again is found again.
func listenerMemory(ctx context.Context, run Tool, s Server) (float64, error) {
	if s.URL == "" {
		return 0, errNoServer
	}
	port, err := localPort(s.URL)
	if err != nil {
		return 0, err
	}
	out, err := run(ctx, lsofPath, "-nP", "-iTCP:"+port, "-sTCP:LISTEN", "-Fpn")
	// lsof ends with a failure, and no word, where it finds nothing.
	if err != nil && !failed(err) {
		return 0, err
	}
	pids := parseListeners(out)
	if len(pids) == 0 {
		return 0, errors.New("no model server of this account is running at its address; macOS shows another account's only to an administrator")
	}
	return memoryOf(ctx, run, pids)
}

// memoryBeforeUp says whether the memory of the server s could be read here
// before the server is up, nil where it could: lsof is asked for s's own
// address, as listenerMemory asks it, where nothing listening is the expected
// answer and no fault, and a tool that cannot run is one; then, where nothing
// listens, the memory of abcd's own process (pid) is read through memoryOf,
// the tool that reads a server's, and where something does listen, that is
// read as the gauge reads it. Nothing it reads is recorded.
func memoryBeforeUp(ctx context.Context, run Tool, s Server, pid int) error {
	if s.URL == "" {
		return errNoServer
	}
	port, err := localPort(s.URL)
	if err != nil {
		return err
	}
	out, err := run(ctx, lsofPath, "-nP", "-iTCP:"+port, "-sTCP:LISTEN", "-Fpn")
	if err != nil && !failed(err) {
		return err
	}
	pids := parseListeners(out)
	if len(pids) == 0 {
		pids = []int{pid}
	}
	_, err = memoryOf(ctx, run, pids)
	return err
}

// localPort is the port base, a URL on this machine, is served at.
func localPort(base string) (string, error) {
	u, err := url.Parse(base)
	if err != nil || !onThisMachine(u.Hostname()) {
		return "", errors.New("the model server's address is not on this machine")
	}
	switch {
	case u.Port() != "":
		return u.Port(), nil
	case u.Scheme == "https":
		return "443", nil
	}
	return "80", nil
}
