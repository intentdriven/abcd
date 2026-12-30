//go:build darwin || linux

package srt

// What the fenced lane judges a launch against.
var (
	ProxyPortsForTest    = proxyPorts
	RefusedWritesForTest = alwaysRefused
)
