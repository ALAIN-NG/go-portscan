// Package banner lit et nettoie ce qu'un service envoie à la connexion.
package banner

import (
	"net"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Ports où le client doit parler en premier (HTTP en clair).
var webPorts = map[int]bool{80: true, 631: true, 8000: true, 8008: true, 8080: true, 8888: true}

// Séquences d'échappement de terminal, ex. "\x1b[31m" (rouge).
var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

const maxLen = 200 // une bannière trop longue est coupée

// Grab lit la bannière d'une connexion déjà ouverte.
func Grab(conn net.Conn, host string, port int, timeout time.Duration) string {
	buf := make([]byte, 1024)
	n := 0

	// Un port web ne parle jamais en premier : inutile d'attendre, on demande tout de suite.
	if !webPorts[port] {
		conn.SetReadDeadline(time.Now().Add(timeout))
		n, _ = conn.Read(buf)
	}

	if n == 0 && webPorts[port] {
		req := "HEAD / HTTP/1.0\r\nHost: " + host + "\r\nUser-Agent: go-portscan\r\nConnection: close\r\n\r\n"
		conn.SetWriteDeadline(time.Now().Add(timeout))
		conn.Write([]byte(req))
		conn.SetReadDeadline(time.Now().Add(timeout))
		n, _ = conn.Read(buf)
	}
	return Clean(buf[:n])
}

// Clean rend une bannière sûre et lisible : sans codes de contrôle, sur une ligne.
func Clean(b []byte) string {
	s := ansi.ReplaceAllString(string(b), "")
	s = strings.ReplaceAll(s, "\r\n", "\n")

	// Nettoyer chaque ligne
	var lines []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.Map(func(r rune) rune {
			if r < 32 || r == 127 || r == utf8.RuneError {
				return -1
			}
			return r
		}, line)
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}

	// Choisir les lignes utiles
	var parts []string
	if len(lines) > 0 && strings.HasPrefix(lines[0], "HTTP/") {
		parts = append(parts, lines[0]) // ex. "HTTP/1.0 200 OK"
		for _, l := range lines[1:] {
			if strings.HasPrefix(strings.ToLower(l), "server:") {
				parts = append(parts, l) // ex. "Server: CUPS/2.4 IPP/2.1"
				break
			}
		}
	} else {
		for i := 0; i < len(lines) && i < 3; i++ {
			parts = append(parts, lines[i])
		}
	}

	out := strings.Join(parts, " | ")
	if len(out) > maxLen {
		out = out[:maxLen] + "…"
	}
	return out
}
