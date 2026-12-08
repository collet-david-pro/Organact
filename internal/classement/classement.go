// Package classement propose une catégorie thématique pour un acte, d'après
// son objet et le texte de sa délibération.
//
// Les catégories et leurs mots-clés sont des données : la liste par défaut
// reprend un classement réel d'établissement et l'utilisateur pourra la
// modifier. Le résultat est toujours une proposition, que l'utilisateur
// confirme ou corrige.
package classement

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// ARanger est la catégorie des actes qu'aucune règle ne permet de classer.
const ARanger = "À ranger"

// Regle associe des mots-clés à une catégorie. Un mot-clé reconnaît un mot
// qui commence par lui (« amortissement » reconnaît « amortissements ») ; un
// mot-clé terminé par « = » ne reconnaît que le mot exact (« don= » ne
// reconnaît pas « données »). Un mot-clé de plusieurs mots reconnaît
// l'expression.
type Regle struct {
	Categorie string
	MotsCles  []string
}

// Modele décrit un modèle d'acte Dém'Act dont l'objet est générique : la
// catégorie se lit alors dans la délibération, parmi Possibles (toutes les
// catégories si la liste est vide), et à défaut c'est Defaut. Sans
// LireDeliberation, la catégorie est toujours Defaut.
type Modele struct {
	Objet            string
	Defaut           string
	LireDeliberation bool
	Possibles        []string
}

// Config est l'ensemble des règles de classement.
type Config struct {
	Categories []string
	Regles     []Regle  // évaluées dans l'ordre : la première qui répond gagne
	Generiques []Modele // modèles dont l'objet ne dit pas la catégorie
}

// Resultat est une proposition de classement.
type Resultat struct {
	Categorie string
	// Raison explique la proposition à l'utilisateur (« mot "convention"
	// dans la délibération »).
	Raison string
}

// Defaut renvoie la configuration d'origine.
func Defaut() Config {
	return Config{
		Categories: []string{
			"Budget et Finances", "Contrats et Marchés", "Conventions", "Voyages scolaires", "Dons",
			"Délégations de signature", "Personnel et RH", "Protocoles et Projets",
			"Règlements et Chartes", "Vie du CA", "Documents annexes", ARanger,
		},
		Regles: []Regle{
			{"Voyages scolaires", []string{"voyage", "sejour", "echange", "ech fr", "fr-all", "fr all", "principe", "sortie"}},
			{"Délégations de signature", []string{"delegation", "intenter ou de defendre en justice"}},
			{"Dons", []string{"don=", "dons=", "legs"}},
			{"Budget et Finances", []string{"budget", "compte financier", "amortissement", "bop", "srh", "alo=",
				"reliquat", "non valeur", "fonds de roulement", "prelevement", "dbm", "bilan"}},
			{"Personnel et RH", []string{"recrutement", "licenciement", "dotation horaire", "dhg", "structure pedagogique",
				"heures sup", "hsa", "indemnite", "imp=", "forfait mobilite", "fmd", "fonctionnement pedagogique", "proposition au recteur"}},
			{"Règlements et Chartes", []string{"reglement interieur", "charte", "tarif"}},
			{"Protocoles et Projets", []string{"protocole", "projet d'etablissement", "phare", "contrat d'objectif",
				"prevention", "pause numerique", "classe relais", "adhesion", "groupement", "centrale d'achat"}},
			{"Vie du CA", []string{"cr=", "compte rendu", "compte-rendu", "proces-verbal", "proces verbal",
				"installation des commissions", "installations des commissions", "commission"}},
			{"Conventions", []string{"convention"}},
			{"Contrats et Marchés", []string{"contrat", "marche", "devis", "accord-cadre", "accord cadre", "avenant",
				"location", "maintenance", "ugap", "mapa"}},
		},
		Generiques: []Modele{
			{Objet: "Passation de conventions, de contrats et de marchés", Defaut: "Contrats et Marchés", LireDeliberation: true,
				Possibles: []string{"Voyages scolaires", "Conventions", "Contrats et Marchés"}},
			{Objet: "Tarifs des ventes des produits et de prestations de services réalisés par l'établissement", Defaut: "Règlements et Chartes"},
			{Objet: "Acceptation de dons et legs", Defaut: "Dons"},
			{Objet: "Modèle vierge du Conseil d'administration", Defaut: ARanger, LireDeliberation: true},
			{Objet: "Modèle vierge du Chef d'établissement", Defaut: ARanger, LireDeliberation: true},
		},
	}
}

// Classer propose une catégorie pour un acte.
func (c Config) Classer(objet, deliberation string) Resultat {
	gen := c.generique(objet)
	if gen == nil {
		if r, mot, ok := c.chercher(objet, nil); ok {
			return Resultat{r, `mot « ` + mot + ` » dans l'objet`}
		}
	}
	if gen == nil || gen.LireDeliberation {
		var possibles []string
		if gen != nil {
			possibles = gen.Possibles
		}
		if r, mot, ok := c.chercher(deliberation, possibles); ok {
			return Resultat{r, `mot « ` + mot + ` » dans la délibération`}
		}
	}
	if gen != nil {
		return Resultat{gen.Defaut, "modèle d'acte « " + gen.Objet + " »"}
	}
	return Resultat{ARanger, "aucun indice reconnu"}
}

// EstGenerique indique un objet qui ne dit pas de quoi parle l'acte
// (« Passation de conventions, de contrats et de marchés ») : le titre de
// l'acte se lit alors dans sa délibération.
func (c Config) EstGenerique(objet string) bool { return c.generique(objet) != nil }

func (c Config) generique(objet string) *Modele {
	o := simplifier(objet)
	for i := range c.Generiques {
		if simplifier(c.Generiques[i].Objet) == o {
			return &c.Generiques[i]
		}
	}
	return nil
}

func (c Config) chercher(texte string, possibles []string) (categorie, mot string, ok bool) {
	t := " " + simplifier(texte) + " "
	if strings.TrimSpace(t) == "" {
		return "", "", false
	}
	for _, r := range c.Regles {
		if len(possibles) > 0 && !slices.Contains(possibles, r.Categorie) {
			continue
		}
		for _, m := range r.MotsCles {
			exact := strings.HasSuffix(m, "=")
			k := simplifier(strings.TrimSuffix(m, "="))
			needle := " " + k
			if exact {
				needle += " "
			}
			if strings.Contains(t, needle) {
				return r.Categorie, strings.TrimSuffix(m, "="), true
			}
		}
	}
	return "", "", false
}

// simplifier met un texte en minuscules, sans accents, et remplace la
// ponctuation par des espaces, sauf le trait d'union (« compte-rendu »).
// L'apostrophe est gardée mais suivie d'une espace : « d'amortissements »
// devient « d' amortissements », où le mot « amortissements » est reconnu.
func simplifier(s string) string {
	var b strings.Builder
	space := true
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		switch {
		case unicode.Is(unicode.Mn, r):
			continue
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-':
			b.WriteRune(r)
			space = false
		case r == '\'' || r == '’':
			b.WriteString("' ")
			space = true
		default:
			if !space {
				b.WriteByte(' ')
				space = true
			}
		}
	}
	return strings.TrimSpace(b.String())
}
