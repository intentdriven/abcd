package credential

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

// TestProbeItemNamesOnlyTheProbesOwnItems: whatever its fields hold, each of
// the item's command lines asks for the probe's own account and ends with the
// path of a keychain.
func TestProbeItemNamesOnlyTheProbesOwnItems(t *testing.T) {
	var item ProbeItem
	fields := reflect.ValueOf(&item).Elem()
	for i := range fields.NumField() {
		fields.Field(i).SetString("other")
	}
	for name, words := range map[string][]string{"add": item.Add("word"), "find": item.Find(), "delete": item.Delete()} {
		if at := slices.Index(words, "-a"); at < 0 || at+1 >= len(words) || words[at+1] != "abcd-probe" {
			t.Errorf("%s asks for another account than the probe's own: %q", name, words)
		}
		if last := words[len(words)-1]; !filepath.IsAbs(last) {
			t.Errorf("%s ends with %q, which is no path to a keychain", name, last)
		}
	}
}
