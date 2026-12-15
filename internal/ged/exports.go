package ged

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"organact/internal/pdfgen"
	"organact/internal/store"
)

// DossierExports reçoit les documents produits à la demande (PDF de séance,
// de dossier, registres) : des copies de travail, régénérables, hors de la
// GED et de son contrôle d'intégrité.
const DossierExports = "Exports"

// selection renvoie les documents d'un acte à mettre dans un PDF combiné :
// l'acte, puis ses pièces jointes, dans leur version signée ou convertie
// quand elle existe. Les formats non intégrables sont écartés.
func selection(docs []store.Document) []store.Document {
	remplace := map[int64]store.Document{}
	for _, d := range docs {
		if d.Role == store.RoleDerive {
			if s := sourceDe(d); s != 0 {
				remplace[s] = d
			}
		}
	}
	var out []store.Document
	for _, d := range docs {
		switch d.Role {
		case store.RoleActe:
			out = append(out, d)
		case store.RolePieceJointe:
			if r, ok := remplace[d.ID]; ok {
				d = r
			}
			if pdfgen.Integrable(d.Chemin) {
				out = append(out, d)
			}
		}
	}
	return out
}

// CombinerPlusieurs produit un PDF réunissant plusieurs actes (dans l'ordre
// donné) et leurs pièces, avec page de garde et un signet par acte, plus des
// documents en fin (procès-verbal…). Renvoie le chemin du PDF.
func (g *GED) CombinerPlusieurs(titre, sousTitre string, lignes []string, acteIDs []int64, annexes []store.Document, nomFichier string) (string, error) {
	q := g.st.DB()
	var sources []pdfgen.Source
	var sommaire []string
	for _, id := range acteIDs {
		a, err := store.ActeParID(q, id)
		if err != nil || a == nil {
			return "", errors.Join(fmt.Errorf("acte %d introuvable", id), err)
		}
		docs, err := store.DocumentsActe(q, id)
		if err != nil {
			return "", err
		}
		groupe := "Acte n° " + a.Numero + " : " + titreActe(a)
		sommaire = append(sommaire, groupe)
		for _, d := range selection(docs) {
			t := "Acte"
			if d.Role != store.RoleActe {
				t = libelleDocument(d)
			}
			sources = append(sources, pdfgen.Source{Chemin: filepath.Join(g.root, filepath.FromSlash(d.Chemin)), Titre: t, Groupe: groupe})
		}
	}
	for _, d := range annexes {
		if pdfgen.Integrable(d.Chemin) {
			sources = append(sources, pdfgen.Source{Chemin: filepath.Join(g.root, filepath.FromSlash(d.Chemin)), Titre: libelleDocument(d)})
			sommaire = append(sommaire, libelleDocument(d))
		}
	}
	if len(sources) == 0 {
		return "", errors.New("aucun document à réunir")
	}
	garde := &pdfgen.PageGarde{Titre: titre, SousTitre: sousTitre, Lignes: lignes, Sommaire: sommaire, Etablissement: g.nomEtablissement(acteIDs)}
	dest, err := g.cheminExport(nomFichier + ".pdf")
	if err != nil {
		return "", err
	}
	if err := pdfgen.Combiner(sources, garde, dest); err != nil {
		return "", err
	}
	return dest, nil
}

// PDFSeance réunit tous les actes d'une séance, puis son procès-verbal.
func (g *GED) PDFSeance(seanceID int64) (string, error) {
	q := g.st.DB()
	s, err := store.SeanceParID(q, seanceID)
	if err != nil || s == nil {
		return "", errors.Join(errors.New("séance introuvable"), err)
	}
	actes, err := store.ListeActes(q, store.FiltreActes{SeanceID: seanceID})
	if err != nil {
		return "", err
	}
	ids := make([]int64, 0, len(actes))
	for i := len(actes) - 1; i >= 0; i-- { // numéros croissants
		ids = append(ids, actes[i].ID)
	}
	var annexes []store.Document
	if seances, err := store.ListeSeances(q, s.Annee); err == nil {
		for _, x := range seances {
			if x.ID == seanceID && x.PVID != 0 {
				if pv, _ := store.DocumentParID(q, x.PVID); pv != nil {
					annexes = append(annexes, *pv)
				}
			}
		}
	}
	organe := map[string]string{"CA": "Conseil d'administration", "CP": "Commission permanente"}[s.Emetteur]
	titre := fmt.Sprintf("%s · séance n° %d", organe, s.Numero)
	var lignes []string
	if t, err := time.Parse("2006-01-02", s.ReunieLe); err == nil {
		lignes = append(lignes, "Réuni le "+t.Format("02/01/2006"))
	}
	if s.Presidence != "" {
		lignes = append(lignes, "Sous la présidence de "+s.Presidence)
	}
	lignes = append(lignes, fmt.Sprintf("%d acte(s)", len(ids)))
	return g.CombinerPlusieurs(titre, "Année scolaire "+s.Annee, lignes, ids, annexes,
		fmt.Sprintf("%s - %s - séance %d", s.Annee, s.Emetteur, s.Numero))
}

