package ahoy

import (
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/termsafe"
)

// refusedAnswerNote says that an answer to the value question key was not one
// of its choices, so the setting was not saved, and how to give it without
// being asked: the documented `yes |` pipe answers "y", which no question
// accepts (iss-2610020700263496, iss-2610121224332411). The setting and the
// flag are the ones valueFlags names for key.
func refusedAnswerNote(key string, choices []string, answer string) string {
	var flag, field string
	for _, f := range valueFlags {
		if f.key == key {
			flag, field = f.flag, f.field
		}
	}
	ways := make([]string, len(choices))
	for i, c := range choices {
		ways[i] = flag + " " + c
	}
	with := ways[len(ways)-1]
	if len(ways) > 1 {
		with = strings.Join(ways[:len(ways)-1], ", ") + " or " + with
	}
	return "the answer " + termsafe.Sanitize(strconv.Quote(answer)) + " to " + key + " names none of " +
		strings.Join(choices, ", ") + ", so " + field + " was not saved; run abcd ahoy install again with " + with
}
