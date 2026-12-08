package ged

import (
	"os"
	"path/filepath"
	"testing"

	"organact/internal/classement"
)

func TestIntegrite(t *testing.T) {
	e := newEnv(t)
	e.importer(e.fichier("2025-2026_5_0999999Z.pdf", acteDoc("5", "Budget initial", "", 3)))
	a := e.acte("5")
	e.g.AjouterPiecesJointes(a.ID, []string{e.fichier("A.pdf", nil), e.fichier("B.pdf", nil), e.fichier("C.pdf", nil)})
	r, err := e.g.VerifierIntegrite(true)
	if err != nil || len(r.Anomalies) != 0 || r.Fichiers != 4 {
		t.Fatalf("dossier sain : %+v, %v", r, err)
	}

	abs := func(rel string) string { return filepath.Join(e.st.Root(), filepath.FromSlash(rel)) }
	dossier := a.Dossier
	// Supprimé, déplacé, modifié, ajouté à la main.
	_ = os.Chmod(abs(dossier+"/PJ 1 - A.pdf"), 0o644)
	_ = os.Remove(abs(dossier + "/PJ 1 - A.pdf"))
	_ = os.Rename(abs(dossier+"/PJ 2 - B.pdf"), abs(dossier+"/B renommé.pdf"))
	_ = os.Chmod(abs(dossier+"/PJ 3 - C.pdf"), 0o644)
	_ = os.WriteFile(abs(dossier+"/PJ 3 - C.pdf"), []byte("contenu changé"), 0o644)
	_ = os.WriteFile(abs(dossier+"/Note ajoutée.pdf"), []byte("nouveau"), 0o644)

	r, _ = e.g.VerifierIntegrite(false)
	types := map[string]Anomalie{}
	for _, x := range r.Anomalies {
		types[x.Type] = x
	}
	if len(r.Anomalies) != 4 || types[AnoDeplace].NouveauChemin != dossier+"/B renommé.pdf" || types[AnoInconnu].ActeID != a.ID {
		t.Fatalf("anomalies : %+v", r.Anomalies)
	}

	for typ, action := range map[string]string{AnoAbsent: ReparerConfirmerSuppression, AnoDeplace: ReparerRemettre,
		AnoModifie: ReparerAccepterVersion, AnoInconnu: ReparerAjouterPJ} {
		if err := e.g.Reparer(types[typ], action); err != nil {
			t.Errorf("%s / %s : %v", typ, action, err)
		}
	}
	r, _ = e.g.VerifierIntegrite(true)
	if len(r.Anomalies) != 0 {
		t.Errorf("après réparation : %+v", r.Anomalies)
	}
	if !e.existe(dossier + "/PJ 2 - B.pdf") {
		t.Error("le fichier déplacé doit être remis en place")
	}

	// Fichier ignoré : plus signalé.
	_ = os.WriteFile(abs("Actes/2025-2026/divers.txt"), []byte("x"), 0o644)
	r, _ = e.g.VerifierIntegrite(false)
	if len(r.Anomalies) != 1 || r.Anomalies[0].ActeID != 0 {
		t.Fatalf("fichier hors acte : %+v", r.Anomalies)
	}
	if err := e.g.Reparer(r.Anomalies[0], ReparerAjouterPJ); err == nil {
		t.Error("un fichier hors acte ne peut pas devenir pièce jointe automatiquement")
	}
	_ = e.g.Reparer(r.Anomalies[0], ReparerIgnorer)
	if r, _ = e.g.VerifierIntegrite(false); len(r.Anomalies) != 0 {
		t.Error("fichier ignoré encore signalé")
	}
}

func TestPropositionsReclassement(t *testing.T) {
	e := newEnv(t)
	e.importer(e.fichier("2025-2026_6_0999999Z.pdf", acteDoc("6", "Budget initial", "", 0)))
	if l, _ := e.g.PropositionsReclassement(); len(l) != 0 {
		t.Fatalf("aucune proposition attendue : %+v", l)
	}
	regles := append([]classement.Regle{{Categorie: "Conventions", MotsCles: []string{"budget"}}}, e.g.Classement().Regles...)
	_ = e.g.EnregistrerRegles(regles)
	l, _ := e.g.PropositionsReclassement()
	if len(l) != 1 || l[0].Actuelle != "Budget et Finances" || l[0].Proposee != "Conventions" {
		t.Errorf("propositions : %+v", l)
	}
}
