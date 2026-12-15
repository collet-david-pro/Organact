package ged

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"organact/internal/conversion"
	"organact/internal/pdftext"
	"organact/internal/store"
)

// Pièces jointes en attente : une pièce reçue avant son acte, ou dont l'acte
// n'est pas reconnu, est rangée dans le dossier « _Pièces jointes en
// attente » (dossier Actes). La page « Rattacher des PJ » la propose aux
// actes qui lui ressemblent (voir indices.go) ; l'utilisateur confirme.

// DossierPJAttente reçoit les pièces jointes en attente d'un acte.
const DossierPJAttente = "_Pièces jointes en attente"

// ResPJAttente : pièce jointe rangée en attente de son acte.
const ResPJAttente = "pj_en_attente"

// detailsAttente : ce qu'on garde de l'origine d'une pièce en attente.
type detailsAttente struct {
	// DossierOrigine : dossier d'où vient le fichier.
	DossierOrigine string `json:"dossierOrigine,omitempty"`
	// ActesDossier : actes importés du même dossier (indice « même dossier »).
	ActesDossier []int64 `json:"actesDossier,omitempty"`
}

// texteFichier lit le texte d'un PDF ("" pour les autres formats : la
// reconnaissance de texte s'en charge en arrière-plan).
func texteFichier(chemin string, data []byte) string {
	if !strings.EqualFold(filepath.Ext(chemin), ".pdf") {
		return ""
	}
	pages, err := pdftext.PagesFromBytes(data)
	if err != nil {
		return ""
	}
	var lignes []string
	for _, p := range pages {
		lignes = append(lignes, p...)
	}
	return strings.TrimSpace(strings.Join(lignes, "\n"))
}

// MettreEnAttente range un fichier parmi les pièces jointes en attente.
// actesDossier : actes importés du même dossier d'origine (indice pour le
// rapprochement).
func (g *GED) MettreEnAttente(chemin string, actesDossier []int64) Resultat {
	res := Resultat{Chemin: chemin}
	data, err := os.ReadFile(chemin)
	if err != nil {
		res.Statut, res.Message = ResErreur, err.Error()
		return res
	}
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	q := g.st.DB()
	if deja, err := store.DocumentsParEmpreinte(q, sha); err == nil && len(deja) > 0 {
		res.Statut = ResDejaPresent
		if a, _ := store.ActeParID(q, deja[0].ActeID); a != nil {
			res.ActeID, res.Message = a.ID, "ce fichier est déjà rangé avec l'acte n° "+a.Numero
		} else {
			res.Message = "ce fichier est déjà parmi les pièces en attente"
		}
		return res
	}
	dest, err := g.copier(data, filepath.Join(RacineActes, DossierPJAttente, nomSur(filepath.Base(chemin))))
	if err != nil {
		res.Statut, res.Message = ResErreur, err.Error()
		return res
	}
	libelle := strings.TrimSuffix(filepath.Base(chemin), filepath.Ext(chemin))
	details, _ := json.Marshal(detailsAttente{DossierOrigine: filepath.Dir(chemin), ActesDossier: actesDossier})
	err = g.st.Tx(func(q store.Q) error {
		if _, err := g.insererDocument(q, 0, store.RolePieceJointe, libelle, 0, dest, filepath.Base(chemin), sha, string(details), texteFichier(chemin, data)); err != nil {
			return err
		}
		return store.Journaliser(q, "piece_jointe", 0, "pièce jointe en attente de son acte : "+filepath.Base(chemin))
	})
	if err != nil {
		os.Remove(dest)
		res.Statut, res.Message = ResErreur, err.Error()
		return res
	}
	res.Statut, res.Message = ResPJAttente, "pièce jointe en attente de son acte (page « Rattacher des PJ »)"
	return res
}

// PieceEnAttente est une pièce jointe en attente, avec les actes qui lui
// ressemblent, du plus probable au moins probable.
type PieceEnAttente struct {
	Document     store.Document   `json:"document"`
	Nom          string           `json:"nom"`
	Texte        string           `json:"texte"`
	Propositions []ActeACompleter `json:"propositions"`
}

