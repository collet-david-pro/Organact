package ged

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"organact/internal/demact"
)

func TestExtraireIndices(t *testing.T) {
	ind := extraireIndices("Devis n° 45 : 12 500,00 € TTC, soit 1.250 euros par élève. Séjour du 3 mars 2027 au 10/03/2027. " +
		"Délibération n° 15 du conseil. Fichier 2026-2027_18_0999999Z.pdf")
	for _, m := range []string{"12500.00", "1250.00"} {
		if _, ok := ind.montants[m]; !ok {
			t.Errorf("montant %s non lu : %v", m, ind.montants)
		}
	}
	if ind.montants["12500.00"] != "12 500 €" {
		t.Errorf("montant affiché : %q", ind.montants["12500.00"])
	}
	for _, d := range []string{"2027-03-03", "2027-03-10"} {
		if _, ok := ind.dates[d]; !ok {
			t.Errorf("date %s non lue : %v", d, ind.dates)
		}
	}
	for _, n := range []string{"15", "18", "2026-2027/18"} {
		if !ind.numeros[n] {
			t.Errorf("numéro %s non lu : %v", n, ind.numeros)
		}
	}
	if ind.numeros["45"] {
		t.Error("le numéro d'un devis n'est pas un numéro d'acte")
	}
	if ind.mots["sejour"] != "Séjour" {
		t.Errorf("forme d'origine : %q", ind.mots["sejour"])
	}
}

// TestProposerParCaracteristiques : la catégorie et les caractéristiques
// communes priment sur les mots ; une convention n'est pas proposée pour un
// acte d'une autre catégorie sur une simple ressemblance.
func TestProposerParCaracteristiques(t *testing.T) {
	e := newEnv(t)
	conv := acteDoc("12", "Passation de conventions, de contrats et de marchés", "Le conseil autorise la signature de la convention d'utilisation du gymnase municipal.", 1)
	don := acteDoc("14", "Acceptation de dons et legs", "Le conseil accepte le don de dix ordinateurs de l'association des parents d'élèves.", 1)
	voyage := acteDoc("15", "Financement des voyages scolaires", "Le conseil approuve le séjour linguistique à Édimbourg pour un montant de 12 500 €.", 2)
	sorties := acteDoc("16", "Programme des sorties scolaires", "Le conseil approuve le programme des sorties du troisième trimestre.", 1)
	budget := acteDoc("17", "Budget initial", "Le conseil adopte le budget initial de l'exercice 2027.", 1)
	marche := acteDoc("18", "Passation de conventions, de contrats et de marchés", "Le conseil autorise le contrat de maintenance des photocopieurs avec la société Reprotech.", 1)
	e.importer(e.fichier("2025-2026_12_0999999Z.pdf", conv), e.fichier("2025-2026_14_0999999Z.pdf", don),
		e.fichier("2025-2026_15_0999999Z.pdf", voyage), e.fichier("2025-2026_16_0999999Z.pdf", sorties),
		e.fichier("2025-2026_17_0999999Z.pdf", budget), e.fichier("2025-2026_18_0999999Z.pdf", marche))

	numeros := func(l []ActeACompleter) string {
		var s []string
		for _, a := range l {
			s = append(s, a.Numero)
		}
		return strings.Join(s, ",")
	}
	cas := []struct {
		nom, texte, premier, absent string
	}{
		// Convention mentionnant une association : l'acte des dons (autre
		// catégorie, un seul indice) n'est pas proposé.
		{"convention.pdf", "CONVENTION d'utilisation du gymnase municipal entre la commune et le collège, avec le concours de l'association des parents d'élèves.", "12", "14"},
		// Devis du voyage : autre catégorie que l'acte, mais deux indices sûrs (destination, montant).
		{"devis.pdf", "DEVIS transport : séjour à Edimbourg, autocar et traversée, total 12 500,00 €.", "15", ""},
		// Numéro d'acte cité.
		{"scan.jpg", "Annexe à la délibération n° 18 : contrat de maintenance.", "18", ""},
		// Rien de sûr : aucune proposition.
		{"facture.jpg", "Facture de cantine du mois de mars pour les élèves.", "", ""},
	}
	for _, c := range cas {
		l, err := e.g.ProposerActes(c.texte, c.nom, 5)
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case c.premier == "" && len(l) > 0:
			t.Errorf("%s : aucune proposition attendue, obtenu %s", c.nom, numeros(l))
		case c.premier != "" && (len(l) == 0 || l[0].Numero != c.premier):
			t.Errorf("%s : propositions %s, attendu d'abord %s", c.nom, numeros(l), c.premier)
		case c.absent != "" && strings.Contains(","+numeros(l)+",", ","+c.absent+","):
			t.Errorf("%s : l'acte %s ne doit pas être proposé (%s)", c.nom, c.absent, numeros(l))
		}
		if len(l) > 0 && len(l[0].Raisons) == 0 {
			t.Errorf("%s : raisons non indiquées", c.nom)
		}
		for i := 1; i < len(l); i++ {
			if l[i].Score > l[i-1].Score {
				t.Errorf("%s : propositions dans le désordre", c.nom)
			}
		}
	}
	// Le devis du voyage est signalé « autre catégorie ».
	if l, _ := e.g.ProposerActes("DEVIS transport : séjour à Edimbourg, total 12 500,00 €.", "devis.pdf", 5); len(l) > 0 {
		t.Logf("devis : %+v", l[0])
	}

	// Même dossier : l'indice suffit, même sans texte.
	a17 := e.acte("17")
	l, _ := e.g.Proposer(PieceARapprocher{Nom: "IMG_0001.jpg", ActesDossier: []int64{a17.ID}}, 5)
	if len(l) == 0 || l[0].Numero != "17" || l[0].Raisons[0] != "même dossier que l'acte" {
		t.Errorf("même dossier : %+v", l)
	}
}

