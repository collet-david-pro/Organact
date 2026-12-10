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
	defer a.aPublier()
	if a.ged == nil {
		return nil, errBase
	}
	res := a.ged.Importer(demandes)
	// Les fichiers pris en charge quittent le dossier de dépôt (sous-dossier « Importés »).
	a.ged.ArchiverDepot(res)
	return res, nil
}

// StatutAConfirmer est un filtre de la liste : les actes pour lesquels
// Organ'act propose un statut que l'utilisateur n'a pas encore confirmé.
const StatutAConfirmer = "a_confirmer"

// ListeActes renvoie les actes selon le filtre, avec la proposition de
// statut de chacun.
func (a *App) ListeActes(f store.FiltreActes) ([]store.ActeResume, error) {
	if a.st == nil {
		return nil, errBase
	}
	aConfirmer := f.Statut == StatutAConfirmer
	if aConfirmer {
		f.Statut = store.StatutImporte
	}
	liste, err := store.ListeActes(a.st.DB(), f)
	if err != nil {
		return nil, err
	}
	out := liste[:0]
	for _, r := range liste {
		if r.Statut == store.StatutImporte {
			if p, err := a.proposition(r.ID); err == nil && p != nil {
				r.Proposition, r.PropositionRaison = p.Statut, p.Raison
			}
		}
		if !aConfirmer || r.Proposition != "" {
			out = append(out, r)
		}
	}
	return out, nil
}

func (a *App) proposition(acteID int64) (*ged.Proposition, error) {
	q := a.st.DB()
	acte, err := store.ActeParID(q, acteID)
	if err != nil || acte == nil {
		return nil, err
	}
	docs, err := store.DocumentsActe(q, acteID)
	if err != nil {
		return nil, err
	}
	return ged.Proposer(acte, docs), nil
}

// TableauDeBord résume l'état des actes pour l'accueil.
type TableauDeBord struct {
	Total        int      `json:"total"`
	PJManquantes int      `json:"pjManquantes"`
	AConfirmer   int      `json:"aConfirmer"` // statut proposé, non confirmé
	AAfficher    int      `json:"aAfficher"`  // affichables pas encore affichés
	AVerser      int      `json:"aVerser"`    // durée de conservation écoulée
	Annees       []string `json:"annees"`
	// DerniereSauvegarde : date de la dernière sauvegarde complète ("" : jamais).
	DerniereSauvegarde string `json:"derniereSauvegarde"`
	// Anomalies : écarts relevés par le dernier contrôle d'intégrité (-1 : pas encore contrôlé).
	Anomalies int `json:"anomalies"`
}

// GetTableauDeBord renvoie les chiffres de l'accueil.
func (a *App) GetTableauDeBord() (*TableauDeBord, error) {
	if a.st == nil {
		return nil, errBase
	}
	tous, err := a.ListeActes(store.FiltreActes{})
	if err != nil {
		return nil, err
	}
	t := &TableauDeBord{Total: len(tous)}
	for _, r := range tous {
		if r.PJAttendues > r.PJPresentes && !r.PJIndisponible {
			t.PJManquantes++
		}
		if r.Proposition != "" {
			t.AConfirmer++
		}
		if r.Statut == store.StatutAffichable {
			t.AAfficher++
		}
	}
	if l, err := store.ListeActes(a.st.DB(), store.FiltreActes{AVerser: true}); err == nil {
		t.AVerser = len(l)
	}
	t.DerniereSauvegarde = a.ged.DerniereSauvegardeComplete()
	t.Anomalies = -1
	if r := a.GetIntegrite(); r != nil {
		t.Anomalies = len(r.Anomalies)
	}
	t.Annees, err = store.Annees(a.st.DB())
	return t, err
}

// ChangerStatut applique un statut de suivi à des actes.
func (a *App) ChangerStatut(c ged.ChangeStatut) error {
	defer a.aPublier()
	if a.ged == nil {
		return errBase
	}
	return a.ged.ChangerStatut(c)
}

// ImporterExportCSV lit un export CSV de Dém'Act.
func (a *App) ImporterExportCSV(chemin string) (*ged.RapportExport, error) {
	defer a.aPublier()
	if a.ged == nil {
		return nil, errBase
	}
	r, err := a.ged.ImporterExport(chemin)
	if err == nil {
		a.ged.ArchiverFichiersDepot([]string{chemin})
	}
	return r, err
}

// Fiche est le détail d'un acte.
type Fiche struct {
	Acte          store.Acte       `json:"acte"`
	Categorie     string           `json:"categorie"`
	Seance        *store.Seance    `json:"seance"`
	Etablissement string           `json:"etablissement"`
	Details       map[string]any   `json:"details"`
	Documents     []DocumentFiche  `json:"documents"`
	PJPresentes   int              `json:"pjPresentes"`
	Proposition   *ged.Proposition `json:"proposition"`
	Dossiers      []store.Dossier  `json:"dossiers"`
	// Publication : présence de l'acte dans le dossier public.
	Publication *ged.PublicationActe `json:"publication"`
	// Historique : opérations du journal portant sur l'acte, de la plus récente à la plus ancienne.
	Historique []store.EntreeJournal `json:"historique"`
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
	f.Proposition = ged.Proposer(acte, docs)
	f.Dossiers, _ = store.DossiersActe(q, id)
	f.Publication, _ = a.ged.StatutPublication(id)
	if f.Historique, err = store.JournalActe(q, id); err != nil {
		return nil, err
	}
	return f, nil
}

// ChoisirPiecesJointes ouvre la sélection de fichiers (tous formats).
func (a *App) ChoisirPiecesJointes() ([]string, error) {
	return wruntime.OpenMultipleFilesDialog(a.ctx, wruntime.OpenDialogOptions{Title: "Ajouter des pièces jointes"})
}

// AjouterPiecesJointes range des fichiers comme pièces jointes d'un acte.
func (a *App) AjouterPiecesJointes(acteID int64, chemins []string) ([]ged.Resultat, error) {
	defer a.aPublier()
	if a.ged == nil {
		return nil, errBase
	}
	return a.ged.AjouterPiecesJointes(acteID, chemins), nil
}

// ChangerCategorie change la catégorie d'un acte (son dossier est déplacé).
func (a *App) ChangerCategorie(acteID int64, categorie string) error {
	defer a.aPublier()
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
