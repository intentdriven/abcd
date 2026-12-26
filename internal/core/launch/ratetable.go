package launch

// The rate-table release gate (itd-2612232132490271).
//
// A tree that holds abcd's rate table prices paid calls from figures copied by
// hand from the provider's page, and each stops pricing once its reading is too
// old. A release cut close to that day would ship an abcd that soon prices
// nothing, so the cut is refused while a refresh is still a small change: the
// preview names what refuses it, and `abcd launch ship` refuses.
//
// The measurement is NOT taken here, for the reason the citation baseline's is
// not: the table's reader sits above this package, so the front door that holds
// both reads the tree's own table and hands it in as data.

import (
	"fmt"
	"strconv"
	"time"
)

// rateTableMargin is how many days an entry must still price after the cut.
const rateTableMargin = 14

// rateTableRefresh is the step every refusal names.
const rateTableRefresh = "read again every page the table names and update internal/core/spendlimit/rates.json, as commands/launch.md says"

// RateTablePreflight is the tree's rate table, measured by the caller. A nil
// pointer means the tree holds none, and the gate reports itself as not armed.
type RateTablePreflight struct {
	// Unreadable, when non-empty, is why the table could not be read. It is not
	// "not armed": the tree holds a table, and a cut would ship it.
	Unreadable string
	// Day is the UTC day of the cut.
	Day     time.Time
	Entries []RateTableEntry
}

// RateTableEntry is one model's entry: when its pages were read and for how many
// days after that it prices.
type RateTableEntry struct {
	Model   string
	Preview bool
	Read    time.Time
	Days    int
}

// age is how many whole days before day the entry was read.
func (e RateTableEntry) age(day time.Time) int { return int(day.Sub(e.Read).Hours() / 24) }

// rateTableGate renders the gate's dry-run disposition.
func rateTableGate(pre *RateTablePreflight) GateSummary {
	const name = "rate-table"
	if pre == nil {
		return GateSummary{Name: name, Status: "not_armed", Detail: "this tree holds no rate table"}
	}
	if pre.Unreadable != "" {
		return GateSummary{Name: name, Status: "ran", Detail: "the rate table could not be read: " + pre.Unreadable}
	}
	detail := strconv.Itoa(len(pre.Entries)) + " entries"
	if len(pre.Entries) == 1 {
		detail = "1 entry"
	}
	var first *RateTableEntry
	for i, e := range pre.Entries {
		if first == nil || e.Read.AddDate(0, 0, e.Days).Before(first.Read.AddDate(0, 0, first.Days)) {
			first = &pre.Entries[i]
		}
	}
	if first != nil {
		detail += "; the first to stop is " + first.Model + ", read on " + first.Read.Format(time.DateOnly) + ", whose last day is " +
			first.Read.AddDate(0, 0, first.Days).Format(time.DateOnly)
	}
	return GateSummary{Name: name, Status: "ran", Detail: detail}
}

// RateTableRefusals lists the entries a release would be cut too close to the
// last day of, each line opening with the gate's name as every gate's does: a preview read more than 16 days before, or a fixed version more
// than 76, each passing its limit within rateTableMargin days.
func RateTableRefusals(pre *RateTablePreflight) []string {
	if pre == nil {
		return nil
	}
	if pre.Unreadable != "" {
		return []string{"rate-table: could not be read (" + pre.Unreadable + "); a release must not ship prices nobody can check"}
	}
	if len(pre.Entries) == 0 {
		return []string{"rate-table: it holds no entry; " + rateTableRefresh}
	}
	var out []string
	for _, e := range pre.Entries {
		kind := "a fixed version"
		if e.Preview {
			kind = "a preview"
		}
		read, age := e.Read.Format(time.DateOnly), e.age(pre.Day)
		switch {
		case age < 0:
			out = append(out, fmt.Sprintf("rate-table: %s says it was read on %s, after the day of this cut, %s; correct the date or the clock",
				e.Model, read, pre.Day.Format(time.DateOnly)))
		case age > e.Days-rateTableMargin:
			out = append(out, fmt.Sprintf("rate-table: %s (%s) was read on %s, %d days ago, and a cut takes one read at most %d days before it; %s",
				e.Model, kind, read, age, e.Days-rateTableMargin, rateTableRefresh))
		}
	}
	return out
}
