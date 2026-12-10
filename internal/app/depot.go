package app

import (
	"errors"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// EtatDepot décrit le dossier de dépôt des téléchargements de Dém'Act.
type EtatDepot struct {
	Dossier  string   `json:"dossier"`  // "" : aucun dossier de dépôt
	Fichiers []string `json:"fichiers"` // PDF et exports CSV en attente d'ajout
	Erreur   string   `json:"erreur"`   // dossier introuvable (supprimé, clé USB retirée…)
}

// GetDepot renvoie le dossier de dépôt et les fichiers qui y attendent.
func (a *App) GetDepot() (EtatDepot, error) {
	if a.ged == nil {
		return EtatDepot{Fichiers: []string{}}, errBase
	}
	e := EtatDepot{Dossier: a.ged.DossierDepot()}
	f, err := a.ged.FichiersDepot()
	e.Fichiers = f
	if err != nil {
		e.Erreur = err.Error()
	}
	return e, nil
}

// ChoisirDossierDepot ouvre la sélection d'un dossier (rien n'est enregistré).
func (a *App) ChoisirDossierDepot() (string, error) {
	return wruntime.OpenDirectoryDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:                "Dossier de dépôt des téléchargements de Dém'Act",
		CanCreateDirectories: true,
	})
}

// DefinirDossierDepot enregistre le dossier de dépôt ("" : plus de dossier de dépôt).
func (a *App) DefinirDossierDepot(chemin string) error {
	if a.ged == nil {
		return errBase
	}
	if a.decouverte != "" && chemin != "" {
		return errors.New("pas de dossier de dépôt en mode découverte : les actes sont fictifs")
	}
	return a.ged.DefinirDossierDepot(chemin)
}

// OuvrirDossierDepot ouvre le dossier de dépôt dans l'Explorateur.
func (a *App) OuvrirDossierDepot() error {
	if a.ged == nil {
		return errBase
	}
	d := a.ged.DossierDepot()
	if d == "" {
		return errors.New("aucun dossier de dépôt n'est choisi")
	}
	return montrerDansExplorateur(d, true)
}
