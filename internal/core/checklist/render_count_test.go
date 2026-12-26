package checklist_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// render_count_test.go — no item drops out of a render silently: one that is
// not printed is in the number its last line gives, however long the rest.

func TestEveryItemIsShownOrCountedBesideALongReason(t *testing.T) {
	c := sample()
	c.Items = nil
	for i := range 3 {
		c.Items = append(c.Items, checklist.Item{
			ID: fmt.Sprintf("item-%d", i), Title: strings.Repeat("t", 40), State: checklist.Working,
		})
	}
	res := checklist.Result{Checklist: c, Source: checklist.FromFile, Warn: true,
		Reason: "Passed over, because " + strings.Repeat("é long clause ", 40)}
	// The count's own line is under 100 bytes.
	for budget := 100; budget <= 1200; budget++ {
		text := checklist.Render(res, budget)
		if len(text) > budget {
			t.Fatalf("budget %d: the render is %d bytes", budget, len(text))
		}
		left := 3 - strings.Count(text, "\n- [")
		if left == 0 {
			continue
		}
		if !strings.Contains(text, fmt.Sprintf("%d more item", left)) {
			t.Fatalf("budget %d: %d items neither shown nor counted:\n%s", budget, left, text)
		}
		if !strings.HasPrefix(text, "Passed over") && budget > 150 {
			t.Fatalf("budget %d: nothing of the reason is left:\n%s", budget, text)
		}
		if strings.ContainsRune(text, '\uFFFD') || strings.ToValidUTF8(text, "?") != text {
			t.Fatalf("budget %d: the reason is cut inside a character:\n%q", budget, text)
		}
	}
}

// A line added after the render takes room from done items only: never from an
// open one, the count or the reason.
func TestAnAddedLineTakesNothingFromTheReasonOrTheCount(t *testing.T) {
	c := sample()
	c.Items = []checklist.Item{{ID: "open-one", Title: strings.Repeat("t", 80), State: checklist.Working}}
	res := checklist.Result{Checklist: c, Source: checklist.FromFile, Warn: true,
		Reason: "Passed over, because " + strings.Repeat("clause ", 30)}
	line := strings.Repeat("l", 120) + "\n"
	full := checklist.Render(res, 10_000)
	for budget := 100; budget <= len(full)+len(line)+10; budget++ {
		plain := checklist.Render(res, budget)
		text, placed := checklist.RenderWith(res, budget, line)
		if len(text) > budget {
			t.Fatalf("budget %d: %d bytes", budget, len(text))
		}
		if !placed {
			if text != plain {
				t.Fatalf("budget %d: a line not placed changed the render:\n%s", budget, text)
			}
			continue
		}
		if !strings.HasSuffix(text, line) {
			t.Fatalf("budget %d: placed, and not there:\n%s", budget, text)
		}
		body := strings.TrimSuffix(text, line)
		if strings.Contains(plain, res.Reason) && !strings.Contains(body, res.Reason) {
			t.Fatalf("budget %d: the line cut the reason:\n%s", budget, text)
		}
		if plain != "" && body == "" {
			t.Fatalf("budget %d: the line took the whole render:\n%s", budget, text)
		}
		if strings.Contains(plain, "open-one") && !strings.Contains(body, "open-one") {
			t.Fatalf("budget %d: the line took an open item:\n%s", budget, text)
		}
		if budget >= 100 && !strings.Contains(body, "open-one") && !strings.Contains(body, "1 more item") {
			t.Fatalf("budget %d: the item is neither shown nor counted:\n%s", budget, text)
		}
	}
}
