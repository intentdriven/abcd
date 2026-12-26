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

func textName(name string) func() string { return func() string { return name } }

// Many reported strings that stand on top of one another in a text are sought
// in memory that does not grow with how often they stand there.
func TestMaskingManyStringsStaysSmall(t *testing.T) {
	var values []string
	for n := 16; n <= 200; n++ {
		values = append(values, strings.Repeat("a", n))
	}
	var found secrets
	if err := found.note(capture.Secrets{Values: values}, textName("one")); err != nil {
		t.Fatal(err)
	}
	text := strings.Repeat(strings.Repeat("b", 200)+"\n", 200) + strings.Repeat("a", 200)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	from, err := found.standing(context.Background(), text)
	runtime.ReadMemStats(&after)
	if err != nil || from == nil || from() != "one" {
		t.Fatalf("not found, %v", err)
	}
	if got := after.TotalAlloc - before.TotalAlloc; got > 8<<20 {
		t.Fatalf("seeking allocated %d bytes", got)
	}
}

// A reported string is sought wherever it stands, and named by the first text
// that reported it; one too short to be told from a word is not sought, nor is
// any inside the scanner's own placeholders.
func TestMaskingSeeksWhatCanBeASecret(t *testing.T) {
	var found secrets
	if err := found.note(capture.Secrets{Values: []string{"pw123456", "seven77", "redacted"},
		KeyLines: []string{"Zm9vYmFyZm9vYmFy", "shortKeyLine123"}}, textName("first")); err != nil {
		t.Fatal(err)
	}
	if err := found.note(capture.Secrets{Values: []string{"pw123456", "another1"}}, textName("second")); err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]string{
		"the pw123456 here":        "first",
		"+Zm9vYmFyZm9vYmFy":        "first",
		"and another1":             "second",
		"seven77 shortKeyLine123":  "",
		"a [redacted-email] stays": "",
		"redacted alone":           "first",
	} {
		from, err := found.standing(context.Background(), text)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if from != nil {
			got = from()
		}
		if got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

// A run that is cancelled stops while its material is being looked over.
func TestMaskingStopsWhenTheRunIsCancelled(t *testing.T) {
	var found secrets
	if err := found.note(capture.Secrets{Values: []string{"abcdefgh"}}, textName("one")); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := found.standing(ctx, "one line\n"); !errors.Is(err, context.Canceled) {
		t.Fatalf("%v", err)
	}
}

// The review's own call asks for its wait to hold until the answer begins.
func TestTheReviewCallHoldsItsWait(t *testing.T) {
	if ctx, _ := watchSend(context.Background(), 1); !modelapi.Held(ctx) {
		t.Fatal("the call's context does not hold the wait")
	}
}