// PiecesEnAttente renvoie les pièces jointes en attente et leurs propositions.
func (g *GED) PiecesEnAttente() ([]PieceEnAttente, error) {
	q := g.st.DB()
	docs, err := store.PiecesEnAttente(q)
	if err != nil {
		return nil, err
	}
	out := make([]PieceEnAttente, 0, len(docs))
	for _, d := range docs {
		texte, _ := store.TexteDocument(q, d.ID)
		var det detailsAttente
		_ = json.Unmarshal([]byte(d.Details), &det)
		nom := d.NomOrigine
		if nom == "" {
			nom = filepath.Base(filepath.FromSlash(d.Chemin))
		}
		props, err := g.Proposer(PieceARapprocher{Texte: texte, Nom: nom, ActesDossier: det.ActesDossier}, 5)
		if err != nil {
			return nil, err
		}
		out = append(out, PieceEnAttente{Document: d, Nom: nom, Texte: texte, Propositions: props})
	}
	return out, nil
}

// RattacherPieceEnAttente range une pièce en attente avec un acte, à la
// suite de ses pièces jointes.
func (g *GED) RattacherPieceEnAttente(documentID, acteID int64) Resultat {
	q := g.st.DB()
	d, err := store.DocumentParID(q, documentID)
	if err != nil || d == nil || d.ActeID != 0 || d.Role != store.RolePieceJointe {
		return Resultat{Statut: ResErreur, Message: "pièce en attente introuvable"}
	}
	acte, err := store.ActeParID(q, acteID)
	if err != nil || acte == nil {
		return Resultat{Statut: ResErreur, Message: "acte introuvable"}
	}
	docs, err := store.DocumentsActe(q, acteID)
	if err != nil {
		return Resultat{Statut: ResErreur, Message: err.Error()}
	}
	ordre := 1
	for _, x := range docs {
		if x.Role == store.RolePieceJointe && x.Ordre >= ordre {
			ordre = x.Ordre + 1
		}
	}
	ext := strings.ToLower(filepath.Ext(d.Chemin))
	src := filepath.Join(g.root, filepath.FromSlash(d.Chemin))
	dest := cheminLibre(filepath.Join(g.root, filepath.FromSlash(acte.Dossier), fmt.Sprintf("PJ %d - %s%s", ordre, nomSur(d.Libelle), ext)))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return Resultat{Statut: ResErreur, Message: err.Error()}
	}
	if err := os.Rename(src, dest); err != nil {
		return Resultat{Statut: ResErreur, Message: err.Error()}
	}
	rel, _ := filepath.Rel(g.root, dest)
	err = g.st.Tx(func(q store.Q) error {
		if err := store.RattacherDocument(q, d.ID, acteID, filepath.ToSlash(rel), ordre); err != nil {
			return err
		}
		return store.Journaliser(q, "piece_jointe", acteID, "pièce jointe ajoutée (en attente jusque-là) : "+d.NomOrigine)
	})
	if err != nil {
		_ = os.Rename(dest, src)
		return Resultat{Statut: ResErreur, Message: err.Error()}
	}
	msg := fmt.Sprintf("pièce jointe n° %d de l'acte n° %s", ordre, acte.Numero)
	if conversion.Convertible(dest) {
		if _, moteur, err := g.ConvertirDocument(d.ID); err == nil {
			msg += ", convertie en PDF avec " + moteur
		}
	}
	_ = g.EcrireManifeste(acteID)
	return Resultat{Statut: ResPJ, ActeID: acteID, Message: msg}
}

// SupprimerPieceEnAttente retire une pièce en attente (le fichier d'origine,
// hors d'Organ'act, n'est pas touché).
func (g *GED) SupprimerPieceEnAttente(documentID int64) error {
	q := g.st.DB()
	d, err := store.DocumentParID(q, documentID)
	if err != nil || d == nil || d.ActeID != 0 || d.Role != store.RolePieceJointe {
		return errors.Join(errors.New("pièce en attente introuvable"), err)
	}
	abs := filepath.Join(g.root, filepath.FromSlash(d.Chemin))
	_ = os.Chmod(abs, 0o644)
	if err := os.Remove(abs); err != nil && !os.IsNotExist(err) {
		return err
	}
	return g.st.Tx(func(q store.Q) error {
		if err := store.SupprimerDocument(q, d.ID); err != nil {
			return err
		}
		return store.Journaliser(q, "retrait", 0, "pièce en attente supprimée : "+d.NomOrigine)
	})
}

// ActesDuDossier renvoie les actes dont le PDF a été importé depuis ce
// dossier (indice « même dossier » pour une pièce importée plus tard).
func (g *GED) ActesDuDossier(dossier string) []int64 {
	if dossier == "" {
		return nil
	}
	docs, err := store.DocumentsParDossierOrigine(g.st.DB(), dossier)
	if err != nil {
		return nil
	}
	var out []int64
	for _, d := range docs {
		if d.Role == store.RoleActe && d.ActeID != 0 {
			out = append(out, d.ActeID)
		}
	}
	return out
}
