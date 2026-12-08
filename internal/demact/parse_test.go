package demact

import (
	"strings"
	"testing"
	"time"
)

// Toutes les données de ces tests sont fictives (établissement, UAI,
// personnes). Elles reproduisent la mise en page des documents Dém'Act.

func lines(s string) []string { return strings.Split(strings.TrimSpace(s), "\n") }

func date(y, m, d int) time.Time { return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC) }

const acteCATR = `
0999999Z
ACADEMIE D'EXEMPLE
COLLEGE DES TESTS
1 RUE FICTIVE
99000 VILLE-TEST CEDEX
Tel : 0100000000
ACTE TRANSMISSIBLE DU CONSEIL D'ADMINISTRATION
Objet : Décision budgétaire modificative soumise au vote
Numéro de séance : 4
Numéro d'enregistrement : 39
Année scolaire : 2025-2026
Nombre de membres du CA : 30
Quorum : 16
Nombre de présents : 19
Le conseil d'administration
Convoqué le : 27/03/2026
Réuni le : 09/04/2026
Sous la présidence de : Camille Martin
Conformément aux dispositions du code de l'éducation, article R.421-25
Vu
- le code de l'éducation, notamment les articles L.421-12, R.421-20
Exercice : 2026
Numéro de la DBM : 2600003
Pièce(s) jointe(s)
[X] Oui       [   ] Non       Nombre: 3
Libellé de la délibération : Sur le rapport du chef d’établissement, le conseil d'administration
Le CA valide la DBM suivante, comprenant :
- Prélèvement à hauteur de 1 000 €
Résultats du vote
Suffrages exprimés :19
Pour :18
Contre :1
Abstentions :0
Blancs :0
Nuls :0
Ce document est au format électronique. Il est porteur d'une signature électronique apposée au moment de sa signature par le responsable authentifié de l'entité.
`

func TestParseActeCA(t *testing.T) {
	doc := Parse(lines(acteCATR), `C:\Actes\2025-2026_39_0999999Z.pdf`)
	if doc.Kind != KindActe {
		t.Fatalf("Kind = %q, attendu acte", doc.Kind)
	}
	if len(doc.Alertes) != 0 {
		t.Errorf("alertes inattendues : %v", doc.Alertes)
	}
	a := doc.Acte
	want := Ref{"2025-2026", "39", "0999999Z"}
	if a.Ref != want || doc.Ref != want {
		t.Errorf("Ref = %+v, attendu %+v", a.Ref, want)
	}
	if a.Categorie != CategorieTR || a.Emetteur != EmetteurCA {
		t.Errorf("catégorie/émetteur = %s/%s", a.Categorie, a.Emetteur)
	}
	if a.Objet != "Décision budgétaire modificative soumise au vote" {
		t.Errorf("Objet = %q", a.Objet)
	}
	if a.Etablissement.Nom != "COLLEGE DES TESTS" || a.Etablissement.Academie != "ACADEMIE D'EXEMPLE" ||
		len(a.Etablissement.Adresse) != 2 {
		t.Errorf("Etablissement = %+v", a.Etablissement)
	}
	s := a.Seance
	if s == nil || s.Numero != 4 || s.Membres != 30 || s.Quorum != 16 || s.Presents != 19 ||
		!s.ConvoqueLe.Equal(date(2026, 3, 27)) || !s.ReunieLe.Equal(date(2026, 4, 9)) || s.Presidence != "Camille Martin" {
		t.Errorf("Seance = %+v", s)
	}
	if a.PiecesJointes != 3 {
		t.Errorf("PiecesJointes = %d, attendu 3", a.PiecesJointes)
	}
	if a.Vote == nil || *a.Vote != (Vote{Exprimes: 19, Pour: 18, Contre: 1}) {
		t.Errorf("Vote = %+v", a.Vote)
	}
	if a.Champs["Exercice"] != "2026" || a.Champs["Numéro de la DBM"] != "2600003" {
		t.Errorf("Champs = %v", a.Champs)
	}
	if !strings.HasPrefix(a.Deliberation, "Sur le rapport du chef d'établissement") ||
		!strings.Contains(a.Deliberation, "1 000 €") || strings.Contains(a.Deliberation, "Suffrages") {
		t.Errorf("Deliberation = %q", a.Deliberation)
	}
}

