package store

import (
	"database/sql"
	"errors"
	"path/filepath"
)

// TousDocuments renvoie tous les documents rangés (contrôle d'intégrité,
// sauvegarde, import).
func TousDocuments(q Q) ([]Document, error) {
	return scanDocuments(q.QueryContext(bg, "SELECT "+documentCols+" FROM documents ORDER BY id"))
}

// TexteDocument renvoie le texte indexé d'un document ("" s'il n'en a pas).
func TexteDocument(q Q, id int64) (string, error) {
	var t string
	err := q.QueryRowContext(bg, "SELECT texte FROM documents_texte WHERE rowid = ?", id).Scan(&t)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return t, err
}

// MettreAJourFichier enregistre le nouvel état d'un fichier (contrôle
// d'intégrité : nouvelle version acceptée, nouvel emplacement accepté).
func MettreAJourFichier(q Q, id int64, chemin, sha string, taille int64, modifieLe string) error {
	_, err := q.ExecContext(bg, "UPDATE documents SET chemin = ?, sha256 = ?, taille = ?, fichier_modifie_le = ? WHERE id = ?",
		chemin, sha, taille, modifieLe, id)
	return err
}

// LiensDocuments renvoie tous les rattachements de documents partagés.
func LiensDocuments(q Q) ([][3]int64, error) {
	rows, err := q.QueryContext(bg, "SELECT document_id, acte_id, ordre FROM document_liens")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out [][3]int64
	for rows.Next() {
		var l [3]int64
		if err := rows.Scan(&l[0], &l[1], &l[2]); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// ActesParDossier renvoie, pour chaque dossier thématique, ses actes.
func ActesParDossier(q Q) (map[int64][]int64, error) {
	rows, err := q.QueryContext(bg, "SELECT dossier_id, acte_id FROM dossier_actes")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]int64{}
	for rows.Next() {
		var d, a int64
		if err := rows.Scan(&d, &a); err != nil {
			return nil, err
		}
		out[d] = append(out[d], a)
	}
	return out, rows.Err()
}

// TousActes renvoie tous les actes.
func TousActes(q Q) ([]*Acte, error) {
	rows, err := q.QueryContext(bg, "SELECT "+acteCols+" FROM actes ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Acte
	for rows.Next() {
		a, err := scanActe(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// ToutesSeances renvoie toutes les séances.
func ToutesSeances(q Q) ([]Seance, error) {
	l, err := ListeSeances(q, "")
	out := make([]Seance, len(l))
	for i, s := range l {
		out[i] = s.Seance
	}
	return out, err
}

// OuvrirArchive ouvre la base d'une sauvegarde extraite dans root, sans
// verrou ni sauvegarde automatique, mise au schéma courant (c'est une copie
// temporaire : la migrer est sans conséquence).
func OuvrirArchive(root string) (*Store, error) {
	return open(root, filepath.Join(root, DBFile), false, true)
}
