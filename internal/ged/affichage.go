package ged

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"

	"organact/internal/demact"
	"organact/internal/store"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Affichage des actes. Un acte déposé est affiché ; sa date d'affichage,
// qui est celle à laquelle il devient exécutoire, est calculée :
//   - acte non transmis : date de l'acte ;
//   - acte transmis : date de l'acte + 15 jours ;
//   - budget initial : date de l'acte + 30 jours.
// La date de l'acte est celle de la séance (CA, CP) ; pour un acte du chef
// d'établissement, celle de sa validation (récépissé de transmission), à
// défaut sa date d'import. L'acte rejoint le dossier public à cette date.
// Le calcul se désactive dans les Paramètres : l'acte est alors affiché à
// sa date d'import. Un acte rejeté en séance est classé sans suite
// (archivé), jamais affiché.

const cleCalculAffichage = "affichage_calcule"

// Délais avant l'affichage, en jours.
const (
	DelaiTransmis      = 15
	DelaiBudgetInitial = 30
)

// MotifSansSuite est le motif d'archivage d'un acte classé sans suite.
const MotifSansSuite = "classé sans suite"

const iso = "2006-01-02"

// CalculAffichage dit si la date d'affichage est calculée (réglage actif
// par défaut).
func (g *GED) CalculAffichage() bool {
	return calculActif(g.st.DB())
}

// calculActif lit le réglage dans q (base ou transaction en cours : la base
// n'a qu'une connexion).
func calculActif(q store.Q) bool {
	v, _ := store.Parametre(q, cleCalculAffichage, "1")
	return v != "0"
}

// DefinirCalculAffichage active ou coupe le calcul de la date d'affichage.
// Les actes déjà présents gardent leur date.
func (g *GED) DefinirCalculAffichage(actif bool) error {
	v := "0"
	if actif {
		v = "1"
	}
	return store.SetParametre(g.st.DB(), cleCalculAffichage, v)
}

// dateFr écrit une date AAAA-MM-JJ en JJ/MM/AAAA.
func dateFr(d string) string {
	if t, err := time.Parse(iso, d); err == nil {
		return t.Format("02/01/2006")
	}
	return d
}

// estBudgetInitial reconnaît l'acte du budget initial d'après son objet.
func estBudgetInitial(objet string) bool {
	return strings.Contains(sansAccent(strings.ToLower(objet)), "budget initial")
}

// sansAccent retire les accents (transformation propre à chaque appel : une
// chaîne de transformation n'est pas sûre en accès concurrent).
func sansAccent(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, s)
	if err != nil {
		return s
	}
	return out
}

// calculAffichage renvoie la date d'affichage d'un acte et son explication,
// d'après la date de séance ou, à défaut, de validation (AAAA-MM-JJ). ok est
// faux quand aucune de ces dates n'est connue.
func calculAffichage(a *store.Acte, reunieLe, validation string) (date, raison string, ok bool) {
	base, origine := reunieLe, "séance du "
	if base == "" {
		base, origine = validation, "validation du "
	}
	t, err := time.Parse(iso, base)
	if err != nil {
		return "", "", false
	}
	origine += dateFr(base)
	switch {
	case estBudgetInitial(a.Objet):
		t = t.AddDate(0, 0, DelaiBudgetInitial)
		raison = fmt.Sprintf("%s + %d jours (budget initial)", origine, DelaiBudgetInitial)
	case a.Transmissible:
		t = t.AddDate(0, 0, DelaiTransmis)
		raison = fmt.Sprintf("%s + %d jours (acte transmis)", origine, DelaiTransmis)
	default:
		raison = origine + " (acte non transmis)"
	}
	return t.Format(iso), raison, true
}

// rejete dit si l'acte a été rejeté en séance (plus de voix contre que pour).
func rejete(a *store.Acte) (bool, string) {
	var details struct {
		Vote *demact.Vote `json:"vote"`
	}
	_ = json.Unmarshal([]byte(a.Details), &details)
	if v := details.Vote; v != nil && v.Exprimes > 0 && v.Contre > v.Pour {
		return true, fmt.Sprintf("rejeté en séance : %d pour, %d contre", v.Pour, v.Contre)
	}
	return false, ""
}

// dateValidation lit la date de validation dans le récépissé de
// transmission d'un acte ("" : inconnue).
func dateValidation(docs []store.Document) string {
	for _, d := range docs {
		if d.Role != store.RoleRecepisse {
			continue
		}
		var info struct {
			DateValidation string `json:"dateValidation"`
		}
		_ = json.Unmarshal([]byte(d.Details), &info)
		if info.DateValidation != "" {
			return info.DateValidation
		}
	}
	return ""
}

