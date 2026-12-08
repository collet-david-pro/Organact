package ged

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"

	"organact/internal/store"
)

func TestPDFSeanceDossierEtRegistre(t *testing.T) {
	e := newEnv(t)
	for _, n := range []string{"21", "22"} {
		nom := "2025-2026_" + n + "_0999999Z.pdf"
		p := e.vraiPDF(nom)
		e.doc[nom] = acteDoc(n, "Passation de conventions, de contrats et de marchés", "Contrat n° "+n, 1)
		e.importer(p)
	}
	a21, a22 := e.acte("21"), e.acte("22")
	e.g.AjouterPiecesJointes(a21.ID, []string{e.vraiPDF("Contrat 21.pdf")})
	e.g.AjouterPiecesJointes(a22.ID, []string{e.vraiPDF("Contrat 22.pdf")})
	if err := e.g.JoindrePV(a21.SeanceID, e.vraiPDF("PV.pdf")); err != nil {
		t.Fatal(err)
	}

	// Séance : garde + (acte + PJ) × 2 + PV = 6 pages.
	p, err := e.g.PDFSeance(a21.SeanceID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p, "Exports") || !strings.HasSuffix(p, "2025-2026 - CA - séance 4.pdf") {
		t.Errorf("chemin : %s", p)
	}
	if n, err := api.PageCountFile(context.Background(), p); err != nil || n != 6 {
		t.Errorf("PDF de séance : %d pages (%v), attendu 6", n, err)
	}

	// Dossier thématique avec un seul des deux actes.
	id, err := store.CreerDossier(e.st.DB(), "Photocopieurs", "Contrats de reprographie")
	if err != nil {
		t.Fatal(err)
	}
	_ = store.AjouterActeDossier(e.st.DB(), id, a22.ID)
	p, err = e.g.PDFDossier(id)
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := api.PageCountFile(context.Background(), p); n != 3 {
		t.Errorf("PDF de dossier : %d pages, attendu 3", n)
	}
	if _, err := store.CreerDossier(e.st.DB(), "Photocopieurs", ""); err != store.ErrDossierExiste {
		t.Errorf("doublon de dossier : %v", err)
	}

	// Registre.
	csvPath, pdfPath, err := e.g.Registre(store.FiltreActes{Annee: "2025-2026"}, "Registre des actes 2025-2026")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(csvPath)
	texte := string(data)
	if !strings.HasPrefix(texte, "\xEF\xBB\xBFAnnée;N°;") || !strings.Contains(texte, "2025-2026;21;CA;TR;") || strings.Count(texte, "\r\n") != 3 {
		t.Errorf("CSV :\n%s", texte)
	}
	if n, err := api.PageCountFile(context.Background(), pdfPath); err != nil || n != 1 {
		t.Errorf("registre PDF : %d page(s) (%v)", n, err)
	}
}