const acteCE = `
0999999Z
ACADEMIE D'EXEMPLE
COLLEGE DES TESTS
1 RUE FICTIVE
99000 VILLE-TEST CEDEX
Tel : 0100000000
ACTE NON TRANSMISSIBLE DU CHEF D'ETABLISSEMENT
Compétence exclusive
Objet : Délégation de signature
Numéro d'enregistrement :1
Année scolaire : 2025-2026
Vu
- le code de l'éducation, notamment les articles L.421-3, R.421-13
Le chef d'établissement délègue sa signature
Pour les domaines suivants :
Ordres de mission des personnels
A
Nom :DUPONT
Prénom :Alex
Fonction :Principal adjoint
Pièce(s) jointe(s)
[X] Oui [ ] Non Nombre: 1
Ce document est au format électronique.
`

func TestParseActeCE(t *testing.T) {
	doc := Parse(lines(acteCE), "")
	a := doc.Acte
	if doc.Kind != KindActe || a.Categorie != CategorieNTR || a.Emetteur != EmetteurCE || !a.CompetenceExclusive {
		t.Fatalf("acte CE mal reconnu : %+v", a)
	}
	if a.Seance != nil || a.Vote != nil {
		t.Errorf("un acte CE n'a ni séance ni vote : %+v %+v", a.Seance, a.Vote)
	}
	if a.Numero != "1" || a.PiecesJointes != 1 || a.Champs["Nom"] != "DUPONT" || a.Champs["Fonction"] != "Principal adjoint" {
		t.Errorf("champs = %s %d %v", a.Numero, a.PiecesJointes, a.Champs)
	}
	if len(doc.Alertes) != 0 {
		t.Errorf("alertes inattendues : %v", doc.Alertes)
	}
}

func TestParseActeRectificatifEtCP(t *testing.T) {
	txt := `
0999999Z
ACADEMIE D'EXEMPLE
LYCEE DES TESTS
ACTE TRANSMISSIBLE DE LA COMMISSION PERMANENTE
Objet : Passation de conventions, de contrats et de marchés
Numéro de séance : 2
Numéro d'enregistrement : 4-1
Annule et remplace l’acte n° 4 - 2026-2027
Année scolaire : 2026-2027
Réuni le : 03/11/2026
Pièce(s) jointe(s)
[X] Oui Nombre: 2
`
	doc := Parse(lines(txt), "2026-2027_4-1_0999999Z-1.pdf")
	a := doc.Acte
	if a.Emetteur != EmetteurCP || a.Numero != "4-1" || a.Remplace != "4" || a.PiecesJointes != 2 {
		t.Errorf("rectificatif CP mal lu : %+v", a)
	}
	if len(doc.Alertes) != 0 {
		t.Errorf("alertes inattendues : %v", doc.Alertes)
	}
}

func TestParseActeIncoherentAvecNomDeFichier(t *testing.T) {
	doc := Parse(lines(acteCATR), "2025-2026_40_0999999Z.pdf")
	if len(doc.Alertes) != 1 || !strings.Contains(doc.Alertes[0], "numéro d'enregistrement") {
		t.Errorf("alertes = %v", doc.Alertes)
	}
	if doc.Ref.Numero != "39" {
		t.Errorf("le texte doit faire foi : Numero = %q", doc.Ref.Numero)
	}
}

