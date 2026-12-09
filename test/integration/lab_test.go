//go:build integration

// Package integration teste go-portscan contre le lab Docker de testdata/.
// Lancement : make test-integration
package integration

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/ALAIN-NG/go-portscan/internal/scanner"
	"github.com/ALAIN-NG/go-portscan/internal/target"
)

// Ce que le lab DOIT donner : une machine = un port ouvert + un morceau de bannière attendu.
var expected = map[string]struct {
	port   int
	banner string
}{
	"172.30.0.10": {80, "Server: nginx"},
	"172.30.0.11": {22, "SSH-2.0-OpenSSH"},
	"172.30.0.12": {3306, "caching_sha2_password"},
}

// waitFor attend qu'un service accepte les connexions (MySQL met ~30 s à démarrer).
func waitFor(t *testing.T, addr string, max time.Duration) {
	t.Helper()
	deadline := time.Now().Add(max)
	for time.Now().Before(deadline) {
		if c, err := net.DialTimeout("tcp", addr, time.Second); err == nil {
			c.Close()
			return
		}
		time.Sleep(2 * time.Second)
	}
	t.Fatalf("%s ne répond pas après %s — le lab est-il démarré ?", addr, max)
}

// T-10 : exactement 3 ports ouverts, sur les bonnes machines, avec les bonnes bannières.
func TestLab(t *testing.T) {
	for host, e := range expected {
		waitFor(t, net.JoinHostPort(host, itoa(e.port)), 90*time.Second)
	}

	ports, err := target.ParsePorts("1-1024,3306")
	if err != nil {
		t.Fatal(err)
	}
	hosts := []string{"172.30.0.10", "172.30.0.11", "172.30.0.12"}

	res := scanner.Scan(context.Background(), hosts, ports, 200, 2*time.Second, true)

	var open []scanner.Result
	for _, r := range res {
		if r.State == scanner.StateOpen {
			open = append(open, r)
		}
	}
	if len(open) != len(expected) {
		t.Fatalf("%d ports ouverts, attendu %d : %+v", len(open), len(expected), open)
	}
	for _, r := range open {
		e, ok := expected[r.Host]
		if !ok || r.Port != e.port {
			t.Errorf("port inattendu : %s:%d", r.Host, r.Port)
			continue
		}
		if !strings.Contains(r.Banner, e.banner) {
			t.Errorf("%s:%d — bannière %q ne contient pas %q", r.Host, r.Port, r.Banner, e.banner)
		}
		t.Logf("✓ %s:%d  %s", r.Host, r.Port, r.Banner)
	}
}

func itoa(n int) string { return strings.TrimSpace(strings.Repeat(" ", 0) + fmtInt(n)) }
func fmtInt(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for ; n > 0; n /= 10 {
		s = string(rune('0'+n%10)) + s
	}
	return s
}
