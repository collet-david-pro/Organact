package app

import (
	"path/filepath"

	"organact/internal/ged"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Pièces jointes reçues à part (scans, photos, PDF) : chaque fichier est
// rangé parmi les pièces jointes en attente (son texte est lu, ou reconnu en
// arrière-plan pour une image ou un scan), puis rapproché des actes qui lui
// ressemblent ; l'utilisateur confirme l'acte.

// ChoisirPiecesRecues ouvre la sélection des fichiers à rattacher.
func (a *App) ChoisirPiecesRecues() ([]string, error) {
	return wruntime.OpenMultipleFilesDialog(a.ctx, wruntime.OpenDialogOptions{Title: "Pièces jointes à rattacher"})
}

// MettrePiecesEnAttente range les fichiers donnés (les dossiers sont
// parcourus) parmi les pièces jointes en attente. Les actes importés du même
// dossier servent d'indice au rapprochement.
func (a *App) MettrePiecesEnAttente(chemins []string) ([]ged.Resultat, error) {
	defer a.aReconnaitre()
	if a.ged == nil {
		return nil, errBase
	}
	out := []ged.Resultat{}
	for _, c := range expandFichiers(chemins, false) {
		out = append(out, a.ged.MettreEnAttente(c, a.ged.ActesDuDossier(filepath.Dir(c))))
	}
	return out, nil
}

// PiecesEnAttente renvoie les pièces jointes en attente, avec les actes qui
// leur ressemblent.
func (a *App) PiecesEnAttente() ([]ged.PieceEnAttente, error) {
	if a.ged == nil {
		return nil, errBase
	}
	return a.ged.PiecesEnAttente()
}

// RattacherPieceEnAttente range une pièce en attente avec l'acte choisi.
func (a *App) RattacherPieceEnAttente(documentID, acteID int64) (ged.Resultat, error) {
	defer a.aPublier()
	if a.ged == nil {
		return ged.Resultat{}, errBase
	}
	return a.ged.RattacherPieceEnAttente(documentID, acteID), nil
}

// SupprimerPieceEnAttente retire une pièce en attente d'Organ'act.
func (a *App) SupprimerPieceEnAttente(documentID int64) error {
	if a.ged == nil {
		return errBase
	}
	return a.ged.SupprimerPieceEnAttente(documentID)
}

// ActesACompleter renvoie tous les actes auxquels il manque des pièces jointes.
func (a *App) ActesACompleter() ([]ged.ActeACompleter, error) {
	if a.ged == nil {
		return nil, errBase
	}
	return a.ged.ActesACompleter()
}

// DefinirPJIndisponible signale que les pièces jointes manquantes d'un acte
// ne seront pas fournies (ou de nouveau attendues).
func (a *App) DefinirPJIndisponible(acteID int64, indisponible bool) error {
	if a.ged == nil {
		return errBase
	}
	return a.ged.DefinirPJIndisponible(acteID, indisponible)
}

// ArchiverActe archive un acte remplacé ou qui n'est plus en vigueur, ou le
// remet en vigueur. Le dossier public est mis à jour.
func (a *App) ArchiverActe(acteID int64, archiver bool, motif string) error {
	defer a.aPublier()
	if a.ged == nil {
		return errBase
	}
	return a.ged.ArchiverActe(acteID, archiver, motif)
}

// ArchiverActes archive (ou remet en vigueur) une sélection d'actes, avec le
// même motif.
func (a *App) ArchiverActes(ids []int64, archiver bool, motif string) error {
	defer a.aPublier()
	if a.ged == nil {
		return errBase
	}
	return a.ged.ArchiverActes(ids, archiver, motif)
}
