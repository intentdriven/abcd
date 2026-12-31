//go:build darwin || linux

package srt

import "github.com/intentdriven/abcd/internal/core/fence"

// What the fenced lane judges a launch against.
var (
	ProxyPortsForTest    = proxyPorts
	RefusedWritesForTest = alwaysRefused
)

// SetListenersForTest has a read this computer's ports with command.
func SetListenersForTest(a *Adapter, command ...string) { a.listeners = command }

// RuntimeLineForTest is the lane's word on which runtime a run of it met, ""
// where the check found none: a pass is a pass on that version and no other.
func RuntimeLineForTest(ev fence.Evidence) string {
	if ev.Version == "" {
		return ""
	}
	return "fence: the lane's runtime is " + packageName + " " + ev.Version + "; abcd names " + TestedVersion + " as tested"
}
