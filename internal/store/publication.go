package store

import (
	"database/sql"
	"errors"
	"strings"
)

// ---------------------------------------------------------------------------
// Dossier public d'un établissement

// DefinirDossierPublic enregistre le dossier public d'un établissement (vide :
// plus de publication). Le suivi des fichiers déjà publiés est oublié : ils
// restent en place dans l'ancien dossier, qu'Organ'act ne touche plus.
func DefinirDossierPublic(q Q, uai, dossier string) error {
	res, err := q.ExecContext(bg, "UPDATE etablissements SET dossier_public = ? WHERE uai = ?", strings.TrimSpace(dossier), uai)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("établissement inconnu")
	}
	_, err = q.ExecContext(bg, "DELETE FROM publications WHERE uai = ?", uai)
	return err
}

// DefinirLienPublic enregistre l'adresse de partage du dossier public.
func DefinirLienPublic(q Q, uai, lien string) error {
	res, err := q.ExecContext(bg, "UPDATE etablissements SET lien_public = ? WHERE uai = ?", strings.TrimSpace(lien), uai)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("établissement inconnu")
	}
	return nil
}

// EtablissementParUAI renvoie un établissement, ou nil.
func EtablissementParUAI(q Q, uai string) (*Etablissement, error) {
	etabs, err := Etablissements(q)
	if err != nil {
		return nil, err
	}
	for i := range etabs {
		if etabs[i].UAI == uai {
			return &etabs[i], nil
		}
	}
	return nil, nil
}

// DefinirPublique coche ou décoche « publique » sur un document.
func DefinirPublique(q Q, documentID int64, publique bool) error {
	_, err := q.ExecContext(bg, "UPDATE documents SET publique = ? WHERE id = ?", publique, documentID)
	return err
}

// ActesAffiches renvoie les actes affichés d'un établissement.
func ActesAffiches(q Q, uai string) ([]*Acte, error) {
	rows, err := q.QueryContext(bg, "SELECT "+acteCols+" FROM actes WHERE uai = ? AND statut = ? ORDER BY annee, CAST(numero AS INTEGER), numero", uai, StatutAffiche)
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

// ---------------------------------------------------------------------------
// Fichiers placés dans le dossier public

// Publication est un fichier qu'Organ'act a placé dans un dossier public.
type Publication struct {
	UAI      string
	Chemin   string // relatif au dossier public, avec « / »
	Source   string // empreinte de ce qui a été publié
	SHA256   string // empreinte du fichier écrit
	Taille   int64
	PublieLe string
}

// Publications renvoie les fichiers placés dans le dossier public d'un
// établissement, par chemin.
func Publications(q Q, uai string) (map[string]Publication, error) {
	rows, err := q.QueryContext(bg, "SELECT uai, chemin, source, sha256, taille, publie_le FROM publications WHERE uai = ?", uai)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Publication{}
	for rows.Next() {
		var p Publication
		if err := rows.Scan(&p.UAI, &p.Chemin, &p.Source, &p.SHA256, &p.Taille, &p.PublieLe); err != nil {
			return nil, err
		}
		out[p.Chemin] = p
	}
	return out, rows.Err()
}

// EnregistrerPublication note un fichier écrit dans le dossier public.
func EnregistrerPublication(q Q, p Publication) error {
	_, err := q.ExecContext(bg, `INSERT INTO publications (uai, chemin, source, sha256, taille, publie_le) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(uai, chemin) DO UPDATE SET source = excluded.source, sha256 = excluded.sha256, taille = excluded.taille, publie_le = excluded.publie_le`,
		p.UAI, p.Chemin, p.Source, p.SHA256, p.Taille, now())
	return err
}

// OublierPublication retire un fichier du suivi du dossier public.
func OublierPublication(q Q, uai, chemin string) error {
	_, err := q.ExecContext(bg, "DELETE FROM publications WHERE uai = ? AND chemin = ?", uai, chemin)
	return err
}

// DerniereVersion renvoie la version la plus récente d'un document : sa
// dernière copie (signée, version PDF…), en suivant les copies de copies ;
// le document lui-même s'il n'en a pas.
func DerniereVersion(q Q, id int64) (int64, error) {
	v := id
	for range 10 {
		var suivant int64
		err := q.QueryRowContext(bg, `SELECT id FROM documents WHERE role = 'derive' AND json_extract(details, '$.source') = ?
			ORDER BY ordre DESC, id DESC LIMIT 1`, v).Scan(&suivant)
		if errors.Is(err, sql.ErrNoRows) {
			break
		}
		if err != nil {
			return 0, err
		}
		v = suivant
	}
	return v, nil
}
