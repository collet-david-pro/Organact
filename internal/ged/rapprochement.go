package ged

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"organact/internal/store"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Pièces jointes à rattacher : un fichier reçu à part (scan, photo, PDF) est
// rapproché des actes auxquels il manque une pièce jointe, d'après les
// caractéristiques qu'il partage avec eux (voir indices.go).

// DefinirPJIndisponible signale (ou non) que les pièces jointes annoncées
// d'un acte ne seront pas fournies : il ne figure plus parmi les actes à
// compléter.
func (g *GED) DefinirPJIndisponible(acteID int64, indisponible bool) error {
	err := g.st.Tx(func(q store.Q) error {
		a, err := store.ActeParID(q, acteID)
		if err != nil || a == nil {
			return errors.Join(errors.New("acte introuvable"), err)
		}
		a.PJIndisponible = indisponible
		if err := store.UpdateActe(q, a); err != nil {
			return err
		}
		detail := "pièces jointes manquantes signalées comme non disponibles"
		if !indisponible {
			detail = "pièces jointes manquantes de nouveau attendues"
		}
		return store.Journaliser(q, "piece_jointe", acteID, detail)
	})
	if err == nil {
		_ = g.EcrireManifeste(acteID)
	}
	return err
}

// ArchiverActe archive un acte remplacé ou qui n'est plus en vigueur (motif
// obligatoire), ou le remet en vigueur (archiver faux). Un acte archivé est
// retiré du dossier public, des listes et des rappels ; il reste consultable
// avec ses documents.
func (g *GED) ArchiverActe(acteID int64, archiver bool, motif string) error {
	return g.ArchiverActes([]int64{acteID}, archiver, motif)
}

// ArchiverActes archive (ou remet en vigueur) plusieurs actes d'un coup,
// avec le même motif : tout ou rien.
func (g *GED) ArchiverActes(ids []int64, archiver bool, motif string) error {
	motif = strings.TrimSpace(motif)
	if archiver && motif == "" {
		return errors.New("indiquez pourquoi l'acte est archivé")
	}
	date := time.Now().Format("2006-01-02")
	err := g.st.Tx(func(q store.Q) error {
		for _, id := range ids {
			a, err := store.ActeParID(q, id)
			if err != nil {
				return err
			}
			if a == nil {
				return fmt.Errorf("acte %d introuvable", id)
			}
			detail := "acte remis en vigueur"
			if archiver {
				if a.ArchiveLe != "" {
					continue // déjà archivé : sa date et son motif sont gardés
				}
				a.ArchiveLe, a.ArchiveMotif = date, motif
				detail = "acte archivé : " + motif
			} else {
				if a.ArchiveLe == "" {
					continue
				}
				a.ArchiveLe, a.ArchiveMotif = "", ""
				// Un acte classé sans suite n'a jamais été affiché : il
				// reçoit sa date d'affichage en revenant en vigueur.
				if a.AfficheLe == "" {
					g.afficher(q, a, dateSeance(q, a), false)
					detail += ", affiché le " + dateFr(a.AfficheLe)
				}
			}
			if err := store.UpdateActe(q, a); err != nil {
				return err
			}
			if err := store.Journaliser(q, "archive", id, detail); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		for _, id := range ids {
			_ = g.EcrireManifeste(id)
		}
	}
	return err
}

// ActeACompleter est un acte auquel il manque des pièces jointes, avec son
// rapprochement éventuel d'un fichier.
type ActeACompleter struct {
	ID         int64   `json:"id"`
	Numero     string  `json:"numero"`
	Annee      string  `json:"annee"`
	Objet      string  `json:"objet"`
	Titre      string  `json:"titre"`
	Manquantes int     `json:"manquantes"`
	Score      float64 `json:"score"`
	// MotsCommuns : mots partagés par le fichier et l'acte, les plus
	// significatifs d'abord.
	MotsCommuns []string `json:"motsCommuns"`
	// Categorie : catégorie de l'acte.
	Categorie string `json:"categorie"`
	// Raisons : caractéristiques communes avec le fichier (« même dossier
	// que l'acte », « montant 1 250 € »…), les plus fortes d'abord.
	Raisons []string `json:"raisons"`
	// AutreCategorie : l'acte n'est pas de la catégorie du fichier ; il n'est
	// proposé que sur des indices sûrs.
	AutreCategorie bool `json:"autreCategorie"`
}

// ActesACompleter renvoie les actes auxquels il manque des pièces jointes
// (hors pièces signalées non disponibles), du plus récent au plus ancien.
func (g *GED) ActesACompleter() ([]ActeACompleter, error) {
	l, err := store.ListeActes(g.st.DB(), store.FiltreActes{PJManquantes: true})
	if err != nil {
		return nil, err
	}
	out := make([]ActeACompleter, 0, len(l))
	for _, r := range l {
		out = append(out, ActeACompleter{ID: r.ID, Numero: r.Numero, Annee: r.Annee, Objet: r.Objet, Titre: r.Titre,
			Manquantes: r.PJAttendues - r.PJPresentes, MotsCommuns: []string{}, Raisons: []string{}, Categorie: r.Categorie})
	}
	return out, nil
}

// valeursDetails renvoie les valeurs des champs propres au modèle d'acte
// (destination, montant…) lues dans le JSON des détails.
func valeursDetails(details string) string {
	var b strings.Builder
	debut := false
	for _, c := range details {
		switch {
		case c == '"':
			debut = !debut
			b.WriteByte(' ')
		case debut:
			b.WriteRune(c)
		}
	}
	return b.String()
}

// motsVides : mots trop courants dans les actes pour départager quoi que ce soit.
var motsVides = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`avec dans pour par sur sous des les une aux est sont ont été être cette ces cet celle celui
		leur leurs elle elles nous vous ils qui que quoi dont tout tous toute toutes plus moins entre vers chez sans
		annee scolaire conseil administration commission permanente etablissement college lycee chef
		acte actes numero objet date deliberation vote pour contre abstentions exprimes membres presents seance
		article articles vu considerant approuve adopte autorise decide decision page pages piece pieces jointe jointes
		madame monsieur mme principal principale adjoint gestionnaire academie rectorat education nationale
		document documents fichier scan copie original signe signee version annexe`) {
		motsVides[w] = true
	}
}

var sansAccents = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

// mots découpe un texte en mots significatifs : en minuscules, sans
// accents, d'au moins quatre lettres (ou nombres d'au moins trois
// chiffres : montants, numéros), hors mots courants.
func mots(texte string) []string {
	t, _, err := transform.String(sansAccents, strings.ToLower(texte))
	if err != nil {
		t = strings.ToLower(texte)
	}
	vus := map[string]bool{}
	var out []string
	for _, w := range strings.FieldsFunc(t, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		chiffres := strings.IndexFunc(w, func(r rune) bool { return !unicode.IsDigit(r) }) < 0
		switch {
		case chiffres && len(w) < 3, !chiffres && len([]rune(w)) < 4, motsVides[w], vus[w]:
			continue
		}
		// Années scolaires et civiles : présentes partout.
		if chiffres && len(w) == 4 && (strings.HasPrefix(w, "19") || strings.HasPrefix(w, "20")) {
			continue
		}
		vus[w] = true
		out = append(out, w)
	}
	return out
}
