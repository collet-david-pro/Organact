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
	Categorie string   `json:"categorie"`
	MotsCles  []string `json:"motsCles"`
}

// Modele décrit un modèle d'acte Dém'Act dont l'objet est générique : la
// catégorie se lit alors dans la délibération, parmi Possibles (toutes les
// catégories si la liste est vide), et à défaut c'est Defaut. Sans
// LireDeliberation, la catégorie est toujours Defaut.
type Modele struct {
	Objet            string   `json:"objet"`
	Defaut           string   `json:"defaut"`
	LireDeliberation bool     `json:"lireDeliberation"`
	Possibles        []string `json:"possibles"`
}

// Config est l'ensemble des règles de classement.
type Config struct {
	Categories []string `json:"categories"`
	Regles     []Regle  `json:"regles"`     // évaluées dans l'ordre : la première qui répond gagne
	Generiques []Modele `json:"generiques"` // modèles dont l'objet ne dit pas la catégorie
}

// RenommerCategorie reporte le nouveau nom d'une catégorie dans les règles.
func (c *Config) RenommerCategorie(ancien, nouveau string) {
	for i := range c.Regles {
		if c.Regles[i].Categorie == ancien {
			c.Regles[i].Categorie = nouveau
		}
	}
	for i := range c.Generiques {
		m := &c.Generiques[i]
		if m.Defaut == ancien {
			m.Defaut = nouveau
		}
		for j := range m.Possibles {
			if m.Possibles[j] == ancien {
				m.Possibles[j] = nouveau
			}
		}
	}
	for i := range c.Categories {
		if c.Categories[i] == ancien {
			c.Categories[i] = nouveau
		}
	}
}

// SupprimerCategorie retire une catégorie des règles ; les modèles qui y
// renvoyaient renvoient vers remplacement.
func (c *Config) SupprimerCategorie(nom, remplacement string) {
	regles := c.Regles[:0]
	for _, r := range c.Regles {
		if r.Categorie != nom {
			regles = append(regles, r)
		}
	}
	c.Regles = regles
	for i := range c.Generiques {
		m := &c.Generiques[i]
		if m.Defaut == nom {
			m.Defaut = remplacement
		}
		m.Possibles = slices.DeleteFunc(m.Possibles, func(p string) bool { return p == nom })
	}
	c.Categories = slices.DeleteFunc(c.Categories, func(p string) bool { return p == nom })
}

// Resultat est une proposition de classement.
type Resultat struct {
	Categorie string `json:"categorie"`
	// Raison explique la proposition à l'utilisateur (« mot "convention"
	// dans la délibération »).
	Raison string `json:"raison"`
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

// ClasserTexte propose une catégorie pour un texte libre (pièce jointe
// reçue à part) : la catégorie dont les mots-clés reviennent le plus souvent,
// les mots du titre (nom du fichier, premières lignes) comptant triple. À
// égalité, l'ordre des règles départage. Renvoie "" sans aucun mot-clé.
func (c Config) ClasserTexte(titre, texte string) Resultat {
	tt := " " + simplifier(titre) + " "
	tx := " " + simplifier(texte) + " "
	meilleur, score, motRetenu := "", 0, ""
	for _, r := range c.Regles {
		n, mot, max := 0, "", 0
		for _, m := range r.MotsCles {
			exact := strings.HasSuffix(m, "=")
			k := simplifier(strings.TrimSuffix(m, "="))
			if k == "" {
				continue
			}
			needle := " " + k
			if exact {
				needle += " "
			}
			c := 3*strings.Count(tt, needle) + strings.Count(tx, needle)
			n += c
			if c > max {
				max, mot = c, strings.TrimSuffix(m, "=")
			}
		}
		if n > score {
			meilleur, score, motRetenu = r.Categorie, n, mot
		}
	}
	if meilleur == "" {
		return Resultat{"", "aucun mot-clé reconnu"}
	}
	return Resultat{meilleur, "mot « " + motRetenu + " »"}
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
