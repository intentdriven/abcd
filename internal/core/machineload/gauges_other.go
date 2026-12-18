//go:build !darwin && !linux

package machineload

func readLoad1() (float64, error)      { return 0, ErrUnsupported }
func readFreeMemory() (float64, error) { return 0, ErrUnsupported }
func readSwap() (float64, error)       { return 0, ErrUnsupported }
