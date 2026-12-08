package pdfgen

import (
	"bytes"
	"strconv"

	"github.com/phpdave11/gofpdf"
)

// pageDeGarde dessine la page de garde d'un PDF combiné (A4, polices
// standard du PDF : rien à embarquer). Les accents sont convertis en
// Windows-1252, que les polices standard savent afficher.
func pageDeGarde(g PageGarde) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetMargins(22, 25, 22)
	pdf.SetAutoPageBreak(true, 20)
	pdf.SetTitle(g.Titre, true)
	pdf.SetCreator("Organ'act", true)
	pdf.AddPage()

	if g.Etablissement != "" {
		pdf.SetFont("Helvetica", "", 10)
		pdf.SetTextColor(102, 112, 133)
		pdf.CellFormat(0, 6, tr(g.Etablissement), "", 1, "L", false, 0, "")
		pdf.Ln(14)
	} else {
		pdf.Ln(20)
	}

	pdf.SetTextColor(20, 26, 38)
	pdf.SetFont("Helvetica", "B", 22)
	pdf.MultiCell(0, 10, tr(g.Titre), "", "L", false)
	if g.SousTitre != "" {
		pdf.Ln(2)
		pdf.SetFont("Helvetica", "", 14)
		pdf.MultiCell(0, 7, tr(g.SousTitre), "", "L", false)
	}

	pdf.Ln(6)
	pdf.SetDrawColor(79, 70, 229)
	pdf.SetLineWidth(0.6)
	x, y := pdf.GetXY()
	pdf.Line(x, y, x+40, y)
	pdf.Ln(8)

	pdf.SetFont("Helvetica", "", 11)
	pdf.SetTextColor(20, 26, 38)
	for _, l := range g.Lignes {
		pdf.MultiCell(0, 6, tr(l), "", "L", false)
	}

	if len(g.Sommaire) > 0 {
		pdf.Ln(10)
		pdf.SetFont("Helvetica", "B", 12)
		pdf.CellFormat(0, 7, tr("Documents réunis"), "", 1, "L", false, 0, "")
		pdf.Ln(1)
		pdf.SetFont("Helvetica", "", 11)
		for i, s := range g.Sommaire {
			pdf.MultiCell(0, 6, tr(strconv.Itoa(i+1)+". "+s), "", "L", false)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
