package app

import (
	"errors"
	"path/filepath"
	"sync"
	"time"

	"organact/internal/ged"
	"organact/internal/store"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// EvenementPublication est émis vers l'interface après chaque mise à jour
// des dossiers publics.
const EvenementPublication = "publication"

// publication tient la mise à jour des dossiers publics : elle se fait en
// arrière-plan après chaque modification, sans ralentir l'interface.
type publication struct {
	signal  chan struct{}
	travail sync.Mutex // une mise à jour à la fois
	mu      sync.Mutex // protège etats
	etats   map[string]etatPublication
}

type etatPublication struct {
	rapport *ged.RapportPublication
	erreur  string
}

// aPublier demande une mise à jour des dossiers publics. Les demandes
// rapprochées sont regroupées. Elle suit chaque modification des données :
// les documents ajoutés sont aussi proposés à la reconnaissance de texte.
func (a *App) aPublier() {
	a.aReconnaitre()
	select {
	case a.pub.signal <- struct{}{}:
	default:
	}
}

// publicationEnContinu traite les demandes de mise à jour.
func (a *App) publicationEnContinu() {
	for range a.pub.signal {
		time.Sleep(500 * time.Millisecond)
		select {
		case <-a.pub.signal:
		default:
		}
		a.publierTout()
	}
}

// publicationQuotidienne relance la publication quand la date change, si
// Organ'act reste ouvert : les actes dont la date d'affichage arrive
// rejoignent alors le dossier public (à l'ouverture, controleDemarrage
// s'en charge).
func (a *App) publicationQuotidienne() {
	jour := time.Now().Format("2006-01-02")
	for range time.Tick(10 * time.Minute) {
		if j := time.Now().Format("2006-01-02"); j != jour {
			jour = j
			a.aPublier()
		}
	}
}

// publierTout met à jour le dossier public de chaque établissement qui en a un.
func (a *App) publierTout() {
	a.pub.travail.Lock()
	defer a.pub.travail.Unlock()
	st, g := a.st, a.ged
	if st == nil || g == nil {
		return
	}
	etabs, err := store.Etablissements(st.DB())
	if err != nil {
		return
	}
	for _, e := range etabs {
		if e.DossierPublic != "" {
			r, err := g.Publier(e.UAI)
			a.noterPublication(e.UAI, r, err)
		}
	}
	if a.ctx != nil {
		wruntime.EventsEmit(a.ctx, EvenementPublication)
	}
}

func (a *App) noterPublication(uai string, r *ged.RapportPublication, err error) {
	a.pub.mu.Lock()
	defer a.pub.mu.Unlock()
	if a.pub.etats == nil {
		a.pub.etats = map[string]etatPublication{}
	}
	e := etatPublication{rapport: r}
	if err != nil {
		e.erreur = err.Error()
	}
	a.pub.etats[uai] = e
}

// EtatPublication décrit le dossier public d'un établissement.
type EtatPublication struct {
	Etablissement store.Etablissement `json:"etablissement"`
	// Fichiers : fichiers placés par Organ'act dans le dossier public.
	Fichiers int `json:"fichiers"`
	// Rapport : dernière mise à jour depuis l'ouverture du logiciel (nil : pas encore faite).
	Rapport *ged.RapportPublication `json:"rapport"`
	Erreur  string                  `json:"erreur"`
}

// GetPublications renvoie l'état du dossier public de chaque établissement.
func (a *App) GetPublications() ([]EtatPublication, error) {
	if a.st == nil {
		return nil, errBase
	}
	q := a.st.DB()
	etabs, err := store.Etablissements(q)
	if err != nil {
		return nil, err
	}
	out := []EtatPublication{}
	a.pub.mu.Lock()
	defer a.pub.mu.Unlock()
	for _, e := range etabs {
		ep := EtatPublication{Etablissement: e}
		if e.DossierPublic != "" {
			if p, err := store.Publications(q, e.UAI); err == nil {
				ep.Fichiers = len(p)
			}
			if s, ok := a.pub.etats[e.UAI]; ok && (s.rapport == nil || s.rapport.Dossier == e.DossierPublic) {
				ep.Rapport, ep.Erreur = s.rapport, s.erreur
			}
		}
		out = append(out, ep)
	}
	return out, nil
}

// ChoisirDossierPublic ouvre la sélection d'un dossier (rien n'est enregistré).
func (a *App) ChoisirDossierPublic() (string, error) {
	return wruntime.OpenDirectoryDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:                "Dossier public (par exemple, un dossier synchronisé avec Nuage)",
		CanCreateDirectories: true,
	})
}

