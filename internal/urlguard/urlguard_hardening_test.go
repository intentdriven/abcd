package urlguard

import "testing"

func TestDialControlFailsClosedOnZoneAndUnparseable(t *testing.T) {
	ctrl := DialControl(BlockedIP)

	blockedCases := []string{
		"[fe80::1%eth0]:443",
		"fe80::1%eth0",
		"[::ffff:127.0.0.1]:80",
		"127.0.0.1:8080",
		"169.254.169.254:80",
		"not-an-ip:443",
		"example.com:443",
		"",
	}
	for _, addr := range blockedCases {
		if err := ctrl("tcp", addr, nil); err == nil {
			t.Errorf("DialControl(%q) = nil; want refusal", addr)
		}
	}

	allowedCases := []string{
		"93.184.216.34:443",
		"[2606:2800:220:1:248:1893:25c8:1946]:443",
	}
	for _, addr := range allowedCases {
		if err := ctrl("tcp", addr, nil); err != nil {
			t.Errorf("DialControl(%q) = %v; want allow", addr, err)
		}
	}
}
