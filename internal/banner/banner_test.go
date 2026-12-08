package banner

import (
	"net"
	"testing"
	"time"
)

// T-04 : codes de contrôle et séquences d'échappement supprimés, une seule ligne.
func TestClean(t *testing.T) {
	in := []byte("\x1b[31mSSH-2.0-Evil\x1b[0m\r\nligne2\x07\r\n")
	got := Clean(in)
	want := "SSH-2.0-Evil | ligne2"
	if got != want {
		t.Errorf("Clean = %q, attendu %q", got, want)
	}
}

// Un service qui se présente tout seul (comme SSH).
func TestGrabSpeaksFirst(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() { // mini-serveur : accepte et envoie sa bannière
		c, err := ln.Accept()
		if err != nil {
			return
		}
		c.Write([]byte("SSH-2.0-TestServer\r\n"))
		time.Sleep(200 * time.Millisecond)
		c.Close()
	}()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	if got := Grab(conn, "127.0.0.1", 22, time.Second); got != "SSH-2.0-TestServer" {
		t.Errorf("Grab = %q", got)
	}
}
