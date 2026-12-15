package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"organact/internal/ged"

	"github.com/phpdave11/gofpdf"
)

func pdfTexte(t *testing.T, chemin, texte string) {
	t.Helper()
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Helvetica", "", 12)
	pdf.MultiCell(0, 6, texte, "", "L", false)
	if err := pdf.OutputFileAndClose(chemin); err != nil {
		t.Fatal(err)
	}
}

func TestPiecesEnAttente(t *testing.T) {
	dir := t.TempDir()
	if err := ged.CreerDecouverte(dir); err != nil {
		t.Fatal(err)
	}
	a := New(dir)
	if err := a.ouvrir(); err != nil {
		t.Fatal(err)
	}
	defer a.Shutdown(context.Background())

	// Un PDF avec du texte, une image (texte reconnu plus tard).
	recus := t.TempDir()
	cheminPDF := filepath.Join(recus, "scan convention.pdf")
	pdfTexte(t, cheminPDF, "Convention d'utilisation du gymnase municipal entre la commune et le college, pour les cours d'EPS.")
	cheminImg := filepath.Join(recus, "IMG_0001.jpg")
	_ = os.WriteFile(cheminImg, []byte("image"), 0o644)

	res, err := a.MettrePiecesEnAttente([]string{recus})
	if err != nil || len(res) != 2 || res[0].Statut != ged.ResPJAttente || res[1].Statut != ged.ResPJAttente {
		t.Fatalf("mise en attente : %+v, %v", res, err)
	}
	// Une deuxième fois : déjà en attente.
	if res, _ := a.MettrePiecesEnAttente([]string{cheminPDF}); res[0].Statut != ged.ResDejaPresent {
		t.Errorf("doublon : %+v", res)
	}
	l, err := a.PiecesEnAttente()
	if err != nil || len(l) != 2 {
		t.Fatalf("pièces en attente : %+v, %v", l, err)
	}
	var conv, img ged.PieceEnAttente
	for _, p := range l {
		if p.Nom == "scan convention.pdf" {
			conv = p
		} else {
			img = p
		}
	}
	if len(conv.Propositions) == 0 || conv.Propositions[0].Numero != "12" || len(conv.Propositions[0].Raisons) == 0 {
		t.Fatalf("propositions de la convention : %+v", conv.Propositions)
	}
	if len(img.Propositions) != 0 {
		t.Errorf("image sans texte : aucune proposition attendue, %+v", img.Propositions)
	}

	// Rattachement : la pièce rejoint l'acte, qui n'est plus à compléter.
	r, err := a.RattacherPieceEnAttente(conv.Document.ID, conv.Propositions[0].ID)
	if err != nil || r.Statut != ged.ResPJ {
		t.Fatalf("rattachement : %+v, %v", r, err)
	}
	if l, _ := a.ActesACompleter(); len(l) != 1 || l[0].Numero != "15" {
		t.Errorf("acte 12 encore à compléter : %+v", l)
	}
	if _, err := os.Stat(filepath.Join(dir, "Actes", ged.DossierPJAttente, "scan convention.pdf")); !os.IsNotExist(err) {
		t.Error("le fichier doit quitter le dossier d'attente")
	}
	// Suppression de l'image : le fichier d'origine reste.
	if err := a.SupprimerPieceEnAttente(img.Document.ID); err != nil {
		t.Fatal(err)
	}
	if l, _ := a.PiecesEnAttente(); len(l) != 0 {
		t.Errorf("pièces restantes : %+v", l)
	}
	if _, err := os.Stat(cheminImg); err != nil {
		t.Error("le fichier d'origine ne doit pas être touché")
	}
	if r, _ := a.ged.VerifierIntegrite(true); r == nil || len(r.Anomalies) != 0 {
		t.Errorf("intégrité : %+v", r)
	}
}

// TestAjoutAvecPiecesJointes : à l'ajout d'un dossier, un fichier qui n'est
// pas un document Dém'Act est une pièce jointe, proposée à l'acte de son
// dossier s'il est seul.
func TestAjoutAvecPiecesJointes(t *testing.T) {
	dir := t.TempDir()
	if err := ged.CreerDecouverte(dir); err != nil {
		t.Fatal(err)
	}
	a := New(dir)
	if err := a.ouvrir(); err != nil {
		t.Fatal(err)
	}
	defer a.Shutdown(context.Background())
	src := t.TempDir()
	seul := filepath.Join(src, "acte seul")
	_ = os.Mkdir(seul, 0o755)
	_ = os.WriteFile(filepath.Join(seul, "annexe.docx"), []byte("annexe"), 0o644)
	_ = os.WriteFile(filepath.Join(src, "orpheline.jpg"), []byte("photo"), 0o644)
	pdfTexte(t, filepath.Join(seul, "notes.pdf"), "Notes diverses sans rapport.")

	l := a.AnalyserFichiers([]string{src})
	if len(l) != 3 {
		t.Fatalf("analyse : %+v", l)
	}
	for _, r := range l {
		if r.Type != TypePieceJointe || r.Acte != "" || r.Association == "" {
			t.Errorf("%s : %+v", r.NomFichier, r)
		}
	}
	// Une pièce dans le dossier d'un acte déjà rangé : proposée à cet acte.
	var demandes []ged.Demande
	for _, r := range l {
		demandes = append(demandes, ged.Demande{Chemin: r.Chemin, PieceJointe: true, Acte: r.Acte})
	}
	res, err := a.Importer(demandes)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		if r.Statut != ged.ResPJAttente {
			t.Errorf("%s : %+v", filepath.Base(r.Chemin), r)
		}
	}
	if p, _ := a.PiecesEnAttente(); len(p) != 3 {
		t.Errorf("%d pièce(s) en attente, attendu 3", len(p))
	}
}
