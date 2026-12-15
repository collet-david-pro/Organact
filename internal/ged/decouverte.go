package ged

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/phpdave11/gofpdf"

	"organact/internal/classement"
	"organact/internal/demact"
	"organact/internal/store"
)

// Mode découverte : un dossier de stockage rempli d'actes FICTIFS, pour
// essayer Organ'act sans toucher aux vrais actes. Établissement, UAI,
// personnes et actes sont inventés.

const (
	uaiDecouverte  = "0999999Z"
	nomDecouverte  = "COLLÈGE DES TILLEULS"
	acadDecouverte = "Académie d'Exemple"
)

type acteDecouverte struct {
	annee, numero string
	ce, tr        bool // acte du chef d'établissement ; transmissible
	objet, delib  string
	seance        int
	date          string // séance (AAAA-MM-JJ)
	pj            []string
	pjAttendues   int
	statut        string
	afficheLe     string
	mode          string
	remplace      string
	notes         string
	decision      string // bordereau de l'autorité académique (actes transmissibles)
	observation   string
}

var actesDecouverte = []acteDecouverte{
	{annee: "2026-2027", numero: "18", tr: true, objet: "Passation de conventions, de contrats et de marchés",
		delib:  "Le conseil d'administration autorise la passation du contrat de maintenance des photocopieurs, pour une durée de 4 ans à compter du 1er janvier 2027.",
		seance: 2, date: "2026-11-12", pj: []string{"Contrat de maintenance", "Devis"}, statut: store.StatutAffichable,
		notes: "Copie signée envoyée au prestataire le 15/11 ; original à classer au service intendance.", decision: "Validation avec observations",
		observation: "La durée du contrat (4 ans) dépasse la durée habituelle : pensez à prévoir une clause de résiliation annuelle."},
	{annee: "2026-2027", numero: "17", tr: true, objet: "Budget initial", delib: "Le conseil d'administration adopte le budget initial de l'exercice 2027.",
		seance: 2, date: "2026-11-12", pj: []string{"Budget initial 2027", "Rapport du chef d'établissement", "Annexes budgétaires"},
		statut: store.StatutAffiche, afficheLe: "2026-11-30", mode: "affichage", decision: "Validation"},
	{annee: "2026-2027", numero: "16", objet: "Tarifs des ventes des produits et de prestations de services réalisés par l'établissement",
		delib:  "Le conseil d'administration fixe les tarifs de la restauration scolaire et des photocopies pour l'année 2027.",
		seance: 2, date: "2026-11-12", pj: []string{"Grille des tarifs"}, statut: store.StatutImporte},
	{annee: "2026-2027", numero: "15", tr: true, objet: "Financement des voyages scolaires",
		delib:  "Le conseil d'administration approuve le financement du séjour linguistique à Édimbourg des élèves de 4e.",
		seance: 2, date: "2026-11-12", pj: []string{"Budget prévisionnel du séjour"}, pjAttendues: 2, statut: store.StatutImporte},
	{annee: "2026-2027", numero: "14", objet: "Acceptation de dons et legs",
		delib:  "Le conseil d'administration accepte le don de dix ordinateurs portables de l'association des parents d'élèves.",
		seance: 2, date: "2026-11-12", pj: []string{"Lettre de l'association"}, statut: store.StatutImporte},
	{annee: "2026-2027", numero: "12", tr: true, objet: "Passation de conventions, de contrats et de marchés",
		delib:  "Le conseil d'administration autorise la signature de la convention d'utilisation du gymnase municipal.",
		seance: 1, date: "2026-10-08", pjAttendues: 1, statut: store.StatutImporte},
	{annee: "2026-2027", numero: "11", tr: true, objet: "Règlement intérieur (avec ou sans modification)",
		delib:  "Le conseil d'administration adopte le règlement intérieur modifié (usage des téléphones portables).",
		seance: 1, date: "2026-10-08", pj: []string{"Règlement intérieur"}, statut: store.StatutAffiche, afficheLe: "2026-10-20", mode: "affichage", decision: "Validation"},
	{annee: "2026-2027", numero: "9", ce: true, objet: "Délégation de signature",
		delib: "Le principal donne délégation de signature à l'adjointe gestionnaire pour les commandes inférieures à 5 000 euros.",
		pj:    []string{"Arrêté de délégation"}, statut: store.StatutAffiche, afficheLe: "2026-09-03", mode: "notification"},
	{annee: "2026-2027", numero: "4", tr: true, objet: "Passation de conventions, de contrats et de marchés",
		delib:  "Le conseil d'administration autorise la convention de partenariat avec l'association sportive.",
		seance: 1, date: "2026-10-08", pj: []string{"Convention de partenariat"}, statut: store.StatutAffiche, afficheLe: "2026-10-15", mode: "affichage", decision: "Validation"},
	{annee: "2026-2027", numero: "4-1", tr: true, objet: "Passation de conventions, de contrats et de marchés", remplace: "4",
		delib:  "Rectificatif : le conseil d'administration autorise la convention de partenariat avec l'association sportive, pour une durée d'un an.",
		seance: 1, date: "2026-10-08", pj: []string{"Convention de partenariat (corrigée)"}, statut: store.StatutAffichable, decision: "Validation"},
	{annee: "2025-2026", numero: "49", tr: true, objet: "Décision budgétaire modificative soumise au vote",
		delib:  "Le conseil d'administration adopte la décision budgétaire modificative n° 3.",
		seance: 5, date: "2026-06-29", pj: []string{"DBM n° 3", "Note de présentation"}, statut: store.StatutAffiche, afficheLe: "2026-07-15", mode: "affichage", decision: "Validation"},
	{annee: "2025-2026", numero: "41", tr: true, objet: "Compte financier", delib: "Le conseil d'administration arrête le compte financier de l'exercice 2025.",
		seance: 4, date: "2026-04-09", pj: []string{"Compte financier 2025"}, statut: store.StatutAffiche, afficheLe: "2026-05-12", mode: "publication", decision: "Validation"},
	{annee: "2025-2026", numero: "38", objet: "Programme des sorties scolaires",
		delib:  "Le conseil d'administration approuve le programme des sorties scolaires du troisième trimestre.",
		seance: 4, date: "2026-04-09", pj: []string{"Programme des sorties"}, statut: store.StatutAffiche, afficheLe: "2026-04-20", mode: "affichage"},
	{annee: "2025-2026", numero: "33", tr: true, objet: "Projet d'établissement", delib: "Le conseil d'administration adopte le projet d'établissement 2026-2030.",
		seance: 2, date: "2025-11-25", pj: []string{"Projet d'établissement 2026-2030"}, statut: store.StatutAffiche, afficheLe: "2025-12-10", mode: "affichage", decision: "Validation"},
	{annee: "2025-2026", numero: "21", objet: "Adhésion à un groupement de commandes",
		delib:  "Le conseil d'administration approuve l'adhésion au groupement de commandes pour les denrées alimentaires.",
		seance: 2, date: "2025-11-25", statut: store.StatutSansSuite, notes: "Adhésion reportée à l'an prochain."},
}