// dateSeance renvoie la date de réunion de la séance d'un acte ("" : aucune).
func dateSeance(q store.Q, a *store.Acte) string {
	if a.SeanceID == 0 {
		return ""
	}
	s, err := store.SeanceParID(q, a.SeanceID)
	if err != nil || s == nil {
		return ""
	}
	return s.ReunieLe
}

// dateImport renvoie la date d'import d'un acte (aujourd'hui pour un acte
// pas encore enregistré).
func dateImport(a *store.Acte) string {
	if len(a.CreeLe) >= 10 {
		return a.CreeLe[:10]
	}
	return time.Now().Format(iso)
}

// afficherAuDepot affiche un acte qui vient d'être déposé : date calculée
// (ou date d'import si le calcul est coupé), ou classement sans suite s'il
// a été rejeté en séance. Rien ne change pour un acte déjà affiché ou
// archivé.
func (g *GED) afficherAuDepot(q store.Q, a *store.Acte, reunieLe string) {
	if a.AfficheLe != "" || a.ArchiveLe != "" {
		return
	}
	g.afficher(q, a, reunieLe, true)
}

// afficher donne à un acte sa date d'affichage ; avec controlerVote, un acte
// rejeté en séance est classé sans suite à la place.
func (g *GED) afficher(q store.Q, a *store.Acte, reunieLe string, controlerVote bool) {
	a.Statut = store.StatutAffiche
	if ko, raison := rejete(a); ko && controlerVote {
		a.ArchiveLe, a.ArchiveMotif = time.Now().Format(iso), MotifSansSuite+" ("+raison+")"
		a.AfficheMode, a.AfficheCalcul, a.PublierNotifie = "", "", false
		return
	}
	if a.AfficheMode == "" {
		a.AfficheMode = "affichage"
	}
	a.AfficheLe, a.AfficheCalcul = dateImport(a), ""
	if !calculActif(q) {
		return
	}
	var docs []store.Document
	if a.ID != 0 {
		docs, _ = store.DocumentsActe(q, a.ID)
	}
	if d, raison, ok := calculAffichage(a, reunieLe, dateValidation(docs)); ok {
		a.AfficheLe, a.AfficheCalcul = d, raison
	} else {
		a.AfficheCalcul = "date d'import (aucune date de séance ni de validation)"
	}
}

// recalculerAffichage met à jour une date d'affichage calculée quand un
// document apporte une date plus juste (récépissé d'un acte du chef
// d'établissement). Une date saisie, ou un acte archivé, ne change pas.
func (g *GED) recalculerAffichage(acteID int64) error {
	if !g.CalculAffichage() {
		return nil
	}
	return g.st.Tx(func(q store.Q) error {
		a, err := store.ActeParID(q, acteID)
		if err != nil || a == nil || a.ArchiveLe != "" || a.AfficheCalcul == "" {
			return err
		}
		docs, err := store.DocumentsActe(q, acteID)
		if err != nil {
			return err
		}
		d, raison, ok := calculAffichage(a, dateSeance(q, a), dateValidation(docs))
		if !ok || (d == a.AfficheLe && raison == a.AfficheCalcul) {
			return nil
		}
		a.AfficheLe, a.AfficheCalcul = d, raison
		if err := store.UpdateActe(q, a); err != nil {
			return err
		}
		return store.Journaliser(q, "statut", acteID, "date d'affichage recalculée : "+dateFr(d)+" ("+raison+")")
	})
}

// dateAffichageCalculee calcule la date d'affichage d'un acte à la demande
// (bouton « Recalculer »), même si le réglage est coupé : date d'import à
// défaut de date de séance ou de validation.
func dateAffichageCalculee(q store.Q, a *store.Acte) (date, raison string, err error) {
	docs, err := store.DocumentsActe(q, a.ID)
	if err != nil {
		return "", "", err
	}
	if d, r, ok := calculAffichage(a, dateSeance(q, a), dateValidation(docs)); ok {
		return d, r, nil
	}
	return dateImport(a), "date d'import (aucune date de séance ni de validation)", nil
}

// AVenir dit si la date d'affichage d'un acte n'est pas encore arrivée.
func AVenir(a *store.Acte, aujourdhui time.Time) bool {
	return a.AfficheLe > aujourdhui.Format(iso)
}
