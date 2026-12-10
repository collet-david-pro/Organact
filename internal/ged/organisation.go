package ged

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"organact/internal/pdftext"
	"organact/internal/store"
)

// ---------------------------------------------------------------------------
// Notes

// ModifierNotes enregistre les notes libres d'un acte.
func (g *GED) ModifierNotes(acteID int64, notes string) error {
	err := g.st.Tx(func(q store.Q) error {
		a, err := store.ActeParID(q, acteID)
		if err != nil || a == nil {
			return errors.Join(errors.New("acte introuvable"), err)
		}
		a.Notes = strings.TrimSpace(notes)
		return store.UpdateActe(q, a)
	})
	if err == nil {
		_ = g.EcrireManifeste(acteID)
	}
	return err
}

// ---------------------------------------------------------------------------
// Pièces partagées

// lierPJ rattache à acte une pièce jointe d'un autre acte, sans copie, avec
// ses versions dérivées (PDF converti, copie signée).
func (g *GED) lierPJ(acte *store.Acte, pj *store.Document, ordre int) Resultat {
	proprietaire, _ := store.ActeParID(g.st.DB(), pj.ActeID)
	err := g.st.Tx(func(q store.Q) error {
		if err := store.LierDocument(q, pj.ID, acte.ID, ordre); err != nil {
			return err
		}
		docs, err := store.DocumentsActe(q, pj.ActeID)
		if err != nil {
			return err
		}
		for _, d := range docs {
			if d.Role == store.RoleDerive && sourceDe(d) == pj.ID {
				if err := store.LierDocument(q, d.ID, acte.ID, ordre); err != nil {
					return err
				}
			}
		}
		return store.Journaliser(q, "piece_jointe", acte.ID, "pièce jointe partagée avec l'acte "+refActe(proprietaire)+" : "+path.Base(pj.Chemin))
	})
	if err != nil {
		return Resultat{Statut: ResErreur, Message: err.Error()}
	}
	_ = g.EcrireManifeste(acte.ID)
	return Resultat{Statut: ResPJ, ActeID: acte.ID,
		Message: fmt.Sprintf("pièce jointe n° %d : déjà rangée avec l'acte %s, rattachée sans copie", ordre, refActe(proprietaire))}
}

func sourceDe(d store.Document) int64 {
	var info struct {
		Source int64 `json:"source"`
	}
	_ = json.Unmarshal([]byte(d.Details), &info)
	return info.Source
}

func refActe(a *store.Acte) string {
	if a == nil {
		return "?"
	}
	return "n° " + a.Numero + " (" + a.Annee + ")"
}

// ---------------------------------------------------------------------------
// Retrait, corbeille et remplacement

// dossierCorbeille est le dossier des fichiers retirés, dans le dossier technique.
const dossierCorbeille = "corbeille"

// RetirerDocument retire un document d'un acte :
//   - document partagé depuis un autre acte : seul le rattachement est retiré ;
//   - document de l'acte, partagé avec d'autres : il est confié au premier
//     d'entre eux (fichier déplacé dans son dossier) ;
//   - sinon : le fichier va dans la corbeille, d'où il peut être restauré.
//
// Ses versions dérivées (PDF converti, copie signée) suivent le même chemin.
func (g *GED) RetirerDocument(acteID, documentID int64) error {
	q := g.st.DB()
	docs, err := store.DocumentsActe(q, acteID)
	if err != nil {
		return err
	}
	var cible *store.Document
	for i := range docs {
		if docs[i].ID == documentID {
			cible = &docs[i]
		}
	}
	if cible == nil {
		return errors.New("document introuvable pour cet acte")
	}
	if cible.Role == store.RoleActe {
		return errors.New("le PDF de l'acte lui-même ne peut pas être retiré")
	}
	aRetirer := []store.Document{*cible}
	for _, d := range docs {
		if d.Role == store.RoleDerive && sourceDe(d) == cible.ID {
			aRetirer = append(aRetirer, d)
		}
	}
	for _, d := range aRetirer {
		var err error
		switch {
		case d.Lie:
			err = store.DelierDocument(q, d.ID, acteID)
		default:
			err = g.retirerProprietaire(acteID, d)
		}
		if err != nil {
			return err
		}
	}
	_ = store.Journaliser(q, "retrait", acteID, "document retiré : "+path.Base(cible.Chemin))
	_ = g.EcrireManifeste(acteID)
	return nil
}

