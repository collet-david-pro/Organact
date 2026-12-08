package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func openTest(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestOpenReopenBackup(t *testing.T) {
	root := t.TempDir()
	s, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetParametre(s.DB(), "essai", "1"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := os.Stat(filepath.Join(root, DataDir, LockFile)); !os.IsNotExist(err) {
		t.Error("le verrou doit être retiré à la fermeture")
	}

	// Réouverture : sauvegarde automatique, données conservées.
	s, err = Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if v, _ := Parametre(s.DB(), "essai", ""); v != "1" {
		t.Errorf("paramètre perdu : %q", v)
	}
	backups, _ := filepath.Glob(filepath.Join(root, DataDir, BackupDir, "organact-*.db"))
	if len(backups) != 1 {
		t.Errorf("%d sauvegarde(s), attendu 1", len(backups))
	}
}

func TestBackupRotation(t *testing.T) {
	s := openTest(t)
	for range backupsToKeep + 3 {
		if _, err := s.Backup(); err != nil {
			t.Fatal(err)
		}
	}
	backups, _ := filepath.Glob(filepath.Join(s.Root(), DataDir, BackupDir, "organact-*.db"))
	if len(backups) != backupsToKeep {
		t.Errorf("%d sauvegardes, attendu %d", len(backups), backupsToKeep)
	}
}

func TestVerrouAutrePoste(t *testing.T) {
	root := t.TempDir()
	lock := filepath.Join(root, DataDir, LockFile)
	_ = os.MkdirAll(filepath.Dir(lock), 0o755)
	_ = os.WriteFile(lock, []byte("AUTRE-POSTE\n2026-01-01T00:00:00Z\n"), 0o644)
	if _, err := Open(root); !errors.Is(err, ErrVerrou) {
		t.Fatalf("erreur = %v, attendu ErrVerrou", err)
	}
	// Verrou laissé par ce poste (fermeture brutale) : repris.
	host, _ := os.Hostname()
	_ = os.WriteFile(lock, []byte(host+"\n"), 0o644)
	s, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
}

func TestActesDocumentsRecherche(t *testing.T) {
	s := openTest(t)
	q := s.DB()
	if err := InitCategories(q, []string{"Budget et Finances", "Conventions"}); err != nil {
		t.Fatal(err)
	}
	if err := InitCategories(q, []string{"Autre"}); err != nil {
		t.Fatal(err)
	}
	cats, _ := Categories(q)
	if len(cats) != 2 {
		t.Fatalf("catégories = %v (la liste par défaut ne doit être posée qu'une fois)", cats)
	}
	catID, _ := CategorieID(q, "Conventions")
	newID, _ := CategorieID(q, "Nouvelle")
	if catID != cats[1].ID || newID == 0 {
		t.Errorf("CategorieID = %d / %d", catID, newID)
	}

	if err := UpsertEtablissement(q, Etablissement{UAI: "0999999Z", Nom: "COLLEGE DES TESTS"}); err != nil {
		t.Fatal(err)
	}
	if err := UpsertEtablissement(q, Etablissement{UAI: "0999999Z", Nom: "AUTRE NOM", Academie: "ACADEMIE D'EXEMPLE"}); err != nil {
		t.Fatal(err)
	}
	etabs, _ := Etablissements(q)
	if len(etabs) != 1 || etabs[0].Nom != "COLLEGE DES TESTS" || etabs[0].Academie != "ACADEMIE D'EXEMPLE" {
		t.Errorf("établissements = %+v", etabs)
	}

	sid, err := UpsertSeance(q, Seance{UAI: "0999999Z", Annee: "2025-2026", Emetteur: "CA", Numero: 4, ReunieLe: "2026-04-09"})
	if err != nil {
		t.Fatal(err)
	}
	sid2, _ := UpsertSeance(q, Seance{UAI: "0999999Z", Annee: "2025-2026", Emetteur: "CA", Numero: 4, Presidence: "Camille Martin"})
	if sid != sid2 {
		t.Errorf("même séance, identifiants %d et %d", sid, sid2)
	}

	a := &Acte{UAI: "0999999Z", Annee: "2025-2026", Numero: "39", Emetteur: "CA", Transmissible: true,
		Objet: "Décision budgétaire modificative", SeanceID: sid, PJAttendues: 2, CategorieID: cats[0].ID}
	if err := InsertActe(q, a); err != nil {
		t.Fatal(err)
	}
	if err := InsertActe(q, &Acte{UAI: "0999999Z", Annee: "2025-2026", Numero: "39"}); err == nil {
		t.Error("deux actes de même référence doivent être refusés")
	}
	got, _ := ActeParRef(q, "0999999Z", "2025-2026", "39")
	if got == nil || got.ID != a.ID || got.SeanceID != sid || got.Statut != StatutImporte {
		t.Errorf("ActeParRef = %+v", got)
	}
	if none, _ := ActeParRef(q, "0999999Z", "2025-2026", "40"); none != nil {
		t.Error("acte inconnu trouvé")
	}

	doc := &Document{ActeID: a.ID, Role: RoleActe, Chemin: "Actes/x/acte.pdf", SHA256: "abc", Taille: 10, FichierModifieLe: now()}
	if err := InsertDocument(q, doc, "Le conseil d'administration valide la décision budgétaire"); err != nil {
		t.Fatal(err)
	}
	pj := &Document{ActeID: a.ID, Role: RolePieceJointe, Ordre: 1, Chemin: "Actes/x/pj1.pdf", SHA256: "def", Taille: 5, FichierModifieLe: now()}
	if err := InsertDocument(q, pj, ""); err != nil {
		t.Fatal(err)
	}

	liste, err := ListeActes(q, FiltreActes{})
	if err != nil || len(liste) != 1 {
		t.Fatalf("ListeActes = %v, %v", liste, err)
	}
	r := liste[0]
	if !r.ASonPDF || r.PJAttendues != 2 || r.PJPresentes != 1 || r.Categorie != "Budget et Finances" || r.SeanceNumero != 4 {
		t.Errorf("résumé = %+v", r)
	}
	for texte, want := range map[string]int{"budgetaire": 1, "BUDGÉT": 1, "conseil valide": 1, "convention": 0, `"); DROP TABLE actes; --`: 0} {
		l, err := ListeActes(q, FiltreActes{Texte: texte})
		if err != nil || len(l) != want {
			t.Errorf("recherche %q : %d résultat(s), %v ; attendu %d", texte, len(l), err, want)
		}
	}
	if l, _ := ListeActes(q, FiltreActes{PJManquantes: true}); len(l) != 1 {
		t.Error("l'acte doit apparaître dans les pièces jointes manquantes")
	}
	if l, _ := ListeActes(q, FiltreActes{Annee: "2024-2025"}); len(l) != 0 {
		t.Error("filtre par année inopérant")
	}

	docs, _ := DocumentsActe(q, a.ID)
	if len(docs) != 2 || docs[0].Role != RoleActe {
		t.Errorf("documents = %+v", docs)
	}
	if n, _ := ProchainOrdre(q, a.ID, RolePieceJointe); n != 2 {
		t.Errorf("ProchainOrdre = %d", n)
	}
	if err := Journaliser(q, "import", a.ID, "essai"); err != nil {
		t.Fatal(err)
	}
}

func TestMotDePasseEtSignataires(t *testing.T) {
	s := openTest(t)
	q := s.DB()
	if ok, _ := MotDePasseDefini(q); ok {
		t.Fatal("aucun mot de passe au départ")
	}
	if err := DefinirMotDePasse(q, "", "court"); err == nil {
		t.Error("mot de passe trop court accepté")
	}
	if err := DefinirMotDePasse(q, "", "secret-fictif"); err != nil {
		t.Fatal(err)
	}
	if err := VerifierMotDePasse(q, "secret-fictif"); err != nil {
		t.Error(err)
	}
	if err := VerifierMotDePasse(q, "autre"); !errors.Is(err, ErrMotDePasse) {
		t.Errorf("mauvais mot de passe : %v", err)
	}
	if err := DefinirMotDePasse(q, "faux", "nouveau-secret"); !errors.Is(err, ErrMotDePasse) {
		t.Error("changement sans l'ancien mot de passe accepté")
	}
	if err := DefinirMotDePasse(q, "secret-fictif", "nouveau-secret"); err != nil {
		t.Fatal(err)
	}

	sg := &Signataire{Nom: "Camille Martin", Fonction: "Principale"}
	if err := InsertSignataire(q, sg); err != nil {
		t.Fatal(err)
	}
	_ = SetFichierSignataire(q, sg.ID, "organact_donnees/signatures/1.png")
	l, _ := Signataires(q)
	if len(l) != 1 || l[0].Fichier == "" {
		t.Errorf("signataires = %+v", l)
	}
	_ = SupprimerSignataire(q, sg.ID)
	if l, _ := Signataires(q); len(l) != 0 {
		t.Error("signataire non supprimé")
	}
}