// DefinirDossierPublic enregistre le dossier public d'un établissement et le
// remplit aussitôt. chemin vide : la publication s'arrête.
func (a *App) DefinirDossierPublic(uai, chemin string) (*ged.RapportPublication, error) {
	if a.ged == nil {
		return nil, errBase
	}
	if a.decouverte != "" && chemin != "" {
		return nil, errors.New("pas de dossier public en mode découverte : les actes sont fictifs")
	}
	a.pub.travail.Lock()
	defer a.pub.travail.Unlock()
	r, err := a.ged.DefinirDossierPublic(uai, chemin)
	if err == nil || r != nil {
		a.noterPublication(uai, r, err)
	}
	return r, err
}

// PublierMaintenant met à jour le dossier public d'un établissement.
func (a *App) PublierMaintenant(uai string) (*ged.RapportPublication, error) {
	if a.ged == nil {
		return nil, errBase
	}
	a.pub.travail.Lock()
	defer a.pub.travail.Unlock()
	r, err := a.ged.Publier(uai)
	a.noterPublication(uai, r, err)
	if err == nil && r == nil {
		return nil, errors.New("aucun dossier public n'est choisi pour cet établissement")
	}
	return r, err
}

// DefinirLienPublic enregistre l'adresse du partage public (pour l'affiche).
func (a *App) DefinirLienPublic(uai, lien string) error {
	if a.ged == nil {
		return errBase
	}
	return a.ged.DefinirLienPublic(uai, lien)
}

// OuvrirDossierPublic ouvre le dossier public dans l'Explorateur.
func (a *App) OuvrirDossierPublic(uai string) error {
	if a.st == nil {
		return errBase
	}
	e, err := store.EtablissementParUAI(a.st.DB(), uai)
	if err != nil || e == nil || e.DossierPublic == "" {
		return errors.Join(errors.New("aucun dossier public"), err)
	}
	return montrerDansExplorateur(e.DossierPublic, true)
}

// CreerAffiche produit l'affiche à QR code (dossier Exports) et l'ouvre.
func (a *App) CreerAffiche(uai string) (string, error) {
	if a.ged == nil {
		return "", errBase
	}
	p, err := a.ged.AffichePublique(uai)
	if err != nil {
		return "", err
	}
	_ = ouvrirFichier(p)
	return filepath.Base(p), nil
}

// CreerQRCode enregistre le QR code en image (dossier Exports) et le montre
// dans l'Explorateur.
func (a *App) CreerQRCode(uai string) (string, error) {
	if a.ged == nil {
		return "", errBase
	}
	p, err := a.ged.QRCodePublic(uai)
	if err != nil {
		return "", err
	}
	_ = montrerDansExplorateur(p, false)
	return filepath.Base(p), nil
}

// DefinirPiecePublique coche ou décoche « publique » sur une pièce jointe.
func (a *App) DefinirPiecePublique(acteID, documentID int64, publique bool) error {
	defer a.aPublier()
	if a.ged == nil {
		return errBase
	}
	return a.ged.DefinirPiecePublique(acteID, documentID, publique)
}

// PublierNotifie publie (ou non) un acte notifié à l'intéressé.
func (a *App) PublierNotifie(acteID int64, publier bool) error {
	defer a.aPublier()
	if a.ged == nil {
		return errBase
	}
	return a.ged.PublierNotifie(acteID, publier)
}
