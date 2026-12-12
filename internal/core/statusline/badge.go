package statusline

// The chip (the row's first element, called the badge before decision 38 of
// itd-2611031342000215): one slot that names one role at a time, and the rule
// that its meaning never rests on colour.
//
// It reads `abcd-managed` when nobody is needed, `building ...` while builds
// run, or the role whose item has waited longest, `technical facilitator` or
// `product thinker`. Where that item is an answer that blocks and the
// facilitator works by hand, `waiting` and the answer's age follow the chip
// as their own part (`waiting 2h`), and the chip's word turns red with it.
//
// WORD AND INVERSE VIDEO CARRY THE MEANING; COLOUR ONLY REINFORCES. That is
// itd-200's commitment and it is structural here rather than a comment: the
// word is the Element's PLAIN form, so it is what a consumer that renders no
// escapes at all shows, and the words are distinct prose that names the
// addressee outright, with `waiting` a word of its own beside it.
// TestBadgeMeaningSurvivesColourRemoval and
// TestEveryChipStateSurvivesColourRemoval strip every escape from a rendered
// row and require the states still to be told apart.
//
// The presence pair is a SETTING and the other pairs are FIXED CONSTANTS, and
// the line between them is what each chip is for. A role chip says whose item
// is waiting, and recognition without reading only works if it looks the same
// in every repository; `abcd-managed` says abcd is here, which is ambient, and
// nothing breaks when it differs between projects.

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/mode"
)

// State is what the badge is reporting. It is the stored mode's own type
// (`.abcd/.work.local/mode`, one line, spc-70): mode OWNS the vocabulary — the
// three words, their parse and their store — and this package holds only the
// render's view of it. The alias keeps the render's API and tests in their own
// words while making the two packages' states the same type by construction,
// so a state read out of the store reaches renderRow without a conversion that
// could drift. Importing a type is not touching a store: the render stays pure,
// and mode never imports this package.
type State = mode.State

const (
	// StateManaged: abcd is here and nobody is waiting.
	StateManaged = mode.Managed
	// StateFacilitator: the loop is parked on the facilitator.
	StateFacilitator = mode.Facilitator
	// StateProductThinker: the loop is parked on the product thinker.
	StateProductThinker = mode.ProductThinker
)

// The chip names one, chosen in this order (spc-2611281205023617 step 2;
// decisions 1, 26, 38): the role of the oldest block, from the mode store or
// any source behind the block seam; with no block, the role of the oldest
// review a person owes, the product thinker's in every mode and the
// facilitator's only where facilitator.mode resolves to human or is not read;
// with neither, `building ...` while a build runs; with none of these,
// `abcd-managed`. A source that has not shipped, or cannot be read, takes no
// part: the review and builds rungs have no source until steps 8 and 7 of the
// spec give them one.

// ChipKind is what the chip reports.
type ChipKind string

const (
	ChipManaged  ChipKind = "managed"
	ChipBuilding ChipKind = "building"
	ChipRole     ChipKind = "role"
)

// The chip's words for the two kinds that name no role; a role's word is the
// mode vocabulary's own Addressee, so every front door that names a role
// names it alike.
const (
	managedWord  = "abcd-managed"
	buildingWord = "building ..."
)

// Block is one blocking answer owed to a role, dated from when it began: the
// mode store's from its file's modification time (decision 26), a drive's
// from its stored `since` once spc-2611251806215442 adds it as a source.
type Block struct {
	Role  State     `json:"role"`
	Since time.Time `json:"since"`
}

// Review is the oldest review a person owes in one role, dated from when it
// was drawn (the kept spot-check reading, step 8).
type Review struct {
	Role  State     `json:"role"`
	Since time.Time `json:"since"`
}

// BlockSource is one source of blocks beyond the mode store. An error makes
// the source take no part, and is named in a note.
type BlockSource func(ctx context.Context, root string) ([]Block, error)

// BlockSources are the block sources Compose asks beyond the mode store; none
// has shipped (a drive's need joins with spc-2611251806215442 step 8).
var BlockSources []BlockSource

// ReviewSource is the review rung's source, the reviews a person owes; nil
// until spc-2611281205023617 step 8 supplies the kept spot-check reading.
var ReviewSource func(ctx context.Context, root string) ([]Review, error)

