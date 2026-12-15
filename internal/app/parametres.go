package app

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"organact/internal/classement"
	"organact/internal/store"
)

// CategorieDetail est une catégorie avec son nombre d'actes.
type CategorieDetail struct {
	store.Categorie
	NbActes  int  `json:"nbActes"`
	Protegee bool `json:"protegee"` // « À ranger » : ni renommée ni supprimée
}

// GetCategoriesDetail renvoie les catégories et leur nombre d'actes.
func (a *App) GetCategoriesDetail() ([]CategorieDetail, error) {
	if a.st == nil {
		return nil, errBase
	}
	cats, err := store.Categories(a.st.DB())
	if err != nil {
		return nil, err
	}
	n, err := store.NombreActesParCategorie(a.st.DB())
	if err != nil {
		return nil, err
	}
	out := []CategorieDetail{}
	for _, c := range cats {
		out = append(out, CategorieDetail{Categorie: c, NbActes: n[c.ID], Protegee: c.Nom == classement.ARanger})
	}
	return out, nil
}

func (a *App) AjouterCategorie(nom string) error {
	if a.ged == nil {
		return errBase
	}
	return a.ged.AjouterCategorie(nom)
}

// RenommerCategorie renomme une catégorie ; les dossiers de ses actes suivent.
func (a *App) RenommerCategorie(id int64, nom string) error {
	defer a.aPublier()
	if a.ged == nil {
		return errBase
	}
	return a.ged.RenommerCategorie(id, nom)
}

// SupprimerCategorie supprime une catégorie ; ses actes vont dans vers.
func (a *App) SupprimerCategorie(id, vers int64) error {
	defer a.aPublier()
	if a.ged == nil {
		return errBase
	}
	return a.ged.SupprimerCategorie(id, vers)
}

func (a *App) OrdonnerCategories(ids []int64) error {
	if a.ged == nil {
		return errBase
	}
	return a.ged.OrdonnerCategories(ids)
}

// GetReglesClassement renvoie les règles de classement en vigueur.
func (a *App) GetReglesClassement() (classement.Config, error) {
	if a.ged == nil {
		return classement.Config{}, errBase
	}
	return a.ged.Classement(), nil
}

func (a *App) EnregistrerRegles(regles []classement.Regle) error {
	if a.ged == nil {
		return errBase
	}
	return a.ged.EnregistrerRegles(regles)
}

func (a *App) RetablirRegles() error {
	if a.ged == nil {
		return errBase
	}
	return a.ged.RetablirRegles()
}

// TesterClassement montre la catégorie que proposeraient les règles.
func (a *App) TesterClassement(objet, deliberation string) (classement.Resultat, error) {
	if a.ged == nil {
		return classement.Resultat{}, errBase
	}
	return a.ged.ProposerCategorie(objet, deliberation), nil
}

// GetEtablissements renvoie les établissements connus.
func (a *App) GetEtablissements() ([]store.Etablissement, error) {
	if a.st == nil {
		return nil, errBase
	}
	l, err := store.Etablissements(a.st.DB())
	if l == nil {
		l = []store.Etablissement{}
	}
	return l, err
}

// ModifierEtablissement enregistre un établissement.
func (a *App) ModifierEtablissement(e store.Etablissement) error {
	defer a.aPublier()
	if a.st == nil {
		return errBase
	}
	e.UAI = strings.ToUpper(strings.TrimSpace(e.UAI))
	return store.ModifierEtablissement(a.st.DB(), e)
}

// Sauvegarde est une copie automatique ou manuelle de la base.
type Sauvegarde struct {
	Nom    string `json:"nom"`
	Date   string `json:"date"` // AAAA-MM-JJ hh:mm
	Taille int64  `json:"taille"`
}

// ListeSauvegardes renvoie les sauvegardes de la base, de la plus récente à la plus ancienne.
func (a *App) ListeSauvegardes() ([]Sauvegarde, error) {
	dir := filepath.Join(a.baseDir, store.DataDir, store.BackupDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []Sauvegarde{}, nil
	}
	out := []Sauvegarde{}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || e.IsDir() || filepath.Ext(e.Name()) != ".db" {
			continue
		}
		out = append(out, Sauvegarde{Nom: e.Name(), Date: info.ModTime().Format("2006-01-02 15:04"), Taille: info.Size()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nom > out[j].Nom })
	return out, nil
}

// SauvegarderBase fait une copie immédiate de la base.
func (a *App) SauvegarderBase() (string, error) {
	if a.st == nil {
		return "", errBase
	}
	p, err := a.st.Backup()
	return filepath.Base(p), err
}

// OuvrirDossierStockage ouvre le dossier de stockage dans l'Explorateur.
func (a *App) OuvrirDossierStockage() error { return montrerDansExplorateur(a.baseDir, true) }

// OuvrirDossierSauvegardes ouvre le dossier des sauvegardes de la base.
func (a *App) OuvrirDossierSauvegardes() error {
	return montrerDansExplorateur(filepath.Join(a.baseDir, store.DataDir, store.BackupDir), true)
}

// GetCalculAffichage dit si la date d'affichage des actes déposés est
// calculée (séance, délais) ; sinon, elle est leur date d'import.
func (a *App) GetCalculAffichage() (bool, error) {
	if a.ged == nil {
		return false, errBase
	}
	return a.ged.CalculAffichage(), nil
}

// DefinirCalculAffichage active ou coupe le calcul de la date d'affichage.
func (a *App) DefinirCalculAffichage(actif bool) error {
	if a.ged == nil {
		return errBase
	}
	return a.ged.DefinirCalculAffichage(actif)
}
