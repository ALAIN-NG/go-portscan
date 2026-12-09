# go-portscan

Scanner de ports TCP concurrent écrit en Go — scan TCP connect, plages CIDR, récupération de bannières, sortie texte et JSON.

![CI](https://github.com/ALAIN-NG/go-portscan/actions/workflows/ci.yml/badge.svg)
![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go)
![Licence](https://img.shields.io/badge/licence-MIT-green)
![Statut](https://img.shields.io/badge/statut-v1.0%20en%20préparation-orange)

> ⚠️ **Avertissement légal** — Cet outil est un projet pédagogique. N'analysez que vos propres machines, des conteneurs Docker, des machines virtuelles de laboratoire ou des systèmes pour lesquels vous disposez d'une **autorisation explicite**. Scanner un système sans autorisation peut être illégal et est généralement détecté par les systèmes de surveillance réseau.

---

## Sommaire

- [Fonctionnalités](#fonctionnalités)
- [Installation](#installation)
- [Utilisation](#utilisation)
- [Exemples de sortie](#exemples-de-sortie)
- [Comment ça marche](#comment-ça-marche)
- [Structure du projet](#structure-du-projet)
- [Tests et qualité](#tests-et-qualité)
- [Limites connues](#limites-connues)
- [Feuille de route](#feuille-de-route)
- [Licence](#licence)

---

## Fonctionnalités

| Fonctionnalité | Statut |
| --- | --- |
| Cibles : IP, nom d'hôte, plage CIDR (`192.168.56.0/24`, jusqu'à `/16`) | ✅ |
| Ports : listes et plages mélangées (`22,80,1-1024`) | ✅ |
| 100 ports TCP les plus courants par défaut | ✅ |
| Scan TCP connect avec états `open` / `closed` / `filtered` | ✅ |
| Concurrence réglable (pool de workers borné) | ✅ |
| Délai de connexion réglable | ✅ |
| Récupération de bannières (SSH, FTP, SMTP, MySQL…) et requête HTTP `HEAD` sur les ports web | ✅ |
| Nettoyage des bannières (séquences d'échappement et caractères de contrôle supprimés) | ✅ |
| Sortie texte alignée ou JSON, export dans un fichier | ✅ |
| Arrêt propre avec Ctrl+C et résultats partiels | ✅ |
| Affichage des ports fermés et filtrés (`-v`) | ✅ |
| Identification fine des services et versions | ⏳ v1.1 |
| Limitation du débit (`--rate`) | ⏳ v1.1 |
| Scan SYN, scan UDP | 🔭 plus tard |

Aucune dépendance externe : uniquement la bibliothèque standard de Go.

---

## Installation

### Avec Go (recommandé)

Prérequis : Go 1.22 ou plus récent.

```bash
go install github.com/ALAIN-NG/go-portscan/cmd/go-portscan@latest
```

Le binaire est installé dans `~/go/bin` (vérifiez que ce dossier est dans votre `PATH`).

### Depuis les sources

```bash
git clone https://github.com/ALAIN-NG/go-portscan.git
cd go-portscan
go build -o go-portscan ./cmd/go-portscan
./go-portscan --version
```

### Binaires précompilés

Des binaires Linux et Windows seront disponibles dans les [Releases](https://github.com/ALAIN-NG/go-portscan/releases) à partir de la v1.0.

---

## Utilisation

```
go-portscan [options] <cible>
```

> Les options se placent **avant** la cible : `go-portscan -p 22 127.0.0.1` ✅ — `go-portscan 127.0.0.1 -p 22` ❌

| Option | Défaut | Description |
| --- | --- | --- |
| `<cible>` | *(obligatoire)* | IP, nom d'hôte ou plage CIDR |
| `-p` | 100 ports courants | Ports : `22,80`, `1-1024`, `20-25,8080` |
| `-c` | `100` | Nombre de workers simultanés (1–5000) |
| `-t` | `1s` | Délai de connexion et de lecture (`500ms`, `2s`) |
| `-b` | `true` | Récupérer les bannières (`-b=false` pour un scan plus rapide) |
| `-o` | `text` | Format de sortie : `text` ou `json` |
| `-f` | — | Écrire le résultat dans un fichier |
| `-v` | `false` | Afficher aussi les ports fermés et filtrés |
| `--version` | — | Afficher la version |
| `-h` | — | Aide et exemples |

**Codes de sortie** : `0` scan terminé · `1` erreur d'exécution (DNS, fichier) · `2` erreur d'arguments · `130` interrompu par Ctrl+C.

### Exemples

```bash
# Les 100 ports les plus courants de la machine locale
go-portscan 127.0.0.1

# Ports 1 à 1024 d'un conteneur Docker, 200 workers, délai 500 ms
go-portscan -p 1-1024 -c 200 -t 500ms 172.17.0.2

# Découverte rapide d'un réseau de laboratoire sur quelques ports clés
go-portscan -p 22,80,139,443,445,3389 -c 500 -t 1s 192.168.56.0/24

# Export JSON pour traitement par un autre outil
go-portscan -p 1-10000 -o json -f scan.json 127.0.0.1
```

---

## Exemples de sortie

### Texte

```
$ go-portscan 127.0.0.1
go-portscan 1.0.0 — 1 hôte(s) × 100 port(s) — 100 workers
HOST       PORT  STATE  BANNER
127.0.0.1  25    open   220 victim.test.local ESMTP Postfix (Ubuntu)
127.0.0.1  631   open   HTTP/1.0 200 OK | Server: CUPS/2.4 IPP/2.1
127.0.0.1  3306  open   [ | 8.4.13-0ubuntu0.26.04.1 | …caching_sha2_password
127.0.0.1  5432  open   (aucune bannière)

Terminé en 1.00 s — 100 ports testés — 4 ouverts, 96 fermés, 0 filtrés
```

### JSON (`-o json`)

```json
{
  "tool": "go-portscan",
  "version": "1.0.0",
  "started_at": "2026-12-09T14:53:35+01:00",
  "duration_ms": 1001,
  "config": { "target": "127.0.0.1", "ports": "25,631,3306", "workers": 100, "timeout_ms": 1000 },
  "summary": { "hosts": 1, "ports_scanned": 3, "open": 3, "closed": 0, "filtered": 0 },
  "results": [
    { "host": "127.0.0.1", "port": 25, "state": "open", "banner": "220 victim.test.local ESMTP Postfix (Ubuntu)", "rtt_ms": 0 }
  ]
}
```

Par défaut, `results` ne contient que les ports ouverts ; avec `-v`, il contient tous les ports testés. Les messages de progression sont écrits sur la sortie d'erreur (stderr), ce qui garantit un JSON valide même avec une redirection `> fichier.json`.

---

## Comment ça marche

### Les états d'un port

go-portscan effectue un **scan TCP connect** : il tente la poignée de main TCP complète (SYN → SYN-ACK → ACK) puis ferme aussitôt la connexion.

| Ce qui se passe | État |
| --- | --- |
| La poignée de main réussit : un service écoute | `open` |
| La machine répond par un paquet RST (« connexion refusée ») | `closed` |
| Aucune réponse avant le délai (souvent un pare-feu) | `filtered` |

### Le pipeline

```
 cible + -p            ┌─▶ worker 1 ─┐
 ──────────▶ [jobs] ───┼─▶ worker 2 ─┼──▶ [results] ──▶ tri ──▶ texte / JSON
 (hôte, port)          └─▶ worker N ─┘
```

1. **`internal/target`** transforme la saisie (`22,80,1-1024`, `192.168.56.0/24`) en listes de ports et d'adresses.
2. Un **producteur** dépose chaque couple (hôte, port) dans le canal `jobs`.
3. **N workers** (goroutines) prennent les tâches, testent le port avec `net.DialTimeout` et, si le port est ouvert, lisent la bannière.
4. Un `sync.WaitGroup` attend la fin de tous les workers avant de fermer le canal `results`.
5. Les résultats sont triés (par hôte puis par port) et mis en forme par **`internal/output`**.

Un `context.Context` relié à Ctrl+C arrête la distribution des tâches : les connexions en cours se terminent et les résultats partiels sont affichés.

### Les bannières

Certains services se présentent dès la connexion (SSH, FTP, SMTP, MySQL) : go-portscan écoute pendant le délai `-t`. Sur les ports web (80, 631, 8000, 8008, 8080, 8888), il envoie directement une requête `HEAD / HTTP/1.0` avec l'en-tête `Host` et conserve la ligne de statut et l'en-tête `Server`.

Toute bannière est **nettoyée avant affichage** : un serveur malveillant pourrait envoyer des séquences d'échappement capables de manipuler le terminal de l'utilisateur.

---

## Structure du projet

```
go-portscan/
├── cmd/go-portscan/          # point d'entrée : options, orchestration
├── internal/
│   ├── target/               # parsing des ports, expansion CIDR, top 100 ports
│   ├── scanner/              # scan TCP connect, pool de workers
│   ├── banner/               # lecture et nettoyage des bannières
│   └── output/               # rapport, sortie texte et JSON
├── .github/workflows/ci.yml  # intégration continue
├── go.mod
├── LICENSE
└── README.md
```

---

## Tests et qualité

```bash
go test ./... -v          # tests unitaires
go test -race ./...       # détection des accès concurrents (data races)
go vet ./...              # analyse statique
gofmt -l .                # vérification du formatage
```

Les tests créent leurs propres serveurs TCP locaux (`net.Listen`) : ils ne dépendent d'aucune machine externe. La CI GitHub Actions exécute formatage, `go vet`, tests, couverture, détection de data races et compilation **sous Linux et Windows** à chaque push.

### Test d'intégration (lab Docker)

Le dossier `testdata/` contient un lab Docker de 3 cibles connues (nginx, OpenSSH, MySQL) :

    docker compose -f testdata/docker-compose.yml up -d --build
    go-portscan -p 1-1024,3306 172.30.0.0/28
    docker compose -f testdata/docker-compose.yml down

Résultat vérifié : exactement les ports 80, 22 et 3306 ouverts, avec leurs bannières —
identique à `nmap -sT` sur les mêmes cibles.

---

## Limites connues

- **IPv4 uniquement** : les adresses et plages IPv6 sont refusées.
- **Plages limitées à `/16`** (65 534 hôtes) pour éviter une consommation mémoire excessive.
- **Pas de découverte d'hôtes** : une adresse sans machine est testée port par port et chaque port attend le délai complet. Sur une grande plage, limitez le nombre de ports.
- **Faux « filtered » sous forte concurrence** : certains équipements (box, routeurs) activent une protection anti-inondation et cessent de répondre. Constaté sur une box : 522 ports « filtrés » avec `-c 200`, 60 avec `-c 20`. En cas de doute, baissez `-c` et augmentez `-t`.
- **Windows** : une connexion à un port fermé de `localhost` peut prendre 1 à 2 s (Windows réessaie) ; avec un `-t` court, le port peut apparaître `filtered` au lieu de `closed`.
- **Services silencieux** : un service qui attend que le client parle (PostgreSQL, par exemple) fait attendre la lecture de bannière jusqu'au délai `-t`. Utilisez `-b=false` pour un scan plus rapide.
- **Bannière MySQL bruitée** : le protocole MySQL envoie un « sel » aléatoire après la version ; il apparaît dans la bannière et change à chaque connexion. L'extraction propre de la version est prévue en v1.1.
- **Scan TCP connect visible** : la connexion complète est journalisée par les services et facilement détectée. C'est le comportement attendu pour un outil pédagogique.

---

## Feuille de route

- **v1.0** — Scan TCP connect complet, bannières, sorties texte et JSON, CI, binaires Linux et Windows.
- **v1.1** — Identification des services et versions (MySQL, SSH, HTTP…), limitation du débit (`--rate`).
- **Plus tard** — Découverte d'hôtes, scan SYN (raw sockets), scan UDP, prise en charge d'IPv6.

---

## Licence

Distribué sous licence MIT — voir [LICENSE](LICENSE).

## Auteur

**Alain Gildas NGUEUDJANG DJOMO** — étudiant en Master 2 Sécurité des Systèmes Informatiques, Université de Yaoundé I.
GitHub : [@ALAIN-NG](https://github.com/ALAIN-NG)

Projet n°1 d'un programme personnel de 12 projets de sécurité informatique.