// BuildsSource is the `building ...` rung's source, whether any build runs;
// nil until spc-2611281205023617 step 7 supplies the runs index.
var BuildsSource func(ctx context.Context, root string) (bool, error)

// Chip is the chip's choice: what it names, whether a block named it, since
// when, and whether `waiting` renders beside it.
type Chip struct {
	Kind ChipKind
	// Role is the role named, for ChipRole.
	Role State
	// ForBlock is true where a block, not a review, named the role.
	ForBlock bool
	// Since is when the block began; zero where it is not known.
	Since time.Time
	// Waiting is true where a block names the role and facilitator.mode
	// resolves to human or is not read: an answer that may block is never
	// hidden (criterion 22), and under auto no `waiting` renders (decision 39).
	Waiting bool
}

// isRole reports whether s names a person an answer can be owed to.
func isRole(s State) bool { return s == StateFacilitator || s == StateProductThinker }

// answerBlocks reports whether facilitator.mode leaves a block to a person:
// human, or not known, which reads as human (criterion 22).
func answerBlocks(m MergingState) bool { return m != MergingAuto }

// chooseChip is the chip's choice over the render's input. The mode store's
// block is considered first, so it wins a tie; an undated block (the zero
// time) counts as the oldest.
func chooseChip(in Input) Chip {
	var oldest *Block
	consider := func(b Block) {
		if isRole(b.Role) && (oldest == nil || b.Since.Before(oldest.Since)) {
			oldest = &b
		}
	}
	if isRole(in.State) {
		consider(Block{Role: in.State, Since: in.StateSince})
	}
	for _, b := range in.Blocks {
		consider(b)
	}
	blocks := answerBlocks(in.Merging.State)
	if oldest != nil {
		return Chip{Kind: ChipRole, Role: oldest.Role, ForBlock: true, Since: oldest.Since, Waiting: blocks}
	}
	var review *Review
	for _, r := range in.Reviews {
		owed := r.Role == StateProductThinker || (r.Role == StateFacilitator && blocks)
		if owed && (review == nil || r.Since.Before(review.Since)) {
			review = &r
		}
	}
	if review != nil {
		return Chip{Kind: ChipRole, Role: review.Role}
	}
	if in.Building {
		return Chip{Kind: ChipBuilding}
	}
	return Chip{Kind: ChipManaged}
}

// word is the chip's word.
func (c Chip) word() string {
	switch c.Kind {
	case ChipRole:
		return c.Role.Addressee()
	case ChipBuilding:
		return buildingWord
	}
	return managedWord
}

// The chip's colours (decision 38). `abcd-managed` takes the person's
// presence pair, white on grey by default; `building ...` is yellow on grey,
// and a role black on yellow, each FIXED: a chip that says whose answer is
// owed has to look the same in every repository (iss-168). While `waiting`
// renders the chip's word turns red on its own ground, the yellow ground's
// red darker than the grey's, so the two are the row's only red.
//
// The hexes are the livery palette's 'k' (dark), 'y' (yellow) and the grey
// the presence default stands on. The role and building pairs are held to
// ContrastBar by TestRoleBadgePairsClearTheBar; the red words are the
// approved row's (decision 38), and `waiting`, not their colour, carries what
// they mean.
var (
	roleChipPair     = Pair{Foreground: "#1c1f26", Background: "#f0c052"}
	buildingChipPair = Pair{Foreground: "#f0c052", Background: "#444444"}
)

const (
	// redOnYellow and redOnGrey are the chip's word while `waiting` renders.
	redOnYellow = "#b3261e"
	redOnGrey   = "#ff6b6b"
)

// rolePairs are the role chips' fixed pairs, one for each role state, for
// another surface that names a role (PaintRole).
var rolePairs = map[State]Pair{
	StateFacilitator:    roleChipPair,
	StateProductThinker: roleChipPair,
}

// fixedPair is the chip pair a role renders in regardless of the setting. The
// quiet state has none — its pair is the configured one — and returns the
// zero Pair.
func fixedPair(s State) Pair { return rolePairs[s] }

