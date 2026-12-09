package ged

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"organact/internal/classement"
	"organact/internal/demact"
	"organact/internal/store"
)

// TestVolume simule dix années d'actes (200 par an, deux pièces jointes,
// récépissé et bordereau pour les actes transmissibles) et mesure la durée
// des opérations courantes. Long : lancé seulement avec ORGANACT_VOLUME=1
// (ORGANACT_VOLUME=n pour n actes par an).
//
//	ORGANACT_VOLUME=1 go test ./internal/ged -run TestVolume -v -timeout 30m
func TestVolume(t *testing.T) {
	parAn, _ := strconv.Atoi(os.Getenv("ORGANACT_VOLUME"))
	if parAn == 0 {
		t.Skip("test de volume : ORGANACT_VOLUME=1 pour le lancer")
	}
	if parAn == 1 {
		parAn = 200
	}
	const annees = 10
	e := newEnv(t)
	mesure := func(nom string, f func()) time.Duration {
		debut := time.Now()
		f()
		d := time.Since(debut)
		t.Logf("%-45s %8s", nom, d.Round(time.Millisecond))
		return d
	}
	// Contenu de taille réaliste (20 Ko), différent pour chaque fichier.
	fichier := func(nom string, doc *demact.Document) string {
		p := filepath.Join(e.src, nom)
		data := make([]byte, 20<<10)
		_, _ = rand.Read(data)
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		if doc != nil {
			e.doc[nom] = doc
		}
		return p
	}
	mots := []string{"convention", "voyage", "budget", "tarif", "restauration", "contrat", "subvention", "don", "sortie", "équipement", "fonds social", "décision modificative"}

	var ids []int64
	mesure(fmt.Sprintf("import de %d actes", annees*parAn), func() {
		for y := range annees {
			annee := fmt.Sprintf("%d-%d", 2016+y, 2017+y)
			var chemins []string
			for n := 1; n <= parAn; n++ {
				num := strconv.Itoa(n)
				ref := demact.Ref{AnneeScolaire: annee, Numero: num, UAI: uai}
				objet := fmt.Sprintf("%s %s n° %d", mots[n%len(mots)], mots[(n*7)%len(mots)], n)
				tr := n%2 == 0
				cat := demact.CategorieNTR
				if tr {
					cat = demact.CategorieTR
				}
				acte := &demact.Document{Kind: demact.KindActe, Ref: ref, Texte: objet + "\nLe conseil d'administration approuve " + objet, Acte: &demact.Acte{
					Ref: ref, Categorie: cat, Emetteur: demact.EmetteurCA, Objet: objet, Deliberation: "Approuve " + objet,
					PiecesJointes: 2, Etablissement: demact.Etablissement{UAI: uai, Nom: "COLLEGE DES TESTS"},
					Seance: &demact.Seance{Numero: 1 + n/40, ReunieLe: time.Date(2017+y, time.Month(1+n/40), 10, 0, 0, 0, 0, time.UTC)},
					Vote:   &demact.Vote{Exprimes: 12, Pour: 12},
				}}
				chemins = append(chemins, fichier(fmt.Sprintf("%s_%s_acte.pdf", annee, num), acte))
				if tr {
					chemins = append(chemins,
						fichier(fmt.Sprintf("%s_%s_rec.pdf", annee, num), &demact.Document{Kind: demact.KindRecepisse, Ref: ref, Texte: "Récépissé",
							Recepisse: &demact.Transmission{Ref: ref, Destinataires: []string{"RECTORAT"}}}),
						fichier(fmt.Sprintf("%s_%s_bi.pdf", annee, num), &demact.Document{Kind: demact.KindBordereau, Ref: ref, Texte: "Bordereau",
							Bordereau: &demact.Bordereau{Ref: ref, Autorite: demact.AutoriteEN, Decision: "Validation"}}))
				}
			}
			e.importer(chemins...)
		}
	})
	actes, err := store.ListeActes(e.st.DB(), store.FiltreActes{})
	if err != nil || len(actes) != annees*parAn {
		t.Fatalf("%d actes rangés (%v), attendu %d", len(actes), err, annees*parAn)
	}
	for _, a := range actes {
		ids = append(ids, a.ID)
	}
	mesure(fmt.Sprintf("ajout de %d pièces jointes", 2*len(ids)), func() {
		for i, id := range ids {
			r := e.g.AjouterPiecesJointes(id, []string{
				fichier(fmt.Sprintf("pj_%d_1.pdf", i), nil),
				fichier(fmt.Sprintf("pj_%d_2.docx", i), nil),
			})
			if len(r) != 2 || r[0].Statut != "piece_jointe" {
				t.Fatalf("pièces jointes de l'acte %d : %+v", id, r)
			}
		}
	})

	mesure("liste de tous les actes", func() { _, _ = store.ListeActes(e.st.DB(), store.FiltreActes{}) })
	mesure("liste d'une année", func() { _, _ = store.ListeActes(e.st.DB(), store.FiltreActes{Annee: "2020-2021"}) })
	mesure("recherche plein texte « voyage »", func() {
		l, _ := store.ListeActes(e.st.DB(), store.FiltreActes{Texte: "voyage"})
		if len(l) == 0 {
			t.Error("recherche sans résultat")
		}
	})
	mesure("actes aux pièces jointes manquantes", func() { _, _ = store.ListeActes(e.st.DB(), store.FiltreActes{PJManquantes: true}) })
	mesure("propositions de statut (liste des actes)", func() {
		for _, id := range ids {
			a, _ := store.ActeParID(e.st.DB(), id)
			docs, _ := store.DocumentsActe(e.st.DB(), id)
			Proposer(a, docs)
		}
	})
	mesure("fiche d'un acte (documents, journal)", func() {
		_, _ = store.DocumentsActe(e.st.DB(), ids[0])
		_, _ = store.JournalActe(e.st.DB(), ids[0])
		_, _ = e.g.StatutPublication(ids[0])
	})
	mesure(fmt.Sprintf("affichage de %d actes en une fois", len(ids)/2), func() {
		if err := e.g.ChangerStatut(ChangeStatut{Actes: ids[:len(ids)/2], Statut: store.StatutAffiche, Date: "2026-01-05", Mode: "affichage"}); err != nil {
			t.Fatal(err)
		}
	})
	mesure("registre PDF et CSV de tous les actes", func() {
		if _, _, err := e.g.Registre(store.FiltreActes{}, "Registre"); err != nil {
			t.Fatal(err)
		}
	})
	mesure("contrôle rapide du dossier", func() {
		r, err := e.g.VerifierIntegrite(false)
		if err != nil || len(r.Anomalies) != 0 {
			t.Fatalf("contrôle rapide : %v, %d anomalie(s)", err, len(r.Anomalies))
		}
	})
	mesure("contrôle complet du dossier", func() {
		r, err := e.g.VerifierIntegrite(true)
		if err != nil || len(r.Anomalies) != 0 {
			t.Fatalf("contrôle complet : %v, %d anomalie(s)", err, len(r.Anomalies))
		}
		t.Logf("  %d fichiers contrôlés", r.Fichiers)
	})

	public := t.TempDir()
	mesure("dossier public : première publication", func() {
		if _, err := e.g.DefinirDossierPublic(uai, public); err != nil {
			t.Fatal(err)
		}
	})
	mesure("dossier public : mise à jour sans changement", func() {
		r, err := e.g.Publier(uai)
		if err != nil || r.Ajoutes+r.MisAJour+r.Retires != 0 {
			t.Fatalf("mise à jour : %v %+v", err, r)
		}
	})
	mesure("sauvegarde complète (ZIP)", func() {
		if _, err := e.g.SauvegardeComplete(filepath.Join(t.TempDir(), "sauvegarde.zip"), "test"); err != nil {
			t.Fatal(err)
		}
	})
	mesure("fermeture et réouverture de la base", func() {
		racine := e.st.Root()
		e.st.Close()
		st, err := store.Open(racine)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { st.Close() })
		if _, err := New(st, classement.Defaut()); err != nil {
			t.Fatal(err)
		}
		e.st = st
	})
}