// PDFDossier réunit les actes d'un dossier thématique.
func (g *GED) PDFDossier(dossierID int64) (string, error) {
	q := g.st.DB()
	dossiers, err := store.Dossiers(q)
	if err != nil {
		return "", err
	}
	var d *store.Dossier
	for i := range dossiers {
		if dossiers[i].ID == dossierID {
			d = &dossiers[i]
		}
	}
	if d == nil {
		return "", errors.New("dossier introuvable")
	}
	actes, err := store.ListeActes(q, store.FiltreActes{DossierID: dossierID})
	if err != nil {
		return "", err
	}
	ids := make([]int64, 0, len(actes))
	for i := len(actes) - 1; i >= 0; i-- {
		ids = append(ids, actes[i].ID)
	}
	var lignes []string
	if d.Description != "" {
		lignes = append(lignes, d.Description)
	}
	lignes = append(lignes, fmt.Sprintf("%d acte(s)", len(ids)))
	return g.CombinerPlusieurs("Dossier : "+d.Nom, "", lignes, ids, nil, "Dossier - "+d.Nom)
}

// Registre exporte la liste des actes du filtre en tableur (CSV pour Excel)
// et en PDF. Renvoie les deux chemins.
func (g *GED) Registre(f store.FiltreActes, titre string) (csvPath, pdfPath string, err error) {
	actes, err := store.ListeActes(g.st.DB(), f)
	if err != nil {
		return "", "", err
	}
	// Ordre du registre : année puis numéro croissants.
	for i, j := 0, len(actes)-1; i < j; i, j = i+1, j-1 {
		actes[i], actes[j] = actes[j], actes[i]
	}
	aujourdhui := time.Now().Format("2006-01-02")
	statutDe := func(a store.ActeResume) string {
		switch {
		case a.ArchiveLe != "":
			return "Archivé"
		case a.AfficheLe > aujourdhui:
			return "À afficher"
		case a.AfficheLe != "":
			return "Affiché"
		}
		return ""
	}
	dateFr := func(iso string) string {
		if t, err := time.Parse("2006-01-02", iso); err == nil {
			return t.Format("02/01/2006")
		}
		return ""
	}

	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF") // UTF-8 avec BOM : accents corrects dans Excel
	w := csv.NewWriter(&buf)
	w.Comma = ';'
	w.UseCRLF = true
	_ = w.Write([]string{"Année", "N°", "Émetteur", "Type", "Objet", "Titre", "Séance", "Date de séance", "Catégorie",
		"PJ annoncées", "PJ rangées", "Statut", "Affiché le", "Versé aux archives le"})
	tableau := pdfgen.Tableau{Titre: titre, SousTitre: fmt.Sprintf("%d acte(s)", len(actes)),
		Colonnes: []string{"N°", "Année", "Émetteur", "Objet", "Séance", "Catégorie", "PJ", "Statut"},
		Largeurs: []float64{14, 22, 18, 92, 30, 40, 13, 38}}
	for _, a := range actes {
		tr := "NTR"
		if a.Transmissible {
			tr = "TR"
		}
		seance := ""
		if a.SeanceNumero > 0 {
			seance = fmt.Sprint(a.SeanceNumero)
		}
		objet := a.Objet
		if a.Titre != "" && a.Titre != a.Objet {
			objet = a.Titre + " (" + a.Objet + ")"
		}
		statut := statutDe(a)
		if a.ArchiveLe == "" && a.AfficheLe != "" {
			statut += " le " + dateFr(a.AfficheLe)
		}
		_ = w.Write([]string{a.Annee, a.Numero, a.Emetteur, tr, a.Objet, a.Titre, seance, dateFr(a.SeanceDate), a.Categorie,
			fmt.Sprint(max(a.PJAttendues, 0)), fmt.Sprint(a.PJPresentes), statutDe(a), dateFr(a.AfficheLe), ""})
		sd := seance
		if sd != "" && a.SeanceDate != "" {
			sd = "n° " + seance + " du " + dateFr(a.SeanceDate)
		}
		tableau.Lignes = append(tableau.Lignes, []string{a.Numero, a.Annee, a.Emetteur + " " + tr, objet, sd, a.Categorie,
			fmt.Sprintf("%d/%d", a.PJPresentes, max(a.PJAttendues, 0)), statut})
	}
	w.Flush()

	base := "Registre des actes"
	if f.Annee != "" {
		base += " " + f.Annee
	}
	if csvPath, err = g.cheminExport(base + ".csv"); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(csvPath, buf.Bytes(), 0o644); err != nil {
		return "", "", err
	}
	if pdfPath, err = g.cheminExport(base + ".pdf"); err != nil {
		return "", "", err
	}
	return csvPath, pdfPath, pdfgen.Registre(tableau, pdfPath)
}

// cheminExport renvoie le chemin d'un fichier du dossier Exports (créé si
// besoin) ; un export précédent du même nom est remplacé.
func (g *GED) cheminExport(nom string) (string, error) {
	dir := filepath.Join(g.root, DossierExports)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, nomSur(strings.TrimSuffix(nom, path.Ext(nom)))+path.Ext(nom)), nil
}

func (g *GED) nomEtablissement(acteIDs []int64) string {
	if len(acteIDs) == 0 {
		return ""
	}
	a, _ := store.ActeParID(g.st.DB(), acteIDs[0])
	etabs, _ := store.Etablissements(g.st.DB())
	for _, e := range etabs {
		if a != nil && e.UAI == a.UAI {
			return e.Nom
		}
	}
	return ""
}

// titreActe renvoie le titre du dossier de l'acte (voir store.ActeResume.Titre).
func titreActe(a *store.Acte) string {
	t := path.Base(a.Dossier)
	if _, apres, ok := strings.Cut(t, " - "); ok {
		return apres
	}
	return a.Objet
}
