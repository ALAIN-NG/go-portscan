// go-portscan : scanner de ports TCP concurrent (usage éducatif, cibles autorisées uniquement).
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"time"

	"github.com/ALAIN-NG/go-portscan/internal/output"
	"github.com/ALAIN-NG/go-portscan/internal/scanner"
	"github.com/ALAIN-NG/go-portscan/internal/target"
)

// version est remplacée à la compilation des releases :
//
//	go build -ldflags "-X main.version=1.0.0"
var version = "dev"

// currentVersion renvoie la version la plus précise disponible :
// 1) celle injectée par -ldflags (binaires de la release),
// 2) sinon celle du module (go install …@v1.0.0),
// 3) sinon "dev".
func currentVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return strings.TrimPrefix(v, "v")
		}
	}
	return "dev"
}

func main() {
	v := currentVersion()

	// 1. Options
	ports := flag.String("p", "", "ports à scanner (ex. 22,80,1-1024) — défaut : 100 ports courants")
	workers := flag.Int("c", 100, "nombre de workers simultanés (1–5000)")
	timeout := flag.Duration("t", time.Second, "délai par connexion (ex. 500ms, 2s)")
	grab := flag.Bool("b", true, "récupérer les bannières (-b=false pour désactiver)")
	format := flag.String("o", "text", "format de sortie : text ou json")
	outFile := flag.String("f", "", "écrire le résultat dans ce fichier")
	verbose := flag.Bool("v", false, "afficher aussi les ports fermés et filtrés")
	showVersion := flag.Bool("version", false, "afficher la version")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage : go-portscan [options] <cible>")
		fmt.Fprintln(os.Stderr, "Cible : IP, nom d'hôte ou CIDR (max /16). Les options se placent AVANT la cible.")
		fmt.Fprintln(os.Stderr, "⚠  À utiliser uniquement sur des systèmes que vous possédez ou êtes autorisé à tester.")
		fmt.Fprintln(os.Stderr, "\nOptions :")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "\nExemples :")
		fmt.Fprintln(os.Stderr, "  go-portscan 127.0.0.1")
		fmt.Fprintln(os.Stderr, "  go-portscan -p 1-1024 -c 200 -t 500ms 172.17.0.2")
		fmt.Fprintln(os.Stderr, "  go-portscan -p 22,80,443 -o json -f lab.json 192.168.56.0/24")
	}
	flag.Parse()

	if *showVersion {
		fmt.Println("go-portscan", v)
		return
	}

	// 2. Validation (code de sortie 2 = erreur d'arguments)
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if *format != "text" && *format != "json" {
		fail(2, "format inconnu : %q (attendu text ou json)", *format)
	}
	if *workers < 1 || *workers > 5000 {
		fail(2, "nombre de workers invalide : %d (attendu 1–5000)", *workers)
	}
	if *timeout <= 0 {
		fail(2, "délai invalide : %s", *timeout)
	}

	// 3. Ports et cibles
	var portList []int
	portsLabel := *ports
	if *ports == "" {
		portList, portsLabel = target.TopPorts(), "top100"
	} else {
		var err error
		if portList, err = target.ParsePorts(*ports); err != nil {
			fail(2, "%v", err)
		}
	}
	hosts, err := target.ExpandTargets(flag.Arg(0))
	if err != nil {
		fail(1, "%v", err)
	}

	// 4. Ctrl+C annule le contexte : arrêt propre avec résultats partiels
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// 5. Scan (les messages vont sur stderr pour ne pas polluer le JSON)
	fmt.Fprintf(os.Stderr, "go-portscan %s — %d hôte(s) × %d port(s) — %d workers\n",
		v, len(hosts), len(portList), *workers)
	start := time.Now()
	results := scanner.Scan(ctx, hosts, portList, *workers, *timeout, *grab)
	cfg := output.Config{Target: flag.Arg(0), Ports: portsLabel, Workers: *workers, TimeoutMs: timeout.Milliseconds()}
	rep := output.NewReport(v, cfg, start, time.Since(start), len(hosts), results, *verbose)

	// 6. Écran ou fichier ? Les fonctions output ne voient qu'un io.Writer.
	var w io.Writer = os.Stdout
	var file *os.File
	if *outFile != "" {
		if file, err = os.Create(*outFile); err != nil {
			fail(1, "impossible de créer %s : %v", *outFile, err)
		}
		w = file
	}
	if *format == "json" {
		err = output.WriteJSON(w, rep)
	} else {
		err = output.WriteText(w, rep)
	}
	if file != nil {
		file.Close() // fermé explicitement : os.Exit ignorerait un defer
		if err == nil {
			fmt.Fprintf(os.Stderr, "Résultats écrits dans %s\n", *outFile)
		}
	}
	if err != nil {
		fail(1, "écriture impossible : %v", err)
	}

	if ctx.Err() != nil {
		fmt.Fprintln(os.Stderr, "(interrompu par Ctrl+C : résultats partiels)")
		os.Exit(130)
	}
}

// fail affiche un message d'erreur sur une ligne et quitte avec le code donné.
func fail(code int, format string, args ...any) {
	fmt.Fprintf(os.Stderr, "erreur : "+format+"\n", args...)
	os.Exit(code)
}
