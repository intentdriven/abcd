//go:build linux

package machineload

import "os"

func readLoad1() (float64, error)      { return load1FromProc(os.DirFS("/proc")) }
func readFreeMemory() (float64, error) { return freeFromMeminfo(os.DirFS("/proc")) }
func readSwap() (float64, error)       { return swapFromMeminfo(os.DirFS("/proc")) }
