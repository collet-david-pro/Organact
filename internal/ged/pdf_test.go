package ged

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/phpdave11/gofpdf"

	"organact/internal/store"
)

// vraiPDF écrit un PDF fictif d'une page dans le dossier source.
func (e *env) vraiPDF(nom string) string {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Helvetica", "", 12)
	pdf.Cell(40, 10, nom)
	p := filepath.Join(e.src, nom)
	if err := pdf.OutputFileAndClose(p); err != nil {
		e.t.Fatal(err)
	}
	return p
}

func TestDeriveEtCombine(t *testing.T) {
	e := newEnv(t)
	acte := e.vraiPDF("2025-2026_21_0999999Z.pdf")
	e.doc["2025-2026_21_0999999Z.pdf"] = acteDoc("21", "Passation de conventions, de contrats et de marchés", "Contrat de maintenance", 1)
	e.importer(acte)
	a, _ := store.ActeParRef(e.st.DB(), uai, "2025-2026", "21")
	res := e.g.AjouterPiecesJointes(a.ID, []string{e.vraiPDF("Contrat.pdf"), e.fichier("Notes.docx", nil)})
	if statuts(res) != "piece_jointe,piece_jointe" {
		t.Fatalf("%v", res)
	}
	docs, _ := store.DocumentsActe(e.st.DB(), a.ID)
	var acteDocID, contratID, wordID int64
	for _, d := range docs {
		switch {
		case d.Role == store.RoleActe:
			acteDocID = d.ID
		case strings.HasSuffix(d.Chemin, ".pdf"):
			contratID = d.ID
		default:
			wordID = d.ID
		}
	}

	// Copie signée du contrat : à côté de l'original, qui reste intact.
	signe, _ := os.ReadFile(e.vraiPDF("signé.pdf"))
	derID, err := e.g.EnregistrerDerive(contratID, signe, "signature de Camille Martin")
	if err != nil {
		t.Fatal(err)
	}
	der, _ := store.DocumentParID(e.st.DB(), derID)
	if der.Role != store.RoleDerive || !strings.HasSuffix(der.Chemin, "PJ 1 - Contrat - signé.pdf") || der.Libelle != "Contrat (signé)" {
		t.Errorf("copie signée = %+v", der)
	}
	if _, err := e.g.EnregistrerDerive(contratID, []byte("pas un pdf"), ""); err == nil {
		t.Error("un contenu non PDF doit être refusé")
	}

	// PDF combiné : acte + contrat signé, avec page de garde.
	id, err := e.g.Combiner(a.ID, []int64{acteDocID, derID}, true)
	if err != nil {
		t.Fatal(err)
	}
	comb, _ := store.DocumentParID(e.st.DB(), id)
	n, err := api.PageCountFile(context.Background(), filepath.Join(e.st.Root(), comb.Chemin))
	if err != nil || n != 3 {
		t.Errorf("PDF combiné : %d pages (%v), attendu 3", n, err)
	}
	// Une nouvelle génération remplace la précédente.
	id2, err := e.g.Combiner(a.ID, []int64{acteDocID}, false)
	if err != nil {
		t.Fatal(err)
	}
	comb2, _ := store.DocumentParID(e.st.DB(), id2)
	if n, _ := api.PageCountFile(context.Background(), filepath.Join(e.st.Root(), comb2.Chemin)); n != 1 {
		t.Errorf("nouveau PDF combiné : %d page(s), attendu 1", n)
	}
	docs, _ = store.DocumentsActe(e.st.DB(), a.ID)
	combines := 0
	for _, d := range docs {
		if d.Role == RoleCombine {
			combines++
		}
	}
	if combines != 1 {
		t.Errorf("%d PDF combiné(s), attendu 1", combines)
	}
	if _, err := e.g.Combiner(a.ID, []int64{wordID}, false); err == nil {
		t.Error("un document Word ne doit pas entrer dans le PDF combiné")
	}
}

