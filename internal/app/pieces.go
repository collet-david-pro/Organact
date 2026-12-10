package app

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"organact/internal/ged"
	"organact/internal/pdftext"
	"organact/internal/store"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Pièces jointes reçues à part (scans, photos, PDF) : chaque fichier est lu
// (texte du PDF, ou reconnaissance de texte par l'interface pour une image
// ou un scan), rapproché des actes auxquels il manque une pièce jointe, puis
// rattaché à l'acte choisi.

// fichiersEnAttente associe à un jeton le chemin d'un fichier choisi par
// l'utilisateur : l'interface le lit par ce jeton, jamais par son chemin.
type fichiersEnAttente struct {
	mu     sync.Mutex
	jetons map[string]string
}

func (f *fichiersEnAttente) ajouter(chemin string) string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	j := hex.EncodeToString(b)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.jetons == nil {
		f.jetons = map[string]string{}
	}
	f.jetons[j] = chemin
	return j
}

func (f *fichiersEnAttente) chemin(jeton string) (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.jetons[jeton]
	return c, ok
}

func (f *fichiersEnAttente) retirer(jeton string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.jetons, jeton)
}

// PieceRecue est un fichier à rattacher, avec ce qu'Organ'act en a lu.
type PieceRecue struct {
	Jeton  string `json:"jeton"`
	Nom    string `json:"nom"`
	Ext    string `json:"ext"`
	Taille int64  `json:"taille"`
	Texte  string `json:"texte"`
	// ALire : image ou PDF scanné, à passer par la reconnaissance de texte.
	ALire bool `json:"aLire"`
	// Propositions : actes à compléter qui ressemblent au fichier.
	Propositions []ged.ActeACompleter `json:"propositions"`
}

// extensionsLisibles : formats que la reconnaissance de texte sait lire.
var extensionsLisibles = map[string]bool{".pdf": true, ".jpg": true, ".jpeg": true, ".png": true, ".bmp": true,
	".gif": true, ".webp": true, ".tif": true, ".tiff": true}

// ChoisirPiecesRecues ouvre la sélection des fichiers à rattacher.
func (a *App) ChoisirPiecesRecues() ([]string, error) {
	return wruntime.OpenMultipleFilesDialog(a.ctx, wruntime.OpenDialogOptions{Title: "Pièces jointes à rattacher"})
}

// AnalyserPiecesRecues lit les fichiers choisis : texte des PDF, et
// propositions d'actes quand ce texte (ou le nom du fichier) suffit. Les
// images et les scans sont signalés « à lire » : l'interface les passe par
// la reconnaissance de texte, puis demande les propositions.
func (a *App) AnalyserPiecesRecues(chemins []string) ([]PieceRecue, error) {
	if a.ged == nil {
		return nil, errBase
	}
	out := []PieceRecue{}
	for _, c := range chemins {
		info, err := os.Stat(c)
		if err != nil || info.IsDir() {
			continue
		}
		p := PieceRecue{Jeton: a.attente.ajouter(c), Nom: filepath.Base(c), Ext: strings.ToLower(filepath.Ext(c)), Taille: info.Size()}
		if p.Ext == ".pdf" {
			if pages, err := pdftext.Pages(c); err == nil {
				var lignes []string
				for _, l := range pages {
					lignes = append(lignes, l...)
				}
				p.Texte = strings.TrimSpace(strings.Join(lignes, "\n"))
			}
		}
		p.ALire = extensionsLisibles[p.Ext] && len([]rune(p.Texte)) < store.SeuilTexteOCR
		if p.Propositions, err = a.ged.ProposerActes(p.Texte, p.Nom, 5); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// ProposerActesPiece renvoie les actes qui ressemblent à un fichier, d'après
// le texte reconnu par l'interface.
func (a *App) ProposerActesPiece(texte, nom string) ([]ged.ActeACompleter, error) {
	if a.ged == nil {
		return nil, errBase
	}
	return a.ged.ProposerActes(texte, nom, 5)
}

// ActesACompleter renvoie tous les actes auxquels il manque des pièces jointes.
func (a *App) ActesACompleter() ([]ged.ActeACompleter, error) {
	if a.ged == nil {
		return nil, errBase
	}
	return a.ged.ActesACompleter()
}

// RattacherPiece range un fichier reçu comme pièce jointe d'un acte. Le
// texte reconnu par l'interface (image, scan) rejoint la recherche.
func (a *App) RattacherPiece(jeton string, acteID int64, texteReconnu string) (ged.Resultat, error) {
	defer a.aPublier()
	if a.ged == nil {
		return ged.Resultat{}, errBase
	}
	chemin, ok := a.attente.chemin(jeton)
	if !ok {
		return ged.Resultat{}, errors.New("fichier inconnu : choisissez-le de nouveau")
	}
	res := a.ged.AjouterPiecesJointes(acteID, []string{chemin})[0]
	if res.Statut == ged.ResErreur {
		return res, nil
	}
	a.attente.retirer(jeton)
	if strings.TrimSpace(texteReconnu) != "" {
		a.enregistrerTexteReconnu(acteID, chemin, texteReconnu)
	}
	return res, nil
}

// enregistrerTexteReconnu note le texte reconnu de la pièce qui vient d'être
// rangée (même contenu que le fichier d'origine), s'il lui manque un texte.
func (a *App) enregistrerTexteReconnu(acteID int64, chemin, texte string) {
	data, err := os.ReadFile(chemin)
	if err != nil {
		return
	}
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	q := a.st.DB()
	docs, err := store.DocumentsActe(q, acteID)
	if err != nil {
		return
	}
	for _, d := range docs {
		if d.SHA256 != sha {
			continue
		}
		if t, _ := store.TexteDocument(q, d.ID); len([]rune(strings.TrimSpace(t))) >= store.SeuilTexteOCR {
			return
		}
		etat := store.OCRReconnu
		if len([]rune(strings.TrimSpace(texte))) < store.SeuilTexteOCR {
			etat = store.OCRVide
		}
		a.ocr.travail.Lock()
		_ = store.EnregistrerOCR(q, d.ID, etat, "", texte)
		a.ocr.travail.Unlock()
		return
	}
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
