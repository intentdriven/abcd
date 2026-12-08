package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// driveCheckoutLine is the line `abcd implement status` prints under the drive's state
// line for a declined fast-forward of its checkout (spc-2611251808377435 step 6):
// `checkout: <n> behind origin/<default> since <time>, not fast-forwarded: <sentence>`,
// the paths after the sentence in brackets, the time worded as the board words a named
// end (driveUntil) in loc. Every word the block carries is masked and its home
// redacted. "" where there is no block.
func driveCheckoutLine(c *loop.DriveCheckout, now time.Time, loc *time.Location) string {
	if c == nil {
		return ""
	}
	since := c.Since
	why := checkoutText(c.Sentence)
	if len(c.Paths) > 0 {
		paths := make([]string, 0, len(c.Paths))
		for _, p := range c.Paths {
			paths = append(paths, checkoutText(p))
		}
		why += " (" + strings.Join(paths, ", ") + ")"
	}
	return fmt.Sprintf("checkout: %d behind origin/%s since %s, not fast-forwarded: %s",
		c.Behind, checkoutText(c.Default), driveUntil(&since, now, loc), strings.TrimSpace(why))
}

// checkoutText is a word of the checkout's block as the status prints it: its home
// redacted and every control rune masked, on one line.
func checkoutText(s string) string {
	return strings.TrimSpace(termsafe.SanitizeLine(fsutil.RedactHome(s)))
}
