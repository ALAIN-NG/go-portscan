// go-portscan : scanner de ports TCP concurrent (usage éducatif, cibles autorisées uniquement).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/ALAIN-NG/go-portscan/internal/scanner"
	"github.com/ALAIN-NG/go-portscan/internal/target"
)

func main() {
	// 1. Les options : nom, valeur par défaut, texte d'aide
	ports := flag.String("p", "1-1024", "ports à scanner (ex. 22,80,1-1024)")
	workers := flag.Int("c", 100, "nombre de workers simultanés")
	timeout := flag.Duration("t", time.Second, "délai par connexion (ex. 500ms, 2s)")
	grab := flag.Bool("b", true, "récupérer les bannières (-b=false pour désactiver)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage : go-portscan [options] <cible>")
		fmt.Fprintln(os.Stderr, "Cible : IP, nom d'hôte ou CIDR. À utiliser uniquement sur des systèmes autorisés.")
		fmt.Fprintln(os.Stderr, "Les options se placent AVANT la cible.")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 { // il faut exactement une cible
		flag.Usage()
		os.Exit(2)
	}

	// 2. Comprendre la demande
	portList, err := target.ParsePorts(*ports)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erreur :", err)
		os.Exit(2)
	}
	hosts, err := target.ExpandTargets(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "erreur :", err)
		os.Exit(1)
	}

	// 3. Ctrl+C annule le contexte au lieu de tuer brutalement le programme
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// 4. Le scan
	fmt.Printf("Scan de %d hôte(s) × %d port(s) avec %d workers…\n\n", len(hosts), len(portList), *workers)
	start := time.Now()
	results := scanner.Scan(ctx, hosts, portList, *workers, *timeout, *grab)
	elapsed := time.Since(start)

	// 5. Affichage
	var open, closed, filtered int
	fmt.Printf("%-16s %-6s %-7s %s\n", "HOST", "PORT", "STATE", "BANNER")
	for _, r := range results {
		switch r.State {
		case scanner.StateOpen:
			open++
			b := r.Banner
			if b == "" {
				b = "(aucune bannière)"
			}
			fmt.Printf("%-16s %-6d %-7s %s\n", r.Host, r.Port, r.State, b)
		case scanner.StateClosed:
			closed++
		default:
			filtered++
		}
	}
	fmt.Printf("\nTerminé en %.2f s — %d ports testés — %d ouverts, %d fermés, %d filtrés\n",
		elapsed.Seconds(), len(results), open, closed, filtered)

	if ctx.Err() != nil {
		fmt.Println("(interrompu par Ctrl+C : résultats partiels)")
		os.Exit(130)
	}
}
