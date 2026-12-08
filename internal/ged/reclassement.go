package ged

import (
	"organact/internal/classement"
	"organact/internal/store"
)

// Reclassement est un acte dont la catégorie diffère de celle que
// proposeraient les règles en vigueur.
type Reclassement struct {
	ActeID   int64  `json:"acteId"`
	Numero   string `json:"numero"`
	Annee    string `json:"annee"`
	Titre    string `json:"titre"`
	Actuelle string `json:"actuelle"`
	Proposee string `json:"proposee"`
	Raison   string `json:"raison"`
}

// PropositionsReclassement liste les actes que les règles classeraient
// ailleurs. Une proposition « À ranger » n'est pas faite pour un acte déjà
// classé : faute d'indice, la catégorie choisie par l'utilisateur prévaut.
func (g *GED) PropositionsReclassement() ([]Reclassement, error) {
	q := g.st.DB()
	actes, err := store.TousActes(q)
	if err != nil {
		return nil, err
	}
	cats, _ := store.Categories(q)
	noms := map[int64]string{}
	for _, c := range cats {
		noms[c.ID] = c.Nom
	}
	out := []Reclassement{}
	for _, a := range actes {
		r := g.classement.Classer(a.Objet, a.Deliberation)
		actuelle := noms[a.CategorieID]
		if r.Categorie == actuelle || r.Categorie == classement.ARanger {
			continue
		}
		out = append(out, Reclassement{ActeID: a.ID, Numero: a.Numero, Annee: a.Annee, Titre: titreActe(a),
			Actuelle: actuelle, Proposee: r.Categorie, Raison: r.Raison})
	}
	return out, nil
}
