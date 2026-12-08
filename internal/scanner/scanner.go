// Package scanner teste l'état des ports TCP.
package scanner

import (
	"context"
	"errors"
	"github.com/ALAIN-NG/go-portscan/internal/banner"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Les trois états possibles d'un port.
const (
	StateOpen     = "open"
	StateClosed   = "closed"
	StateFiltered = "filtered"
)

// Result est le résultat du test d'un port.
// Les `json:"..."` servent plus tard pour la sortie JSON.
type Result struct {
	Host   string `json:"host"`
	Port   int    `json:"port"`
	State  string `json:"state"`
	Banner string `json:"banner"`
	RTTms  int64  `json:"rtt_ms"` // temps de réponse en millisecondes
}

// scanPort frappe à UNE porte et renvoie ce qu'il a observé.
func scanPort(host string, port int, timeout time.Duration, banners bool) Result {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	start := time.Now()
	conn, err := net.DialTimeout("tcp", addr, timeout)
	res := Result{Host: host, Port: port, RTTms: time.Since(start).Milliseconds()}
	if err != nil {
		res.State = classify(err)
		return res
	}
	res.State = StateOpen
	if banners {
		res.Banner = banner.Grab(conn, host, port, timeout)
	}
	conn.Close()
	return res
}

// classify traduit une erreur de connexion en état de port.
func classify(err error) string {
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return StateFiltered // pas de réponse dans le délai
	}
	// "connection refused" sous Linux, "actively refused" sous Windows
	if errors.Is(err, syscall.ECONNREFUSED) || strings.Contains(err.Error(), "refused") {
		return StateClosed
	}
	return StateFiltered // autre problème réseau : on reste prudent
}

// job = un travail à faire : tester ce port sur cet hôte.
type job struct {
	host string
	port int
}

// Scan teste tous les ports de tous les hôtes avec `workers` goroutines en parallèle.
// Si ctx est annulé (Ctrl+C), il arrête de donner du travail et renvoie ce qui est déjà fait.
func Scan(ctx context.Context, hosts []string, ports []int, workers int, timeout time.Duration, banners bool) []Result {
	if workers < 1 {
		workers = 1
	}
	jobs := make(chan job)       // tapis n°1 : le travail à faire
	results := make(chan Result) // tapis n°2 : les résultats
	var wg sync.WaitGroup        // feuille de présence des workers

	// 1. Les workers
	for i := 0; i < workers; i++ {
		wg.Add(1) // un employé arrive
		go func() {
			defer wg.Done()       // il signera en partant, quoi qu'il arrive
			for j := range jobs { // prend un colis… jusqu'à ce que jobs soit fermé
				results <- scanPort(j.host, j.port, timeout, banners)
			}
		}()
	}

	// 2. Le producteur
	go func() {
		defer close(jobs) // quand tout est posé (ou annulé) : plus de colis
		for _, h := range hosts {
			for _, p := range ports {
				if ctx.Err() != nil { // Ctrl+C reçu : on arrête de poser
					return
				}
				select {
				case jobs <- job{h, p}: // pose le colis dès qu'un employé est libre
				case <-ctx.Done(): // ou abandonne si on annule pendant l'attente
					return
				}
			}
		}
	}()

	// 3. Le fermeur
	go func() {
		wg.Wait()      // attend que tous les employés soient partis
		close(results) // plus aucun résultat ne viendra
	}()

	// 4. La collecte
	var out []Result
	for r := range results {
		out = append(out, r)
	}

	// Tri : dans l'ordre des hôtes donnés, puis par numéro de port
	order := make(map[string]int)
	for i, h := range hosts {
		order[h] = i
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Host != out[b].Host {
			return order[out[a].Host] < order[out[b].Host]
		}
		return out[a].Port < out[b].Port
	})
	return out
}
