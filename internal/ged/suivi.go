package ged

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"organact/internal/demact"
	"organact/internal/store"
)

// Suivi de l'affichage. Organ'act ne calcule aucun délai : la référence est
// le menu « Actes affichables » de Dém'Act. Le cycle est
//   importé → affichable → affiché (date et mode),
// ou classé sans suite. Organ'act propose « affichable » quand les documents
// le montrent ; l'utilisateur confirme.

// Modes d'affichage d'un acte.
// ModeNotification : acte notifié à l'intéressé (décision individuelle), qui
// n'est pas publié dans le dossier public sauf choix explicite.
const ModeNotification = "notification"

var modesAffichage = map[string]bool{"affichage": true, "publication": true, ModeNotification: true}

// Proposition est un statut suggéré, avec sa raison.
type Proposition struct {
	Statut string `json:"statut"`
	Raison string `json:"raison"`
}

// Proposer suggère un statut pour un acte encore au statut « importé »,
// d'après son vote, l'état lu dans l'export Dém'Act et ses documents de
// suivi. Renvoie nil sans indice suffisant.
func Proposer(a *store.Acte, docs []store.Document) *Proposition {
	if a.Statut != store.StatutImporte || a.ArchiveLe != "" {
		return nil
	}
	var details struct {
		Vote *demact.Vote `json:"vote"`
	}
	_ = json.Unmarshal([]byte(a.Details), &details)
	if v := details.Vote; v != nil && v.Exprimes > 0 && v.Contre > v.Pour {
		return &Proposition{store.StatutSansSuite, fmt.Sprintf("rejeté en séance (%d pour, %d contre)", v.Pour, v.Contre)}
	}
	etat := strings.ToLower(a.EtatDemact)
	switch {
	case strings.Contains(etat, "sans suite"), strings.Contains(etat, "rectification non effectuée"):
		return &Proposition{store.StatutSansSuite, "export Dém'Act : " + a.EtatDemact}
	case strings.HasPrefix(etat, "validé"), strings.HasPrefix(etat, "exécutoire"):
		return &Proposition{store.StatutAffichable, "export Dém'Act : " + a.EtatDemact}
	}
	if !a.Transmissible {
		if a.Emetteur == string(demact.EmetteurCE) || (details.Vote != nil && details.Vote.Pour > details.Vote.Contre) {
			return &Proposition{store.StatutAffichable, "acte non transmissible, exécutoire dès sa signature"}
		}
		return nil
	}

	var recepisse bool
	accuses := map[string]bool{}
	validations := map[string]bool{}
	var bordereaux int
	for _, d := range docs {
		var info struct {
			Autorite string `json:"autorite"`
			Decision string `json:"decision"`
		}
		_ = json.Unmarshal([]byte(d.Details), &info)
		switch d.Role {
		case store.RoleRecepisse:
			recepisse = true
		case store.RoleAccuse:
			accuses[info.Autorite] = true
		case store.RoleBordereau:
			bordereaux++
			dec := strings.ToLower(info.Decision)
			if !strings.HasPrefix(dec, "validation") {
				return nil // rectification demandée, annulation… : à suivre dans Dém'Act
			}
			validations[info.Autorite] = true
		}
	}
	if a.Emetteur == string(demact.EmetteurCE) && recepisse {
		return &Proposition{store.StatutAffichable, "acte du chef d'établissement transmis (récépissé)"}
	}
	if bordereaux > 0 {
		for aut := range accuses {
			if !validations[aut] {
				return nil // une autorité n'a pas encore statué
			}
		}
		return &Proposition{store.StatutAffichable, "validé par l'autorité de contrôle (bordereau d'instruction)"}
	}
	return nil
}

// ChangeStatut décrit un changement de statut demandé par l'utilisateur.
type ChangeStatut struct {
	Actes  []int64 `json:"actes"`
	Statut string  `json:"statut"`
	Date   string  `json:"date"` // AAAA-MM-JJ, pour « affiché » (aujourd'hui si vide)
	Mode   string  `json:"mode"` // affichage, publication ou notification
}

// ChangerStatut applique un statut à un ou plusieurs actes.
func (g *GED) ChangerStatut(c ChangeStatut) error {
	switch c.Statut {
	case store.StatutImporte, store.StatutAffichable, store.StatutSansSuite:
	case store.StatutAffiche:
		if c.Date == "" {
			c.Date = time.Now().Format("2006-01-02")
		}
		if _, err := time.Parse("2006-01-02", c.Date); err != nil {
			return errors.New("date d'affichage invalide")
		}
		if c.Mode == "" {
			c.Mode = "affichage"
		}
		if !modesAffichage[c.Mode] {
			return fmt.Errorf("mode d'affichage inconnu : %s", c.Mode)
		}
	default:
		return fmt.Errorf("statut inconnu : %s", c.Statut)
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
			if c.Statut == store.StatutAffiche && a.Statut == store.StatutSansSuite {
				return fmt.Errorf("l'acte n° %s est classé sans suite : il ne doit pas être affiché", a.Numero)
			}
			a.Statut = c.Statut
			a.AfficheLe, a.AfficheMode = "", ""
			// Le choix de publier un acte notifié ne vaut que tant qu'il
			// reste affiché par notification.
			if c.Statut != store.StatutAffiche || c.Mode != ModeNotification {
				a.PublierNotifie = false
			}
			detail := "statut : " + c.Statut
			if c.Statut == store.StatutAffiche {
				a.AfficheLe, a.AfficheMode = c.Date, c.Mode
				detail += fmt.Sprintf(" (%s le %s)", c.Mode, c.Date)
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
}

// LigneAbsente est un acte de l'export qui n'est pas dans Organ'act.
type LigneAbsente struct {
	Annee  string `json:"annee"`
	Numero string `json:"numero"`
	Objet  string `json:"objet"`
	Etat   string `json:"etat"`
}

// ImporterExport lit un export CSV de Dém'Act : l'état de chaque acte connu
// est enregistré (il nourrit les propositions de statut) et les actes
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
					if err := store.UpdateActe(q, a); err != nil {
						return err
					}
					if err := store.Journaliser(q, "export_demact", a.ID, "état Dém'Act : "+l.Etat); err != nil {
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
