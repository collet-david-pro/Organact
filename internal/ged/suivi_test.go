package ged

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"organact/internal/store"
)

func TestProposer(t *testing.T) {
	bord := func(aut, dec string) store.Document {
		return store.Document{Role: store.RoleBordereau, Details: `{"autorite":"` + aut + `","decision":"` + dec + `"}`}
	}
	accuse := func(aut string) store.Document {
		return store.Document{Role: store.RoleAccuse, Details: `{"autorite":"` + aut + `"}`}
	}
	vote := func(pour, contre int) string {
		return `{"vote":{"Exprimes":10,"Pour":` + itoa(pour) + `,"Contre":` + itoa(contre) + `}}`
	}
	cases := []struct {
		nom    string
		acte   store.Acte
		docs   []store.Document
		statut string
	}{
		{"NTR voté", store.Acte{Statut: "importe", Emetteur: "CA", Details: vote(10, 0)}, nil, store.StatutAffichable},
		{"NTR du CE", store.Acte{Statut: "importe", Emetteur: "CE"}, nil, store.StatutAffichable},
		{"rejeté en séance", store.Acte{Statut: "importe", Emetteur: "CA", Transmissible: true, Details: vote(3, 7)}, nil, store.StatutSansSuite},
		{"TR sans document", store.Acte{Statut: "importe", Emetteur: "CA", Transmissible: true, Details: vote(10, 0)}, nil, ""},
		{"TR validé", store.Acte{Statut: "importe", Emetteur: "CA", Transmissible: true}, []store.Document{bord("EN", "Validation")}, store.StatutAffichable},
		{"TR budgétaire, une autorité sur deux", store.Acte{Statut: "importe", Emetteur: "CA", Transmissible: true},
			[]store.Document{accuse("EN"), accuse("CT"), bord("EN", "Validation avec observations")}, ""},
		{"TR budgétaire validé par les deux", store.Acte{Statut: "importe", Emetteur: "CA", Transmissible: true},
			[]store.Document{accuse("EN"), accuse("CT"), bord("EN", "Validation"), bord("CT", "Validation avec observations")}, store.StatutAffichable},
		{"rectification demandée", store.Acte{Statut: "importe", Emetteur: "CA", Transmissible: true}, []store.Document{bord("EN", "Demande de rectification")}, ""},
		{"CE transmis", store.Acte{Statut: "importe", Emetteur: "CE", Transmissible: true}, []store.Document{{Role: store.RoleRecepisse}}, store.StatutAffichable},
		{"export Dém'Act", store.Acte{Statut: "importe", Emetteur: "CA", Transmissible: true, EtatDemact: "Exécutoire sans délai ou délai écoulé"}, nil, store.StatutAffichable},
		{"déjà affiché", store.Acte{Statut: "affiche", Emetteur: "CE"}, nil, ""},
	}
	for _, c := range cases {
		p := Proposer(&c.acte, c.docs)
		got := ""
		if p != nil {
			got = p.Statut
		}
		if got != c.statut {
			t.Errorf("%s : %q, attendu %q", c.nom, got, c.statut)
		}
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestChangerStatutEtExport(t *testing.T) {
	e := newEnv(t)
	e.importer(e.fichier("2025-2026_16_0999999Z.pdf", acteDoc("16", "Budget initial", "", 0)),
		e.fichier("2025-2026_33_0999999Z.pdf", acteDoc("33", "Budget initial", "", 0)))
	a16, _ := store.ActeParRef(e.st.DB(), uai, "2025-2026", "16")
	a33, _ := store.ActeParRef(e.st.DB(), uai, "2025-2026", "33")

	if err := e.g.ChangerStatut(ChangeStatut{Actes: []int64{a16.ID, a33.ID}, Statut: store.StatutAffichable}); err != nil {
		t.Fatal(err)
	}
	if err := e.g.ChangerStatut(ChangeStatut{Actes: []int64{a16.ID}, Statut: store.StatutAffiche, Mode: "publication", Date: "2026-04-20"}); err != nil {
		t.Fatal(err)
	}
	a, _ := store.ActeParID(e.st.DB(), a16.ID)
	if a.Statut != store.StatutAffiche || a.AfficheLe != "2026-04-20" || a.AfficheMode != "publication" {
		t.Errorf("acte affiché = %+v", a)
	}
	if err := e.g.ChangerStatut(ChangeStatut{Actes: []int64{a33.ID}, Statut: store.StatutAffiche, Mode: "télépathie"}); err == nil {
		t.Error("mode inconnu accepté")
	}
	_ = e.g.ChangerStatut(ChangeStatut{Actes: []int64{a33.ID}, Statut: store.StatutSansSuite})
	if err := e.g.ChangerStatut(ChangeStatut{Actes: []int64{a33.ID}, Statut: store.StatutAffiche}); err == nil {
		t.Error("un acte classé sans suite ne doit pas pouvoir être affiché")
	}
	// Retour à « importé » : la date d'affichage est effacée.
	_ = e.g.ChangerStatut(ChangeStatut{Actes: []int64{a16.ID}, Statut: store.StatutImporte})
	if a, _ := store.ActeParID(e.st.DB(), a16.ID); a.AfficheLe != "" {
		t.Error("date d'affichage non effacée")
	}

	csv := "\xEF\xBB\xBF\"N°séance\",\"N°enregistrement\",\"Date\",\"Objet de l'acte\",\"Type\",\"Etat\"\n" +
		"\"1\",\"16\",\"06/11/2025\",\"Budget initial\",\"TR\",\"Validé\"\n" +
		"\"5\",\"49\",\"09/07/2026\",\"Décision budgétaire modificative\",\"TR\",\"Exécutoire sans délai ou délai écoulé\"\n"
	p := filepath.Join(e.src, "Export.csv")
	_ = os.WriteFile(p, []byte(csv), 0o644)
	r, err := e.g.ImporterExport(p)
	if err != nil {
		t.Fatal(err)
	}
	if r.Lignes != 2 || r.MisAJour != 1 || len(r.Absents) != 1 || r.Absents[0].Numero != "49" || r.Absents[0].Annee != "2025-2026" {
		t.Errorf("rapport = %+v", r)
	}
	a, _ = store.ActeParID(e.st.DB(), a16.ID)
	if a.EtatDemact != "Validé" {
		t.Errorf("état Dém'Act = %q", a.EtatDemact)
	}
	if p := Proposer(a, nil); p == nil || p.Statut != store.StatutAffichable {
		t.Errorf("proposition après export = %+v", p)
	}
}

func TestAnneeScolaire(t *testing.T) {
	for d, want := range map[time.Time]string{
		time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC):  "2025-2026",
		time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC): "2025-2026",
		{}: "",
	} {
		if got := AnneeScolaire(d); got != want {
			t.Errorf("%v : %q", d, got)
		}
	}
}
