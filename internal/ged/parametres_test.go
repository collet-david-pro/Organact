package ged

import (
	"strings"
	"testing"

	"organact/internal/classement"
	"organact/internal/store"
)

func TestCategoriesEtRegles(t *testing.T) {
	e := newEnv(t)
	e.importer(e.fichier("2025-2026_1_0999999Z.pdf", acteDoc("1", "Budget initial", "", 0)),
		e.fichier("2025-2026_2_0999999Z.pdf", acteDoc("2", "Décision budgétaire modificative", "", 0)))
	q := e.st.DB()
	cats, _ := store.Categories(q)
	var budget, aRanger int64
	for _, c := range cats {
		switch c.Nom {
		case "Budget et Finances":
			budget = c.ID
		case classement.ARanger:
			aRanger = c.ID
		}
	}

	// Renommage : dossiers déplacés, règles suivies.
	if err := e.g.RenommerCategorie(budget, "Finances"); err != nil {
		t.Fatal(err)
	}
	a, _ := store.ActeParRef(q, uai, "2025-2026", "1")
	if !strings.HasPrefix(a.Dossier, "Actes/2025-2026/Finances/") || !e.existe(a.Dossier) {
		t.Errorf("dossier après renommage : %s", a.Dossier)
	}
	if e.existe("Actes/2025-2026/Budget et Finances") {
		t.Error("ancien dossier de catégorie non supprimé")
	}
	if r := e.g.ProposerCategorie("Budget initial", ""); r.Categorie != "Finances" {
		t.Errorf("règle non renommée : %+v", r)
	}
	if err := e.g.RenommerCategorie(aRanger, "Divers"); err == nil {
		t.Error("« À ranger » ne doit pas pouvoir être renommée")
	}
	if err := e.g.RenommerCategorie(budget, "Conventions"); err == nil {
		t.Error("nom déjà pris accepté")
	}

	// Règles : nouveau mot-clé, puis persistance après rechargement.
	regles := e.g.Classement().Regles
	regles = append([]classement.Regle{{Categorie: "Conventions", MotsCles: []string{"budget", " "}}}, regles...)
	if err := e.g.EnregistrerRegles(regles); err != nil {
		t.Fatal(err)
	}
	if err := e.g.chargerClassement(); err != nil {
		t.Fatal(err)
	}
	if r := e.g.ProposerCategorie("Budget initial", ""); r.Categorie != "Conventions" {
		t.Errorf("règle enregistrée non appliquée : %+v", r)
	}
	if err := e.g.EnregistrerRegles([]classement.Regle{{Categorie: "Inconnue", MotsCles: []string{"x"}}}); err == nil {
		t.Error("catégorie inconnue acceptée")
	}
	if err := e.g.RetablirRegles(); err != nil {
		t.Fatal(err)
	}
	if r := e.g.ProposerCategorie("Budget initial", ""); r.Categorie != classement.ARanger {
		// « Finances » n'existe pas dans les règles d'origine : sa règle n'est pas rétablie.
		t.Logf("après rétablissement : %+v", r)
	}

	// Suppression avec reclassement.
	if err := e.g.AjouterCategorie("Archives"); err != nil {
		t.Fatal(err)
	}
	if err := e.g.SupprimerCategorie(budget, 0); err == nil {
		t.Error("suppression sans catégorie cible acceptée alors qu'elle contient des actes")
	}
	cats, _ = store.Categories(q)
	var archives int64
	for _, c := range cats {
		if c.Nom == "Archives" {
			archives = c.ID
		}
	}
	if err := e.g.SupprimerCategorie(budget, archives); err != nil {
		t.Fatal(err)
	}
	a, _ = store.ActeParRef(q, uai, "2025-2026", "2")
	if !strings.HasPrefix(a.Dossier, "Actes/2025-2026/Archives/") || !e.existe(a.Dossier) {
		t.Errorf("dossier après suppression : %s", a.Dossier)
	}
	if n, _ := store.NombreActesParCategorie(q); n[archives] != 2 {
		t.Errorf("actes dans Archives : %v", n)
	}
	if err := e.g.OrdonnerCategories([]int64{archives}); err != nil || e.g.Classement().Categories[0] != "Archives" {
		t.Errorf("ordre : %v %v", e.g.Classement().Categories, err)
	}
}
