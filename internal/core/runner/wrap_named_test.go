package runner

import (
	"slices"
	"testing"
)

// TestEveryValueAFencedLaunchChangesIsNamed: a variable the launch is given
// with another value than the person's, or cut, is named as one left out is,
// the temporary folder aside; a certificate variable is passed on only where the
// file it names is one every fenced launch may read.
func TestEveryValueAFencedLaunchChangesIsNamed(t *testing.T) {
	fencedHere(t)
	environ := []string{"PATH=/bin", "HOME=/h", "TMPDIR=/x", "LANG=C",
		"SSL_CERT_FILE=/h/corp.pem", "NODE_EXTRA_CA_CERTS=/h/corp.pem", "SSL_CERT_DIR=/usr/share",
		"GOPROXY=https://u:a-value@proxy.example,direct", "CLAUDE_CONFIG_DIR=/h/c"}
	want := []string{"CLAUDE_CONFIG_DIR", "GOPROXY", "NODE_EXTRA_CA_CERTS", "SSL_CERT_FILE"}
	if got := FenceLeftOut(environ, false); !slices.Equal(got, want) {
		t.Errorf("named %q, want %q", got, want)
	}
	env, err := fencedEnv(fencedCarry(environ, true), "/launch/temp", "")
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{"SSL_CERT_FILE": systemCertificates, "SSL_CERT_DIR": "/usr/share", "NODE_EXTRA_CA_CERTS": ""} {
		if got, _ := envValue(env, name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
	// The system's own certificate file stays the person's.
	own := []string{"PATH=/bin", "SSL_CERT_FILE=" + systemCertificates, "NODE_EXTRA_CA_CERTS=/etc/ssl/cert.pem"}
	if got := FenceLeftOut(own, false); len(got) != 0 {
		t.Errorf("named %q for files every launch reads", got)
	}
}
