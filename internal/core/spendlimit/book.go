package spendlimit

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// book.go is the ledger as it lies on disk: a file for each key, a file for
// each block that is asked for by its name alone, and the entries in them.
//
// A key's file is spend/key-<name>.jsonl, the name being the HMAC-SHA256 of the
// key under a random value kept beside it. The key's own digest is in the
// entries alone, by which a file is still known once the random value was lost
// and made again. Neither the digest nor the random value is in a file's name, a
// refusal, a warning or anything printed.
//
// A key's file is kept for a Vertex block at one of Google's own addresses and
// for no other. Every other block has its entries in the file under its own name,
// and nothing made from its key is written (dcn-2612241345353899).

const (
	// keep is how far back a settled entry is kept: longer than any month, the
	// longest period a check reads. The rest bounds the file.
	keep         = 5 * 7 * 24 * time.Hour
	ledgerDir    = "spend"
	lockName     = ".lock"
	lockTimeout  = 5 * time.Second
	maxLedgerLen = 1 << 20
	// maxKeyLedgerLen is a key's file's bound. Its lines are longer, for the
	// digest, and several blocks may share one key.
	maxKeyLedgerLen = 8 << 20
	// maxLine is the longest line that is read as an entry.
	maxLine = 64 << 10
	// randomName is the file of the random value key ledgers are named under.
	// It does not end as a ledger's name does.
	randomName = "names.random"
	randomLen  = 32
	// madeAgain is that file's second line where the value was made while there
	// were key ledgers already.
	madeAgain = "made again"
	// maxAhead is how far ahead of the clock a record may be dated: a clock
	// that was corrected by a little, and no more.
	maxAhead = 5 * time.Minute
)

// The two ways an entry came to be charged: from the counts a reply reported,
// or whole, where nothing could say what the call cost.
const (
	chargePriced = "priced"
	chargeWhole  = "whole"
)

