package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"organact/internal/ged"
	"organact/internal/store"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// ---------------------------------------------------------------------------
// Notes, pièces jointes, corbeille

func (a *App) ModifierNotes(acteID int64, notes string) error {
	if a.ged == nil {
		return errBase
	}
	return a.ged.ModifierNotes(acteID, notes)
}

// RetirerDocument retire un document d'un acte (corbeille, ou simple
// détachement pour une pièce partagée).
func (a *App) RetirerDocument(acteID, documentID int64) error {
	defer a.aPublier()
	if a.ged == nil {
		return errBase
	}
	return a.ged.RetirerDocument(acteID, documentID)
}

// RemplacerPieceJointe remplace une pièce jointe par le fichier choisi.
func (a *App) RemplacerPieceJointe(acteID, documentID int64, chemin string) (ged.Resultat, error) {
	defer a.aPublier()
	if a.ged == nil {
		return ged.Resultat{}, errBase
	}
	return a.ged.RemplacerPieceJointe(acteID, documentID, chemin), nil
}

// ChoisirFichier ouvre la sélection d'un seul fichier (tous formats).
func (a *App) ChoisirFichier(titre string) (string, error) {
	return wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{Title: titre})
}

func (a *App) ListeCorbeille() ([]store.ElementCorbeille, error) {
	if a.ged == nil {
		return nil, errBase
	}
	return a.ged.ListeCorbeille()
}

func (a *App) RestaurerCorbeille(id int64) error {
	defer a.aPublier()
	if a.ged == nil {
		return errBase
	}
	return a.ged.RestaurerCorbeille(id)
}

func (a *App) ViderCorbeille() error {
	if a.ged == nil {
		return errBase
	}
	return a.ged.ViderCorbeille()
}

// ---------------------------------------------------------------------------
// Dossiers thématiques

func (a *App) ListeDossiers() ([]store.Dossier, error) {
	if a.st == nil {
		return nil, errBase
	}
	return store.Dossiers(a.st.DB())
}

func (a *App) CreerDossier(nom, description string) (int64, error) {
	if a.st == nil {
		return 0, errBase
	}
	return store.CreerDossier(a.st.DB(), nom, description)
}

func (a *App) ModifierDossier(id int64, nom, description string) error {
	if a.st == nil {
		return errBase
	}
	return store.ModifierDossier(a.st.DB(), id, nom, description)
}

func (a *App) SupprimerDossier(id int64) error {
	if a.st == nil {
		return errBase
	}
	return store.SupprimerDossier(a.st.DB(), id)
}

func (a *App) AjouterActeDossier(dossierID, acteID int64) error {
	if a.st == nil {
		return errBase
	}
	return store.AjouterActeDossier(a.st.DB(), dossierID, acteID)
}

func (a *App) RetirerActeDossier(dossierID, acteID int64) error {
	if a.st == nil {
		return errBase
	}
	return store.RetirerActeDossier(a.st.DB(), dossierID, acteID)
}

// PDFDossier produit le PDF d'un dossier thématique et l'ouvre.
func (a *App) PDFDossier(id int64) (string, error) {
	if a.ged == nil {
		return "", errBase
	}
	p, err := a.ged.PDFDossier(id)
	if err == nil {
		_ = ouvrirFichier(p)
	}
	return filepath.Base(p), err
}

// ---------------------------------------------------------------------------
// Séances

func (a *App) ListeSeances(annee string) ([]store.SeanceResume, error) {
	if a.st == nil {
		return nil, errBase
	}
	return store.ListeSeances(a.st.DB(), annee)
}

// JoindrePV range le procès-verbal d'une séance.
func (a *App) JoindrePV(seanceID int64, chemin string) error {
	if a.ged == nil {
		return errBase
	}
	return a.ged.JoindrePV(seanceID, chemin)
}

// PDFSeance produit le PDF d'une séance entière et l'ouvre.
func (a *App) PDFSeance(seanceID int64) (string, error) {
	if a.ged == nil {
		return "", errBase
	}
	p, err := a.ged.PDFSeance(seanceID)
	if err == nil {
		_ = ouvrirFichier(p)
	}
	return filepath.Base(p), err
}

// ---------------------------------------------------------------------------
// Registre, archives, exports

// Export est un fichier produit dans le dossier Exports.
type Export struct {
	CSV string `json:"csv"`
	PDF string `json:"pdf"`
}