// TestImportAvecPiecesJointes : à l'import, une pièce jointe est rattachée à
// l'acte choisi, ou mise en attente avec pour indice les actes de son dossier.
func TestImportAvecPiecesJointes(t *testing.T) {
	e := newEnv(t)
	dirA, dirB := filepath.Join(e.src, "A"), filepath.Join(e.src, "B")
	_ = os.MkdirAll(dirA, 0o755)
	_ = os.MkdirAll(dirB, 0o755)
	fichier := func(dir, nom string, doc *demact.Document) string {
		p := filepath.Join(dir, nom)
		_ = os.WriteFile(p, []byte("contenu de "+p), 0o644)
		if doc != nil {
			e.doc[nom] = doc
		}
		return p
	}
	a30 := fichier(dirA, "2025-2026_30_0999999Z.pdf", acteDoc("30", "Convention", "", 1))
	pjA := fichier(dirA, "annexe.docx", nil)
	a31 := fichier(dirB, "2025-2026_31_0999999Z.pdf", acteDoc("31", "Convention", "", 1))
	a32 := fichier(dirB, "2025-2026_32_0999999Z.pdf", acteDoc("32", "Contrat", "", 1))
	pjB := fichier(dirB, "photo.jpg", nil)

	res := e.g.Importer([]Demande{{Chemin: pjA, PieceJointe: true, Acte: uai + "/2025-2026/30"}, {Chemin: a30}, {Chemin: a31}, {Chemin: a32}, {Chemin: pjB, PieceJointe: true}})
	if res[0].Statut != ResPJ || res[0].ActeID != e.acte("30").ID {
		t.Errorf("pièce rattachée à l'acte choisi : %+v", res[0])
	}
	if res[4].Statut != ResPJAttente {
		t.Fatalf("pièce en attente : %+v", res[4])
	}
	l, err := e.g.PiecesEnAttente()
	if err != nil || len(l) != 1 {
		t.Fatalf("pièces en attente : %+v, %v", l, err)
	}
	props := l[0].Propositions
	if len(props) != 2 || props[0].Raisons[0] != "même dossier que l'acte" {
		t.Errorf("propositions de la pièce du dossier B : %+v", props)
	}
	// Un acte importé plus tard depuis le même dossier sert aussi d'indice.
	if got := e.g.ActesDuDossier(dirB); len(got) != 2 {
		t.Errorf("actes du dossier B : %v", got)
	}
}
