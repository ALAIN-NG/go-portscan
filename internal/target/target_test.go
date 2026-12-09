package target

import (
	"reflect"
	"testing"
)

func TestParsePorts(t *testing.T) {
	got, err := ParsePorts("22,80,1-3,80")
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}
	want := []int{1, 2, 3, 22, 80}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParsePorts = %v, attendu %v", got, want)
	}
}

func TestParsePortsInvalid(t *testing.T) {
	for _, in := range []string{"0", "70000", "10-5", "abc", ""} {
		if _, err := ParsePorts(in); err == nil {
			t.Errorf("ParsePorts(%q) aurait dû échouer", in)
		}
	}
}

func TestExpandCIDR(t *testing.T) {
	got, err := ExpandTargets("192.168.1.0/30")
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}
	want := []string{"192.168.1.1", "192.168.1.2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ExpandTargets = %v, attendu %v", got, want)
	}
}

func TestTopPorts(t *testing.T) {
	p := TopPorts()
	if len(p) != 100 {
		t.Fatalf("%d ports, attendu 100", len(p))
	}
	for i := 1; i < len(p); i++ {
		if p[i] <= p[i-1] {
			t.Fatalf("liste non triée ou doublon autour de %d", p[i])
		}
	}
}
