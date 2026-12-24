package oracle

import (
	"slices"
	"strings"
	"testing"
)

// TestNoProviderIsOfferedIntentAudits: an intent audit's request does not
// carry the delivered code, so no provider is offered the audits use, keyed or
// not, and naming it is refused with that reason (iss-2612231616037984). A
// route a person set with it earlier is still cleared by SetUses, and another
// provider's is left alone.
func TestNoProviderIsOfferedIntentAudits(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		for _, u := range UsesFor(keyed) {
			if u.Name == "audits" {
				t.Errorf("UsesFor(%t) offers audits", keyed)
			}
		}
	}
	if slices.Contains(UseNames(), "audits") {
		t.Errorf("UseNames() = %v names audits", UseNames())
	}
	if _, err := ParseUses("readings,audits"); err == nil || !strings.Contains(err.Error(), "delivered code") {
		t.Errorf("ParseUses(audits) = %v; want a refusal naming the reason", err)
	}

	f := newFx(t)
	const config = `{"oracle":{"api":{"local":{"base_url":"http://127.0.0.1:9/v1","models":["local-model"]},` +
		`"other":{"base_url":"http://127.0.0.1:9/v1","models":["m"]}},"roles":{"intent-auditor":"%s"}}}`
	f.machineConfig(strings.Replace(config, "%s", "local/local-model", 1))
	if _, err := SetUses(f.roots, "local", []string{"audits"}); err == nil || !strings.Contains(err.Error(), "delivered code") {
		t.Errorf("SetUses(audits) = %v; want a refusal naming the reason", err)
	}
	set, err := SetUses(f.roots, "local", []string{"readings"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(set.Cleared, "oracle.roles.intent-auditor") {
		t.Errorf("cleared %v; want the earlier intent-auditor route cleared", set.Cleared)
	}

	f = newFx(t)
	f.machineConfig(strings.Replace(config, "%s", "other/m", 1))
	set, err = SetUses(f.roots, "local", []string{})
	if err != nil {
		t.Fatal(err)
	}
	if len(set.Cleared) != 0 {
		t.Errorf("cleared %v; want another provider's route left alone", set.Cleared)
	}
}
