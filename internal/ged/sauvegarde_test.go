package ged

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"organact/internal/store"
)

func TestSauvegardeEtImport(t *testing.T) {
	// Établissement A : deux actes, une pièce partagée, un PV, un dossier.
	a := newEnv(t)
	a.importer(a.fichier("2025-2026_1_0999999Z.pdf", acteDoc("1", "Budget initial", "", 1)),
		a.fichier("2025-2026_2_0999999Z.pdf", acteDoc("2", "Décision budgétaire modificative", "", 1)))
	a1, a2 := a.acte("1"), a.acte("2")
	commune := a.fichier("Annexe budgétaire.pdf", nil)
	a.g.AjouterPiecesJointes(a1.ID, []string{commune})
	a.g.AjouterPiecesJointes(a2.ID, []string{commune})
	if err := a.g.JoindrePV(a1.SeanceID, a.fichier("PV.pdf", nil)); err != nil {
		t.Fatal(err)
	}
	dos, _ := store.CreerDossier(a.st.DB(), "Budget 2026", "")
	_ = store.AjouterActeDossier(a.st.DB(), dos, a2.ID)

	archive := filepath.Join(t.TempDir(), "sauvegarde.zip")
	m, err := a.g.SauvegardeComplete(archive, "test")
	if err != nil {
		t.Fatal(err)
	}
	if m.Actes != 2 || a.g.DerniereSauvegardeComplete() == "" {
		t.Errorf("manifeste = %+v", m)
	}
	if lu, err := LireSauvegarde(archive); err != nil || lu.Actes != 2 {
		t.Fatalf("lecture du manifeste : %+v, %v", lu, err)
	}

	// Établissement B (autre UAI) : import des actes de A.
	b := newEnv(t)
	autre := acteDoc("1", "Budget initial", "", 0)
	autre.Acte.UAI, autre.Ref.UAI, autre.Acte.Etablissement.UAI = "0999998Y", "0999998Y", "0999998Y"
	b.importer(b.fichier("2025-2026_1_0999998Y.pdf", autre))
	r, err := b.g.ImporterSauvegarde(archive)
	if err != nil {
		t.Fatal(err)
	}
	if r.Actes != 2 || r.Ignores != 0 || r.Documents != 4 || len(r.Problemes) != 0 {
		t.Errorf("rapport = %+v", r)
	}
	b1, _ := store.ActeParRef(b.st.DB(), uai, "2025-2026", "1")
	b2, _ := store.ActeParRef(b.st.DB(), uai, "2025-2026", "2")
	if b1 == nil || b2 == nil {
		t.Fatal("actes non importés")
	}
	docs2, _ := store.DocumentsActe(b.st.DB(), b2.ID)
	var lie bool
	for _, d := range docs2 {
		if !d.Lie && !b.existe(d.Chemin) {
			t.Errorf("fichier absent : %s", d.Chemin)
		}
		lie = lie || d.Lie
	}
	if !lie {
		t.Error("la pièce partagée doit rester partagée après import")
	}
	if l, _ := store.ListeActes(b.st.DB(), store.FiltreActes{Texte: "budget"}); len(l) < 2 {
		t.Error("le texte des documents doit être réindexé")
	}
	if ds, _ := store.Dossiers(b.st.DB()); len(ds) != 1 || ds[0].NbActes != 1 {
		t.Errorf("dossiers = %+v", ds)
	}
	if s, _ := store.ListeSeances(b.st.DB(), "2025-2026"); len(s) == 0 {
		t.Error("séances non importées")
	}

	// Réimport : rien de nouveau.
	r, err = b.g.ImporterSauvegarde(archive)
	if err != nil || r.Actes != 0 || r.Ignores != 2 {
		t.Errorf("réimport : %+v, %v", r, err)
	}
}

func TestExtraireRefuseCheminSuspect(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "piege.zip")
	f, _ := os.Create(p)
	zw := zip.NewWriter(f)
	w, _ := zw.Create(nomManifesteSauvegarde)
	_, _ = w.Write([]byte(`{"format":1}`))
	_, _ = zw.Create(store.DBFile)
	w, _ = zw.Create("Actes/../../evasion.txt")
	_, _ = w.Write([]byte("x"))
	zw.Close()
	f.Close()
	if err := ExtraireSauvegarde(p, filepath.Join(dir, "cible")); err == nil {
		t.Error("une archive qui sort du dossier doit être refusée")
	}
	if _, err := os.Stat(filepath.Join(dir, "evasion.txt")); err == nil {
		t.Error("fichier écrit hors du dossier")
	}
	if _, err := LireSauvegarde(filepath.Join(dir, "absent.zip")); err == nil {
		t.Error("archive absente acceptée")
	}
}
