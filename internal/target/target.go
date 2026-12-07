// Package target transforme les arguments de l'utilisateur
// (ports, cibles) en listes exploitables par le scanner.
package target

import (
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
)

// ParsePorts transforme "22,80,1-1024" en liste triée, sans doublon, de ports 1–65535.
func ParsePorts(spec string) ([]int, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, fmt.Errorf("liste de ports vide")
	}

	seen := make(map[int]bool) // ensemble : élimine les doublons

	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)

		// strings.Cut coupe "1-1024" en "1" et "1024" ; found = true s'il y a un "-"
		if lo, hi, found := strings.Cut(part, "-"); found {
			start, err := parsePort(lo)
			if err != nil {
				return nil, err
			}
			end, err := parsePort(hi)
			if err != nil {
				return nil, err
			}
			if start > end {
				return nil, fmt.Errorf("plage invalide : %s (début > fin)", part)
			}
			for p := start; p <= end; p++ {
				seen[p] = true
			}
		} else {
			p, err := parsePort(part)
			if err != nil {
				return nil, err
			}
			seen[p] = true
		}
	}

	// On convertit l'ensemble en slice triée
	ports := make([]int, 0, len(seen))
	for p := range seen {
		ports = append(ports, p)
	}
	sort.Ints(ports)
	return ports, nil
}

// parsePort convertit une chaîne en numéro de port valide.
// Minuscule = non exportée : visible seulement dans ce paquet.
func parsePort(s string) (int, error) {
	p, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, fmt.Errorf("port invalide : %q", s)
	}
	if p < 1 || p > 65535 {
		return 0, fmt.Errorf("port invalide : %d, attendu 1–65535", p)
	}
	return p, nil
}

// ExpandTargets accepte une IP, un nom d'hôte ou un CIDR et renvoie la liste des adresses IPv4.
func ExpandTargets(target string) ([]string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return nil, fmt.Errorf("cible vide")
	}

	// 1. IP simple
	if ip := net.ParseIP(target); ip != nil {
		if ip.To4() == nil {
			return nil, fmt.Errorf("IPv6 non prise en charge : %q", target)
		}
		return []string{target}, nil
	}

	// 2. Plage CIDR
	if _, ipnet, err := net.ParseCIDR(target); err == nil {
		start := ipnet.IP.Mask(ipnet.Mask).To4()
		if start == nil {
			return nil, fmt.Errorf("CIDR IPv6 non pris en charge : %q", target)
		}
		ones, _ := ipnet.Mask.Size()
		if ones < 16 {
			return nil, fmt.Errorf("plage trop large : %q (maximum /16)", target)
		}

		var ips []string
		for ip := start; ipnet.Contains(ip); inc(ip) {
			ips = append(ips, ip.String())
		}
		// Retirer l'adresse réseau et le broadcast (sauf /31 et /32)
		if len(ips) > 2 {
			ips = ips[1 : len(ips)-1]
		}
		return ips, nil
	}

	// 3. Nom d'hôte : résolution DNS, on garde les IPv4
	addrs, err := net.LookupHost(target)
	if err != nil {
		return nil, fmt.Errorf("cible invalide ou introuvable : %q", target)
	}
	var ips []string
	for _, a := range addrs {
		if ip := net.ParseIP(a); ip != nil && ip.To4() != nil {
			ips = append(ips, a)
		}
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("aucune adresse IPv4 pour %q", target)
	}
	return ips, nil
}

// inc ajoute 1 à une adresse IP, avec retenue (192.168.1.255 → 192.168.2.0).
func inc(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] != 0 {
			break
		}
	}
}