// ExporterRegistre produit le registre des actes du filtre (CSV et PDF) et
// ouvre le PDF.
func (a *App) ExporterRegistre(f store.FiltreActes, titre string) (Export, error) {
	if a.ged == nil {
		return Export{}, errBase
	}
	c, p, err := a.ged.Registre(f, titre)
	if err != nil {
		return Export{}, err
	}
	_ = ouvrirFichier(p)
	return Export{CSV: filepath.Base(c), PDF: filepath.Base(p)}, nil
}

// OuvrirExport ouvre un fichier du dossier Exports (nom seul : aucun autre
// chemin n'est accepté).
func (a *App) OuvrirExport(nom string) error {
	if nom == "" || nom != filepath.Base(nom) || strings.HasPrefix(nom, ".") {
		return errors.New("nom de fichier invalide")
	}
	return ouvrirFichier(filepath.Join(a.baseDir, ged.DossierExports, nom))
}

// OuvrirDossierExports ouvre le dossier Exports dans l'Explorateur.
func (a *App) OuvrirDossierExports() error {
	dir := filepath.Join(a.baseDir, ged.DossierExports)
	_ = os.MkdirAll(dir, 0o755)
	return montrerDansExplorateur(dir, true)
}

// MarquerVerses note le versement d'actes aux archives (date vide : annule).
func (a *App) MarquerVerses(ids []int64, date string) error {
	if a.ged == nil {
		return errBase
	}
	return a.ged.MarquerVerses(ids, date)
}

// ---------------------------------------------------------------------------
// Reclassement

func (a *App) PropositionsReclassement() ([]ged.Reclassement, error) {
	if a.ged == nil {
		return nil, errBase
	}
	return a.ged.PropositionsReclassement()
}

// Reclasser applique la catégorie proposée aux actes choisis (dossiers
// déplacés). Renvoie le nombre d'actes reclassés.
func (a *App) Reclasser(ids []int64) (int, error) {
	defer a.aPublier()
	if a.ged == nil {
		return 0, errBase
	}
	props, err := a.ged.PropositionsReclassement()
	if err != nil {
		return 0, err
	}
	voulus := map[int64]bool{}
	for _, id := range ids {
		voulus[id] = true
	}
	n := 0
	var echecs []string
	for _, p := range props {
		if !voulus[p.ActeID] {
			continue
		}
		if err := a.ged.ChangerCategorie(p.ActeID, p.Proposee); err != nil {
			echecs = append(echecs, "n° "+p.Numero+" : "+err.Error())
			continue
		}
		n++
	}
	if len(echecs) > 0 {
		return n, fmt.Errorf("%d acte(s) non reclassé(s) — %s", len(echecs), echecs[0])
	}
	return n, nil
}

// ---------------------------------------------------------------------------
// Sauvegarde complète, restauration, import

// ChoisirDestinationSauvegarde propose où enregistrer l'archive.
func (a *App) ChoisirDestinationSauvegarde() (string, error) {
	return wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{
		Title:           "Enregistrer la sauvegarde complète",
		DefaultFilename: "Organact-sauvegarde-" + time.Now().Format("2006-01-02") + ".zip",
		Filters:         []wruntime.FileFilter{{DisplayName: "Archive ZIP (*.zip)", Pattern: "*.zip"}},
	})
}

// ChoisirArchive ouvre la sélection d'une archive de sauvegarde.
func (a *App) ChoisirArchive() (string, error) {
	return wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:   "Choisir une sauvegarde Organ'act",
		Filters: []wruntime.FileFilter{{DisplayName: "Archive ZIP (*.zip)", Pattern: "*.zip"}},
	})
}

// SauvegardeComplete écrit l'archive complète dans dest.
func (a *App) SauvegardeComplete(dest string) (*ged.ManifesteSauvegarde, error) {
	if a.ged == nil {
		return nil, errBase
	}
	if !strings.HasSuffix(strings.ToLower(dest), ".zip") {
		dest += ".zip"
	}
	return a.ged.SauvegardeComplete(dest, Version)
}

// LireSauvegarde présente une archive avant restauration ou import.
func (a *App) LireSauvegarde(chemin string) (*ged.ManifesteSauvegarde, error) {
	return ged.LireSauvegarde(chemin)
}

