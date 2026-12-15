package ged

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDossierDepot(t *testing.T) {
	e := newEnv(t)
	depot := e.src

	// Refusés : dans le dossier d'Organ'act, le contenant, ou introuvable.
	for _, d := range []string{filepath.Join(e.st.Root(), RacineActes), filepath.Dir(e.st.Root()), filepath.Join(depot, "absent")} {
		if err := e.g.DefinirDossierDepot(d); err == nil {
			t.Errorf("dossier de dépôt %s : refus attendu", d)
		}
	}
	if e.g.DossierDepot() != "" {
		t.Fatal("aucun dossier de dépôt ne doit être enregistré après un refus")
	}
	if f, err := e.g.FichiersDepot(); err != nil || len(f) != 0 {
		t.Fatalf("sans dossier de dépôt : aucun fichier, %v %v", f, err)
	}

	if err := e.g.DefinirDossierDepot(depot); err != nil {
		t.Fatal(err)
	}

	acte := e.fichier("2025-2026_7_0999999Z.pdf", acteDoc("7", "Budget initial", "", 0))
	autre := e.fichier("Notes.pdf", nil) // pas un document Dém'Act
	os.WriteFile(filepath.Join(depot, "Lisez-moi.txt"), []byte("ignoré"), 0o644)
	os.WriteFile(filepath.Join(depot, "export.CSV"), []byte("csv"), 0o644)
	os.MkdirAll(filepath.Join(depot, "Ancien"), 0o755)
	os.WriteFile(filepath.Join(depot, "Ancien", "vieux.pdf"), []byte("sous-dossier"), 0o644)

	f, err := e.g.FichiersDepot()
	if err != nil {
		t.Fatal(err)
	}
	if len(f) != 3 || filepath.Base(f[0]) != "2025-2026_7_0999999Z.pdf" || filepath.Base(f[1]) != "Notes.pdf" || filepath.Base(f[2]) != "export.CSV" {
		t.Fatalf("PDF et CSV du dossier, sans les sous-dossiers : %v", f)
	}

	// Rangés (l'acte, et l'autre fichier comme pièce jointe en attente) :
	// déplacés dans « Importés ».
	res := e.importer(acte, autre)
	if statuts(res) != "ajoute,pj_en_attente" {
		t.Fatalf("statuts : %s", statuts(res))
	}
	if n := e.g.ArchiverDepot(res); n != 2 {
		t.Fatalf("2 fichiers archivés attendus, %d", n)
	}
	if _, err := os.Stat(filepath.Join(depot, SousDossierImportes, "2025-2026_7_0999999Z.pdf")); err != nil {
		t.Error("l'acte rangé doit être dans « Importés »")
	}
	if _, err := os.Stat(acte); err == nil {
		t.Error("l'acte rangé ne doit plus être dans le dossier de dépôt")
	}
	if _, err := os.Stat(filepath.Join(depot, SousDossierImportes, "Notes.pdf")); err != nil {
		t.Error("la pièce jointe mise en attente doit être dans « Importés »")
	}

	// Téléchargé une deuxième fois : déjà présent, archivé sans écraser le premier.
	acte = e.fichier("2025-2026_7_0999999Z.pdf", acteDoc("7", "Budget initial", "", 0))
	res = e.importer(acte)
	if statuts(res) != "deja_present" || e.g.ArchiverDepot(res) != 1 {
		t.Fatalf("doublon : %s", statuts(res))
	}
	if _, err := os.Stat(filepath.Join(depot, SousDossierImportes, "2025-2026_7_0999999Z (2).pdf")); err != nil {
		t.Error("le deuxième exemplaire doit être archivé sous un autre nom")
	}

	// Un fichier pris ailleurs que dans le dossier de dépôt n'est jamais déplacé.
	ailleurs := filepath.Join(t.TempDir(), "x.pdf")
	os.WriteFile(ailleurs, []byte("x"), 0o644)
	if e.g.ArchiverFichiersDepot([]string{ailleurs}) != 0 {
		t.Error("seuls les fichiers du dossier de dépôt sont déplacés")
	}

	// Dossier public et dossier de dépôt ne se chevauchent pas.
	if _, err := e.g.DefinirDossierPublic(uai, depot); err == nil {
		t.Error("le dossier de dépôt ne peut pas être un dossier public")
	}
	if _, err := e.g.DefinirDossierPublic(uai, filepath.Join(depot, SousDossierImportes)); err == nil {
		t.Error("un dossier public dans le dossier de dépôt doit être refusé")
	}
	pub := t.TempDir()
	if _, err := e.g.DefinirDossierPublic(uai, pub); err != nil {
		t.Fatal(err)
	}
	if err := e.g.DefinirDossierDepot(pub); err == nil {
		t.Error("un dossier public ne peut pas être le dossier de dépôt")
	}

	// Retrait.
	if err := e.g.DefinirDossierDepot(""); err != nil || e.g.DossierDepot() != "" {
		t.Fatalf("retrait du dossier de dépôt : %v", err)
	}
}
