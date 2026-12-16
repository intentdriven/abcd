//go:build !linux && !darwin

package procgroup

import "errors"

func awaitExit(int) error { return errors.ErrUnsupported }