// ImporterSauvegarde ajoute les actes d'une archive à la base courante.
func (a *App) ImporterSauvegarde(chemin string) (*ged.RapportImport, error) {
	defer a.aPublier()
	if a.ged == nil {
		return nil, errBase
	}
	return a.ged.ImporterSauvegarde(chemin)
}

// RestaurerSauvegarde remplace toutes les données par celles de l'archive.
// Les données actuelles sont mises de côté dans
// organact_donnees/avant-restauration-<date>/ ; en cas d'échec, elles sont
// remises en place.
func (a *App) RestaurerSauvegarde(chemin string) error {
	if _, err := ged.LireSauvegarde(chemin); err != nil {
		return err
	}
	if a.st != nil {
		a.st.Close()
		a.st, a.ged = nil, nil
	}
	data := filepath.Join(a.baseDir, store.DataDir)
	cote := filepath.Join(data, "avant-restauration-"+time.Now().Format("20060102-150405"))
	if err := os.MkdirAll(cote, 0o755); err != nil {
		return a.rouvrirApres(err)
	}
	deplaces := map[string]string{
		filepath.Join(a.baseDir, ged.RacineActes): filepath.Join(cote, ged.RacineActes),
		filepath.Join(data, store.DBFile):         filepath.Join(cote, store.DBFile),
		filepath.Join(data, "signatures"):         filepath.Join(cote, "signatures"),
	}
	for _, suffixe := range []string{"-wal", "-shm"} {
		deplaces[filepath.Join(data, store.DBFile+suffixe)] = filepath.Join(cote, store.DBFile+suffixe)
	}
	fait := map[string]string{}
	for src, dst := range deplaces {
		if _, err := os.Stat(src); err != nil {
			continue
		}
		if err := os.Rename(src, dst); err != nil {
			remettre(fait)
			return a.rouvrirApres(fmt.Errorf("données actuelles impossibles à mettre de côté (un fichier est-il ouvert ?) : %w", err))
		}
		fait[src] = dst
	}
	if err := ged.ExtraireSauvegarde(chemin, a.baseDir); err != nil {
		_ = os.RemoveAll(filepath.Join(a.baseDir, ged.RacineActes))
		_ = os.Remove(filepath.Join(data, store.DBFile))
		_ = os.RemoveAll(filepath.Join(data, "signatures"))
		remettre(fait)
		return a.rouvrirApres(fmt.Errorf("restauration impossible, données d'origine remises en place : %w", err))
	}
	return a.rouvrirApres(nil)
}

func remettre(fait map[string]string) {
	for src, dst := range fait {
		_ = os.Rename(dst, src)
	}
}

func (a *App) rouvrirApres(cause error) error {
	if err := a.ouvrir(); err != nil {
		a.erreur = err.Error()
		return errors.Join(cause, err)
	}
	a.erreur = ""
	go a.controleDemarrage()
	return cause
}

// ---------------------------------------------------------------------------
// Contrôle d'intégrité

var integriteMu sync.Mutex

// controleDemarrage lance un contrôle rapide en arrière-plan.
func (a *App) controleDemarrage() {
	g := a.ged
	if g == nil {
		return
	}
	r, err := g.VerifierIntegrite(false)
	if err != nil {
		a.aPublier()
		return
	}
	integriteMu.Lock()
	a.integrite = r
	integriteMu.Unlock()
	a.aPublier()
}

// GetIntegrite renvoie le dernier contrôle (nil s'il n'a pas encore eu lieu).
func (a *App) GetIntegrite() *ged.RapportIntegrite {
	integriteMu.Lock()
	defer integriteMu.Unlock()
	return a.integrite
}

// VerifierIntegrite lance un contrôle (complet : toutes les empreintes).
func (a *App) VerifierIntegrite(complet bool) (*ged.RapportIntegrite, error) {
	if a.ged == nil {
		return nil, errBase
	}
	r, err := a.ged.VerifierIntegrite(complet)
	if err == nil {
		integriteMu.Lock()
		a.integrite = r
		integriteMu.Unlock()
	}
	return r, err
}

// Reparer applique une réparation, puis refait un contrôle rapide.
func (a *App) Reparer(anomalie ged.Anomalie, action string) (*ged.RapportIntegrite, error) {
	defer a.aPublier()
	if a.ged == nil {
		return nil, errBase
	}
	if err := a.ged.Reparer(anomalie, action); err != nil {
		return nil, err
	}
	return a.VerifierIntegrite(false)
}
