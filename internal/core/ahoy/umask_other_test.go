//go:build !unix

package ahoy

// pinTestUmask does nothing where there is no umask.
var pinTestUmask = func() {}
