// Package output met en forme les résultats du scan (texte ou JSON).
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/ALAIN-NG/go-portscan/internal/scanner"
)

// Config rappelle les paramètres du scan dans le rapport.
type Config struct {
	Target    string `json:"target"`
	Ports     string `json:"ports"`
	Workers   int    `json:"workers"`
	TimeoutMs int64  `json:"timeout_ms"`
}

// Summary compte les ports par état.
type Summary struct {
	Hosts        int `json:"hosts"`
	PortsScanned int `json:"ports_scanned"`
	Open         int `json:"open"`
	Closed       int `json:"closed"`
	Filtered     int `json:"filtered"`
}

// Report est tout ce qu'on affiche ou exporte.
type Report struct {
	Tool       string           `json:"tool"`
	Version    string           `json:"version"`
	StartedAt  time.Time        `json:"started_at"`
	DurationMs int64            `json:"duration_ms"`
	Config     Config           `json:"config"`
	Summary    Summary          `json:"summary"`
	Results    []scanner.Result `json:"results"`
}

// NewReport construit le rapport : calcule le résumé et,
// sauf en mode verbose, ne garde que les ports ouverts.
func NewReport(version string, cfg Config, start time.Time, dur time.Duration,
	hosts int, results []scanner.Result, verbose bool) Report {

	r := Report{
		Tool: "go-portscan", Version: version,
		StartedAt: start, DurationMs: dur.Milliseconds(), Config: cfg,
		Summary: Summary{Hosts: hosts, PortsScanned: len(results)},
		Results: []scanner.Result{}, // liste vide plutôt que null en JSON
	}
	for _, res := range results {
		switch res.State {
		case scanner.StateOpen:
			r.Summary.Open++
		case scanner.StateClosed:
			r.Summary.Closed++
		default:
			r.Summary.Filtered++
		}
		if verbose || res.State == scanner.StateOpen {
			r.Results = append(r.Results, res)
		}
	}
	return r
}

// WriteText écrit un tableau lisible par un humain.
func WriteText(w io.Writer, r Report) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0) // aligne les colonnes
	fmt.Fprintln(tw, "HOST\tPORT\tSTATE\tBANNER")
	for _, res := range r.Results {
		b := res.Banner
		if res.State != scanner.StateOpen {
			b = "-"
		} else if b == "" {
			b = "(aucune bannière)"
		}
		fmt.Fprintf(tw, "%s\t%d\t%s\t%s\n", res.Host, res.Port, res.State, b)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	s := r.Summary
	_, err := fmt.Fprintf(w, "\nTerminé en %.2f s — %d ports testés — %d ouverts, %d fermés, %d filtrés\n",
		float64(r.DurationMs)/1000, s.PortsScanned, s.Open, s.Closed, s.Filtered)
	return err
}

// WriteJSON écrit le rapport en JSON indenté.
func WriteJSON(w io.Writer, r Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")  // joli JSON sur plusieurs lignes
	enc.SetEscapeHTML(false) // garde "<" et "&" lisibles dans les bannières
	return enc.Encode(r)
}
