package cli

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// rateTableRel is the rate table of the tree being cut, which is the one a
// release ships: this binary's own copy may be another tree's.
const rateTableRel = "internal/core/spendlimit/rates.json"

// maxRateTable bounds the read of it.
const maxRateTable = 1 << 20

// rateTablePreflight measures the rate table of the tree at repoRoot for a cut on
// the day now is in. It lives on this side of the boundary for the reason
// citationPreflight does. Only a tree that holds no table yields nil; one that
// cannot be read or parsed is reported as unreadable, and refuses.
func rateTablePreflight(repoRoot string, now time.Time) *launch.RateTablePreflight {
	unreadable := func(err error) *launch.RateTablePreflight {
		return &launch.RateTablePreflight{Unreadable: termsafe.Sanitize(scrubPaths(err))}
	}
	if _, err := os.Lstat(filepath.Join(repoRoot, filepath.FromSlash(rateTableRel))); errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return nil
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return unreadable(err)
	}
	defer func() { _ = root.Close() }()
	raw, err := fsutil.ReadGuardedInRoot(root, rateTableRel, maxRateTable)
	if err != nil {
		return unreadable(err)
	}
	table, err := spendlimit.ParseRates(raw)
	if err != nil {
		return unreadable(err)
	}
	pre := &launch.RateTablePreflight{Day: now.UTC().Truncate(24 * time.Hour)}
	for _, r := range table.Rates {
		pre.Entries = append(pre.Entries, launch.RateTableEntry{Model: r.Model, Preview: r.Preview, Read: r.Read, Days: r.Days()})
	}
	return pre
}

// pricesView is what the screens say of the rate table for a Vertex account: for
// each of its models, the day its price was read and until when that prices it.
// The table's own date is no model's, so it is not said.
type pricesView struct {
	Models []modelPrice `json:"models"`
}

type modelPrice struct {
	Model   string `json:"model"`
	Preview bool   `json:"preview"`
	// Read is the day the oldest page of the model's own entry was read.
	Read string `json:"read,omitempty"`
	// LastDay is the last UTC day the model's entry prices it, and NoPrice why
	// there is none.
	LastDay string `json:"last_day,omitempty"`
	NoPrice string `json:"no_price,omitempty"`
}

// screenRates is the table the screens read; a test gives them a made-up one.
var screenRates = spendlimit.ShippedRates

// pricesOf is p's models in the rate table, nil for an account that is not Vertex:
// the table holds no price for any other.
func pricesOf(p oracle.Provider) *pricesView {
	if p.Kind() != oracle.KindVertex {
		return nil
	}
	table, err := screenRates()
	if err != nil {
		// A test holds the shipped table, so this is a build nobody tested.
		return &pricesView{Models: []modelPrice{{Model: strings.Join(p.Models, ", "), NoPrice: err.Error()}}}
	}
	v := &pricesView{Models: []modelPrice{}}
	for _, model := range p.Models {
		m := modelPrice{Model: model}
		if r, none := table.Entry(model); none != "" {
			m.NoPrice = none
		} else {
			m.Preview, m.Read, m.LastDay = r.Preview, r.Read.Format(time.DateOnly), r.LastDay().Format(time.DateOnly)
		}
		v.Models = append(v.Models, m)
	}
	return v
}

// lines are v as the screens draw it, each short enough for a narrow window.
func (v *pricesView) lines() []string {
	if v == nil {
		return nil
	}
	var out []string
	for _, m := range v.Models {
		kind := "a fixed version"
		if m.Preview {
			kind = "a preview"
		}
		if m.NoPrice != "" {
			out = append(out, m.Model+" has no price in abcd's table")
			continue
		}
		out = append(out, m.Model+" is "+kind+", priced through "+m.LastDay, m.Model+"'s price was read on "+m.Read)
	}
	return out
}

// keyVariable is the environment variable the credential name is kept in, by name
// and never its value, "" where it is kept anywhere else.
func keyVariable(home, name string) string {
	return credential.EnvName(home, name)
}
