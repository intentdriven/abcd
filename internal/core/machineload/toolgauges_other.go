//go:build !darwin

package machineload

import (
	"context"
	"errors"
)

// toolGauges says of each metric abcd reads through macOS's own tools that this
// system has no reader for it.
func toolGauges(Tool, func() Server) map[Metric]Gauge {
	none := func(what string) Gauge {
		return func(context.Context) (Value, error) {
			return Value{}, errors.New("abcd reads " + what + " on macOS alone")
		}
	}
	return map[Metric]Gauge{
		GPUUse:       none("how busy the graphics chip is"),
		GPUMemory:    none("the graphics chip's memory"),
		ServerMemory: none("the model server's memory"),
		PowerDraw:    none("what the machine draws"),
	}
}

// ServerMemoryBeforeUp answers, as the gauge of the model server's memory
// does, that abcd reads it on macOS alone.
func ServerMemoryBeforeUp(context.Context, Tool, Server) error {
	return errors.New("abcd reads the model server's memory on macOS alone")
}
