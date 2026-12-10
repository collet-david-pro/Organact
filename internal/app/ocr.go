package app

import (
	"errors"
	"path/filepath"
	"strings"
	"sync"

	"organact/internal/store"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Reconnaissance du texte des documents scannés (OCR), avec le moteur libre
// Tesseract embarqué dans l'interface (WebAssembly, modèle français inclus) :
// tout se passe sur le poste, sans réseau. Le moteur Go tient la file des
// documents à lire (PDF sans texte, images) et enregistre le texte reconnu,
// qui rejoint la recherche ; l'interface fait la lecture, un document à la
// fois, en arrière-plan.

type reconnaissance struct {
	// travail est tenu pendant l'enregistrement d'un résultat : la bascule
	// vers une autre base (changerBase) attend qu'il soit terminé.
	travail sync.Mutex
	// base change à chaque ouverture d'une base : un résultat calculé pour
	// une autre base (identifiants différents) est ignoré.
	base int64
}

// cleOCRActif : paramètre de la base, « 0 » quand la reconnaissance est désactivée.
const cleOCRActif = "ocr_actif"

// aReconnaitre signale à l'interface que des documents attendent peut-être
// la reconnaissance.
func (a *App) aReconnaitre() {
	if a.ctx != nil {
		wruntime.EventsEmit(a.ctx, "ocr")
	}
}

func (a *App) ocrActif(st *store.Store) bool {
	v, _ := store.Parametre(st.DB(), cleOCRActif, "1")
	return v != "0"
}

// DocumentOCR est un document à passer par la reconnaissance.
type DocumentOCR struct {
	ID  int64  `json:"id"`
	Nom string `json:"nom"`
	Ext string `json:"ext"` // « .pdf », « .jpg »…
}

// LotOCR est une série de documents à reconnaître pour une base donnée.
type LotOCR struct {
	Base      int64         `json:"base"`
	Documents []DocumentOCR `json:"documents"`
}

// DocumentsAReconnaitre renvoie les prochains documents à lire (aucun en mode
// découverte ou si la reconnaissance est désactivée).
func (a *App) DocumentsAReconnaitre(limite int) (LotOCR, error) {
	a.ocr.travail.Lock()
	defer a.ocr.travail.Unlock()
	lot := LotOCR{Base: a.ocr.base, Documents: []DocumentOCR{}}
	st := a.st
	if st == nil || a.decouverte != "" || !a.ocrActif(st) {
		return lot, nil
	}
	docs, err := store.DocumentsAReconnaitre(st.DB(), max(1, min(limite, 50)))
	if err != nil {
		return lot, err
	}
	for _, d := range docs {
		nom := filepath.Base(filepath.FromSlash(d.Chemin))
		lot.Documents = append(lot.Documents, DocumentOCR{ID: d.ID, Nom: nom, Ext: strings.ToLower(filepath.Ext(nom))})
	}
	return lot, nil
}

// EnregistrerOCR note le résultat de la lecture d'un document. Renvoie faux
// si la base a changé depuis la demande : le résultat est alors ignoré.
func (a *App) EnregistrerOCR(base, documentID int64, etat, message, texte string) (bool, error) {
	switch etat {
	case store.OCRReconnu, store.OCRVide, store.OCREchec:
	default:
		return false, errors.New("état de reconnaissance inconnu")
	}
	a.ocr.travail.Lock()
	defer a.ocr.travail.Unlock()
	if a.st == nil || base != a.ocr.base || a.decouverte != "" {
		return false, nil
	}
	if d, err := store.DocumentParID(a.st.DB(), documentID); err != nil || d == nil {
		return true, err // document retiré entre-temps
	}
	if etat == store.OCRReconnu && len([]rune(strings.TrimSpace(texte))) < store.SeuilTexteOCR {
		etat = store.OCRVide
	}
	return true, store.EnregistrerOCR(a.st.DB(), documentID, etat, message, texte)
}

// EtatOCR décrit la reconnaissance de texte pour les paramètres.
type EtatOCR struct {
	Actif bool `json:"actif"`
	store.BilanOCR
}

// GetOCR renvoie l'état de la reconnaissance de texte.
func (a *App) GetOCR() (EtatOCR, error) {
	if a.st == nil {
		return EtatOCR{}, errBase
	}
	e := EtatOCR{Actif: a.ocrActif(a.st)}
	b, err := store.CompterOCR(a.st.DB())
	e.BilanOCR = b
	return e, err
}

// ActiverOCR active ou désactive la reconnaissance automatique.
func (a *App) ActiverOCR(actif bool) error {
	if a.st == nil {
		return errBase
	}
	v := "0"
	if actif {
		v = "1"
	}
	if err := store.SetParametre(a.st.DB(), cleOCRActif, v); err != nil {
		return err
	}
	a.aReconnaitre()
	return nil
}

// RelancerOCR remet les documents en échec dans la file et relance la
// reconnaissance.
func (a *App) RelancerOCR() error {
	if a.st == nil {
		return errBase
	}
	if err := store.OublierEchecsOCR(a.st.DB()); err != nil {
		return err
	}
	a.aReconnaitre()
	return nil
}
