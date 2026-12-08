package ged

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"organact/internal/classement"
	"organact/internal/store"
)

// TestCorpusImport importe tous les PDF du corpus réel (donnees_test/, jamais
// publié) dans un dossier de stockage temporaire, puis rattache comme pièces
// jointes les autres fichiers rangés dans le dossier de chaque acte.
func TestCorpusImport(t *testing.T) {
	root := os.Getenv("ORGANACT_CORPUS")
	if root == "" {
		root = filepath.Join("..", "..", "donnees_test")
	}
	if _, err := os.Stat(root); err != nil {
		t.Skip("pas de corpus de documents réels")
	}
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	g, err := New(st, classement.Defaut())
	if err != nil {
		t.Fatal(err)
	}

	var demandes []Demande
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.EqualFold(filepath.Ext(p), ".pdf") {
			demandes = append(demandes, Demande{Chemin: p})
		}
		return nil
	})
	start := time.Now()
	res := g.Importer(demandes)
	par := map[string]int{}
	for _, r := range res {
		par[r.Statut]++
		if r.Statut == ResErreur {
			t.Errorf("%s : %s", r.Chemin, r.Message)
		}
	}
	t.Logf("import de %d fichiers en %s : %v", len(res), time.Since(start).Round(time.Millisecond), par)

	// Pièces jointes : fichiers non Dém'Act rangés dans un dossier « AAAA-AAAA_N_UAI… ».
	reDossier := regexp.MustCompile(`^(\d{4}-\d{4})_(\d+(?:-\d+)?)_(\d{7}[A-Z])`)
	pj := map[string]int{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		m := reDossier.FindStringSubmatch(filepath.Base(filepath.Dir(p)))
		if m == nil || reDossier.MatchString(d.Name()) || strings.HasPrefix(d.Name(), "RT_") {
			return nil
		}
		a, _ := store.ActeParRef(st.DB(), m[3], m[1], m[2])
		if a == nil {
			return nil
		}
		for _, r := range g.AjouterPiecesJointes(a.ID, []string{p}) {
			pj[r.Statut]++
			if r.Statut == ResErreur {
				t.Errorf("%s : %s", p, r.Message)
			}
		}
		return nil
	})
	t.Logf("pièces jointes : %v", pj)

	liste, _ := store.ListeActes(st.DB(), store.FiltreActes{})
	manquantes, _ := store.ListeActes(st.DB(), store.FiltreActes{PJManquantes: true})
	parCat := map[string]int{}
	for _, a := range liste {
		parCat[a.Categorie]++
	}
	t.Logf("%d actes en base, %d avec des pièces jointes manquantes ; par catégorie : %v", len(liste), len(manquantes), parCat)
	props := map[string]int{}
	for _, r := range liste {
		a, _ := store.ActeParID(st.DB(), r.ID)
		docs, _ := store.DocumentsActe(st.DB(), r.ID)
		if p := Proposer(a, docs); p != nil {
			props[p.Statut+" ("+p.Raison+")"]++
		} else {
			props["aucune proposition"]++
		}
	}
	t.Logf("propositions de statut : %v", props)
	for _, complet := range []bool{false, true} {
		r, err := g.VerifierIntegrite(complet)
		if err != nil || len(r.Anomalies) != 0 {
			t.Errorf("intégrité après import : %v, %+v", err, r)
		} else {
			t.Logf("contrôle d'intégrité (complet=%v) : %d fichiers en %s, aucune anomalie", complet, r.Fichiers, r.Duree)
		}
	}
	if l, err := g.PropositionsReclassement(); err == nil {
		t.Logf("reclassement : %d proposition(s) avec les règles d'origine", len(l))
	}
	archive := filepath.Join(t.TempDir(), "sauvegarde.zip")
	if m, err := g.SauvegardeComplete(archive, "test"); err != nil {
		t.Errorf("sauvegarde complète : %v", err)
	} else {
		info, _ := os.Stat(archive)
		t.Logf("sauvegarde complète : %d actes, %d documents, %d Mo", m.Actes, m.Documents, info.Size()>>20)
	}

	// PDF de la séance la plus fournie et registre de l'année.
	seances, _ := store.ListeSeances(st.DB(), "2025-2026")
	var meilleure store.SeanceResume
	for _, x := range seances {
		if x.NbActes > meilleure.NbActes {
			meilleure = x
		}
	}
	if meilleure.ID != 0 {
		p, err := g.PDFSeance(meilleure.ID)
		if err != nil {
			t.Errorf("PDF de séance : %v", err)
		} else {
			info, _ := os.Stat(p)
			t.Logf("PDF de la séance %d (%d actes) : %d Ko", meilleure.Numero, meilleure.NbActes, info.Size()/1024)
			copierSortie(t, p)
		}
	}
	if c, p, err := g.Registre(store.FiltreActes{Annee: "2025-2026"}, "Registre des actes 2025-2026"); err != nil {
		t.Errorf("registre : %v", err)
	} else {
		copierSortie(t, c)
		copierSortie(t, p)
	}
	if rap, err := g.ImporterExport(filepath.Join(root, "demact", "Export.csv")); err == nil {
		t.Logf("export CSV : %d lignes, %d actes mis à jour, %d absents", rap.Lignes, rap.MisAJour, len(rap.Absents))
	}
	for _, q := range []string{"photocopieur", "fonds de roulement", "Londres"} {
		r, _ := store.ListeActes(st.DB(), store.FiltreActes{Texte: q})
		t.Logf("recherche %q : %d acte(s)", q, len(r))
	}
}

// copierSortie recopie un fichier produit dans ORGANACT_SORTIE, si défini,
// pour l'examiner après le test.
func copierSortie(t *testing.T, p string) {
	dir := os.Getenv("ORGANACT_SORTIE")
	if dir == "" {
		return
	}
	data, err := os.ReadFile(p)
	if err == nil {
		err = os.WriteFile(filepath.Join(dir, filepath.Base(p)), data, 0o644)
	}
	if err != nil {
		t.Log(err)
	}
}
