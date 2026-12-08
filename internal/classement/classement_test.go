package classement

import "testing"

func TestClasser(t *testing.T) {
	c := Defaut()
	cases := []struct{ objet, delib, want string }{
		{"Budget initial", "", "Budget et Finances"},
		{"Décision budgétaire modificative soumise au vote", "", "Budget et Finances"},
		{"Principe Londres", "Le CA valide le principe d'une sortie", "Voyages scolaires"},
		{"Passation de conventions, de contrats et de marchés", "Convention d'occupation précaire", "Conventions"},
		{"Passation de conventions, de contrats et de marchés", "Contrat de maintenance des photocopieurs", "Contrats et Marchés"},
		{"Passation de conventions, de contrats et de marchés", "Voyage à Rome : contrat avec le transporteur", "Voyages scolaires"},
		{"Passation de conventions, de contrats et de marchés", "", "Contrats et Marchés"},
		{"Tarifs des ventes des produits et de prestations de services réalisés par l'établissement", "Tarifs de la restauration", "Règlements et Chartes"},
		{"Délégation de signature", "", "Délégations de signature"},
		{"Acceptation de dons et legs", "Don de l'association sportive", "Dons"},
		{"Acceptation de dons et legs", "Don pour le voyage à Rome", "Dons"},
		{"Passation de conventions, de contrats et de marchés", "Remboursement FMD des personnels", "Contrats et Marchés"},
		{"Accès aux données", "", ARanger},
		{"CR CA précédent", "", "Vie du CA"},
		{"Règlement intérieur (avec ou sans modification)", "", "Règlements et Chartes"},
		{"Durée d'amortissements", "", "Budget et Finances"},
		{"Objet sans indice", "Texte sans indice", ARanger},
	}
	for _, tc := range cases {
		if got := c.Classer(tc.objet, tc.delib); got.Categorie != tc.want {
			t.Errorf("%q / %q : %q (%s), attendu %q", tc.objet, tc.delib, got.Categorie, got.Raison, tc.want)
		}
	}
}

func TestSimplifier(t *testing.T) {
	if got := simplifier("  Clé de répartiton SRH / ALO — d’objectif "); got != "cle de repartiton srh alo d' objectif" {
		t.Errorf("simplifier = %q", got)
	}
}
