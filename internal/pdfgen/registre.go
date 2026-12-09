package pdfgen

import (
	"bytes"
	"os"
	"strconv"
	"time"

	"github.com/phpdave11/gofpdf"
)

// Tableau décrit un registre à imprimer (A4 paysage).
type Tableau struct {
	Titre     string
	SousTitre string
	Colonnes  []string
	Largeurs  []float64 // mm, total ≈ 267 (A4 paysage, marges de 15 mm)
	Lignes    [][]string
}

// Registre écrit le tableau en PDF : en-tête répété à chaque page, lignes
// sur plusieurs lignes si besoin, pagination en pied de page.
func Registre(t Tableau, dest string) error {
	data, err := RegistrePDF(t)
	if err != nil {
		return err
	}
	tmp := dest + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}

// RegistrePDF renvoie le PDF du registre.
func RegistrePDF(t Tableau) ([]byte, error) {
	pdf := gofpdf.New("L", "mm", "A4", "")
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(false, 15)
	pdf.SetTitle(t.Titre, true)
	pdf.SetCreator("Organ'act", true)
	pdf.AliasNbPages("{nb}")
	pdf.SetFooterFunc(func() {
		pdf.SetY(-11)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(102, 112, 133)
		pdf.CellFormat(0, 5, tr("Organ'act · édité le "+time.Now().Format("02/01/2006")), "", 0, "L", false, 0, "")
		pdf.CellFormat(0, 5, tr("page "+strconv.Itoa(pdf.PageNo())+" sur {nb}"), "", 0, "R", false, 0, "")
	})

	const ligne = 4.6
	entete := func() {
		pdf.SetFont("Helvetica", "B", 8.5)
		pdf.SetFillColor(238, 240, 255)
		pdf.SetTextColor(20, 26, 38)
		for i, c := range t.Colonnes {
			pdf.CellFormat(t.Largeurs[i], 7, tr(c), "B", 0, "L", true, 0, "")
		}
		pdf.Ln(-1)
		pdf.SetFont("Helvetica", "", 8.5)
	}
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 15)
	pdf.SetTextColor(20, 26, 38)
	pdf.CellFormat(0, 8, tr(t.Titre), "", 1, "L", false, 0, "")
	if t.SousTitre != "" {
		pdf.SetFont("Helvetica", "", 10)
		pdf.SetTextColor(102, 112, 133)
		pdf.CellFormat(0, 6, tr(t.SousTitre), "", 1, "L", false, 0, "")
	}
	pdf.Ln(3)
	entete()

	_, hauteurPage := pdf.GetPageSize()
	for n, l := range t.Lignes {
		// Hauteur de la ligne : la cellule la plus longue.
		lignes := 1
		decoupes := make([][][]byte, len(l))
		for i, v := range l {
			decoupes[i] = pdf.SplitLines([]byte(tr(v)), t.Largeurs[i]-2)
			lignes = max(lignes, len(decoupes[i]))
		}
		h := float64(lignes)*ligne + 2
		if pdf.GetY()+h > hauteurPage-16 {
			pdf.AddPage()
			entete()
		}
		x, y := pdf.GetX(), pdf.GetY()
		if n%2 == 1 {
			pdf.SetFillColor(247, 248, 251)
			pdf.Rect(x, y, sum(t.Largeurs), h, "F")
		}
		pdf.SetTextColor(20, 26, 38)
		for i := range l {
			for k, morceau := range decoupes[i] {
				pdf.SetXY(x+1, y+1+float64(k)*ligne)
				pdf.CellFormat(t.Largeurs[i]-2, ligne, string(morceau), "", 0, "L", false, 0, "")
			}
			x += t.Largeurs[i]
		}
		pdf.SetDrawColor(227, 230, 238)
		pdf.Line(15, y+h, 15+sum(t.Largeurs), y+h)
		pdf.SetXY(15, y+h)
	}
	if len(t.Lignes) == 0 {
		pdf.Ln(4)
		pdf.CellFormat(0, 6, tr("Aucun acte."), "", 1, "L", false, 0, "")
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func sum(v []float64) float64 {
	t := 0.0
	for _, x := range v {
		t += x
	}
	return t
}
