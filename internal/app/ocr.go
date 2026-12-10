package app

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"organact/internal/ocr"
	"organact/internal/store"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Reconnaissance du texte des documents scannés (OCR de Windows), en
// arrière-plan : à l'ouverture et après chaque ajout de documents, les PDF
// sans texte et les images passent un à un par le moteur de Windows ; le
// texte reconnu rejoint la recherche.

type reconnaissance struct {
	signal chan struct{}
	// travail est tenu pendant l'enregistrement d'un résultat : la bascule
	// vers une autre base (changerBase) attend qu'il soit terminé.
	travail sync.Mutex

	mu      sync.Mutex
	sonde   bool   // disponibilité déjà vérifiée
	langue  string // langue de reconnaissance (« fr-FR »…)
	erreur  string // moteur indisponible
	enCours bool
	faits   int // documents traités depuis le début de la série en cours

	ctx     context.Context // annulé à la fermeture : le processus enfant s'arrête
	annuler context.CancelFunc
}

func nouvelleReconnaissance() reconnaissance {
	ctx, annuler := context.WithCancel(context.Background())
	return reconnaissance{signal: make(chan struct{}, 1), ctx: ctx, annuler: annuler}
}

// cleOCRActif : paramètre de la base, « 0 » quand la reconnaissance est désactivée.
const cleOCRActif = "ocr_actif"

// aReconnaitre demande une reconnaissance des nouveaux documents.
func (a *App) aReconnaitre() {
	select {
	case a.ocr.signal <- struct{}{}:
	default:
	}
}

// reconnaissanceEnContinu traite les demandes de reconnaissance.
func (a *App) reconnaissanceEnContinu() {
	for range a.ocr.signal {
		// Regroupe les demandes rapprochées et laisse l'import se terminer.
		select {
		case <-time.After(2 * time.Second):
		case <-a.ocr.ctx.Done():
			return
		}
		select {
		case <-a.ocr.signal:
		default:
		}
		a.reconnaitreTout()
	}
}

// sonderOCR vérifie une fois par lancement que le moteur de Windows et une
// langue de reconnaissance sont disponibles.
func (a *App) sonderOCR() bool {
	a.ocr.mu.Lock()
	defer a.ocr.mu.Unlock()
	if !a.ocr.sonde {
		l, err := ocr.Langue(a.ocr.ctx)
		if a.ocr.ctx.Err() != nil {
			return false
		}
		a.ocr.sonde, a.ocr.langue = true, l
		if err != nil {
			a.ocr.erreur = err.Error()
		}
	}
	return a.ocr.erreur == ""
}

func (a *App) ocrActif(st *store.Store) bool {
	v, _ := store.Parametre(st.DB(), cleOCRActif, "1")
	return v != "0"
}

func (a *App) signalerOCR() {
	if a.ctx != nil {
		wruntime.EventsEmit(a.ctx, "ocr")
	}
}

// reconnaitreTout passe un à un les documents sans texte par le moteur.
func (a *App) reconnaitreTout() {
	st, g := a.st, a.ged
	if st == nil || g == nil || a.decouverte != "" || !a.ocrActif(st) || !a.sonderOCR() {
		return
	}
	a.ocr.mu.Lock()
	a.ocr.enCours, a.ocr.faits = true, 0
	a.ocr.mu.Unlock()
	defer func() {
		a.ocr.mu.Lock()
		a.ocr.enCours = false
		a.ocr.mu.Unlock()
		a.signalerOCR()
	}()
	for {
		docs, err := store.DocumentsAReconnaitre(st.DB(), 20)
		if err != nil || len(docs) == 0 {
			return
		}
		for _, d := range docs {
			if a.ged != g || !a.ocrActif(st) {
				return // autre base ouverte, ou reconnaissance désactivée
			}
			texte, err := ocr.Reconnaitre(a.ocr.ctx, g.CheminAbsolu(d.Chemin))
			if a.ocr.ctx.Err() != nil {
				return // fermeture : rien n'est noté, le document sera repris
			}
			etat, message := store.OCRReconnu, ""
			switch {
			case errors.Is(err, ocr.ErrIndisponible) || errors.Is(err, ocr.ErrLangue):
				a.ocr.mu.Lock()
				a.ocr.erreur = err.Error()
				a.ocr.mu.Unlock()
				return
			case err != nil:
				etat, message = store.OCREchec, err.Error()
				log.Printf("Reconnaissance de texte impossible (%s) : %v", d.Chemin, err)
			case len([]rune(texte)) < store.SeuilTexteOCR:
				etat = store.OCRVide
			}
			a.ocr.travail.Lock()
			if a.ged == g {
				err = store.EnregistrerOCR(st.DB(), d.ID, etat, message, texte)
			}
			a.ocr.travail.Unlock()
			if err != nil {
				log.Printf("Reconnaissance de texte non enregistrée : %v", err)
				return
			}
			a.ocr.mu.Lock()
			a.ocr.faits++
			a.ocr.mu.Unlock()
			a.signalerOCR()
		}
	}
}

// EtatOCR décrit la reconnaissance de texte pour les paramètres.
type EtatOCR struct {
	Disponible bool   `json:"disponible"`
	Verifie    bool   `json:"verifie"` // disponibilité déjà vérifiée
	Langue     string `json:"langue"`
	Erreur     string `json:"erreur"`
	Actif      bool   `json:"actif"`
	EnCours    bool   `json:"enCours"`
	Faits      int    `json:"faits"` // documents traités dans la série en cours
	store.BilanOCR
}

// GetOCR renvoie l'état de la reconnaissance de texte.
func (a *App) GetOCR() (EtatOCR, error) {
	if a.st == nil {
		return EtatOCR{}, errBase
	}
	a.ocr.mu.Lock()
	e := EtatOCR{Verifie: a.ocr.sonde, Langue: a.ocr.langue, Erreur: a.ocr.erreur, EnCours: a.ocr.enCours, Faits: a.ocr.faits}
	a.ocr.mu.Unlock()
	e.Disponible = e.Verifie && e.Erreur == ""
	e.Actif = a.ocrActif(a.st)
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
	if actif {
		a.aReconnaitre()
	}
	return nil
}

// RelancerOCR remet les documents en échec dans la file et relance la
// reconnaissance (après l'ajout d'une langue dans Windows, par exemple).
func (a *App) RelancerOCR() error {
	if a.st == nil {
		return errBase
	}
	if err := store.OublierEchecsOCR(a.st.DB()); err != nil {
		return err
	}
	a.ocr.mu.Lock()
	a.ocr.sonde, a.ocr.erreur, a.ocr.langue = false, "", ""
	a.ocr.mu.Unlock()
	a.aReconnaitre()
	return nil
}
