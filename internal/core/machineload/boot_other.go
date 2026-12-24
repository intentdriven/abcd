//go:build !darwin

package machineload

// BootSessionID is "" off macOS: Linux's boot is Snapshot.BootID.
func BootSessionID() string { return "" }
