package ged

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"organact/internal/store"
)

// Dossier de dépôt : un dossier de l'ordinateur où l'on enregistre les
// téléchargements de Dém'Act. Organ'act y repère les PDF et l'export CSV, les
// propose à l'ajout, puis déplace ceux qu'il a rangés dans le sous-dossier
// « Importés ». Il est choisi par poste et par dossier des données (paramètre
// de la base), en dehors du dossier d'Organ'act et des dossiers publics.

const cleDepot = "dossier_depot"

// SousDossierImportes reçoit les fichiers du dépôt une fois rangés.
const SousDossierImportes = "Importés"

// DossierDepot renvoie le dossier de dépôt ("" : aucun).
func (g *GED) DossierDepot() string {
	v, _ := store.Parametre(g.st.DB(), cleDepot, "")
	return v
}

// DefinirDossierDepot enregistre le dossier de dépôt (vide : plus de dossier
// de dépôt). Il doit exister, être en dehors du dossier d'Organ'act et ne
// chevaucher aucun dossier public.
func (g *GED) DefinirDossierDepot(dossier string) error {
	dossier = strings.TrimSpace(dossier)
	if dossier != "" {
		abs, err := filepath.Abs(dossier)
		if err != nil {
			return err
		}
		dossier = abs
		if info, err := os.Stat(dossier); err != nil || !info.IsDir() {
			return fmt.Errorf("dossier introuvable : %s", dossier)
		}
		if contient(g.root, dossier) || contient(dossier, g.root) {
			return errors.New("le dossier de dépôt doit être en dehors du dossier d'Organ'act (et ne pas le contenir)")
		}
		etabs, err := store.Etablissements(g.st.DB())
		if err != nil {
			return err
		}
		for _, e := range etabs {
			if e.DossierPublic != "" && (contient(e.DossierPublic, dossier) || contient(dossier, e.DossierPublic)) {
				return fmt.Errorf("ce dossier est lié au dossier public de %s : choisissez un autre dossier", e.Nom)
			}
		}
	}
	return g.st.Tx(func(q store.Q) error {
		if err := store.SetParametre(q, cleDepot, dossier); err != nil {
			return err
		}
		detail := "dossier de dépôt : " + dossier
		if dossier == "" {
			detail = "dossier de dépôt retiré"
		}
		return store.Journaliser(q, "parametres", 0, detail)
	})
}

// chevaucheDepot dit si dossier est le dossier de dépôt, s'y trouve ou le contient.
func (g *GED) chevaucheDepot(dossier string) bool {
	d := g.DossierDepot()
	return d != "" && (contient(d, dossier) || contient(dossier, d))
}

// FichiersDepot renvoie les PDF et exports CSV posés dans le dossier de dépôt
// (sans ses sous-dossiers, donc sans « Importés »), par nom.
func (g *GED) FichiersDepot() ([]string, error) {
	d := g.DossierDepot()
	if d == "" {
		return []string{}, nil
	}
	entries, err := os.ReadDir(d)
	if err != nil {
		return []string{}, fmt.Errorf("dossier de dépôt introuvable : %s", d)
	}
	out := []string{}
	for _, e := range entries {
		nom := e.Name()
		ext := strings.ToLower(filepath.Ext(nom))
		if e.IsDir() || strings.HasPrefix(nom, ".") || strings.HasPrefix(nom, "~$") || (ext != ".pdf" && ext != ".csv") {
			continue
		}
		out = append(out, filepath.Join(d, nom))
	}
	sort.Strings(out)
	return out, nil
}

// DansDepot dit si le fichier est posé directement dans le dossier de dépôt.
func (g *GED) DansDepot(chemin string) bool {
	d := g.DossierDepot()
	if d == "" {
		return false
	}
	rel, err := filepath.Rel(filepath.Clean(d), filepath.Dir(filepath.Clean(chemin)))
	return err == nil && rel == "."
}

// ArchiverDepot déplace dans « Importés » les fichiers du dossier de dépôt
// déjà pris en charge (rangés, rattachés, en attente de leur acte ou déjà
// présents). Les autres restent en place. Renvoie le nombre de fichiers
// déplacés.
func (g *GED) ArchiverDepot(res []Resultat) int {
	var chemins []string
	for _, r := range res {
		switch r.Statut {
		case ResAjoute, ResRattache, ResEnAttente, ResDejaPresent, ResPJ, ResPJAttente:
			chemins = append(chemins, r.Chemin)
		}
	}
	return g.ArchiverFichiersDepot(chemins)
}

// ArchiverFichiersDepot déplace dans « Importés » ceux des fichiers donnés
// qui sont posés dans le dossier de dépôt. Un fichier du même nom déjà
// archivé n'est pas écrasé : le nouveau reçoit un suffixe « (2) », « (3) »…
func (g *GED) ArchiverFichiersDepot(chemins []string) int {
	n := 0
	for _, c := range chemins {
		if !g.DansDepot(c) {
			continue
		}
		dest := filepath.Join(filepath.Dir(c), SousDossierImportes)
		if err := os.MkdirAll(dest, 0o755); err != nil {
			return n
		}
		if err := os.Rename(c, nomLibre(filepath.Join(dest, filepath.Base(c)))); err == nil {
			n++
		}
	}
	return n
}

// nomLibre renvoie p, ou p suffixé de « (2) », « (3) »… s'il existe déjà.
func nomLibre(p string) string {
	if _, err := os.Stat(p); err != nil {
		return p
	}
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for i := 2; ; i++ {
		q := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(q); err != nil {
			return q
		}
	}
}

// VerifierEmplacement dit si le dossier des données peut être déplacé dans
// dir : il ne doit chevaucher ni le dossier de dépôt ni un dossier public.
func (g *GED) VerifierEmplacement(dir string) error {
	if g.chevaucheDepot(dir) {
		return errors.New("ce dossier est lié au dossier de dépôt des téléchargements : choisissez un autre dossier")
	}
	etabs, err := store.Etablissements(g.st.DB())
	if err != nil {
		return err
	}
	for _, e := range etabs {
		if e.DossierPublic != "" && (contient(e.DossierPublic, dir) || contient(dir, e.DossierPublic)) {
			return fmt.Errorf("ce dossier est lié au dossier public de %s : choisissez un autre dossier", e.Nom)
		}
	}
	return nil
}
