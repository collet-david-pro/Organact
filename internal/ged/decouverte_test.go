package ged

import (
	"testing"

	"organact/internal/classement"
	"organact/internal/store"
)

func TestCreerDecouverte(t *testing.T) {
	racine := t.TempDir()
	if err := CreerDecouverte(racine); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(racine)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	g, err := New(st, classement.Defaut())
	if err != nil {
		t.Fatal(err)
	}
	actes, err := store.ListeActes(st.DB(), store.FiltreActes{Archives: store.ArchivesTous})
	if err != nil || len(actes) != len(actesDecouverte) {
		t.Fatalf("%d actes (%v), attendu %d", len(actes), err, len(actesDecouverte))
	}
	n := map[string]int{}
	for _, a := range actes {
		switch {
		case a.ArchiveLe != "":
			n["archivé"]++
		case a.Statut == store.StatutAffiche && a.AfficheLe != "":
			n["affiché"]++
		default:
			n[a.Statut]++
		}
		if !a.ASonPDF {
			t.Errorf("acte %s sans son PDF", a.Numero)
		}
	}
	if n["affiché"] == 0 || n["archivé"] != 1 || len(n) != 2 {
		t.Errorf("actes affichés et un acte classé sans suite attendus : %v", n)
	}
	if l, _ := store.ListeActes(st.DB(), store.FiltreActes{PJManquantes: true}); len(l) != 2 {
		t.Errorf("%d acte(s) aux pièces jointes manquantes, attendu 2", len(l))
	}
	if l, _ := store.ListeActes(st.DB(), store.FiltreActes{Texte: "photocopieurs"}); len(l) != 1 {
		t.Errorf("recherche « photocopieurs » : %d résultat(s)", len(l))
	}
	if r, err := g.VerifierIntegrite(true); err != nil || len(r.Anomalies) != 0 {
		t.Errorf("contrôle du dossier : %v %+v", err, r)
	}
	if h, _ := store.JournalActe(st.DB(), actes[0].ID); len(h) == 0 {
		t.Error("historique vide")
	}
}
