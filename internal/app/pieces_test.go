package app

import (
	"context"
	"image"
	"image/color"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"organact/internal/ged"
	"organact/internal/store"

	"github.com/hhrutter/tiff"
	"github.com/phpdave11/gofpdf"
)

func TestPiecesRecues(t *testing.T) {
	dir := t.TempDir()
	if err := ged.CreerDecouverte(dir); err != nil {
		t.Fatal(err)
	}
	a := New(dir)
	if err := a.ouvrir(); err != nil {
		t.Fatal(err)
	}
	defer a.Shutdown(context.Background())

	// Un PDF avec du texte, une image TIFF (scan, à lire par l'interface).
	recus := t.TempDir()
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Helvetica", "", 12)
	pdf.MultiCell(0, 6, "Convention d'utilisation du gymnase municipal entre la commune et le college, pour les cours d'EPS.", "", "L", false)
	cheminPDF := filepath.Join(recus, "scan convention.pdf")
	if err := pdf.OutputFileAndClose(cheminPDF); err != nil {
		t.Fatal(err)
	}
	img := image.NewGray(image.Rect(0, 0, 8, 8))
	img.Set(1, 1, color.White)
	cheminTIFF := filepath.Join(recus, "IMG_0001.tif")
	f, _ := os.Create(cheminTIFF)
	if err := tiff.Encode(f, img, nil); err != nil {
		t.Fatal(err)
	}
	f.Close()

	l, err := a.AnalyserPiecesRecues([]string{cheminPDF, cheminTIFF, recus})
	if err != nil || len(l) != 2 {
		t.Fatalf("analyse : %+v, %v", l, err)
	}
	conv, image := l[0], l[1]
	if conv.ALire || len(conv.Propositions) == 0 || conv.Propositions[0].Numero != "12" {
		t.Errorf("PDF avec texte : %+v", conv)
	}
	if !image.ALire || image.Texte != "" {
		t.Errorf("image : %+v", image)
	}

	// L'interface lit les fichiers par leur jeton ; le TIFF est converti en PNG.
	h := Middleware(a)(http.NotFoundHandler())
	for path, attendu := range map[string]int{
		"/organact-fichiers/recu/" + conv.Jeton:             200,
		"/organact-fichiers/recu/" + image.Jeton + "?png=1": 200,
		"/organact-fichiers/recu/inconnu":                   404,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != attendu {
			t.Errorf("%s : %d, attendu %d", path, rec.Code, attendu)
		}
		if attendu == 200 && path != "/organact-fichiers/recu/"+conv.Jeton && rec.Header().Get("Content-Type") != "image/png" {
			t.Errorf("TIFF non converti : %s", rec.Header().Get("Content-Type"))
		}
	}

	// Texte reconnu par l'interface : propositions, puis rattachement.
	props, err := a.ProposerActesPiece("Devis du transport pour le séjour linguistique à Edimbourg", image.Nom)
	if err != nil || len(props) == 0 || props[0].Numero != "15" {
		t.Fatalf("propositions après lecture : %+v, %v", props, err)
	}
	texte := "Devis du transport pour le séjour linguistique à Edimbourg, autocar et traversée"
	res, err := a.RattacherPiece(image.Jeton, props[0].ID, texte)
	if err != nil || res.Statut != ged.ResPJ {
		t.Fatalf("rattachement : %+v, %v", res, err)
	}
	if _, err := a.RattacherPiece(image.Jeton, props[0].ID, ""); err == nil {
		t.Error("un jeton déjà utilisé doit être refusé")
	}
	if l, _ := a.ActesACompleter(); len(l) != 1 || l[0].Numero != "12" {
		t.Errorf("acte 15 encore à compléter : %+v", l)
	}
	// Le texte reconnu rejoint la recherche.
	if l, _ := a.ListeActes(store.FiltreActes{Texte: "autocar"}); len(l) != 1 || l[0].Numero != "15" {
		t.Errorf("recherche du texte reconnu : %+v", l)
	}
}