func TestParseRecepisse(t *testing.T) {
	txt := `
Récépissé de transmission aux autorités de contrôle
Année scolaire : 2026-2027
N° acte : 18
Objet : Passation de conventions, de contrats et de marchés
N° EPLE : 0999999Z
Emetteur : Conseil d'administration
Etablissement : COLLEGE DES TESTS 99000 VILLE-TEST CEDEX
Date de validation : 04/12/2026
Signataire : Camille MARTIN
Date de transmission : 2026-12-04 17:12:43
Transmetteur : Camille Martin
Destinataire(s) :
RECTORAT ACADEMIE D'EXEMPLE
CONSEIL DEPARTEMENTAL FICTIF
Ce document est au format électronique.
`
	doc := Parse(lines(txt), "RT_2026-2027_18_0999999Z.pdf")
	r := doc.Recepisse
	if doc.Kind != KindRecepisse || r == nil {
		t.Fatalf("Kind = %q", doc.Kind)
	}
	if doc.Ref != (Ref{"2026-2027", "18", "0999999Z"}) || r.Emetteur != EmetteurCA {
		t.Errorf("Ref = %+v, émetteur %s", doc.Ref, r.Emetteur)
	}
	if !r.DateTransmission.Equal(time.Date(2026, 12, 4, 17, 12, 43, 0, time.UTC)) || !r.DateValidation.Equal(date(2026, 12, 4)) {
		t.Errorf("dates = %v %v", r.DateValidation, r.DateTransmission)
	}
	if len(r.Destinataires) != 2 || r.Destinataires[1] != "CONSEIL DEPARTEMENTAL FICTIF" {
		t.Errorf("Destinataires = %v", r.Destinataires)
	}
	if len(doc.Alertes) != 0 {
		t.Errorf("alertes inattendues : %v", doc.Alertes)
	}
}

func TestParseAccuse(t *testing.T) {
	txt := `
Accusé de réception d'un acte budgétaire
Identifiant : 00000000-0000-4000-8000-000000000000
Année scolaire : 2025-2026
N° acte : 49
Objet : Décision budgétaire modificative soumise au vote
N° EPLE : 0999999Z
Emetteur : Conseil d'administration
Date de validation : 10/07/2026
Date de transmission : 2026-07-10 08:42:03
Destinataire :
CONSEIL DEPARTEMENTAL FICTIF
Date de réception par l'acl : 2026-07-10 08:42:03
`
	doc := Parse(lines(txt), "AR_CT_2025-2026_49_0999999Z.pdf")
	a := doc.Accuse
	if doc.Kind != KindAccuse || a.Autorite != AutoriteCT || a.Identifiant == "" || a.DateReception.IsZero() {
		t.Errorf("accusé mal lu : %+v", a)
	}
	if len(a.Destinataires) != 1 {
		t.Errorf("Destinataires = %v", a.Destinataires)
	}
	// Sans nom de fichier, l'autorité se déduit du destinataire.
	if Parse(lines(txt), "").Accuse.Autorite != AutoriteCT {
		t.Error("autorité non déduite du destinataire")
	}
}

func TestParseBordereau(t *testing.T) {
	txt := `
BIEN_20252026_33_0999999Z_251204130421
0999000A
ACADEMIE D'EXEMPLE
RECTORAT ACADEMIE D'EXEMPLE
1 BOULEVARD FICTIF
BORDEREAU D'INSTRUCTION
Objet de l'acte : Budget initial
Etablissement émetteur de l'acte : COLLEGE DES TESTS-0999999Z
Numéro de séance : 2
Numéro d'enregistrement de l'acte : 33
Année scolaire : 2025-2026
Pour le recteur, et par délégation
Décision : Validation avec observations
Commentaire :
Pièce(s) jointe(s) : Non
Observations :
Observation n°1 : Le fonds de roulement indiqué est erroné.
Il convient de le corriger.
Observation n°2 : Acte relatif à l'exercice 2025
Signature Numerique
Ce document est au format électronique.
`
	doc := Parse(lines(txt), "BIEN_20252026_33_0999999Z_251204130421.pdf")
	b := doc.Bordereau
	if doc.Kind != KindBordereau || b == nil {
		t.Fatalf("Kind = %q", doc.Kind)
	}
	if doc.Ref != (Ref{"2025-2026", "33", "0999999Z"}) || b.Autorite != AutoriteEN || b.AutoriteNom != "RECTORAT ACADEMIE D'EXEMPLE" {
		t.Errorf("bordereau = %+v", b)
	}
	if b.Decision != "Validation avec observations" || b.NumeroSeance != 2 || b.PiecesJointes {
		t.Errorf("décision = %q, séance %d, PJ %v", b.Decision, b.NumeroSeance, b.PiecesJointes)
	}
	if len(b.Observations) != 2 || b.Observations[0] != "Le fonds de roulement indiqué est erroné. Il convient de le corriger." {
		t.Errorf("Observations = %q", b.Observations)
	}
	if !b.DateInstruction.Equal(time.Date(2025, 12, 4, 13, 4, 21, 0, time.UTC)) {
		t.Errorf("DateInstruction = %v", b.DateInstruction)
	}
	if len(doc.Alertes) != 0 {
		t.Errorf("alertes inattendues : %v", doc.Alertes)
	}
}