// CreerDecouverte remplit le dossier racine (vide ou absent) avec des actes
// fictifs, leurs pièces jointes et leurs documents de suivi.
func CreerDecouverte(racine string) error {
	if err := os.MkdirAll(racine, 0o755); err != nil {
		return err
	}
	st, err := store.Open(racine)
	if err != nil {
		return err
	}
	defer st.Close()
	g, err := New(st, classement.Defaut())
	if err != nil {
		return err
	}
	src, err := os.MkdirTemp("", "organact-decouverte-src-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(src)

	docs := map[string]*demact.Document{}
	g.analyser = func(p string, _ []byte) (*demact.Document, error) {
		if d, ok := docs[filepath.Base(p)]; ok {
			return d, nil
		}
		return &demact.Document{}, nil
	}
	ecrire := func(nom string, titre string, lignes []string, doc *demact.Document) (string, error) {
		p := filepath.Join(src, nom)
		if err := pdfFictif(p, titre, lignes); err != nil {
			return "", err
		}
		if doc != nil {
			docs[nom] = doc
		}
		return p, nil
	}

	var demandes []Demande
	for _, d := range actesDecouverte {
		ref := demact.Ref{AnneeScolaire: d.annee, Numero: d.numero, UAI: uaiDecouverte}
		ac := &demact.Acte{Ref: ref, Categorie: demact.CategorieNTR, Emetteur: demact.EmetteurCA, Objet: d.objet, Deliberation: d.delib,
			Remplace: d.remplace, PiecesJointes: max(len(d.pj), d.pjAttendues), Etablissement: demact.Etablissement{UAI: uaiDecouverte, Nom: nomDecouverte}}
		if d.tr {
			ac.Categorie = demact.CategorieTR
		}
		emetteur := "Conseil d'administration"
		if d.ce {
			ac.Emetteur, emetteur = demact.EmetteurCE, "Chef d'établissement"
		} else {
			jour, _ := time.Parse("2006-01-02", d.date)
			ac.Seance = &demact.Seance{Numero: d.seance, ReunieLe: jour}
			ac.Vote = &demact.Vote{Exprimes: 21, Pour: 20, Abstentions: 1}
		}
		lignes := []string{
			"Émetteur : " + emetteur,
			"Objet : " + d.objet,
		}
		if ac.Seance != nil {
			lignes = append(lignes, fmt.Sprintf("Séance n° %d du %s", d.seance, ac.Seance.ReunieLe.Format("02/01/2006")))
		}
		if d.remplace != "" {
			lignes = append(lignes, "Annule et remplace l'acte n° "+d.remplace)
		}
		lignes = append(lignes, "", d.delib)
		if ac.Vote != nil {
			lignes = append(lignes, "", "Vote : 20 pour, 0 contre, 1 abstention (21 exprimés)")
		}
		texte := d.objet + "\n" + d.delib
		p, err := ecrire(fmt.Sprintf("%s_%s_%s.pdf", d.annee, d.numero, uaiDecouverte), fmt.Sprintf("Acte n° %s - %s", d.numero, d.annee), lignes,
			&demact.Document{Kind: demact.KindActe, Ref: ref, Texte: texte, Acte: ac})
		if err != nil {
			return err
		}
		demandes = append(demandes, Demande{Chemin: p})
		if d.tr {
			p, err := ecrire(fmt.Sprintf("RT_%s_%s_%s.pdf", d.annee, d.numero, uaiDecouverte), "Récépissé de transmission",
				[]string{"Acte n° " + d.numero + " - " + d.annee, "Objet : " + d.objet, "Destinataires : RECTORAT, COLLECTIVITÉ DE RATTACHEMENT"},
				&demact.Document{Kind: demact.KindRecepisse, Ref: ref, Texte: "Récépissé de transmission",
					Recepisse: &demact.Transmission{Ref: ref, Objet: d.objet, Destinataires: []string{"RECTORAT", "COLLECTIVITÉ DE RATTACHEMENT"}}})
			if err != nil {
				return err
			}
			demandes = append(demandes, Demande{Chemin: p})
		}
		if d.decision != "" {
			b := &demact.Bordereau{Ref: ref, Autorite: demact.AutoriteEN, AutoriteNom: "RECTORAT DE L'ACADÉMIE D'EXEMPLE", Decision: d.decision}
			lignes := []string{"Acte n° " + d.numero + " - " + d.annee, "Décision : " + d.decision}
			if d.observation != "" {
				b.Observations = []string{d.observation}
				lignes = append(lignes, "", "Observations :", d.observation)
			}
			p, err := ecrire(fmt.Sprintf("BIEN_%s_%s_%s.pdf", strings.ReplaceAll(d.annee, "-", ""), d.numero, uaiDecouverte), "Bordereau d'instruction", lignes,
				&demact.Document{Kind: demact.KindBordereau, Ref: ref, Texte: "Bordereau d'instruction", Bordereau: b})
			if err != nil {
				return err
			}
			demandes = append(demandes, Demande{Chemin: p})
		}
	}
	for _, r := range g.Importer(demandes) {
		if r.Statut == ResErreur {
			return fmt.Errorf("%s : %s", filepath.Base(r.Chemin), r.Message)
		}
	}

	actes, err := store.ListeActes(st.DB(), store.FiltreActes{})
	if err != nil {
		return err
	}
	ids := map[string]int64{}
	for _, a := range actes {
		ids[a.Annee+"/"+a.Numero] = a.ID
	}
	for _, d := range actesDecouverte {
		id := ids[d.annee+"/"+d.numero]
		var pjs []string
		for i, nom := range d.pj {
			p, err := ecrire(fmt.Sprintf("%s %s - PJ %d.pdf", d.annee, d.numero, i+1), nom,
				[]string{"Pièce jointe n° " + fmt.Sprint(i+1) + " de l'acte n° " + d.numero + " (" + d.annee + ")"}, nil)
			if err != nil {
				return err
			}
			pjs = append(pjs, p)
		}
		if len(pjs) > 0 {
			for _, r := range g.AjouterPiecesJointes(id, pjs) {
				if r.Statut == ResErreur {
					return fmt.Errorf("%s : %s", filepath.Base(r.Chemin), r.Message)
				}
			}
		}
		if d.notes != "" {
			if err := g.ModifierNotes(id, d.notes); err != nil {
				return err
			}
		}
		// Sans date saisie, l'acte garde sa date d'affichage calculée à l'import.
		switch {
		case d.statut == store.StatutSansSuite:
			if err := g.ArchiverActe(id, true, MotifSansSuite); err != nil {
				return err
			}
		case d.afficheLe != "":
			if err := g.ChangerStatut(ChangeStatut{Actes: []int64{id}, Date: d.afficheLe, Mode: d.mode}); err != nil {
				return err
			}
		}
	}
	dossier, err := store.CreerDossier(st.DB(), "Contrats de reprographie", "Contrats et conventions liés aux photocopieurs")
	if err != nil {
		return err
	}
	for _, k := range []string{"2026-2027/18", "2025-2026/49"} {
		if err := store.AjouterActeDossier(st.DB(), dossier, ids[k]); err != nil {
			return err
		}
	}
	return nil
}

// pdfFictif écrit un PDF d'une page portant la mention « exemple fictif ».
func pdfFictif(p, titre string, lignes []string) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetTitle(tr(titre), false)
	pdf.SetMargins(22, 22, 22)
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetTextColor(90, 90, 110)
	pdf.CellFormat(0, 5, tr(nomDecouverte+" ("+uaiDecouverte+")"), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 9)
	pdf.CellFormat(0, 5, tr(acadDecouverte), "", 1, "L", false, 0, "")
	pdf.Ln(12)
	pdf.SetTextColor(20, 20, 30)
	pdf.SetFont("Helvetica", "B", 16)
	pdf.MultiCell(0, 8, tr(titre), "", "L", false)
	pdf.Ln(6)
	pdf.SetFont("Helvetica", "", 11)
	for _, l := range lignes {
		if l == "" {
			pdf.Ln(3)
			continue
		}
		pdf.MultiCell(0, 6, tr(l), "", "L", false)
	}
	pdf.SetY(-40)
	pdf.SetFont("Helvetica", "I", 9)
	pdf.SetTextColor(150, 60, 40)
	pdf.MultiCell(0, 5, tr("EXEMPLE FICTIF - document créé par le mode découverte d'Organ'act. L'établissement, les personnes et les actes sont inventés."), "", "C", false)
	return pdf.OutputFileAndClose(p)
}
