package scanner

import (
	"context"
	"net"
	"testing"
	"time"
)

// T-05 : un port où quelqu'un écoute doit être "open".
func TestScanPortOpen(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0") // :0 = Go choisit un port libre
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	r := scanPort("127.0.0.1", port, time.Second, false)
	if r.State != StateOpen {
		t.Errorf("port %d : état %q, attendu %q", port, r.State, StateOpen)
	}
}

// T-06 : un port où personne n'écoute doit être "closed".
func TestScanPortClosed(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close() // on libère le port : plus personne n'écoute

	r := scanPort("127.0.0.1", port, 5*time.Second, false)
	if r.State != StateClosed {
		t.Errorf("port %d : état %q, attendu %q", port, r.State, StateClosed)
	}
}

// T-07 : 50 serveurs, seulement 5 workers → les 50 doivent être trouvés "open".
func TestScanManyPorts(t *testing.T) {
	var ports []int
	for i := 0; i < 50; i++ {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		ports = append(ports, ln.Addr().(*net.TCPAddr).Port)
	}

	res := Scan(context.Background(), []string{"127.0.0.1"}, ports, 5, time.Second, false)

	if len(res) != 50 {
		t.Fatalf("%d résultats, attendu 50", len(res))
	}
	for _, r := range res {
		if r.State != StateOpen {
			t.Errorf("port %d : %q, attendu open", r.Port, r.State)
		}
	}
	for i := 1; i < len(res); i++ { // vérifie le tri
		if res[i-1].Port > res[i].Port {
			t.Fatal("résultats non triés")
		}
	}
}

// T-08 : contexte déjà annulé → aucun travail lancé, retour immédiat.
func TestScanCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // comme si l'utilisateur avait déjà fait Ctrl+C

	start := time.Now()
	res := Scan(ctx, []string{"127.0.0.1"}, []int{1, 2, 3, 4, 5}, 2, time.Second, false)

	if len(res) != 0 {
		t.Errorf("%d résultats, attendu 0", len(res))
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Error("Scan n'a pas réagi assez vite à l'annulation")
	}
}
