package pdfgen

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/phpdave11/gofpdf"
)

// pdfFictif écrit un PDF de n pages.
func pdfFictif(t *testing.T, dir, nom string, n int) string {
	t.Helper()
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetFont("Helvetica", "", 12)
	for i := range n {
		pdf.AddPage()
		pdf.Cell(40, 10, nom+" page "+string(rune('1'+i)))
	}
	p := filepath.Join(dir, nom)
	if err := pdf.OutputFileAndClose(p); err != nil {
		t.Fatal(err)
	}
	return p
}

func pngFictif(t *testing.T, dir string) string {
	img := image.NewNRGBA(image.Rect(0, 0, 200, 100))
	for x := range 200 {
		img.Set(x, 50, color.Black)
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	p := filepath.Join(dir, "scan.png")
	_ = os.WriteFile(p, b.Bytes(), 0o644)
	return p
}

func TestCombiner(t *testing.T) {
	dir := t.TempDir()
	acte := pdfFictif(t, dir, "acte.pdf", 1)
	pj := pdfFictif(t, dir, "convention.pdf", 3)
	img := pngFictif(t, dir)
	dest := filepath.Join(dir, "combine.pdf")

	garde := &PageGarde{Titre: "Acte n° 39 · 2025-2026", SousTitre: "Décision budgétaire modificative",
		Lignes: []string{"Conseil d'administration, séance n° 4 du 09/04/2026"}, Sommaire: []string{"Acte", "Convention", "Scan"},
		Etablissement: "COLLÈGE DES TESTS"}
	err := Combiner([]Source{{Chemin: acte, Titre: "Acte"}, {Chemin: pj, Titre: "Convention"}, {Chemin: img, Titre: "Scan"}}, garde, dest)
	if err != nil {
		t.Fatal(err)
	}
	n, err := api.PageCountFile(context.Background(), dest)
	if err != nil || n != 1+1+3+1 {
		t.Fatalf("pages = %d (%v), attendu 6", n, err)
	}
	if _, err := os.Stat(dest + ".tmp"); !os.IsNotExist(err) {
		t.Error("fichier temporaire laissé")
	}

	if err := Combiner([]Source{{Chemin: filepath.Join(dir, "note.docx"), Titre: "Word"}}, nil, dest); err == nil {
		t.Error("un document Word doit être refusé")
	}
	if Integrable("a.docx") || !Integrable("B.JPG") {
		t.Error("Integrable")
	}
}

// TestCorpusCombiner combine, pour chaque dossier d'acte du corpus réel
// (donnees_test/, jamais publié), l'acte et ses pièces jointes intégrables.
func TestCorpusCombiner(t *testing.T) {
	root := os.Getenv("ORGANACT_CORPUS")
	if root == "" {
		root = filepath.Join("..", "..", "donnees_test")
	}
	root = filepath.Join(root, "Actes")
	if _, err := os.Stat(root); err != nil {
		t.Skip("pas de corpus de documents réels")
	}
	out := t.TempDir()
	var ok, ko int
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || p == root {
			return nil
		}
		entries, _ := os.ReadDir(p)
		var src []Source
		for _, e := range entries {
			if !e.IsDir() && Integrable(e.Name()) {
				src = append(src, Source{Chemin: filepath.Join(p, e.Name()), Titre: e.Name()})
			}
		}
		if len(src) < 2 || !strings.Contains(d.Name(), "_") {
			return nil
		}
		if err := Combiner(src, &PageGarde{Titre: d.Name()}, filepath.Join(out, "x.pdf")); err != nil {
			ko++
			rel, _ := filepath.Rel(root, p)
			t.Logf("échec : %s : %v", rel, err)
		} else {
			ok++
		}
		return nil
	})
	t.Logf("dossiers combinés : %d réussis, %d en échec", ok, ko)
}
