package modelapi

// base.go is the pinned base URL every protocol's block is held to
// (adr-2612081302311943): https, or plain http to this machine alone, with a
// host and no credentials, query or fragment. A protocol's adapter adds its
// own path shape on top (vertexai's two path forms); none may admit less than
// this. It is stated once here, so no adapter imports another to reach it
// (spc-2612081304326083 step 4, the plan's open question 2).

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"unicode/utf8"
)

// ValidateBaseURL admits an absolute https URL, or an http URL to this machine
// (localhost or a loopback address), with a host and no credentials, query or
// fragment. The refusal never quotes the URL, which may carry a secret; a
// host outside ASCII is named only by its labels outside ASCII, each in its
// xn-- form, so the person sees what the call would dial.
func ValidateBaseURL(raw string) error {
	if raw == "" {
		return errors.New("base_url is empty")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("base_url is not a URL")
	}
	switch {
	case u.User != nil:
		return errors.New("base_url carries credentials; a key is named in the provider block, never written into its URL")
	case u.RawQuery != "" || u.ForceQuery:
		return errors.New("base_url carries a query; a provider's base URL takes none")
	case u.Fragment != "" || strings.Contains(raw, "#"):
		return errors.New("base_url carries a fragment; a provider's base URL takes none")
	case u.Host == "" || u.Hostname() == "":
		return errors.New("base_url names no host")
	case !isASCII(u.Hostname()):
		// A host outside ASCII can pass for another: a Cyrillic o reads as
		// a Latin one wherever the host is shown, and the key would go to
		// the host the letters spell, not the one the eye reads. The
		// ASCII form is what the call would dial, so it is named.
		return fmt.Errorf("base_url's host is not plain ASCII, so it can pass for another host; in ASCII, the part outside it reads %s, "+
			"and if that is the host meant, write it that way", asciiLabels(u.Hostname()))
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		if Loopback(u.Hostname()) {
			return nil
		}
		return errors.New("base_url is plain http to another machine; a key and a brief leave this machine only over https (http is admitted for a local server on localhost or a loopback address)")
	}
	return errors.New("base_url is not an https URL")
}

// Loopback reports whether host names this machine: localhost, in any case,
// or a loopback address.
func Loopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// IsLocal reports whether baseURL reaches a server on this machine (localhost
// or a loopback address).
func IsLocal(baseURL string) bool {
	u, err := url.Parse(baseURL)
	return err == nil && u.Host != "" && Loopback(u.Hostname())
}

// Unfence returns the document inside one surrounding Markdown code fence, or
// s trimmed when it carries none. Models often wrap a JSON answer in one; the
// contract judges what is inside.
func Unfence(s string) string {
	t := strings.TrimSpace(s)
	if !strings.HasPrefix(t, "```") || !strings.HasSuffix(t, "```") || len(t) < 6 {
		return t
	}
	nl := strings.IndexByte(t, '\n')
	if nl < 0 {
		return t
	}
	inner := t[nl+1 : len(t)-3]
	if strings.Contains(inner, "```") {
		return t
	}
	return strings.TrimSpace(inner)
}

// isASCII reports whether s holds ASCII bytes alone.
func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// asciiLabels is each label of host outside ASCII, lower-cased, in its
// punycode form behind xn-- (RFC 3492), comma-separated; the ASCII labels
// are left out. It is for naming a host to a person, never for dialling.
func asciiLabels(host string) string {
	var out []string
	for _, l := range strings.Split(host, ".") {
		if !isASCII(l) {
			out = append(out, "xn--"+punycode(strings.ToLower(l)))
		}
	}
	return strings.Join(out, ", ")
}

// The parameters RFC 3492 section 5 sets for punycode.
const (
	pcBase        = 36
	pcTMin        = 1
	pcTMax        = 26
	pcSkew        = 38
	pcDamp        = 700
	pcInitialBias = 72
	pcInitialN    = 128
)

// punycode encodes s as RFC 3492 section 6.3 does: its ASCII runes first,
// a hyphen when there are any, then the rest as generalised
// variable-length integers.
func punycode(s string) string {
	runes := []rune(s)
	var out []byte
	for _, r := range runes {
		if r < utf8.RuneSelf {
			out = append(out, byte(r))
		}
	}
	b := len(out)
	h := b
	if b > 0 {
		out = append(out, '-')
	}
	n, delta, bias := rune(pcInitialN), 0, pcInitialBias
	for h < len(runes) {
		m := rune(utf8.MaxRune + 1)
		for _, r := range runes {
			if r >= n && r < m {
				m = r
			}
		}
		delta += int(m-n) * (h + 1)
		n = m
		for _, r := range runes {
			if r < n {
				delta++
			}
			if r != n {
				continue
			}
			q := delta
			for k := pcBase; ; k += pcBase {
				t := k - bias
				if t < pcTMin {
					t = pcTMin
				} else if t > pcTMax {
					t = pcTMax
				}
				if q < t {
					break
				}
				out = append(out, pcDigit(t+(q-t)%(pcBase-t)))
				q = (q - t) / (pcBase - t)
			}
			out = append(out, pcDigit(q))
			bias = pcAdapt(delta, h+1, h == b)
			delta = 0
			h++
		}
		delta++
		n++
	}
	return string(out)
}

func pcAdapt(delta, points int, first bool) int {
	if first {
		delta /= pcDamp
	} else {
		delta /= 2
	}
	delta += delta / points
	k := 0
	for delta > ((pcBase-pcTMin)*pcTMax)/2 {
		delta /= pcBase - pcTMin
		k += pcBase
	}
	return k + (pcBase-pcTMin+1)*delta/(delta+pcSkew)
}

func pcDigit(d int) byte {
	if d < 26 {
		return byte('a' + d)
	}
	return byte('0' + d - 26)
}
