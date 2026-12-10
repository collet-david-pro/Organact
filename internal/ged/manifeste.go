package ged

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"

	"organact/internal/store"
)

// NomManifeste est le fichier écrit dans le dossier de chaque acte. Il
// reprend ce que le PDF ne dit pas (catégorie, pièces jointes, suivi) : la
// base pourra être reconstruite à partir du dossier de stockage si elle est
// perdue.
const NomManifeste = "acte.json"

// Manifeste est le contenu de acte.json.
type Manifeste struct {
	Version   int                 `json:"version"`
	Acte      ManifesteActe       `json:"acte"`
	Documents []ManifesteDocument `json:"documents"`
}

type ManifesteActe struct {
	UAI         string `json:"uai"`
	Annee       string `json:"annee"`
	Numero      string `json:"numero"`
	Objet       string `json:"objet"`
	Categorie   string `json:"categorie"`
	Statut      string `json:"statut"`
	AfficheLe   string `json:"afficheLe,omitempty"`
	AfficheMode string `json:"afficheMode,omitempty"`
	Notes       string `json:"notes,omitempty"`
	// PublierNotifie : acte notifié publié quand même dans le dossier public.
	PublierNotifie bool `json:"publierNotifie,omitempty"`
	// PJIndisponible : pièces jointes manquantes signalées non disponibles.
	PJIndisponible bool `json:"pjIndisponible,omitempty"`
	// Acte archivé (remplacé, plus en vigueur) : date et raison.
	ArchiveLe    string `json:"archiveLe,omitempty"`
	ArchiveMotif string `json:"archiveMotif,omitempty"`
}

type ManifesteDocument struct {
	Fichier    string `json:"fichier"` // nom dans le dossier de l'acte
	Role       string `json:"role"`
	Libelle    string `json:"libelle"`
	Ordre      int    `json:"ordre"`
	SHA256     string `json:"sha256"`
	NomOrigine string `json:"nomOrigine"`
	Publique   bool   `json:"publique,omitempty"` // version de pièce jointe copiée dans le dossier public
}

// EcrireManifeste (ré)écrit le acte.json d'un acte. Écriture atomique : un
// fichier temporaire est renommé, jamais de manifeste à moitié écrit.
func (g *GED) EcrireManifeste(acteID int64) error {
	q := g.st.DB()
	acte, err := store.ActeParID(q, acteID)
	if err != nil || acte == nil || acte.Dossier == "" {
		return err
	}
	docs, err := store.DocumentsActe(q, acteID)
	if err != nil {
		return err
	}
	categorie := ""
	if acte.CategorieID != 0 {
		cats, _ := store.Categories(q)
		for _, c := range cats {
			if c.ID == acte.CategorieID {
				categorie = c.Nom
			}
		}
	}
	m := Manifeste{
		Version: 1,
		Acte: ManifesteActe{UAI: acte.UAI, Annee: acte.Annee, Numero: acte.Numero, Objet: acte.Objet, Categorie: categorie,
			Statut: acte.Statut, AfficheLe: acte.AfficheLe, AfficheMode: acte.AfficheMode, Notes: acte.Notes,
			PublierNotifie: acte.PublierNotifie, PJIndisponible: acte.PJIndisponible, ArchiveLe: acte.ArchiveLe, ArchiveMotif: acte.ArchiveMotif},
		Documents: []ManifesteDocument{},
	}
	for _, d := range docs {
		m.Documents = append(m.Documents, ManifesteDocument{Fichier: path.Base(d.Chemin), Role: d.Role, Libelle: d.Libelle,
			Ordre: d.Ordre, SHA256: d.SHA256, NomOrigine: d.NomOrigine, Publique: d.Publique})
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Join(g.root, filepath.FromSlash(acte.Dossier))
	tmp := filepath.Join(dir, NomManifeste+".tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, NomManifeste))
}
