package store

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"
)

var reUAI = regexp.MustCompile(`^\d{7}[A-Z]$`)

// Rôles des documents.
const (
	RoleActe        = "acte"
	RoleRecepisse   = "recepisse"
	RoleAccuse      = "accuse_reception"
	RoleBordereau   = "bordereau"
	RolePieceJointe = "piece_jointe"
	RolePV          = "pv"
	RoleDerive      = "derive"
	RoleAutre       = "autre"
)

// Statuts de suivi d'un acte. Depuis le format 10, un acte est affiché dès
// son dépôt (à une date calculée ou à sa date d'import), ou archivé ; les
// autres statuts ne subsistent que dans les bases d'avant, que la migration
// 10 convertit.
const (
	StatutImporte    = "importe"
	StatutAffichable = "affichable"
	StatutAffiche    = "affiche"
	StatutSansSuite  = "sans_suite"
)

// Filtres de la liste sur la date d'affichage (FiltreActes.Statut).
const (
	// FiltreAVenir : actes dont la date d'affichage n'est pas encore arrivée.
	FiltreAVenir = "a_venir"
	// FiltreEnVigueur : actes affichés dont la date est arrivée.
	FiltreEnVigueur = "en_vigueur"
)

// Q est ce qu'ont en commun la base et une transaction : les fonctions de
// requête acceptent l'une ou l'autre.
type Q interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

var bg = context.Background()

// DB renvoie la base, pour les lectures hors transaction.
func (s *Store) DB() Q { return s.db }

