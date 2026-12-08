package app

import (
	"encoding/json"
	"errors"
	"path/filepath"

	"organact/internal/ged"
	"organact/internal/store"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Importer range les fichiers choisis dans l'écran d'ajout en masse.
func (a *App) Importer(demandes []ged.Demande) ([]ged.Resultat, error) {
	if a.ged == nil {
		return nil, errBase
	}
	return a.ged.Importer(demandes), nil
}

// ListeActes renvoie les actes selon le filtre.
func (a *App) ListeActes(f store.FiltreActes) ([]store.ActeResume, error) {
	if a.st == nil {
		return nil, errBase
	}
	return store.ListeActes(a.st.DB(), f)
}

// Fiche est le détail d'un acte.
type Fiche struct {
	Acte          store.Acte      `json:"acte"`
	Categorie     string          `json:"categorie"`
	Seance        *store.Seance   `json:"seance"`
	Etablissement string          `json:"etablissement"`
	Details       map[string]any  `json:"details"`
	Documents     []DocumentFiche `json:"documents"`
	PJPresentes   int             `json:"pjPresentes"`
}

// DocumentFiche est un document de la fiche, avec ses détails décodés
// (décision et observations d'un bordereau…).
type DocumentFiche struct {
	store.Document
	Nom   string         `json:"nom"`
	Infos map[string]any `json:"infos"`
}

// FicheActe renvoie le détail d'un acte et de ses documents.
func (a *App) FicheActe(id int64) (*Fiche, error) {
	if a.st == nil {
		return nil, errBase
	}
	q := a.st.DB()
	acte, err := store.ActeParID(q, id)
	if err != nil {
		return nil, err
	}
	if acte == nil {
		return nil, errors.New("acte introuvable")
	}
	f := &Fiche{Acte: *acte, Documents: []DocumentFiche{}}
	_ = json.Unmarshal([]byte(acte.Details), &f.Details)
	cats, _ := store.Categories(q)
	for _, c := range cats {
		if c.ID == acte.CategorieID {
			f.Categorie = c.Nom
		}
	}
	if acte.SeanceID != 0 {
		f.Seance, _ = store.SeanceParID(q, acte.SeanceID)
	}
	etabs, _ := store.Etablissements(q)
	for _, e := range etabs {
		if e.UAI == acte.UAI {
			f.Etablissement = e.Nom
		}
	}
	docs, err := store.DocumentsActe(q, id)
	if err != nil {
		return nil, err
	}
	for _, d := range docs {
		df := DocumentFiche{Document: d, Nom: filepath.Base(filepath.FromSlash(d.Chemin))}
		_ = json.Unmarshal([]byte(d.Details), &df.Infos)
		f.Documents = append(f.Documents, df)
		if d.Role == store.RolePieceJointe {
			f.PJPresentes++
		}
	}
	return f, nil
}

// ChoisirPiecesJointes ouvre la sélection de fichiers (tous formats).
func (a *App) ChoisirPiecesJointes() ([]string, error) {
	return wruntime.OpenMultipleFilesDialog(a.ctx, wruntime.OpenDialogOptions{Title: "Ajouter des pièces jointes"})
}

// AjouterPiecesJointes range des fichiers comme pièces jointes d'un acte.
func (a *App) AjouterPiecesJointes(acteID int64, chemins []string) ([]ged.Resultat, error) {
	if a.ged == nil {
		return nil, errBase
	}
	return a.ged.AjouterPiecesJointes(acteID, chemins), nil
}

// ChangerCategorie change la catégorie d'un acte (son dossier est déplacé).
func (a *App) ChangerCategorie(acteID int64, categorie string) error {
	if a.ged == nil {
		return errBase
	}
	return a.ged.ChangerCategorie(acteID, categorie)
}

// OuvrirDocument ouvre un document avec l'application associée de Windows.
func (a *App) OuvrirDocument(id int64) error {
	d, err := a.document(id)
	if err != nil {
		return err
	}
	return ouvrirFichier(filepath.Join(a.baseDir, filepath.FromSlash(d.Chemin)))
}

// MontrerDocument ouvre l'Explorateur sur le document.
func (a *App) MontrerDocument(id int64) error {
	d, err := a.document(id)
	if err != nil {
		return err
	}
	return montrerDansExplorateur(filepath.Join(a.baseDir, filepath.FromSlash(d.Chemin)), false)
}

// OuvrirDossierActe ouvre le dossier d'un acte dans l'Explorateur.
func (a *App) OuvrirDossierActe(acteID int64) error {
	if a.st == nil {
		return errBase
	}
	acte, err := store.ActeParID(a.st.DB(), acteID)
	if err != nil || acte == nil {
		return errors.Join(errors.New("acte introuvable"), err)
	}
	return montrerDansExplorateur(filepath.Join(a.baseDir, filepath.FromSlash(acte.Dossier)), true)
}

func (a *App) document(id int64) (*store.Document, error) {
	if a.st == nil {
		return nil, errBase
	}
	d, err := store.DocumentParID(a.st.DB(), id)
	if err != nil || d == nil {
		return nil, errors.Join(errors.New("document introuvable"), err)
	}
	return d, nil
}