var (
	// blockRe is a block's name as the configuration spells it, which is also
	// what keeps it a single safe file name. A key's file is named longer than
	// any block may be, so the two never meet.
	blockRe     = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	keyFileRe   = regexp.MustCompile(`^key-[0-9a-f]{64}\.jsonl$`)
	keyDigestRe = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// entry is one line of a ledger. A settled entry is what calls opened in one
// hour and settled in one hour were charged; an open one (Open, with the ID its
// Reservation holds) is one call's ceiling, counted whole until it is settled.
type entry struct {
	// At is when the call was opened.
	At       time.Time `json:"at"`
	MicroUSD int64     `json:"micro_usd"`
	Open     bool      `json:"open,omitempty"`
	ID       string    `json:"id,omitempty"`
	// Settled is when the call was settled. A line without one that is not open
	// was charged the moment it was made.
	Settled time.Time `json:"settled,omitzero"`
	Block   string    `json:"block,omitempty"`
	// Key is the key's SHA-256, "" on an entry in a block's own file.
	Key string `json:"key_sha256,omitempty"`
	// Gated says, in a block's own file, that the entry is a call's that named its
	// key, and not one made by block alone.
	Gated bool `json:"gated,omitempty"`
	// LongestMS is the longest its caller said the call can last.
	LongestMS int64  `json:"longest_ms,omitempty"`
	Owner     *owner `json:"owner,omitempty"`
	// Released says the key was, or was about to be, handed to a request.
	Released bool   `json:"released,omitempty"`
	Charge   string `json:"charge,omitempty"`

	line int
}

// end is the last moment e counts in, and whether it has none: a call still
// open counts in every period until it is settled. One that names no owner,
// which nothing can ever show to have ended, counts where it was made.
func (e entry) end() (last time.Time, open bool) {
	switch {
	case e.Open && e.Owner != nil:
		return time.Time{}, true
	case e.Open || e.Settled.IsZero():
		return e.At, false
	}
	return e.Settled, false
}

// in reports whether e counts in the period from from up to, not including, to.
func (e entry) in(from, to time.Time) bool {
	last, open := e.end()
	return e.At.Before(to) && (open || !last.Before(from))
}

func (e entry) valid(keyed bool) bool {
	return !e.At.IsZero() && e.MicroUSD >= 0 && e.LongestMS >= 0 &&
		(e.Settled.IsZero() || !e.Open && !e.Settled.Before(e.At)) &&
		(e.Owner == nil || e.Owner.PID > 0) &&
		slices.Contains([]string{"", chargePriced, chargeWhole}, e.Charge) &&
		(e.Key == "" || keyDigestRe.MatchString(e.Key)) &&
		(!keyed || e.Key != "" && blockRe.MatchString(e.Block))
}

// stray is what a line that is not an entry says of whose it is.
type stray struct {
	Block string `json:"block"`
	Key   string `json:"key_sha256"`
}

// ledgerFile is one ledger as it was read.
type ledgerFile struct {
	name string
	// block is the block a file under a block's name is kept for, "" for a
	// key's file.
	block   string
	entries []entry
	// torn is the first line that is not an entry, 0 for none.
	torn int
	// strays say whose the lines of a key's file are that are not entries, where a
	// line says it.
	strays []stray
	// err is why the file could not be read at all.
	err     error
	written time.Time
	changed bool
}

func (f *ledgerFile) keyed() bool { return f.block == "" }

// unread reports whether no entry in f could be read.
func (f *ledgerFile) unread() bool { return f.err != nil || f.torn > 0 && len(f.entries) == 0 }

func (f *ledgerFile) refusal() error {
	if f.err != nil {
		return f.err
	}
	return notAnEntry(shown(f.name), f.torn)
}

// shown is a file of the ledger as a message names it.
func shown(name string) string { return abcdhome.Display(ledgerDir, name) }

// notAnEntry is the refusal of a ledger line that is not an entry, one with a
// member only a newer abcd knows among them: read without it, the line would be
// written back without it. The file holds the spend, so the remedy is the
// person's: a deleted ledger would let every start pass.
func notAnEntry(name string, line int) error {
	return fmt.Errorf("spend limit: %s line %d is not an entry this abcd can read; it holds what was spent and must stay as it is, so ask the person to update abcd if a newer one wrote that line, or else to fix it", name, line)
}

func blockFile(block string) string { return block + ".jsonl" }

// readFile is the ledger file name within root; one that is absent is empty.
func readFile(root *os.Root, name string) *ledgerFile {
	f := &ledgerFile{name: name}
	limit := int64(maxKeyLedgerLen)
	if !keyFileRe.MatchString(name) {
		f.block, limit = strings.TrimSuffix(name, ".jsonl"), maxLedgerLen
	}
	fi, err := root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return f
	}
	if err == nil {
		f.written = fi.ModTime()
		err = soleName(fi, shown(name))
	}
	if err != nil {
		f.err = err
		return f
	}
	raw, err := fsutil.ReadGuardedInRoot(root, name, limit)
	if errors.Is(err, os.ErrNotExist) {
		return f
	}
	if err != nil {
		f.err = fmt.Errorf("spend limit: %s could not be read (%v); it holds what was spent and must stay as it is, so ask the person to look at it", shown(name), err)
		return f
	}
	n := 0
	for text := range bytes.Lines(raw) {
		n++
		if text = bytes.TrimSpace(text); len(text) == 0 {
			continue
		}
		var e entry
		if len(text) > maxLine || jsonstrict.Decode(text, &e) != nil || !e.valid(f.keyed()) {
			if f.torn == 0 {
				f.torn = n
			}
			// In a key's file, what can be read of whose it is is kept, whatever else
			// is wrong with the line. A block's own file is that block's alone.
			var s stray
			if _ = json.Unmarshal(text, &s); f.keyed() && s != (stray{}) {
				f.strays = append(f.strays, s)
			}
			continue
		}
		e.line = n
		if !f.keyed() {
			e.Block = f.block
		}
		f.entries = append(f.entries, e)
	}
	return f
}

// soleName refuses a file with a second name (a hard link): through that name
// it could be changed without its own path being touched.
func soleName(fi fs.FileInfo, name string) error {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok && fi.Mode().IsRegular() && st.Nlink > 1 {
		return fmt.Errorf("spend limit: %s has another hard link, so it could be changed through that name; it must stay as it is, so ask the person to look at it", name)
	}
	return nil
}

