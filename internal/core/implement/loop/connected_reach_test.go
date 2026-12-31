package loop

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// What a failed connection to a connected provider says
// (spc-2612281014127771 steps 4 and 5).

// TestWhatAFailedConnectionSaysIsNotInANextStep: a certificate's names and a
// proxy's status are words the other end or the way there chose: marked, on
// one line, and in no line that says what to do.
func TestWhatAFailedConnectionSaysIsNotInANextStep(t *testing.T) {
	for name, stand := range map[string]func(t *testing.T) (base string, transport *http.Transport){
		"a certificate": certificateNaming,
		"a proxy":       proxyRefusing,
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			base, transport := stand(t)
			saved := http.DefaultTransport
			http.DefaultTransport = transport
			t.Cleanup(func() {
				transport.CloseIdleConnections()
				http.DefaultTransport = saved
			})
			connectedHomeConfig(t, `["top"]`, base)
			first := c.held()
			later := c.step()
			p := c.place(RoleRuthless, 0).Connected
			const opening = "your settings now say"
			for where, next := range map[string]string{"the step that sent": first.Next, "a later step": later.Next} {
				if strings.Contains(next, opening) {
					t.Errorf("%s repeats what the connection said: %s", where, next)
				}
			}
			line := ConnectedLine(stateOnDisk(t, c.repo.Root(), c.id), currentLane(t, c.repo, c.id), nil)
			for where, text := range map[string]string{"the reason": p.Why, "the status line": line} {
				if strings.Contains(providersOwn(text), opening) || strings.Contains(text, "\n") {
					t.Errorf("%s holds what the connection said unmarked: %s", where, text)
				}
				wantSays(t, where, text, "the provider's words", opening)
			}
			wantSays(t, "abcd's own part", providersOwn(p.Why), "could not reach the provider")
			for _, entry := range strings.Split(c.record(), "\n") {
				if strings.Contains(providersOwn(entry), opening) {
					t.Errorf("the record holds what the connection said unmarked: %s", entry)
				}
			}
		})
	}
}

// certificateNaming is a server on this computer whose certificate's one DNS
// name is providerAdvice, and the transport that trusts its signature.
func certificateNaming(t *testing.T) (string, *http.Transport) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{providerAdvice},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage:    x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(http.NotFoundHandler())
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	srv.StartTLS()
	t.Cleanup(srv.Close)
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy, transport.TLSClientConfig = nil, &tls.Config{RootCAs: pool}
	_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return "https://localhost:" + port, transport
}

// proxyRefusing is a proxy on this computer that refuses every tunnel with
// providerAdvice as its status, and the transport that goes through it.
func proxyRefusing(t *testing.T) (string, *http.Transport) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			if _, err := http.ReadRequest(bufio.NewReader(conn)); err == nil {
				_, _ = io.WriteString(conn, "HTTP/1.1 403 "+providerAdvice+"\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
			}
			_ = conn.Close()
		}
	}()
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = http.ProxyURL(&url.URL{Scheme: "http", Host: ln.Addr().String()})
	return "https://localhost:1", transport
}