// Tx exécute fn dans une transaction, validée si fn ne renvoie pas d'erreur.
func (s *Store) Tx(fn func(q Q) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// nullID convertit un identifiant 0 en NULL.
func nullID(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

// ---------------------------------------------------------------------------
// Établissements

type Etablissement struct {
	UAI      string `json:"uai"`
	Nom      string `json:"nom"`
	Academie string `json:"academie"`
	Adresse  string `json:"adresse"`
	// DossierPublic : dossier (chemin absolu) qui reçoit une copie des actes
	// affichés ; vide : pas de publication.
	DossierPublic string `json:"dossierPublic"`
	// LienPublic : adresse du partage en lecture seule de ce dossier (Nuage…).
	LienPublic string `json:"lienPublic"`
}

// UpsertEtablissement ajoute l'établissement s'il est inconnu, et complète
// les champs vides d'un établissement connu.
func UpsertEtablissement(q Q, e Etablissement) error {
	_, err := q.ExecContext(bg, `INSERT INTO etablissements (uai, nom, academie, adresse) VALUES (?, ?, ?, ?)
		ON CONFLICT(uai) DO UPDATE SET
			nom = CASE WHEN nom = '' THEN excluded.nom ELSE nom END,
			academie = CASE WHEN academie = '' THEN excluded.academie ELSE academie END,
			adresse = CASE WHEN adresse = '' THEN excluded.adresse ELSE adresse END`,
		e.UAI, e.Nom, e.Academie, e.Adresse)
	return err
}

func Etablissements(q Q) ([]Etablissement, error) {
	rows, err := q.QueryContext(bg, "SELECT uai, nom, academie, adresse, dossier_public, lien_public FROM etablissements ORDER BY nom, uai")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Etablissement
	for rows.Next() {
		var e Etablissement
		if err := rows.Scan(&e.UAI, &e.Nom, &e.Academie, &e.Adresse, &e.DossierPublic, &e.LienPublic); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ---------------------------------------------------------------------------
// Catégories

type Categorie struct {
	ID    int64  `json:"id"`
	Nom   string `json:"nom"`
	Ordre int    `json:"ordre"`
}

// InitCategories crée les catégories par défaut si la table est vide.
func InitCategories(q Q, noms []string) error {
	var n int
	if err := q.QueryRowContext(bg, "SELECT COUNT(*) FROM categories").Scan(&n); err != nil || n > 0 {
		return err
	}
	for i, nom := range noms {
		if _, err := q.ExecContext(bg, "INSERT INTO categories (nom, ordre) VALUES (?, ?)", nom, i); err != nil {
			return err
		}
	}
	return nil
}

func Categories(q Q) ([]Categorie, error) {
	rows, err := q.QueryContext(bg, "SELECT id, nom, ordre FROM categories ORDER BY ordre, nom")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Categorie
	for rows.Next() {
		var c Categorie
		if err := rows.Scan(&c.ID, &c.Nom, &c.Ordre); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CategorieID renvoie l'identifiant d'une catégorie, créée si besoin.
func CategorieID(q Q, nom string) (int64, error) {
	nom = strings.TrimSpace(nom)
	if nom == "" {
		return 0, nil
	}
	var id int64
	err := q.QueryRowContext(bg, "SELECT id FROM categories WHERE nom = ?", nom).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	res, err := q.ExecContext(bg, "INSERT INTO categories (nom, ordre) VALUES (?, (SELECT COALESCE(MAX(ordre), 0) + 1 FROM categories))", nom)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ---------------------------------------------------------------------------
// Séances

type Seance struct {
	ID          int64  `json:"id"`
	UAI         string `json:"uai"`
	Annee       string `json:"annee"`
	Emetteur    string `json:"emetteur"`
	Numero      int    `json:"numero"`
	ReunieLe    string `json:"reunieLe"` // AAAA-MM-JJ
	ConvoqueeLe string `json:"convoqueeLe"`
	Presidence  string `json:"presidence"`
}

// UpsertSeance enregistre une séance et renvoie son identifiant. Les champs
// vides d'une séance connue sont complétés.
func UpsertSeance(q Q, se Seance) (int64, error) {
	var id int64
	err := q.QueryRowContext(bg, `INSERT INTO seances (uai, annee, emetteur, numero, reunie_le, convoquee_le, presidence)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(uai, annee, emetteur, numero) DO UPDATE SET
			reunie_le = CASE WHEN reunie_le = '' THEN excluded.reunie_le ELSE reunie_le END,
			convoquee_le = CASE WHEN convoquee_le = '' THEN excluded.convoquee_le ELSE convoquee_le END,
			presidence = CASE WHEN presidence = '' THEN excluded.presidence ELSE presidence END
		RETURNING id`,
		se.UAI, se.Annee, se.Emetteur, se.Numero, se.ReunieLe, se.ConvoqueeLe, se.Presidence).Scan(&id)
	return id, err
}

// SeanceParID renvoie une séance, ou nil.
func SeanceParID(q Q, id int64) (*Seance, error) {
	var s Seance
	err := q.QueryRowContext(bg, "SELECT id, uai, annee, emetteur, numero, reunie_le, convoquee_le, presidence FROM seances WHERE id = ?", id).
		Scan(&s.ID, &s.UAI, &s.Annee, &s.Emetteur, &s.Numero, &s.ReunieLe, &s.ConvoqueeLe, &s.Presidence)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &s, err
}

// ---------------------------------------------------------------------------
// Actes

type Acte struct {
	ID            int64  `json:"id"`
	UAI           string `json:"uai"`
	Annee         string `json:"annee"`
	Numero        string `json:"numero"`
	Emetteur      string `json:"emetteur"`
	Transmissible bool   `json:"transmissible"`
	Objet         string `json:"objet"`
	SeanceID      int64  `json:"seanceId"`
	Remplace      string `json:"remplace"`
	PJAttendues   int    `json:"pjAttendues"` // -1 : inconnu
	Deliberation  string `json:"deliberation"`
	Details       string `json:"details"` // JSON : vote, champs propres au modèle…
	CategorieID   int64  `json:"categorieId"`
	Statut        string `json:"statut"`
	AfficheLe     string `json:"afficheLe"`
	AfficheMode   string `json:"afficheMode"`
	// AfficheCalcul explique une date d'affichage calculée (« séance du
	// 29/06/2026 + 15 jours, acte transmis ») ; vide pour une date saisie,
	// qu'aucun recalcul ne remplace.
	AfficheCalcul string `json:"afficheCalcul"`
	Notes         string `json:"notes"`
	Dossier       string `json:"dossier"`    // relatif au dossier de stockage
	EtatDemact    string `json:"etatDemact"` // « Validé »… lu dans l'export CSV
	VerseLe       string `json:"verseLe"`    // versement aux archives départementales
	// PublierNotifie : acte notifié à l'intéressé, publié quand même dans le
	// dossier public (choix explicite sur la fiche).
	PublierNotifie bool `json:"publierNotifie"`
	// PJIndisponible : les pièces jointes annoncées ne seront pas fournies ;
	// l'acte ne figure plus parmi ceux à compléter.
	PJIndisponible bool `json:"pjIndisponible"`
	// ArchiveLe : date d'archivage d'un acte remplacé ou qui n'est plus en
	// vigueur (vide : acte en vigueur) ; ArchiveMotif en dit la raison.
	ArchiveLe    string `json:"archiveLe"`
	ArchiveMotif string `json:"archiveMotif"`
	CreeLe       string `json:"creeLe"`
	ModifieLe    string `json:"modifieLe"`
}

const acteCols = `id, uai, annee, numero, emetteur, transmissible, objet, COALESCE(seance_id, 0), remplace,
	pj_attendues, deliberation, details, COALESCE(categorie_id, 0), statut, affiche_le, affiche_mode, affiche_calcul, notes,
	dossier, etat_demact, verse_le, publier_notifie, pj_indisponible, archive_le, archive_motif, cree_le, modifie_le`

func scanActe(sc interface{ Scan(...any) error }) (*Acte, error) {
	a := &Acte{}
	err := sc.Scan(&a.ID, &a.UAI, &a.Annee, &a.Numero, &a.Emetteur, &a.Transmissible, &a.Objet, &a.SeanceID,
		&a.Remplace, &a.PJAttendues, &a.Deliberation, &a.Details, &a.CategorieID, &a.Statut, &a.AfficheLe,
		&a.AfficheMode, &a.AfficheCalcul, &a.Notes, &a.Dossier, &a.EtatDemact, &a.VerseLe, &a.PublierNotifie, &a.PJIndisponible, &a.ArchiveLe, &a.ArchiveMotif, &a.CreeLe, &a.ModifieLe)
	return a, err
}

// ActeParID renvoie un acte, ou nil s'il n'existe pas.
func ActeParID(q Q, id int64) (*Acte, error) {
	a, err := scanActe(q.QueryRowContext(bg, "SELECT "+acteCols+" FROM actes WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return a, err
}

// ActeParRef renvoie l'acte d'une référence, ou nil s'il est inconnu.
func ActeParRef(q Q, uai, annee, numero string) (*Acte, error) {
	a, err := scanActe(q.QueryRowContext(bg, "SELECT "+acteCols+" FROM actes WHERE uai = ? AND annee = ? AND numero = ?", uai, annee, numero))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return a, err
}

// InsertActe enregistre un nouvel acte et renseigne son identifiant.
func InsertActe(q Q, a *Acte) error {
	a.CreeLe, a.ModifieLe = now(), now()
	if a.Statut == "" {
		a.Statut = StatutAffiche
	}
	if a.Details == "" {
		a.Details = "{}"
	}
	res, err := q.ExecContext(bg, `INSERT INTO actes (uai, annee, numero, emetteur, transmissible, objet, seance_id, remplace,
		pj_attendues, deliberation, details, categorie_id, statut, affiche_le, affiche_mode, affiche_calcul, notes, dossier, etat_demact, verse_le, publier_notifie, pj_indisponible, archive_le, archive_motif, cree_le, modifie_le)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.UAI, a.Annee, a.Numero, a.Emetteur, a.Transmissible, a.Objet, nullID(a.SeanceID), a.Remplace,
		a.PJAttendues, a.Deliberation, a.Details, nullID(a.CategorieID), a.Statut, a.AfficheLe, a.AfficheMode,
		a.AfficheCalcul, a.Notes, a.Dossier, a.EtatDemact, a.VerseLe, a.PublierNotifie, a.PJIndisponible, a.ArchiveLe, a.ArchiveMotif, a.CreeLe, a.ModifieLe)
	if err != nil {
		return err
	}
	a.ID, err = res.LastInsertId()
	return err
}

// UpdateActe enregistre toutes les colonnes modifiables d'un acte.
func UpdateActe(q Q, a *Acte) error {
	a.ModifieLe = now()
	_, err := q.ExecContext(bg, `UPDATE actes SET emetteur = ?, transmissible = ?, objet = ?, seance_id = ?, remplace = ?,
		pj_attendues = ?, deliberation = ?, details = ?, categorie_id = ?, statut = ?, affiche_le = ?, affiche_mode = ?,
		affiche_calcul = ?, notes = ?, dossier = ?, etat_demact = ?, verse_le = ?, publier_notifie = ?, pj_indisponible = ?, archive_le = ?, archive_motif = ?, modifie_le = ? WHERE id = ?`,
		a.Emetteur, a.Transmissible, a.Objet, nullID(a.SeanceID), a.Remplace, a.PJAttendues, a.Deliberation,
		a.Details, nullID(a.CategorieID), a.Statut, a.AfficheLe, a.AfficheMode, a.AfficheCalcul, a.Notes, a.Dossier, a.EtatDemact, a.VerseLe,
		a.PublierNotifie, a.PJIndisponible, a.ArchiveLe, a.ArchiveMotif, a.ModifieLe, a.ID)
	return err
}

// ActeResume est une ligne de la liste des actes.
type ActeResume struct {
	ID            int64  `json:"id"`
	UAI           string `json:"uai"`
	Annee         string `json:"annee"`
	Numero        string `json:"numero"`
	Emetteur      string `json:"emetteur"`
	Transmissible bool   `json:"transmissible"`
	Objet         string `json:"objet"`
	Categorie     string `json:"categorie"`
	Statut        string `json:"statut"`
	SeanceNumero  int    `json:"seanceNumero"`
	SeanceDate    string `json:"seanceDate"`
	PJAttendues   int    `json:"pjAttendues"`
	PJPresentes   int    `json:"pjPresentes"`
	// PJIndisponible : pièces jointes signalées comme non disponibles.
	PJIndisponible bool   `json:"pjIndisponible"`
	ArchiveLe      string `json:"archiveLe"` // acte archivé (remplacé, plus en vigueur)
	ASonPDF        bool   `json:"aSonPdf"`   // le PDF de l'acte lui-même est rangé
	NbSuivi        int    `json:"nbSuivi"`   // récépissés, accusés, bordereaux
	Remplace       string `json:"remplace"`
	AfficheLe      string `json:"afficheLe"`
	// Titre est le titre du dossier de l'acte : l'objet, ou pour un objet
	// générique (« Passation de conventions… ») la première ligne utile de
	// la délibération.
	Titre string `json:"titre"`
}

// FiltreActes restreint la liste des actes. Les champs vides ne filtrent pas.
type FiltreActes struct {
	Annee        string `json:"annee"`
	CategorieID  int64  `json:"categorieId"`
	Statut       string `json:"statut"`
	Texte        string `json:"texte"` // recherche plein texte (objet, délibération, notes, documents)
	PJManquantes bool   `json:"pjManquantes"`
	SeanceID     int64  `json:"seanceId"`
	DossierID    int64  `json:"dossierId"`
	// AVerser : actes dont la durée d'utilité administrative (DUAAnnees
	// après la fin de l'année scolaire) est écoulée, pas encore versés.
	AVerser bool `json:"aVerser"`
	// Archives : actes archivés (remplacés, plus en vigueur). Vide : ils sont
	// écartés, sauf pour une séance, un dossier ou le versement aux archives ;
	// « seuls » : eux seuls ; « tous » : avec les autres.
	Archives string `json:"archives"`
}

// Choix du filtre Archives.
const (
	ArchivesSeuls = "seuls"
	ArchivesTous  = "tous"
)

// DUAAnnees est la durée d'utilité administrative des actes, en années.
const DUAAnnees = 10

// FinDUA renvoie l'année civile à partir de laquelle un acte de l'année
// scolaire donnée (« 2015-2016 ») peut être versé aux archives : fin de
// l'année scolaire + DUAAnnees.
func FinDUA(annee string) int {
	if len(annee) < 9 {
		return 0
	}
	fin := 0
	for _, c := range annee[5:9] {
		fin = fin*10 + int(c-'0')
	}
	return fin + DUAAnnees
}

// ListeActes renvoie les actes, du plus récent au plus ancien.
func ListeActes(q Q, f FiltreActes) ([]ActeResume, error) {
	query := `SELECT a.id, a.uai, a.annee, a.numero, a.emetteur, a.transmissible, a.objet, COALESCE(c.nom, ''), a.statut,
		COALESCE(s.numero, 0), COALESCE(s.reunie_le, ''), a.pj_attendues,
		(SELECT COUNT(*) FROM documents d WHERE d.acte_id = a.id AND d.role = 'piece_jointe') + (SELECT COUNT(*) FROM document_liens l JOIN documents d ON d.id = l.document_id WHERE l.acte_id = a.id AND d.role = 'piece_jointe'),
		EXISTS (SELECT 1 FROM documents d WHERE d.acte_id = a.id AND d.role = 'acte'),
		(SELECT COUNT(*) FROM documents d WHERE d.acte_id = a.id AND d.role IN ('recepisse', 'accuse_reception', 'bordereau')),
		a.remplace, a.affiche_le, a.dossier, a.pj_indisponible, a.archive_le
		FROM actes a
		LEFT JOIN categories c ON c.id = a.categorie_id
		LEFT JOIN seances s ON s.id = a.seance_id
		WHERE 1 = 1`
	var args []any
	if f.Annee != "" {
		query += " AND a.annee = ?"
		args = append(args, f.Annee)
	}
	if f.CategorieID != 0 {
		query += " AND a.categorie_id = ?"
		args = append(args, f.CategorieID)
	}
	switch f.Statut {
	case "":
	case FiltreAVenir:
		query += " AND a.statut = ? AND a.affiche_le > ?"
		args = append(args, StatutAffiche, time.Now().Format("2006-01-02"))
	case FiltreEnVigueur:
		query += " AND a.statut = ? AND a.affiche_le <> '' AND a.affiche_le <= ?"
		args = append(args, StatutAffiche, time.Now().Format("2006-01-02"))
	default:
		query += " AND a.statut = ?"
		args = append(args, f.Statut)
	}
	if m := ftsQuery(f.Texte); m != "" {
		// Texte des documents (index plein texte) ou notes de l'acte.
		query += ` AND (a.id IN (SELECT d.acte_id FROM documents d JOIN documents_texte t ON t.rowid = d.id
			WHERE documents_texte MATCH ? AND d.acte_id IS NOT NULL)`
		args = append(args, m)
		for _, mot := range strings.Fields(f.Texte) {
			query += " OR a.notes LIKE ?"
			args = append(args, "%"+mot+"%")
		}
		query += ")"
	}
	if f.SeanceID != 0 {
		query += " AND a.seance_id = ?"
		args = append(args, f.SeanceID)
	}
	if f.DossierID != 0 {
		query += " AND a.id IN (SELECT acte_id FROM dossier_actes WHERE dossier_id = ?)"
		args = append(args, f.DossierID)
	}
	if f.AVerser {
		query += " AND a.verse_le = '' AND CAST(substr(a.annee, 6, 4) AS INTEGER) + ? <= ?"
		args = append(args, DUAAnnees, time.Now().Year())
	}
	switch {
	case f.Archives == ArchivesSeuls:
		query += " AND a.archive_le <> ''"
	case f.Archives == ArchivesTous, f.SeanceID != 0, f.DossierID != 0, f.AVerser:
	default:
		query += " AND a.archive_le = ''"
	}
	if f.PJManquantes {
		query += " AND a.pj_indisponible = 0 AND a.pj_attendues > (SELECT COUNT(*) FROM documents d WHERE d.acte_id = a.id AND d.role = 'piece_jointe') + (SELECT COUNT(*) FROM document_liens l JOIN documents d ON d.id = l.document_id WHERE l.acte_id = a.id AND d.role = 'piece_jointe')"
	}
	query += " ORDER BY a.annee DESC, CAST(a.numero AS INTEGER) DESC, a.numero DESC"
	rows, err := q.QueryContext(bg, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ActeResume{}
	for rows.Next() {
		var r ActeResume
		if err := rows.Scan(&r.ID, &r.UAI, &r.Annee, &r.Numero, &r.Emetteur, &r.Transmissible, &r.Objet, &r.Categorie,
			&r.Statut, &r.SeanceNumero, &r.SeanceDate, &r.PJAttendues, &r.PJPresentes, &r.ASonPDF, &r.NbSuivi, &r.Remplace, &r.AfficheLe, &r.Titre, &r.PJIndisponible, &r.ArchiveLe); err != nil {
			return nil, err
		}
		// « Actes/2025-2026/Conventions/016 - Convention… » → « Convention… »
		titre := r.Titre[strings.LastIndex(r.Titre, "/")+1:]
		if _, apres, ok := strings.Cut(titre, " - "); ok {
			titre = apres
		}
		r.Titre = titre
		out = append(out, r)
	}
	return out, rows.Err()
}

// ftsQuery transforme une saisie libre en requête FTS5 : chaque mot doit être
// présent (préfixe accepté), les caractères spéciaux sont neutralisés.
func ftsQuery(s string) string {
	var terms []string
	for _, w := range strings.FieldsFunc(s, func(r rune) bool {
		return !(r == '-' || r == '\'' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r > 127)
	}) {
		w = strings.Trim(strings.ReplaceAll(w, `"`, ""), "-'")
		if w != "" {
			terms = append(terms, `"`+w+`"*`)
		}
	}
	return strings.Join(terms, " ")
}

// Annees renvoie les années scolaires présentes, de la plus récente à la plus ancienne.
func Annees(q Q) ([]string, error) {
	rows, err := q.QueryContext(bg, "SELECT DISTINCT annee FROM actes ORDER BY annee DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// ---------------------------------------------------------------------------
// Documents

type Document struct {
	ID               int64  `json:"id"`
	ActeID           int64  `json:"acteId"`
	SeanceID         int64  `json:"seanceId"`
	Ref              string `json:"ref"`
	Role             string `json:"role"`
	Libelle          string `json:"libelle"`
	Ordre            int    `json:"ordre"`
	Chemin           string `json:"chemin"` // relatif au dossier de stockage
	NomOrigine       string `json:"nomOrigine"`
	SHA256           string `json:"sha256"`
	Taille           int64  `json:"taille"`
	FichierModifieLe string `json:"fichierModifieLe"`
	Details          string `json:"details"`
	ImporteLe        string `json:"importeLe"`
	// Publique : pièce jointe à copier dans le dossier public avec son acte.
	Publique bool `json:"publique"`
	// Lie : document d'un autre acte, rattaché à celui-ci sans copie.
	Lie bool `json:"lie"`
}

const documentCols = `id, COALESCE(acte_id, 0), COALESCE(seance_id, 0), ref, role, libelle, ordre, chemin, nom_origine,
	sha256, taille, fichier_modifie_le, details, importe_le, publique`

func scanDocuments(rows *sql.Rows, err error) ([]Document, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Document{}
	for rows.Next() {
		var d Document
		if err := rows.Scan(&d.ID, &d.ActeID, &d.SeanceID, &d.Ref, &d.Role, &d.Libelle, &d.Ordre, &d.Chemin,
			&d.NomOrigine, &d.SHA256, &d.Taille, &d.FichierModifieLe, &d.Details, &d.ImporteLe, &d.Publique); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// InsertDocument enregistre un document et son texte pour la recherche.
func InsertDocument(q Q, d *Document, texte string) error {
	d.ImporteLe = now()
	if d.Details == "" {
		d.Details = "{}"
	}
	res, err := q.ExecContext(bg, `INSERT INTO documents (acte_id, seance_id, ref, role, libelle, ordre, chemin, nom_origine,
		sha256, taille, fichier_modifie_le, details, importe_le, publique) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		nullID(d.ActeID), nullID(d.SeanceID), d.Ref, d.Role, d.Libelle, d.Ordre, d.Chemin, d.NomOrigine,
		d.SHA256, d.Taille, d.FichierModifieLe, d.Details, d.ImporteLe, d.Publique)
	if err != nil {
		return err
	}
	if d.ID, err = res.LastInsertId(); err != nil {
		return err
	}
	if strings.TrimSpace(texte) != "" {
		_, err = q.ExecContext(bg, "INSERT INTO documents_texte (rowid, texte) VALUES (?, ?)", d.ID, texte)
	}
	return err
}

// DeplacerDocument change le chemin d'un document et son rattachement.
func DeplacerDocument(q Q, id, acteID int64, chemin string) error {
	_, err := q.ExecContext(bg, "UPDATE documents SET chemin = ?, acte_id = ? WHERE id = ?", chemin, nullID(acteID), id)
	return err
}

// DocumentsActe renvoie les documents d'un acte, dans l'ordre d'affichage :
// les siens, puis ceux d'autres actes qui lui sont rattachés (Lie).
func DocumentsActe(q Q, acteID int64) ([]Document, error) {
	rows, err := q.QueryContext(bg, `SELECT * FROM (
		SELECT `+documentCols+`, 0 AS lie FROM documents WHERE acte_id = ?
		UNION ALL
		SELECT d.id, COALESCE(d.acte_id, 0), COALESCE(d.seance_id, 0), d.ref, d.role, d.libelle, l.ordre, d.chemin, d.nom_origine,
			d.sha256, d.taille, d.fichier_modifie_le, d.details, d.importe_le, d.publique, 1
		FROM document_liens l JOIN documents d ON d.id = l.document_id WHERE l.acte_id = ?
	) ORDER BY CASE role WHEN 'acte' THEN 0 WHEN 'piece_jointe' THEN 1 WHEN 'derive' THEN 2 ELSE 3 END, ordre, id`, acteID, acteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Document{}
	for rows.Next() {
		var d Document
		if err := rows.Scan(&d.ID, &d.ActeID, &d.SeanceID, &d.Ref, &d.Role, &d.Libelle, &d.Ordre, &d.Chemin,
			&d.NomOrigine, &d.SHA256, &d.Taille, &d.FichierModifieLe, &d.Details, &d.ImporteLe, &d.Publique, &d.Lie); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// DocumentsEnAttente renvoie les documents de suivi dont l'acte est inconnu.
func DocumentsEnAttente(q Q, ref string) ([]Document, error) {
	return scanDocuments(q.QueryContext(bg, "SELECT "+documentCols+" FROM documents WHERE acte_id IS NULL AND ref = ?", ref))
}

// DocumentsParEmpreinte renvoie les documents ayant ce contenu exact.
func DocumentsParEmpreinte(q Q, sha string) ([]Document, error) {
	return scanDocuments(q.QueryContext(bg, "SELECT "+documentCols+" FROM documents WHERE sha256 = ?", sha))
}

// DocumentParID renvoie un document, ou nil.
func DocumentParID(q Q, id int64) (*Document, error) {
	docs, err := scanDocuments(q.QueryContext(bg, "SELECT "+documentCols+" FROM documents WHERE id = ?", id))
	if err != nil || len(docs) == 0 {
		return nil, err
	}
	return &docs[0], nil
}

// ProchainOrdre renvoie le rang à donner à une nouvelle pièce jointe.
func ProchainOrdre(q Q, acteID int64, role string) (int, error) {
	var n int
	err := q.QueryRowContext(bg, "SELECT COALESCE(MAX(ordre), 0) + 1 FROM documents WHERE acte_id = ? AND role = ?", acteID, role).Scan(&n)
	return n, err
}

// ---------------------------------------------------------------------------
// Journal et paramètres

// Journaliser inscrit une opération au journal.
func Journaliser(q Q, action string, acteID int64, details string) error {
	_, err := q.ExecContext(bg, "INSERT INTO journal (quand, action, acte_id, details) VALUES (?, ?, ?, ?)",
		now(), action, nullID(acteID), details)
	return err
}

// Parametre renvoie la valeur d'un paramètre, ou def s'il n'est pas défini.
func Parametre(q Q, cle, def string) (string, error) {
	var v string
	err := q.QueryRowContext(bg, "SELECT valeur FROM parametres WHERE cle = ?", cle).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return def, nil
	}
	return v, err
}

// SetParametre enregistre un paramètre.
func SetParametre(q Q, cle, valeur string) error {
	_, err := q.ExecContext(bg, "INSERT INTO parametres (cle, valeur) VALUES (?, ?) ON CONFLICT(cle) DO UPDATE SET valeur = excluded.valeur", cle, valeur)
	return err
}

// EntreeJournal est une opération inscrite au journal.
type EntreeJournal struct {
	Quand   string `json:"quand"`
	Action  string `json:"action"`
	Details string `json:"details"`
}

// JournalActe renvoie les opérations portant sur un acte, de la plus récente
// à la plus ancienne.
func JournalActe(q Q, acteID int64) ([]EntreeJournal, error) {
	rows, err := q.QueryContext(bg, "SELECT quand, action, details FROM journal WHERE acte_id = ? ORDER BY quand DESC, id DESC", acteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EntreeJournal{}
	for rows.Next() {
		var e EntreeJournal
		if err := rows.Scan(&e.Quand, &e.Action, &e.Details); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// PiecesEnAttente renvoie les pièces jointes en attente d'un acte (déposées
// avant lui, ou sans acte reconnu), les plus anciennes d'abord.
func PiecesEnAttente(q Q) ([]Document, error) {
	return scanDocuments(q.QueryContext(bg, "SELECT "+documentCols+" FROM documents WHERE acte_id IS NULL AND role = ? ORDER BY id", RolePieceJointe))
}

// RattacherDocument range un document (pièce en attente) avec un acte, à
// son nouvel emplacement et à son rang.
func RattacherDocument(q Q, id, acteID int64, chemin string, ordre int) error {
	_, err := q.ExecContext(bg, "UPDATE documents SET chemin = ?, acte_id = ?, ordre = ? WHERE id = ?", chemin, nullID(acteID), ordre, id)
	return err
}

// DocumentsParDossierOrigine renvoie les documents importés depuis un
// dossier (détail « dossierOrigine »).
func DocumentsParDossierOrigine(q Q, dossier string) ([]Document, error) {
	return scanDocuments(q.QueryContext(bg, "SELECT "+documentCols+" FROM documents WHERE json_extract(details, '$.dossierOrigine') = ?", dossier))
}
