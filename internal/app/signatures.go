package app

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"organact/internal/store"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Dossier des images de signature, dans le dossier technique.
const dossierSignatures = "signatures"

// SignaturesProtegees indique si le mot de passe des signatures est défini.
func (a *App) SignaturesProtegees() (bool, error) {
	if a.st == nil {
		return false, errBase
	}
	return store.MotDePasseDefini(a.st.DB())
}

// DefinirMotDePasse fixe ou change le mot de passe des signatures.
func (a *App) DefinirMotDePasse(ancien, nouveau string) error {
	if a.st == nil {
		return errBase
	}
	return store.DefinirMotDePasse(a.st.DB(), ancien, nouveau)
}

// ListeSignataires renvoie les signataires enregistrés.
func (a *App) ListeSignataires() ([]store.Signataire, error) {
	if a.st == nil {
		return nil, errBase
	}
	return store.Signataires(a.st.DB())
}

// ChoisirImageSignature ouvre la sélection d'une image PNG.
func (a *App) ChoisirImageSignature() (string, error) {
	return wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:   "Image de la signature (PNG transparent)",
		Filters: []wruntime.FileFilter{{DisplayName: "Images PNG (*.png)", Pattern: "*.png;*.PNG"}},
	})
}

// NouveauSignataire décrit une signature à enregistrer.
type NouveauSignataire struct {
	Nom      string `json:"nom"`
	Fonction string `json:"fonction"`
	Image    string `json:"image"` // chemin du PNG choisi
	ValideDu string `json:"valideDu"`
	ValideAu string `json:"valideAu"`
	Type     string `json:"type"` // « signature » ou « tampon »
}

// AjouterSignataire enregistre une signature (mot de passe exigé). Renvoie
// un avertissement si l'image n'a pas de transparence.
func (a *App) AjouterSignataire(motDePasse string, n NouveauSignataire) (string, error) {
	if a.st == nil {
		return "", errBase
	}
	q := a.st.DB()
	if err := store.VerifierMotDePasse(q, motDePasse); err != nil {
		return "", err
	}
	if n.Nom == "" {
		return "", errors.New("le nom du signataire est obligatoire")
	}
	data, err := os.ReadFile(n.Image)
	if err != nil {
		return "", err
	}
	if len(data) > 5<<20 {
		return "", errors.New("image trop lourde (5 Mo au maximum)")
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return "", errors.New("l'image doit être au format PNG")
	}
	avertissement := ""
	if !transparente(img) {
		avertissement = "L'image n'a pas de fond transparent : le fond blanc masquera le document sous la signature."
	}

	s := &store.Signataire{Nom: n.Nom, Fonction: n.Fonction, ValideDu: n.ValideDu, ValideAu: n.ValideAu, Type: n.Type}
	err = a.st.Tx(func(q store.Q) error {
		if err := store.InsertSignataire(q, s); err != nil {
			return err
		}
		rel := filepath.ToSlash(filepath.Join(store.DataDir, dossierSignatures, fmt.Sprintf("%d.png", s.ID)))
		abs := filepath.Join(a.baseDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(abs, data, 0o644); err != nil {
			return err
		}
		if err := store.SetFichierSignataire(q, s.ID, rel); err != nil {
			os.Remove(abs)
			return err
		}
		return store.Journaliser(q, "signature_ajoutee", 0, "signature de "+n.Nom)
	})
	return avertissement, err
}

// SupprimerSignataire supprime une signature et son image (mot de passe exigé).
func (a *App) SupprimerSignataire(motDePasse string, id int64) error {
	if a.st == nil {
		return errBase
	}
	if err := store.VerifierMotDePasse(a.st.DB(), motDePasse); err != nil {
		return err
	}
	s, err := a.signataire(id)
	if err != nil {
		return err
	}
	err = a.st.Tx(func(q store.Q) error {
		if err := store.SupprimerSignataire(q, id); err != nil {
			return err
		}
		return store.Journaliser(q, "signature_supprimee", 0, "signature de "+s.Nom)
	})
	if err == nil {
		_ = os.Remove(filepath.Join(a.baseDir, filepath.FromSlash(s.Fichier)))
	}
	return err
}

func (a *App) signataire(id int64) (*store.Signataire, error) {
	l, err := store.Signataires(a.st.DB())
	if err != nil {
		return nil, err
	}
	for _, s := range l {
		if s.ID == id {
			return &s, nil
		}
	}
	return nil, errors.New("signataire introuvable")
}

// transparente indique si l'image contient au moins un pixel transparent.
func transparente(img image.Image) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += max(1, b.Dy()/200) {
		for x := b.Min.X; x < b.Max.X; x += max(1, b.Dx()/200) {
			if _, _, _, alpha := img.At(x, y).RGBA(); alpha < 0xffff {
				return true
			}
		}
	}
	return false
}
