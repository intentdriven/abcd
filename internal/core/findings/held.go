package findings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// held.go — which entries a session's stops were held for (step 2 of
// spc-2611252115253843): one file for each session, held/<session-id>.json in
// the store, so no field is added to the away mode's session state, which an
// older build rewrites without it. A stop is held when the list holds an entry
// of its session the mark does not name.

const (
	dirHeld = "held"
	// maxHeldBytes bounds one mark: every open and private entry the bounds
	// allow, by name, and room for the rest.
	maxHeldBytes = (maxOpen+maxPrivate)*72 + 1024
	// MaxHoldChain is the most holds in one chain of held stops
	// (stop_hook_active), below the host's eight.
	MaxHoldChain = 4
)

// sessionFileRe is a session id the store keys a mark on, the away store's own
// shape.
var sessionFileRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// Held is one session's mark: the names of the entries its stops were held
// for, and how many holds the current chain of held stops has taken.
type Held struct {
	SchemaVersion int       `json:"schema_version"`
	Names         []string  `json:"names"`
	Chain         int       `json:"chain"`
	At            time.Time `json:"at"`
}

// Set is the names the mark holds, as a set.
func (h Held) Set() map[string]bool {
	out := make(map[string]bool, len(h.Names))
	for _, n := range h.Names {
		out[n] = true
	}
	return out
}

// Held is session's mark; an absent one is the zero mark, and nothing is made.
// A file refused (a link, a loose mode, another owner, past its bound) or one
// that does not parse is an error.
func (s Store) Held(session string) (Held, error) {
	if !sessionFileRe.MatchString(session) {
		return Held{}, fmt.Errorf("findings: %q is not a session id the store keys a mark on", session)
	}
	dir, err := s.open(dirHeld)
	if err != nil || dir == nil {
		return Held{}, err
	}
	defer dir.Close()
	raw, refusal, err := fsutil.ReadHomeDeclarationDenyingIn(dir, s.home, s.rel(dirHeld)+"/"+session+".json", maxHeldBytes, 0o077)
	if refusal == fsutil.DeclarationAbsent || errors.Is(err, fs.ErrNotExist) {
		return Held{}, nil
	}
	if err != nil {
		return Held{}, fmt.Errorf("%w: the mark of what this session was held for: %s", ErrUnreadable, fsutil.RedactHome(err.Error()))
	}
	var h Held
	if err := json.Unmarshal(raw, &h); err != nil {
		return Held{}, fmt.Errorf("%w: the mark of what this session was held for: %v", ErrUnreadable, err)
	}
	if h.SchemaVersion > schemaVersion {
		return Held{}, fmt.Errorf("%w: the mark of what this session was held for", ErrNewer)
	}
	return h, nil
}

// MarkHeld writes session's mark whole, by rename, making held/ where it is
// absent. A mark past its bound is refused, and nothing is written.
func (s Store) MarkHeld(_ context.Context, session string, h Held) error {
	if !sessionFileRe.MatchString(session) {
		return fmt.Errorf("findings: %q is not a session id the store keys a mark on", session)
	}
	h.SchemaVersion = schemaVersion
	if len(h.Names) > maxOpen+maxPrivate {
		return fmt.Errorf("findings: the mark of what this session was held for would name %d entries, past the %d the list holds; nothing written", len(h.Names), maxOpen+maxPrivate)
	}
	if h.Names == nil {
		h.Names = []string{}
	}
	body, err := json.Marshal(h)
	if err != nil {
		return err
	}
	if len(body) > maxHeldBytes {
		return fmt.Errorf("findings: the mark of what this session was held for would pass its %d-byte bound; nothing written", maxHeldBytes)
	}
	dir, err := s.ensure(dirHeld)
	if err != nil {
		return err
	}
	defer dir.Close()
	return fsutil.WriteFileAtomicInRoot(dir, session+".json", body, abcdhome.FileMode)
}
