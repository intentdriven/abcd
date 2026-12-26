package landreview

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/core/capture"
)

// Many reported strings that stand on top of one another in a text are sought
// in memory that does not grow with how often they stand there.
func TestMaskingManyStringsStaysSmall(t *testing.T) {
	var values []string
	for n := 16; n <= 200; n++ {
		values = append(values, strings.Repeat("a", n))
	}
	var found secrets
	if err := found.note(capture.Secrets{Values: values}); err != nil {
		t.Fatal(err)
	}
	text := strings.Repeat(strings.Repeat("a", 200)+"\n", 200)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	drop, err := found.covered(context.Background(), text, nil)
	runtime.ReadMemStats(&after)
	if err != nil || len(drop) != 200 {
		t.Fatalf("%d lines, %v", len(drop), err)
	}
	if got := after.TotalAlloc - before.TotalAlloc; got > 8<<20 {
		t.Fatalf("masking allocated %d bytes", got)
	}
}

// A string is sought wherever it stands inside a line; a mark with no letters
// to speak of is not.
func TestMaskingSeeksWhatCanBeASecret(t *testing.T) {
	var found secrets
	if err := found.note(capture.Secrets{Values: []string{"pw12", "}", `{"`}, KeyLines: []string{"Zm9vYmFy"}}); err != nil {
		t.Fatal(err)
	}
	drop, err := found.covered(context.Background(), "func x() {\"\n}\nthe pw12 here\n+Zm9vYmFy\nplain\n", []int{2})
	if err != nil {
		t.Fatal(err)
	}
	if len(drop) != 3 || !drop[2] || !drop[3] || !drop[4] {
		t.Fatalf("lines blanked: %v", drop)
	}
}

// A run that is cancelled stops while its material is being masked.
func TestMaskingStopsWhenTheRunIsCancelled(t *testing.T) {
	var found secrets
	if err := found.note(capture.Secrets{Values: []string{"abcdefgh"}}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := found.covered(ctx, "one line\n", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("%v", err)
	}
}

// The review's own call asks for its wait to hold until the answer begins.
func TestTheReviewCallHoldsItsWait(t *testing.T) {
	if ctx, _ := watchSend(context.Background(), 1); !modelapi.Held(ctx) {
		t.Fatal("the call's context does not hold the wait")
	}
}
