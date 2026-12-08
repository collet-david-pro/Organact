// Package pdfgen produit des PDF à partir des documents rangés : PDF combiné
// d'un acte et de ses pièces (avec page de garde et signets).
//
// Le travail sur les PDF existants est confié à pdfcpu (Apache 2.0), la page
// de garde à gofpdf (MIT). pdfcpu est configuré pour ne rien écrire hors du
// dossier du logiciel et ne jamais accéder au réseau.
package pdfgen

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func init() {
	// Pas de fichier config.yml dans le profil Windows (postes restreints).
	api.DisableConfigDir()
}

func config() *model.Configuration {
	conf := model.NewDefaultConfiguration()
	conf.Offline = true
	conf.ValidationMode = model.ValidationRelaxed
	conf.CreateBookmarks = false
	return conf
}

// Source est un document à intégrer au PDF combiné.
type Source struct {
	Chemin string // fichier PDF, JPEG ou PNG
	Titre  string // titre du signet
	// Groupe regroupe les signets (PDF de plusieurs actes : un signet par
	// acte, ses documents en dessous). Vide : signet au premier niveau.
	Groupe string
}

// PageGarde décrit la page de garde facultative.
type PageGarde struct {
	Titre         string   // « Acte n° 39 · 2025-2026 »
	SousTitre     string   // objet de l'acte
	Lignes        []string // informations (émetteur, séance, catégorie…)
	Sommaire      []string // titres des documents, dans l'ordre
	Etablissement string
}

// ErrFormat signale un fichier qui ne peut pas entrer dans un PDF généré.
var ErrFormat = errors.New("format non pris en charge (PDF, JPEG ou PNG uniquement)")

// Integrable indique si un fichier peut entrer dans un PDF combiné.
func Integrable(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".pdf", ".jpg", ".jpeg", ".png":
		return true
	}
	return false
}

// Combiner écrit dans dest un PDF réunissant la page de garde (si garde
// n'est pas nil) puis les sources, dans l'ordre, avec un signet par source.
// Le fichier est d'abord écrit à côté puis renommé : jamais de PDF à moitié
// écrit. Les sources ne sont pas modifiées.
func Combiner(sources []Source, garde *PageGarde, dest string) error {
	if len(sources) == 0 {
		return errors.New("aucun document à combiner")
	}
	ctx := context.Background()
	conf := config()

	var parts [][]byte
	var titres, groupes []string
	if garde != nil {
		b, err := pageDeGarde(*garde)
		if err != nil {
			return fmt.Errorf("page de garde : %w", err)
		}
		parts = append(parts, b)
		titres = append(titres, "Page de garde")
		groupes = append(groupes, "")
	}
	for _, s := range sources {
		b, err := enPDF(ctx, s.Chemin, conf)
		if err != nil {
			return fmt.Errorf("%s : %w", filepath.Base(s.Chemin), err)
		}
		parts = append(parts, b)
		titres = append(titres, s.Titre)
		groupes = append(groupes, s.Groupe)
	}

	// Fusion sans l'étape de validation de pdfcpu : elle refuse les actes
	// Dém'Act (espace colorimétrique « DefaultRGB »), que tous les lecteurs
	// affichent pourtant sans difficulté. Les documents sont lus, leurs
	// tables fusionnées, et les signets ajoutés directement.
	var dst *model.Context
	var bms []pdfcpu.Bookmark
	page := 1
	for i, b := range parts {
		c, err := api.ReadContext(ctx, bytes.NewReader(b), conf)
		if err != nil {
			return fmt.Errorf("%s : PDF illisible (%w)", titres[i], err)
		}
		if err := c.EnsurePageCount(); err != nil {
			return fmt.Errorf("%s : PDF illisible (%w)", titres[i], err)
		}
		bm := pdfcpu.Bookmark{Title: titres[i], PageFrom: page}
		switch {
		case groupes[i] == "":
			bms = append(bms, bm)
		case len(bms) > 0 && bms[len(bms)-1].Title == groupes[i]:
			bms[len(bms)-1].Kids = append(bms[len(bms)-1].Kids, bm)
		default:
			bms = append(bms, pdfcpu.Bookmark{Title: groupes[i], PageFrom: page, Kids: []pdfcpu.Bookmark{bm}})
		}
		page += c.PageCount
		if dst == nil {
			dst = c
			continue
		}
		if err := pdfcpu.MergeXRefTables(ctx, titres[i], c, dst, false, false); err != nil {
			return fmt.Errorf("%s : fusion impossible (%w)", titres[i], err)
		}
	}
	dst.EnsureVersionForWriting()
	// Les signets sont un confort : sans eux, le PDF reste utilisable.
	_ = pdfcpu.AddBookmarks(ctx, dst, bms, true)
	var out bytes.Buffer
	if err := api.WriteContext(ctx, dst, &out); err != nil {
		return fmt.Errorf("écriture du PDF combiné : %w", err)
	}

	tmp := dest + ".tmp"
	if err := os.WriteFile(tmp, out.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}

// enPDF renvoie le contenu PDF d'une source : le fichier tel quel pour un
// PDF, une page A4 pour une image.
func enPDF(ctx context.Context, path string, conf *model.Configuration) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".pdf":
		return data, nil
	case ".jpg", ".jpeg", ".png":
		imp := pdfcpu.DefaultImportConfig()
		imp.Pos = types.Center
		imp.Scale = 0.94
		var out bytes.Buffer
		if err := api.ImportImages(ctx, nil, &out, []io.Reader{bytes.NewReader(data)}, imp, conf); err != nil {
			return nil, err
		}
		return out.Bytes(), nil
	}
	return nil, ErrFormat
}
