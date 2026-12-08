package ged

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"organact/internal/classement"
	"organact/internal/store"
)

// Les règles de classement sont enregistrées dans la base (paramètre
// cleRegles, en JSON) ; la liste des catégories est la table categories.
const cleRegles = "classement_regles"

// chargerClassement lit les règles enregistrées ; à défaut, celles d'origine.
func (g *GED) chargerClassement() error {
	q := g.st.DB()
	cfg := g.defaut
	if v, err := store.Parametre(q, cleRegles, ""); err != nil {
		return err
	} else if v != "" {
		var lu classement.Config
		if err := json.Unmarshal([]byte(v), &lu); err != nil {
			return fmt.Errorf("règles de classement illisibles : %w", err)
		}
		cfg.Regles, cfg.Generiques = lu.Regles, lu.Generiques
	}
	cats, err := store.Categories(q)
	if err != nil {
		return err
	}
	cfg.Categories = nil
	for _, c := range cats {
		cfg.Categories = append(cfg.Categories, c.Nom)
	}
	g.classement = cfg
	return nil
}

func (g *GED) enregistrerClassement(q store.Q) error {
	data, err := json.Marshal(classement.Config{Regles: g.classement.Regles, Generiques: g.classement.Generiques})
	if err != nil {
		return err
	}
	return store.SetParametre(q, cleRegles, string(data))
}

// Classement renvoie les règles de classement en vigueur.
func (g *GED) Classement() classement.Config { return g.classement }

// ProposerCategorie applique les règles en vigueur (essai depuis les paramètres).
func (g *GED) ProposerCategorie(objet, deliberation string) classement.Resultat {
	return g.classement.Classer(objet, deliberation)
}

// EnregistrerRegles remplace les mots-clés des règles. Les catégories
// inconnues sont refusées ; les mots-clés vides sont ignorés.
func (g *GED) EnregistrerRegles(regles []classement.Regle) error {
	propres := []classement.Regle{}
	for _, r := range regles {
		if !slices.Contains(g.classement.Categories, r.Categorie) {
			return fmt.Errorf("catégorie inconnue : %s", r.Categorie)
		}
		var mots []string
		for _, m := range r.MotsCles {
			if m = strings.TrimSpace(m); m != "" {
				mots = append(mots, m)
			}
		}
		if len(mots) > 0 {
			propres = append(propres, classement.Regle{Categorie: r.Categorie, MotsCles: mots})
		}
	}
	ancien := g.classement.Regles
	g.classement.Regles = propres
	if err := g.st.Tx(func(q store.Q) error {
		if err := g.enregistrerClassement(q); err != nil {
			return err
		}
		return store.Journaliser(q, "parametres", 0, "règles de classement modifiées")
	}); err != nil {
		g.classement.Regles = ancien
		return err
	}
	return nil
}

// RetablirRegles revient aux règles d'origine (pour les catégories qui
// existent encore).
func (g *GED) RetablirRegles() error {
	var regles []classement.Regle
	for _, r := range g.defaut.Regles {
		if slices.Contains(g.classement.Categories, r.Categorie) {
			regles = append(regles, r)
		}
	}
	g.classement.Generiques = g.defaut.Generiques
	return g.EnregistrerRegles(regles)
}

// AjouterCategorie crée une catégorie.
func (g *GED) AjouterCategorie(nom string) error {
	nom = strings.TrimSpace(nom)
	if nom == "" {
		return errors.New("le nom de la catégorie est vide")
	}
	if slices.Contains(g.classement.Categories, nom) {
		return store.ErrCategorieExiste
	}
	if _, err := store.CategorieID(g.st.DB(), nom); err != nil {
		return err
	}
	return g.chargerClassement()
}

// OrdonnerCategories enregistre l'ordre des catégories.
func (g *GED) OrdonnerCategories(ids []int64) error {
	if err := g.st.Tx(func(q store.Q) error { return store.OrdonnerCategories(q, ids) }); err != nil {
		return err
	}
	return g.chargerClassement()
}

// RenommerCategorie renomme une catégorie : les dossiers de ses actes sont
// déplacés et les règles mises à jour.
func (g *GED) RenommerCategorie(id int64, nom string) error {
	q := g.st.DB()
	c, err := store.CategorieParID(q, id)
	if err != nil || c == nil {
		return errors.Join(errors.New("catégorie introuvable"), err)
	}
	nom = strings.TrimSpace(nom)
	if nom == c.Nom {
		return nil
	}
	if c.Nom == classement.ARanger {
		return errors.New("la catégorie « " + classement.ARanger + " » ne peut pas être renommée")
	}
	if err := store.RenommerCategorie(q, id, nom); err != nil {
		return err
	}
	g.classement.RenommerCategorie(c.Nom, nom)
	if err := g.enregistrerClassement(q); err != nil {
		return err
	}
	_ = store.Journaliser(q, "parametres", 0, fmt.Sprintf("catégorie « %s » renommée en « %s »", c.Nom, nom))
	return g.reclasser(id, nom)
}

// SupprimerCategorie supprime une catégorie ; ses actes passent dans la
// catégorie vers (leurs dossiers sont déplacés).
func (g *GED) SupprimerCategorie(id, vers int64) error {
	q := g.st.DB()
	c, err := store.CategorieParID(q, id)
	if err != nil || c == nil {
		return errors.Join(errors.New("catégorie introuvable"), err)
	}
	if c.Nom == classement.ARanger {
		return errors.New("la catégorie « " + classement.ARanger + " » ne peut pas être supprimée")
	}
	cible, err := store.CategorieParID(q, vers)
	if err != nil {
		return err
	}
	ids, err := store.ActesDeCategorie(q, id)
	if err != nil {
		return err
	}
	if len(ids) > 0 && (cible == nil || cible.ID == id) {
		return errors.New("choisissez la catégorie qui recevra les actes")
	}
	if len(ids) > 0 {
		if err := g.reclasser(id, cible.Nom); err != nil {
			return err
		}
	}
	remplacement := classement.ARanger
	if cible != nil {
		remplacement = cible.Nom
	}
	if err := store.SupprimerCategorie(q, id); err != nil {
		return err
	}
	g.classement.SupprimerCategorie(c.Nom, remplacement)
	if err := g.enregistrerClassement(q); err != nil {
		return err
	}
	_ = store.Journaliser(q, "parametres", 0, fmt.Sprintf("catégorie « %s » supprimée, actes reclassés dans « %s »", c.Nom, remplacement))
	return g.chargerClassement()
}

// reclasser range les actes de la catégorie id dans la catégorie nommée nom
// (dossiers déplacés un par un).
func (g *GED) reclasser(id int64, nom string) error {
	ids, err := store.ActesDeCategorie(g.st.DB(), id)
	if err != nil {
		return err
	}
	var echecs []string
	for _, a := range ids {
		if err := g.ChangerCategorie(a, nom); err != nil {
			echecs = append(echecs, err.Error())
		}
	}
	if err := g.chargerClassement(); err != nil {
		return err
	}
	if len(echecs) > 0 {
		return fmt.Errorf("%d acte(s) non déplacé(s) : %s", len(echecs), echecs[0])
	}
	return nil
}
