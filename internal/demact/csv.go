package demact

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

// LigneExport est une ligne de l'export CSV de Dém'Act (menus « Recherche
// d'un acte », « Validés », « Classés sans suite »).
//
// L'export ne contient ni l'année scolaire, ni l'UAI : il ne permet pas de
// créer une fiche d'acte, seulement de mettre à jour le statut d'actes déjà
// connus et de repérer ceux qui manquent.
type LigneExport struct {
	NumeroSeance int // 0 si l'acte n'est pas lié à une séance
	Numero       string
	Date         time.Time
	Objet        string
	Categorie    Categorie
	Etat         string // « Validé », « Exécutoire sans délai ou délai écoulé »…
}

// colonnes attendues, sous leur forme normalisée (voir normKey).
var csvColumns = []string{"n°seance", "n°enregistrement", "date", "objet de l'acte", "type", "etat"}

// ErrNotExport signale un fichier CSV qui n'a pas la forme d'un export Dém'Act.
var ErrNotExport = errors.New("ce fichier n'est pas un export CSV de Dém'Act")

// ParseExport lit un export CSV de Dém'Act (UTF-8, avec ou sans BOM).
func ParseExport(r io.Reader) ([]LigneExport, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	data = bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF"))
	cr := csv.NewReader(bytes.NewReader(data))
	cr.Comma = detectComma(data)
	cr.FieldsPerRecord = -1

	header, err := cr.Read()
	if err != nil {
		return nil, ErrNotExport
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[strings.ReplaceAll(normKey(h), " ", "")] = i
	}
	for _, c := range csvColumns {
		if _, ok := idx[strings.ReplaceAll(c, " ", "")]; !ok {
			return nil, fmt.Errorf("%w (colonne « %s » absente)", ErrNotExport, c)
		}
	}
	col := func(rec []string, name string) string {
		i := idx[strings.ReplaceAll(name, " ", "")]
		if i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}

	var out []LigneExport
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return out, fmt.Errorf("export CSV, ligne %d : %w", len(out)+2, err)
		}
		if len(rec) == 1 && strings.TrimSpace(rec[0]) == "" {
			continue
		}
		out = append(out, LigneExport{
			NumeroSeance: atoi(col(rec, "n°seance")),
			Numero:       col(rec, "n°enregistrement"),
			Date:         parseDate(col(rec, "date")),
			Objet:        col(rec, "objet de l'acte"),
			Categorie:    Categorie(strings.ToUpper(col(rec, "type"))),
			Etat:         col(rec, "etat"),
		})
	}
	return out, nil
}

// detectComma choisit le séparateur d'après la première ligne : Dém'Act
// utilise la virgule, mais un passage par Excel peut la changer en
// point-virgule.
func detectComma(data []byte) rune {
	first, _, _ := bytes.Cut(data, []byte("\n"))
	if bytes.Count(first, []byte(";")) > bytes.Count(first, []byte(",")) {
		return ';'
	}
	return ','
}
