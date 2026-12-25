package autonomy

import (
	"context"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// livework_rides_deadline_test.go: the deadline half of test 18. It calls the
// ride's own function, so it stands apart from livework_rides_test.go, which
// builds against the reader without it.

// TestRideDeadlineInTheBranchListing: a deadline that ends the branch listing
// marks the reading cut short and marks no item live.
func TestRideDeadlineInTheBranchListing(t *testing.T) {
	f := rideFx(t)
	head := f.head("feat/bundle")
	runs := []liveRun{{pid: livePID, dir: f.root, head: head, since: time.Now()}}
	wts := []gitutil.Worktree{{Path: f.root, Branch: "refs/heads/feat/bundle", Head: head}}
	read := func(ctx context.Context) *owedReader {
		r := &owedReader{ctx: ctx, root: f.root, receiptsMinted: true, list: listing{read: true}, defName: "main",
			items: []OwedItem{{Kind: OwedUnpushed, Capped: true, Branch: "feat/inner", Head: f.head("feat/inner")}}}
		r.markRiding([]int{0}, runs, wts)
		return r
	}
	if r := read(context.Background()); r.items[0].Live == nil {
		t.Fatal("the fixture must ride while the deadline holds")
	}
	spent, cancel := context.WithCancel(context.Background())
	cancel()
	if r := read(spent); !r.cut || r.items[0].Live != nil {
		t.Fatalf("a spent deadline: cut %v, live %+v; want cut short, nothing live", r.cut, r.items[0].Live)
	}
}
