//go:build darwin

package machineload

import (
	"fmt"
	"syscall"
)

// readLoad1 reads the load average over the last minute with one sysctl.
func readLoad1() (float64, error) {
	raw, err := syscall.Sysctl("vm.loadavg")
	if err != nil {
		return 0, fmt.Errorf("could not read the load average (sysctl vm.loadavg: %w)", err)
	}
	l1, _, _, err := parseLoadavgSysctl([]byte(raw))
	return l1, err
}

// readFreeMemory reads the free share of the memory with one sysctl.
func readFreeMemory() (float64, error) {
	v, err := syscall.SysctlUint32("kern.memorystatus_level")
	if err != nil {
		return 0, fmt.Errorf("could not read the free memory (sysctl kern.memorystatus_level: %w)", err)
	}
	return parseFreeLevel(v)
}

// readSwap reads the swap in use with one sysctl.
func readSwap() (float64, error) {
	raw, err := syscall.Sysctl("vm.swapusage")
	if err != nil {
		return 0, fmt.Errorf("could not read the swap (sysctl vm.swapusage: %w)", err)
	}
	return parseSwapUsage([]byte(raw))
}