func (g *GED) retirerProprietaire(acteID int64, d store.Document) error {
	q := g.st.DB()
	lies, err := store.ActesLies(q, d.ID)
	if err != nil {
		return err
	}
	if len(lies) > 0 {
		// Le document reste utile à un autre acte : il change de propriétaire.
		autre, err := store.ActeParID(q, lies[0])
		if err != nil || autre == nil {
			return errors.Join(errors.New("acte lié introuvable"), err)
		}
		dest := cheminLibre(filepath.Join(g.root, filepath.FromSlash(autre.Dossier), path.Base(d.Chemin)))
		if err := os.Rename(filepath.Join(g.root, filepath.FromSlash(d.Chemin)), dest); err != nil {
			return err
		}
		rel, _ := filepath.Rel(g.root, dest)
		if err := g.st.Tx(func(q store.Q) error {
			if err := store.DeplacerDocument(q, d.ID, autre.ID, filepath.ToSlash(rel)); err != nil {
				return err
			}
			return store.DelierDocument(q, d.ID, autre.ID)
		}); err != nil {
			return err
		}
		_ = g.EcrireManifeste(autre.ID)
		return nil
	}

	// Corbeille : organact_donnees/corbeille/<horodatage>-<id>/<nom>.
	sousDossier := time.Now().Format("20060102-150405") + fmt.Sprintf("-%d", d.ID)
	rel := path.Join(store.DataDir, dossierCorbeille, sousDossier, path.Base(d.Chemin))
	abs := filepath.Join(g.root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(g.root, filepath.FromSlash(d.Chemin)), abs); err != nil {
		return fmt.Errorf("retrait impossible (le fichier est-il ouvert ?) : %w", err)
	}
	ligne, _ := json.Marshal(d)
	return g.st.Tx(func(q store.Q) error {
		if err := store.InsertCorbeille(q, &store.ElementCorbeille{ActeID: acteID, Libelle: libelleDocument(d), CheminOrigine: d.Chemin,
			CheminCorbeille: rel, Document: string(ligne)}); err != nil {
			return err
		}
		return store.SupprimerDocument(q, d.ID)
	})
}

func libelleDocument(d store.Document) string {
	if d.Libelle != "" && d.Role != store.RoleActe {
		return d.Libelle
	}
	return path.Base(d.Chemin)
}

// ListeCorbeille renvoie les documents retirés.
func (g *GED) ListeCorbeille() ([]store.ElementCorbeille, error) {
	return store.ListeCorbeille(g.st.DB())
}

// RestaurerCorbeille remet un document retiré à sa place, avec son acte.
func (g *GED) RestaurerCorbeille(id int64) error {
	q := g.st.DB()
	liste, err := store.ListeCorbeille(q)
	if err != nil {
		return err
	}
	var e *store.ElementCorbeille
	for i := range liste {
		if liste[i].ID == id {
			e = &liste[i]
		}
	}
	if e == nil {
		return errors.New("élément introuvable dans la corbeille")
	}
	var d store.Document
	if err := json.Unmarshal([]byte(e.Document), &d); err != nil {
		return err
	}
	acte, err := store.ActeParID(q, e.ActeID)
	if err != nil || acte == nil {
		return errors.Join(errors.New("l'acte de ce document n'existe plus"), err)
	}
	// L'acte a pu changer de dossier (catégorie) depuis le retrait.
	dest := cheminLibre(filepath.Join(g.root, filepath.FromSlash(acte.Dossier), path.Base(e.CheminOrigine)))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	src := filepath.Join(g.root, filepath.FromSlash(e.CheminCorbeille))
	if err := os.Rename(src, dest); err != nil {
		return err
	}
	_ = os.Remove(filepath.Dir(src))
	texte := ""
	if strings.EqualFold(filepath.Ext(dest), ".pdf") {
		if lignes, err := pdftext.Lines(dest); err == nil {
			texte = strings.Join(lignes, "\n")
		}
	}
	err = g.st.Tx(func(q store.Q) error {
		rel, _ := filepath.Rel(g.root, dest)
		d.ID, d.ActeID, d.Chemin, d.Lie = 0, acte.ID, filepath.ToSlash(rel), false
		if err := store.InsertDocument(q, &d, texte); err != nil {
			return err
		}
		if err := store.SupprimerElementCorbeille(q, id); err != nil {
			return err
		}
		return store.Journaliser(q, "restauration", acte.ID, "document restauré : "+path.Base(dest))
	})
	if err == nil {
		_ = g.EcrireManifeste(acte.ID)
	}
	return err
}

// ViderCorbeille supprime définitivement les documents retirés.
func (g *GED) ViderCorbeille() error {
	liste, err := store.ListeCorbeille(g.st.DB())
	if err != nil {
		return err
	}
	for _, e := range liste {
		abs := filepath.Join(g.root, filepath.FromSlash(e.CheminCorbeille))
		_ = os.Chmod(abs, 0o644)
		_ = os.Remove(abs)
		_ = os.Remove(filepath.Dir(abs))
		if err := store.SupprimerElementCorbeille(g.st.DB(), e.ID); err != nil {
			return err
		}
	}
	return store.Journaliser(g.st.DB(), "corbeille", 0, fmt.Sprintf("corbeille vidée (%d document(s))", len(liste)))
}

