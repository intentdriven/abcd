package matrix

import (
	"fmt"
	"maps"
	"slices"

	"github.com/intentdriven/abcd/internal/core/layered"
)

// CapKey is the person's machine-wide spending cap for a matrix run with a
// metered cell (decision 17), read from ~/.abcd.noindex/config.json. A
// repository's .abcd/config.json may not set it: a committed file never sets
// anybody's spending.
const CapKey = "matrix.spend_cap"

// CostPerCopyKey is the person's own price for one copy of each metered model,
// by its route <provider>/<model>, read from ~/.abcd.noindex/config.json alone:
// a price in a repository's .abcd/config.json is ignored, since a committed
// file never says what anybody's copies cost. An experiment puts it in its
// declaration; a run declared by hand names its own.
const CostPerCopyKey = "matrix.cost_per_copy"

// matrixKeys are the keys under the matrix namespace.
var matrixKeys = []string{"spend_cap", "cost_per_copy"}

// ResolvedCap is the cap a run spends under and where it came from: the run's
// own declaration, which overrides the person's machine-wide figure, or that
// figure. Both empty means no cap is named anywhere; abcd never supplies one.
type ResolvedCap struct {
	Cap    *Money
	Origin string // CapFromRun, CapFromMachine, or ""
}

// resolveCap resolves the run's spending cap from the declaration's own
// figure and the layered configuration at r. The matrix namespace is claimed,
// so a misspelt key under it is refused naming its file; a figure in the
// repository layer is refused naming its file; a machine figure that is not a
// positive amount in usd is refused naming its file.
func resolveCap(r layered.Roots, run *Money) (ResolvedCap, error) {
	s, err := layered.Load(layered.Config, r)
	if err != nil {
		return ResolvedCap{}, err
	}
	if err := s.Claim("matrix", matrixKeys...); err != nil {
		return ResolvedCap{}, err
	}
	found, err := s.Lookup(CapKey)
	if err != nil {
		return ResolvedCap{}, err
	}
	var machine *Money
	for _, f := range found {
		switch f.Layer {
		case layered.Repo:
			return ResolvedCap{}, fmt.Errorf("%s (repo layer): %s sets a spending cap, which only the person's own %s or the run's declaration may; a committed file never sets anybody's spending",
				f.Origin, CapKey, layered.Config.MachineOrigin())
		case layered.Machine:
			m, err := layered.Decode[Money](f.Raw)
			if err != nil {
				return ResolvedCap{}, fmt.Errorf("%s (machine layer): %s: %v", f.Origin, CapKey, err)
			}
			if err := m.validate(); err != nil {
				return ResolvedCap{}, fmt.Errorf("%s (machine layer): %s: %v", f.Origin, CapKey, err)
			}
			machine = &m
		}
	}
	if run != nil {
		c := *run
		return ResolvedCap{Cap: &c, Origin: CapFromRun}, nil
	}
	if machine != nil {
		return ResolvedCap{Cap: machine, Origin: CapFromMachine}, nil
	}
	return ResolvedCap{}, nil
}

// costsPerCopy is the person's price for one copy of each model they priced.
// A price that is not a positive amount in usd is refused naming the file and
// the model, and a repository's is ignored, which the note says.
func costsPerCopy(r layered.Roots) (map[string]Money, []string, error) {
	s, err := layered.Load(layered.Config, r)
	if err != nil {
		return nil, nil, err
	}
	if err := s.Claim("matrix", matrixKeys...); err != nil {
		return nil, nil, err
	}
	found, err := s.Lookup(CostPerCopyKey)
	if err != nil {
		return nil, nil, err
	}
	var prices map[string]Money
	var notes []string
	for _, f := range found {
		if f.Layer != layered.Machine {
			notes = append(notes, fmt.Sprintf("%s (%s layer): %s is ignored: a price is the person's own, set in %s", f.Origin, f.Layer, CostPerCopyKey, layered.Config.MachineOrigin()))
			continue
		}
		refuse := func(err error) (map[string]Money, []string, error) {
			return nil, notes, fmt.Errorf("%s (machine layer): %s: %w", f.Origin, CostPerCopyKey, err)
		}
		if prices, err = layered.Decode[map[string]Money](f.Raw); err != nil {
			return refuse(fmt.Errorf(`it is not a price by model, such as {"<provider>/<model>": {"amount": 0.4, "unit": "usd"}}: %w`, err))
		}
		for _, model := range slices.Sorted(maps.Keys(prices)) {
			if err := prices[model].validate(); err != nil {
				return refuse(fmt.Errorf("%q: %w", clip(model), err))
			}
		}
	}
	return prices, notes, nil
}

// refuseUnpriced refuses an experiment's cell that spends and has no price for one
// copy, so an experiment always has a figure. The lab's own plan takes one and
// says its cost is not estimated.
func refuseUnpriced(d Declaration, cells []PlannedCell) error {
	price := map[string]*Money{}
	for _, c := range d.cells() {
		price[c.ID] = c.CostPerCopy
	}
	for _, c := range cells {
		if c.Source.Metered() && price[c.Cell] == nil {
			return fmt.Errorf("cell %s: it spends money, and you have set no price for one copy of it: set %s in %s, with an entry for %s",
				c.Cell, CostPerCopyKey, layered.Config.MachineOrigin(), clip(c.Model))
		}
	}
	return nil
}
