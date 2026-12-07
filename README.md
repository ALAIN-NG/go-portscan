# go-portscan

Scanner de ports TCP concurrent écrit en Go — projet pédagogique de sécurité réseau.

> ⚠️ **Avertissement légal** : cet outil est destiné à un usage éducatif. N'analysez que vos propres machines, des conteneurs Docker ou des environnements de laboratoire pour lesquels vous avez une autorisation explicite. Scanner un système sans autorisation peut être illégal.

![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go)
![Licence](https://img.shields.io/badge/licence-MIT-green)
![Statut](https://img.shields.io/badge/statut-en%20développement-orange)

## Fonctionnalités

| Fonctionnalité | Statut |
| --- | --- |
| Parsing des ports : listes et plages (`22,80,1-1024`) | ✅ Fait |
| Cibles : IP, nom d'hôte, plage CIDR (`192.168.56.0/24`) | ✅ Fait |
| Scan TCP connect (états `open` / `closed` / `filtered`) | 🚧 En cours |
| Concurrence réglable (pool de workers) | 🚧 En cours |
| Récupération de bannières | ⏳ Prévu |
| Sortie texte et JSON, export dans un fichier | ⏳ Prévu |
| Arrêt propre avec Ctrl+C et résultats partiels | ⏳ Prévu |

Version 1.0 prévue le **11 décembre 2026**.

## Installation (depuis les sources)

Prérequis : Go 1.22 ou plus récent.

```bash
git clone https://github.com/ALAIN-NG/go-portscan.git
cd go-portscan
go build -o go-portscan ./cmd/go-portscan
```

## Utilisation (prévue pour la v1.0)

```bash
# 100 ports les plus courants sur la machine locale
./go-portscan 127.0.0.1

# Ports 1 à 1024 d'un conteneur, 200 workers, délai 500 ms
./go-portscan -p 1-1024 -c 200 -t 500ms 172.17.0.2

# Réseau de laboratoire, sortie JSON dans un fichier
./go-portscan -p 22,80,443 -o json -f lab.json 192.168.56.0/24
```

## Structure du projet

```
go-portscan/
├── cmd/go-portscan/     # point d'entrée et options en ligne de commande
└── internal/
    ├── target/          # parsing des ports et expansion des cibles
    ├── scanner/         # pool de workers et scan TCP
    ├── banner/          # lecture des bannières
    └── output/          # sortie texte et JSON
```

## Tests

```bash
go test ./... -v
```

## Feuille de route

- **v1.0** : scan TCP connect complet, bannières, sorties texte et JSON, CI GitHub Actions.
- **v1.1** : affichage des ports fermés (`-v`), identification des services, limitation du débit.
- **Plus tard** : scan SYN (raw sockets), scan UDP.

## Licence

Distribué sous licence MIT — voir [LICENSE](LICENSE).

## Auteur

**Alain Gildas NGUEUDJANG DJOMO** — étudiant en Master 2 Sécurité des Systèmes Informatiques, Université de Yaoundé I.
GitHub : [@ALAIN-NG](https://github.com/ALAIN-NG)