func TestConversionWord(t *testing.T) {
	e := newEnv(t)
	chemin := e.vraiPDF("2025-2026_5_0999999Z.pdf")
	e.doc["2025-2026_5_0999999Z.pdf"] = acteDoc("5", "Budget initial", "", 2)
	e.importer(chemin)
	a, _ := store.ActeParRef(e.st.DB(), uai, "2025-2026", "5")
	if a == nil {
		t.Fatal("acte non importé")
	}

	// Sans convertisseur : avertissement.
	res := e.g.AjouterPiecesJointes(a.ID, []string{e.fichier("Annexe.docx", nil)})
	if !strings.Contains(res[0].Message, "convertissez-le en PDF") {
		t.Errorf("sans convertisseur : %v", res)
	}

	// Avec un convertisseur : le PDF est rangé à côté du document Word.
	pdf, _ := os.ReadFile(e.vraiPDF("converti.pdf"))
	e.g.SetConvertisseur(func(string) ([]byte, string, error) { return pdf, "Microsoft Word", nil })
	res = e.g.AjouterPiecesJointes(a.ID, []string{e.fichier("Convention.docx", nil)})
	if !strings.Contains(res[0].Message, "convertie en PDF avec Microsoft Word") {
		t.Fatalf("avec convertisseur : %v", res)
	}
	docs, _ := store.DocumentsActe(e.st.DB(), a.ID)
	var trouve bool
	for _, d := range docs {
		if d.Role == store.RoleDerive && strings.HasSuffix(d.Chemin, "PJ 2 - Convention.pdf") && d.Libelle == "Convention (PDF)" {
			trouve = true
		}
	}
	if !trouve {
		t.Errorf("PDF converti absent : %+v", docs)
	}
}

// TestCombinePublie : le PDF combiné rejoint le dossier public ; ses pièces
// jointes passent en publique ; décocher l'une d'elles le retire du dossier
// public jusqu'à la génération suivante.
func TestCombinePublie(t *testing.T) {
	e := newEnv(t)
	acte := e.vraiPDF("2025-2026_21_0999999Z.pdf")
	e.doc["2025-2026_21_0999999Z.pdf"] = acteDoc("21", "Passation de conventions, de contrats et de marchés", "Contrat de maintenance", 2)
	e.importer(acte)
	a, _ := store.ActeParRef(e.st.DB(), uai, "2025-2026", "21")
	e.g.AjouterPiecesJointes(a.ID, []string{e.vraiPDF("Contrat.pdf"), e.vraiPDF("Devis.pdf")})
	pj := e.pieces(a.ID)
	docs, _ := store.DocumentsActe(e.st.DB(), a.ID)
	var acteDocID int64
	for _, d := range docs {
		if d.Role == store.RoleActe {
			acteDocID = d.ID
		}
	}
	pub := t.TempDir()
	if _, err := e.g.DefinirDossierPublic(uai, pub); err != nil {
		t.Fatal(err)
	}
	dossier := dossierPublicActe(e.acte("21"), "")
	combine := filepath.Join(pub, filepath.FromSlash(dossier), "021 - Dossier complet.pdf")
	pj1 := filepath.Join(pub, filepath.FromSlash(dossier), "021 - PJ 1 - Contrat.pdf")

	// Génération : acte + contrat. Le contrat passe en publique, le devis non.
	if _, err := e.g.Combiner(a.ID, []int64{acteDocID, pj[1].ID}, false); err != nil {
		t.Fatal(err)
	}
	if d, _ := store.DocumentParID(e.st.DB(), pj[1].ID); !d.Publique {
		t.Error("la pièce du PDF combiné doit passer en publique")
	}
	if d, _ := store.DocumentParID(e.st.DB(), pj[2].ID); d.Publique {
		t.Error("une pièce hors du PDF combiné ne doit pas changer")
	}
	e.publier()
	if !e.existeAbs(combine) || !e.existeAbs(pj1) {
		t.Fatalf("PDF combiné et pièce attendus dans le dossier public : %v", contenuPublic(t, pub))
	}
	if p, _ := e.g.StatutPublication(a.ID); !p.Combine {
		t.Errorf("statut du PDF combiné : %+v", p)
	}

	// Régénération : remplacé, pas dupliqué.
	if _, err := e.g.Combiner(a.ID, []int64{acteDocID, pj[1].ID, pj[2].ID}, true); err != nil {
		t.Fatal(err)
	}
	if r := e.publier(); r.MisAJour < 1 {
		t.Errorf("le PDF combiné régénéré doit remplacer le précédent : %+v", r)
	}
	n := 0
	for _, f := range contenuPublic(t, pub) {
		if strings.Contains(f, "Dossier complet") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d PDF combiné(s) dans le dossier public, attendu 1", n)
	}

	// Une pièce décochée : le PDF combiné est retiré, avec la raison.
	if err := e.g.DefinirPiecePublique(a.ID, pj[2].ID, false); err != nil {
		t.Fatal(err)
	}
	e.publier()
	if e.existeAbs(combine) {
		t.Error("PDF combiné encore publié après le retrait d'une de ses pièces")
	}
	if p, _ := e.g.StatutPublication(a.ID); p.Combine || !strings.Contains(p.CombineRaison, "Devis") {
		t.Errorf("raison du retrait : %+v", p)
	}
}

func (e *env) existeAbs(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