// chipPair is the pair the chip renders in, red-worded while waiting shows.
func chipPair(c Chip, presence Pair, waiting bool) Pair {
	pair := presence
	switch c.Kind {
	case ChipRole:
		pair = roleChipPair
	case ChipBuilding:
		pair = buildingChipPair
	}
	if waiting {
		pair.Foreground = redOnGrey
		if strings.EqualFold(pair.Background, roleChipPair.Background) {
			pair.Foreground = redOnYellow
		}
	}
	return pair
}

// reset ends the badge's colour run: the colour ends at the badge
// (itd-2609212130146198 criterion 5). Everything after the badge is plain, so
// the sequence closes on the badge itself rather than at the end of the row: a
// host that truncates mid-row must not leave the rest of its status bar painted
// in abcd's colours.
//
// It restores exactly the two attributes the badge set — the default
// foreground (39) and the default background (49) — and nothing else. A full
// reset (SGR 0) would also cancel whatever styling the host applies around the
// row, a dimmed status surface for one, and leave every later element in the
// terminal's plain foreground (iss-2609170709035405).
const reset = "\x1b[39;49m"

// renderChip composes the chip element. The plain form is the word alone; the
// rendered form is the word inside a filled block of colour, one cell of its
// ground on each side, which is what "inverse video with its word inside it"
// amounts to once the pair is explicit. waiting turns the word red.
//
// The padding spaces belong to the rendered form only. They exist to make the
// fill read as a block rather than as coloured text, and a consumer showing
// the plain form — the `/abcd` board's one-line state — wants the word without
// them. A stored mode this binary does not know names no role, so it renders
// as the quiet chip rather than an empty or invented one.
func renderChip(c Chip, presence Pair, waiting bool) Element {
	word := c.word()
	return Element{Key: KeyPresence, Plain: word, Rendered: paint(chipPair(c, presence, waiting), " "+word+" ")}
}

// waitingRed is `waiting`'s colour in each theme: red text, no background.
var waitingRed = map[string]string{ThemeDark: redOnGrey, ThemeLight: redOnYellow}

// waitingElement is the `waiting` part: the table's word and the block's age
// (`waiting 2h`), or the word alone where the block's start is not known, in
// the theme's red with no background.
func waitingElement(label string, c Chip, now time.Time, theme string) Element {
	plain := label
	if !c.Since.IsZero() && !now.IsZero() {
		plain += " " + ageText(now.Sub(c.Since))
	}
	red, ok := waitingRed[theme]
	if !ok {
		red = waitingRed[ThemeDark]
	}
	rendered := plain
	if col, err := parseColor(red); err == nil {
		rendered = "\x1b[" + col.sgr(38) + "m" + plain + "\x1b[39m"
	}
	return Element{Key: KeyWaiting, Plain: plain, Rendered: rendered}
}

// ageText is how long an answer has waited: minutes under an hour, at least
// `1m`; hours under two days; then days. A time in the future (a clock moved
// back) reads as `1m`.
func ageText(d time.Duration) string {
	switch {
	case d < time.Hour:
		m := int(d / time.Minute)
		if m < 1 {
			m = 1
		}
		return strconv.Itoa(m) + "m"
	case d < 48*time.Hour:
		return strconv.Itoa(int(d/time.Hour)) + "h"
	}
	return strconv.Itoa(int(d/(24*time.Hour))) + "d"
}

// paint wraps text in a foreground/background pair. A pair that does not parse
// renders the text uncoloured rather than failing: Load has already refused
// and substituted every pair that reaches here, so this branch is unreachable
// in practice, and the failure mode it guarantees if it ever is reached is a
// legible badge with no colour — which the accessibility commitment says must
// be enough on its own anyway.
func paint(p Pair, text string) string {
	fg, err := parseColor(p.Foreground)
	if err != nil {
		return text
	}
	bg, err := parseColor(p.Background)
	if err != nil {
		return text
	}
	return "\x1b[" + fg.sgr(38) + ";" + bg.sgr(48) + "m" + text + reset
}

// PaintRole paints text in a role's fixed chip pair, padded with one space of
// fill on each side as the badge pads its word, so another surface that names
// the role (the status board's view label, spc-2610031844142274) shows the same
// colours and no second copy of the hexes exists. A state with no fixed pair
// returns text unpainted. The caller decides whether the terminal can show it.
func PaintRole(s State, text string) string {
	pair := fixedPair(s)
	if pair == (Pair{}) {
		return text
	}
	return paint(pair, " "+text+" ")
}
