package modelapi

import "errors"

// ErrOwnWords is what a call's error wraps when its whole message is abcd's:
// no word in it came from the provider, the server or the way there. It is
// marked where the message is made. A caller treats a report that does not say
// so, with this value or another that only abcd's own sentences carry
// (ErrFirstByteLimit), as holding the other end's words. An error that wraps a
// marked one inherits the mark, so a wrap may add only abcd's own words.
var ErrOwnWords = errors.New("modelapi: the fault is said in abcd's words alone")

// ownWords is such an error, its wording kept.
type ownWords struct{ error }

func (ownWords) Is(target error) bool { return target == ErrOwnWords }

// Unwrap is the error itself, so the mark hides nothing of it.
func (o ownWords) Unwrap() error { return o.error }

// OwnWords marks err as one whose whole message is abcd's.
func OwnWords(err error) error { return ownWords{err} }