func TestParseDocumentInconnu(t *testing.T) {
	doc := Parse([]string{"ACTE D'ENGAGEMENT", "Marché public de fournitures"}, "engagement signé.pdf")
	if doc.Kind != KindInconnu || len(doc.Alertes) != 0 {
		t.Errorf("une pièce jointe ordinaire ne doit pas être reconnue : %+v", doc)
	}
}

func TestParseFileName(t *testing.T) {
	cases := []struct {
		name string
		kind Kind
		ref  Ref
		aut  Autorite
	}{
		{"2025-2026_39_0999999Z.pdf", KindActe, Ref{"2025-2026", "39", "0999999Z"}, ""},
		{"2025-2026_39_0999999Z - DBM 2026.pdf", KindActe, Ref{"2025-2026", "39", "0999999Z"}, ""},
		{"2026-2027_4-1_0999999Z-1.pdf", KindActe, Ref{"2026-2027", "4-1", "0999999Z"}, ""},
		{"RT_2026-2027_18_0999999Z.pdf", KindRecepisse, Ref{"2026-2027", "18", "0999999Z"}, ""},
		{"AR_EN_2025-2026_49_0999999Z.pdf", KindAccuse, Ref{"2025-2026", "49", "0999999Z"}, AutoriteEN},
		{"BICT_20262027_15_0999999Z_261207144610-2.pdf", KindBordereau, Ref{"2026-2027", "15", "0999999Z"}, AutoriteCT},
	}
	for _, c := range cases {
		fn, ok := ParseFileName(`D:\Dossier\` + c.name)
		if !ok || fn.Kind != c.kind || fn.Ref != c.ref || fn.Autorite != c.aut {
			t.Errorf("%s : %+v (ok=%v)", c.name, fn, ok)
		}
	}
	for _, name := range []string{"Contrat signé.pdf", "P01604_2026_05_202605051343_TAC.pdf", "2025_39_0999999Z.pdf"} {
		if _, ok := ParseFileName(name); ok {
			t.Errorf("%s ne devrait pas être reconnu", name)
		}
	}
}

func TestParseExport(t *testing.T) {
	csvData := "\xEF\xBB\xBF\"N°séance\",\"N°enregistrement\",\"Date\",\"Objet de l'acte\",\"Type\",\"Etat\"\n" +
		"\"1\",\"16\",\"06/11/2025\",\"Décision budgétaire modificative soumise au vote\",\"TR\",\"Validé\"\n" +
		"\"\",\"3\",\"01/09/2025\",\"Délégation de signature\",\"NTR\",\"Validé\"\n"
	rows, err := ParseExport(strings.NewReader(csvData))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("%d lignes, attendu 2", len(rows))
	}
	r := rows[0]
	if r.NumeroSeance != 1 || r.Numero != "16" || !r.Date.Equal(date(2025, 11, 6)) || r.Categorie != CategorieTR || r.Etat != "Validé" {
		t.Errorf("ligne 1 = %+v", r)
	}
	if rows[1].NumeroSeance != 0 || rows[1].Categorie != CategorieNTR {
		t.Errorf("ligne 2 = %+v", rows[1])
	}
	if _, err := ParseExport(strings.NewReader("a;b;c\n1;2;3\n")); err == nil {
		t.Error("un CSV quelconque doit être refusé")
	}
}
