//go:build !darwin && !linux

package term

import "errors"

// termAttrs stands for a terminal's attributes on a platform abcd does not
// build for (the release targets are macOS and Linux).
type termAttrs struct{}

// errNoKeyMode is StartKeys's refusal where the terminal's attributes cannot
// be read: the caller draws without the key mode, as it does off a terminal.
var errNoKeyMode = errors.New("key mode is not available on this platform")

func getAttrs(int) (termAttrs, error)             { return termAttrs{}, errNoKeyMode }
func setAttrs(int, termAttrs) error               { return errNoKeyMode }
func foregroundGroup(int) (int, error)            { return 0, errNoKeyMode }
func keyAttrs(a termAttrs, _ KeyOption) termAttrs { return a }
func sessionOf(int) (int, error)                  { return 0, errNoKeyMode }
func flushInput(int) error                        { return errNoKeyMode }

// stopSelf is never reached here: sessionOf's refusal makes every stop read
// as discarded (stopDiscarded), so nothing stops.
func stopSelf() {}

func waitAttrs(a termAttrs) termAttrs { return a }
