// Package pdftext extrait le texte d'un PDF, ligne par ligne, dans l'ordre
// de lecture (de haut en bas, puis de gauche à droite).
//
// La bibliothèque sous-jacente renvoie des fragments de texte positionnés ;
// les regrouper par ordonnée reconstitue les lignes telles qu'elles
// apparaissent à l'écran, ce que l'ordre brut du flux PDF ne garantit pas
// (les PDF Dém'Act écrivent par exemple l'en-tête en dernier).
package pdftext

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"

	"github.com/ledongthuc/pdf"
)

// lineTolerance est l'écart vertical maximal, en points, entre deux
// fragments considérés comme appartenant à la même ligne.
const lineTolerance = 2.0

// Pages renvoie le texte de chaque page du fichier, sous forme de lignes.
func Pages(path string) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return PagesFromBytes(data)
}

// PagesFromBytes fait de même à partir du contenu d'un PDF en mémoire.
// Un PDF malformé ne fait jamais planter l'appelant : l'erreur est renvoyée.
func PagesFromBytes(data []byte) (pages [][]string, err error) {
	defer func() {
		if r := recover(); r != nil {
			pages, err = nil, fmt.Errorf("PDF illisible : %v", r)
		}
	}()
	data = fixHeader(data)
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("PDF illisible : %w", err)
	}
	for i := 1; i <= r.NumPage(); i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			pages = append(pages, nil)
			continue
		}
		pages = append(pages, buildLines(p.Content().Text))
	}
	return pages, nil
}

// Lines renvoie toutes les lignes du document, pages mises bout à bout.
func Lines(path string) ([]string, error) {
	pages, err := Pages(path)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range pages {
		out = append(out, p...)
	}
	return out, nil
}

// fixHeader tolère un en-tête suivi de texte sur la même ligne, comme celui
// des copieurs Sharp (« %PDF-1.4 Sharp Scanned ImagePDF »), que la
// bibliothèque refuse (elle exige une fin de ligne juste après la version).
// Sur une copie, le texte en trop devient une fin de ligne suivie d'espaces :
// la longueur ne change pas, donc les positions de la table de références
// restent justes. Le fichier sur disque n'est jamais modifié.
func fixHeader(data []byte) []byte {
	const prefix = "%PDF-1."
	if len(data) < len(prefix)+2 || string(data[:len(prefix)]) != prefix {
		return data
	}
	start := len(prefix) + 1 // après le chiffre de version
	end := start
	for end < len(data) && end < 1024 && data[end] != '\n' && data[end] != '\r' {
		end++
	}
	if end == start {
		return data
	}
	out := make([]byte, len(data))
	copy(out, data)
	out[start] = '\n'
	for i := start + 1; i < end; i++ {
		out[i] = ' '
	}
	return out
}

type line struct {
	y     float64
	items []pdf.Text
}

func buildLines(texts []pdf.Text) []string {
	var lines []*line
	for _, t := range texts {
		var cur *line
		for _, l := range lines {
			if math.Abs(l.y-t.Y) < lineTolerance {
				cur = l
				break
			}
		}
		if cur == nil {
			cur = &line{y: t.Y}
			lines = append(lines, cur)
		}
		cur.items = append(cur.items, t)
	}
	// Ordonnée PDF : l'origine est en bas de page.
	sort.SliceStable(lines, func(a, b int) bool { return lines[a].y > lines[b].y })

	out := make([]string, 0, len(lines))
	for _, l := range lines {
		sort.SliceStable(l.items, func(a, b int) bool { return l.items[a].X < l.items[b].X })
		var sb strings.Builder
		end := math.Inf(-1)
		for _, it := range l.items {
			// Un blanc visible entre deux fragments devient une espace.
			if it.X-end > it.FontSize*0.15 && sb.Len() > 0 {
				sb.WriteByte(' ')
			}
			sb.WriteString(it.S)
			end = it.X + it.W
		}
		if s := strings.TrimSpace(sb.String()); s != "" {
			out = append(out, s)
		}
	}
	return out
}
