package oracle

import (
	"errors"
	"fmt"
	"time"

	"github.com/intentdriven/abcd/internal/core/layered"
)

// connected.go reads the person's connected review (itd-2612241131523235,
// spc-2612281014127771): the one reviewer's place in a build a connected model
// takes. Only the person's own file says where their work is sent, so a
// repository's value is skipped with a notice and never read.

// ConnectedKey is the setting.
const ConnectedKey = "oracle.connected_review"

// ErrConnectedUnreadable is a connected review the person's file sets and abcd
// cannot read, as against a file in which no setting could be looked for.
var ErrConnectedUnreadable = errors.New("the connected review's setting cannot be read")

// unreadableSetting is such a refusal in its own words.
type unreadableSetting struct{ error }

func (e unreadableSetting) Unwrap() error { return e.error }

func (unreadableSetting) Is(target error) bool { return target == ErrConnectedUnreadable }

// MaxConnectedWait is the longest wait the setting may ask for.
const MaxConnectedWait = 30 * time.Minute

// The values of the setting's role and place.
const (
	ConnectedCode     = "code"
	ConnectedSecurity = "security"
	ConnectedFirst    = "first"
	ConnectedSecond   = "second"
)

// Connected is the setting as the person wrote it.
type Connected struct {
	// Role is the reviewer whose place is taken; Place says which of the
	// role's two, "" where the role runs one.
	Role, Place string
	// Provider names a block under oracle.api; Model is the model asked.
	Provider, Model string
	// Wait is how long an answer is waited for to begin, 0 where not set.
	Wait time.Duration
	// Origin is the file the setting was read from.
	Origin string
	// Admitted says this abcd sends a build's review to the provider's kind.
	// Where it does not, the setting is not yet in use.
	Admitted bool
}

// connectedKinds is the provider kinds a build's review is sent to: Vertex.
// A kind here lets nothing out by itself: the block's key, its place on the
// person's list and its weekly figure are asked at a run's start and again
// before each request (adr-2612261157312670).
var connectedKinds = map[string]bool{KindVertex: true}

// ConnectedAdmits says whether a build's review is sent to a provider of kind.
func ConnectedAdmits(kind string) bool { return connectedKinds[kind] }

// AdmitConnectedForTest makes kind the one admitted kind, or none for "",
// until restore is called. Tests are the only callers.
func AdmitConnectedForTest(kind string) (restore func()) {
	old := connectedKinds
	connectedKinds = map[string]bool{}
	if kind != "" {
		connectedKinds[kind] = true
	}
	return func() { connectedKinds = old }
}

type connectedSetting struct {
	Role     string  `json:"role"`
	Place    *string `json:"place"`
	Provider string  `json:"provider"`
	Model    string  `json:"model"`
	Wait     *string `json:"wait"`
}

// LoadConnected reads the setting through the layered resolver: nil where the
// person has none. The notes say what was skipped or is not yet in use; a
// setting that cannot be read is an error naming the file and the key.
func LoadConnected(r layered.Roots) (*Connected, []string, error) {
	s, err := layered.Load(layered.Config, r)
	if err != nil {
		return nil, nil, fmt.Errorf("oracle adapter: %w", err)
	}
	found, err := s.Lookup(ConnectedKey)
	if err != nil {
		return nil, nil, fmt.Errorf("oracle adapter: %w", err)
	}
	var c *Connected
	var notes []string
	for _, fd := range found {
		if fd.Layer != layered.Machine {
			notes = append(notes, fmt.Sprintf("%s (%s layer): %s is skipped: only your own %s says where your work is sent",
				fd.Origin, fd.Layer, ConnectedKey, layered.Config.MachineOrigin()))
			continue
		}
		if c, err = readConnected(fd); err != nil {
			return nil, nil, unreadableSetting{fmt.Errorf("oracle adapter: %s (machine layer): %s: %w", fd.Origin, ConnectedKey, err)}
		}
	}
	if c == nil {
		return nil, notes, nil
	}
	bundles, err := s.Lookup(BundlesKey)
	if err != nil {
		return nil, nil, fmt.Errorf("oracle adapter: %w", err)
	}
	for _, fd := range bundles {
		if fd.Layer != layered.Machine {
			notes = append(notes, fmt.Sprintf("%s (%s layer): %s is skipped: only your own %s says what of your work is sent",
				fd.Origin, fd.Layer, BundlesKey, layered.Config.MachineOrigin()))
		}
	}
	// A provider configuration that cannot be read is the send's to report,
	// where any kind is admitted at all.
	c.Admitted = len(connectedKinds) > 0
	if api, err := LoadAPI(r); err == nil {
		if p, ok := api.Provider(c.Provider); ok {
			c.Admitted = ConnectedAdmits(p.Kind())
		}
	}
	if !c.Admitted {
		notes = append(notes, fmt.Sprintf("%s: %s is not yet in use: this abcd sends a build's review to no such provider, "+
			"so the host's reviewer takes the place", c.Origin, ConnectedKey))
	}
	return c, notes, nil
}

func readConnected(fd layered.Found) (*Connected, error) {
	f, err := layered.Decode[connectedSetting](fd.Raw)
	if err != nil {
		return nil, err
	}
	c := &Connected{Role: f.Role, Provider: f.Provider, Model: f.Model, Origin: fd.Origin}
	if c.Role != ConnectedCode && c.Role != ConnectedSecurity {
		return nil, fmt.Errorf("role names the reviewer whose place is taken, %s or %s", ConnectedCode, ConnectedSecurity)
	}
	if f.Place != nil {
		if c.Place = *f.Place; c.Place != ConnectedFirst && c.Place != ConnectedSecond {
			return nil, fmt.Errorf("place is %s or %s, or left out", ConnectedFirst, ConnectedSecond)
		}
	}
	if !providerNameRe.MatchString(c.Provider) {
		return nil, fmt.Errorf("provider names a provider block under %s", apiKey)
	}
	if !validModel(c.Model) {
		return nil, fmt.Errorf("model names the model asked, as the provider spells it")
	}
	if f.Wait != nil {
		if c.Wait, err = time.ParseDuration(*f.Wait); err != nil || c.Wait <= 0 || c.Wait > MaxConnectedWait {
			return nil, fmt.Errorf("wait is how long an answer is waited for to begin, over 0 and at most 30m")
		}
	}
	return c, nil
}
