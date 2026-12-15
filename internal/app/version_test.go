package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPlusRecente(t *testing.T) {
	for _, c := range []struct {
		n, a string
		ok   bool
	}{
		{"1.2.2", "1.2.1", true},
		{"1.2.10", "1.2.9", true},
		{"v1.3.0", "1.2.9", true},
		{"1.2.1", "1.2.1", false},
		{"1.2.0", "1.2.1", false},
		{"1.3.0", "1.3.0-beta.1", true},
		{"1.3.0-beta.2", "1.3.0", false},
		{"n'importe quoi", "1.2.1", false},
	} {
		if got := plusRecente(c.n, c.a); got != c.ok {
			t.Errorf("plusRecente(%q, %q) = %v", c.n, c.a, got)
		}
	}
}

func TestChercherNouvelleVersion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("User-Agent absent")
		}
		_, _ = w.Write([]byte(`{"tag_name":"v9.0.0","html_url":"https://github.com/collet-david-pro/Organact/releases/tag/v9.0.0"}`))
	}))
	defer srv.Close()
	ancienne, ancienneVersion := adresseDerniere, Version
	adresseDerniere, Version = srv.URL, "1.2.1"
	defer func() { adresseDerniere, Version = ancienne, ancienneVersion }()

	a := New(t.TempDir())
	if err := a.ouvrir(); err != nil {
		t.Fatal(err)
	}
	defer a.st.Close()
	n := a.ChercherNouvelleVersion()
	if n == nil || n.Version != "9.0.0" || n.Adresse != "https://github.com/collet-david-pro/Organact/releases/tag/v9.0.0" {
		t.Fatalf("nouvelle version : %+v", n)
	}
	// Recherche coupée : rien.
	if err := a.DefinirVerificationVersion(false); err != nil {
		t.Fatal(err)
	}
	if n := a.ChercherNouvelleVersion(); n != nil {
		t.Errorf("recherche coupée : %+v", n)
	}
	// Sans réseau : rien, sans erreur.
	_ = a.DefinirVerificationVersion(true)
	adresseDerniere = "http://127.0.0.1:1/absent"
	if n := a.ChercherNouvelleVersion(); n != nil {
		t.Errorf("sans réseau : %+v", n)
	}
}
