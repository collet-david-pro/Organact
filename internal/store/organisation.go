package store

import (
	"database/sql"
	"errors"
	"strings"
)

// ---------------------------------------------------------------------------
// Pièces partagées : un document rattaché à d'autres actes, sans copie.

// LierDocument rattache le document à un autre acte.
func LierDocument(q Q, documentID, acteID int64, ordre int) error {
	_, err := q.ExecContext(bg, "INSERT OR IGNORE INTO document_liens (document_id, acte_id, ordre) VALUES (?, ?, ?)", documentID, acteID, ordre)
	return err
}

// DelierDocument retire le rattachement d'un document à un acte.
func DelierDocument(q Q, documentID, acteID int64) error {
	_, err := q.ExecContext(bg, "DELETE FROM document_liens WHERE document_id = ? AND acte_id = ?", documentID, acteID)
	return err
}

// ActesLies renvoie les actes auxquels un document est rattaché (hors le sien).
func ActesLies(q Q, documentID int64) ([]int64, error) {
	return ids(q, "SELECT acte_id FROM document_liens WHERE document_id = ? ORDER BY acte_id", documentID)
}

// ---------------------------------------------------------------------------
// Corbeille

// ElementCorbeille est un document retiré, restaurable.
type ElementCorbeille struct {
	ID              int64  `json:"id"`
	ActeID          int64  `json:"acteId"`
	Libelle         string `json:"libelle"`
	CheminOrigine   string `json:"cheminOrigine"`
	CheminCorbeille string `json:"cheminCorbeille"`
	Document        string `json:"-"` // ligne de documents, en JSON
	SupprimeLe      string `json:"supprimeLe"`
	Acte            string `json:"acte"` // « n° 18 · 2026-2027 »
}

func InsertCorbeille(q Q, e *ElementCorbeille) error {
	e.SupprimeLe = now()
	res, err := q.ExecContext(bg, `INSERT INTO corbeille (acte_id, libelle, chemin_origine, chemin_corbeille, document, supprime_le)
		VALUES (?, ?, ?, ?, ?, ?)`, e.ActeID, e.Libelle, e.CheminOrigine, e.CheminCorbeille, e.Document, e.SupprimeLe)
	if err != nil {
		return err
	}
	e.ID, err = res.LastInsertId()
	return err
}

