package machineload

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strconv"
	"strings"
)

// gauges.go is the gauges a Recorder reads the machine with. Each parser is a
// pure function over what the system gave, with no build tag, so every platform
// tests them all; only gauges_darwin.go, gauges_linux.go and the Tool that
// toolgauges_darwin.go asks touch the machine, and tokens.go the model server.
// No gauge asks for an administrator's right: what this machine gives only to
// one is an error that says so.

// Gauges is this machine's gauge of every metric, run running the system's own
// tools and server naming the model server the local try now uses. The gauges are
// one recorder's: the token speed's keeps what it last read.
func Gauges(run Tool, server func() Server) map[Metric]Gauge {
	plain := func(read func() (float64, error)) Gauge {
		return func(ctx context.Context) (Value, error) {
			if err := ctx.Err(); err != nil {
				return Value{}, err
			}
			v, err := read()
			return Value{Amount: v}, err
		}
	}
	out := toolGauges(run, server)
	out[CPULoad], out[FreeMemory], out[Swap] = plain(readLoad1), plain(readFreeMemory), plain(readSwap)
	out[TokensPerSecond] = tokenGauge(server)
	return out
}

// parseSwapUsage reads macOS's vm.swapusage, the kernel's struct xsw_usage:
// three uint64, the total, the available and the used bytes, then the page size
// and whether the swap is encrypted. It answers the used bytes.
func parseSwapUsage(raw []byte) (float64, error) {
	if len(raw) < 24 {
		return 0, fmt.Errorf("vm.swapusage is %d bytes, short of the kernel's xsw_usage struct", len(raw))
	}
	total, used := binary.LittleEndian.Uint64(raw), binary.LittleEndian.Uint64(raw[16:])
	if used > total {
		return 0, errors.New("vm.swapusage says more swap is used than there is")
	}
	return float64(used), nil
}

// parseFreeLevel reads macOS's kern.memorystatus_level, the percentage of the
// memory the system counts as free to be had: the figure memory_pressure prints.
func parseFreeLevel(v uint32) (float64, error) {
	if v > 100 {
		return 0, fmt.Errorf("kern.memorystatus_level is %d, which is no percentage", v)
	}
	return float64(v), nil
}

// maxMeminfoBytes bounds the read of /proc/meminfo, about fifty short lines.
const maxMeminfoBytes = 64 << 10

// meminfo reads /proc/meminfo from proc: each field's value, in bytes.
func meminfo(proc fs.FS) (map[string]float64, error) {
	f, err := proc.Open("meminfo")
	if err != nil {
		return nil, fmt.Errorf("could not read /proc/meminfo (%w)", err)
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxMeminfoBytes))
	if err != nil {
		return nil, fmt.Errorf("could not read /proc/meminfo (%w)", err)
	}
	out := map[string]float64{}
	for line := range strings.Lines(string(raw)) {
		name, rest, _ := strings.Cut(line, ":")
		if f := strings.Fields(rest); len(f) == 2 && f[1] == "kB" {
			if kb, err := strconv.ParseUint(f[0], 10, 54); err == nil {
				out[name] = float64(kb) * 1024
			}
		}
	}
	return out, nil
}

// freeFromMeminfo is the share of the memory Linux counts as available to a new
// program, in percent.
func freeFromMeminfo(proc fs.FS) (float64, error) {
	m, err := meminfo(proc)
	if err != nil {
		return 0, err
	}
	free, ok := m["MemAvailable"]
	if total := m["MemTotal"]; ok && total > 0 && free <= total {
		return 100 * free / total, nil
	}
	return 0, errors.New("/proc/meminfo carries no readable MemAvailable and MemTotal")
}

// swapFromMeminfo is the swap Linux has in use, in bytes.
func swapFromMeminfo(proc fs.FS) (float64, error) {
	m, err := meminfo(proc)
	if err != nil {
		return 0, err
	}
	total, ok := m["SwapTotal"]
	if free, freeOK := m["SwapFree"]; ok && freeOK && free <= total {
		return total - free, nil
	}
	return 0, errors.New("/proc/meminfo carries no readable SwapTotal and SwapFree")
}

// load1FromProc is Linux's load average over the last minute.
func load1FromProc(proc fs.FS) (float64, error) {
	raw, err := fs.ReadFile(proc, "loadavg")
	if err != nil {
		return 0, fmt.Errorf("could not read the load average (/proc/loadavg: %w)", err)
	}
	if f := strings.Fields(string(raw)); len(f) >= 3 {
		if v, err := strconv.ParseFloat(f[0], 64); err == nil && v >= 0 {
			return v, nil
		}
	}
	return 0, errors.New("could not read the load average (/proc/loadavg is malformed)")
}
