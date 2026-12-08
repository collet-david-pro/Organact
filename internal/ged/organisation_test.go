package ged

import (
	"strings"
	"testing"

	"organact/internal/store"
)

func (e *env) acte(numero string) *store.Acte {
	a, _ := store.ActeParRef(e.st.DB(), uai, "2025-2026", numero)
	if a == nil {
		e.t.Fatalf("acte %s introuvable", numero)
	}
	return a
}

func TestPieceJointePartagee(t *testing.T) {
	e := newEnv(t)
	e.importer(e.fichier("2025-2026_7_0999999Z.pdf", acteDoc("7", "Protocole d'urgence", "", 1)),
		e.fichier("2025-2026_8_0999999Z.pdf", acteDoc("8", "Protocole santé", "", 1)))
	a7, a8 := e.acte("7"), e.acte("8")
	commune := e.fichier("Conventions protocoles.pdf", nil)

	e.g.AjouterPiecesJointes(a7.ID, []string{commune})
	res := e.g.AjouterPiecesJointes(a8.ID, []string{commune})
	if res[0].Statut != ResPJ || !strings.Contains(res[0].Message, "sans copie") {
		t.Fatalf("pièce partagée : %v", res)
	}
	docs8, _ := store.DocumentsActe(e.st.DB(), a8.ID)
	var partagee *store.Document
	for i := range docs8 {
		if docs8[i].Lie {
			partagee = &docs8[i]
		}
	}
	if partagee == nil || partagee.Ordre != 1 {
		t.Fatalf("documents de l'acte 8 : %+v", docs8)
	}
	liste, _ := store.ListeActes(e.st.DB(), store.FiltreActes{PJManquantes: true})
	if len(liste) != 0 {
		t.Errorf("la pièce partagée doit compter pour les deux actes : %+v", liste)
	}

	// Retrait chez le propriétaire : la pièce passe à l'acte 8, sans perte.
	docs7, _ := store.DocumentsActe(e.st.DB(), a7.ID)
	var pj7 int64
	for _, d := range docs7 {
		if d.Role == store.RolePieceJointe {
			pj7 = d.ID
		}
	}
	if err := e.g.RetirerDocument(a7.ID, pj7); err != nil {
		t.Fatal(err)
	}
	d, _ := store.DocumentParID(e.st.DB(), pj7)
	if d == nil || d.ActeID != a8.ID || !strings.HasPrefix(d.Chemin, a8.Dossier+"/") || !e.existe(d.Chemin) {
		t.Errorf("la pièce doit avoir été confiée à l'acte 8 : %+v", d)
	}
	if c, _ := e.g.ListeCorbeille(); len(c) != 0 {
		t.Error("rien ne doit aller en corbeille")
	}
}

func TestCorbeilleEtRemplacement(t *testing.T) {
	e := newEnv(t)
	e.importer(e.fichier("2025-2026_9_0999999Z.pdf", acteDoc("9", "Budget initial", "", 2)))
	a := e.acte("9")
	e.g.AjouterPiecesJointes(a.ID, []string{e.fichier("Annexe A.pdf", nil), e.fichier("Annexe B.pdf", nil)})
	docs, _ := store.DocumentsActe(e.st.DB(), a.ID)
	var pj1 store.Document
	for _, d := range docs {
		if d.Role == store.RolePieceJointe && d.Ordre == 1 {
			pj1 = d
		}
	}

	// Remplacement : même rang, l'ancienne en corbeille.
	r := e.g.RemplacerPieceJointe(a.ID, pj1.ID, e.fichier("Annexe A corrigée.pdf", nil))
	if r.Statut != ResPJ {
		t.Fatalf("remplacement : %+v", r)
	}
	if !e.existe(a.Dossier+"/PJ 1 - Annexe A corrigée.pdf") || e.existe(pj1.Chemin) {
		t.Error("nouvelle pièce absente ou ancienne encore en place")
	}
	corbeille, _ := e.g.ListeCorbeille()
	if len(corbeille) != 1 || !e.existe(corbeille[0].CheminCorbeille) {
		t.Fatalf("corbeille : %+v", corbeille)
	}

	// Restauration : le fichier revient dans le dossier de l'acte.
	if err := e.g.RestaurerCorbeille(corbeille[0].ID); err != nil {
		t.Fatal(err)
	}
	if !e.existe(pj1.Chemin) {
		t.Error("fichier non restauré")
	}
	if c, _ := e.g.ListeCorbeille(); len(c) != 0 {
		t.Error("corbeille non vidée après restauration")
	}

	// Retrait puis vidage définitif.
	docs, _ = store.DocumentsActe(e.st.DB(), a.ID)
	for _, d := range docs {
		if d.Role == store.RolePieceJointe {
			if err := e.g.RetirerDocument(a.ID, d.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if c, _ := e.g.ListeCorbeille(); len(c) != 3 {
		t.Errorf("%d élément(s) en corbeille, attendu 3", len(c))
	}
	if err := e.g.ViderCorbeille(); err != nil {
		t.Fatal(err)
	}
	if c, _ := e.g.ListeCorbeille(); len(c) != 0 {
		t.Error("corbeille non vidée")
	}
	if err := e.g.RetirerDocument(a.ID, docs[0].ID); err == nil {
		t.Error("le PDF de l'acte ne doit pas pouvoir être retiré")
	}
}

func TestNotesPVEtArchives(t *testing.T) {
	e := newEnv(t)
	vieux := acteDoc("3", "Budget initial", "", 0)
	vieux.Ref.AnneeScolaire, vieux.Acte.AnneeScolaire = "2010-2011", "2010-2011"
	e.importer(e.fichier("2010-2011_3_0999999Z.pdf", vieux), e.fichier("2025-2026_4_0999999Z.pdf", acteDoc("4", "Budget initial", "", 0)))
	a := e.acte("4")

	if err := e.g.ModifierNotes(a.ID, "  En attente de la signature du prestataire  "); err != nil {
		t.Fatal(err)
	}
	if l, _ := store.ListeActes(e.st.DB(), store.FiltreActes{Texte: "prestataire"}); len(l) != 1 || l[0].ID != a.ID {
		t.Errorf("recherche dans les notes : %+v", l)
	}

	if err := e.g.JoindrePV(a.SeanceID, e.fichier("PV du CA.pdf", nil)); err != nil {
		t.Fatal(err)
	}
	seances, _ := store.ListeSeances(e.st.DB(), "2025-2026")
	if len(seances) != 1 || seances[0].PVID == 0 || seances[0].NbActes != 1 {
		t.Errorf("séances : %+v", seances)
	}
	pv, _ := store.DocumentParID(e.st.DB(), seances[0].PVID)
	if !strings.HasPrefix(pv.Chemin, "Actes/2025-2026/_Séances/PV CA - séance 4") || !e.existe(pv.Chemin) {
		t.Errorf("PV rangé dans %s", pv.Chemin)
	}

	aVerser, _ := store.ListeActes(e.st.DB(), store.FiltreActes{AVerser: true})
	if len(aVerser) != 1 || aVerser[0].Annee != "2010-2011" {
		t.Fatalf("à verser : %+v", aVerser)
	}
	if err := e.g.MarquerVerses([]int64{aVerser[0].ID}, "2026-12-08"); err != nil {
		t.Fatal(err)
	}
	if l, _ := store.ListeActes(e.st.DB(), store.FiltreActes{AVerser: true}); len(l) != 0 {
		t.Error("un acte versé ne doit plus être à verser")
	}
	if store.FinDUA("2010-2011") != 2021 {
		t.Error("FinDUA")
	}
}
