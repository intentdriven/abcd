package matrix

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"testing"
)

// The tests in this file are iss-2612230850568674: within one pair of copies
// only two orders are possible, so two judges who order it at random agree half
// the time, and the order figure says so.

// eightCopies are two models' copies, four each.
var eightCopies = []string{"a/1", "a/2", "a/3", "a/4", "b/1", "b/2", "b/3", "b/4"}

// TestTwoJudgesInReversedOrderHaveAnOrderAlphaOfMinusOne: judges who disagree
// on every pair are as far from agreement as two orders allow, and judges with
// one ranking between them agree wholly.
func TestTwoJudgesInReversedOrderHaveAnOrderAlphaOfMinusOne(t *testing.T) {
	reversed := make([]string, len(eightCopies))
	for i, c := range eightCopies {
		reversed[len(eightCopies)-1-i] = c
	}
	for _, tc := range []struct {
		name           string
		second         []string
		alpha, percent float64
	}{
		{"reversed", reversed, -1, 0},
		{"the same", eightCopies, 1, 1},
	} {
		_, order := agreement([]JudgeRanking{
			writingRanking("j1", nil, eightCopies...),
			writingRanking("j2", nil, tc.second...),
		}, [32]byte{5})
		if order.Alpha == nil || !near(*order.Alpha, tc.alpha, 1e-12) || order.Percent == nil || *order.Percent != tc.percent ||
			order.Interval == nil || order.Units != 28 {
			t.Errorf("%s: the order agreement = %+v; want alpha %v, percentage %v, over 28 pairs with an interval",
				tc.name, order, tc.alpha, tc.percent)
		}
	}
}

// TestJudgesWhoOrderAtRandomHaveAnOrderAlphaNearNought: over many seeded draws
// of three judges ranking at random, the order figure averages nought, at few
// copies and at many.
func TestJudgesWhoOrderAtRandomHaveAnOrderAlphaNearNought(t *testing.T) {
	const draws = 100
	for _, copies := range [][]string{eightCopies[:4], eightCopies} {
		rng := rand.New(rand.NewPCG(1, 2))
		var sum float64
		for range draws {
			var rankings []JudgeRanking
			for j := range 3 {
				order := make([]string, len(copies))
				for i, p := range rng.Perm(len(copies)) {
					order[i] = copies[p]
				}
				rankings = append(rankings, writingRanking(fmt.Sprintf("j%d", j+1), nil, order...))
			}
			_, a := agreement(rankings, [32]byte{5})
			if a.Alpha == nil {
				t.Fatalf("the order agreement is not estimable: %+v", a)
			}
			sum += *a.Alpha
		}
		if mean := sum / draws; math.Abs(mean) > 0.1 {
			t.Errorf("%d copies: judges who rank at random average an order alpha of %.2f; want about nought", len(copies), mean)
		}
	}
}

// TestOnePairJudgedIsNotEstimable: one pair of copies is one draw between two
// orders, so three judges who agree on it may as well have chosen at random: no
// alpha and no interval, and the percentage still given.
func TestOnePairJudgedIsNotEstimable(t *testing.T) {
	_, order := agreement([]JudgeRanking{
		writingRanking("j1", nil, "a/1", "b/1"),
		writingRanking("j2", nil, "a/1", "b/1"),
		writingRanking("j3", nil, "a/1", "b/1"),
	}, [32]byte{5})
	if order.Alpha != nil || order.Interval != nil || order.NotEstimable == "" || order.Units != 1 ||
		order.Percent == nil || *order.Percent != 1 {
		t.Errorf("the order agreement over one pair = %+v; want it not estimable, saying why, with its percentage", order)
	}
}

// TestOneJudgedPairAdvisesMoreCopies: where the judges all ranked the same two
// copies, what would let their agreement be estimated is more copies, not an
// overlap they already have.
func TestOneJudgedPairAdvisesMoreCopies(t *testing.T) {
	r, _, m, rec := reportLab(t)
	writingRunOf(t, r, m, rec, 1, 3)
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Writing) != 1 || rep.Writing[0].Agreement == nil || rep.Writing[0].Agreement.Order.Units != 1 {
		t.Fatalf("writing reports = %+v; want doc-page's one judged pair", rep.Writing)
	}
	said := strings.Join(rep.Improvements, "\n")
	if !strings.Contains(said, "add copies to doc-page") || strings.Contains(said, "overlap the judges' subsets of doc-page") {
		t.Errorf("the improvements for one judged pair = %s; want more copies, not more overlap", said)
	}
}
