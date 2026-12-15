package store

import (
	"database/sql"
	"fmt"
	"time"
)

// migration fait évoluer le schéma. Les migrations sont appliquées dans
// l'ordre, une seule fois, chacune dans une transaction. Ne jamais modifier
// une migration publiée : en ajouter une nouvelle.
type migration struct {
	version     int
	description string
	sql         string
	apres       func(tx *sql.Tx) error // reprise des données, après sql
}

var migrations = []migration{
	{1, "schéma initial", `
CREATE TABLE etablissements (
	uai      TEXT PRIMARY KEY,
	nom      TEXT NOT NULL DEFAULT '',
	academie TEXT NOT NULL DEFAULT '',
	adresse  TEXT NOT NULL DEFAULT ''
);

CREATE TABLE categories (
	id    INTEGER PRIMARY KEY,
	nom   TEXT NOT NULL UNIQUE,
	ordre INTEGER NOT NULL DEFAULT 0
);

-- Séances du CA ou de la CP, déduites des actes.
CREATE TABLE seances (
	id           INTEGER PRIMARY KEY,
	uai          TEXT NOT NULL,
	annee        TEXT NOT NULL,
	emetteur     TEXT NOT NULL,
	numero       INTEGER NOT NULL,
	reunie_le    TEXT NOT NULL DEFAULT '',
	convoquee_le TEXT NOT NULL DEFAULT '',
	presidence   TEXT NOT NULL DEFAULT '',
	UNIQUE (uai, annee, emetteur, numero)
);

-- Un acte est identifié par son établissement, son année scolaire et son
-- numéro d'enregistrement (« 4-1 » pour un rectificatif).
CREATE TABLE actes (
	id           INTEGER PRIMARY KEY,
	uai          TEXT NOT NULL,
	annee        TEXT NOT NULL,
	numero       TEXT NOT NULL,
	emetteur     TEXT NOT NULL DEFAULT '',
	transmissible INTEGER NOT NULL DEFAULT 0,
	objet        TEXT NOT NULL DEFAULT '',
	seance_id    INTEGER REFERENCES seances(id) ON DELETE SET NULL,
	remplace     TEXT NOT NULL DEFAULT '',
	pj_attendues INTEGER NOT NULL DEFAULT -1,
	deliberation TEXT NOT NULL DEFAULT '',
	details      TEXT NOT NULL DEFAULT '{}',
	categorie_id INTEGER REFERENCES categories(id) ON DELETE SET NULL,
	statut       TEXT NOT NULL DEFAULT 'importe',
	affiche_le   TEXT NOT NULL DEFAULT '',
	affiche_mode TEXT NOT NULL DEFAULT '',
	notes        TEXT NOT NULL DEFAULT '',
	dossier      TEXT NOT NULL DEFAULT '',
	cree_le      TEXT NOT NULL,
	modifie_le   TEXT NOT NULL,
	UNIQUE (uai, annee, numero)
);
CREATE INDEX actes_annee ON actes(annee);

-- Fichiers rangés dans le dossier de stockage. Un document de suivi dont
-- l'acte n'est pas encore connu garde sa référence (ref) et un acte_id nul.
CREATE TABLE documents (
	id          INTEGER PRIMARY KEY,
	acte_id     INTEGER REFERENCES actes(id) ON DELETE CASCADE,
	seance_id   INTEGER REFERENCES seances(id) ON DELETE SET NULL,
	ref         TEXT NOT NULL DEFAULT '',
	role        TEXT NOT NULL,
	libelle     TEXT NOT NULL DEFAULT '',
	ordre       INTEGER NOT NULL DEFAULT 0,
	chemin      TEXT NOT NULL UNIQUE,
	nom_origine TEXT NOT NULL DEFAULT '',
	sha256      TEXT NOT NULL,
	taille      INTEGER NOT NULL,
	fichier_modifie_le TEXT NOT NULL,
	details     TEXT NOT NULL DEFAULT '{}',
	importe_le  TEXT NOT NULL
);
CREATE INDEX documents_acte ON documents(acte_id);
CREATE INDEX documents_sha ON documents(sha256);
CREATE INDEX documents_ref ON documents(ref);

-- Texte des documents pour la recherche plein texte (rowid = documents.id).
CREATE VIRTUAL TABLE documents_texte USING fts5(texte, tokenize = 'unicode61 remove_diacritics 2');

CREATE TABLE journal (
	id      INTEGER PRIMARY KEY,
	quand   TEXT NOT NULL,
	action  TEXT NOT NULL,
	acte_id INTEGER,
	details TEXT NOT NULL DEFAULT ''
);

CREATE TABLE parametres (
	cle    TEXT PRIMARY KEY,
	valeur TEXT NOT NULL
);
`, nil},
	{2, "signataires", `
-- Personnes dont la signature (image PNG) peut être apposée sur les PDF :
-- le chef d'établissement, et les délégataires pendant leur délégation.
CREATE TABLE signataires (
	id         INTEGER PRIMARY KEY,
	nom        TEXT NOT NULL,
	fonction   TEXT NOT NULL DEFAULT '',
	fichier    TEXT NOT NULL,
	uai        TEXT NOT NULL DEFAULT '',
	acte_delegation_id INTEGER REFERENCES actes(id) ON DELETE SET NULL,
	valide_du  TEXT NOT NULL DEFAULT '',
	valide_au  TEXT NOT NULL DEFAULT '',
	cree_le    TEXT NOT NULL
);
`, nil},
	{3, "état lu dans l'export CSV de Dém'Act", `
ALTER TABLE actes ADD COLUMN etat_demact TEXT NOT NULL DEFAULT '';
`, nil},
	{4, "corbeille, pièces partagées, dossiers thématiques, versement aux archives, tampons", `
-- Documents retirés : le fichier est déplacé dans organact_donnees/corbeille
-- et la ligne de la table documents est conservée ici (JSON) pour restauration.
CREATE TABLE corbeille (
	id          INTEGER PRIMARY KEY,
	acte_id     INTEGER,
	libelle     TEXT NOT NULL DEFAULT '',
	chemin_origine TEXT NOT NULL,
	chemin_corbeille TEXT NOT NULL,
	document    TEXT NOT NULL,
	supprime_le TEXT NOT NULL
);

-- Un document peut être rattaché à d'autres actes que le sien, sans copie.
CREATE TABLE document_liens (
	document_id INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
	acte_id     INTEGER NOT NULL REFERENCES actes(id) ON DELETE CASCADE,
	ordre       INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (document_id, acte_id)
);
CREATE INDEX document_liens_acte ON document_liens(acte_id);

-- Dossiers thématiques (« Voyage à Rome 2027 ») regroupant des actes.
CREATE TABLE dossiers (
	id          INTEGER PRIMARY KEY,
	nom         TEXT NOT NULL UNIQUE,
	description TEXT NOT NULL DEFAULT '',
	cree_le     TEXT NOT NULL
);
CREATE TABLE dossier_actes (
	dossier_id INTEGER NOT NULL REFERENCES dossiers(id) ON DELETE CASCADE,
	acte_id    INTEGER NOT NULL REFERENCES actes(id) ON DELETE CASCADE,
	PRIMARY KEY (dossier_id, acte_id)
);

ALTER TABLE actes ADD COLUMN verse_le TEXT NOT NULL DEFAULT '';
ALTER TABLE signataires ADD COLUMN type TEXT NOT NULL DEFAULT 'signature';
`, nil},
	{5, "dossier public de chaque établissement", `
-- Dossier public : copie des actes affichés et des pièces jointes cochées
-- « publique », hors du dossier de stockage (dossier synchronisé avec Nuage,
-- par exemple). Lien public : adresse de partage, pour l'affiche à QR code.
ALTER TABLE etablissements ADD COLUMN dossier_public TEXT NOT NULL DEFAULT '';
ALTER TABLE etablissements ADD COLUMN lien_public TEXT NOT NULL DEFAULT '';
ALTER TABLE documents ADD COLUMN publique INTEGER NOT NULL DEFAULT 0;

-- Fichiers placés par Organ'act dans le dossier public : seuls ceux-là sont
-- mis à jour ou retirés, jamais les fichiers déposés par quelqu'un d'autre.
CREATE TABLE publications (
	uai       TEXT NOT NULL,
	chemin    TEXT NOT NULL, -- relatif au dossier public, avec « / »
	source    TEXT NOT NULL, -- empreinte de ce qui a été publié
	sha256    TEXT NOT NULL, -- empreinte du fichier écrit
	taille    INTEGER NOT NULL,
	publie_le TEXT NOT NULL,
	PRIMARY KEY (uai, chemin)
);
`, nil},
	{6, "publication d'un acte notifié à l'intéressé", `
-- Un acte notifié à l'intéressé n'est jamais publié, sauf choix contraire
-- explicite sur sa fiche.
ALTER TABLE actes ADD COLUMN publier_notifie INTEGER NOT NULL DEFAULT 0;
`, nil},
	{7, "index pour l'historique et les gros volumes", `
CREATE INDEX journal_acte ON journal(acte_id);
`, nil},
	{8, "reconnaissance du texte des documents scannés", `
-- Documents passés par la reconnaissance de texte (OCR) de Windows : le texte
-- reconnu rejoint documents_texte ; cette table évite de recommencer.
CREATE TABLE ocr (
	document_id INTEGER PRIMARY KEY REFERENCES documents(id) ON DELETE CASCADE,
	etat        TEXT NOT NULL, -- reconnu, vide (aucun texte lisible), echec
	message     TEXT NOT NULL DEFAULT '',
	traite_le   TEXT NOT NULL
);
`, nil},
	{9, "pièces jointes indisponibles, choix des versions publiées, actes archivés", `
-- Acte dont les pièces jointes annoncées ne seront pas fournies : il ne
-- figure plus parmi les actes à compléter.
ALTER TABLE actes ADD COLUMN pj_indisponible INTEGER NOT NULL DEFAULT 0;

-- Acte archivé (remplacé, plus en vigueur) : retiré du dossier public, des
-- listes et des rappels ; il reste consultable.
ALTER TABLE actes ADD COLUMN archive_le TEXT NOT NULL DEFAULT '';
ALTER TABLE actes ADD COLUMN archive_motif TEXT NOT NULL DEFAULT '';
`, publierVersionsChoisies},
	{10, "acte affiché dès son dépôt, date d'affichage calculée", `
-- Explication d'une date d'affichage calculée (vide : date saisie ou date
-- d'import, qu'aucun recalcul ne remplace).
ALTER TABLE actes ADD COLUMN affiche_calcul TEXT NOT NULL DEFAULT '';

-- Un acte est désormais affiché ou archivé. Un acte classé sans suite est
-- archivé avec ce motif (il n'a jamais été affiché : pas de date).
UPDATE actes SET archive_le = substr(modifie_le, 1, 10), archive_motif = 'classé sans suite'
	WHERE statut = 'sans_suite' AND archive_le = '';
UPDATE actes SET statut = 'affiche', affiche_le = '', affiche_mode = '', publier_notifie = 0
	WHERE statut = 'sans_suite';

-- Les actes importés ou affichables passent en « affiché » à leur date
-- d'import ; les actes déjà affichés gardent leur date.
UPDATE actes SET statut = 'affiche', affiche_le = substr(cree_le, 1, 10), affiche_mode = 'affichage'
	WHERE statut IN ('importe', 'affichable');
`, nil},
}