func ListeCorbeille(q Q) ([]ElementCorbeille, error) {
	rows, err := q.QueryContext(bg, `SELECT c.id, COALESCE(c.acte_id, 0), c.libelle, c.chemin_origine, c.chemin_corbeille, c.document, c.supprime_le,
		COALESCE('n° ' || a.numero || ' · ' || a.annee, '') FROM corbeille c LEFT JOIN actes a ON a.id = c.acte_id ORDER BY c.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ElementCorbeille{}
	for rows.Next() {
		var e ElementCorbeille
		if err := rows.Scan(&e.ID, &e.ActeID, &e.Libelle, &e.CheminOrigine, &e.CheminCorbeille, &e.Document, &e.SupprimeLe, &e.Acte); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func SupprimerElementCorbeille(q Q, id int64) error {
	_, err := q.ExecContext(bg, "DELETE FROM corbeille WHERE id = ?", id)
	return err
}

// ---------------------------------------------------------------------------
// Dossiers thématiques

// Dossier regroupe des actes autour d'un même sujet.
type Dossier struct {
	ID          int64  `json:"id"`
	Nom         string `json:"nom"`
	Description string `json:"description"`
	NbActes     int    `json:"nbActes"`
}

// ErrDossierExiste signale un nom de dossier déjà pris.
var ErrDossierExiste = errors.New("un dossier porte déjà ce nom")

func CreerDossier(q Q, nom, description string) (int64, error) {
	nom = strings.TrimSpace(nom)
	if nom == "" {
		return 0, errors.New("le nom du dossier est vide")
	}
	res, err := q.ExecContext(bg, "INSERT INTO dossiers (nom, description, cree_le) VALUES (?, ?, ?)", nom, strings.TrimSpace(description), now())
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, ErrDossierExiste
		}
		return 0, err
	}
	return res.LastInsertId()
}

func ModifierDossier(q Q, id int64, nom, description string) error {
	nom = strings.TrimSpace(nom)
	if nom == "" {
		return errors.New("le nom du dossier est vide")
	}
	_, err := q.ExecContext(bg, "UPDATE dossiers SET nom = ?, description = ? WHERE id = ?", nom, strings.TrimSpace(description), id)
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return ErrDossierExiste
	}
	return err
}

func SupprimerDossier(q Q, id int64) error {
	_, err := q.ExecContext(bg, "DELETE FROM dossiers WHERE id = ?", id)
	return err
}

func Dossiers(q Q) ([]Dossier, error) {
	return scanDossiers(q.QueryContext(bg, `SELECT d.id, d.nom, d.description, (SELECT COUNT(*) FROM dossier_actes x WHERE x.dossier_id = d.id)
		FROM dossiers d ORDER BY d.nom COLLATE NOCASE`))
}

// DossiersActe renvoie les dossiers qui contiennent un acte.
func DossiersActe(q Q, acteID int64) ([]Dossier, error) {
	return scanDossiers(q.QueryContext(bg, `SELECT d.id, d.nom, d.description, 0 FROM dossiers d
		JOIN dossier_actes x ON x.dossier_id = d.id WHERE x.acte_id = ? ORDER BY d.nom COLLATE NOCASE`, acteID))
}

func scanDossiers(rows *sql.Rows, err error) ([]Dossier, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Dossier{}
	for rows.Next() {
		var d Dossier
		if err := rows.Scan(&d.ID, &d.Nom, &d.Description, &d.NbActes); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func AjouterActeDossier(q Q, dossierID, acteID int64) error {
	_, err := q.ExecContext(bg, "INSERT OR IGNORE INTO dossier_actes (dossier_id, acte_id) VALUES (?, ?)", dossierID, acteID)
	return err
}

func RetirerActeDossier(q Q, dossierID, acteID int64) error {
	_, err := q.ExecContext(bg, "DELETE FROM dossier_actes WHERE dossier_id = ? AND acte_id = ?", dossierID, acteID)
	return err
}

// ---------------------------------------------------------------------------
// Séances

// SeanceResume est une séance avec son nombre d'actes et son procès-verbal.
type SeanceResume struct {
	Seance
	NbActes int   `json:"nbActes"`
	PVID    int64 `json:"pvId"` // document du procès-verbal joint, 0 sinon
}

// ListeSeances renvoie les séances, de la plus récente à la plus ancienne.
func ListeSeances(q Q, annee string) ([]SeanceResume, error) {
	query := `SELECT s.id, s.uai, s.annee, s.emetteur, s.numero, s.reunie_le, s.convoquee_le, s.presidence,
		(SELECT COUNT(*) FROM actes a WHERE a.seance_id = s.id),
		COALESCE((SELECT d.id FROM documents d WHERE d.seance_id = s.id AND d.role = 'pv' ORDER BY d.id DESC LIMIT 1), 0)
		FROM seances s`
	var args []any
	if annee != "" {
		query += " WHERE s.annee = ?"
		args = append(args, annee)
	}
	query += " ORDER BY s.annee DESC, s.reunie_le DESC, s.numero DESC"
	rows, err := q.QueryContext(bg, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SeanceResume{}
	for rows.Next() {
		var r SeanceResume
		if err := rows.Scan(&r.ID, &r.UAI, &r.Annee, &r.Emetteur, &r.Numero, &r.ReunieLe, &r.ConvoqueeLe, &r.Presidence, &r.NbActes, &r.PVID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func ids(q Q, query string, args ...any) ([]int64, error) {
	rows, err := q.QueryContext(bg, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
