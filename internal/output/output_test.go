package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/ALAIN-NG/go-portscan/internal/scanner"
)

func sample() []scanner.Result {
	return []scanner.Result{
		{Host: "127.0.0.1", Port: 22, State: "closed"},
		{Host: "127.0.0.1", Port: 25, State: "open", Banner: "220 test ESMTP"},
		{Host: "127.0.0.1", Port: 80, State: "filtered"},
		{Host: "127.0.0.1", Port: 3306, State: "open"},
	}
}

// T-09 : résumé exact, seuls les ports ouverts gardés, JSON valide.
func TestJSON(t *testing.T) {
	r := NewReport("test", Config{Target: "127.0.0.1"}, time.Now(), 1500*time.Millisecond, 1, sample(), false)

	if r.Summary.Open != 2 || r.Summary.Closed != 1 || r.Summary.Filtered != 1 || r.Summary.PortsScanned != 4 {
		t.Fatalf("résumé faux : %+v", r.Summary)
	}
	if len(r.Results) != 2 {
		t.Fatalf("%d résultats gardés, attendu 2 (ports ouverts)", len(r.Results))
	}

	var buf bytes.Buffer // un Writer en mémoire, parfait pour les tests
	if err := WriteJSON(&buf, r); err != nil {
		t.Fatal(err)
	}
	var back Report // on relit le JSON produit : s'il est invalide, Unmarshal échoue
	if err := json.Unmarshal(buf.Bytes(), &back); err != nil {
		t.Fatalf("JSON invalide : %v\n%s", err, buf.String())
	}
	if back.Results[0].Port != 25 || back.Summary.Open != 2 {
		t.Errorf("contenu relu incorrect : %+v", back)
	}
}

// Le mode verbose garde tous les ports.
func TestVerbose(t *testing.T) {
	r := NewReport("test", Config{}, time.Now(), time.Second, 1, sample(), true)
	if len(r.Results) != 4 {
		t.Errorf("%d résultats, attendu 4", len(r.Results))
	}
}

func TestText(t *testing.T) {
	r := NewReport("test", Config{}, time.Now(), 1500*time.Millisecond, 1, sample(), false)
	var buf bytes.Buffer
	if err := WriteText(&buf, r); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"220 test ESMTP", "(aucune bannière)", "Terminé en 1.50 s", "2 ouverts"} {
		if !strings.Contains(out, want) {
			t.Errorf("sortie texte sans %q :\n%s", want, out)
		}
	}
}
