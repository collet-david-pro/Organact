package pdfgen

import (
	"bytes"
	"errors"
	"os"
	"strings"

	"github.com/phpdave11/gofpdf"
	qrcode "github.com/skip2/go-qrcode"
)

// Affiche décrit l'affiche qui renvoie, par un QR code, vers le dossier
// public des actes.
type Affiche struct {
	Etablissement string // nom de l'établissement
	Academie      string
	Lien          string // adresse du partage public
}

// QRCode renvoie l'image PNG (côté en pixels) du QR code d'une adresse.
func QRCode(lien string, cote int) ([]byte, error) {
	if strings.TrimSpace(lien) == "" {
		return nil, errors.New("aucun lien public")
	}
	return qrcode.Encode(lien, qrcode.Medium, cote)
}

// EcrireAffiche écrit l'affiche A4 dans dest. Le QR code est dessiné en
// vecteurs : il reste net à toutes les tailles d'impression.
func EcrireAffiche(a Affiche, dest string) error {
	if strings.TrimSpace(a.Lien) == "" {
		return errors.New("aucun lien public")
	}
	code, err := qrcode.New(a.Lien, qrcode.Medium)
	if err != nil {
		return err
	}
	code.DisableBorder = true
	modules := code.Bitmap()

	pdf := gofpdf.New("P", "mm", "A4", "")
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	const marge = 22.0
	pdf.SetMargins(marge, 22, marge)
	pdf.SetAutoPageBreak(false, 0)
	pdf.SetTitle("Actes de l'établissement en ligne", true)
	pdf.SetCreator("Organ'act", true)
	pdf.AddPage()
	largeur, hauteur := pdf.GetPageSize()
	utile := largeur - 2*marge

	// Bandeau.
	pdf.SetFillColor(79, 70, 229)
	pdf.Rect(0, 0, largeur, 8, "F")

	pdf.SetY(24)
	pdf.SetTextColor(102, 112, 133)
	pdf.SetFont("Helvetica", "B", 12)
	if a.Etablissement != "" {
		pdf.MultiCell(0, 6, tr(strings.ToUpper(a.Etablissement)), "", "C", false)
	}
	if a.Academie != "" {
		pdf.SetFont("Helvetica", "", 10)
		pdf.MultiCell(0, 5, tr(a.Academie), "", "C", false)
	}

	pdf.Ln(10)
	pdf.SetTextColor(20, 26, 38)
	pdf.SetFont("Helvetica", "B", 30)
	pdf.MultiCell(0, 13, tr("Actes administratifs"), "", "C", false)
	pdf.SetFont("Helvetica", "", 17)
	pdf.MultiCell(0, 9, tr("consultables en ligne"), "", "C", false)

	pdf.Ln(5)
	pdf.SetDrawColor(79, 70, 229)
	pdf.SetLineWidth(0.8)
	y := pdf.GetY()
	pdf.Line(largeur/2-20, y, largeur/2+20, y)
	pdf.Ln(7)

	pdf.SetFont("Helvetica", "", 12)
	pdf.SetTextColor(52, 64, 84)
	pdf.MultiCell(0, 6.5, tr("Délibérations du conseil d'administration et décisions du chef d'établissement : "+
		"les actes rendus publics se consultent et se téléchargent librement, en lecture seule."), "", "C", false)

	// QR code, centré, dans un cadre.
	cote := 100.0
	module := cote / float64(len(modules))
	x0 := (largeur - cote) / 2
	y0 := pdf.GetY() + 12
	pdf.SetDrawColor(220, 224, 232)
	pdf.SetLineWidth(0.4)
	pdf.RoundedRect(x0-8, y0-8, cote+16, cote+16, 4, "1234", "D")
	pdf.SetFillColor(20, 26, 38)
	for i, ligne := range modules {
		// Modules contigus d'une ligne réunis en un seul rectangle : moins
		// de tracés, aucun liseré blanc entre les modules à l'impression.
		for j := 0; j < len(ligne); {
			if !ligne[j] {
				j++
				continue
			}
			k := j
			for k < len(ligne) && ligne[k] {
				k++
			}
			pdf.Rect(x0+float64(j)*module, y0+float64(i)*module, float64(k-j)*module+0.05, module+0.08, "F")
			j = k
		}
	}

	pdf.SetY(y0 + cote + 16)
	pdf.SetTextColor(20, 26, 38)
	pdf.SetFont("Helvetica", "B", 14)
	pdf.MultiCell(0, 7, tr("Scannez le QR code avec l'appareil photo de votre téléphone"), "", "C", false)
	pdf.Ln(3)
	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(102, 112, 133)
	pdf.MultiCell(0, 5, tr("ou saisissez l'adresse :"), "", "C", false)
	pdf.SetFont("Courier", "", 10)
	pdf.SetTextColor(20, 26, 38)
	for _, l := range couperLien(a.Lien, 70) {
		pdf.CellFormat(utile, 5, tr(l), "", 1, "C", false, 0, "")
	}
	pdf.LinkString(x0, y0, cote, cote, a.Lien)

	pdf.SetY(hauteur - 18)
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetTextColor(152, 162, 179)
	pdf.MultiCell(0, 4.5, tr("Les actes sont mis en ligne dès qu'ils sont rendus publics."), "", "C", false)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return err
	}
	tmp := dest + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}

// couperLien découpe une adresse en lignes d'au plus n caractères, de
// préférence après une barre oblique.
func couperLien(lien string, n int) []string {
	var out []string
	for len(lien) > n {
		i := strings.LastIndex(lien[:n], "/")
		if i < n/2 {
			i = n - 1
		}
		out = append(out, lien[:i+1])
		lien = lien[i+1:]
	}
	return append(out, lien)
}