// readAll is every ledger within root, in name order.
func readAll(root *os.Root) ([]*ledgerFile, error) {
	d, err := root.Open(".")
	if err != nil {
		return nil, fmt.Errorf("spend limit: %w", err)
	}
	defer d.Close()
	names, err := d.Readdirnames(-1)
	if err != nil {
		return nil, fmt.Errorf("spend limit: %s could not be listed (%v), so ask the person to look at it", abcdhome.Display(ledgerDir), err)
	}
	slices.Sort(names)
	var out []*ledgerFile
	for _, name := range names {
		if block, ok := strings.CutSuffix(name, ".jsonl"); ok && (keyFileRe.MatchString(name) || blockRe.MatchString(block)) {
			out = append(out, readFile(root, name))
		}
	}
	return out, nil
}

// write puts f back folded: one line for each hour opened, hour settled, key,
// block and charge (every period starts on an hour, so folding loses none of
// its spend, and the file's size follows time and not the number of calls), and
// each open reservation as a line of its own. A settled entry older than keep is
// dropped; an open one never is.
func (f *ledgerFile) write(root *os.Root, now time.Time) error {
	if f.torn > 0 || f.err != nil {
		return f.refusal()
	}
	type fold struct {
		at, settled        time.Time
		key, block, charge string
		gated              bool
	}
	sums := map[fold]int64{}
	var folds []fold
	var open []entry
	for _, e := range f.entries {
		if e.Open {
			open = append(open, e)
			continue
		}
		last, _ := e.end()
		if last.Before(now.Add(-keep)) {
			continue
		}
		k := fold{e.At.UTC().Truncate(time.Hour), last.UTC().Truncate(time.Hour), e.Key, e.Block, e.Charge, e.Gated}
		if _, ok := sums[k]; !ok {
			folds = append(folds, k)
		}
		sums[k] = satAdd(sums[k], e.MicroUSD)
	}
	slices.SortStableFunc(folds, func(a, b fold) int {
		if c := a.at.Compare(b.at); c != 0 {
			return c
		}
		return a.settled.Compare(b.settled)
	})
	var kept []entry
	for _, k := range folds {
		kept = append(kept, entry{At: k.at, Settled: k.settled, MicroUSD: sums[k], Key: k.key, Block: k.block, Charge: k.charge, Gated: k.gated})
	}
	var out bytes.Buffer
	for _, e := range append(kept, open...) {
		line, err := json.Marshal(e)
		if err != nil {
			return err
		}
		out.Write(append(line, '\n'))
	}
	if err := fsutil.WriteFileAtomicInRoot(root, f.name, out.Bytes(), abcdhome.FileMode); err != nil {
		return fmt.Errorf("spend limit: %s could not be written: %v", shown(f.name), err)
	}
	f.changed = false
	return nil
}

// account is whose ledger a call is held to: its block and, where it names a
// key, that key's digest and its file.
type account struct {
	block   string
	digest  string
	keyFile string
	// byKey is set where the entries go to the key's file and hold its digest;
	// they go to the block's otherwise, and hold none.
	byKey bool
	// random is when the random value was written, zero where there is none, and
	// again is set for one made while there were key ledgers already.
	random time.Time
	again  bool
}

// file is the ledger a's entries go to.
func (a account) file() string {
	if a.byKey {
		return a.keyFile
	}
	return blockFile(a.block)
}

// anyones reports whether a key's ledger last written at written could be a's
// whatever its name is: the random value may have been another when it was named.
func (a account) anyones(written time.Time) bool {
	return a.digest != "" && (a.again || a.random.IsZero() || !a.random.Before(written))
}

// accountOf is the account of a call on block with key, unset for a call made
// by block alone; google says that block is a Vertex block at one of Google's own
// addresses. The random value a key's file is named under is made on the first
// call whose entries go to one.
func accountOf(b *book, block string, key machineload.Secret, google bool) (account, error) {
	a := account{block: block}
	if !key.IsSet() {
		return a, nil
	}
	random, err := randomValue(b, google)
	if err != nil {
		return account{}, err
	}
	digest := sha256.Sum256([]byte(key.Reveal()))
	a.digest, a.byKey, a.random, a.again = hex.EncodeToString(digest[:]), google, random.written, random.again
	if random.value != nil {
		mac := hmac.New(sha256.New, random.value)
		mac.Write([]byte(key.Reveal()))
		a.keyFile = "key-" + hex.EncodeToString(mac.Sum(nil)) + ".jsonl"
	}
	return a, nil
}

// random is the random value key ledgers are named under, its value nil where
// there is none.
type random struct {
	value   []byte
	written time.Time
	// again is set for one made while there were key ledgers already.
	again bool
}

