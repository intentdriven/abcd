package modelapi

import (
	"strings"
	"testing"
)

// TestValidateBaseURLRefusesAHostOutsideASCII: a host with a letter outside
// ASCII can pass for another host where it is shown (a Cyrillic o for a
// Latin one), so it is refused, naming its labels outside ASCII in their
// xn-- form and nothing else of the URL; an ASCII host,
// an xn-- host included, is admitted. The probes are written as byte
// escapes, never typed.
func TestValidateBaseURLRefusesAHostOutsideASCII(t *testing.T) {
	cyrillicO := "\xd0\xbe" // U+043E CYRILLIC SMALL LETTER O
	for _, tc := range []struct {
		name, url, ascii string
	}{
		{"a Cyrillic o", "https://" + cyrillicO + "penrouter.ai/api/v1", "xn--penrouter-"},
		{"an accented label", "https://api.m\xc3\xbcnchen.example/v1", "xn--mnchen-3ya"},
		{"an ideographic full stop", "https://openrouter\xe3\x80\x82ai/v1", "xn--"},
		{"percent-encoded", "https://%D0%BEpenrouter.ai/v1", "xn--penrouter-"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateBaseURL(tc.url)
			if err == nil || !strings.Contains(err.Error(), "not plain ASCII") || !strings.Contains(err.Error(), tc.ascii) {
				t.Fatalf("ValidateBaseURL = %v; want a refusal naming the ASCII form %q", err, tc.ascii)
			}
			if !isASCII(err.Error()) || strings.Contains(err.Error(), "/v1") || strings.Contains(err.Error(), ".ai") {
				t.Errorf("the refusal carries the lookalike or more of the URL: %q", err.Error())
			}
		})
	}
	for _, ok := range []string{"https://openrouter.ai/api/v1", "https://xn--mnchen-3ya.example/v1", "http://localhost:11434/v1"} {
		if err := ValidateBaseURL(ok); err != nil {
			t.Errorf("ValidateBaseURL(%q) = %v, want it admitted", ok, err)
		}
	}
}

// TestPunycodeMatchesRFC3492: the encoder gives the RFC's and the common
// registries' forms.
func TestPunycodeMatchesRFC3492(t *testing.T) {
	for in, want := range map[string]string{
		"m\xc3\xbcnchen":           "mnchen-3ya",
		"b\xc3\xbccher":            "bcher-kva",
		"\xe4\xbe\x8b\xe3\x81\x88": "r8jz45g", // 例え
	} {
		if got := punycode(in); got != want {
			t.Errorf("punycode(%q) = %q, want %q", in, got, want)
		}
	}
}