// RemplacerPieceJointe remplace une pièce jointe par un autre fichier, au
// même rang ; l'ancienne va dans la corbeille.
func (g *GED) RemplacerPieceJointe(acteID, documentID int64, chemin string) Resultat {
	q := g.st.DB()
	acte, err := store.ActeParID(q, acteID)
	if err != nil || acte == nil {
		return Resultat{Chemin: chemin, Statut: ResErreur, Message: "acte introuvable"}
	}
	d, err := store.DocumentParID(q, documentID)
	if err != nil || d == nil || d.Role != store.RolePieceJointe {
		return Resultat{Chemin: chemin, Statut: ResErreur, Message: "pièce jointe introuvable"}
	}
	ordre := d.Ordre
	if lies, _ := store.DocumentsActe(q, acteID); lies != nil {
		for _, x := range lies {
			if x.ID == documentID {
				ordre = x.Ordre // rang dans cet acte (pièce partagée)
			}
		}
	}
	if _, err := os.Stat(chemin); err != nil {
		return Resultat{Chemin: chemin, Statut: ResErreur, Message: err.Error()}
	}
	if err := g.RetirerDocument(acteID, documentID); err != nil {
		return Resultat{Chemin: chemin, Statut: ResErreur, Message: err.Error()}
	}
	r := g.ajouterPJ(acte, chemin, ordre)
	r.Chemin = chemin
	if r.Statut == ResPJ {
		r.Message = fmt.Sprintf("pièce jointe n° %d remplacée (l'ancienne est dans la corbeille)", ordre)
		if d.Publique {
			// La nouvelle pièce reste publique, comme celle qu'elle remplace,
			// dans sa version la plus récente (version PDF d'un document Word).
			if docs, err := store.DocumentsActe(q, acteID); err == nil {
				for _, x := range docs {
					if x.Role == store.RolePieceJointe && x.Ordre == ordre {
						if v, err := store.DerniereVersion(q, x.ID); err == nil {
							_ = store.DefinirPublique(q, v, true)
						}
					}
				}
			}
		}
	}
	_ = g.EcrireManifeste(acteID)
	return r
}

// ---------------------------------------------------------------------------
// Procès-verbal d'une séance et versement aux archives

// JoindrePV range le procès-verbal d'une séance (simple document de la GED)
// dans Actes/<année>/_Séances/.
func (g *GED) JoindrePV(seanceID int64, chemin string) error {
	q := g.st.DB()
	s, err := store.SeanceParID(q, seanceID)
	if err != nil || s == nil {
		return errors.Join(errors.New("séance introuvable"), err)
	}
	data, err := os.ReadFile(chemin)
	if err != nil {
		return err
	}
	nom := fmt.Sprintf("PV %s - séance %d%s", s.Emetteur, s.Numero, strings.ToLower(filepath.Ext(chemin)))
	if s.ReunieLe != "" {
		nom = fmt.Sprintf("PV %s - séance %d du %s%s", s.Emetteur, s.Numero, s.ReunieLe, strings.ToLower(filepath.Ext(chemin)))
	}
	dest, err := g.copier(data, path.Join(RacineActes, s.Annee, "_Séances", nom))
	if err != nil {
		return err
	}
	texte := ""
	if strings.EqualFold(filepath.Ext(dest), ".pdf") {
		if lignes, err := pdftext.Lines(dest); err == nil {
			texte = strings.Join(lignes, "\n")
		}
	}
	sum := sha256Hex(data)
	err = g.st.Tx(func(q store.Q) error {
		d := &store.Document{SeanceID: seanceID, Role: store.RolePV, Libelle: "Procès-verbal"}
		if err := g.completerDocument(d, dest, filepath.Base(chemin), sum, "{}"); err != nil {
			return err
		}
		if err := store.InsertDocument(q, d, texte); err != nil {
			return err
		}
		return store.Journaliser(q, "pv", 0, fmt.Sprintf("procès-verbal joint à la séance %d (%s)", s.Numero, s.Annee))
	})
	if err != nil {
		os.Remove(dest)
	}
	return err
}

// MarquerVerses note le versement d'actes aux archives départementales
// (date vide : annule le versement).
func (g *GED) MarquerVerses(ids []int64, date string) error {
	if date != "" {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return errors.New("date de versement invalide")
		}
	}
	return g.st.Tx(func(q store.Q) error {
		for _, id := range ids {
			a, err := store.ActeParID(q, id)
			if err != nil || a == nil {
				return errors.Join(fmt.Errorf("acte %d introuvable", id), err)
			}
			a.VerseLe = date
			if err := store.UpdateActe(q, a); err != nil {
				return err
			}
			detail := "versé aux archives le " + date
			if date == "" {
				detail = "versement aux archives annulé"
			}
			if err := store.Journaliser(q, "archives", id, detail); err != nil {
				return err
			}
		}
		return nil
	})
}
