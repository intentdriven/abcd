package landreview

import "time"

// DefaultFirstByteWait is how long a review call waits for the answer's first
// byte when the person names no other wait.
var DefaultFirstByteWait = 10 * time.Minute

// MaxFirstByteWait is the limit of one whole call, which no wait passes.
const MaxFirstByteWait = 30 * time.Minute