// publierVersionsChoisies : jusqu'ici, une pièce jointe cochée « publique »
// était publiée dans sa version la plus récente (copie signée, version PDF).
// Désormais chaque version se coche : la coche passe sur cette version, ce
// qui ne change rien au dossier public.
func publierVersionsChoisies(tx *sql.Tx) error {
	rows, err := tx.Query("SELECT id FROM documents WHERE role = 'piece_jointe' AND publique = 1")
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		v, err := DerniereVersion(tx, id)
		if err != nil {
			return err
		}
		if v != id {
			if _, err := tx.Exec("UPDATE documents SET publique = (id = ?) WHERE id IN (?, ?)", v, id, v); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Store) migrate() error {
	if _, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS schema_version (
		version     INTEGER PRIMARY KEY,
		description TEXT NOT NULL,
		applique_le TEXT NOT NULL
	)`); err != nil {
		return err
	}
	var current int
	if err := s.db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_version").Scan(&current); err != nil {
		return err
	}
	if current > SchemaActuel() {
		return fmt.Errorf("%w (format %d)", ErrBaseRecente, current)
	}
	for _, m := range migrations {
		if m.version <= current {
			continue
		}
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(m.sql); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d (%s) : %w", m.version, m.description, err)
		}
		if m.apres != nil {
			if err := m.apres(tx); err != nil {
				tx.Rollback()
				return fmt.Errorf("migration %d (%s) : %w", m.version, m.description, err)
			}
		}
		if _, err := tx.Exec("INSERT INTO schema_version VALUES (?, ?, ?)", m.version, m.description, now()); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// now renvoie l'heure locale au format enregistré en base.
func now() string { return time.Now().Format("2006-01-02 15:04:05") }

// CreerBaseAuFormat crée une base vide au format (schéma) donné, telle que
// l'aurait créée une version précédente d'Organ'act : pour vérifier la
// reprise des bases et des sauvegardes anciennes.
func CreerBaseAuFormat(dbPath string, format int) error {
	if fileExists(dbPath) {
		return fmt.Errorf("%s existe déjà", dbPath)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE schema_version (version INTEGER PRIMARY KEY, description TEXT NOT NULL, applique_le TEXT NOT NULL)`); err != nil {
		return err
	}
	for _, m := range migrations {
		if m.version > format {
			break
		}
		if _, err := db.Exec(m.sql); err != nil {
			return err
		}
		if _, err := db.Exec("INSERT INTO schema_version VALUES (?, ?, ?)", m.version, m.description, now()); err != nil {
			return err
		}
	}
	return nil
}
