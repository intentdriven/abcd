//go:build darwin

package machineload

import (
	"context"
	"os"
	"time"
)

// toolGauges is the gauges that read macOS through its own tools.
func toolGauges(run Tool, server func() Server) map[Metric]Gauge {
	chip := func(m Metric) Gauge {
		return func(ctx context.Context) (Value, error) {
			out, err := run(ctx, ioregPath, "-r", "-d", "1", "-w", "0", "-c", "IOAccelerator")
			if err != nil {
				return Value{}, err
			}
			v, err := parseAccelerator(out, m)
			return Value{Amount: v}, err
		}
	}
	return map[Metric]Gauge{
		GPUUse:    chip(GPUUse),
		GPUMemory: chip(GPUMemory),
		ServerMemory: func(ctx context.Context) (Value, error) {
			v, err := listenerMemory(ctx, run, server())
			return Value{Amount: v}, err
		},
		PowerDraw: func(ctx context.Context) (Value, error) {
			out, err := run(ctx, ioregPath, "-r", "-d", "1", "-w", "0", "-c", "AppleSmartBattery")
			if err != nil {
				return Value{}, err
			}
			return parsePower(out, time.Now())
		},
	}
}

// ServerMemoryBeforeUp says why the memory of the model server s, which abcd
// has not started yet, could not be read here: nil where it could. Nothing
// listening at the server's address is the expected answer and no fault, and
// abcd's own process then stands in for it, read by the same tools. Nothing it
// reads is recorded.
func ServerMemoryBeforeUp(ctx context.Context, run Tool, s Server) error {
	return memoryBeforeUp(ctx, run, s, os.Getpid())
}
