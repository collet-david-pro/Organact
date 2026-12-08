package store

import (
	"errors"
	"strings"
)

// ErrCategorieExiste signale un nom de catégorie déjà pris.
var ErrCategorieExiste = errors.New("une catégorie porte déjà ce nom")

// RenommerCategorie change le nom d'une catégorie (sans toucher aux dossiers :
// voir ged.RenommerCategorie).
func RenommerCategorie(q Q, id int64, nom string) error {
	nom = strings.TrimSpace(nom)
	if nom == "" {
		return errors.New("le nom de la catégorie est vide")
	}
	var autre int64
	if err := q.QueryRowContext(bg, "SELECT COUNT(*) FROM categories WHERE nom = ? AND id <> ?", nom, id).Scan(&autre); err != nil {
		return err
	}
	if autre > 0 {
		return ErrCategorieExiste
	}
	_, err := q.ExecContext(bg, "UPDATE categories SET nom = ? WHERE id = ?", nom, id)
	return err
}

// SupprimerCategorie supprime une catégorie (ses actes doivent avoir été
// reclassés auparavant).
func SupprimerCategorie(q Q, id int64) error {
	var n int
	if err := q.QueryRowContext(bg, "SELECT COUNT(*) FROM actes WHERE categorie_id = ?", id).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return errors.New("la catégorie contient encore des actes")
	}
	_, err := q.ExecContext(bg, "DELETE FROM categories WHERE id = ?", id)
	return err
}

// OrdonnerCategories enregistre l'ordre d'affichage des catégories.
func OrdonnerCategories(q Q, ids []int64) error {
	for i, id := range ids {
		if _, err := q.ExecContext(bg, "UPDATE categories SET ordre = ? WHERE id = ?", i, id); err != nil {
			return err
		}
	}
	return nil
}

// CategorieParID renvoie une catégorie, ou nil.
func CategorieParID(q Q, id int64) (*Categorie, error) {
	cats, err := Categories(q)
	if err != nil {
		return nil, err
	}
	for _, c := range cats {
		if c.ID == id {
			return &c, nil
		}
	}
	return nil, nil
}

// ActesDeCategorie renvoie les identifiants des actes d'une catégorie.
func ActesDeCategorie(q Q, id int64) ([]int64, error) {
	rows, err := q.QueryContext(bg, "SELECT id FROM actes WHERE categorie_id = ? ORDER BY id", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var a int64
		if err := rows.Scan(&a); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// NombreActesParCategorie renvoie le nombre d'actes de chaque catégorie.
func NombreActesParCategorie(q Q) (map[int64]int, error) {
	rows, err := q.QueryContext(bg, "SELECT categorie_id, COUNT(*) FROM actes WHERE categorie_id IS NOT NULL GROUP BY categorie_id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]int{}
	for rows.Next() {
		var id int64
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// ModifierEtablissement enregistre le nom et l'adresse d'un établissement
// (créé s'il est inconnu).
func ModifierEtablissement(q Q, e Etablissement) error {
	if !reUAI.MatchString(e.UAI) {
		return errors.New("UAI invalide (7 chiffres et une lettre, par exemple 0999999Z)")
	}
	_, err := q.ExecContext(bg, `INSERT INTO etablissements (uai, nom, academie, adresse) VALUES (?, ?, ?, ?)
		ON CONFLICT(uai) DO UPDATE SET nom = excluded.nom, academie = excluded.academie, adresse = excluded.adresse`,
		e.UAI, strings.TrimSpace(e.Nom), strings.TrimSpace(e.Academie), strings.TrimSpace(e.Adresse))
	return err
}
