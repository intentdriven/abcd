package dashboard

// model.go — the board model (spc-2610040741034208 D17, D18): the one
// document `/board.json` serves to every admitted device. It carries text,
// numbers and states, never markup; every row carries the product thinker's
// words and the facilitator's side by side with the role it waits on, so the
// page draws the chosen view and the server never gates by view. Every string
// in it has passed the redaction of D20 (redact.go) before the snapshot holds
// it.

import (
	"github.com/intentdriven/abcd/internal/core/figures"
)

// BoardSchema is the board model's version; a page reads the fields it knows.
const BoardSchema = 1

// The roles a row waits on (decision 46): orange for the role the device has
// chosen, grey for the other, nothing for none.
const (
	RoleProductThinker = "pt"
	RoleFacilitator    = "tf"
	RoleNone           = "none"
)

// The four kinds of status tile (decision 49).
const (
	TileOpens  = "opens"  // opens over the status section with its detail
	TileLeads  = "leads"  // leads to the card that holds the detail
	TileWindow = "window" // orange, opens the window
	TileSays   = "says"   // only says, with a tooltip
)

// A tile's state: how the page colours it.
const (
	StateQuiet       = "quiet"
	StateAmber       = "amber"
	StateOrange      = "orange"
	StateNotRecorded = "not_recorded"
)

// The board's sections, as the change event names them (D8).
const (
	SectionStatus = "status"
)

// Board is the board model.
type Board struct {
	Schema int `json:"schema"`
	// Generation is the snapshot's generation, which the live stream names.
	Generation uint64 `json:"generation"`
	// BuiltAt is when the snapshot was built, RFC 3339 in UTC.
	BuiltAt string `json:"built_at"`
	// Legend says how a stated figure and a derived one are drawn, and what
	// a missing one reads as (decision 95).
	Legend Legend `json:"legend"`
	// Status is the status row.
	Status StatusSection `json:"status"`
}

// Legend is the words the page puts beside the two styles.
type Legend struct {
	Stated      RoleWords `json:"stated"`
	Derived     RoleWords `json:"derived"`
	NotRecorded string    `json:"not_recorded"`
}

// StatusSection is the status row: its tiles in the order the row shows
// them, each drawn only in the views it names.
type StatusSection struct {
	Tiles []Tile `json:"tiles"`
}

// Words is one view's words for a row: a short label, the value as the tile
// face shows it, and one line under it.
type Words struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Line  string `json:"line,omitempty"`
}

// RoleWords is a row's words for each view (D18).
type RoleWords struct {
	PT Words `json:"pt"`
	TF Words `json:"tf"`
}

// HowToRead is what an opened tile ends with: what it says, when it turns
// amber, where it comes from; in plain words for the product thinker.
type HowToRead struct {
	PT []string `json:"pt"`
	TF []string `json:"tf"`
}

// Tile is one status tile.
type Tile struct {
	// Key is the tile's stable key, which the page keys on.
	Key string `json:"key"`
	// Kind is one of the four kinds (decision 49).
	Kind string `json:"kind"`
	// Views lists the views that draw the tile.
	Views []string `json:"views"`
	// WaitsOn is the role the tile waits on, or RoleNone.
	WaitsOn string `json:"waits_on"`
	// State colours the tile.
	State string `json:"state"`
	// Words is the tile's face, per view.
	Words RoleWords `json:"words"`
	// How is the tile's how-to-read, per view.
	How HowToRead `json:"how"`
	// Detail is what an opened tile shows, per row; empty for a tile that
	// only says.
	Detail []DetailRow `json:"detail,omitempty"`
	// Figures are the registry entries the tile draws, each with its value.
	Figures []Figure `json:"figures"`
	// At is when the tile's source was written, RFC 3339 in UTC; empty when
	// nothing is recorded.
	At string `json:"at,omitempty"`
}

// DetailRow is one row of an opened tile.
type DetailRow struct {
	Key   string    `json:"key"`
	Words RoleWords `json:"words"`
	// Figure is the registry entry the row's value comes from.
	Figure string `json:"figure,omitempty"`
}

// Figure is one registry entry with the value the snapshot read for it. The
// entry's words come from internal/core/figures, so a tile explains itself
// with the words every consumer of the registry uses.
type Figure struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Definition string `json:"definition"`
	Basis      string `json:"basis"`
	Source     string `json:"source"`
	// Reader names the code that reads the source; the page shows it in the
	// facilitator's view alone.
	Reader string `json:"reader"`
	// Kind is "stated" or "derived": a derived value is drawn apart.
	Kind string `json:"kind"`
	// Recorded is false when no record holds a value: the page draws
	// figures.NotRecorded, never zero and never a negation.
	Recorded bool `json:"recorded"`
	// Value is the value as the tile shows it; empty when not recorded.
	Value string `json:"value"`
}

// figure is the registry entry id with value; an empty value is not
// recorded. An id the registry does not hold is a programming fault the
// registry test catches, drawn as not recorded.
func figure(id, value string) Figure {
	f, ok := figures.Lookup(id)
	if !ok {
		return Figure{ID: id, Kind: string(figures.Stated)}
	}
	return Figure{ID: f.ID, Name: f.Name, Definition: f.Definition, Basis: f.Basis, Source: f.Source,
		Reader: f.Reader, Kind: string(f.Kind), Recorded: value != "", Value: value}
}

// legend is the board's legend.
func legend() Legend {
	return Legend{
		Stated: RoleWords{
			PT: Words{Label: "Stated", Value: "solid", Line: "a fact as it was recorded"},
			TF: Words{Label: "Stated", Value: "solid", Line: "read as a verb, hook or tool recorded it"},
		},
		Derived: RoleWords{
			PT: Words{Label: "Worked out", Value: "dashed", Line: "a fact worked out from what was recorded"},
			TF: Words{Label: "Derived", Value: "dashed", Line: "computed from records; tap it for its rule"},
		},
		NotRecorded: figures.NotRecorded,
	}
}