// randomValue reads b's random value, and makes one where there is none and
// create says so. One that is there and cannot be read refuses: a new one in its
// place would hide the ledgers named under it from the check that a file which
// cannot be read might be the caller's.
func randomValue(b *book, create bool) (random, error) {
	name := shown(randomName)
	refuse := func(why string) (random, error) {
		return random{}, fmt.Errorf("spend limit: %s %s; each key's ledger is named with it, so it must stay as it is: ask the person to look at it", name, why)
	}
	raw, err := fsutil.ReadGuardedInRoot(b.root, randomName, 4096)
	if errors.Is(err, os.ErrNotExist) {
		if !create {
			return random{}, nil
		}
		value := make([]byte, randomLen)
		if _, err := rand.Read(value); err != nil {
			return random{}, fmt.Errorf("spend limit: %w", err)
		}
		raw = []byte(hex.EncodeToString(value) + "\n")
		if slices.ContainsFunc(b.files, (*ledgerFile).keyed) {
			raw = append(raw, madeAgain+"\n"...)
		}
		if err := fsutil.WriteFileAtomicInRoot(b.root, randomName, raw, abcdhome.FileMode); err != nil {
			return random{}, fmt.Errorf("spend limit: %s could not be written: %v", name, err)
		}
	} else if err != nil {
		return refuse(fmt.Sprintf("could not be read (%v)", err))
	}
	fi, err := b.root.Lstat(randomName)
	if err != nil {
		return refuse(fmt.Sprintf("could not be read (%v)", err))
	}
	if err := soleName(fi, name); err != nil {
		return random{}, err
	}
	text, again := strings.CutSuffix(strings.TrimSpace(string(raw)), "\n"+madeAgain)
	value, err := hex.DecodeString(text)
	if err != nil || len(value) < randomLen {
		// The decoder's own words quote what it read.
		return refuse("does not hold a whole random value")
	}
	return random{value: value, written: fi.ModTime(), again: again}, nil
}

// theirs reports whether f is a's own ledger: the one its key or its block
// names, its block's older one, any other that holds its key's digest, and one
// with a line that is not an entry and says it is a's.
func (f *ledgerFile) theirs(a account) bool {
	return a.keyFile != "" && f.name == a.keyFile || f.block == a.block ||
		a.digest != "" && slices.ContainsFunc(f.entries, func(e entry) bool { return e.Key == a.digest }) ||
		slices.ContainsFunc(f.strays, func(s stray) bool { return s.Block == a.block || a.digest != "" && s.Key == a.digest })
}

// counted is every entry that counts for a: those of its key and those of its
// block, whichever ledger they are in. It refuses where what a spent cannot be
// known, and hands warn what another account's ledger hides from it.
func counted(files []*ledgerFile, a account, now time.Time, warn func(string)) ([]entry, error) {
	var out []entry
	for _, f := range files {
		if f.err != nil || f.torn > 0 {
			switch {
			case f.theirs(a):
				return nil, f.refusal()
			case !f.keyed():
				continue
			case f.unread() && a.anyones(f.written):
				return nil, fmt.Errorf("%w (%s is gone or was made again, so this ledger could be this account's own)", f.refusal(), shown(randomName))
			case f.unread():
				warn(fmt.Sprintf("a key's spending ledger could not be read, so calls on that key are refused, and what it holds of provider %s's is not counted here: %v", a.block, f.refusal()))
				continue
			}
		}
		found := false
		for _, e := range f.entries {
			if e.Block != a.block && (a.digest == "" || e.Key != a.digest) {
				continue
			}
			found = true
			for _, at := range []time.Time{e.At, e.Settled} {
				if at.After(now.Add(maxAhead)) {
					return nil, fmt.Errorf("spend limit: %s line %d is dated %s, ahead of this computer's clock (%s), so what was spent when cannot be told and nothing is started; ask the person to put the clock or that line right, or wait until the clock passes it",
						shown(f.name), e.line, at.UTC().Format(time.RFC3339), now.Format(time.RFC3339))
				}
			}
			out = append(out, e)
		}
		if found && f.torn > 0 {
			warn(fmt.Sprintf("line %d of %s, the ledger of an earlier key of provider %s, is not an entry this abcd can read, so what it holds is not counted; ask the person to update abcd if a newer one wrote that line, or else to fix it", f.torn, shown(f.name), a.block))
		}
	}
	return out, nil
}
