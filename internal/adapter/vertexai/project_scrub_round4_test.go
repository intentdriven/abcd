package vertexai

import (
	"strings"
	"testing"
)

// A domain-scoped project id is withheld whole whatever plain word comes
// before it.
func TestAScopedIDAfterAnyWordIsWithheld(t *testing.T) {
	for _, s := range []string{
		"the project for example.com:acme-reviews was refused",
		"project of example.com:acme-reviews",
		"projects belonging to example.com:acme-reviews",
	} {
		got := withoutProject(s, "")
		if strings.Contains(got, "acme-reviews") || strings.Contains(got, "example.com") {
			t.Errorf("%q became %q", s, got)
		}
	}
}
