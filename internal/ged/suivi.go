package ged

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"organact/internal/demact"
	"organact/internal/store"
)

// Suivi de l'affichage : un acte est affiché dès son dépôt, à une date
// calculée (voir affichage.go), ou archivé. La date et le mode d'affichage
// se modifient à la main sur la fiche ; une date saisie n'est plus
// recalculée, sauf demande expresse.

// Modes d'affichage d'un acte.
// ModeNotification : acte notifié à l'intéressé (décision individuelle), qui
// n'est pas publié dans le dossier public sauf choix explicite.
const ModeNotification = "notification"

var modesAffichage = map[string]bool{"affichage": true, "publication": true, ModeNotification: true}

// ChangeStatut décrit une modification de l'affichage demandée par
// l'utilisateur.
type ChangeStatut struct {
	Actes []int64 `json:"actes"`
	// Statut : « affiche » (seul statut, gardé pour compatibilité ; vide
	// vaut « affiche »).
	Statut string `json:"statut"`
	Date   string `json:"date"` // AAAA-MM-JJ (aujourd'hui si vide)
	Mode   string `json:"mode"` // affichage, publication ou notification (vide : inchangé)
	// Calculer : la date est recalculée (séance, délais) au lieu d'être saisie.
	Calculer bool `json:"calculer"`
}

// ChangerStatut modifie la date ou le mode d'affichage d'un ou plusieurs
// actes.
func (g *GED) ChangerStatut(c ChangeStatut) error {
	if c.Statut != "" && c.Statut != store.StatutAffiche {
		return fmt.Errorf("statut inconnu : %s (un acte est affiché ou archivé)", c.Statut)
	}
	if !c.Calculer {
		if c.Date == "" {
			c.Date = time.Now().Format(iso)
		}
		if _, err := time.Parse(iso, c.Date); err != nil {
			return errors.New("date d'affichage invalide")
		}
	}
	if c.Mode != "" && !modesAffichage[c.Mode] {
		return fmt.Errorf("mode d'affichage inconnu : %s", c.Mode)
	}
	err := g.st.Tx(func(q store.Q) error {
		for _, id := range c.Actes {
			a, err := store.ActeParID(q, id)
			if err != nil {
				return err
			}
			if a == nil {
				return fmt.Errorf("acte %d introuvable", id)
			}
			a.Statut = store.StatutAffiche
			if c.Calculer {
				if a.AfficheLe, a.AfficheCalcul, err = dateAffichageCalculee(q, a); err != nil {
					return err
				}
			} else {
				a.AfficheLe, a.AfficheCalcul = c.Date, ""
			}
			if c.Mode != "" {
				a.AfficheMode = c.Mode
			}
			if a.AfficheMode == "" {
				a.AfficheMode = "affichage"
			}
			// Le choix de publier un acte notifié ne vaut que tant qu'il
			// reste affiché par notification.
			if a.AfficheMode != ModeNotification {
				a.PublierNotifie = false
			}
			detail := fmt.Sprintf("affichage : %s le %s", a.AfficheMode, dateFr(a.AfficheLe))
			if a.AfficheCalcul != "" {
				detail += " (" + a.AfficheCalcul + ")"
			}
			if err := store.UpdateActe(q, a); err != nil {
				return err
			}
			if err := store.Journaliser(q, "statut", id, detail); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, id := range c.Actes {
		_ = g.EcrireManifeste(id)
	}
	return nil
}

// RapportExport rend compte de l'import d'un export CSV de Dém'Act.
type RapportExport struct {
	Lignes   int            `json:"lignes"`
	MisAJour int            `json:"misAJour"` // actes dont l'état Dém'Act a été enregistré
	Absents  []LigneAbsente `json:"absents"`  // actes connus de Dém'Act, absents d'Organ'act
	Ambigus  int            `json:"ambigus"`  // même numéro dans plusieurs établissements
	// SansSuite : actes classés sans suite dans Dém'Act, archivés à l'import.
	SansSuite int `json:"sansSuite"`
}

// etatSansSuite reconnaît un état Dém'Act de classement sans suite.
func etatSansSuite(etat string) bool {
	e := strings.ToLower(etat)
	return strings.Contains(e, "sans suite") || strings.Contains(e, "rectification non effectuée")
}

// LigneAbsente est un acte de l'export qui n'est pas dans Organ'act.
type LigneAbsente struct {
	Annee  string `json:"annee"`
	Numero string `json:"numero"`
	Objet  string `json:"objet"`
	Etat   string `json:"etat"`
}

// ImporterExport lit un export CSV de Dém'Act : l'état de chaque acte connu
// est enregistré (un acte classé sans suite est archivé) et les actes
// absents d'Organ'act sont listés. L'année scolaire, absente de l'export,
// se déduit de la date (une année scolaire commence le 1er septembre).
func (g *GED) ImporterExport(chemin string) (*RapportExport, error) {
	f, err := os.Open(chemin)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	lignes, err := demact.ParseExport(f)
	if err != nil {
		return nil, err
	}
	etabs, err := store.Etablissements(g.st.DB())
	if err != nil {
		return nil, err
	}
	r := &RapportExport{Lignes: len(lignes), Absents: []LigneAbsente{}}
	err = g.st.Tx(func(q store.Q) error {
		for _, l := range lignes {
			annee := AnneeScolaire(l.Date)
			if annee == "" || l.Numero == "" {
				continue
			}
			var trouves []*store.Acte
			for _, e := range etabs {
				a, err := store.ActeParRef(q, e.UAI, annee, l.Numero)
				if err != nil {
					return err
				}
				if a != nil {
					trouves = append(trouves, a)
				}
			}
			switch len(trouves) {
			case 0:
				r.Absents = append(r.Absents, LigneAbsente{annee, l.Numero, l.Objet, l.Etat})
			case 1:
				a := trouves[0]
				if a.EtatDemact != l.Etat {
					a.EtatDemact = l.Etat
					detail := "état Dém'Act : " + l.Etat
					// Un acte classé sans suite dans Dém'Act est archivé.
					if etatSansSuite(l.Etat) && a.ArchiveLe == "" {
						a.ArchiveLe = time.Now().Format(iso)
						a.ArchiveMotif = MotifSansSuite + " (export Dém'Act : " + l.Etat + ")"
						detail += " ; acte archivé : " + a.ArchiveMotif
						r.SansSuite++
					}
					if err := store.UpdateActe(q, a); err != nil {
						return err
					}
					if err := store.Journaliser(q, "export_demact", a.ID, detail); err != nil {
						return err
					}
				}
				r.MisAJour++
			default:
				r.Ambigus++
			}
		}
		return nil
	})
	return r, err
}

// AnneeScolaire renvoie l'année scolaire d'une date (« 2025-2026 » pour le
// 15/03/2026 comme pour le 15/09/2025), ou "" pour une date nulle.
func AnneeScolaire(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	y := t.Year()
	if t.Month() < time.September {
		y--
	}
	return fmt.Sprintf("%d-%d", y, y+1)
}
