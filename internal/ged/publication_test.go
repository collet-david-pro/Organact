package ged

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"organact/internal/store"
)

// contenuPublic liste les fichiers du dossier public (chemins avec « / »).
func contenuPublic(t *testing.T, racine string) []string {
	t.Helper()
	var out []string
	_ = filepath.WalkDir(racine, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(racine, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func lire(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func (e *env) pieces(acteID int64) map[int]store.Document {
	docs, _ := store.DocumentsActe(e.st.DB(), acteID)
	out := map[int]store.Document{}
	for _, d := range docs {
		if d.Role == store.RolePieceJointe {
			out[d.Ordre] = d
		}
	}
	return out
}

func (e *env) afficher(mode string, ids ...int64) {
	e.t.Helper()
	if err := e.g.ChangerStatut(ChangeStatut{Actes: ids, Statut: store.StatutAffiche, Date: "2026-04-20", Mode: mode}); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) publier() *RapportPublication {
	e.t.Helper()
	r, err := e.g.Publier(uai)
	if err != nil {
		e.t.Fatal(err)
	}
	return r
}

func TestDossierPublic(t *testing.T) {
	e := newEnv(t)
	rect := acteDoc("7-1", "Budget initial", "", 0)
	rect.Acte.Remplace = "7"
	e.importer(
		e.fichier("2025-2026_7_0999999Z.pdf", acteDoc("7", "Budget initial", "", 2)),
		e.fichier("2025-2026_8_0999999Z.pdf", acteDoc("8", "Délégation de signature", "", 0)),
		e.fichier("2025-2026_7-1_0999999Z.pdf", rect),
	)
	a7, a8, a71 := e.acte("7"), e.acte("8"), e.acte("7-1")
	// Affichés au dépôt, à une date calculée déjà passée : on les reporte à
	// une date à venir, pour les publier un par un.
	if err := e.g.ChangerStatut(ChangeStatut{Actes: []int64{a7.ID, a8.ID, a71.ID}, Date: "2099-01-01"}); err != nil {
		t.Fatal(err)
	}
	if p, _ := e.g.StatutPublication(a8.ID); p == nil || p.Publie || !strings.Contains(p.Raison, "à partir du 01/01/2099") {
		t.Errorf("acte à afficher plus tard : %+v", p)
	}
	e.g.AjouterPiecesJointes(a7.ID, []string{e.fichier("Annexe budgétaire.pdf", nil), e.fichier("Liste des élèves.pdf", nil)})
	pj := e.pieces(a7.ID)

	// Le dossier public ne peut pas être dans le dossier de stockage.
	if _, err := e.g.DefinirDossierPublic(uai, filepath.Join(e.st.Root(), RacineActes)); err == nil {
		t.Error("un dossier public dans le dossier de stockage doit être refusé")
	}

	pub := t.TempDir()
	// Un fichier déposé par quelqu'un d'autre n'est jamais touché.
	os.WriteFile(filepath.Join(pub, "Lisez-moi.txt"), []byte("à garder"), 0o644)

	r, err := e.g.DefinirDossierPublic(uai, pub)
	if err != nil {
		t.Fatal(err)
	}
	if r.Actes != 0 || r.Ajoutes != 1 {
		t.Fatalf("aucun acte arrivé à sa date d'affichage : seul le registre est attendu, %+v", r)
	}

	// Acte affiché : l'acte et ses seules pièces cochées « publique ».
	e.afficher("affichage", a7.ID)
	if err := e.g.DefinirPiecePublique(a7.ID, pj[1].ID, true); err != nil {
		t.Fatal(err)
	}
	r = e.publier()
	a7 = e.acte("7")
	dossier := dossierPublicActe(a7, "")
	titre := filepath.Base(dossier)
	acte7 := dossier + "/" + titre + ".pdf"
	pj7 := dossier + "/007 - PJ 1 - Annexe budgétaire.pdf"
	attendu := []string{acte7, pj7, "Lisez-moi.txt", NomRegistrePublic}
	sort.Strings(attendu)
	if got := contenuPublic(t, pub); strings.Join(got, "|") != strings.Join(attendu, "|") {
		t.Fatalf("dossier public :\n%v\nattendu :\n%v", got, attendu)
	}
	if r.Actes != 1 || r.Ajoutes != 2 || r.MisAJour != 1 {
		t.Errorf("rapport : %+v", r)
	}
	if !strings.HasPrefix(dossier, "2025-2026/") {
		t.Errorf("le dossier public reprend l'arborescence année/catégorie/acte : %s", dossier)
	}

	// Rien ne change : rien n'est réécrit.
	if r = e.publier(); r.Ajoutes+r.MisAJour+r.Retires != 0 {
		t.Errorf("deuxième passage sans changement : %+v", r)
	}

	// Copie signée : elle remplace l'original dans le dossier public.
	if _, err := e.g.EnregistrerDerive(pj[1].ID, []byte("%PDF-1.7 signé"), "signature"); err != nil {
		t.Fatal(err)
	}
	if r = e.publier(); r.MisAJour != 1 || lire(t, filepath.Join(pub, filepath.FromSlash(pj7))) != "%PDF-1.7 signé" {
		t.Errorf("la copie signée doit être publiée à la place de l'original : %+v", r)
	}

	// Versions au choix : l'originale et la copie signée, ou l'originale seule.
	if err := e.g.DefinirPiecePublique(a7.ID, pj[1].ID, true); err != nil {
		t.Fatal(err)
	}
	pj7signe := dossier + "/007 - PJ 1 - Annexe budgétaire (signé).pdf"
	e.publier()
	if lire(t, filepath.Join(pub, filepath.FromSlash(pj7))) == "%PDF-1.7 signé" || lire(t, filepath.Join(pub, filepath.FromSlash(pj7signe))) != "%PDF-1.7 signé" {
		t.Errorf("les deux versions doivent être publiées : %v", contenuPublic(t, pub))
	}
	var signee store.Document
	docs, _ := store.DocumentsActe(e.st.DB(), a7.ID)
	for _, d := range docs {
		if d.Role == store.RoleDerive && sourceDe(d) == pj[1].ID {
			signee = d
		}
	}
	if err := e.g.DefinirPiecePublique(a7.ID, signee.ID, false); err != nil {
		t.Fatal(err)
	}
	e.publier()
	if _, err := os.Stat(filepath.Join(pub, filepath.FromSlash(pj7signe))); !os.IsNotExist(err) || lire(t, filepath.Join(pub, filepath.FromSlash(pj7))) == "%PDF-1.7 signé" {
		t.Errorf("seule l'originale doit être publiée : %v", contenuPublic(t, pub))
	}
	// La copie signée redevient la seule version publiée.
	_ = e.g.DefinirPiecePublique(a7.ID, pj[1].ID, false)
	_ = e.g.DefinirPiecePublique(a7.ID, signee.ID, true)
	if e.publier(); lire(t, filepath.Join(pub, filepath.FromSlash(pj7))) != "%PDF-1.7 signé" {
		t.Errorf("la copie signée seule doit reprendre le nom de la pièce : %v", contenuPublic(t, pub))
	}

	// Acte notifié à l'intéressé : pas publié.
	e.afficher("notification", a8.ID)
	if r = e.publier(); r.Actes != 1 {
		t.Errorf("un acte notifié ne doit pas être publié : %+v", r)
	}
	if p, _ := e.g.StatutPublication(a8.ID); p == nil || p.Publie || !p.Active {
		t.Errorf("statut de l'acte notifié : %+v", p)
	}
	// … sauf choix explicite sur sa fiche.
	if err := e.g.PublierNotifie(a8.ID, true); err != nil {
		t.Fatal(err)
	}
	if r = e.publier(); r.Actes != 2 || r.Ajoutes != 1 {
		t.Errorf("acte notifié publié à la demande : %+v", r)
	}
	if err := e.g.PublierNotifie(a7.ID, true); err == nil {
		t.Error("le choix ne concerne que les actes notifiés")
	}
	// Remarqué « affiché » autrement : le choix tombe.
	e.afficher("affichage", a8.ID)
	if e.acte("8").PublierNotifie {
		t.Error("le choix de publier un acte notifié doit tomber quand le mode change")
	}
	e.afficher("notification", a8.ID)
	if r = e.publier(); r.Actes != 1 || r.Retires != 1 {
		t.Errorf("acte de nouveau notifié, sans choix : retiré, %+v", r)
	}

	// Un fichier de même nom, non placé par Organ'act, n'est pas écrasé.
	e.afficher("affichage", a8.ID)
	a8 = e.acte("8")
	d8 := dossierPublicActe(a8, "")
	acte8 := filepath.Join(pub, filepath.FromSlash(d8+"/"+filepath.Base(d8)+".pdf"))
	os.MkdirAll(filepath.Dir(acte8), 0o755)
	os.WriteFile(acte8, []byte("version de quelqu'un d'autre"), 0o644)
	if r = e.publier(); len(r.Problemes) != 1 || lire(t, acte8) != "version de quelqu'un d'autre" {
		t.Errorf("conflit de nom : %+v", r)
	}
	os.Remove(acte8)
	e.publier()

	// Rectificatif affiché : l'acte qu'il remplace est retiré, son dossier aussi.
	e.afficher("affichage", a71.ID)
	r = e.publier()
	if r.Retires != 2 {
		t.Errorf("l'acte 7, remplacé par le 7-1, doit être retiré : %+v", r)
	}
	if _, err := os.Stat(filepath.Join(pub, filepath.FromSlash(dossier))); !os.IsNotExist(err) {
		t.Error("le dossier vide de l'acte remplacé doit disparaître")
	}
	if p, _ := e.g.StatutPublication(a7.ID); p.Publie || !strings.Contains(p.Raison, "7-1") {
		t.Errorf("statut de l'acte remplacé : %+v", p)
	}
	if got := contenuPublic(t, pub); !contientChemin(got, "Lisez-moi.txt") || contientSuffixe(got, NomManifeste) {
		t.Errorf("dossier public : %v", got)
	}

	// Changement de dossier : l'ancien reste tel quel, le nouveau est rempli.
	avant := contenuPublic(t, pub)
	pub2 := t.TempDir()
	if r, err = e.g.DefinirDossierPublic(uai, pub2); err != nil || r.Actes != 2 {
		t.Fatalf("nouveau dossier public : %+v, %v", r, err)
	}
	if strings.Join(contenuPublic(t, pub), "|") != strings.Join(avant, "|") {
		t.Error("l'ancien dossier public ne doit plus être touché")
	}

	// Arrêt de la publication.
	if _, err := e.g.DefinirDossierPublic(uai, ""); err != nil {
		t.Fatal(err)
	}
	if r := e.publier(); r != nil {
		t.Errorf("sans dossier public, rien à faire : %+v", r)
	}
}

func TestPiecePubliqueRemplacee(t *testing.T) {
	e := newEnv(t)
	e.importer(e.fichier("2025-2026_9_0999999Z.pdf", acteDoc("9", "Budget initial", "", 1)))
	a := e.acte("9")
	e.g.AjouterPiecesJointes(a.ID, []string{e.fichier("Annexe.pdf", nil)})
	if err := e.g.DefinirPiecePublique(a.ID, e.pieces(a.ID)[1].ID, true); err != nil {
		t.Fatal(err)
	}
	if err := e.g.DefinirPiecePublique(a.ID, e.pieces(a.ID)[1].ID-1, true); err == nil {
		t.Error("l'acte lui-même ne se coche pas")
	}
	e.g.RemplacerPieceJointe(a.ID, e.pieces(a.ID)[1].ID, e.fichier("Annexe corrigée.pdf", nil))
	if !e.pieces(a.ID)[1].Publique {
		t.Error("la pièce de remplacement doit rester publique")
	}
}

func TestLienEtAffiche(t *testing.T) {
	e := newEnv(t)
	e.importer(e.fichier("2025-2026_9_0999999Z.pdf", acteDoc("9", "Budget initial", "", 0)))
	if _, err := e.g.AffichePublique(uai); err == nil {
		t.Error("pas d'affiche sans lien public")
	}
	if err := e.g.DefinirLienPublic(uai, "nuage.example/s/abc"); err == nil {
		t.Error("un lien sans https:// doit être refusé")
	}
	lien := "https://nuage.example.fr/index.php/s/AbCdEfGh123456789"
	if err := e.g.DefinirLienPublic(uai, lien); err != nil {
		t.Fatal(err)
	}
	p, err := e.g.AffichePublique(uai)
	if err != nil {
		t.Fatal(err)
	}
	if b := lire(t, p); !strings.HasPrefix(b, "%PDF-") || !strings.Contains(b, lien) {
		t.Error("l'affiche doit être un PDF contenant le lien")
	}
	q, err := e.g.QRCodePublic(uai)
	if err != nil {
		t.Fatal(err)
	}
	if b := lire(t, q); !strings.HasPrefix(b, "\x89PNG") {
		t.Error("le QR code doit être une image PNG")
	}
}

func contientChemin(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func contientSuffixe(l []string, s string) bool {
	for _, x := range l {
		if strings.HasSuffix(x, s) {
			return true
		}
	}
	return false
}
