package gitutil

import (
	"slices"
	"testing"
)

// TestAnIndexListingThatIsCutOrDoesNotParseIsRefused: a listing the reader
// cannot read whole is an error, never a shorter listing.
func TestAnIndexListingThatIsCutOrDoesNotParseIsRefused(t *testing.T) {
	good := "H 100644 78981922613b2afb6025042ff6bd878ac1994e85 0\ta\nb\x00S 160000 61780798228d17af2d34fce4cfbdf35556832472 0\tsub\x00"
	got, err := parseIndexListing([]byte(good))
	want := []IndexEntry{{Tag: 'H', Mode: "100644", Name: "a\nb"}, {Tag: 'S', Mode: "160000", Name: "sub"}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("a listing that parses is read: %+v, %v", got, err)
	}
	for _, bad := range []string{
		"H 100644 78981922613b2afb6025042ff6bd878ac1994e85 0 a\x00",
		"H 100644 0\ta\x00",
		"HH 100644 78981922613b2afb6025042ff6bd878ac1994e85 0\ta\x00",
		"H 100644 78981922613b2afb6025042ff6bd878ac1994e85 0\t\x00",
		good[:len(good)-1],
		good[:len(good)-3],
	} {
		if _, err := parseIndexListing([]byte(bad)); err == nil {
			t.Errorf("%q: a listing that does not read whole is read", bad)
		}
	}
}
